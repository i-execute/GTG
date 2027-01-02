package tlparse

import "github.com/i-execute/GTG/tl"

var ErrParse = tl.ErrParse

func Parse(source []byte) ([]tl.Declaration, error)     { return tl.ParseDeclarations(string(source)) }
func ParseString(text string) ([]tl.Declaration, error) { return tl.ParseDeclarations(text) }
