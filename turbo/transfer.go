package turbo

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"math"
	"sync"
	"time"
)

type readerAt struct {
	data []byte
}

func (r readerAt) ReadAt(buffer []byte, offset int64) (int, error) {
	if offset >= int64(len(r.data)) {
		return 0, io.EOF
	}
	n := copy(buffer, r.data[offset:])
	if n < len(buffer) {
		return n, io.EOF
	}
	return n, nil
}

type UploadTarget struct {
	DC     int32
	FileID int64
	Data   []byte
	Parts  int32
}

type DownloadTarget struct {
	DC   int32
	Ref  []byte
	Size int64
}

type partQueue struct {
	mu                     sync.Mutex
	progressMu             sync.Mutex
	parts, next, completed int32
	count, reported, size  int64
}

func newPartQueue(parts int32, size int64) *partQueue { return &partQueue{parts: parts, size: size} }
func (q *partQueue) claim() int32 {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.next >= q.parts {
		return -1
	}
	p := q.next
	q.next++
	return p
}
func (q *partQueue) complete(length int64, progress func(int64, int64)) {
	q.mu.Lock()
	q.count += length
	q.completed++
	done := q.count
	q.mu.Unlock()
	if progress == nil {
		return
	}
	q.progressMu.Lock()
	defer q.progressMu.Unlock()
	if done > q.reported {
		q.reported = done
		progress(done, q.size)
	}
}
func (q *partQueue) rewind() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.next, q.completed, q.count = 0, 0, 0
}
func (q *partQueue) finished() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.count == q.size && q.completed == q.parts
}

type fileRoutes struct {
	used [5]int32
	n    int
}

func newFileRoutes(dc int32) fileRoutes {
	return fileRoutes{used: [5]int32{dc}, n: 1}
}

func (r *fileRoutes) accept(dc int32) bool {
	if dc <= 0 || r.n == len(r.used) {
		return false
	}
	for _, previous := range r.used[:r.n] {
		if dc == previous {
			return false
		}
	}
	r.used[r.n] = dc
	r.n++
	return true
}

func Upload(ctx context.Context, dialer Dialer, target UploadTarget, options Options) (Summary, error) {
	start := time.Now()
	var summary Summary
	if options.PartSize == 0 {
		options.PartSize = DefaultPartSize
	}
	if options.MaxRetries == 0 {
		options.MaxRetries = 4
	}
	size := int64(len(target.Data))
	if ctx == nil || dialer == nil {
		return summary, ErrLanes
	}
	if err := ctx.Err(); err != nil {
		return summary, err
	}
	if size == 0 {
		return summary, ErrSize
	}
	if options.PartSize < minPartSize || options.PartSize > maxPartSize || options.PartSize%1024 != 0 || maxPartSize%options.PartSize != 0 {
		return summary, ErrLanes
	}
	parts, lanes, err := transferPlan(size, options.PartSize, options.Lanes)
	if err != nil {
		return summary, err
	}
	if target.Parts != 0 && target.Parts != parts {
		return summary, ErrSize
	}
	summary.Parts = parts
	summary.Lanes = lanes
	hash := sha256.New()
	hash.Write(target.Data)
	summary.SHA256 = *(*[32]byte)(hash.Sum(nil))
	queue := newPartQueue(parts, size)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	routes := newFileRoutes(target.DC)
	for {
		err = runLanes(ctx, dialer, target.DC, lanes, func(ctx context.Context, state *laneState) error {
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				part := queue.claim()
				if part < 0 {
					return nil
				}
				startOffset := int64(part) * int64(options.PartSize)
				endOffset := startOffset + int64(options.PartSize)
				if endOffset > size {
					endOffset = size
				}
				chunk := target.Data[startOffset:endOffset]
				if err := retry(ctx, options, state, func() error {
					if sender, ok := state.client.(SizedPartUploader); ok {
						return sender.SaveSizedPart(ctx, UploadPart{FileID: target.FileID, Index: part, TotalParts: parts, FileSize: size, Data: chunk})
					}
					return state.client.SavePart(ctx, target.FileID, part, chunk)
				}); err != nil {
					return err
				}
				queue.complete(int64(len(chunk)), options.Progress)
			}
		})
		dc, migrate := fileMigration(err)
		if !migrate || !routes.accept(dc) {
			break
		}
		target.DC = dc
		queue.rewind()
	}
	summary.Uploaded = queue.count
	summary.Elapsed = time.Since(start)
	if err != nil {
		return summary, err
	}
	if !queue.finished() {
		return summary, ErrSize
	}
	return summary, nil
}

