package updates

import (
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestLegacyChannelDestinationRetainsPTSAndDifferenceClassification(t *testing.T) {
	old := tl.Dynamic{Name: "message", Fields: map[string]any{"to_id": tl.Dynamic{Name: "peerChannel", Fields: map[string]any{"channel_id": int32(22)}}}}
	v := tl.Dynamic{Name: "updateNewChannelMessage", Fields: map[string]any{"message": old}}
	if id, ok := channelID(v); !ok || id != 22 {
		t.Fatal("old channel lost", id, ok)
	}
	d := tl.Dynamic{Name: "updates.difference", Fields: map[string]any{"new_messages": []any{old}}}
	if got := differenceUpdates(d); len(got) != 1 || got[0].Name != "updateNewChannelMessage" {
		t.Fatal(got)
	}
	old.Fields["peer_id"] = tl.Dynamic{Name: "peerChat", Fields: map[string]any{"chat_id": int32(88)}}
	if _, ok := channelID(v); ok {
		t.Fatal("modern destination ignored")
	}
	if got := differenceUpdates(d); len(got) != 1 || got[0].Name != "updateNewMessage" {
		t.Fatal(got)
	}
}
