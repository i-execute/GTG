package client

import (
	"bytes"
	"context"
	"errors"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestHomeTransferBorrowsOneMainAndKeepsItOpen(t *testing.T) {
	var dials, extra atomic.Int32
	gate := make(chan struct{})
	close(gate)
	ack, _ := builtinSnapshot().Registry.PlanByName("boolTrue")
	cfg := managedConfig()
	cfg.DC = 2
	primary, err := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) {
		dials.Add(1)
		return &budgetTestSession{gate: gate, ack: tlpack.NewObject(ack)}, nil
	}, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	for _, target := range []int{0, 2} {
		payload := bytes.Repeat([]byte{0x12}, 32*1024)
		opts := TransferOptions{PartSize: 1024, TargetDC: target, ConnectionsPerDC: 16, InFlightPerConnection: 2, Dialer: func(context.Context, Config) (RPCSession, error) { extra.Add(1); return nil, ErrTransfer }}
		res, e := TurboUpload(t.Context(), primary, "example.bin", bytes.NewReader(payload), int64(len(payload)), opts)
		if e != nil || res == nil || res.Parts != 32 {
			t.Fatal(res, e)
		}
	}
	if err = primary.Ping(t.Context(), 42); err != nil || dials.Load() != 1 || extra.Load() != 0 {
		t.Fatalf("dials=%d extra=%d ping=%v", dials.Load(), extra.Load(), err)
	}
}

func TestForeignTransferRequiresDistinctKeyAndExplicitRoute(t *testing.T) {
	for _, tc := range []string{"same_key", "wrong_dc", "missing_key", "lost_proxy", "lost_ws", "cdn"} {
		t.Run(tc, func(t *testing.T) {
			var dials atomic.Int32
			cfg := managedConfig()
			cfg.DC = 2
			if tc == "lost_proxy" {
				cfg.Proxy = &ProxyConfig{Address: "proxy.invalid", Secret: []byte("synthetic")}
			}
			if tc == "lost_ws" {
				cfg.WS = &WSConfig{DC: 2}
			}
			primary, e := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) { dials.Add(1); return nil, ErrTransfer }, nil, RetryPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			defer primary.Close()
			opts := TransferOptions{DCResolver: func(_ context.Context, c Config, dc int) (Config, error) {
				c.DC = dc
				c.AuthKey = bytes.Repeat([]byte{0x22}, 256)
				switch tc {
				case "same_key":
					c.AuthKey = cfg.AuthKey
				case "wrong_dc":
					c.DC = 5
				case "missing_key":
					c.AuthKey = nil
				case "lost_proxy":
					c.Proxy = nil
				case "lost_ws":
					c.WS = nil
				case "cdn":
					c.cdnOnly = true
				}
				return c, nil
			}}
			pool, _, e := openLanePool(t.Context(), primary, 4, opts)
			if pool != nil || !errors.Is(e, ErrTransfer) || dials.Load() != 0 {
				t.Fatal(pool, e, dials.Load())
			}
		})
	}
}

func TestFileAuthorizationImportIsNotRepeatedAfterLostReply(t *testing.T) {
	var imports atomic.Int32
	opts := TransferOptions{ConnectionsPerDC: 4, Retry: RetryPolicy{MaxAttempts: 5}, Dialer: func(context.Context, Config) (RPCSession, error) {
		return &rejectingSchemaSession{fakeSession: fakeSession{call: func(_ context.Context, q tl.Dynamic) (tl.Dynamic, error) {
			if q.Name != "auth.importAuthorization" {
				t.Errorf("unexpected method %s", q.Name)
			}
			imports.Add(1)
			return tl.Dynamic{}, errors.New("connection closed before reply")
		}}}, nil
	}}
	pool, _, e := dialManagedLanes(t.Context(), new(Managed).ActiveSnapshot(), managedConfig(), 9, []byte("fake-export"), opts)
	if e == nil || pool != nil || imports.Load() != 1 {
		t.Fatalf("imports=%d pool=%v err=%v", imports.Load(), pool, e)
	}
}

func TestFileDCGateIsIndependentAndCancellable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var g transferDCGate
		hold, e := g.enter(t.Context(), 4)
		if e != nil {
			t.Fatal(e)
		}
		other, e := g.enter(t.Context(), 2)
		if e != nil {
			t.Fatal(e)
		}
		other()
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() {
			rel, e := g.enter(ctx, 4)
			if rel != nil {
				rel()
			}
			done <- e
		}()
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("duplicate simultaneous foreign main session")
		default:
		}
		cancel()
		if e := <-done; !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
		hold()
		rel, e := g.enter(t.Context(), 4)
		if e != nil {
			t.Fatal(e)
		}
		rel()
		if len(g.busy) != 0 {
			t.Fatal("retained completed gate")
		}
	})
}
