package client

import (
	"bytes"
	"context"
	"errors"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/tlpack"
)

func TestUploadDeclaredReaderWindow(t *testing.T) {
	gate := make(chan struct{})
	close(gate)
	plan, _ := builtinSnapshot().Registry.PlanByName("boolTrue")
	dial := func(context.Context, Config) (RPCSession, error) {
		return &budgetTestSession{gate: gate, ack: tlpack.NewObject(plan)}, nil
	}
	primary, err := NewManaged(managedConfig(), dial, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	for _, size := range []int64{1, 1024, 1025, 4096, 4097} {
		const suffix = 193
		source := bytes.NewReader(make([]byte, size+suffix))
		got, err := TurboUpload(context.Background(), primary, "entry", source, size, TransferOptions{PartSize: 1024, ConnectionsPerDC: 1, Dialer: dial})
		if err != nil || got.Size != size || source.Len() != suffix {
			t.Fatalf("size=%d: result=%v, err=%v, unread=%d", size, got, err, source.Len())
		}
	}
}

func TestDownloadSizeCoverage(t *testing.T) {
	for _, tc := range []struct {
		size, end, eof, n int64
		valid             bool
	}{
		{-1, 0, 0, 0, true}, {-1, 4099, 4099, 4099, true}, {8192, 8192, -1, 8192, true},
		{-1, 8192, 4096, 8192, false}, {-1, 8192, 8192, 4096, false}, {4096, 3, -1, 3, false},
	} {
		got, err := completedDownloadSize(tc.size, tc.end, tc.eof, tc.n)
		if tc.valid && (err != nil || got != tc.end) || !tc.valid && !errors.Is(err, ErrTransfer) {
			t.Fatalf("%+v => %d, %v", tc, got, err)
		}
	}
}

func TestDownloadNegotiatesCDNCapability(t *testing.T) {
	for _, capable := range []bool{false, true} {
		var requests atomic.Int32
		_, m := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
			if req.Name != "upload.getFile" {
				return bootstrap.FakeDefaultResult(req.Name)
			}
			if flag, _ := req.Fields["cdn_supported"].(bool); flag != capable {
				t.Errorf("getFile capability %v, want %v", flag, capable)
			}
			offset := req.Fields["offset"].(int64)
			data := make([]byte, 4096)
			if offset != 0 {
				data = data[:1]
			}
			requests.Add(1)
			return schema.Builtin().Encode(tl.Dynamic{Name: "upload.file", Fields: map[string]any{"type": tl.Dynamic{Name: "storage.filePartial"}, "mtime": int32(1), "bytes": data}})
		}, nil)
		loc, e := views.InputDocumentFileLocation(m.ActiveRegistry(), 1, 1, nil, "")
		if e != nil {
			t.Fatal(e)
		}
		opts := TransferOptions{PartSize: 4096, ConnectionsPerDC: 1}
		if capable {
			opts.CDNResolver = func(context.Context, Config, int) (Config, error) {
				return Config{}, errors.New("unexpected CDN negotiation")
			}
		}
		res, e := TurboDownload(context.Background(), m, loc, 4097, &sliceWriterAt{}, opts)
		if e != nil || res.Size != 4097 || requests.Load() != 2 {
			t.Fatalf("cdn=%v: %v %v", capable, res, e)
		}
	}
}
