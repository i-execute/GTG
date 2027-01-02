package schema

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestRuntimeSnapshotOwnership(t *testing.T) {
	s := builtinForTest(t)
	r := NewRuntime(ModeTrack, s, 100, false)
	c := &Accepted{Schema: s, Layer: 101, Report: Report{Warnings: []string{"ok"}}, Meta: DesktopMeta{Files: map[string]DesktopFileMeta{"api.tl": {SHA256: "pinned"}}}}
	if err := r.Adopt(c); err != nil {
		t.Fatal(err)
	}
	c.Layer = 1
	c.Report.Warnings[0] = "changed"
	delete(c.Meta.Files, "api.tl")
	got := r.Current()
	if got.Layer != 101 || got.Report.Warnings[0] != "ok" || got.Meta.Files["api.tl"].SHA256 != "pinned" {
		t.Fatal("adopt retained mutable caller metadata", got)
	}
	got.Layer = 75
	got.Report.Warnings[0] = "changed"
	delete(got.Meta.Files, "api.tl")
	if n := r.Current(); n.Layer != 101 || n.Report.Warnings[0] != "ok" || n.Meta.Files["api.tl"].SHA256 != "pinned" {
		t.Fatal("Current exposed mutable metadata", n)
	}
	r.Builtin().Layer = 10
	r.ResetToBuiltin()
	if r.Current().Layer != 100 {
		t.Fatal("builtin leaked")
	}
}
func TestRuntimeNilReceiverAdopt(t *testing.T) {
	var r *Runtime
	if err := r.Adopt(nil); !errors.Is(err, ErrValidate) {
		t.Fatalf("err %v", err)
	}
	if err := r.AdoptValidated(nil, Report{}, DesktopMeta{}); !errors.Is(err, ErrValidate) {
		t.Fatalf("err %v", err)
	}
}
func TestRuntimeParallelAdoptionIsMonotonic(t *testing.T) {
	s := builtinForTest(t)
	for round := 0; round < 10; round++ {
		r := NewRuntime(ModeTrack, s, 100, false)
		var wg sync.WaitGroup
		start := make(chan struct{})
		for i := 1; i <= 32; i++ {
			layer := 100 + i
			wg.Add(1)
			go func() { defer wg.Done(); <-start; _ = r.Adopt(&Accepted{Schema: s, Layer: layer}) }()
		}
		close(start)
		wg.Wait()
		if got := r.Current().Layer; got != 132 {
			t.Fatalf("downgraded to layer %d despite active 132", got)
		}
	}
}
func TestResolveCanonicalModeAndCancelledFallback(t *testing.T) {
	a, err := Resolve(context.Background(), ResolveOptions{Mode: Mode(" PINNED ")})
	if err != nil || a.Schema != Builtin() {
		t.Fatal("valid pinned alias rejected", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, m := range []Mode{ModePinned, ModeOffline, ModeTrack} {
		_, err = Resolve(ctx, ResolveOptions{Mode: m, Fallback: true})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("mode %s returned %v", m, err)
		}
	}
}
