package tgdial

import (
	"errors"
	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/turbo"
	"sync/atomic"
	"testing"
)

func TestProbeAcceptsOnlyFileRoutesOrPositiveAcks(t *testing.T) {
	rpc := func(code int32, msg string) tl.Dynamic {
		return tl.Dynamic{Name: "rpc_error", Fields: map[string]any{"error_code": code, "error_message": msg}}
	}
	for _, tc := range []struct {
		name  string
		reply tl.Dynamic
		want  int32
		rpc   string
		part  bool
	}{
		{"stored", tl.Dynamic{Name: "boolTrue"}, 2, "", false}, {"not_stored", tl.Dynamic{Name: "boolFalse"}, 0, "", true},
		{"file_move", rpc(303, "FILE_MIGRATE_4"), 4, "", false}, {"account_move", rpc(303, "USER_MIGRATE_4"), 0, "USER_MIGRATE_4", false}, {"wrong_code", rpc(400, "FILE_MIGRATE_4"), 0, "FILE_MIGRATE_4", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lane := wireLane(t, tc.reply)
			d := New(lane.connection, 7, []byte("test"), nil, Options{SourceDC: 2})
			dc, err := d.ResolveFileDC(t.Context())
			if dc != tc.want {
				t.Errorf("dc=%d want %d", dc, tc.want)
			}
			if tc.part {
				if !errors.Is(err, turbo.ErrPart) {
					t.Errorf("ack error %v", err)
				}
				return
			}
			if tc.rpc != "" {
				var r *client.RPCError
				if !errors.As(err, &r) || r.Message != tc.rpc {
					t.Errorf("rpc %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
func TestUnknownSourceDCUsesCurrentInsteadOfGeographicNearest(t *testing.T) {
	for _, tc := range []struct {
		name     string
		actual   int32
		explicit int32
		want     int32
		calls    int32
	}{{"discovered", 4, 0, 4, 1}, {"configured", 4, 2, 2, 0}, {"invalid_result", 0, 0, 0, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			var lookups, probes atomic.Int32
			c := fileHandler(t, func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "upload.saveFilePart":
					probes.Add(1)
					return wireObject("boolTrue", nil)
				case "help.getNearestDc":
					lookups.Add(1)
					return wireObject("nearestDc", map[string]any{"country": "ZZ", "this_dc": tc.actual, "nearest_dc": int32(5)})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			}).connection
			d := New(c, 7, []byte("fixture"), nil, Options{SourceDC: tc.explicit})
			defer d.Close()
			n := 2
			if tc.want == 0 {
				n = 1
			}
			for range n {
				got, e := d.ResolveFileDC(t.Context())
				if got != tc.want || (tc.want == 0 && !errors.Is(e, client.ErrResultShape)) || (tc.want > 0 && e != nil) {
					t.Fatal(got, e)
				}
			}
			if probes.Load() != int32(n) || lookups.Load() != tc.calls {
				t.Fatal(probes.Load(), lookups.Load())
			}
		})
	}
}
