package bootstrap

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"testing"
)

func TestWSEmptyInitialFragment(t *testing.T) {
	for _, wire := range [][]byte{{0x02, 0, 0x80, 3, 'G', 'T', 'G'}, {0x02, 0, 0x00, 0, 0x00, 2, 'G', 'T', 0x80, 1, 'G'}, {0x02, 0, 0x80, 0, 0x82, 3, 'G', 'T', 'G'}} {
		ws := &wsConn{raw: &wsFakeConn{data: wire}}
		var got [3]byte
		if _, e := io.ReadFull(ws, got[:]); e != nil || string(got[:]) != "GTG" {
			t.Fatalf("payload=%q err=%v", got, e)
		}
	}
}
func BenchmarkWSBinaryFrameRead(b *testing.B) {
	for _, n := range []int{1024, 64 << 10, 512 << 10} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			h := []byte{0x82, 126, 0, 0}
			if n <= 65535 {
				binary.BigEndian.PutUint16(h[2:], uint16(n))
			} else {
				h = make([]byte, 10)
				h[0] = 0x82
				h[1] = 127
				binary.BigEndian.PutUint64(h[2:], uint64(n))
			}
			src := &wsFakeConn{data: append(h, bytes.Repeat([]byte{77}, n)...)}
			ws := &wsConn{raw: src}
			dst := make([]byte, n)
			b.ReportAllocs()
			b.SetBytes(int64(n))
			b.ResetTimer()
			for range b.N {
				src.pos = 0
				if got, e := io.ReadFull(ws, dst); e != nil || got != n {
					b.Fatal(got, e)
				}
			}
		})
	}
}
