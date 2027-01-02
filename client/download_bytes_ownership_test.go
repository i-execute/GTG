package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"testing"

	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func TestBufferedSinglePartOutputIsOwnedBeforeProgress(t *testing.T) {
	reg := new(Managed).ActiveRegistry()
	loc, e := views.InputDocumentFileLocation(reg, 1, 2, nil, "")
	if e != nil {
		t.Fatal(e)
	}
	fileType, e := reg.Build("storage.filePartial", nil)
	if e != nil {
		t.Fatal(e)
	}
	data := bytes.Repeat([]byte{0x2a}, 4096)
	want := bytes.Clone(data)
	file, e := reg.Build("upload.file", map[string]tlpack.Value{"type": tlpack.VObject(fileType), "mtime": tlpack.VInt32(42), "bytes": tlpack.BorrowBytes(data)})
	if e != nil {
		t.Fatal(e)
	}
	start := make(chan struct{})
	close(start)
	m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
		return &budgetTestSession{gate: start, ack: file}, nil
	}, nil, RetryPolicy{})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	progress := 0
	out, r, e := TurboDownloadBytes(t.Context(), m, loc, int64(len(data)), TransferOptions{PartSize: 4096, OnProgress: func(n, total int64) {
		progress++
		if n != total {
			t.Error(n, total)
		}
		clear(data)
	}})
	if e != nil || r == nil || !bytes.Equal(out, want) || r.SHA256 != sha256.Sum256(want) || progress != 1 {
		t.Fatalf("size=%d progress=%d err=%v", len(out), progress, e)
	}
	out[0] = 0xff
	if data[0] == 0xff {
		t.Fatal("output aliases borrowed response")
	}
}
