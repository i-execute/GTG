package schema

import (
	"bytes"
	"compress/flate"
	"io"
	"testing"
)

func BenchmarkBuiltinBundleUnmask(b *testing.B) {
	for i := 0; i < b.N; i++ {
		masked := make([]byte, len(builtinBundle)-16)
		copy(masked, builtinBundle[16:])
		xorBuiltinStream(masked, builtinBundle[:16])
		zr := flate.NewReader(bytes.NewReader(masked))
		raw, err := io.ReadAll(zr)
		if err != nil {
			b.Fatal(err)
		}
		zr.Close()
		if len(raw) == 0 {
			b.Fatal("empty")
		}
	}
}
