//go:build fullfuzz

package tl_test

import (
	"testing"

	"github.com/i-execute/GTG/internal/tlgen"
	"github.com/i-execute/GTG/tl"
)

func FuzzFullGeneratedDynamicDecode(f *testing.F) {
	schema := tlgen.Schema()
	for _, declaration := range schema.Declarations() {
		seed := make([]byte, 4)
		seed[0] = byte(declaration.Constructor)
		seed[1] = byte(declaration.Constructor >> 8)
		seed[2] = byte(declaration.Constructor >> 16)
		seed[3] = byte(declaration.Constructor >> 24)
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 1<<20 {
			t.Skip()
		}
		_, _, _ = schema.DecodeWithLimits(input, tl.Limits{MaxInput: 1 << 20, MaxBytes: 1 << 18, MaxVector: 4096, MaxDepth: 16})
	})
}
