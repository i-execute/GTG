package tgdial

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/turbo"
)

func TestNativeFileLaneInheritsRunningPrimarySchema(t *testing.T) {
	base := schema.Builtin()
	var current atomic.Pointer[tl.Schema]
	current.Store(base)
	var gets atomic.Int32
	key := bytes.Repeat([]byte{22}, 256)
	salt := [8]byte{12}
	server, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: func(q tl.Dynamic) ([]byte, error) {
		switch q.Name {
		case "auth.exportAuthorization":
			return current.Load().Encode(tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": int32(400), "error_message": "DC_ID_INVALID"}})
		case "upload.getFile":
			gets.Add(1)
			return current.Load().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": []byte("document")}})
		default:
			return bootstrap.FakeDefaultResult(q.Name)
		}
	}})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = server.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	primary, e := client.Dial(ctx, client.Config{Endpoint: server.Addr(), Transport: client.Intermediate, AuthKey: key, ServerSalt: salt, DC: 2, APIID: 7, APIHash: []byte("fixture"), DeviceModel: "test", SystemVersion: "test", AppVersion: "test", Language: "en"})
	if e != nil {
		t.Fatal(e)
	}
	defer primary.Close()
	d := New(primary, 7, []byte("fixture"), map[int32]string{2: server.Addr()}, Options{SourceDC: 2, FallbackKey: key, SourceSalt: salt})
	defer d.Close()
	for i, id := range []uint32{0x71234501, 0x71234502} {
		decls := base.Declarations()
		for j := range decls {
			if decls[j].Name == "inputDocumentFileLocation" {
				decls[j].Constructor = id
			}
		}
		next, e := tl.Build(decls)
		if e != nil {
			t.Fatal(e)
		}
		current.Store(next)
		server.SetSchema(next)
		if e = primary.SetSchema(next, schema.BuiltinLayer()+i+1); e != nil {
			t.Fatal(e)
		}
		ref, e := DocumentRefWithRegistry(primary.ActiveRegistry(), 1, 7, []byte{9})
		if e != nil || binary.LittleEndian.Uint32(ref) != id {
			t.Fatal(e)
		}
		fc, e := d.DialFileDC(ctx, 2)
		if e != nil {
			t.Fatal(e)
		}
		l := fc.(*fileClient)
		if l.connection.ActiveRegistry() != primary.ActiveRegistry() || l.connection.ActiveLayer() != primary.ActiveLayer() {
			t.Fatal("not using the source's compiled schema")
		}
		got, e := fc.ReadPart(ctx, ref, 0, 8)
		if e != nil || string(got) != "document" {
			t.Fatal(string(got), e)
		}
		raw, _ := schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
		for _, wrong := range [][]byte{{1, 2, 3, 4}, raw} {
			if _, e := fc.ReadPart(ctx, wrong, 0, 8); !errors.Is(e, turbo.ErrPart) {
				t.Fatal(e)
			}
		}
		_ = fc.Close()
	}
	if gets.Load() != 2 {
		t.Fatal(gets.Load())
	}
}
