package calls_test

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/calls"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

type openCallFixture struct {
	t        *testing.T
	err      error
	result   tl.Dynamic
	requests []tl.Dynamic
}

func (f *openCallFixture) Call(_ context.Context, request tl.Dynamic) (tl.Dynamic, error) {
	s := schema.Builtin()
	b, err := s.Encode(request)
	if err != nil {
		f.t.Fatal(err)
	}
	r, _, err := s.Decode(b)
	if err != nil {
		f.t.Fatal(err)
	}
	f.requests = append(f.requests, r)
	if f.err != nil {
		return tl.Dynamic{}, f.err
	}
	if request.Name == "phone.getGroupCall" {
		out, err := s.Encode(f.result)
		if err != nil {
			f.t.Fatal(err)
		}
		got, _, err := s.Decode(out)
		return got, err
	}
	return tl.Dynamic{Name: "updatesTooLong"}, nil
}
func fixtureGroupResult(t string, id int64) tl.Dynamic {
	call := tl.Dynamic{Name: t, Fields: map[string]any{"id": id, "access_hash": int64(33), "participants_count": int32(0), "unmuted_video_limit": int32(1), "version": int32(1), "duration": int32(30)}}
	return tl.Dynamic{Name: "phone.groupCall", Fields: map[string]any{"call": call, "participants": []any{}, "participants_next_offset": "", "chats": []any{}, "users": []any{}}}
}
func TestOpenGroupCallDoesNotCreateOrJoin(t *testing.T) {
	for _, ref := range []tl.Dynamic{
		{Name: "inputGroupCall", Fields: map[string]any{"id": int64(430), "access_hash": int64(33)}},
		{Name: "inputGroupCallSlug", Fields: map[string]any{"slug": "fixture-slug"}},
		{Name: "inputGroupCallInviteMessage", Fields: map[string]any{"msg_id": int32(501)}},
	} {
		t.Run(ref.Name, func(t *testing.T) {
			f := &openCallFixture{t: t, result: fixtureGroupResult("groupCall", 430)}
			g, err := calls.OpenGroupCall(context.Background(), f, ref)
			if err != nil || g.CallID() != 430 {
				t.Fatal("resolve", err)
			}
			if len(f.requests) != 1 || f.requests[0].Name != "phone.getGroupCall" || f.requests[0].Fields["call"].(tl.Dynamic).Name != ref.Name {
				t.Fatal("not a read-only lookup", f.requests)
			}
			_, err = g.StreamChannels(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			normalized := f.requests[1].Fields["call"].(tl.Dynamic)
			if normalized.Name != "inputGroupCall" || normalized.Fields["id"] != int64(430) || normalized.Fields["access_hash"] != int64(33) {
				t.Fatal("bound handle did not reuse canonical ID")
			}
		})
	}
}
func TestOpenGroupCallRejectedWithoutHandle(t *testing.T) {
	ref := tl.Dynamic{Name: "inputGroupCall", Fields: map[string]any{"id": int64(430), "access_hash": int64(33)}}
	for _, r := range []tl.Dynamic{fixtureGroupResult("groupCall", 431), fixtureGroupResult("groupCallDiscarded", 430)} {
		f := &openCallFixture{t: t, result: r}
		g, err := calls.OpenGroupCall(context.Background(), f, ref)
		if g != nil || !errors.Is(err, calls.ErrCall) || len(f.requests) != 1 {
			t.Fatal("unexpected open result", err)
		}
	}
	f := &openCallFixture{t: t}
	_, err := calls.OpenGroupCall(context.Background(), f, tl.Dynamic{Name: "inputPeerSelf"})
	if !errors.Is(err, calls.ErrCall) || len(f.requests) != 0 {
		t.Fatal("invalid ref reached RPC")
	}
	f.err = errors.New("offline")
	_, err = calls.OpenGroupCall(context.Background(), f, ref)
	if !errors.Is(err, f.err) {
		t.Fatal("lookup error hidden")
	}
}
