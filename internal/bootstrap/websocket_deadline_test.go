package bootstrap

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

type wsExpiringRead struct {
	wsFakeConn
	cut     int
	expired bool
}

func (s *wsExpiringRead) Read(p []byte) (int, error) {
	if !s.expired && s.pos == s.cut {
		s.expired = true
		return 0, os.ErrDeadlineExceeded
	}
	if !s.expired && s.pos < s.cut {
		p = p[:min(len(p), s.cut-s.pos)]
	}
	return s.wsFakeConn.Read(p)
}
func TestWSReadResumesAtDeadline(t *testing.T) {
	for _, tc := range []struct{ n, cut int }{{20, 1}, {20, 8}, {4096, 3}, {4096, 35}, {65536, 5}, {65536, 13444}} {
		t.Run(fmt.Sprintf("%d_%d", tc.n, tc.cut), func(t *testing.T) {
			body := bytes.Repeat([]byte{77}, tc.n)
			h := []byte{0x82, byte(tc.n)}
			if tc.n > 65535 {
				h = make([]byte, 10)
				h[0] = 0x82
				h[1] = 127
				binary.BigEndian.PutUint64(h[2:], uint64(tc.n))
			} else if tc.n > 125 {
				h = []byte{0x82, 126, 0, 0}
				binary.BigEndian.PutUint16(h[2:], uint16(tc.n))
			}
			wire := append(append(h, body...), 0x82, 1, 99)
			src := &wsExpiringRead{wsFakeConn: wsFakeConn{data: wire}, cut: tc.cut}
			ws := &wsConn{raw: src}
			out := make([]byte, tc.n)
			if n, e := ws.Read(out); n != 0 || !errors.Is(e, os.ErrDeadlineExceeded) {
				t.Fatalf("first read: %d, %v", n, e)
			}
			if e := ws.SetReadDeadline(time.Time{}); e != nil {
				t.Fatal(e)
			}
			if n, e := io.ReadFull(ws, out); n != len(out) || e != nil || !bytes.Equal(body, out) {
				t.Fatalf("after deadline: %d, %v", n, e)
			}
			if n, e := ws.Read(out[:1]); n != 1 || e != nil || out[0] != 99 {
				t.Fatalf("next frame %d, %v", n, e)
			}
		})
	}
}
