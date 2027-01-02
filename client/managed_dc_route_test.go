package client

import (
	"bytes"
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestManagedReleaseNeverCommitsUnusableMigrations(t *testing.T) {
	for _, tc := range []string{"accepted", "last_attempt", "same_dc", "wrong_id", "key_reused", "no_key", "no_endpoint", "wrong_transport", "cdn", "media", "drop_proxy", "drop_ws", "wrong_ws", "cancel_after_resolution"} {
		t.Run(tc, func(t *testing.T) {
			cfg := managedConfig()
			cfg.DC = 2
			if tc == "drop_proxy" {
				cfg.Proxy = &ProxyConfig{Address: "proxy.invalid", Secret: []byte("synthetic")}
			}
			if tc == "drop_ws" || tc == "wrong_ws" {
				cfg.WS = &WSConfig{DC: 2}
			}
			policy := RetryPolicy{MaxAttempts: 2}
			if tc == "last_attempt" {
				policy.MaxAttempts = 1
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var dials, resolves atomic.Int32
			target := 4
			if tc == "same_dc" {
				target = 2
			}
			rpc := &RPCError{Code: 303, MigrateDC: target, Message: "USER_MIGRATE"}
			m, e := NewManaged(cfg, func(_ context.Context, c Config) (RPCSession, error) {
				dials.Add(1)
				return &fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) {
					if c.DC == 2 {
						return tl.Dynamic{}, rpc
					}
					return tl.Dynamic{Name: "ok"}, nil
				}}, nil
			}, func(_ context.Context, c Config, dc int) (Config, error) {
				resolves.Add(1)
				c.DC = 0
				c.AuthKey = bytes.Repeat([]byte{0x41}, 256)
				c.Endpoint = "target"
				switch tc {
				case "wrong_id":
					c.DC = 3
				case "key_reused":
					c.AuthKey = cfg.AuthKey
				case "no_key":
					c.AuthKey = nil
				case "no_endpoint":
					c.Endpoint = ""
				case "wrong_transport":
					c.Transport = Transport(250)
				case "cdn":
					c.cdnOnly = true
				case "media":
					c.mediaOnly = true
				case "drop_proxy":
					c.Proxy = nil
				case "drop_ws":
					c.WS = nil
				case "wrong_ws":
					c.WS = &WSConfig{DC: 5}
				case "cancel_after_resolution":
					cancel()
				}
				return c, nil
			}, policy)
			if e != nil {
				t.Fatal(e)
			}
			defer m.Close()
			v, e := m.Call(ctx, tl.Dynamic{Name: "example"})
			if tc == "accepted" {
				if e != nil || v.Name != "ok" || m.currentDC() != 4 || dials.Load() != 2 || resolves.Load() != 1 {
					t.Fatal(v, e, m.currentDC(), dials.Load(), resolves.Load())
				}
				return
			}
			if tc == "last_attempt" || tc == "same_dc" {
				if !errors.Is(e, rpc) || resolves.Load() != 0 {
					t.Fatal(e, resolves.Load())
				}
			} else if tc == "cancel_after_resolution" {
				if !errors.Is(e, context.Canceled) {
					t.Fatal(e)
				}
			} else if !errors.Is(e, ErrLifecycle) {
				t.Fatal(e)
			}
			if m.currentDC() != 2 || dials.Load() != 1 {
				t.Fatal("unusable route replaced live connection", m.currentDC(), dials.Load())
			}
		})
	}
}

func TestDelayedOldRPCErrorCannotReplaceNewDCTarget(t *testing.T) {
	var count atomic.Int32
	cfg := managedConfig()
	cfg.DC = 2
	m, e := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) { return &fakeSession{}, nil }, func(_ context.Context, c Config, dc int) (Config, error) {
		count.Add(1)
		c.DC = dc
		c.AuthKey = bytes.Repeat([]byte{byte(dc)}, 256)
		c.Endpoint = "target"
		return c, nil
	}, RetryPolicy{MaxAttempts: 3})
	if e != nil {
		t.Fatal(e)
	}
	defer m.Close()
	if e = m.Connect(t.Context()); e != nil {
		t.Fatal(e)
	}
	old := m.live.Load().gen
	for _, target := range []int{4, 5, 4} {
		action, e := m.handleCallError(t.Context(), old, &RPCError{Code: 303, MigrateDC: target, Message: "USER_MIGRATE"}, 0)
		if e != nil || action != retryContinue {
			t.Fatal(target, action, e)
		}
	}
	if count.Load() != 1 || m.currentDC() != 4 {
		t.Fatal("old result replaced new route", count.Load(), m.currentDC())
	}
}
