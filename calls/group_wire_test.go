package calls

import (
	"context"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

type wireGroupInvoker struct{ last tl.Dynamic }

func (w *wireGroupInvoker) Call(_ context.Context, v tl.Dynamic) (tl.Dynamic, error) {
	s := schema.Builtin()
	b, err := s.Encode(v)
	if err != nil {
		return tl.Dynamic{}, err
	}
	got, _, err := s.Decode(b)
	if err != nil {
		return tl.Dynamic{}, err
	}
	w.last = got
	return groupUpdates(123, 456), nil
}
func TestGroupBoxedBoolsOnWire(t *testing.T) {
	ctx := context.Background()
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	i := &wireGroupInvoker{}
	g, _, err := CreateGroupCall(ctx, i, peer, "local", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []bool{false, true} {
		want := "boolFalse"
		if value {
			want = "boolTrue"
		}
		if _, err := g.ToggleSettings(ctx, &value, &value); err != nil {
			t.Errorf("toggle: %v", err)
		} else {
			for _, field := range []string{"join_muted", "messages_enabled"} {
				v, _ := i.last.Fields[field].(tl.Dynamic)
				if v.Name != want {
					t.Errorf("%s became %v", field, v.Name)
				}
			}
		}
		if _, err := StreamRtmpURL(ctx, i, peer, value, false); err != nil {
			t.Errorf("stream URL: %v", err)
		} else {
			v, _ := i.last.Fields["revoke"].(tl.Dynamic)
			if v.Name != want {
				t.Errorf("revoke became %s", v.Name)
			}
		}
	}
	if _, err := g.EditParticipant(ctx, peer, true, 100, true, true); err != nil {
		t.Fatal("edit participant", err)
	}
}
func TestGroupEditFalseDiffersFromAbsent(t *testing.T) {
	ctx := context.Background()
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	i := &wireGroupInvoker{}
	g, _, err := CreateGroupCall(ctx, i, peer, "local", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := false
	zero := int32(0)
	if _, err := g.EditParticipantWithOptions(ctx, peer, ParticipantEdit{Muted: &f, Volume: &zero, VideoPaused: &f, PresentationPaused: &f}); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"muted", "video_paused", "presentation_paused"} {
		v, _ := i.last.Fields[field].(tl.Dynamic)
		if v.Name != "boolFalse" {
			t.Fatal("missing explicit false", field)
		}
	}
	if i.last.Fields["volume"] != int32(0) {
		t.Fatal("zero volume omitted")
	}
	for _, field := range []string{"raise_hand", "video_stopped"} {
		if _, ok := i.last.Fields[field]; ok {
			t.Fatal("unchanged field was set", field)
		}
	}
}
