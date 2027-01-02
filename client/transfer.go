package client

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/i-execute/GTG/internal/filelimits"
	"github.com/i-execute/GTG/internal/mask"
	"io"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

const (
	defaultTransferLanes    = 4
	maxTransferLanes        = 16
	defaultInFlightPerConn  = 1
	maxInFlightPerConn      = 16
	defaultTransferPartSize = 512 * 1024  // 512 KiB (Telegram max upload part size)
	minUploadPartSize       = 1024        // 1 KiB
	maxUploadPartSize       = 512 * 1024  // 512 KiB
	minDownloadPartSize     = 4 * 1024    // 4 KiB
	maxDownloadPartSize     = 1024 * 1024 // 1 MiB
	bigFileThreshold        = 10 * 1024 * 1024
	defaultMaxUploadParts   = 4000
	maxAllowedUploadParts   = 8000 // Telegram Premium ceiling
	defaultMaxBufferedBytes = 16 * 1024 * 1024
	maxCDNReuploadRetries   = 2
)

var (
	ErrTransfer        = errors.New("gtg: parallel file transfer failed")
	ErrCDNHashMismatch = errors.New("gtg: CDN file hash verification failed")
)

// TransferOptions configures parallel multi-lane MTProto file uploads and
// downloads with separate connection count, per-connection multiplexing, and
// memory buffering ceilings.
type TransferOptions struct {
	// ConnectionsPerDC caps the number of independent MTProto connections to
	// open against the target DC (clamped to [1, 16]). If 0, falls back to
	// Lanes (or 4 if both are 0). Regular account connections are never cloned.
	ConnectionsPerDC int
	// Lanes is a legacy alias for ConnectionsPerDC.
	Lanes int
	// InFlightPerConnection controls how many concurrent multiplexed RPCs run
	// on each connection (clamped to [1, 16]; default 1). Values > 1 enable
	// continuous streaming on each lane automatically.
	InFlightPerConnection int
	// PartSize is the chunk size in bytes.
	// Upload rules (Telegram): multiple of 1024, in [1 KiB, 512 KiB], and
	// 512 KiB % PartSize == 0.
	// Download rules (Telegram): multiple of 4096, in [4 KiB, 1 MiB], and
	// 1 MiB % PartSize == 0.
	// Defaults to 512 KiB (valid for both upload and download).
	PartSize int
	// MaxParts caps total upload parts (default 4000, max 8000 for Premium).
	MaxParts int
	// MaxBufferedBytes bounds in-flight chunk buffering in RAM (default 16 MiB).
	MaxBufferedBytes int64
	MaxResultBytes   int64
	// TargetDC optionally directs file lanes to a specific DC via
	// auth.exportAuthorization / auth.importAuthorization.
	TargetDC int
	// DCResolver maps a target DC (or FILE_MIGRATE_X DC) to its dial Config.
	DCResolver DCResolver
	// UseMediaDC selects only media_only direct TCP endpoints from the authorized origin.
	// If no matching option is available, the transfer returns an error.
	UseMediaDC bool
	// CDNResolver maps a Telegram CDN DC (from upload.fileCdnRedirect) to its
	// anonymous CDN dial Config. Never reuses user authorization export.
	CDNResolver DCResolver
	// Dialer optionally overrides how lane sessions are dialed (for tests).
	Dialer SessionDialer
	// Retry controls per-lane transient retry and FLOOD_WAIT handling.
	Retry RetryPolicy
	// RefreshFileReference may obtain new reference bytes for this exact input location.
	// It is called at most once per logical download and only on a 400 FILE_REFERENCE_EXPIRED or FILE_REFERENCE_INVALID.
	RefreshFileReference FileReferenceRefresher
	// OnProgress receives serialized, increasing completed-byte counts.
	OnProgress func(transferred, total int64)
}

func orderedTransferProgress(cb func(int64, int64)) func(int64, int64) {
	if cb == nil {
		return nil
	}
	var mu sync.Mutex
	var last int64
	return func(done, total int64) {
		mu.Lock()
		defer mu.Unlock()
		if done > last {
			last = done
			cb(done, total)
		}
	}
}

func (o TransferOptions) normalized(upload bool) (TransferOptions, error) {
	conns := o.ConnectionsPerDC
	if conns <= 0 {
		conns = o.Lanes
	}
	if conns <= 0 {
		conns = defaultTransferLanes
	}
	if conns > maxTransferLanes {
		conns = maxTransferLanes
	}
	o.ConnectionsPerDC = conns
	o.Lanes = conns

	if o.InFlightPerConnection <= 0 {
		o.InFlightPerConnection = defaultInFlightPerConn
	}
	if o.InFlightPerConnection > maxInFlightPerConn {
		o.InFlightPerConnection = maxInFlightPerConn
	}
	if o.PartSize <= 0 {
		o.PartSize = defaultTransferPartSize
	}
	if upload {
		if o.PartSize < minUploadPartSize || o.PartSize > maxUploadPartSize || o.PartSize%1024 != 0 || maxUploadPartSize%o.PartSize != 0 {
			return TransferOptions{}, fmt.Errorf("%w: invalid upload part size %d (must divide 512 KiB and be a multiple of 1 KiB)", ErrTransfer, o.PartSize)
		}
	} else {
		if o.PartSize < minDownloadPartSize || o.PartSize > maxDownloadPartSize || o.PartSize%4096 != 0 || maxDownloadPartSize%o.PartSize != 0 {
			return TransferOptions{}, fmt.Errorf("%w: invalid download part size %d (must divide 1 MiB and be a multiple of 4 KiB)", ErrTransfer, o.PartSize)
		}
	}
	if o.MaxParts <= 0 {
		o.MaxParts = defaultMaxUploadParts
	}
	if o.MaxParts > maxAllowedUploadParts {
		o.MaxParts = maxAllowedUploadParts
	}
	if o.MaxBufferedBytes <= 0 {
		o.MaxBufferedBytes = defaultMaxBufferedBytes
	}
	if o.MaxBufferedBytes < int64(o.PartSize) {
		return o, fmt.Errorf("%w: buffer budget must hold at least one part", ErrTransfer)
	}
	if !upload {
		o.PartSize = min(o.PartSize, filelimits.NativeDownloadPayload)
	}
	maxWorkers := int(min(int64(maxTransferLanes*maxInFlightPerConn), o.MaxBufferedBytes/int64(o.PartSize)))
	o.ConnectionsPerDC = min(o.ConnectionsPerDC, maxWorkers)
	o.InFlightPerConnection = min(o.InFlightPerConnection, maxWorkers/o.ConnectionsPerDC)
	if o.Retry.MaxAttempts < 1 {
		o.Retry = RetryPolicy{MaxAttempts: 3, Backoff: 100 * time.Millisecond, MaxFloodWait: 30 * time.Second}
	}
	if o.Dialer == nil {
		o.Dialer = func(ctx context.Context, cfg Config) (RPCSession, error) {
			return Dial(ctx, cfg)
		}
	}
	return o, nil
}

