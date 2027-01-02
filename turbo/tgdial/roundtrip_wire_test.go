package tgdial

import (
	"bytes"
	"context"
	"crypto/sha256"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/turbo"
	"sync"
	"testing"
	"time"
)

func TestDialerRoundTripIndependentFileLanes(t *testing.T) {
	const dc = 2
	const part = 4096
	fixed := bytes.Repeat([]byte{77}, 256)
	salt := [8]byte{11}
	var mu sync.Mutex
	parts := map[int32][]byte{}
	saves, gets, exports := 0, 0, 0
	encode := func(name string, fields map[string]any) ([]byte, error) {
		return schema.Builtin().Encode(tl.Dynamic{Name: name, Fields: fields})
	}
	server, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: fixed, Salt: salt, Handler: func(q tl.Dynamic) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		switch q.Name {
		case "auth.exportAuthorization":
			exports++
			return encode("rpc_error", map[string]any{"error_code": int32(400), "error_message": "DC_ID_INVALID"})
		case "upload.saveFilePart":
			saves++
			parts[q.Fields["file_part"].(int32)] = bytes.Clone(q.Fields["bytes"].([]byte))
			return encode("boolTrue", nil)
		case "upload.getFile":
			gets++
			off := q.Fields["offset"].(int64)
			lim := int64(q.Fields["limit"].(int32))
			if off%4096 != 0 || lim <= 0 || lim%4096 != 0 || 1048576%lim != 0 || off/1048576 != (off+lim-1)/1048576 {
				return encode("rpc_error", map[string]any{"error_code": int32(400), "error_message": "LIMIT_INVALID"})
			}
			content := parts[int32(off/part)]
			return encode("upload.file", map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": content})
		}
		return bootstrap.FakeDefaultResult(q.Name)
	}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = server.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	primary, e := client.Dial(ctx, client.Config{Endpoint: server.Addr(), Transport: client.Intermediate, AuthKey: fixed, ServerSalt: salt, DC: dc, APIID: 7, APIHash: []byte("fixture"), DeviceModel: "test", SystemVersion: "test", AppVersion: "test", Language: "en"})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = primary.Close() })
	routes := map[int32]string{dc: server.Addr()}
	providedKey := bytes.Clone(fixed)
	d := New(primary, 7, []byte("fixture"), routes, Options{SourceDC: dc, FallbackKey: providedKey, SourceSalt: salt})
	delete(routes, dc)
	clear(providedKey)
	payload := make([]byte, part*3+13)
	for i := range payload {
		payload[i] = byte((i*37 + 5) % 179)
	}
	opts := turbo.Options{Lanes: 3, PartSize: part, MaxRetries: 1, MaxResultBytes: int64(len(payload))}
	upload, e := turbo.Upload(ctx, d, turbo.UploadTarget{DC: dc, FileID: 7, Data: payload}, opts)
	if e != nil || upload.Uploaded != int64(len(payload)) {
		t.Fatal(upload, e)
	}
	ref, e := DocumentRefWithRegistry(primary.ActiveRegistry(), 1, 2, []byte{3})
	if e != nil {
		t.Fatal(e)
	}
	out, download, e := turbo.Download(ctx, d, turbo.DownloadTarget{DC: dc, Ref: ref, Size: int64(len(payload))}, opts)
	if e != nil || !bytes.Equal(out, payload) || download.SHA256 != sha256.Sum256(payload) || download.Parts != 4 {
		t.Fatalf("download=%+v bytes=%d error=%v", download, len(out), e)
	}
	if e := primary.PingContext(ctx, 9); e != nil {
		t.Fatal("primary connection no longer usable:", e)
	}
	mu.Lock()
	defer mu.Unlock()
	if saves != 4 || gets != 4 || exports != 6 {
		t.Fatalf("saves %d, gets %d, exports %d", saves, gets, exports)
	}
}
