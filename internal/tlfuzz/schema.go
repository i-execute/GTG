package tlfuzz

import (
	"strconv"

	"github.com/i-execute/GTG/tl"
)

func Schema() (*tl.Schema, error) {
	declarations := []tl.Declaration{{Name: "vector", Constructor: 0x1cb5c415, Result: "Vector t"}}
	types := []string{"int", "long", "double", "bytes", "string", "int128", "int256", "Vector<int>", "Vector<bytes>", "Node"}
	for index := 0; index < 96; index++ {
		fields := []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "flags2", Type: "#", Flag: -1}, {Name: "enabled", Type: "flags.0?true", Flag: 0}, {Name: "label", Type: "flags2.1?string", Flag: 1}, {Name: "value", Type: types[index%len(types)], Flag: -1}}
		if index%3 == 0 {
			fields = append(fields, tl.Field{Name: "nested", Type: "Node", Flag: -1})
		}
		declarations = append(declarations, tl.Declaration{Name: "fuzz_node_" + strconv.Itoa(index), Constructor: uint32(0x61000000 + index), Result: "Node", Fields: fields})
	}
	return tl.Build(declarations)
}