// UploadResult describes a completed parallel upload.
type UploadResult struct {
	FileID    int64
	Parts     int32
	Size      int64
	Big       bool
	MD5Hex    string
	SHA256    [32]byte
	InputFile *tlpack.Object
}

// DownloadResult describes a completed parallel download.
// SHA256 is the local digest of the downloaded bytes when populated by
// TurboDownloadBytes; it does NOT replace Telegram CDN hash verification.
// CDNVerified is true only when a CDN download was decrypted with AES-256-CTR
// and every byte range passed Telegram's file_hashes SHA-256 check.
type DownloadResult struct {
	Size        int64
	Parts       int
	DC          int
	SHA256      [32]byte
	CDNVerified bool
}

type lanePool struct {
	lanes    []*Managed
	borrowed bool
	release  func()
}

type transferDCGate struct {
	mu   sync.Mutex
	busy map[int]chan struct{}
}

func (g *transferDCGate) enter(ctx context.Context, dc int) (func(), error) {
	for {
		g.mu.Lock()
		if err := ctx.Err(); err != nil {
			g.mu.Unlock()
			return nil, err
		}
		if g.busy == nil {
			g.busy = make(map[int]chan struct{})
		}
		prior := g.busy[dc]
		if prior == nil {
			ch := make(chan struct{})
			g.busy[dc] = ch
			g.mu.Unlock()
			return func() { g.mu.Lock(); delete(g.busy, dc); close(ch); g.mu.Unlock() }, nil
		}
		g.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-prior:
		}
	}
}

func (m *Managed) currentDC() int {
	m.configMu.RLock()
	defer m.configMu.RUnlock()
	return m.config.DC
}

func activeTransferConfig(ctx context.Context, primary *Managed) (Config, error) {
	if primary == nil || ctx == nil {
		return Config{}, ErrTransfer
	}
	primary.configMu.RLock()
	defer primary.configMu.RUnlock()
	if err := ctx.Err(); err != nil {
		return Config{}, err
	}
	if primary.lifetime != nil {
		if err := primary.lifetime.Err(); err != nil {
			return Config{}, err
		}
	}
	if primary.closed.Load() {
		return Config{}, ErrLifecycle
	}
	return cloneConfig(primary.config), nil
}

func openLanePool(ctx context.Context, primary *Managed, targetDC int, opts TransferOptions) (*lanePool, int, error) {
	baseCfg, err := activeTransferConfig(ctx, primary)
	if err != nil {
		return nil, 0, err
	}
	defer captureConfigBuffers(baseCfg).wipe()

	if targetDC < 0 || targetDC > math.MaxInt32 {
		return nil, 0, ErrParam
	}
	var mediaEndpoint string
	if opts.UseMediaDC {
		if baseCfg.Proxy != nil || baseCfg.WS != nil || baseCfg.mediaOnly || baseCfg.cdnOnly {
			return nil, 0, fmt.Errorf("%w: media endpoint selection requires an ordinary direct origin", ErrTransfer)
		}
		config, e := primary.GetConfig(ctx)
		if e != nil {
			return nil, 0, fmt.Errorf("%w: read origin media configuration: %w", ErrTransfer, e)
		}
		native, ok := config.ThisDC()
		if !ok || native <= 0 || (baseCfg.DC != 0 && int(native) != baseCfg.DC) {
			return nil, 0, fmt.Errorf("%w: origin DC does not match media configuration", ErrTransfer)
		}
		baseCfg.DC = int(native)
		if targetDC == 0 {
			targetDC = baseCfg.DC
		}
		mediaEndpoint, e = directFileEndpoint(config, int32(targetDC), false)
		if e != nil {
			return nil, 0, e
		}
	}
	if targetDC == 0 || targetDC == baseCfg.DC {
		if mediaEndpoint != "" {
			return dialMediaLanes(ctx, primary.ActiveSnapshot(), baseCfg, mediaEndpoint, opts)
		}
		return &lanePool{lanes: []*Managed{primary}, borrowed: true}, baseCfg.DC, nil
	}
	if opts.DCResolver == nil {
		return nil, 0, fmt.Errorf("%w: DC %d requires DCResolver", ErrTransfer, targetDC)
	}
	release, err := primary.transferDC.enter(ctx, targetDC)
	if err != nil {
		return nil, 0, err
	}
	keep := false
	defer func() {
		if !keep {
			release()
		}
	}()
	sourceKey := append([]byte(nil), baseCfg.AuthKey...)
	defer clear(sourceKey)
	resolved, err := opts.DCResolver(ctx, baseCfg, targetDC)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: resolve dc=%d: %w", ErrTransfer, targetDC, err)
	}
	if !validAccountDC(sourceKey, baseCfg.Proxy != nil, baseCfg.WS != nil, targetDC, resolved) {
		return nil, 0, fmt.Errorf("%w: file DC requires its own DC-specific key and selected transport", ErrTransfer)
	}
	remote := cloneConfig(resolved)
	defer wipeConfig(&remote)
	remote.DC = targetDC
	if mediaEndpoint != "" && (remote.Proxy != nil || remote.WS != nil) {
		return nil, 0, fmt.Errorf("%w: media endpoint must not replace a configured transport", ErrTransfer)
	}
	exp, err := primary.ExportAuthorization(ctx, targetDC)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: exportAuthorization dc=%d: %w", ErrTransfer, targetDC, err)
	}
	id, okID := exp.ID()
	auth, okBytes := exp.Bytes()
	if !okID || !okBytes || len(auth) == 0 {
		return nil, 0, fmt.Errorf("%w: invalid exported authorization", ErrTransfer)
	}
	exported := append([]byte(nil), auth...)
	defer clear(exported)
	mediaOpts := opts
	opts.ConnectionsPerDC = 1
	opts.DCResolver = nil
	pool, dc, err := dialManagedLanes(ctx, primary.ActiveSnapshot(), remote, id, exported, opts)
	if err != nil {
		return nil, 0, err
	}
	if mediaEndpoint != "" {
		pool.close()
		return dialMediaLanes(ctx, primary.ActiveSnapshot(), remote, mediaEndpoint, mediaOpts)
	}
	pool.release = release
	keep = true
	return pool, dc, nil
}

