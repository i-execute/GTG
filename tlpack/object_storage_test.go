package tlpack

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"runtime"
	"testing"
	"weak"

	"github.com/i-execute/GTG/tl"
)

func TestObjectAliasesShareFlagPresence(t *testing.T) {
	r, err := Compile([]tl.Declaration{
		{Name: "item", Result: "Item", Constructor: 1, Fields: []tl.Field{{Name: "flags", Type: "#", Flag: -1}, {Name: "id", Type: "int", Flag: -1}, {Name: "opt", Type: "flags.0?int", Flag: 0}}},
		{Name: "empty", Result: "Empty", Constructor: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	plan, _ := r.Plan(1)
	obj := NewObject(plan)
	obj.Set("id", VInt32(1))
	alias := *obj
	alias.Set("opt", VInt32(7))
	for _, o := range []*Object{obj, obj.Copy(), &alias} {
		wire, err := Encode(o)
		if err != nil || len(wire) != 16 || binary.LittleEndian.Uint32(wire[4:]) != 1 {
			t.Fatalf("optional field missing: %x %v", wire, err)
		}
	}
	// Rebinding one handle to a different-sized plan leaves the old handle usable.
	if err := DecodeIntoWith(r, obj, []byte{2, 0, 0, 0}, Limits{}, nil); err != nil {
		t.Fatal(err)
	}
	alias.Set("opt", Value{})
	wire, err := Encode(&alias)
	if err != nil || !bytes.Equal(wire, []byte{1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0}) {
		t.Fatalf("rebound alias: %x %v", wire, err)
	}
}

func TestRegistryChecksumUsesWholeRecordOrder(t *testing.T) {
	r, err := Compile([]tl.Declaration{{Name: "a", Result: "T", Constructor: 0}, {Name: "a!", Result: "T", Constructor: 64}})
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Checksum(); got != 0x534b1708 {
		t.Fatalf("checksum = %08x", got)
	}
}

func TestDecodeIntoChangesConstructorWithEqualFieldCount(t *testing.T) {
	r := compileText(t, "a#1 n:int = A;\nb#2 s:string = B;\n")
	plan, _ := r.Plan(1)
	obj := NewObject(plan)
	obj.Set("n", VInt32(42))
	alias := *obj
	wire := []byte{2, 0, 0, 0, 1, 'x', 0, 0}
	if err := DecodeIntoWith(r, obj, wire, Limits{}, nil); err != nil {
		t.Fatal(err)
	}
	v, _ := alias.Field("n")
	if n, ok := v.Int32(); !ok || n != 42 {
		t.Fatal("changing the constructor overwrote a shallow copy")
	}
}

func TestDecodeIntoDropsBorrowedStorage(t *testing.T) {
	fields := make([]tl.Field, 8)
	for i := range fields {
		fields[i] = tl.Field{Name: fmt.Sprintf("f%d", i), Type: "int", Flag: -1}
	}
	reg, err := Compile([]tl.Declaration{
		{Name: "small", Constructor: 1, Result: "Small", Fields: []tl.Field{{Name: "body", Type: "bytes", Flag: -1}}},
		{Name: "big", Constructor: 2, Result: "Big", Fields: fields},
	})
	if err != nil {
		t.Fatal(err)
	}
	reset := func() (*Object, weak.Pointer[byte]) {
		plan, _ := reg.Plan(1)
		o := NewObject(plan)
		input := make([]byte, 1<<20)
		ref := weak.Make(&input[0])
		o.Set("body", BorrowBytes(input))
		wire := make([]byte, 4+4*len(fields))
		binary.LittleEndian.PutUint32(wire, 2)
		if err := DecodeIntoWith(reg, o, wire, Limits{}, nil); err != nil {
			t.Fatal(err)
		}
		return o, ref
	}
	obj, ref := reset()
	runtime.GC()
	if ref.Value() != nil {
		t.Fatal("old input retained after replacing the field storage")
	}
	runtime.KeepAlive(obj)
}
