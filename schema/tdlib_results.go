package schema

import (
	"fmt"
	"strings"

	"github.com/i-execute/GTG/tl"
)

func checkTDLibResults(decls []tl.Declaration) error {
	types := make(map[string]struct{}, len(decls)/2)
	for _, d := range decls {
		if !d.Function {
			types[d.Result] = struct{}{}
		}
	}
	for _, d := range decls {
		if d.Function && !knownTDLibBoxedType(d.Result, types, d.Fields) {
			return fmt.Errorf("%w: %s has no constructor for RPC result %s", ErrValidate, d.Name, d.Result)
		}
		for _, f := range d.Fields {
			if !knownTDLibBoxedType(f.Type, types, d.Fields) {
				return fmt.Errorf("%w: %s.%s has no constructor for field type %s", ErrValidate, d.Name, f.Name, f.Type)
			}
		}
	}
	return nil
}

func knownTDLibBoxedType(expr string, types map[string]struct{}, fields []tl.Field) bool {
	if i := strings.IndexByte(expr, '?'); i >= 0 {
		expr = expr[i+1:]
	}
	for (strings.HasPrefix(expr, "Vector<") || strings.HasPrefix(expr, "vector<")) && strings.HasSuffix(expr, ">") {
		expr = expr[7 : len(expr)-1]
	}
	switch expr {
	case "#", "Object", "int", "long", "double", "string", "bytes", "int128", "int256", "true":
		return true
	}
	if strings.HasPrefix(expr, "%") || strings.HasPrefix(expr, "!") {
		return true
	}
	if _, ok := types[expr]; ok {
		return true
	}
	last := expr
	if i := strings.LastIndexByte(last, '.'); i >= 0 {
		last = last[i+1:]
	}
	if last != "" && last[0] >= 'a' && last[0] <= 'z' {
		return true
	}
	for _, f := range fields {
		typ := f.Type
		if i := strings.IndexByte(typ, '?'); i >= 0 {
			typ = typ[i+1:]
		}
		if strings.HasPrefix(typ, "!") && typ[1:] == expr {
			return true
		}
	}
	return false
}
