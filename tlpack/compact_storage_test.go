package tlpack

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"
)

func TestSparseObjectAliasesAndReencode(t *testing.T) {
	r := compileText(t, "item#1 flags:# a:flags.0?int b:flags.1?long c:flags.2?true d:flags.3?int e:flags.4?int f:flags.5?int id:long name:string = Item;\n")
	original, err := r.Build("item", map[string]Value{"id": VInt64(42), "name": VString("owned")})
	if err != nil {
		t.Fatal(err)
	}
	wire, err := Encode(original)
	if err != nil {
		t.Fatal(err)
	}
	o, _, err := DecodeWith(r, wire, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	dense, _, err := DecodeWithArena(r, wire, Limits{}, new(Arena))
	if err != nil {
		t.Fatal(err)
	}
	alias := *o
	copyObj := o.Copy()
	if o.Len() != 9 || o.Len() != o.Plan().Len() {
		t.Fatal("incorrect logical length")
	}
	for i := 0; i < o.Len(); i++ {
		v, ok := o.ValueAt(i)
		w, _ := dense.ValueAt(i)
		if !ok || v.Kind() != w.Kind() {
			t.Fatalf("slot %d", i)
		}
	}
	for _, v := range []*Object{o, &alias, copyObj} {
		got, err := Encode(v)
		if err != nil || !bytes.Equal(got, wire) {
			t.Fatalf("round trip: %x %v", got, err)
		}
		if ObjectToDynamic(v).Fields["id"] != int64(42) {
			t.Fatal("lost late required field")
		}
		count := 0
		v.EachField(func(string, Value) bool { count++; return true })
		if count != 3 {
			t.Fatal(count)
		}
	}
	if !alias.Set("a", VInt32(12)) {
		t.Fatal("set through alias")
	}
	v, _ := o.Field("a")
	if n, ok := v.Int32(); !ok || n != 12 {
		t.Fatal("alias failed")
	}
	encoded, err := Encode(o)
	if err != nil || len(encoded) != len(wire)+4 {
		t.Fatal("incorrect expanded flags")
	}
	if err := DecodeIntoWith(r, &alias, wire, Limits{}, nil); err != nil {
		t.Fatal(err)
	}
	if v, _ := o.Field("a"); v.Kind() != KindInvalid {
		t.Fatal("stale optional value")
	}
	clear(wire)
	if v, _ := copyObj.Field("name"); v.Borrowed() {
		t.Fatal("copy still borrowed")
	} else if s, _ := v.String(); s != "owned" {
		t.Fatal("lost copied string")
	}
}

func TestValueBackingAndUnknownCopy(t *testing.T) {
	raw := []byte{1, 2, 3, 4}
	original := VUnknown(Unknown{ID: 0xfedcba98, Raw: raw})
	cp := original.Copy()
	text := VString(string(bytes.Repeat([]byte("y"), 80)))
	list := VList([]Value{cp, text})
	clear(raw)
	runtime.GC()
	values, _ := list.List()
	u, ok := values[0].Unknown()
	if !ok || u.ID != 0xfedcba98 || !bytes.Equal(u.Raw, []byte{1, 2, 3, 4}) {
		t.Fatal("unknown copy lost its ID or bytes")
	}
	if s, ok := values[1].String(); !ok || s != string(bytes.Repeat([]byte("y"), 80)) {
		t.Fatal("string storage")
	}
}

func TestLargeFieldAndFollowingData(t *testing.T) {
	r := compileText(t, "item#1 data:bytes = Item;\nmore#2 data:bytes id:long = More;\n")
	for _, name := range []string{"item", "more"} {
		for _, n := range []int{254, 255, 256, 257, 512 << 10} {
			src := bytes.Repeat([]byte{0xaa}, n)
			p, _ := r.PlanByName(name)
			o := NewObject(p)
			o.Set("data", BorrowBytes(src))
			if name == "more" {
				o.Set("id", VInt64(123))
			}
			want, err := EncodeTo(make([]byte, 0, n+32), o)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Encode(o)
			appended, appendErr := EncodeTo(nil, o)
			clear(src)
			if appendErr != nil || !bytes.Equal(appended, want) {
				t.Fatalf("nil destination %s %d: %v", name, n, appendErr)
			}
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("%s %d: %v", name, n, err)
			}
		}
	}
}