func dialMediaLanes(ctx context.Context, snap *SchemaSnapshot, cfg Config, endpoint string, opts TransferOptions) (*lanePool, int, error) {
	cfg.Endpoint = endpoint
	cfg.mediaOnly = true
	cfg.APIHash = nil
	opts.DCResolver = nil
	return dialManagedLanes(ctx, snap, cfg, 0, nil, opts)
}

func openCDNLanePool(ctx context.Context, primary *Managed, cdnDC int, opts TransferOptions) (*lanePool, error) {
	if cdnDC <= 0 || cdnDC > math.MaxInt32 {
		return nil, fmt.Errorf("%w: invalid CDN DC", ErrTransfer)
	}
	if opts.CDNResolver == nil {
		return nil, fmt.Errorf("%w: CDN DC %d requires CDNResolver", ErrTransfer, cdnDC)
	}
	baseCfg, err := activeTransferConfig(ctx, primary)
	if err != nil {
		return nil, err
	}
	defer captureConfigBuffers(baseCfg).wipe()

	sourceKey := baseCfg.AuthKey
	baseCfg.mediaOnly, baseCfg.cdnOnly = false, false
	baseCfg.Schema, baseCfg.SchemaLoader = nil, nil
	baseCfg.AuthKey = nil
	baseCfg.APIHash = nil
	baseCfg.ServerSalt = [8]byte{}
	baseCfg.TimeOffset = 0
	baseCfg.DeviceModel, baseCfg.SystemVersion, baseCfg.AppVersion, baseCfg.Language = "", "", "", ""
	next, err := opts.CDNResolver(ctx, baseCfg, cdnDC)
	if err != nil {
		return nil, fmt.Errorf("%w: resolve CDN dc=%d: %w", ErrTransfer, cdnDC, err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if next.mediaOnly || !validScopedDC(sourceKey, baseCfg.Proxy != nil, baseCfg.WS != nil, cdnDC, next) {
		return nil, fmt.Errorf("%w: CDN route requires its own DC-specific key and selected transport", ErrTransfer)
	}
	resolved := cloneConfig(next)
	clear(resolved.APIHash)
	resolved.APIHash = nil
	resolved.DC = cdnDC
	resolved.mediaOnly = false
	resolved.cdnOnly = true
	resolved.DeviceModel, resolved.SystemVersion, resolved.AppVersion, resolved.Language = "", "", "", ""
	opts.DCResolver = nil
	defer wipeConfig(&resolved)
	pool, _, err := dialManagedLanes(ctx, primary.ActiveSnapshot(), resolved, 0, nil, opts)
	return pool, err
}

func dialManagedLanes(ctx context.Context, snap *SchemaSnapshot, baseCfg Config, exportedID int64, exportedBytes []byte, opts TransferOptions) (*lanePool, int, error) {
	if snap == nil || snap.Registry == nil || snap.Schema == nil || snap.Layer <= 0 {
		return nil, 0, ErrTransfer
	}
	reg := snap.Registry
	pool := &lanePool{lanes: make([]*Managed, 0, opts.ConnectionsPerDC)}

	for i := 0; i < opts.ConnectionsPerDC; i++ {
		laneCfg := cloneConfig(baseCfg)
		laneCfg.Schema = nil
		laneCfg.SchemaLoader = nil
		// Transfer lanes use the primary's immutable snapshot for this transfer.
		laneCfg.skipSchemaRefresh = true
		if opts.InFlightPerConnection > 1 && laneCfg.UpdateBuffer < opts.InFlightPerConnection*4 {
			laneCfg.UpdateBuffer = opts.InFlightPerConnection * 4
		}
		policy := opts.Retry
		importing := i == 0 && len(exportedBytes) > 0
		if importing {
			policy.MaxAttempts = 1
		}
		m, err := NewManaged(laneCfg, opts.Dialer, opts.DCResolver, policy)
		wipeConfig(&laneCfg)
		if err != nil {
			pool.close()
			return nil, 0, err
		}
		if err := m.setCompiledSchema(snap.Schema, reg, snap.Layer); err != nil {
			_ = m.Close()
			pool.close()
			return nil, 0, err
		}
		if importing {
			importReq, err := views.AuthImportAuthorization(reg, exportedID, exportedBytes)
			if err != nil {
				_ = m.Close()
				pool.close()
				return nil, 0, err
			}
			result, err := m.CallObject(ctx, importReq)
			if err == nil {
				a, ok := views.AuthorizationOf(result.Object())
				if !ok || a.Kind() != "auth.authorization" {
					err = ErrResultShape
				}
			}
			if err != nil {
				_ = m.Close()
				pool.close()
				return nil, 0, fmt.Errorf("%w: lane %d importAuthorization: %w", ErrTransfer, i, err)
			}
			m.policy = opts.Retry
			if m.policy.MaxAttempts < 1 {
				m.policy.MaxAttempts = 1
			}
		}
		pool.lanes = append(pool.lanes, m)
	}
	return pool, baseCfg.DC, nil
}

func (p *lanePool) close() {
	if p == nil {
		return
	}
	for _, lane := range p.lanes {
		if !p.borrowed && lane != nil {
			_ = lane.Close()
		}
	}
	p.lanes = nil
	if p.release != nil {
		p.release()
		p.release = nil
	}
}

type ContextUploadReader interface {
	io.Reader
	ReadContext(context.Context, []byte) (int, error)
}

func readTransferChunk(ctx context.Context, r io.Reader, p []byte) (int, error) {
	cr, contextual := r.(ContextUploadReader)
	n, empty := 0, 0
	for n < len(p) {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		var got int
		var err error
		if contextual {
			got, err = cr.ReadContext(ctx, p[n:])
		} else {
			got, err = r.Read(p[n:])
		}
		if got < 0 || got > len(p)-n {
			return n, fmt.Errorf("%w: invalid byte count from upload reader", ErrTransfer)
		}
		n += got
		if err != nil {
			return n, err
		}
		if got > 0 {
			empty = 0
			continue
		}
		empty++
		if empty >= 100 {
			return n, io.ErrNoProgress
		}
	}
	return n, nil
}

type uploadChunk struct {
	part int32
	data []byte
}

// TurboUpload streams r in parallel across ConnectionsPerDC × InFlightPerConnection
// workers using upload.saveFilePart (<= 10 MiB) or upload.saveBigFilePart (> 10 MiB).
// When size < 0, r is streamed strictly with bounded memory using upload.saveFilePart
// up to the 10 MiB small-file ceiling (no unbounded io.ReadAll); files exceeding
// 10 MiB require an explicit size so totalParts can be validated and sent to
// upload.saveBigFilePart.
func TurboUpload(ctx context.Context, primary *Managed, name string, r io.Reader, size int64, opts TransferOptions) (*UploadResult, error) {
	if ctx == nil || primary == nil || r == nil || name == "" {
		return nil, ErrTransfer
	}
	ctx, finish, err := operationContext(ctx, primary.lifetime)
	if err != nil {
		return nil, err
	}
	defer finish()
	opts.OnProgress = orderedTransferProgress(opts.OnProgress)
	opts, err = opts.normalized(true)
	if err != nil {
		return nil, err
	}
	if size == 0 {
		return nil, fmt.Errorf("%w: empty upload", ErrTransfer)
	}

	var seeker io.Seeker
	var start int64
	if opts.DCResolver != nil {
		if r, ok := r.(io.Seeker); ok {
			if pos, e := r.Seek(0, io.SeekCurrent); e == nil && pos >= 0 {
				seeker, start = r, pos
			}
		}
	}
	var route fileMoveHistory
	for {
		result, err := uploadOnFileDC(ctx, primary, name, r, size, opts)
		var move *fileDCMove
		if !errors.As(err, &move) {
			return result, err
		}
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if seeker == nil || opts.DCResolver == nil || !route.accept(move.from, move.to) {
			return nil, errors.Join(ErrTransfer, move.cause)
		}
		pos, e := seeker.Seek(start, io.SeekStart)
		if e != nil {
			return nil, errors.Join(ErrTransfer, move.cause, e)
		}
		if pos != start {
			return nil, errors.Join(ErrTransfer, move.cause, fmt.Errorf("file rewind returned unexpected position"))
		}
		opts.TargetDC = move.to
	}
}
func uploadOnFileDC(ctx context.Context, primary *Managed, name string, r io.Reader, size int64, opts TransferOptions) (*UploadResult, error) {
	knownSize := size > 0
	var totalParts int32
	big := false
	if knownSize {
		parts64 := 1 + (size-1)/int64(opts.PartSize)
		if parts64 <= 0 || parts64 > int64(opts.MaxParts) {
			return nil, fmt.Errorf("%w: upload requires %d parts (max %d for part size %d)", ErrTransfer, parts64, opts.MaxParts, opts.PartSize)
		}
		totalParts = int32(parts64)
		big = size > bigFileThreshold
		if int(totalParts) < opts.ConnectionsPerDC {
			opts.ConnectionsPerDC = int(totalParts)
		}
	}

	var idRaw [8]byte
	if _, err := rand.Read(idRaw[:]); err != nil {
		return nil, err
	}
	fileID := int64(binary.LittleEndian.Uint64(idRaw[:]))

	pool, activeDC, err := openLanePool(ctx, primary, opts.TargetDC, opts)
	if err != nil {
		return nil, err
	}
	defer pool.close()

	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	maxWorkers := len(pool.lanes) * opts.InFlightPerConnection
	budget := int(min(opts.MaxBufferedBytes/int64(opts.PartSize), int64(maxWorkers*3+1)))
	free := make(chan []byte, budget)
	for range budget {
		free <- nil
	}
	releaseChunk := func(p []byte) { clear(p); free <- p[:opts.PartSize] }
	jobs := make(chan uploadChunk, min(budget, maxWorkers*2))
	var firstErr error
	var errOnce sync.Once
	setErr := func(e error) {
		errOnce.Do(func() {
			firstErr = e
			cancel()
		})
	}

	var transferred atomic.Int64
	var wg sync.WaitGroup
	for _, lane := range pool.lanes {
		lane := lane
		for w := 0; w < opts.InFlightPerConnection; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for chunk := range jobs {
					if workCtx.Err() != nil {
						releaseChunk(chunk.data)
						return
					}
					var req *tlpack.Object
					var buildErr error
					reg := lane.ActiveRegistry()
					if big {
						req, buildErr = views.UploadSaveBigFilePart(reg, fileID, chunk.part, totalParts, chunk.data)
					} else {
						req, buildErr = views.UploadSaveFilePart(reg, fileID, chunk.part, chunk.data)
					}
					if buildErr != nil {
						releaseChunk(chunk.data)
						setErr(buildErr)
						return
					}
					ack, callErr := lane.CallObject(workCtx, req)
					if callErr == nil {
						obj := ack.Object()
						if obj == nil || obj.Plan() == nil || obj.Plan().Name != "boolTrue" {
							callErr = fmt.Errorf("%w: upload part %d was not acknowledged", ErrTransfer, chunk.part)
						}
					}
					if callErr != nil {
						releaseChunk(chunk.data)
						setErr(ordinaryFileError(callErr, activeDC))
						return
					}
					n := int64(len(chunk.data))
					releaseChunk(chunk.data)
					done := transferred.Add(n)
					if opts.OnProgress != nil {
						opts.OnProgress(done, size)
					}
				}
			}()
		}
	}

	md5Hash := md5.New()
	shaHash := sha256.New()
	var part int32
	var totalRead int64
readParts:
	for !knownSize || totalRead < size {
		var buf []byte
		select {
		case buf = <-free:
		case <-workCtx.Done():
			break readParts
		}
		if err := workCtx.Err(); err != nil {
			break
		}
		if buf == nil {
			buf = make([]byte, opts.PartSize)
		}
		window := buf
		if knownSize {
			window = buf[:min(int64(len(buf)), size-totalRead)]
		}
		n, readErr := readTransferChunk(workCtx, r, window)
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			releaseChunk(buf)
			setErr(fmt.Errorf("%w: upload part %d: %w", ErrTransfer, part, readErr))
			break
		}
		if n == 0 {
			releaseChunk(buf)
			if knownSize && errors.Is(readErr, io.EOF) {
				setErr(fmt.Errorf("%w: upload part %d: %w", ErrTransfer, part, io.ErrUnexpectedEOF))
				break
			}
		}
		if n > 0 {
			if knownSize && n < len(window) {
				releaseChunk(buf)
				setErr(fmt.Errorf("%w: upload part %d: %w", ErrTransfer, part, io.ErrUnexpectedEOF))
				break
			}
			chunk := buf[:n]
			totalRead += int64(n)
			if !knownSize && totalRead > bigFileThreshold {
				releaseChunk(chunk)
				setErr(fmt.Errorf("%w: explicit size required for uploads exceeding %d bytes", ErrTransfer, bigFileThreshold))
				break
			}
			if int(part) >= opts.MaxParts {
				releaseChunk(chunk)
				setErr(fmt.Errorf("%w: upload exceeded max %d parts", ErrTransfer, opts.MaxParts))
				break
			}
			if !big {
				_, _ = md5Hash.Write(chunk)
			}
			_, _ = shaHash.Write(chunk)
			select {
			case jobs <- uploadChunk{part: part, data: chunk}:
			case <-workCtx.Done():
				releaseChunk(chunk)
				break readParts
			}
			part++
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			setErr(readErr)
			break
		}
		if workCtx.Err() != nil {
			break
		}
	}
	close(jobs)
	wg.Wait()
	for chunk := range jobs {
		releaseChunk(chunk.data)
	}

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if part == 0 {
		return nil, fmt.Errorf("%w: empty upload", ErrTransfer)
	}
	if knownSize && totalRead != size {
		return nil, fmt.Errorf("%w: upload read %d bytes, expected %d", ErrTransfer, totalRead, size)
	}

	var md5Hex string
	var inputFile *tlpack.Object
	reg := primary.ActiveRegistry()
	if big {
		inputFile, err = views.InputFileBig(reg, fileID, part, name)
	} else {
		md5Hex = hex.EncodeToString(md5Hash.Sum(nil))
		inputFile, err = views.InputFile(reg, fileID, part, name, md5Hex)
	}
	if err != nil {
		return nil, err
	}

	var sum [32]byte
	copy(sum[:], shaHash.Sum(nil))
	return &UploadResult{
		FileID:    fileID,
		Parts:     part,
		Size:      totalRead,
		Big:       big,
		MD5Hex:    md5Hex,
		SHA256:    sum,
		InputFile: inputFile,
	}, nil
}

