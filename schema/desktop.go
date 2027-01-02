package schema

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/i-execute/GTG/internal/tltext"
)

var ErrDesktop = errors.New("gtg: desktop schema fetch failed")

const (
	DefaultDesktopPrimary = "https://raw.githubusercontent.com/telegramdesktop/tdesktop/dev/Telegram/SourceFiles/mtproto/scheme"
	DefaultDesktopMirror  = "https://cdn.jsdelivr.net/gh/telegramdesktop/tdesktop@dev/Telegram/SourceFiles/mtproto/scheme"
	DesktopCommitURL      = "https://api.github.com/repos/telegramdesktop/tdesktop/commits?sha=dev&per_page=1"
	defaultMaxSchemaBytes = int64(8 << 20)
	defaultFetchTimeout   = 20 * time.Second
)

type DesktopFileMeta struct {
	URL    string `json:"url"`
	ETag   string `json:"etag,omitempty"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

type DesktopMeta struct {
	Layer     int                        `json:"layer"`
	Commit    string                     `json:"commit,omitempty"`
	Source    string                     `json:"source"`
	FetchedAt time.Time                  `json:"fetched_at"`
	Files     map[string]DesktopFileMeta `json:"files"`
}

type DesktopBundle struct {
	API     []byte
	MTProto []byte
	Meta    DesktopMeta
}

type DesktopOptions struct {
	Dir           string
	Client        *http.Client
	MaxBytes      int64
	PrimaryBase   string
	MirrorBase    string
	CommitURL     string
	ResolveCommit func(ctx context.Context, location string) string
	Now           func() time.Time
}

type DesktopStore struct {
	tdlibRevision string
	dir           string
	client        *http.Client
	maxBytes      int64
	primaryBase   string
	mirrorBase    string
	resolveCommit func(ctx context.Context, location string) string
	now           func() time.Time
}

func NewDesktop(options DesktopOptions) (*DesktopStore, error) {
	if options.Dir == "" {
		return nil, fmt.Errorf("%w: missing cache directory", ErrDesktop)
	}
	if options.Client == nil {
		options.Client = &http.Client{Timeout: defaultFetchTimeout}
	}
	if options.MaxBytes <= 0 {
		options.MaxBytes = defaultMaxSchemaBytes
	}
	if options.PrimaryBase == "" {
		options.PrimaryBase = DefaultDesktopPrimary
	}
	if options.MirrorBase == "" {
		options.MirrorBase = DefaultDesktopMirror
	}
	options.PrimaryBase = strings.TrimSuffix(options.PrimaryBase, "/")
	options.MirrorBase = strings.TrimSuffix(options.MirrorBase, "/")
	if options.CommitURL == "" && options.PrimaryBase == DefaultDesktopPrimary && options.MirrorBase == DefaultDesktopMirror {
		options.CommitURL = DesktopCommitURL
	}
	if options.ResolveCommit == nil && options.CommitURL != "" {
		client, url := options.Client, options.CommitURL
		options.ResolveCommit = func(ctx context.Context, _ string) string { return fetchCommitSHA(ctx, client, url) }
	}
	if options.Now == nil {
		options.Now = time.Now
	}
	return &DesktopStore{
		dir:           options.Dir,
		client:        options.Client,
		maxBytes:      options.MaxBytes,
		primaryBase:   options.PrimaryBase,
		mirrorBase:    options.MirrorBase,
		resolveCommit: options.ResolveCommit,
		now:           options.Now,
	}, nil
}

func (x *DesktopStore) Fetch(ctx context.Context) (DesktopBundle, error) {
	return x.fetch(ctx, true)
}

// FetchCandidate fetches without replacing the on-disk cache. Validate and
// compile the candidate before committing it with Restore.
func (x *DesktopStore) FetchCandidate(ctx context.Context) (DesktopBundle, error) {
	return x.fetch(ctx, false)
}

func (x *DesktopStore) fetch(ctx context.Context, persist bool) (DesktopBundle, error) {
	if x == nil || ctx == nil {
		return DesktopBundle{}, ErrDesktop
	}
	if err := ctx.Err(); err != nil {
		return DesktopBundle{}, err
	}
	if x.tdlibRevision != "" {
		return x.fetchTDLib(ctx, persist)
	}
	primary, mirror := x.primaryBase, x.mirrorBase
	var commit string
	if x.resolveCommit != nil {
		commit = x.resolveCommit(ctx, primary+"/api.tl")
		if err := ctx.Err(); err != nil {
			return DesktopBundle{}, err
		}
	}
	if primary == DefaultDesktopPrimary && mirror == DefaultDesktopMirror {
		if validRevision(commit) {
			primary = strings.Replace(primary, "/tdesktop/dev/", "/tdesktop/"+commit+"/", 1)
			mirror = strings.Replace(mirror, "tdesktop@dev/", "tdesktop@"+commit+"/", 1)
		} else {
			commit = ""
		}
	}
	cached, cachedErr := x.LoadContext(ctx)
	if e := ctx.Err(); e != nil {
		return DesktopBundle{}, e
	}
	names := []string{"api.tl", "mtproto.tl"}
	bodies := make(map[string][]byte, len(names))
	metas := make(map[string]DesktopFileMeta, len(names))
	source := "primary"
	usedMirror := false
	for _, name := range names {
		body, meta, viaMirror, err := x.fetchOne(ctx, [2]string{primary, mirror}, name, cached, cachedErr == nil)
		if err != nil {
			return DesktopBundle{}, fmt.Errorf("%w: %s: %w", ErrDesktop, name, err)
		}
		bodies[name] = body
		metas[name] = meta
		if viaMirror {
			usedMirror = true
		}
	}
	if usedMirror {
		source = "mirror"
	}
	layer, err := layerFromTL(bodies["api.tl"])
	if err != nil {
		return DesktopBundle{}, fmt.Errorf("%w: layer: %v", ErrDesktop, err)
	}
	if err := ctx.Err(); err != nil {
		return DesktopBundle{}, err
	}
	meta := DesktopMeta{
		Layer:     layer,
		Commit:    commit,
		Source:    source,
		FetchedAt: x.now().UTC(),
		Files:     metas,
	}
	if persist {
		if err := x.persist(ctx, bodies, meta, false, false); err != nil {
			return DesktopBundle{}, fmt.Errorf("%w: %v", ErrDesktop, err)
		}
	}
	return DesktopBundle{API: bodies["api.tl"], MTProto: bodies["mtproto.tl"], Meta: meta}, nil
}

func (x *DesktopStore) Load() (DesktopBundle, error) {
	return x.LoadContext(context.Background())
}

// LoadContext waits for a consistent cache generation until ctx expires.
func (x *DesktopStore) LoadContext(ctx context.Context) (DesktopBundle, error) {
	if x == nil || ctx == nil {
		return DesktopBundle{}, ErrDesktop
	}
	if err := ctx.Err(); err != nil {
		return DesktopBundle{}, err
	}
	lock, err := lockCacheContext(ctx, x.dir, false)
	if err != nil {
		return DesktopBundle{}, fmt.Errorf("%w: cache lock: %w", ErrDesktop, err)
	}
	defer lock.Close()
	return x.loadLocked(ctx)
}

func (x *DesktopStore) loadLocked(ctx context.Context) (DesktopBundle, error) {
	meta, err := x.readMeta()
	if err != nil {
		return DesktopBundle{}, err
	}
	bodies := make(map[string][]byte, 2)
	for _, name := range []string{"api.tl", "mtproto.tl"} {
		fileMeta, ok := meta.Files[name]
		if !ok {
			return DesktopBundle{}, fmt.Errorf("%w: missing metadata for %s", ErrDesktop, name)
		}
		data, err := x.readPayload(name, fileMeta)
		if err != nil {
			data, err = x.readPayload(previousPayload(name), fileMeta)
			if err != nil {
				return DesktopBundle{}, fmt.Errorf("%w: no verified payload for %s", ErrDesktop, name)
			}
		}
		bodies[name] = data
	}
	if layer, err := layerFromTL(bodies["api.tl"]); err != nil || layer != meta.Layer {
		return DesktopBundle{}, fmt.Errorf("%w: cached layer does not match API marker", ErrDesktop)
	}
	bundle := DesktopBundle{API: bodies["api.tl"], MTProto: bodies["mtproto.tl"], Meta: meta}
	if err := verifyTDLibOriginalAPI(bundle); err != nil {
		return DesktopBundle{}, err
	}
	if err := ctx.Err(); err != nil {
		return DesktopBundle{}, err
	}
	return bundle, nil
}

func previousPayload(name string) string { return ".gtg-previous-" + name }

func (x *DesktopStore) readPayload(name string, meta DesktopFileMeta) ([]byte, error) {
	if meta.Size <= 0 || meta.Size > x.maxBytes || int64(int(meta.Size)) != meta.Size {
		return nil, ErrDesktop
	}
	f, e := os.Open(filepath.Join(x.dir, name))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() || info.Size() != meta.Size {
		return nil, ErrDesktop
	}
	data := make([]byte, int(meta.Size))
	if _, e = io.ReadFull(f, data); e != nil {
		return nil, e
	}
	var tail [1]byte
	n, e := f.Read(tail[:])
	if n != 0 || e != io.EOF || !matches(data, meta.SHA256) {
		return nil, ErrDesktop
	}
	return data, nil
}

func (x *DesktopStore) Restore(bundle DesktopBundle) error {
	return x.RestoreContext(context.Background(), bundle)
}

// RestoreContext adopts a complete verified cache generation, or leaves the
// last generation recoverable if ctx expires before committing metadata.
func (x *DesktopStore) RestoreContext(ctx context.Context, bundle DesktopBundle) error {
	return x.restore(ctx, bundle, false, true)
}

func (x *DesktopStore) restore(ctx context.Context, bundle DesktopBundle, track, allowLower bool) error {
	if ctx == nil {
		return ErrDesktop
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if x == nil || len(bundle.API) == 0 || len(bundle.MTProto) == 0 || !validFileSet(bundle.Meta) || bundle.Meta.Layer <= 0 || bundle.Meta.Layer > math.MaxInt32 {
		return fmt.Errorf("%w: empty bundle", ErrDesktop)
	}
	if layer, err := layerFromTL(bundle.API); err != nil || layer != bundle.Meta.Layer {
		return fmt.Errorf("%w: layer does not match API marker", ErrDesktop)
	}
	for _, name := range []string{"api.tl", "mtproto.tl"} {
		data := bundle.File(name)
		info, ok := bundle.Meta.Files[name]
		if !ok || int64(len(data)) > x.maxBytes || info.Size != int64(len(data)) || !matches(data, info.SHA256) {
			return fmt.Errorf("%w: invalid %s metadata", ErrDesktop, name)
		}
	}
	if e := verifyTDLibOriginalAPI(bundle); e != nil {
		return e
	}
	return x.persist(ctx, map[string][]byte{"api.tl": bundle.API, "mtproto.tl": bundle.MTProto}, bundle.Meta, track, allowLower)
}

func (x *DesktopStore) fetchOne(ctx context.Context, bases [2]string, name string, cached DesktopBundle, haveCache bool) ([]byte, DesktopFileMeta, bool, error) {
	var lastErr error
	for attempt, base := range bases {
		if err := ctx.Err(); err != nil {
			return nil, DesktopFileMeta{}, false, err
		}
		location := base + "/" + name
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
		if err != nil {
			lastErr = err
			continue
		}
		fileMeta, ok := cached.Meta.Files[name]
		conditional := haveCache && ok && fileMeta.URL == location && fileMeta.ETag != ""
		if conditional {
			request.Header.Set("If-None-Match", fileMeta.ETag)
		}
		response, err := x.client.Do(request)
		if err != nil {
			lastErr = err
			continue
		}
		if response.StatusCode == http.StatusNotModified {
			response.Body.Close()
			if !conditional {
				lastErr = fmt.Errorf("not modified without matching cache validator")
				continue
			}
			return cached.File(name), cached.Meta.Files[name], attempt == 1, nil
		}
		if response.StatusCode != http.StatusOK {
			response.Body.Close()
			lastErr = fmt.Errorf("status %d", response.StatusCode)
			continue
		}
		data, err := readDesktopLimited(response.Body, x.maxBytes)
		response.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if len(data) == 0 {
			lastErr = errors.New("empty schema response")
			continue
		}
		sum := sha256.Sum256(data)
		fileMeta = DesktopFileMeta{
			URL:    location,
			ETag:   strings.TrimSpace(response.Header.Get("ETag")),
			SHA256: hex.EncodeToString(sum[:]),
			Size:   int64(len(data)),
		}
		return data, fileMeta, attempt == 1, nil
	}
	return nil, DesktopFileMeta{}, false, lastErr
}

// File returns the requested cached payload. TDLib bundles also expose the raw
// upstream TL names. Unavailable data (including Version.h) returns nil.
func (b DesktopBundle) File(name string) []byte {
	switch name {
	case "api.tl":
		return b.API
	case "mtproto.tl":
		return b.MTProto
	case "telegram_api.tl":
		if b.Meta.Source == tdlibSource {
			if raw, ok := bytes.CutPrefix(b.API, tdlibPrefix(b.Meta.Layer)); ok {
				return raw
			}
		}
	case "mtproto_api.tl":
		if b.Meta.Source == tdlibSource {
			return b.MTProto
		}
	}
	return nil
}

func (x *DesktopStore) persist(ctx context.Context, bodies map[string][]byte, meta DesktopMeta, track, allowLower bool) error {
	if err := os.MkdirAll(x.dir, 0o755); err != nil {
		return err
	}
	lock, err := lockCacheContext(ctx, x.dir, true)
	if err != nil {
		return err
	}
	defer lock.Close()
	previous, metaErr := x.readMeta()
	var pathErr *os.PathError
	if errors.As(metaErr, &pathErr) && !errors.Is(metaErr, os.ErrNotExist) {
		return metaErr
	}
	if track && metaErr == nil && previous.Source == tdlibSource && meta.Source == tdlibSource {
		if supersededRevision(previous, meta, allowLower) {
			if _, e := x.loadLocked(ctx); e == nil {
				return revisionConflict(previous, meta)
			}
			if e := ctx.Err(); e != nil {
				return e
			}
		}
		if previous.Commit == meta.Commit && previous.FetchedAt.After(meta.FetchedAt) {
			meta.FetchedAt = previous.FetchedAt
		}

	}
	encoded, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	if len(encoded) > maxLockSize {
		return fmt.Errorf("%w: cache metadata exceeds %d bytes", ErrDesktop, maxLockSize)
	}
	for _, name := range []string{"api.tl", "mtproto.tl"} {
		if err := ctx.Err(); err != nil {
			return err
		}
		data := bodies[name]
		if old, ok := previous.Files[name]; metaErr == nil && ok {
			active, err := x.readPayload(name, old)
			switch {
			case err == nil && bytes.Equal(active, data):
				continue
			case err == nil:
				if err := atomicWrite(filepath.Join(x.dir, previousPayload(name)), active, 0644); err != nil {
					return err
				}
			case errors.Is(err, ErrDesktop), errors.Is(err, ErrStore), errors.Is(err, os.ErrNotExist):
				// A previous interrupted write may have moved the last good bytes to the recovery slot.
			default:
				return err
			}
		}
		if err := atomicWrite(filepath.Join(x.dir, name), data, 0644); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// One metadata rename selects the generation for both files.
	if err := atomicWrite(filepath.Join(x.dir, "meta.json"), encoded, 0644); err != nil {
		return err
	}
	for _, name := range []string{"api.tl", "mtproto.tl"} {
		_ = os.Remove(filepath.Join(x.dir, previousPayload(name)))
	}
	return nil
}

func validFileSet(meta DesktopMeta) bool {
	if meta.Source == tdlibSource {
		_, e := meta.TDLibLock()
		return e == nil
	}
	_, api := meta.Files["api.tl"]
	_, mt := meta.Files["mtproto.tl"]
	return len(meta.Files) == 2 && api && mt
}

func (x *DesktopStore) readMeta() (DesktopMeta, error) {
	var meta DesktopMeta
	data, err := readFile(filepath.Join(x.dir, "meta.json"), maxLockSize)
	if err != nil {
		return meta, fmt.Errorf("%w: meta: %w", ErrDesktop, err)
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return DesktopMeta{}, fmt.Errorf("%w: meta: %w", ErrDesktop, err)
	}
	if meta.Layer <= 0 || meta.Layer > math.MaxInt32 || !validFileSet(meta) {
		return DesktopMeta{}, fmt.Errorf("%w: meta incomplete", ErrDesktop)
	}
	return meta, nil
}

var errNoLayerMarker = errors.New("layer marker not found")

func layerFromTL(data []byte) (int, error) {
	if bytes.Contains(data, []byte("/*")) {
		text, e := tltext.WithoutBlockComments(string(data))
		if e != nil {
			return 0, e
		}
		data = []byte(text)
	}
	var found int
	for len(data) != 0 {
		var line []byte
		line, data, _ = bytes.Cut(data, []byte{'\n'})
		line = bytes.TrimSpace(line)
		if !bytes.HasPrefix(line, []byte("//")) {
			continue
		}
		comment := bytes.TrimSpace(line[2:])
		if !bytes.HasPrefix(comment, []byte("LAYER")) {
			continue
		}
		fields := strings.Fields(string(comment))
		if fields[0] != "LAYER" {
			continue
		}
		if len(fields) != 2 {
			return 0, fmt.Errorf("invalid layer marker")
		}
		layer, e := strconv.ParseInt(fields[1], 10, 32)
		if e != nil || layer <= 0 {
			return 0, fmt.Errorf("invalid layer marker")
		}
		if found != 0 && found != int(layer) {
			return 0, fmt.Errorf("conflicting layer markers: %d and %d", found, layer)
		}
		found = int(layer)
	}
	if found == 0 {
		return 0, errNoLayerMarker
	}
	return found, nil
}

func readDesktopLimited(source io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(source, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("schema exceeds %d bytes", limit)
	}
	return data, nil
}

func fetchCommitSHA(ctx context.Context, client *http.Client, location string) string {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return ""
	}
	request.Header.Set("Accept", "application/vnd.github+json")
	response, err := client.Do(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return ""
	}
	data, err := readDesktopLimited(response.Body, 1<<20)
	if err != nil {
		return ""
	}
	var payload []struct {
		SHA string `json:"sha"`
	}
	if err := json.Unmarshal(data, &payload); err != nil || len(payload) == 0 {
		return ""
	}
	return payload[0].SHA
}
