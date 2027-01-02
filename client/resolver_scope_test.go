package client

import (
	"bytes"
	"context"
	"errors"
	"github.com/i-execute/GTG/session"
	"net"
	"strconv"
	"sync/atomic"
	"testing"
	"testing/synctest"
)

func TestResolverScopedConcurrentRequests(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		gate := make(chan struct{})
		resolve := newDCMapResolver(nil, Intermediate, true, func(ctx context.Context, ep string, tr Transport, test bool, dc int) (AuthKeyResult, error) {
			seeds := session.TestDCs()
			want := net.JoinHostPort(seeds[1].Address, strconv.Itoa(int(seeds[1].Port)))
			if ep != want || !test || tr != Intermediate || dc != 2 {
				t.Errorf("unexpected seed/route %s %v %v %d", ep, tr, test, dc)
			}
			n := calls.Add(1)
			<-gate
			return AuthKeyResult{AuthKey: bytes.Repeat([]byte{byte(n)}, 256)}, nil
		})
		cfg := Config{AuthKey: bytes.Repeat([]byte{42}, 256)}
		a := make(chan Config, 8)
		for range 8 {
			go func() {
				v, e := resolve(context.Background(), cfg, 2)
				if e != nil {
					t.Error(e)
				}
				a <- v
			}()
		}
		synctest.Wait()
		if got := calls.Load(); got != 1 {
			t.Errorf("negotiations=%d", got)
		}
		c, cancel := context.WithCancel(context.Background())
		errc := make(chan error, 1)
		go func() { _, e := resolve(c, cfg, 2); errc <- e }()
		synctest.Wait()
		cancel()
		if e := <-errc; !errors.Is(e, context.Canceled) {
			t.Error(e)
		}
		close(gate)
		for range 8 {
			v := <-a
			if len(v.AuthKey) != 256 || v.AuthKey[0] != 1 {
				t.Fatal("unexpected response")
			}
			clear(v.AuthKey)
		}
		other := Config{AuthKey: bytes.Repeat([]byte{43}, 256)}
		v, e := resolve(context.Background(), other, 2)
		if e != nil || v.AuthKey[0] != 2 {
			t.Fatal("separate source config did not negotiate independently", e)
		}
		for _, cfg := range []Config{{Proxy: &ProxyConfig{}}, {WS: &WSConfig{DC: 1}}} {
			if _, e := resolve(context.Background(), cfg, 2); !errors.Is(e, ErrLifecycle) {
				t.Fatalf("expected explicit route-aware resolver requirement: %v", e)
			}
		}
		for range 2 {
			if _, e := resolve(context.Background(), Config{}, 2); e != nil {
				t.Fatal(e)
			}
		}
		if n := calls.Load(); n != 4 {
			t.Fatalf("negotiations including two anonymous=%d", n)
		}
	})
}