func checkDownloadPart(size, offset int64, limit, received int) error {
	want := int64(limit)
	if size > 0 {
		want = min(want, size-offset)
	}
	if int64(received) > want {
		return fmt.Errorf("%w: part at %d exceeds expected length %d", ErrTransfer, offset, want)
	}
	if size > 0 && int64(received) < want {
		return fmt.Errorf("%w: part at %d: %w", ErrTransfer, offset, io.ErrUnexpectedEOF)
	}
	return nil
}

func completedDownloadSize(size, end, eof, transferred int64) (int64, error) {
	if end != transferred || (size > 0 && end != size) || (eof >= 0 && end != eof) {
		return 0, fmt.Errorf("%w: inconsistent file length or part coverage", ErrTransfer)
	}
	return end, nil
}

type ContextDownloadWriter interface {
	io.WriterAt
	WriteAtContext(context.Context, []byte, int64) (int, error)
}

func writeAtContext(ctx context.Context, w io.WriterAt, data []byte, offset int64) (int, error) {
	if e := ctx.Err(); e != nil {
		return 0, e
	}
	if target, ok := w.(ContextDownloadWriter); ok {
		return target.WriteAtContext(ctx, data, offset)
	}
	return w.WriteAt(data, offset)
}
func writeDownloadPart(ctx context.Context, w io.WriterAt, data []byte, offset int64) error {
	n, err := writeAtContext(ctx, w, data, offset)
	if err != nil {
		return err
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	return nil
}

// TurboDownload downloads a Telegram file location in parallel across
// ConnectionsPerDC × InFlightPerConnection workers into w.
//   - On FILE_MIGRATE_X, lanes authorize on the file DC via
//     auth.exportAuthorization / auth.importAuthorization.
//   - On upload.fileCdnRedirect, download switches to upload.getCdnFile on the
//     CDN DC (resolved via CDNResolver without user auth export), decrypts with
//     AES-256-CTR, handles upload.cdnFileReuploadNeeded, and verifies every byte
//     against Telegram's file_hashes SHA-256 digests before writing to w.
func TurboDownload(ctx context.Context, primary *Managed, location *tlpack.Object, size int64, w io.WriterAt, opts TransferOptions) (*DownloadResult, error) {
	return turboDownload(ctx, primary, location, size, w, opts, newDownloadReference(location, opts.RefreshFileReference))
}

func turboDownload(ctx context.Context, primary *Managed, location *tlpack.Object, size int64, w io.WriterAt, opts TransferOptions, ref *downloadReference) (*DownloadResult, error) {
	opts.OnProgress = orderedTransferProgress(opts.OnProgress)
	var route fileMoveHistory
	var retained int64
	for {
		result, err := downloadFromFileDC(ctx, primary, location, size, w, opts, ref)
		if err == nil {
			if result.Size < retained {
				return nil, fmt.Errorf("%w: replacement download shorter than previously written bytes", ErrTransfer)
			}
			return result, nil
		}
		var move *fileDCMove
		if !errors.As(err, &move) {
			return nil, err
		}
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if opts.DCResolver == nil || !route.accept(move.from, move.to) {
			return nil, errors.Join(ErrTransfer, move.cause)
		}

		opts.TargetDC = move.to
		retained = max(retained, move.written)
	}
}

type fileMoveHistory struct {
	seen  [5]int
	count int
}

func (r *fileMoveHistory) accept(from, to int) bool {
	if r.count == 0 {
		r.seen[0] = from
		r.count++
	}
	if r.count == len(r.seen) || to <= 0 {
		return false
	}
	for _, old := range r.seen[:r.count] {
		if old == to {
			return false
		}
	}
	r.seen[r.count] = to
	r.count++
	return true
}

type fileDCMove struct {
	cause    error
	from, to int
	written  int64
}

func (m *fileDCMove) Error() string { return m.cause.Error() }
func (m *fileDCMove) Unwrap() error { return m.cause }
func ordinaryFileError(e error, from int) error {
	var rpc *RPCError
	if errors.As(e, &rpc) && rpc.isFileMigration() && int64(rpc.MigrateDC) <= math.MaxInt32 {
		return &fileDCMove{cause: e, from: from, to: rpc.MigrateDC}
	}
	return e
}

func downloadFromFileDC(ctx context.Context, primary *Managed, location *tlpack.Object, size int64, w io.WriterAt, opts TransferOptions, ref *downloadReference) (*DownloadResult, error) {
	if ctx == nil || primary == nil || location == nil || w == nil {
		return nil, ErrTransfer
	}
	ctx, finish, err := operationContext(ctx, primary.lifetime)
	if err != nil {
		return nil, err
	}
	defer finish()
	opts, err = opts.normalized(false)
	if err != nil {
		return nil, err
	}

	targetDC := opts.TargetDC

	// Discover redirects on the selected route. Retain the verified media pool for subsequent parts.
	var firstChunk []byte
	var probeDC int
	var prefetched *lanePool
	defer func() {
		if prefetched != nil {
			prefetched.close()
		}
	}()
	if targetDC == 0 {
		probeOrigin := primary
		if opts.UseMediaDC {
			prefetched, probeDC, err = openLanePool(ctx, primary, 0, opts)
			if err != nil {
				return nil, err
			}
			probeOrigin = prefetched.lanes[0]
		}
		res, err := ref.getFile(ctx, probeOrigin, location, 0, int32(opts.PartSize), opts.CDNResolver != nil)
		if err != nil {
			return nil, ordinaryFileError(err, probeOrigin.currentDC())
		} else {
			uf, ok := views.UploadFileOf(res.Object())
			if !ok {
				return nil, fmt.Errorf("%w: unexpected "+mask.UploadGetFile.String()+" response", ErrTransfer)
			}
			if uf.Kind() == mask.UploadFileCdnRedirect.String() {
				return downloadRedirected(ctx, probeOrigin, location, uf, size, w, opts, 0, ref)
			}
			data, _ := uf.Bytes()
			if err := checkDownloadPart(size, 0, opts.PartSize, len(data)); err != nil {
				return nil, err
			}
			if len(data) == 0 {
				return &DownloadResult{DC: probeOrigin.currentDC(), SHA256: sha256.Sum256(nil)}, nil
			}
			if size > 0 && int64(len(data)) == size {
				if _, internal := w.(*sliceWriterAt); !internal {
					data = append([]byte(nil), data...)
				}
				if err := writeDownloadPart(ctx, w, data, 0); err != nil {
					return nil, err
				}
				sum := sha256.Sum256(data)
				if opts.OnProgress != nil {
					opts.OnProgress(size, size)
				}
				return &DownloadResult{Size: size, Parts: 1, DC: probeOrigin.currentDC(), SHA256: sum}, nil
			}
			firstChunk = append([]byte(nil), data...)
			probeDC = probeOrigin.currentDC()
		}
	}

	var written int64
	var partsDone int
	if len(firstChunk) > 0 {
		if err := writeDownloadPart(ctx, w, firstChunk, 0); err != nil {
			return nil, err
		}
		written = int64(len(firstChunk))
		partsDone = 1
		if opts.OnProgress != nil {
			opts.OnProgress(written, size)
		}

	}

	startOffset := int64(0)
	if len(firstChunk) > 0 {
		startOffset = int64(opts.PartSize)
	}

	pool, activeDC := prefetched, probeDC
	if pool == nil {
		pool, activeDC, err = openLanePool(ctx, primary, targetDC, opts)
		if err != nil {
			return nil, err
		}
	} else {
		prefetched = nil
	}
	defer pool.close()

	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var firstErr error
	var errOnce sync.Once
	var cdnRedirect atomic.Pointer[views.UploadFile]
	setErr := func(e error) {
		errOnce.Do(func() {
			firstErr = e
			cancel()
		})
	}

	var transferred atomic.Int64
	transferred.Store(written)
	var partsCount atomic.Int64
	partsCount.Store(int64(partsDone))

	var mu sync.Mutex
	maxEnd := written
	eofReached := false
	eofOffset := int64(-1)
	if size <= 0 && len(firstChunk) > 0 && len(firstChunk) < opts.PartSize {
		eofOffset = written
	}
	nextOffset := startOffset

	claimOffset := func() (int64, bool) {
		mu.Lock()
		defer mu.Unlock()
		if eofReached && nextOffset >= eofOffset {
			return 0, false
		}
		if size > 0 && nextOffset >= size {
			return 0, false
		}
		off := nextOffset
		nextOffset += int64(opts.PartSize)
		return off, true
	}

	var wg sync.WaitGroup
	for _, lane := range pool.lanes {
		lane := lane
		for worker := 0; worker < opts.InFlightPerConnection; worker++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					if workCtx.Err() != nil {
						return
					}
					offset, ok := claimOffset()
					if !ok {
						return
					}
					res, err := ref.getFile(workCtx, lane, location, offset, int32(opts.PartSize), opts.CDNResolver != nil)
					if err != nil {
						setErr(ordinaryFileError(err, activeDC))
						return
					}
					uf, ok := views.UploadFileOf(res.Object())
					if !ok {
						setErr(fmt.Errorf("%w: unexpected "+mask.UploadGetFile.String()+" response at offset %d", ErrTransfer, offset))
						return
					}
					if uf.Kind() == mask.UploadFileCdnRedirect.String() {
						uCopy := uf
						cdnRedirect.CompareAndSwap(nil, &uCopy)
						cancel()
						return
					}
					data, _ := uf.Bytes()
					if err := checkDownloadPart(size, offset, opts.PartSize, len(data)); err != nil {
						setErr(err)
						return
					}
					if len(data) == 0 {
						mu.Lock()
						if eofOffset < 0 || offset < eofOffset {
							eofOffset = offset
						}
						eofReached = true
						mu.Unlock()
						return
					}
					if size <= 0 {
						mu.Lock()
						final := eofOffset
						mu.Unlock()
						if final >= 0 && offset+int64(len(data)) > final {
							setErr(fmt.Errorf("%w: data received after end of file at %d", ErrTransfer, final))
							return
						}
					}
					if err := writeDownloadPart(workCtx, w, data, offset); err != nil {
						setErr(err)
						return
					}
					end := offset + int64(len(data))
					mu.Lock()
					if end > maxEnd {
						maxEnd = end
					}
					if len(data) < opts.PartSize {
						if eofOffset < 0 || end < eofOffset {
							eofOffset = end
						}
					}
					mu.Unlock()

					done := transferred.Add(int64(len(data)))
					partsCount.Add(1)
					if opts.OnProgress != nil {
						opts.OnProgress(done, size)
					}
				}
			}()
		}
	}
	wg.Wait()
	var move *fileDCMove
	if errors.As(firstErr, &move) {
		move.written = maxEnd
	}

	if redir := cdnRedirect.Load(); redir != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if firstErr != nil && !errors.Is(firstErr, context.Canceled) {
			return nil, firstErr
		}
		return downloadRedirected(ctx, pool.lanes[0], location, *redir, size, w, opts, maxEnd, ref)
	}
	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	finalSize, err := completedDownloadSize(size, maxEnd, eofOffset, transferred.Load())
	if err != nil {
		return nil, err
	}
	res := &DownloadResult{Size: finalSize, Parts: int(partsCount.Load()), DC: activeDC}
	if len(firstChunk) > 0 && res.Parts == 1 {
		res.SHA256 = sha256.Sum256(firstChunk)
	}
	return res, nil
}

