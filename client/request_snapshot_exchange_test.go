package client

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

type schemaQueueContext struct {
	context.Context
	once   sync.Once
	queued chan struct{}
	resume chan struct{}
}

func (c *schemaQueueContext) Done() <-chan struct{} {
	c.once.Do(func() {
		close(c.queued)
		select {
		case <-c.resume:
		case <-c.Context.Done():
		}
	})
	return c.Context.Done()
}

func TestWaitingFileRequestRechecksSchemaAfterPublication(t *testing.T) {
	for _, mode := range []string{"remove", "remove_then_restore"} {
		t.Run(mode, func(t *testing.T) {
			var files atomic.Int32
			_, x, _ := startFakeClient(t, func(q tl.Dynamic) ([]byte, error) {
				if q.Name == "upload.saveFilePart" {
					files.Add(1)
					return schema.Builtin().Encode(tl.Dynamic{Name: "boolTrue"})
				}
				return bootstrap.FakeDefaultResult(q.Name)
			})
			wall, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if _, e := x.GetConfig(wall); e != nil {
				t.Fatal(e)
			}
			a := x.ActiveSnapshot()
			req, e := views.UploadSaveFilePart(a.Registry, 1, 1, []byte{7})
			if e != nil {
				t.Fatal(e)
			}
			ds := a.Schema.Declarations()
			filtered := ds[:0]
			for _, d := range ds {
				if d.Name != req.Plan().Name {
					filtered = append(filtered, d)
				}
			}
			b, e := tl.Build(filtered)
			if e != nil {
				t.Fatal(e)
			}
			// The caller-owned context is the operation gate: no fake network clock or
			// production instrumentation. Its first Done lookup happens after encoding.
			saved := x.lifetime
			x.lifetime = nil
			defer func() { x.lifetime = saved }()
			qctx := &schemaQueueContext{Context: wall, queued: make(chan struct{}), resume: make(chan struct{})}
			done := make(chan error, 1)
			go func() { _, e := x.CallObject(qctx, req); done <- e }()
			select {
			case <-qctx.queued:
			case <-wall.Done():
				t.Fatal(wall.Err())
			}
			if e = x.SetSchema(b, a.Layer+1); e != nil {
				t.Fatal(e)
			}
			mid := x.ActiveSnapshot()
			if mid.Epoch <= a.Epoch {
				t.Fatal("epoch did not advance")
			}
			if mode == "remove_then_restore" {
				if e = x.SetSchema(a.Schema, a.Layer); e != nil {
					t.Fatal(e)
				}
				last := x.ActiveSnapshot()
				if last.Epoch <= mid.Epoch || last.Layer != a.Layer {
					t.Fatalf("epoch reuse: %d %d %d", a.Epoch, mid.Epoch, last.Epoch)
				}
			}
			close(qctx.resume)
			e = <-done
			if mode == "remove" {
				if !errors.Is(e, ErrParam) || files.Load() != 0 {
					t.Fatal("obsolete file request reached wire", e, files.Load())
				}
				if e = x.SetSchema(a.Schema, a.Layer); e != nil {
					t.Fatal(e)
				}
				_, e = x.CallObject(wall, req)
			}
			if e != nil || files.Load() != 1 {
				t.Fatal("restored method did not reach wire exactly once", e, files.Load())
			}
		})
	}
}
