package tlpack

import (
	"bytes"
	"testing"
)

func TestOwnedDecodeLifetime(t *testing.T) {
	r := compileText(t, "leaf#aabb0101 name:string data:bytes short:int128 long:int256 = Leaf;\nbranches#aabb0102 leaves:Vector<Leaf> = Branches;\n")
	leaf, _ := r.PlanByName("leaf")
	branches, _ := r.PlanByName("branches")
	l := NewObject(leaf)
	l.Set("name", VString("sample"))
	l.Set("data", VBytes([]byte("binary")))
	l.Set("short", VInt128([16]byte{1, 2, 3}))
	l.Set("long", VInt256([32]byte{4, 5, 6}))
	root := NewObject(branches)
	root.Set("leaves", VList([]Value{VObject(l), VObject(l)}))
	wire, err := Encode(root)
	if err != nil {
		t.Fatal(err)
	}
	wanted := bytes.Clone(wire)
	o, u, err := DecodeOwnedWith(r, wire, Limits{})
	if err != nil || u != nil {
		t.Fatalf("decode: %v %v", u, err)
	}
	clear(wire)
	got, err := Encode(o)
	if err != nil || !bytes.Equal(got, wanted) {
		t.Fatalf("lost ownership: %x %v", got, err)
	}
	vals, _ := o.Field("leaves")
	list, _ := vals.List()
	first, _ := list[0].Object()
	second, _ := list[1].Object()
	for _, name := range []string{"name", "data", "short", "long"} {
		v, _ := first.Field(name)
		if v.Borrowed() {
			t.Errorf("%s unexpectedly borrowed", name)
		}
	}
	d, _ := first.Field("data")
	b, _ := d.Bytes()
	b[0] = 'Z'
	d, _ = second.Field("data")
	b, _ = d.Bytes()
	if !bytes.Equal(b, []byte("binary")) {
		t.Fatal("sibling bytes alias")
	}
	raw := []byte{0xef, 0xbe, 0xad, 0xde, 1, 2, 3, 4}
	_, u, err = DecodeOwnedWith(r, raw, Limits{})
	if err != nil || u == nil {
		t.Fatal(err)
	}
	clear(raw)
	if u.Raw[0] != 0xef {
		t.Fatal("unknown borrows")
	}
	if _, _, err := DecodeOwnedWith(r, wanted[:len(wanted)-1], Limits{}); err == nil {
		t.Fatal("accepted truncated data")
	}
}
