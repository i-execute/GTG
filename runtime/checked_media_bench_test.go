package runtime

import (
	"fmt"
	"strings"
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func BenchmarkCheckedMedia(b *testing.B) {
	peer := tl.Dynamic{Name: "inputPeerSelf"}
	active := schema.Builtin()
	for _, tc := range []struct{ count, caption int }{{1, 32}, {10, 32}, {10, 1024}} {
		b.Run(fmt.Sprintf("%dx%d", tc.count, tc.caption), func(b *testing.B) {
			msgs := make([]Message, tc.count)
			ids := make([]int64, tc.count)
			for i := range msgs {
				msgs[i] = activePhoto()
				msgs[i].Caption = telegramText(strings.Repeat("a", tc.caption))
				msgs[i].Media.Photo.FileReference = make([]byte, 64)
				ids[i] = int64(i + 1)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var err error
				if len(msgs) == 1 {
					_, err = BuildSendMediaRequestWithSchema(peer, &msgs[0], ids[0], nil, active)
				} else {
					_, err = BuildMultiMediaRequestWithSchema(peer, msgs, ids, nil, active)
				}
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
