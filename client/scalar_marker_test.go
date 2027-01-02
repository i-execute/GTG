package client

import (
	"encoding/binary"
	"errors"
	"math"
	"testing"
)

func TestScalarResultsDoNotAliasTransportMarkers(t *testing.T) {
	x := &Client{}
	s, reg := x.schemaNow(), x.registryNow()
	for _, name := range []string{"gzip_packed", "rpc_error"} {
		h, ok := s.Header(name)
		if !ok {
			t.Fatal(name)
		}
		for _, typ := range []string{"int", "long", "double"} {
			marker := uint64(h.Constructor)
			bits := marker | uint64(0x40100000)<<32
			raw := make([]byte, 8)
			binary.LittleEndian.PutUint64(raw, bits)
			if typ == "int" {
				raw = raw[:4]
			}
			for depth := 0; depth < 3; depth++ {
				v, matched, err := x.decodeResultWith(s, raw, typ)
				if err != nil || !matched || v.Name != typ {
					t.Fatalf("%s/%s/%d map %v", name, typ, depth, err)
				}
				o, matched, err := x.decodeObjectResult(raw, reg, typ)
				if err != nil || !matched || o == nil {
					t.Fatalf("%s/%s/%d object %v", name, typ, depth, err)
				}
				switch typ {
				case "int":
					got, ok := o.Value().Int32()
					if !ok || uint32(got) != h.Constructor || v.Fields["value"] != int32(h.Constructor) {
						t.Fatal(v, got)
					}
				case "long":
					got, ok := o.Value().Int64()
					if !ok || uint64(got) != bits || v.Fields["value"] != int64(bits) {
						t.Fatal(v, got)
					}
				case "double":
					got, ok := o.Value().Float64()
					if !ok || math.Float64bits(got) != bits || v.Fields["value"] != math.Float64frombits(bits) {
						t.Fatal(v, got)
					}
				}
				raw = packedResult(t, raw)
			}
		}
	}
	wire := objectWire(t, "rpc_error", map[string]any{"error_code": int32(400), "error_message": "BAD_REQUEST"})
	for _, typ := range []string{"int", "long", "double", "User"} {
		var e *RPCError
		if _, _, err := x.decodeResultWith(s, wire, typ); !errors.As(err, &e) || e.Code != 400 {
			t.Fatalf("genuine map RPC %s: %v", typ, err)
		}
		if _, _, err := x.decodeObjectResult(wire, reg, typ); !errors.As(err, &e) || e.Code != 400 {
			t.Fatalf("genuine object RPC %s: %v", typ, err)
		}
	}
}
