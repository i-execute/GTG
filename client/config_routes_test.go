package client

import (
	"context"
	"errors"
	"testing"
)

func TestAmbiguousTransportConfigIsRejectedBeforeDial(t *testing.T) {
	cfg := Config{DC: 2, Transport: Abridged, AuthKey: make([]byte, 256), Proxy: &ProxyConfig{}, WS: &WSConfig{DC: 2}}
	if x, err := Dial(context.Background(), cfg); x != nil || !errors.Is(err, ErrRPC) {
		t.Errorf("Dial accepted ambiguous route or used transport: client=%v err=%v", x != nil, err)
	}
	dials := 0
	m, err := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) {
		dials++
		return nil, ErrRPC
	}, nil, RetryPolicy{})
	if m != nil {
		defer m.Close()
	}
	if m != nil || !errors.Is(err, ErrLifecycle) || dials != 0 {
		t.Errorf("NewManaged: client=%v err=%v dials=%d", m != nil, err, dials)
	}
}

func TestExplicitSingleRouteStillAccepted(t *testing.T) {
	cases := map[string]Config{
		"direct":    {Endpoint: "127.0.0.1:1"},
		"proxy":     {DC: 2, Proxy: &ProxyConfig{Address: "127.0.0.1:1"}},
		"ws":        {WS: &WSConfig{DC: 2}},
		"signed-ws": {WS: &WSConfig{DC: -2}},
	}
	for name, cfg := range cases {
		t.Run(name, func(t *testing.T) {
			cfg.AuthKey = make([]byte, 256)
			m, err := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) {
				t.Fatal("NewManaged dialed")
				return nil, ErrRPC
			}, nil, RetryPolicy{})
			if err != nil {
				t.Fatal(err)
			}
			m.Close()
		})
	}
}
