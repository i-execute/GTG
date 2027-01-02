package tl_test

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"reflect"
	"testing"

	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestImplicitTLVectorUsesWireIntrinsicWithoutExtraDeclaration(t *testing.T) {
	const tail = "\nshape#0f101112 items:Vector<Vector<int>> = Shape;\n---functions---\ndemo.fetch#b4bbe5a7 = Vector<Vector<int>>;"
	for _, tc := range []struct {
		name, prelude string
		count         int
	}{{"implicit", "vector {t:Type} # [ t ] = Vector t;", 2}, {"explicit", "vector#1cb5c415 {t:Type} # [ t ] = Vector t;", 3}, {"composed", "", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			s, e := tl.ParseSchema([]byte(tc.prelude + tail))
			if e != nil {
				t.Fatal(e)
			}
			if s.Len() != tc.count {
				t.Fatalf("intrinsic changed public declaration count %d", s.Len())
			}
			reg, e := tlpack.Compile(s.Declarations())
			if e != nil {
				t.Fatal(e)
			}
			wire, _ := hex.DecodeString("15c4b51c0100000015c4b51c01000000feffffff")
			want := []any{[]any{int32(-2)}}
			got, u, e := s.DecodeExpect(wire, "Vector<Vector<int>>")
			if e != nil || u != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("decode typed result=%#v %v %v", got, u, e)
			}
			cp, unknown, e := tlpack.DecodeResult(reg, wire, tlpack.Limits{}, "Vector<Vector<int>>")
			if e != nil || unknown != nil {
				t.Fatal(e, unknown)
			}
			outer, ok := cp.List()
			if !ok || len(outer) != 1 {
				t.Fatal(cp)
			}
			fields := map[string]any{"items": want}
			req := tl.Dynamic{Name: "shape", Fields: fields}
			full := append([]byte{0x12, 0x11, 0x10, 0x0f}, wire...)
			for _, encode := range []func(tl.Dynamic) ([]byte, error){s.Encode, s.EncodeStrict} {
				b, e := encode(req)
				if e != nil || !bytes.Equal(b, full) {
					t.Fatalf("wire=%x want=%x: %v", b, full, e)
				}
			}
			for _, size := range []func(tl.Dynamic) (int, error){s.EncodedSize, s.EncodedSizeStrict} {
				n, e := size(req)
				if e != nil || n != len(full) {
					t.Fatal(n, e)
				}
			}
			packed, _, e := reg.EncodeAnyTo(nil, "shape", fields)
			if e != nil || !bytes.Equal(packed, full) {
				t.Fatal(e, packed)
			}
			for _, decode := range []func([]byte) (tl.Dynamic, *tl.Unknown, error){s.Decode, s.DecodeZeroCopy} {
				r, u, e := decode(full)
				if e != nil || u != nil || !reflect.DeepEqual(r.Fields, fields) {
					t.Fatal(r, u, e)
				}
			}
			for _, bad := range [][]byte{wire[:7], append(bytes.Clone(wire), 0), append([]byte{0, 0, 0, 0}, wire[4:]...), append(bytes.Clone(wire[:8]), wire[12:]...)} {
				if _, _, e := s.DecodeExpect(bad, "Vector<Vector<int>>"); e == nil {
					t.Fatalf("accepted malformed %x", bad)
				}
			}
			bare, _ := hex.DecodeString("01000000feffffff")
			v, u, e := s.DecodeExpect(bare, "vector<int>")
			if e != nil || u != nil || !reflect.DeepEqual(v, []any{int32(-2)}) {
				t.Fatal(v, u, e)
			}
			bounded := tl.DefaultLimits()
			bounded.MaxVector = 1
			two := append(bytes.Clone(full[:4]), 0x15, 0xc4, 0xb5, 0x1c, 2, 0, 0, 0)
			if _, _, e = s.DecodeWithLimits(two, bounded); !errors.Is(e, tl.ErrLimit) {
				t.Fatal("vector limit", e)
			}
		})
	}
}

func TestExplicitCustomVectorTagKeepsLegacyTagAndCollisionIsNotAccepted(t *testing.T) {
	const name = "valued#b0a02017 items:Vector<int> = Valued;"
	for _, tc := range []struct {
		source string
		tag    uint32
		ok     bool
	}{
		{"vector#12345678 {t:Type} # [ t ] = Vector t;", 0x12345678, true},
		{"another#1cb5c415 = Other;", 0x1cb5c415, false},
	} {
		s, e := tl.ParseSchema([]byte(tc.source + name))
		if e != nil {
			t.Fatal(e)
		}
		raw := make([]byte, 8)
		binary.LittleEndian.PutUint32(raw, tc.tag)
		_, _, e = s.DecodeExpect(raw, "Vector<int>")
		if (e == nil) != tc.ok {
			t.Fatal(tc, e)
		}
		b, e := s.Encode(tl.Dynamic{Name: "valued", Fields: map[string]any{"items": []any{}}})
		if (e == nil) != tc.ok || tc.ok && (!bytes.Equal(b[4:], raw)) {
			t.Fatal(tc, b, e)
		}
	}
}
