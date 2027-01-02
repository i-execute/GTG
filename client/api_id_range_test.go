package client

import (
	"bytes"
	"context"
	"errors"
	"math"
	"strconv"
	"testing"

	"github.com/i-execute/GTG/session"
)

func TestImportedAndManagedSessionsValidateAPIID(t *testing.T) {
	a := session.Account{DCID: 2, DCs: []session.DC{{ID: 2, Address: "192.0.2.1", Port: 443}}, AuthKey: bytes.Repeat([]byte{92}, 256)}
	defer a.Destroy()
	cfg, e := ConfigFromAccount(a, math.MaxInt32, []byte("fixture"))
	if e != nil || cfg.APIID != math.MaxInt32 {
		t.Fatal("valid API ID rejected", e)
	}
	defer wipeConfig(&cfg)
	if strconv.IntSize <= 32 {
		return
	}
	alias := int64(1)<<32 | 7
	if _, e = ConfigFromAccount(a, int(alias), []byte("fixture")); !errors.Is(e, ErrRPC) {
		t.Error("account imported with overflowing API ID")
	}
	cfg.APIID = int(alias)
	cfg.skipSchemaRefresh = true
	calls := 0
	m, e := NewManaged(cfg, func(context.Context, Config) (RPCSession, error) {
		calls++
		return nil, errors.New("fixture: unexpected dial")
	}, nil, RetryPolicy{})
	if e != nil {
		if !errors.Is(e, ErrLifecycle) {
			t.Fatal(e)
		}
		return
	}
	defer m.Close()
	if _, e = m.AuthorizeBot(context.Background(), []byte("fixture")); !errors.Is(e, ErrLifecycle) || calls != 0 {
		t.Errorf("out-of-range ID was used: dials=%d err=%v", calls, e)
	}
}
