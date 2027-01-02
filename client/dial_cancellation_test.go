package client

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

type canceledSetupSession struct {
	fakeSession
	apply func()
}

func (s *canceledSetupSession) SetSchema(*tl.Schema, int) error {
	if s.apply != nil {
		s.apply()
	}
	return nil
}

func TestCanceledSetupNeverPublishesOrUsesLateConnection(t *testing.T) {
	for _, step := range []string{"dial", "schema"} {
		for _, api := range []string{"connect", "rpc"} {
			t.Run(step+"/"+api, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				firstCalls := 0
				first := &canceledSetupSession{fakeSession: fakeSession{call: func(context.Context, tl.Dynamic) (tl.Dynamic, error) {
					firstCalls++
					return tl.Dynamic{Name: "boolTrue"}, nil
				}}}
				if step == "schema" {
					first.apply = cancel
				}
				second := &canceledSetupSession{}
				dials := 0
				m, err := NewManaged(managedConfig(), func(context.Context, Config) (RPCSession, error) {
					dials++
					if dials == 1 {
						if step == "dial" {
							cancel()
						}
						return first, nil
					}
					return second, nil
				}, nil, RetryPolicy{MaxAttempts: 2})
				if err != nil {
					t.Fatal(err)
				}
				defer m.Close()
				if step == "schema" {
					snap := m.ActiveSnapshot()
					if err = m.setCompiledSchema(snap.Schema, snap.Registry, snap.Layer); err != nil {
						t.Fatal(err)
					}
				}
				if api == "connect" {
					err = m.Connect(ctx)
				} else {
					_, err = m.Call(ctx, tl.Dynamic{Name: "help.getConfig"})
				}
				if !errors.Is(err, context.Canceled) || m.live.Load() != nil || m.gen != 0 || first.closed != 1 || firstCalls != 0 || dials != 1 {
					t.Fatalf("err=%v published=%t gen=%d closes=%d calls=%d dials=%d", err, m.live.Load() != nil, m.gen, first.closed, firstCalls, dials)
				}
				if err = m.Connect(t.Context()); err != nil || dials != 2 || m.session != second || m.gen != 1 {
					t.Fatalf("fresh connection: err=%v dials=%d gen=%d", err, dials, m.gen)
				}
			})
		}
	}
}
