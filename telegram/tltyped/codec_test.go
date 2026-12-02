package tltyped

import (
	"bytes"
	"errors"
	"testing"
)

type sampleNested struct {
	Value int64
}

func (*sampleNested) TLID() uint32   { return 0x11111111 }
func (*sampleNested) TLName() string { return "sample.nested" }

type sampleValue struct {
	Flags  uint32
	Text   *String
	Data   Bytes
	Token  Int128
	Values []int32
	Child  Value
	Ready  bool
}

func (*sampleValue) TLID() uint32   { return 0x22222222 }
func (*sampleValue) TLName() string { return "sample.value" }

func testRegistry(t *testing.T, limits Limits) *Registry {
	t.Helper()
	registry, err := NewRegistry(limits)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(Descriptor{Name: "sample.nested", Constructor: 0x11111111, Result: "SampleNested", Fields: []Field{{Name: "value", Type: "long", Flag: -1, Index: 0}}}, func() Value { return &sampleNested{} }); err != nil {
		t.Fatal(err)
	}
	fields := []Field{
		{Name: "flags", Type: "#", Flag: -1, Index: 0},
		{Name: "text", Type: "flags.0?string", Flag: 0, Index: 1},
		{Name: "data", Type: "bytes", Flag: -1, Index: 2},
		{Name: "token", Type: "int128", Flag: -1, Index: 3},
		{Name: "values", Type: "Vector<int>", Flag: -1, Index: 4},
		{Name: "child", Type: "SampleNested", Flag: -1, Index: 5},
		{Name: "ready", Type: "flags.1?true", Flag: 1, Index: 6},
	}
	if err := registry.Register(Descriptor{Name: "sample.value", Constructor: 0x22222222, Result: "SampleValue", Fields: fields}, func() Value { return &sampleValue{} }); err != nil {
		t.Fatal(err)
	}
	return registry
}

func TestCodecBorrowedOwnedFlagsVectorsAndUnknown(t *testing.T) {
	registry := testRegistry(t, Limits{})
	text := String("hello")
	var token Int128
	for index := range token {
		token[index] = byte(index)
	}
	value := &sampleValue{Text: &text, Data: Bytes("bytes"), Token: token, Values: []int32{1, 2, 3}, Child: &sampleNested{Value: 9}, Ready: true}
	buffer := make([]byte, 0, 256)
	encoded, err := registry.EncodeAppend(buffer, value)
	if err != nil {
		t.Fatal(err)
	}
	borrowed, err := registry.DecodeBorrowed(encoded)
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := borrowed.(*sampleValue)
	if !ok || decoded.Text == nil || decoded.Text.String() != "hello" || !decoded.Ready || decoded.Child.(*sampleNested).Value != 9 || !bytes.Equal(decoded.Data, []byte("bytes")) {
		t.Fatalf("decoded = %#v", borrowed)
	}
	location := bytes.Index(encoded, []byte("hello"))
	if location < 0 {
		t.Fatal("text missing")
	}
	encoded[location] = 'H'
	if decoded.Text.String() != "Hello" {
		t.Fatal("borrowed string copied")
	}
	owned, err := registry.DecodeOwned(encoded)
	if err != nil {
		t.Fatal(err)
	}
	ownedValue := owned.(*sampleValue)
	encoded[location] = 'Z'
	if ownedValue.Text.String() != "Hello" {
		t.Fatal("owned string borrowed")
	}
	encoded[location] = 'H'
	resized := make([]byte, len(encoded))
	count, err := registry.EncodeInto(resized, ownedValue)
	if err != nil || count != len(encoded) || !bytes.Equal(resized, encoded) {
		t.Fatalf("encode into count=%d err=%v", count, err)
	}
	if _, err := registry.EncodeInto(make([]byte, 1), ownedValue); !errors.Is(err, ErrShortBuffer) {
		t.Fatalf("short buffer = %v", err)
	}
	unknown := []byte{0x78, 0x56, 0x34, 0x12, 1, 2, 3, 4}
	result, err := registry.DecodeBorrowed(unknown)
	if err != nil {
		t.Fatal(err)
	}
	valueUnknown, ok := result.(Unknown)
	if !ok || !valueUnknown.Borrowed || !bytes.Equal(valueUnknown.Raw, unknown) {
		t.Fatalf("unknown = %#v", result)
	}
}

func TestBufferPool(t *testing.T) {
	pool := NewBufferPool(32)
	buffer := pool.Get()
	if len(buffer) != 0 || cap(buffer) < 32 {
		t.Fatalf("buffer len=%d cap=%d", len(buffer), cap(buffer))
	}
	buffer = append(buffer, 1, 2, 3)
	pool.Put(buffer)
	buffer = pool.Get()
	if len(buffer) != 0 || cap(buffer) < 32 {
		t.Fatalf("reused len=%d cap=%d", len(buffer), cap(buffer))
	}
}

func TestCodecLimits(t *testing.T) {
	registry := testRegistry(t, Limits{MaxInput: 128, MaxBytes: 2, MaxVector: 1, MaxDepth: 2})
	text := String("hello")
	value := &sampleValue{Text: &text, Data: Bytes("bytes"), Values: []int32{1, 2}, Child: &sampleNested{Value: 1}}
	buffer := make([]byte, 256)
	count, err := testRegistry(t, Limits{}).EncodeInto(buffer, value)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := registry.DecodeBorrowed(buffer[:count]); !errors.Is(err, ErrLimit) {
		t.Fatalf("limit = %v", err)
	}
}
