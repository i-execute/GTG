package turbo

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"sync"
	"testing"
	"time"

	"go.uber.org/goleak"
)

type fakeFile struct {
	mu        sync.Mutex
	partLen   int64
	parts     map[int32][]byte
	failures  map[int32]int
	flood     time.Duration
	short     bool
	duplicate bool
	migrate   map[int32]int32
	slow      map[int32]time.Duration
}

func newFakeFile() *fakeFile {
	return &fakeFile{
		parts:    make(map[int32][]byte),
		failures: make(map[int32]int),
		migrate:  make(map[int32]int32),
		slow:     make(map[int32]time.Duration),
	}
}

type fakeClient struct{ file *fakeFile }

func (c *fakeClient) SavePart(ctx context.Context, fileID int64, part int32, data []byte) error {
	c.file.mu.Lock()
	defer c.file.mu.Unlock()
	if wait, ok := c.file.slow[part]; ok && wait > 0 {
		c.file.slow[part] = 0
		c.file.mu.Unlock()
		time.Sleep(wait)
		c.file.mu.Lock()
	}
	if part == 0 && c.file.partLen == 0 {
		c.file.partLen = int64(len(data))
	}
	if target, ok := c.file.migrate[part]; ok {
		delete(c.file.migrate, part)
		return MigrateError{DC: target}
	}
	if c.file.flood > 0 {
		wait := c.file.flood
		c.file.flood = 0
		return FloodError{Wait: wait}
	}
	if c.file.failures[part] > 0 {
		c.file.failures[part]--
		return errors.New("transient")
	}
	if err := c.file.saveLocked(part, data); err != nil {
		return err
	}
	if c.file.duplicate {
		return c.file.saveLocked(part, data)
	}
	return nil
}

func (c *fakeClient) ReadPart(ctx context.Context, ref []byte, offset int64, limit int32) ([]byte, error) {
	c.file.mu.Lock()
	defer c.file.mu.Unlock()
	part := int32(offset / int64(limit))
	if c.file.partLen > 0 {
		part = int32(offset / c.file.partLen)
	}
	data, ok := c.file.parts[part]
	if !ok {
		return nil, errors.New("missing part")
	}
	if c.file.failures[part] > 0 {
		c.file.failures[part]--
		return nil, errors.New("transient")
	}
	if c.file.short {
		return data[:len(data)-1], nil
	}
	return append([]byte(nil), data...), nil
}

func (c *fakeClient) Close() error { return nil }

func (f *fakeFile) saveLocked(part int32, data []byte) error {
	if existing, ok := f.parts[part]; ok {
		if bytes.Equal(existing, data) {
			return nil
		}
		return ErrPart
	}
	f.parts[part] = append([]byte(nil), data...)
	return nil
}

type fakeDialer struct {
	file *fakeFile
}

func (d *fakeDialer) DialFileDC(ctx context.Context, dc int32) (FileClient, error) {
	return &fakeClient{file: d.file}, nil
}

func payload(size int) []byte {
	out := make([]byte, size)
	for index := range out {
		out[index] = byte(index * 7)
	}
	return out
}

func TestTurboRoundTrip(t *testing.T) {
	defer goleak.VerifyNone(t)
	data := payload(600_000)
	file := newFakeFile()
	dialer := &fakeDialer{file: file}
	var last int64
	options := Options{Lanes: 4, PartSize: 64 * 1024, MaxRetries: 3, MaxFlood: time.Second, Progress: func(done, total int64) { last = done }}
	summary, err := Upload(context.Background(), dialer, UploadTarget{DC: 2, FileID: 9, Data: data}, options)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Lanes != 4 || summary.Uploaded != int64(len(data)) || last != int64(len(data)) {
		t.Fatalf("upload summary %+v last %d", summary, last)
	}
	if summary.SHA256 != sha256.Sum256(data) {
		t.Fatal("upload digest mismatch")
	}
	got, down, err := Download(context.Background(), dialer, DownloadTarget{DC: 2, Ref: []byte{9}, Size: int64(len(data))}, options)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, data) || down.SHA256 != summary.SHA256 {
		t.Fatal("download mismatch")
	}
}

func TestTurboLossyAndSlowAndDuplicate(t *testing.T) {
	defer goleak.VerifyNone(t)
	data := payload(300_000)
	file := newFakeFile()
	file.failures[1] = 2
	file.failures[3] = 1
	file.slow[2] = 30 * time.Millisecond
	file.duplicate = true
	dialer := &fakeDialer{file: file}
	options := Options{Lanes: 3, PartSize: 32 * 1024, MaxRetries: 4, MaxFlood: time.Second}
	summary, err := Upload(context.Background(), dialer, UploadTarget{DC: 2, FileID: 1, Data: data}, options)
	if err != nil {
		t.Fatal(err)
	}
	if summary.SHA256 != sha256.Sum256(data) {
		t.Fatal("digest mismatch")
	}
}

func TestTurboFloodWait(t *testing.T) {
	defer goleak.VerifyNone(t)
	file := newFakeFile()
	file.flood = 10 * time.Millisecond
	dialer := &fakeDialer{file: file}
	data := payload(20_000)
	options := Options{Lanes: 1, PartSize: 8 * 1024, MaxRetries: 3, MaxFlood: time.Second}
	if _, err := Upload(context.Background(), dialer, UploadTarget{DC: 2, FileID: 1, Data: data}, options); err != nil {
		t.Fatal(err)
	}
	file2 := newFakeFile()
	file2.flood = 2 * time.Second
	dialer2 := &fakeDialer{file: file2}
	if _, err := Upload(context.Background(), dialer2, UploadTarget{DC: 2, FileID: 1, Data: data}, options); !errors.Is(err, ErrFloodWait) {
		t.Fatalf("flood cap not enforced: %v", err)
	}
}

func TestTurboWrongSizeAndConflict(t *testing.T) {
	defer goleak.VerifyNone(t)
	file := newFakeFile()
	file.short = true
	dialer := &fakeDialer{file: file}
	data := payload(40_000)
	options := Options{Lanes: 2, PartSize: 16 * 1024, MaxRetries: 1, MaxFlood: time.Second}
	if _, err := Upload(context.Background(), dialer, UploadTarget{DC: 2, FileID: 1, Data: data}, options); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Download(context.Background(), dialer, DownloadTarget{DC: 2, Ref: []byte{1}, Size: int64(len(data))}, options); !errors.Is(err, ErrPart) {
		t.Fatalf("short read accepted: %v", err)
	}
	conflict := newFakeFile()
	conflict.saveLocked(0, []byte("alien"))
	dialerC := &fakeDialer{file: conflict}
	if _, err := Upload(context.Background(), dialerC, UploadTarget{DC: 2, FileID: 1, Data: payload(20_000)}, options); err == nil {
		t.Fatal("conflicting duplicate part accepted")
	}
}

func TestTurboMigrateAndCancel(t *testing.T) {
	defer goleak.VerifyNone(t)
	file := newFakeFile()
	file.migrate[0] = 4
	dialer := &fakeDialer{file: file}
	data := payload(50_000)
	options := Options{Lanes: 2, PartSize: 16 * 1024, MaxRetries: 3, MaxFlood: time.Second}
	summary, err := Upload(context.Background(), dialer, UploadTarget{DC: 2, FileID: 1, Data: data}, options)
	if err != nil {
		t.Fatal(err)
	}
	if summary.SHA256 != sha256.Sum256(data) {
		t.Fatal("migrate path corrupted data")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Upload(ctx, dialer, UploadTarget{DC: 2, FileID: 1, Data: data}, options); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel ignored: %v", err)
	}
}
