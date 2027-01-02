package tlpack

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/i-execute/GTG/tl"
)

// DynamicResultValue converts a legacy Call result envelope using the result
// type of the original request, including generic query wrappers.
func DynamicResultValue(reg *Registry, expr string, result tl.Dynamic) (Value, error) {
	if reg == nil {
		return Value{}, ErrRegistry
	}
	if len(expr) > 4096 || strings.Count(expr, "<") > DefaultLimits().MaxDepth {
		return Value{}, ErrLimit
	}
	item, err := parseTypeOp(reg, expr)
	if err != nil {
		return Value{}, err
	}
	var raw any = result
	switch item.kind {
	case opBoxed, opBare:
		if marker, _ := result.Fields["_"].(string); marker == "unknownConstructor" {
			wire, ok := result.Fields["_raw"].([]byte)
			id, idOK := result.Fields["_cid"].(uint32)
			if item.kind != opBoxed || !ok || !idOK || len(wire) < 4 || len(wire) > DefaultLimits().MaxInput || binary.LittleEndian.Uint32(wire) != id {
				return Value{}, ErrCodec
			}
			owned := append([]byte(nil), wire...)
			decoded, unknown, err := DecodeResult(reg, owned, DefaultLimits(), expr)
			if err != nil {
				return Value{}, err
			}
			if unknown != nil {
				return VUnknown(*unknown), nil
			}
			return decoded, nil
		}
	case opVector, opBareVector:
		if result.Name != expr && result.Name != "Vector" {
			return Value{}, fmt.Errorf("%w: want %s result", ErrCodec, expr)
		}
		raw = result.Fields["items"]
	default:
		if result.Name != expr {
			return Value{}, fmt.Errorf("%w: want %s result", ErrCodec, expr)
		}
		raw = result.Fields["value"]
	}
	value, err := dynamicFieldToValue(reg, &item, raw, 0, false)
	if err != nil {
		return Value{}, err
	}
	if err = validateOpValue(&item, value); err != nil {
		return Value{}, err
	}
	return value, nil
}