func TestCompactValueGCAndBorrowedSlices(t *testing.T) {
	// Leave only interior pointers inside a list of Values live across GC.
	makeList := func() Value {
		buf := bytes.Repeat([]byte{9}, 4096)
		return VList([]Value{
			BorrowBytes(buf[500:513]), BorrowString(buf[1000:1013]),
			VString(string(bytes.Repeat([]byte{'x'}, 500))),
			VUnknown(Unknown{ID: 0xffffffff, Raw: buf[4000:4002]}),
			VInt128([16]byte{15: 42}), VInt256([32]byte{31: 43}),
		})
	}
	list := makeList()
	runtime.GC()
	vs, ok := list.List()
	if !ok || len(vs) != 6 {
		t.Fatal("lost list")
	}
	cp, _ := list.Copy().List()
	raw, _ := vs[0].Bytes()
	if !bytes.Equal(raw, bytes.Repeat([]byte{9}, 13)) || cap(raw) != len(raw) {
		t.Fatalf("borrowed slice %x cap %d", raw, cap(raw))
	}
	clear(raw)
	unk, _ := vs[3].Unknown()
	clear(unk.Raw)
	runtime.GC()
	s, _ := vs[1].String()
	text, _ := vs[2].String()
	a, _ := vs[4].Int128()
	b, _ := vs[5].Int256()
	copied, _ := cp[0].Bytes()
	u, _ := cp[3].Unknown()
	if s != string(bytes.Repeat([]byte{9}, 13)) || text != string(bytes.Repeat([]byte{'x'}, 500)) || a[15] != 42 || b[31] != 43 || copied[0] != 9 || u.ID != 0xffffffff || u.Raw[0] != 9 || cp[0].Borrowed() || cp[1].Borrowed() {
		t.Fatal("backing array or deep copy lost")
	}
	for _, data := range [][]byte{nil, {}, make([]byte, 0, 8)} {
		out, ok := BorrowBytes(data).Bytes()
		if !ok || len(out) != 0 || (out == nil) != (data == nil) {
			t.Fatal("nil vs empty")
		}
	}
}

func TestSparseHighBitAndConstructorChange(t *testing.T) {
	var decl bytes.Buffer
	decl.WriteString("high#1 flags:#")
	for i := 0; i < 62; i++ {
		fmt.Fprintf(&decl, " a%d:flags.%d?int", i, i%31)
	}
	decl.WriteString(" name:string = High;\nempty#2 = Empty;\n")
	r := compileText(t, decl.String())
	wire := []byte{1, 0, 0, 0, 0, 0, 0, 0, 3, 'a', 'b', 'c'}
	o, _, err := DecodeWith(r, wire, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	alias := *o
	if err := DecodeIntoWith(r, o, []byte{2, 0, 0, 0}, Limits{}, nil); err != nil {
		t.Fatal(err)
	}
	if o.Len() != 0 || alias.Len() != 64 {
		t.Fatal("constructor change affected alias")
	}
	for _, v := range []*Object{&alias, alias.Copy()} {
		name, ok := v.ValueAt(63)
		s, _ := name.String()
		if !ok || s != "abc" {
			t.Fatal("lost high slot")
		}
		got, err := Encode(v)
		if err != nil || !bytes.Equal(wire, got) {
			t.Fatalf("%x %v", got, err)
		}
	}
}

func TestLongPairPlansAndTruncation(t *testing.T) {
	r := compileText(t, "pair#1 a:long b:long = Pair;\nbox#2 pair:Pair = Box;\n")
	p, _ := r.Plan(1)
	o := NewObject(p)
	o.Set("a", VInt64(-1<<63))
	o.Set("b", VInt64(1<<63-1))
	box, err := r.Build("box", map[string]Value{"pair": VObject(o)})
	if err != nil {
		t.Fatal(err)
	}
	for _, obj := range []*Object{o, box} {
		data, err := Encode(obj)
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range []*Arena{nil, new(Arena)} {
			for n := 0; n < len(data); n++ {
				if _, _, err := DecodeWithArena(r, data[:n], Limits{}, a); err == nil {
					t.Fatalf("truncation %d accepted", n)
				}
				a.Reset()
			}
			got, _, err := DecodeWithArena(r, data, Limits{}, a)
			if err != nil {
				t.Fatal(err)
			}
			wire, err := Encode(got)
			if err != nil || !bytes.Equal(wire, data) {
				t.Fatal("pair round trip", err)
			}
			a.Reset()
			if a != nil {
				for _, o := range a.objects {
					for _, v := range o.values {
						if v.Kind() != KindInvalid {
							t.Fatal("stale slot")
						}
					}
				}
			}
		}
	}
}
