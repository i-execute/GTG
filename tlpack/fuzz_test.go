package tlpack

import (
	"testing"

	"github.com/i-execute/GTG/internal/tlparse"
)

func FuzzDecode(f *testing.F) {
	decls, err := tlparse.Parse([]byte(miniSchemaV2))
	if err != nil {
		f.Fatal(err)
	}
	mini, err := Compile(decls)
	if err != nil {
		f.Fatal(err)
	}
	real := loadRegistry(f, "../schema/testdata/desktop_api_layer237.tl", "../schema/testdata/desktop_mtproto.tl")
	f.Add([]byte{0x01, 0xcc, 0xbb, 0xaa, 0x04, 0x00, 0x00, 0x00, 't', 'e', 's', 't'})
	f.Add([]byte{0xef, 0xbe, 0xad, 0xde})
	f.Add([]byte{})
	f.Add([]byte{0x02, 0xcc, 0xbb, 0xaa, 0, 0, 0, 0, 0x01, 0xcc, 0xbb, 0xaa})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 4096 {
			t.Skip()
		}
		DecodeWith(mini, data, Limits{})
		DecodeWith(real, data, Limits{})
		DecodeWith(mini, data, Limits{MaxInput: 64, MaxBytes: 16, MaxVector: 4, MaxDepth: 2})
	})
}

func FuzzCompile(f *testing.F) {
	f.Add([]byte("a#00000001 x:int = A;\n"))
	f.Add([]byte("a#00000001 flags:# x:flags.0?true = A;\n---functions---\nb#00000002 y:Vector<int> = A;\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 8192 {
			t.Skip()
		}
		decls, err := tlparse.Parse(data)
		if err != nil {
			return
		}
		Compile(decls)
	})
}