// downloadCDN implements Telegram's CDN download protocol:
//  1. Opens anonymous connections to cdnDC via opts.CDNResolver.
//  2. Fetches encrypted chunks via upload.getCdnFile(file_token, offset, limit).
//  3. Handles upload.cdnFileReuploadNeeded via upload.reuploadCdnFile on the file-origin DC.
//  4. Decrypts chunks via AES-256-CTR (core.CDN with IV + offset/16 counter).
//  5. Verifies every byte range against Telegram's SHA-256 file_hashes (fetching
//     additional hashes via upload.getCdnFileHashes on the file-origin DC)
//     BEFORE writing verified plaintext to w.
func downloadCDN(ctx context.Context, primary *Managed, redirect views.UploadFile, size int64, w io.WriterAt, opts TransferOptions) (*DownloadResult, error) {
	cdnDC32, okDC := redirect.DCID()
	fileToken, okTok := redirect.FileToken()
	encKey, okKey := redirect.EncryptionKey()
	encIV, okIV := redirect.EncryptionIV()
	if !okDC || cdnDC32 <= 0 || !okTok || len(fileToken) == 0 || !okKey || len(encKey) != 32 || !okIV || len(encIV) != 16 {
		return nil, fmt.Errorf("%w: malformed "+mask.UploadFileCdnRedirect.String(), ErrTransfer)
	}
	cdnDC := int(cdnDC32)
	initial, _ := redirect.Object().At("file_hashes")
	initialHashes, _ := initial.List()
	hashes := newCDNHashBook(initialHashes)

	pool, err := openCDNLanePool(ctx, primary, cdnDC, opts)
	if err != nil {
		return nil, err
	}
	defer pool.close()

	workCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var firstErr error
	var errOnce sync.Once
	setErr := func(e error) {
		errOnce.Do(func() {
			firstErr = e
			cancel()
		})
	}

	cipher, err := core.NewCDN(encKey, encIV)
	if err != nil {
		return nil, err
	}
	defer cipher.Destroy()
	stream, err := cipher.Open(0)
	if err != nil {
		return nil, err
	}
	defer stream.Destroy()
	sink := &cdnOrderedSink{step: opts.PartSize, limit: min(opts.MaxBufferedBytes, int64(defaultMaxBufferedBytes)), dst: w, decrypt: func(p []byte) error { return stream.Crypt(p, p) }}
	defer func() { clear(sink.pending) }()
	sink.lookup = func(curOff int64) (core.CDNFileHash, error) {
		expected, ok := hashes.take(curOff)
		if !ok {
			req, err := views.UploadGetCdnFileHashes(primary.ActiveRegistry(), fileToken, curOff)
			if err != nil {
				return expected, err
			}
			res, err := primary.CallObject(workCtx, req)
			if err != nil {
				return expected, err
			}
			hashes.addList(res.List())
			expected, ok = hashes.take(curOff)
			if !ok {
				return expected, fmt.Errorf("%w: missing CDN file hash for offset %d", ErrCDNHashMismatch, curOff)
			}
		}
		return expected, nil
	}

	var transferred atomic.Int64
	var partsCount atomic.Int64
	var mu sync.Mutex
	var maxEnd int64
	eofReached := false
	eofOffset := int64(-1)
	var nextOffset int64

	claimOffset := func() (int64, bool) {
		mu.Lock()
		defer mu.Unlock()
		if eofReached && nextOffset >= eofOffset {
			return 0, false
		}
		if size > 0 && nextOffset >= size {
			return 0, false
		}
		off := nextOffset
		nextOffset += int64(opts.PartSize)
		return off, true
	}

	var wg sync.WaitGroup
	for _, lane := range pool.lanes {
		lane := lane
		for worker := 0; worker < opts.InFlightPerConnection; worker++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					if workCtx.Err() != nil {
						return
					}
					offset, ok := claimOffset()
					if !ok {
						return
					}
					var cipherBytes []byte
					for retry := 0; retry <= maxCDNReuploadRetries; retry++ {
						req, err := views.UploadGetCdnFile(lane.ActiveRegistry(), fileToken, offset, int32(opts.PartSize))
						if err != nil {
							setErr(err)
							return
						}
						res, err := lane.CallObject(workCtx, req)
						if err != nil {
							setErr(cdnTokenError(err, false))
							return
						}
						cf, ok := views.UploadCdnFileOf(res.Object())
						if !ok {
							setErr(fmt.Errorf("%w: unexpected "+mask.UploadGetCdnFile.String()+" response at offset %d", ErrTransfer, offset))
							return
						}
						if cf.Kind() == mask.UploadCdnFileReuploadNeeded.String() {
							if retry == maxCDNReuploadRetries {
								setErr(fmt.Errorf("%w: CDN reupload retry limit exceeded at offset %d", ErrTransfer, offset))
								return
							}
							reqTok, okTok := cf.RequestToken()
							if !okTok || len(reqTok) == 0 {
								setErr(fmt.Errorf("%w: empty CDN request_token", ErrTransfer))
								return
							}
							reupReq, err := views.UploadReuploadCdnFile(primary.ActiveRegistry(), fileToken, reqTok)
							if err != nil {
								setErr(err)
								return
							}
							reupRes, err := primary.CallObject(workCtx, reupReq)
							if err != nil {
								setErr(cdnTokenError(err, true))
								return
							}
							hashes.addList(reupRes.List())
							continue
						}
						raw, _ := cf.Bytes()
						cipherBytes = raw
						break
					}
					if err := checkDownloadPart(size, offset, opts.PartSize, len(cipherBytes)); err != nil {
						setErr(err)
						return
					}
					if len(cipherBytes) == 0 {
						if _, err := sink.accept(workCtx, offset, nil); err != nil {
							setErr(err)
							return
						}
						mu.Lock()
						if eofOffset < 0 || offset < eofOffset {
							eofOffset = offset
						}
						eofReached = true
						mu.Unlock()
						return
					}
					committed, err := sink.accept(workCtx, offset, cipherBytes)
					if err != nil {
						setErr(err)
						return
					}
					chunkLen := len(cipherBytes)
					end := offset + int64(chunkLen)

					mu.Lock()
					if end > maxEnd {
						maxEnd = end
					}
					if chunkLen < opts.PartSize {
						if eofOffset < 0 || end < eofOffset {
							eofOffset = end
						}
					}
					mu.Unlock()

					done := transferred.Add(committed)
					partsCount.Add(1)
					if committed != 0 && opts.OnProgress != nil {
						opts.OnProgress(done, size)
					}
				}
			}()
		}
	}
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(sink.pending) != 0 {
		return nil, fmt.Errorf("%w: incomplete CDN file hash at offset %d", ErrCDNHashMismatch, sink.written)
	}
	finalSize, err := completedDownloadSize(size, maxEnd, eofOffset, transferred.Load())
	if err != nil {
		return nil, err
	}
	return &DownloadResult{
		Size:        finalSize,
		Parts:       int(partsCount.Load()),
		DC:          cdnDC,
		CDNVerified: true,
	}, nil
}

