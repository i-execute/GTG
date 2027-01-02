package client

import (
	"bytes"
	"context"
	"errors"
	"math"
	"testing"
)

func TestCustomCDNRouteHonorsScopeAndSelectedTransport(t *testing.T) {
	for _, name := range []string{"direct", "proxy", "websocket", "infer_dc", "wrong_dc", "lost_proxy", "lost_ws", "wrong_ws", "invalid_transport", "both", "no_endpoint", "media", "same_key", "canceled", "bad_target", "media_parent"} {
		t.Run(name, func(t *testing.T) {
			cfg := managedConfig()
			cfg.DC = 2
			switch name {
			case "proxy", "lost_proxy":
				cfg.Proxy = &ProxyConfig{Address: "proxy.invalid", Secret: []byte("synthetic")}
			case "websocket", "lost_ws", "wrong_ws":
				cfg.WS = &WSConfig{DC: 2}
			case "media_parent":
				cfg.mediaOnly = true
			}
			m, e := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) { t.Fatal("origin dialed"); return nil, ErrParam }, nil, RetryPolicy{})
			if e != nil {
				t.Fatal(e)
			}
			defer m.Close()
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			calls := 0
			opts := TransferOptions{ConnectionsPerDC: 1, InFlightPerConnection: 1, Dialer: func(context.Context, Config) (RPCSession, error) { t.Fatal("not a live test"); return nil, ErrParam },
				CDNResolver: func(_ context.Context, in Config, dc int) (Config, error) {
					calls++
					if len(in.AuthKey) != 0 || len(in.APIHash) != 0 || in.mediaOnly || in.cdnOnly {
						t.Error("account identity/role propagated into anonymous resolver input")
					}
					in.DC = dc
					in.AuthKey = bytes.Repeat([]byte{0x3a}, 256)
					in.Endpoint = "cdn.invalid"
					if in.WS != nil {
						in.WS.DC = dc
					}
					switch name {
					case "infer_dc":
						in.DC = 0
					case "wrong_dc":
						in.DC = 20
					case "lost_proxy":
						in.Proxy = nil
					case "lost_ws":
						in.WS = nil
					case "wrong_ws":
						in.WS.DC = 4
					case "invalid_transport":
						in.Transport = Transport(253)
					case "both":
						in.WS = &WSConfig{DC: dc}
						in.Proxy = &ProxyConfig{Address: "proxy.invalid"}
					case "no_endpoint":
						in.Endpoint = ""
					case "media":
						in.mediaOnly = true
					case "same_key":
						in.AuthKey = cfg.AuthKey
					case "canceled":
						cancel()
					}
					return in, nil
				}}
			target := 203
			if name == "bad_target" {
				target = 0
			}
			pool, e := openCDNLanePool(ctx, m, target, opts)
			if pool != nil {
				defer pool.close()
			}
			switch name {
			case "direct", "proxy", "websocket", "infer_dc", "media_parent":
				if e != nil || pool == nil || len(pool.lanes) != 1 {
					t.Fatal(pool, e)
				}
				result := pool.lanes[0].Config()
				if !result.cdnOnly || result.mediaOnly || result.DC != 203 || (name == "proxy" && result.Proxy == nil) || (name == "websocket" && (result.WS == nil || result.WS.DC != 203)) {
					t.Fatal("bad accepted route")
				}
			case "canceled":
				if !errors.Is(e, context.Canceled) || pool != nil {
					t.Fatal("resolver cancellation ignored", e)
				}
			default:
				if !errors.Is(e, ErrTransfer) || pool != nil {
					t.Fatal("bad CDN route accepted or lost typed error:", e)
				}
			}
			if name == "bad_target" && calls != 0 {
				t.Fatal("bad target passed to resolver")
			}
		})
	}
}

func TestCDNTargetRangeCheckedBeforeResolution(t *testing.T) {
	if ^uint(0)>>63 == 0 {
		return
	}
	m, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { t.Fatal("origin dialed"); return nil, ErrParam }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	target := int64(math.MaxInt32) + 1
	_, e := openCDNLanePool(t.Context(), m, int(target), TransferOptions{CDNResolver: func(context.Context, Config, int) (Config, error) { t.Fatal("resolver called"); return Config{}, nil }})
	if !errors.Is(e, ErrTransfer) {
		t.Fatal(e)
	}
}
