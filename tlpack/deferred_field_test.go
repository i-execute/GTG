package tlpack

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestDeferredLargeFieldBeforeSmallSuffix(t *testing.T) {
	r := compileText(t, `wrap#aabbcc10 small:bytes x:bytes after:bytes n:long tail:bytes = Wrap;`)
	part := func(w []byte, v []byte) []byte {
		if len(v) < 254 {
			w = append(w, byte(len(v)))
		} else {
			w = binary.LittleEndian.AppendUint32(w, uint32(len(v))<<8|254)
		}
		w = append(w, v...)
		return append(w, make([]byte, (-len(w))&3)...)
	}
	for _, shape := range [][4]int{{1, 253, 5, 7}, {0, 254, 5, 7}, {141, 256, 5, 1}, {184, 257, 17, 29}, {1, 4096, 2, 0}, {1, 4097, 5, 7}, {3, 699, 512, 1}, {0, 254, 128, 64}, {0, 8193, 4097, 12343}} {
		input := make([][]byte, 4)
		for i, n := range shape {
			input[i] = bytes.Repeat([]byte{byte('a' + i)}, n)
		}
		o, e := r.BuildAny("wrap", map[string]any{"small": input[0], "x": input[1], "after": input[2], "n": 92, "tail": input[3]})
		if e != nil {
			t.Fatal(e)
		}
		want := binary.LittleEndian.AppendUint32(nil, 0xaabbcc10)
		for _, v := range input[:3] {
			want = part(want, v)
		}
		want = binary.LittleEndian.AppendUint64(want, 92)
		want = part(want, input[3])
		got, e := Encode(o)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatalf("wire mismatch %v: %v", shape, e)
		}
		sz, e := EncodedSize(o)
		if e != nil || sz != len(want) {
			t.Fatal(shape, sz, e)
		}
		for _, c := range []int{1, 35, len(want) + 5} {
			dst := make([]byte, 1, c)
			dst[0] = 23
			out, e := EncodeTo(dst, o)
			if e != nil || out[0] != 23 || !bytes.Equal(out[1:], want) {
				t.Fatal(shape, c, e)
			}
		}
	}
}
