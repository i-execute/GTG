package bootstrap

import (
	"io"
	"reflect"
	"testing"
)

func TestDirectBatchCountsOnlyBytesAccepted(t *testing.T) {
	for _, tr := range []Transport{Abridged, Intermediate} {
		head := 4
		if tr == Abridged {
			head = 1
		}
		sizes := []int{head + 4, head + 8, head + 12}
		for _, limit := range []int{0, 1, head + 4, head + 5, sizes[0] + sizes[1], sumCounts(sizes) - 1, sumCounts(sizes)} {
			conn := &limitedFrameConn{remaining: limit}
			x := Connection{connection: conn, transport: tr}
			packets := [][]byte{make([]byte, 4), make([]byte, 8), make([]byte, 12)}
			counts, e := x.WritePacketsTracked(packets)
			want := make([]int, len(sizes))
			rem := limit
			for i, n := range sizes {
				want[i] = min(n, rem)
				rem -= want[i]
			}
			if e != io.ErrClosedPipe || !reflect.DeepEqual(counts, want) || sumCounts(counts) != conn.written.Len() {
				t.Fatalf("transport=%v cutoff=%v reported=%v actual=%v error=%v", tr, limit, counts, want, e)
			}
		}
	}
}
