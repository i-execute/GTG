package tgdial

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/turbo"
)

func wireLane(t *testing.T, reply tl.Dynamic) *fileClient {
	t.Helper()
	return fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
		switch q.Name {
		case "upload.saveFilePart", "upload.getFile":
			return schema.Builtin().Encode(reply)
		}
		return bootstrap.FakeDefaultResult(q.Name)
	})
}

func fileHandler(t *testing.T, handler bootstrap.FakeHandler) *fileClient {
	t.Helper()
	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i + 1)
	}
	salt := [8]byte{5}
	s, e := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt, Handler: handler})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = s.Close() })
	c, e := client.Dial(t.Context(), client.Config{Endpoint: s.Addr(), Transport: client.Intermediate, AuthKey: key, ServerSalt: salt, APIID: 7, APIHash: []byte("fixture"), DeviceModel: "test", SystemVersion: "test", AppVersion: "test", Language: "en"})
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { _ = c.Close() })
	return &fileClient{connection: c}
}

func TestFilePartRequiresPositiveAcknowledgement(t *testing.T) {
	for _, name := range []string{"boolTrue", "boolFalse"} {
		t.Run(name, func(t *testing.T) {
			lane := wireLane(t, tl.Dynamic{Name: name})
			e := lane.SavePart(t.Context(), 7, 0, []byte{1})
			if name == "boolTrue" && e != nil || name == "boolFalse" && !errors.Is(e, turbo.ErrPart) {
				t.Fatalf("%s ack: %v", name, e)
			}
		})
	}
}

func TestFileRPCMapsOnlyFileRoutes(t *testing.T) {
	ref, e := DocumentRef(1, 2, nil)
	if e != nil {
		t.Fatal(e)
	}
	for _, method := range []string{"upload", "download"} {
		for _, tc := range []struct {
			name string
			code int32
			dc   int32
		}{{"FILE_MIGRATE_4", 303, 4}, {"USER_MIGRATE_4", 303, 0}, {"FILE_MIGRATE_4", 400, 0}, {"FILE_MIGRATE_0", 303, 0}} {
			t.Run(method+"/"+tc.name, func(t *testing.T) {
				lane := wireLane(t, tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": tc.code, "error_message": tc.name}})
				var err error
				if method == "upload" {
					err = lane.SavePart(context.Background(), 7, 0, []byte{1})
				} else {
					_, err = lane.ReadPart(t.Context(), ref, 0, 4096)
				}
				var rpc *client.RPCError
				var move turbo.MigrateError
				if !errors.As(err, &rpc) || rpc.Code != int(tc.code) || rpc.Message != tc.name {
					t.Fatalf("RPC details lost: %v", err)
				}
				ok := errors.As(err, &move)
				if ok != (tc.dc != 0) || ok && move.DC != tc.dc {
					t.Fatalf("route=%v,%d err=%v", ok, move.DC, err)
				}
			})
		}
	}
}

func TestWireFloodWaitPreservesTimingAndRPC(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int32
		secs int
	}{{"FLOOD_WAIT_3", 420, 3}, {"FLOOD_PREMIUM_WAIT_9", 420, 9}, {"FLOOD_WAIT_3", 400, 0}, {"SOME_FAILURE", 420, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			l := wireLane(t, tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": tc.code, "error_message": tc.name}})
			err := l.SavePart(t.Context(), 7, 0, []byte{9})
			var wait turbo.FloodError
			var rpc *client.RPCError
			if !errors.As(err, &rpc) || rpc.Code != int(tc.code) || rpc.Message != tc.name {
				t.Fatal(err)
			}
			matched := errors.As(err, &wait)
			if matched != (tc.secs > 0) || matched && wait.Wait != time.Duration(tc.secs)*time.Second {
				t.Fatalf("wait=%v,%v err=%v", matched, wait.Wait, err)
			}
		})
	}
}
