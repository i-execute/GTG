package tlparse

import (
	"bytes"
	"errors"
	"strconv"
	"text/scanner"
)

var ErrLayer = errors.New("gtg: invalid MTProto layer source")

type headerToken struct {
	kind rune
	name string
	line int
}

// Layer reads the decimal constant used by TDLib's Version.h. This is not a
// C++ preprocessor: conflicting definitions and expressions are rejected.
func Layer(source []byte) (int, error) {
	var s scanner.Scanner
	s.Init(bytes.NewReader(source))
	clean := true
	s.Error = func(*scanner.Scanner, string) { clean = false }
	read := func() headerToken {
		kind := s.Scan()
		t := headerToken{kind: kind, line: s.Position.Line}
		if kind == scanner.Ident || kind == scanner.Int {
			t.name = s.TokenText()
		}
		return t
	}
	var older, previous headerToken
	value := 0
	for tok := read(); tok.kind != scanner.EOF; {
		macro := older.kind == '#' && previous.name == "define" && previous.line == tok.line
		declaration := previous.kind == 0 || previous.name == "int32" || previous.name == "int32_t" || previous.name == "int" || previous.name == "long" || previous.name == "auto"
		if tok.name != "MTPROTO_LAYER" || !macro && !declaration {
			older, previous, tok = previous, tok, read()
			continue
		}
		next := read()
		if !macro {
			if next.kind != '=' {
				older, previous, tok = previous, tok, next
				continue
			}
			next = read()
		}
		if next.kind != scanner.Int || len(next.name) == 0 || next.name[0] == '0' || macro && next.line != tok.line {
			return 0, ErrLayer
		}
		n, e := strconv.ParseInt(next.name, 10, 32)
		if e != nil || n <= 0 || value != 0 && value != int(n) {
			return 0, ErrLayer
		}
		tail := read()
		if !macro && tail.kind != ';' || macro && tail.kind != scanner.EOF && tail.line == next.line && tail.kind != ';' {
			return 0, ErrLayer
		}
		if tail.kind == ';' {
			tail = read()
		}
		value = int(n)
		older, previous = headerToken{}, headerToken{}
		tok = tail
	}
	if !clean || value == 0 {
		return 0, ErrLayer
	}
	return value, nil
}
