package client

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"math/big"
	"sync/atomic"
	"testing"
	"time"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/views"
)

func cdnTestPublicPEM(t *testing.T, test bool) (string, core.RSAPublicKey) {
	t.Helper()
	keys, e := bootstrap.KnownServerKeys(test)
	if e != nil {
		t.Fatal(e)
	}
	k := keys[0]
	n := new(big.Int).SetBytes(k.Modulus)
	exponent := new(big.Int).SetBytes(k.Exponent)
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&rsa.PublicKey{N: n, E: int(exponent.Int64())})})), k
}

func TestCDNResolverSelectsOnlyOriginRouteAndMatchingPublicKeys(t *testing.T) {
	public, want := cdnTestPublicPEM(t, true)
	other, _ := cdnTestPublicPEM(t, false)
	cdnOpt := func(id int32, ip string, port int32, fields map[string]any) tl.Dynamic {
		m := map[string]any{"id": id, "ip_address": ip, "port": port}
		for k, v := range fields {
			m[k] = v
		}
		return tl.Dynamic{Name: "dcOption", Fields: m}
	}
	publicKey := func(id int32, encoded string) tl.Dynamic {
		return tl.Dynamic{Name: "cdnPublicKey", Fields: map[string]any{"dc_id": id, "public_key": encoded}}
	}
	valid4 := cdnOpt(203, "192.0.2.4", 443, map[string]any{"cdn": true})
	valid6 := cdnOpt(203, "2001:db8::4", 8443, map[string]any{"cdn": true, "ipv6": true})
	for _, tc := range []struct {
		name     string
		options  []any
		keys     []any
		endpoint string
		testNet  bool
	}{
		{"production_ipv4", []any{cdnOpt(203, "192.0.2.16", 80, nil), cdnOpt(204, "192.0.2.5", 443, map[string]any{"cdn": true}), valid4}, []any{publicKey(201, other), publicKey(203, "not-pem"), publicKey(203, public)}, "192.0.2.4:443", false},
		{"test_ipv6", []any{valid6}, []any{publicKey(203, public)}, "[2001:db8::4]:8443", true},
		{"different_dc", []any{cdnOpt(201, "192.0.2.4", 443, map[string]any{"cdn": true})}, nil, "", false},
		{"normal_dc", []any{cdnOpt(203, "192.0.2.4", 443, nil)}, nil, "", false},
		{"obfuscated_route", []any{cdnOpt(203, "192.0.2.4", 443, map[string]any{"cdn": true, "tcpo_only": true})}, nil, "", false},
		{"secret_route", []any{cdnOpt(203, "192.0.2.4", 443, map[string]any{"cdn": true, "secret": []byte("example")})}, nil, "", false},
		{"bad_endpoint", []any{cdnOpt(203, "192.0.2.4", 0, map[string]any{"cdn": true}), cdnOpt(203, "localhost", 443, map[string]any{"cdn": true}), cdnOpt(203, "127.0.0.1", 443, map[string]any{"cdn": true}), cdnOpt(203, "2001:db8::4", 443, map[string]any{"cdn": true})}, nil, "", false},
		{"no_matching_public_key", []any{valid4}, []any{publicKey(202, other), publicKey(203, "bad")}, "", false},
		{"empty_key_list", []any{valid4}, []any{}, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var configQueries, keyQueries, negotiations atomic.Int32
			_, origin := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
				switch q.Name {
				case "help.getConfig":
					configQueries.Add(1)
					mode := "boolFalse"
					if tc.testNet {
						mode = "boolTrue"
					}
					v, e := bootstrap.FakeDynamic("config", map[string]any{"dc_options": tc.options, "test_mode": tl.Dynamic{Name: mode}})
					if e != nil {
						return nil, e
					}
					return schema.Builtin().Encode(v)
				case "help.getCdnConfig":
					keyQueries.Add(1)
					return schema.Builtin().Encode(tl.Dynamic{Name: "cdnConfig", Fields: map[string]any{"public_keys": tc.keys}})
				default:
					t.Errorf("unexpected origin RPC: %s", q.Name)
					return nil, ErrParam
				}
			}, nil)
			resolve := newCDNOriginResolver(origin, PaddedIntermediate, func(_ context.Context, ep string, tr Transport, test bool, dc int32, keys []core.RSAPublicKey) (AuthKeyResult, error) {
				negotiations.Add(1)
				if ep != tc.endpoint || tr != PaddedIntermediate || test != tc.testNet || dc != 203 || len(keys) != 1 || !bytes.Equal(keys[0].Modulus, want.Modulus) || !bytes.Equal(keys[0].Exponent, want.Exponent) {
					t.Error("wrong endpoint, transport, network or key binding")
				}
				return AuthKeyResult{AuthKey: bytes.Repeat([]byte{0x75}, 256), ServerSalt: [8]byte{9}, TimeOffset: 13}, nil
			})
			if configQueries.Load() != 0 || keyQueries.Load() != 0 || negotiations.Load() != 0 {
				t.Fatal("constructor dialed without a request")
			}
			source := Config{Endpoint: "unused", APIID: 11, DeviceModel: "private", Language: "de", APIHash: []byte("private"), AuthKey: bytes.Repeat([]byte{0x63}, 256), UpdateBuffer: 8}
			cfg, err := resolve(t.Context(), source, 203)
			if tc.endpoint == "" {
				if !errors.Is(err, ErrTransfer) || negotiations.Load() != 0 {
					t.Fatalf("invalid origin metadata accepted: %v", err)
				}
			} else if err != nil || negotiations.Load() != 1 || keyQueries.Load() != 1 || cfg.Endpoint != tc.endpoint || cfg.DC != 203 || cfg.Transport != PaddedIntermediate || cfg.APIID != 11 || cfg.UpdateBuffer != 8 || !cfg.cdnOnly || len(cfg.AuthKey) != 256 || bytes.Equal(cfg.AuthKey, source.AuthKey) || cfg.ServerSalt != [8]byte{9} || cfg.TimeOffset != 13 || len(cfg.APIHash) > 0 || cfg.DeviceModel != "" || cfg.Language != "" {
				t.Fatalf("invalid CDN config; err=%v requests=%d/%d/%d", err, configQueries.Load(), keyQueries.Load(), negotiations.Load())
			}
		})
	}
}

