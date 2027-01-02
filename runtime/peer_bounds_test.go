package runtime

import (
	"math"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestRawNativePeerCannotChangeItsNamespace(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		bad       []int64
	}{
		{"peerUser", "user_id", []int64{0, -12, 1 << 40, math.MaxInt64}}, {"peerChat", "chat_id", []int64{0, -7, 1000000000000, math.MinInt64}}, {"peerChannel", "channel_id", []int64{0, -1000000000007, 997852516353, 3000000000001, math.MaxInt64}},
	} {
		for _, id := range tc.bad {
			p := retainedWire(t, retainedValue(t, tc.name, map[string]any{tc.key: id}))
			if ch := dynamicChat(p); ch.ID != 0 {
				t.Errorf("%s(%d) became unrelated %s/%d", tc.name, id, ch.Type.String(), ch.ID)
			}
		}
	}
}
func TestMalformedDeleteIDsDoNotAddressAnUnrelatedMessage(t *testing.T) {
	for _, x := range [][]any{{int64(1<<32 + 9)}, {int32(-7)}, {int32(0)}} {
		_, err := DecodeMTProtoUpdate(tl.Dynamic{Name: "updateDeleteMessages", Fields: map[string]any{"messages": x}})
		if err == nil {
			t.Fatalf("invalid message id projected to valid delete: %#v", x)
		}
	}
}

func TestNativePeerMarkCorrespondsToEntityCacheLimits(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		raw, want int64
	}{
		{"peerUser", "user_id", 1, 1}, {"peerUser", "user_id", 1<<40 - 1, 1<<40 - 1}, {"peerChat", "chat_id", 999999999999, -999999999999}, {"peerChannel", "channel_id", 997852516352, -1997852516352}, {"peerChannel", "channel_id", 1002147483649, -2002147483649}, {"peerChannel", "channel_id", 3000000000000, -4000000000000},
	} {
		p := retainedWire(t, retainedValue(t, tc.name, map[string]any{tc.key: tc.raw}))
		if id := dynamicChat(p).ID; id != tc.want {
			t.Fatalf("%v %v", tc, id)
		}
	}
}
