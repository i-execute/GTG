package tl_test

import (
	"encoding/binary"
	"testing"

	"github.com/i-execute/GTG/internal/tlfuzz"
	"github.com/i-execute/GTG/tl"
)

func FuzzDynamicDecode(f *testing.F) {
	schema, err := tlfuzz.Schema()
	if err != nil {
		f.Fatal(err)
	}
	for _, declaration := range schema.Declarations() {
		seed := make([]byte, 4)
		binary.LittleEndian.PutUint32(seed, declaration.Constructor)
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 1<<20 {
			t.Skip()
		}
		limits := tl.Limits{MaxInput: 1 << 20, MaxBytes: 1 << 18, MaxVector: 4096, MaxDepth: 16}
		_, _, _ = schema.DecodeWithLimits(input, limits)
		_, _, _ = schema.DecodeZeroCopyWithLimits(input, limits)
	})
}