func Download(ctx context.Context, dialer Dialer, target DownloadTarget, options Options) ([]byte, Summary, error) {
	start := time.Now()
	var summary Summary
	if options.PartSize == 0 {
		options.PartSize = DefaultPartSize
	}
	if options.MaxRetries == 0 {
		options.MaxRetries = 4
	}
	if ctx == nil || dialer == nil {
		return nil, summary, ErrLanes
	}
	if err := ctx.Err(); err != nil {
		return nil, summary, err
	}
	if options.MaxResultBytes < 0 || target.Size > int64(math.MaxInt) || options.MaxResultBytes > 0 && target.Size > options.MaxResultBytes {
		return nil, summary, ErrSize
	}
	parts, lanes, err := transferPlan(target.Size, options.PartSize, options.Lanes)
	if err != nil {
		return nil, summary, err
	}
	summary.Parts = parts
	summary.Lanes = lanes
	out := make([]byte, target.Size)
	queue := newPartQueue(parts, target.Size)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	routes := newFileRoutes(target.DC)
	for {
		err = runLanes(ctx, dialer, target.DC, lanes, func(ctx context.Context, state *laneState) error {
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				part := queue.claim()
				if part < 0 {
					return nil
				}
				offset := int64(part) * int64(options.PartSize)
				limit := int32(options.PartSize)
				if offset+int64(limit) > target.Size {
					limit = int32(target.Size - offset)
				}
				var chunk []byte
				if err := retry(ctx, options, state, func() error {
					data, err := state.client.ReadPart(ctx, target.Ref, offset, limit)
					if err != nil {
						return err
					}
					if int32(len(data)) != limit {
						return ErrPart
					}
					chunk = data
					return nil
				}); err != nil {
					return err
				}
				copy(out[offset:offset+int64(limit)], chunk)
				queue.complete(int64(limit), options.Progress)
			}
		})
		dc, migrate := fileMigration(err)
		if !migrate || !routes.accept(dc) {
			break
		}
		target.DC = dc
		queue.rewind()
	}
	summary.Uploaded = queue.count
	summary.Elapsed = time.Since(start)
	if err != nil {
		return nil, summary, err
	}
	if !queue.finished() {
		return nil, summary, ErrSize
	}
	summary.SHA256 = sha256.Sum256(out)
	return out, summary, nil
}

type BufferFile struct {
	mu   sync.Mutex
	data map[int32][]byte
}

func NewBufferFile(_ int64) *BufferFile {
	return &BufferFile{data: make(map[int32][]byte)}
}

func (b *BufferFile) Bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	size := 0
	var parts int32
	for ; ; parts++ {
		chunk, ok := b.data[parts]
		if !ok {
			break
		}
		size += len(chunk)
	}
	out := make([]byte, 0, size)
	for part := int32(0); part < parts; part++ {
		out = append(out, b.data[part]...)
	}
	return out
}

func (b *BufferFile) Parts() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.data)
}

func (b *BufferFile) save(part int32, data []byte) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, exists := b.data[part]; exists {
		if bytes.Equal(b.data[part], data) {
			return nil
		}
		return ErrPart
	}
	b.data[part] = append([]byte(nil), data...)
	return nil
}
