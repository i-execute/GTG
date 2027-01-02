package calls

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/tl"
)

type groupResult func(tl.Dynamic) tl.Dynamic

func (f groupResult) Call(_ context.Context, r tl.Dynamic) (tl.Dynamic, error) { return f(r), nil }
func TestExistingGroupCannotBeRetargeted(t *testing.T) {
	g := &GroupCall{callID: 42, accessHash: 150}
	both := groupUpdates(42, 151)
	unrelated := groupUpdates(88, 99).Fields["updates"].([]any)[0]
	both.Fields["updates"] = append(both.Fields["updates"].([]any), unrelated)
	g.absorbUpdates(both)
	got := g.inputCall().Fields
	if got["id"] != int64(42) || got["access_hash"] != int64(151) {
		t.Fatal("handle changed to unrelated group", got["id"])
	}
}
func TestCreationWithoutResolvableIDDoesNotReturnAHandle(t *testing.T) {
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	dup := groupUpdates(42, 150)
	dup.Fields["updates"] = append(dup.Fields["updates"].([]any), groupUpdates(92, 155).Fields["updates"].([]any)[0])
	for _, result := range []tl.Dynamic{{Name: "updatesTooLong"}, dup} {
		count := 0
		g, out, err := CreateGroupCall(context.Background(), groupResult(func(_ tl.Dynamic) tl.Dynamic { count++; return result }), peer, "sample", false, nil)
		if g != nil || !errors.Is(err, ErrGroupCallUnresolved) || out.Name != result.Name || count != 1 {
			t.Fatal("unconfirmed action was reported as usable or retried", count, err)
		}
	}
}