func TestCDNResolverCannotSilentlySwitchRoutes(t *testing.T) {
	var dials atomic.Int32
	dial := func(context.Context, Config) (RPCSession, error) { dials.Add(1); return nil, ErrParam }
	blocked := []Config{{Proxy: &ProxyConfig{Address: "proxy.invalid"}}, {WS: &WSConfig{DC: 1}}}
	for i := range blocked {
		origin, err := NewManaged(managedConfig(), dial, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		resolver := CDNResolverFromOrigin(origin, Intermediate)
		cfg, err := resolver(t.Context(), blocked[i], 203)
		if !errors.Is(err, ErrTransfer) || cfg.Endpoint != "" {
			t.Fatalf("source route ignored: %v", err)
		}
		origin.Close()
		cfg = managedConfig()
		cfg.DC = 1
		cfg.WS = blocked[i].WS
		cfg.Proxy = blocked[i].Proxy
		origin, err = NewManaged(cfg, dial, nil, RetryPolicy{})
		if err != nil {
			t.Fatal(err)
		}
		_, err = CDNResolverFromOrigin(origin, Intermediate)(t.Context(), Config{}, 203)
		if !errors.Is(err, ErrTransfer) {
			t.Fatalf("origin route ignored: %v", err)
		}
		origin.Close()
	}
	if dials.Load() != 0 {
		t.Fatal("implicit connection made")
	}
}

func TestCDNOriginTrustConfigurationAndAnonymousSessionLoopback(t *testing.T) {
	serve := func(q tl.Dynamic) ([]byte, error) {
		if q.Name != "upload.getCdnFile" {
			return nil, ErrParam
		}
		return schema.Builtin().Encode(tl.Dynamic{Name: "upload.cdnFile", Fields: map[string]any{"bytes": []byte("example")}})
	}
	cdn, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true, Handler: serve})
	if err != nil {
		t.Fatal(err)
	}
	defer cdn.Close()
	public, _ := cdn.PublicKey()
	n := new(big.Int).SetBytes(public.Modulus)
	exponent := new(big.Int).SetBytes(public.Exponent)
	encoded := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(&rsa.PublicKey{N: n, E: int(exponent.Int64())})}))
	_, origin := startFakeManaged(t, func(q tl.Dynamic) ([]byte, error) {
		switch q.Name {
		case "help.getConfig":
			option := tl.Dynamic{Name: "dcOption", Fields: map[string]any{"id": int32(203), "ip_address": "192.0.2.4", "port": int32(443), "cdn": true}}
			v, e := bootstrap.FakeDynamic("config", map[string]any{"dc_options": []any{option}, "test_mode": tl.Dynamic{Name: "boolFalse"}})
			if e != nil {
				return nil, e
			}
			return schema.Builtin().Encode(v)
		case "help.getCdnConfig":
			key := tl.Dynamic{Name: "cdnPublicKey", Fields: map[string]any{"dc_id": int32(203), "public_key": encoded}}
			return schema.Builtin().Encode(tl.Dynamic{Name: "cdnConfig", Fields: map[string]any{"public_keys": []any{key}}})
		default:
			t.Errorf("unexpected origin RPC %s", q.Name)
			return nil, ErrParam
		}
	}, nil)
	var negotiations atomic.Int32
	resolve := newCDNOriginResolver(origin, Intermediate, func(ctx context.Context, ep string, tr Transport, test bool, dc int32, keys []core.RSAPublicKey) (AuthKeyResult, error) {
		if ep != "192.0.2.4:443" || dc != 203 || test || len(keys) != 1 || !bytes.Equal(keys[0].Modulus, public.Modulus) {
			return AuthKeyResult{}, ErrParam
		}
		negotiations.Add(1)
		return negotiateCDNTCP(ctx, cdn.Addr(), tr, test, dc, keys)
	})
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	anon, err := resolve(ctx, Config{}, 203)
	if err != nil {
		t.Fatal(err)
	}
	defer wipeConfig(&anon)
	if negotiations.Load() != 1 || !anon.cdnOnly || len(anon.AuthKey) != 256 || anon.Endpoint != "192.0.2.4:443" {
		t.Fatal("did not establish isolated fixture session")
	}
	anon.Endpoint = cdn.Addr()
	lane, err := Dial(ctx, anon)
	if err != nil {
		t.Fatal(err)
	}
	defer lane.Close()
	q, err := views.UploadGetCdnFile(lane.ActiveRegistry(), []byte("synthetic"), 0, 4096)
	if err != nil {
		t.Fatal(err)
	}
	res, err := lane.CallObject(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	f, ok := views.UploadCdnFileOf(res.Object())
	if !ok {
		t.Fatal("wrong result type")
	}
	data, _ := f.Bytes()
	if !bytes.Equal(data, []byte("example")) {
		t.Fatal("bad fixture result")
	}
}