type sliceWriterAt struct {
	mu      sync.Mutex
	buf     []byte
	reserve int
	limit   int64
}

func (s *sliceWriterAt) WriteAt(p []byte, off int64) (int, error) {
	if off < 0 || off > int64(math.MaxInt-len(p)) {
		return 0, ErrTransfer
	}
	if len(p) == 0 {
		return 0, nil
	}
	end := int(off) + len(p)
	if s.limit > 0 && int64(end) > s.limit {
		return 0, fmt.Errorf("%w: download exceeds MaxResultBytes", ErrTransfer)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if end > cap(s.buf) {
		capacity := max(end, s.reserve)
		if old := cap(s.buf); old > 0 && old <= math.MaxInt/2 {
			capacity = max(capacity, old*2)
		}
		if s.limit > 0 && int64(capacity) > s.limit {
			capacity = int(s.limit)
		}
		grown := make([]byte, end, capacity)
		copy(grown, s.buf)
		s.buf = grown
	} else if end > len(s.buf) {
		s.buf = s.buf[:end]
	}
	copy(s.buf[off:end], p)
	return len(p), nil
}

// TurboDownloadBytes downloads a file into memory using parallel turbo lanes
// and returns the raw bytes along with a DownloadResult (including local SHA-256
// transfer digest, and CDNVerified=true when verified via Telegram CDN hashes).
func TurboDownloadBytes(ctx context.Context, primary *Managed, location *tlpack.Object, size int64, opts TransferOptions) ([]byte, *DownloadResult, error) {
	if opts.MaxResultBytes < 0 || size > int64(math.MaxInt) || opts.MaxResultBytes > 0 && size > opts.MaxResultBytes {
		return nil, nil, fmt.Errorf("%w: download outside result budget", ErrTransfer)
	}
	dst := &sliceWriterAt{limit: opts.MaxResultBytes}
	if size > 0 && size <= defaultMaxBufferedBytes {
		dst.reserve = int(size)
	}
	res, err := TurboDownload(ctx, primary, location, size, dst, opts)
	if err != nil {
		return nil, nil, err
	}
	out := dst.buf[:res.Size]
	if res.SHA256 == ([sha256.Size]byte{}) {
		res.SHA256 = sha256.Sum256(out)
	}
	return out, res, nil
}
