package client

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/i-execute/GTG/tl"
)

func TestManagedConfigReadableDuringDialAndMigration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var m *Managed
		defer func() {
			if m != nil {
				_ = m.Close()
			}
		}()
		read := func(stage string) error {
			got := make(chan Config, 1)
			go func() { got <- m.Config() }()
			select {
			case cfg := <-got:
				if cfg.Endpoint != "first" && cfg.Endpoint != "second" {
					t.Errorf("%s unexpected endpoint %s", stage, cfg.Endpoint)
				}
				return nil
			case <-time.After(time.Second):
				return errors.New("configuration blocked in " + stage)
			}
		}
		var err error
		m, err = NewManaged(managedConfig(), func(ctx context.Context, cfg Config) (RPCSession, error) {
			if err := read("dial"); err != nil {
				return nil, err
			}
			return &fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) {
				if cfg.Endpoint == "first" {
					return tl.Dynamic{}, &RPCError{Code: 303, MigrateDC: 2}
				}
				return tl.Dynamic{Name: "ok"}, nil
			}}, nil
		}, func(ctx context.Context, cfg Config, dc int) (Config, error) {
			if err := read("resolver"); err != nil {
				return Config{}, err
			}
			cfg.Endpoint = "second"
			cfg.AuthKey[0] = 23
			cfg.DC = dc
			return cfg, nil
		}, RetryPolicy{MaxAttempts: 2})
		if err != nil {
			t.Fatal(err)
		}
		v, err := m.Call(t.Context(), tl.Dynamic{Name: "example"})
		if err != nil || v.Name != "ok" {
			t.Fatalf("Call = %+v, %v", v, err)
		}
	})
}

func TestManagedCloseErasesOwnedProxySecretOnly(t *testing.T) {
	secret := bytes.Repeat([]byte{0x41}, 16)
	cfg := managedConfig()
	cfg.DC = 1
	cfg.Proxy = &ProxyConfig{Address: "proxy.invalid", Secret: secret}
	m, err := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) { return &fakeSession{}, nil }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(secret, []byte{0x41}) != len(secret) {
		t.Fatal("modified caller proxy configuration")
	}
	got := m.Config()
	if got.Proxy != nil && bytes.Count(got.Proxy.Secret, []byte{0}) != len(got.Proxy.Secret) {
		t.Fatal("closed managed client still exports proxy secret")
	}
}

func TestCDNResolverKeepsOwnershipOfReturnedConfig(t *testing.T) {
	primary, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { return &fakeSession{}, nil }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	auth := bytes.Repeat([]byte{0x73}, 256)
	hash := []byte("synthetic application id")
	proxy := bytes.Repeat([]byte{0x55}, 16)
	cfg := Config{Endpoint: "cdn.invalid", AuthKey: auth, APIHash: hash, DC: 203, Proxy: &ProxyConfig{Address: "proxy.invalid", Secret: proxy}}
	opts := TransferOptions{ConnectionsPerDC: 1, InFlightPerConnection: 1, Dialer: func(context.Context, Config) (RPCSession, error) { return &fakeSession{}, nil },
		CDNResolver: func(context.Context, Config, int) (Config, error) { return cfg, nil }}
	pool, err := openCDNLanePool(t.Context(), primary, 203, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.close()
	if bytes.Count(auth, []byte{0x73}) != len(auth) || string(hash) != "synthetic application id" || bytes.Count(proxy, []byte{0x55}) != len(proxy) {
		t.Fatal("a resolver-owned configuration was overwritten")
	}
}

func TestManagedNilDialSessionAndWrappedResolverError(t *testing.T) {
	m, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) { return nil, nil }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if _, err := m.Call(t.Context(), tl.Dynamic{Name: "test"}); !errors.Is(err, ErrLifecycle) {
		t.Fatalf("nil custom session: %v", err)
	}
	cause := errors.New("resolver canceled operation")
	_, err = openCDNLanePool(t.Context(), m, 203, TransferOptions{CDNResolver: func(context.Context, Config, int) (Config, error) { return Config{}, cause }})
	if !errors.Is(err, ErrTransfer) || !errors.Is(err, cause) {
		t.Fatalf("lost typed failure: %v", err)
	}
}

func TestCallbackMayReplaceBorrowedProxyFieldWithoutLosingOwnBuffer(t *testing.T) {
	base := managedConfig()
	base.DC = 1
	base.Proxy = &ProxyConfig{Address: "proxy.invalid", Secret: bytes.Repeat([]byte{0x41}, 16)}
	other := bytes.Repeat([]byte{0x42}, 16)
	var borrowed []byte
	m, err := NewManaged(base, func(_ context.Context, cfg Config) (RPCSession, error) {
		borrowed = cfg.Proxy.Secret
		cfg.Proxy.Secret = other
		return &fakeSession{}, nil
	}, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	if err := m.Connect(t.Context()); err != nil {
		t.Fatal(err)
	}
	if bytes.Count(other, []byte{0x42}) != len(other) {
		t.Fatal("temporary cleanup mutated callback-owned bytes")
	}
	if bytes.Count(borrowed, []byte{0}) != len(borrowed) {
		t.Fatal("temporary cleanup missed the original temporary clone")
	}
	if bytes.Count(base.Proxy.Secret, []byte{0x41}) != len(base.Proxy.Secret) {
		t.Fatal("temporary cleanup mutated caller-owned original")
	}
}

func TestCDNRejectsAccidentalAccountKeyReuseBeforeDial(t *testing.T) {
	cfg := managedConfig()
	var dials int
	primary, err := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) { dials++; return &fakeSession{}, nil }, nil, RetryPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	defer primary.Close()
	for _, key := range [][]byte{nil, bytes.Clone(cfg.AuthKey)} {
		_, err := openCDNLanePool(t.Context(), primary, 203, TransferOptions{ConnectionsPerDC: 1, CDNResolver: func(_ context.Context, in Config, _ int) (Config, error) { in.AuthKey = key; return in, nil }})
		if !errors.Is(err, ErrTransfer) || dials != 0 {
			t.Fatalf("unusable CDN key resolved: dials=%d, err=%v", dials, err)
		}
	}
}
