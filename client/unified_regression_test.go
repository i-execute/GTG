package client

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

// TestOnUpdateHandlerCanInvokeRPCWithoutDeadlock proves that piggybacked push
// updates in synchronous mode invoke OnUpdate AFTER releasing the client lock.
func TestOnUpdateHandlerCanInvokeRPCWithoutDeadlock(t *testing.T) {
	defer goleak.VerifyNone(t)

	var server *bootstrap.FakeServer
	var armed atomic.Bool
	server, conn, _ := startFakeClient(t, func(req tl.Dynamic) ([]byte, error) {
		if req.Name == "help.getConfig" && armed.Swap(false) {
			upd, err := bootstrap.FakeUpdateNewMessage(101, 5, "trigger-rpc")
			if err == nil {
				_ = server.Push(upd)
			}
		}
		return bootstrap.FakeDefaultResult(req.Name)
	})
	defer server.Close()
	defer conn.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Warm up initConnection before arming the piggybacked push on help.getConfig.
	if _, err := conn.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
		t.Fatalf("warmup: %v", err)
	}

	nestedDone := make(chan error, 1)
	conn.OnUpdate(func(obj *tlpack.Object) {
		// Re-entering Client via RPC inside OnUpdate MUST NOT deadlock.
		nctx, ncancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer ncancel()
		_, err := conn.InvokeObject(nctx, "help.getNearestDc", nil)
		nestedDone <- err
	})

	armed.Store(true)
	if _, err := conn.GetConfig(ctx); err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	select {
	case err := <-nestedDone:
		if err != nil {
			t.Fatalf("nested RPC inside OnUpdate failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("OnUpdate callback did not run or deadlocked")
	}
}

// TestManagedConcurrentRPCsDoNotSerialize proves that Managed with a streaming
// connection (UpdateBuffer > 0) executes multiple RPCs concurrently in flight
// and correlates out-of-order replies without serializing callers.
func TestManagedConcurrentRPCsDoNotSerialize(t *testing.T) {
	defer goleak.VerifyNone(t)

	const total = 8
	key := make([]byte, 256)
	for i := range key {
		key[i] = byte(i + 23)
	}
	salt := [8]byte{4}

	var inFlight atomic.Int32
	allArrived := make(chan struct{})
	var arriveOnce sync.Once
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{
		AuthKey:            key,
		Salt:               salt,
		ConcurrentHandlers: true,
		Handler: func(req tl.Dynamic) ([]byte, error) {
			if req.Name == "help.getAppConfig" {
				hash, _ := req.Fields["hash"].(int32)
				if inFlight.Add(1) == total {
					arriveOnce.Do(func() { close(allArrived) })
				}
				// Wait until ALL 8 requests are concurrently in flight on the
				// server; if Managed serialized them, this would deadlock!
				<-allArrived
				return schema.Builtin().Encode(tl.Dynamic{
					Name:   "help.appConfig",
					Fields: map[string]any{"hash": hash, "config": tl.Dynamic{Name: "jsonNull"}},
				})
			}
			return bootstrap.FakeDefaultResult(req.Name)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	m, err := DialManaged(Config{
		Endpoint:      server.Addr(),
		Transport:     Intermediate,
		AuthKey:       key,
		ServerSalt:    salt,
		APIID:         7,
		APIHash:       []byte("api-hash"),
		DeviceModel:   "test",
		SystemVersion: "test",
		AppVersion:    "test",
		Language:      "en",
		UpdateBuffer:  32,
	}, nil, RetryPolicy{MaxAttempts: 2, Backoff: 10 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Warm up connection & initConnection once.
	if _, err := m.InvokeObject(ctx, "help.getNearestDc", nil); err != nil {
		t.Fatalf("warmup: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, total)
	for i := 0; i < total; i++ {
		i := int32(i + 100)
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := m.InvokeObject(ctx, "help.getAppConfig", map[string]tlpack.Value{"hash": tlpack.VInt32(i)})
			if err != nil {
				errs <- err
				return
			}
			v, _ := res.At("hash")
			got, _ := v.Int32()
			if got != i {
				errs <- errors.New("mismatched concurrent reply correlation")
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent managed RPC failed: %v", err)
	}
	_ = m.Close()
	_ = server.Close()
}

// TestSchemaSnapshotIsAtomicAndMonotonic verifies single-pointer atomic
// publication of Schema, Registry, Layer, and Epoch.
func TestSchemaSnapshotIsAtomicAndMonotonic(t *testing.T) {
	c := &Client{}
	s0 := c.ActiveSnapshot()
	if s0.Schema == nil || s0.Registry == nil || s0.Layer != schema.BuiltinLayer() || s0.Epoch != 0 {
		t.Fatalf("unexpected initial snapshot: %+v", s0)
	}
	if err := c.SetSchema(schema.Builtin(), 237); err != nil {
		t.Fatal(err)
	}
	s1 := c.ActiveSnapshot()
	if s1.Layer != 237 || s1.Epoch != 1 || s1.Schema == nil || s1.Registry == nil {
		t.Fatalf("unexpected snapshot after SetSchema: %+v", s1)
	}
	if err := c.SetSchema(schema.Builtin(), 238); err != nil {
		t.Fatal(err)
	}
	s2 := c.ActiveSnapshot()
	if s2.Layer != 238 || s2.Epoch != 2 {
		t.Fatalf("expected epoch 2, got %+v", s2)
	}
	if s1.Layer != 237 || s1.Epoch != 1 {
		t.Fatal("previous snapshot mutated")
	}
}
