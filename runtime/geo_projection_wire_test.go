package runtime

import (
	"errors"
	"math"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func TestGeoWireDoesNotInventCoordinatesOrLosePrecision(t *testing.T) {
	for _, name := range []string{"messageMediaGeo", "messageMediaVenue", "messageMediaGeoLive"} {
		t.Run(name, func(t *testing.T) {
			geo := retainedValue(t, "geoPoint", map[string]any{"lat": 0.0, "long": 0.0, "accuracy_radius": int32(47)})
			f := map[string]any{"geo": geo}
			if name == "messageMediaGeoLive" {
				f["heading"] = int32(355)
				f["period"] = int32(math.MaxInt32)
				f["proximity_notification_radius"] = int32(200)
			}
			m := retainedMessage(t, retainedValue(t, name, f), false)
			if m.Location() == nil || m.Location().Accuracy != 47 || m.Kind != m.Media.Kind {
				t.Errorf("%s %v nested=%s loc=%+v", name, m.Kind, m.Media.Kind, m.Location())
			}
			r, e := InputMediaFromMessage(m)
			if e != nil {
				t.Fatal(e)
			}
			r = retainedWire(t, r)
			out := r.Fields["geo_point"].(tl.Dynamic)
			if out.Fields["accuracy_radius"] != int32(47) || out.Fields["lat"] != 0.0 || out.Fields["long"] != 0.0 {
				t.Errorf("valid real origin: %+v", out)
			}
			if name == "messageMediaGeoLive" && (r.Fields["period"] != int32(math.MaxInt32) || r.Fields["proximity_notification_radius"] != int32(200) || r.Fields["heading"] != int32(355)) {
				t.Errorf("truncated live metadata: %+v", r)
			}
			f["geo"] = tl.Dynamic{Name: "geoPointEmpty"}
			empty := retainedMessage(t, retainedValue(t, name, f), false)
			if empty.Location() != nil {
				t.Errorf("empty point is not a real 0,0: %+v", empty.Location())
			}
			if _, err := InputMediaFromMessage(empty); !errors.Is(err, ErrInputMedia) {
				t.Errorf("empty point forwarded: %v", err)
			}
		})
	}
}

func TestBotProtectedMediaIsNotConvertedToPersistentInput(t *testing.T) {
	m := decodeBot(t, `{"message_id":1,"date":1,"chat":{"id":2,"type":"private"},"has_protected_content":true,"location":{"latitude":51,"longitude":4}}`)
	if _, e := InputMediaFromMessage(m); !errors.Is(e, ErrInputMedia) {
		t.Fatal(e)
	}
}

func TestGeoNumericBoundsAndMissingInput(t *testing.T) {
	for _, wire := range []string{`{"longitude":0}`, `{"latitude":"bad","longitude":0}`, `{"latitude":91,"longitude":0}`, `{"latitude":0,"longitude":-181}`} {
		m := decodeBot(t, `{"message_id":1,"date":1,"chat":{"id":2,"type":"private"},"location":`+wire+`}`)
		if m.Location() != nil || m.Kind == KindLocation {
			t.Fatal(wire, m)
		}
	}
	for _, loc := range []LocationMedia{{Latitude: math.NaN()}, {Longitude: math.Inf(1)}, {Accuracy: -1}, {Live: true, Period: math.MaxInt32 + 1}, {Live: true, Period: 600, Radius: math.MaxInt32 + 1}, {Live: true, Period: 600, Heading: 361}} {
		m := &Message{Kind: KindLocation, Media: &Media{Location: &loc}}
		if _, e := InputMediaFromMessage(m); !errors.Is(e, ErrInputMedia) {
			t.Fatal(loc, e)
		}
	}
}
