package runtime

import (
	"github.com/i-execute/GTG/tl"
	"testing"
)

func TestInlineQueryOriginAndChosenTargetAcrossTransports(t *testing.T) {
	geo := retainedValue(t, "geoPoint", map[string]any{"lat": 51.5, "long": 4.5, "accuracy_radius": int32(13)})
	for ctor, kind := range map[string]string{"inlineQueryPeerTypeSameBotPM": "sender", "inlineQueryPeerTypePM": "private", "inlineQueryPeerTypeBotPM": "private", "inlineQueryPeerTypeChat": "group", "inlineQueryPeerTypeMegagroup": "supergroup", "inlineQueryPeerTypeBroadcast": "channel"} {
		raw := retainedWire(t, retainedValue(t, "updateBotInlineQuery", map[string]any{"query_id": int64(1), "user_id": int64(2), "geo": geo, "peer_type": tl.Dynamic{Name: ctor}, "query": "q", "offset": "off"}))
		u, e := DecodeMTProtoUpdate(raw)
		if e != nil || len(u) != 1 {
			t.Fatal(e)
		}
		q := u[0].Copy().InlineQuery
		b, e := DecodeBotUpdate([]byte(`{"update_id":4,"inline_query":{"id":"1","from":{"id":2},"chat_type":"` + kind + `","offset":"off","query":"q","location":{"latitude":51.5,"longitude":4.5,"horizontal_accuracy":13}}}`))
		if e != nil {
			t.Fatal(e)
		}
		for _, x := range []*InlineQuery{q, b.Copy().InlineQuery} {
			if x.ChatType.String() != kind || x.Origin == nil || x.Origin.Latitude != 51.5 || x.Origin.Accuracy != 13 {
				t.Fatalf("%s: %+v", ctor, x)
			}
		}
	}
	for _, target := range []tl.Dynamic{
		retainedValue(t, "inputBotInlineMessageID", map[string]any{"dc_id": int32(2), "id": int64(555), "access_hash": int64(-900)}),
		retainedValue(t, "inputBotInlineMessageID64", map[string]any{"dc_id": int32(3), "owner_id": int64(789), "id": int32(444), "access_hash": int64(125)}),
	} {
		raw := retainedWire(t, retainedValue(t, "updateBotInlineSend", map[string]any{"user_id": int64(2), "id": "r", "query": "q", "msg_id": target, "geo": geo}))
		u, e := DecodeMTProtoUpdate(raw)
		if e != nil || len(u) != 1 {
			t.Fatal(e)
		}
		got := u[0].Copy().ChosenInlineResult
		delete(raw.Fields["msg_id"].(tl.Dynamic).Fields, "id")
		if got.MTProtoInlineID == nil || got.MTProtoInlineID.Name != target.Name || got.MTProtoInlineID.Fields["id"] != target.Fields["id"] || got.Origin == nil || got.Origin.Longitude != 4.5 {
			t.Fatal(got)
		}
	}
	b, e := DecodeBotUpdate([]byte(`{"update_id":4,"chosen_inline_result":{"result_id":"r","from":{"id":2},"query":"q","inline_message_id":"opaque","location":{"latitude":51.5,"longitude":4.5}}}`))
	if e != nil {
		t.Fatal(e)
	}
	o := b.Copy().ChosenInlineResult
	if o.InlineMessageID.String() != "opaque" || o.Origin == nil || o.MTProtoInlineID != nil {
		t.Fatal(o)
	}
}
