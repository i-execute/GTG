package runtime

import (
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/i-execute/GTG/schema"
)

func TestPhotoProjectionChoosesFullestDimensionsRegardlessOfOrder(t *testing.T) {
	for i, small := range []string{`{"file_id":"sm","file_unique_id":"us","width":90,"height":120,"file_size":65535}`, `{"file_id":"sm","file_unique_id":"us","width":90,"height":120}`} {
		large := `{"file_id":"xl","file_unique_id":"ux","width":1200,"height":700}`
		for _, both := range []string{large + "," + small, small + "," + large} {
			m := decodeBot(t, fmt.Sprintf(`{"message_id":%d,"date":1,"chat":{"id":2,"type":"private"},"photo":[%s]}`, i+1, both))
			if p := m.Photo(); p == nil || p.Width != 1200 || p.Height != 700 || string(p.FileID) != "xl" || string(p.FileUniqueID) != "ux" || len(p.Sizes) != 2 {
				t.Fatalf("photo = %+v", p)
			}
		}
	}
}
func TestNativeProgressiveAndCachedPhotoSizesFromWire(t *testing.T) {
	sm := retainedValue(t, "photoSize", map[string]any{"type": "s", "w": int32(90), "h": int32(120), "size": int32(64000)})
	xl := retainedValue(t, "photoSizeProgressive", map[string]any{"type": "w", "w": int32(1200), "h": int32(700), "sizes": []any{int32(17), int32(67), int32(2048)}})
	cached := retainedValue(t, "photoCachedSize", map[string]any{"type": "c", "w": int32(100), "h": int32(200), "bytes": []byte{11, 22, 33}})
	stripped := retainedValue(t, "photoStrippedSize", map[string]any{"type": "i", "bytes": []byte{7, 9}})
	for _, sizes := range [][]any{{xl, cached, sm, stripped}, {stripped, sm, cached, xl}} {
		p := retainedPhoto(t)
		p.Fields["sizes"] = sizes
		m := retainedMessage(t, retainedValue(t, "messageMediaPhoto", map[string]any{"photo": p}), false)
		got := m.Photo()
		if got == nil || got.Width != 1200 || got.Height != 700 || len(got.Sizes) != 4 {
			t.Fatalf("native photo=%+v", got)
		}
		owned := (Update{Message: m}).Copy().Message
		for idx, s := range got.Sizes {
			switch string(s.Type) {
			case "w":
				if s.Size != 2048 || fmt.Sprint(s.ProgressiveSizes) != "[17 67 2048]" {
					t.Fatalf("progressive=%+v", s)
				}
				if len(s.ProgressiveSizes) > 0 {
					s.ProgressiveSizes[0] = 0
					if owned.Photo().Sizes[idx].ProgressiveSizes[0] != 17 {
						t.Fatal("copied image shares progressive steps")
					}
				}
			case "c":
				if s.Size != 3 || len(s.Data) != 3 {
					t.Fatalf("cached=%+v", s)
				}
			}
		}
	}
}

func TestIndependentProgressivePhotoWire(t *testing.T) {
	raw, e := os.ReadFile("testdata/telethon-progressive-photo.hex")
	if e != nil {
		t.Fatal(e)
	}
	b, e := hex.DecodeString(strings.TrimSpace(string(raw)))
	if e != nil {
		t.Fatal(e)
	}
	v, u, e := schema.Builtin().Decode(b)
	if e != nil || u != nil {
		t.Fatal(e, u)
	}
	m := DecodeMTProtoMessageValue(v)
	if m == nil || m.Photo() == nil {
		t.Fatal(m)
	}
	p := m.Photo()
	if p.Width != 1200 || p.Height != 700 || len(p.Sizes) != 3 || fmt.Sprint(p.Sizes[0].ProgressiveSizes) != "[17 67 2048]" || p.Sizes[0].Size != 2048 || p.Sizes[1].Size != 9 {
		t.Fatalf("photo = %+v", p)
	}
}
