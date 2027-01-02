package client

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"
	"net"
	"strconv"
	"sync"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/session"
)

// AuthKeyResult holds the freshly negotiated MTProto authorization key,
// initial server salt, and server time offset returned by CreateAuthKey.
type AuthKeyResult struct {
	AuthKey    []byte
	ServerSalt [8]byte
	TimeOffset int64
	Endpoint   string
	Transport  Transport
	DC         int
}

// Clear wipes sensitive key material from the result.
func (r *AuthKeyResult) Clear() {
	if r == nil {
		return
	}
	clear(r.AuthKey)
	r.AuthKey = nil
	clear(r.ServerSalt[:])
}

// CreateAuthKey performs a fresh MTProto DH handshake against endpoint on dc
// and returns the negotiated authorization key and initial server salt.
func CreateAuthKey(ctx context.Context, endpoint string, transport Transport, testDC bool, dc int) (AuthKeyResult, error) {
	if endpoint == "" || dc <= 0 {
		return AuthKeyResult{}, ErrRPC
	}
	res, err := bootstrap.CreateAuthKeyDC(ctx, endpoint, bootstrap.Transport(transport), testDC, int32(dc))
	if err != nil {
		return AuthKeyResult{}, err
	}
	defer res.Close()
	return AuthKeyResult{
		AuthKey:    append([]byte(nil), res.AuthKey...),
		ServerSalt: res.ServerSalt,
		TimeOffset: res.TimeOffset,
		Endpoint:   res.Endpoint,
		Transport:  Transport(res.Transport),
		DC:         dc,
	}, nil
}

// HandshakeCount returns the cumulative count of DH handshakes performed in
// this process (useful for verifying zero-handshake session restores).
func HandshakeCount() int64 {
	return bootstrap.HandshakeCount()
}

// DCMapResolver resolves a target DC using the supplied endpoints, or the
// default seeds for the selected network. Direct bootstrap is not used for
// proxy or WebSocket configurations; those need a route-aware DCResolver.
func DCMapResolver(dcs []session.DC, transport Transport, testDC bool) DCResolver {
	return newDCMapResolver(dcs, transport, testDC, CreateAuthKey)
}

type dcKeyFactory func(context.Context, string, Transport, bool, int) (AuthKeyResult, error)
type dcCacheKey struct {
	source [32]byte
	target int
}
type dcPending struct {
	done      chan struct{}
	err       error
	abandoned bool
}

func newDCMapResolver(dcs []session.DC, transport Transport, testDC bool, negotiate dcKeyFactory) DCResolver {
	if len(dcs) == 0 {
		if testDC {
			dcs = session.TestDCs()
		} else {
			dcs = session.ProductionDCs()
		}
	} else if !testDC {
		dcs = healLegacyProductionDCs(dcs)
	}
	endpoints := make(map[int]string, len(dcs))
	for _, dc := range dcs {
		if dc.ID > 0 && dc.Address != "" && dc.Port > 0 {
			endpoints[int(dc.ID)] = net.JoinHostPort(dc.Address, strconv.Itoa(int(dc.Port)))
		}
	}
	var mu sync.Mutex
	cache := make(map[dcCacheKey]AuthKeyResult)
	pending := make(map[dcCacheKey]*dcPending)
	const capacity = 64
	order := make([]dcCacheKey, 0, capacity)

	return func(ctx context.Context, cfg Config, targetDC int) (Config, error) {
		if ctx == nil {
			return Config{}, ErrParam
		}
		if err := ctx.Err(); err != nil {
			return Config{}, err
		}
		if cfg.Proxy != nil || cfg.WS != nil {
			return Config{}, fmt.Errorf("%w: configured transport requires a route-aware DCResolver", ErrLifecycle)
		}
		ep, exists := endpoints[targetDC]
		if !exists {
			return Config{}, ErrLifecycle
		}
		toConfig := func(res AuthKeyResult) Config {
			cfg.AuthKey = res.AuthKey
			cfg.Endpoint = ep
			cfg.ServerSalt = res.ServerSalt
			cfg.TimeOffset = res.TimeOffset
			cfg.Transport = transport
			cfg.DC = targetDC
			return cloneConfig(cfg)
		}
		fetch := func() (AuthKeyResult, error) {
			fresh, err := negotiate(ctx, ep, transport, testDC, targetDC)
			if err == nil {
				err = ctx.Err()
			}
			if err == nil && len(fresh.AuthKey) != 256 {
				err = ErrLifecycle
			}
			return fresh, err
		}
		if len(cfg.AuthKey) == 0 {
			fresh, err := fetch()
			defer fresh.Clear()
			if err != nil {
				return Config{}, err
			}
			return toConfig(fresh), nil
		}
		if len(cfg.AuthKey) != 256 {
			return Config{}, ErrParam
		}
		key := dcCacheKey{sha256.Sum256(cfg.AuthKey), targetDC}
		for {
			mu.Lock()
			if hit, ok := cache[key]; ok {
				out := toConfig(hit)
				mu.Unlock()
				return out, nil
			}
			if wait := pending[key]; wait != nil {
				mu.Unlock()
				select {
				case <-ctx.Done():
					return Config{}, ctx.Err()
				case <-wait.done:
					if err := ctx.Err(); err != nil {
						return Config{}, err
					}
					if wait.abandoned {
						continue
					}
					if wait.err != nil {
						return Config{}, wait.err
					}
					continue
				}
			}
			mine := &dcPending{done: make(chan struct{})}
			pending[key] = mine
			mu.Unlock()

			fresh, err := fetch()
			mu.Lock()
			delete(pending, key)
			mine.err = err
			mine.abandoned = err != nil && ctx.Err() != nil
			var out Config
			if err == nil {
				if len(order) == capacity {
					old := order[0]
					record := cache[old]
					record.Clear()
					delete(cache, old)
					copy(order, order[1:])
					order = order[:len(order)-1]
				}
				order = append(order, key)
				cache[key] = fresh
				out = toConfig(fresh)
			} else {
				fresh.Clear()
			}
			close(mine.done)
			mu.Unlock()
			return out, err
		}
	}
}

// healLegacyProductionDCs repairs the exact swapped DC3/DC4 pair written into
// vaults by GTG v0.0.3 (DC3=149.154.167.91, DC4=149.154.175.100) without
// modifying custom DC lists or any other endpoints.
func healLegacyProductionDCs(dcs []session.DC) []session.DC {
	dc3Idx, dc4Idx := -1, -1
	for i, dc := range dcs {
		if dc.ID == 3 && dc.Address == mask.IP14915416791.String() {
			dc3Idx = i
		} else if dc.ID == 4 && dc.Address == mask.IP149154175100.String() {
			dc4Idx = i
		}
	}
	if dc3Idx < 0 || dc4Idx < 0 {
		return dcs
	}
	fixed := append([]session.DC(nil), dcs...)
	fixed[dc3Idx].Address = mask.IP149154175100.String()
	fixed[dc4Idx].Address = mask.IP14915416791.String()
	return fixed
}
