package tl

import (
	"errors"
	"testing"
)

func TestLegacyEncoderRejectsCyclesAndByteLengthOverflow(t *testing.T) {
	s, err := Build([]Declaration{
		{Name: "node", Constructor: 1, Result: "Node", Fields: []Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "child", Type: "flags.0?Node", Flag: 0}}},
		{Name: "data", Constructor: 2, Result: "Data", Fields: []Field{{Name: "bytes", Type: "bytes", Flag: -1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	cyclic := Dynamic{Name: "node", Fields: map[string]any{}}
	cyclic.Fields["child"] = cyclic
	if _, err := s.Encode(cyclic); !errors.Is(err, ErrLimit) {
		t.Fatal("cyclic map encoding was not bounded", err)
	}
	if _, err := s.Encode(Dynamic{Name: "data", Fields: map[string]any{"bytes": make([]byte, 1<<24)}}); !errors.Is(err, ErrLimit) {
		t.Fatal("legacy byte length overflow was accepted", err)
	}
}
