package client

import (
	"context"
	"encoding/binary"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestManagedDynamicOnlyResultShapes(t *testing.T) {
	const big = int64(9007199254740993)
	for _, tc := range []struct {
		name, expr string
		answer     tl.Dynamic
		want       any
		invalid    bool
	}{
		{"long", "long", tl.Dynamic{Name: "long", Fields: map[string]any{"value": big}}, big, false},
		{"empty", "Vector<User>", tl.Dynamic{Name: "Vector<User>", Fields: map[string]any{"items": []any{}}}, []any{}, false},
		{"vector", "Vector<long>", tl.Dynamic{Name: "Vector<long>", Fields: map[string]any{"items": []any{big, int64(-1)}}}, []any{big, int64(-1)}, false},
		{"bad", "long", tl.Dynamic{Name: "string", Fields: map[string]any{"value": "no"}}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			m, e := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
				return &fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) { calls++; return tc.answer, nil }}, nil
			}, nil, RetryPolicy{MaxAttempts: 3})
			if e != nil {
				t.Fatal(e)
			}
			defer m.Close()
			reg, e := tlpack.Compile([]tl.Declaration{{Name: "test.result", Constructor: 0x00112235, Function: true, Result: tc.expr}})
			if e != nil {
				t.Fatal(e)
			}
			req, e := reg.Build("test.result", nil)
			if e != nil {
				t.Fatal(e)
			}
			out, e := m.CallObject(t.Context(), req)
			if calls != 1 {
				t.Errorf("calls=%d", calls)
			}
			if tc.invalid {
				if !errors.Is(e, ErrResultShape) {
					t.Fatal(e)
				}
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			got, ok := tlpack.ValueToAny(out.Value())
			if !ok || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("value=%#v", got)
			}
			dyn := out.Dynamic()
			if val, ok := dyn.Fields["value"]; ok {
				if dyn.Name != tc.expr || !reflect.DeepEqual(val, tc.want) {
					t.Fatal(dyn)
				}
			} else if items, ok := dyn.Fields["items"]; !ok || !reflect.DeepEqual(items, tc.want) {
				t.Fatal(dyn)
			}
		})
	}
}

func TestManagedDoesNotReplayRejectedRPCResult(t *testing.T) {
	var count atomic.Int32
	header, found := schema.Builtin().Header("nearestDc")
	if !found {
		t.Fatal("nearestDc missing")
	}
	_, m := startFakeManaged(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "help.getNearestDc" {
			count.Add(1)
			return binary.LittleEndian.AppendUint32(nil, header.Constructor), nil
		}
		return bootstrap.FakeDefaultResult(req.Name)
	}, nil)
	for _, call := range []func() error{
		func() error { _, e := m.Call(t.Context(), tl.Dynamic{Name: "help.getNearestDc"}); return e },
		func() error { _, e := m.InvokeObject(t.Context(), "help.getNearestDc", nil); return e },
	} {
		prev := count.Load()
		if e := call(); !errors.Is(e, ErrResultShape) || !errors.Is(e, ErrRPC) {
			t.Fatalf("result shape: %v", e)
		}
		if n := count.Load() - prev; n != 1 {
			t.Fatalf("replayed request %d times", n)
		}
	}
}
