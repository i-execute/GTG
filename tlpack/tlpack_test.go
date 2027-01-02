package tlpack

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"github.com/i-execute/GTG/internal/tlparse"
)

const miniSchemaV1 = `inner#aabbcc01 a:int b:string = Inner;
boxed#aabbcc02 flags:# solo:flags.0?true shared_a:flags.10?int shared_b:flags.10?long flags2:# deep:flags2.3?Inner bare:inner nums:vector<int> items:Vector<Inner> fixed:int128 wide:int256 d:double raw:bytes = Boxed;
holder#aabbcc03 name:string body:Inner = Holder;
rec#aabbcc05 flags:# next:flags.0?rec n:int = Rec;
vec#aabbcc06 flags:# v:flags.0?vector<int> = Vec;
big#aabbcc07 s:string = Big;
`

const miniSchemaV2 = miniSchemaV1 + `future#aabbcc04 x:int = Inner;
`

func compileText(t *testing.T, source string) *Registry {
	t.Helper()
	decls, err := tlparse.Parse([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	reg, err := Compile(decls)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func buildInner(t *testing.T, reg *Registry, a int32, b string) *Object {
	t.Helper()
	plan, ok := reg.PlanByName("inner")
	if !ok {
		t.Fatal("missing inner")
	}
	obj := NewObject(plan)
	obj.Set("a", VInt32(a))
	obj.Set("b", VString(b))
	return obj
}

func TestMiniRoundTrip(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	plan, ok := reg.PlanByName("boxed")
	if !ok {
		t.Fatal("missing boxed")
	}
	obj := NewObject(plan)
	obj.Set("solo", VTrue())
	obj.Set("shared_a", VInt32(5))
	obj.Set("shared_b", VInt64(9))
	obj.Set("deep", VObject(buildInner(t, reg, 1, "deep")))
	obj.Set("bare", VObject(buildInner(t, reg, 2, "bare")))
	obj.Set("nums", VList([]Value{VInt32(1), VInt32(2), VInt32(3)}))
	obj.Set("items", VList([]Value{VObject(buildInner(t, reg, 3, "x")), VObject(buildInner(t, reg, 4, "y"))}))
	var fixed [16]byte
	fixed[0] = 7
	obj.Set("fixed", VInt128(fixed))
	var wide [32]byte
	wide[31] = 8
	obj.Set("wide", VInt256(wide))
	obj.Set("d", VFloat64(2.5))
	obj.Set("raw", VBytes([]byte{1, 2, 3}))
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	decoded, unknown, err := DecodeWith(reg, wire, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if unknown != nil {
		t.Fatal("unexpected unknown")
	}
	again, err := Encode(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(wire, again) {
		t.Fatalf("re-encode mismatch %x != %x", wire, again)
	}
	inner, ok := decoded.At("deep.a")
	if !ok {
		t.Fatal("path deep.a missing")
	}
	if v, ok := inner.Int32(); !ok || v != 1 {
		t.Fatalf("deep.a = %v", inner)
	}
	if v, ok := decoded.At("shared_b"); !ok {
		t.Fatal("shared_b missing")
	} else if n, ok := v.Int64(); !ok || n != 9 {
		t.Fatalf("shared_b = %v", v)
	}
	if list, ok := decoded.At("nums"); !ok {
		t.Fatal("nums missing")
	} else if items, ok := list.List(); !ok || len(items) != 3 {
		t.Fatalf("nums = %v", list)
	}
}

func fillBoxedRequired(t *testing.T, reg *Registry) *Object {
	t.Helper()
	plan, ok := reg.PlanByName("boxed")
	if !ok {
		t.Fatal("missing boxed")
	}
	obj := NewObject(plan)
	obj.Set("bare", VObject(buildInner(t, reg, 1, "b")))
	obj.Set("nums", VList(nil))
	obj.Set("items", VList(nil))
	var zero16 [16]byte
	var zero32 [32]byte
	obj.Set("fixed", VInt128(zero16))
	obj.Set("wide", VInt256(zero32))
	obj.Set("d", VFloat64(0))
	obj.Set("raw", VBytes(nil))
	return obj
}

func TestSharedFlagGroupAllOrNothing(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	obj := fillBoxedRequired(t, reg)
	obj.Set("shared_a", VInt32(5))
	if _, err := Encode(obj); !errors.Is(err, ErrCodec) {
		t.Fatalf("want ErrCodec, got %v", err)
	}
	obj.Set("shared_b", VInt64(9))
	if _, err := Encode(obj); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownTopLevelLossless(t *testing.T) {
	reg := compileText(t, miniSchemaV1)
	data := []byte{0xef, 0xbe, 0xad, 0xde, 1, 2, 3, 4}
	_, unknown, err := DecodeWith(reg, data, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if unknown == nil || unknown.ID != 0xdeadbeef {
		t.Fatalf("unknown = %+v", unknown)
	}
	if !bytes.Equal(unknown.Raw, data) {
		t.Fatal("raw mismatch")
	}
	reg2 := compileText(t, miniSchemaV2)
	plan, _ := reg2.PlanByName("holder")
	obj := NewObject(plan)
	obj.Set("name", VString("n"))
	obj.Set("body", VUnknown(Unknown{ID: 0xaabbcc04, Raw: []byte{0x04, 0xcc, 0xbb, 0xaa, 42, 0, 0, 0}}))
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(wire, []byte{0x04, 0xcc, 0xbb, 0xaa, 42, 0, 0, 0}) {
		t.Fatalf("unknown raw not preserved: %x", wire)
	}
}

func TestUnknownNestedErrorAndHotSwap(t *testing.T) {
	v2 := compileText(t, miniSchemaV2)
	plan, _ := v2.PlanByName("holder")
	obj := NewObject(plan)
	obj.Set("name", VString("n"))
	obj.Set("body", VObject(func() *Object {
		future, _ := v2.PlanByName("future")
		inner := NewObject(future)
		inner.Set("x", VInt32(42))
		return inner
	}()))
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	v1 := compileText(t, miniSchemaV1)
	_, _, err = DecodeWith(v1, wire, Limits{})
	var unknownErr *UnknownError
	if !errors.As(err, &unknownErr) {
		t.Fatalf("want UnknownError, got %v", err)
	}
	if unknownErr.ID != 0xaabbcc04 {
		t.Fatalf("id = %08x", unknownErr.ID)
	}
	if len(unknownErr.Path) == 0 || unknownErr.Path[0] != "body" {
		t.Fatalf("path = %v", unknownErr.Path)
	}
	if len(unknownErr.Raw) == 0 {
		t.Fatal("raw payload missing")
	}
	if !errors.Is(err, ErrUnknownConstructor) {
		t.Fatal("unwrap failed")
	}
	decoded, _, err := DecodeWith(v2, wire, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := decoded.At("body.x"); !ok {
		t.Fatal("body.x missing")
	} else if n, ok := v.Int32(); !ok || n != 42 {
		t.Fatalf("body.x = %v", v)
	}
	Set(v1)
	_, _, err = Decode(wire, Limits{})
	if !errors.Is(err, ErrUnknownConstructor) {
		t.Fatalf("global v1: %v", err)
	}
	Set(v2)
	decoded, _, err = Decode(wire, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := decoded.At("body.x"); !ok || v.Kind() != KindInt32 {
		t.Fatalf("global v2: %v", v)
	}
}

func TestBorrowedOwnership(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	plan, _ := reg.PlanByName("inner")
	obj := NewObject(plan)
	obj.Set("a", VInt32(1))
	obj.Set("b", VString("hello"))
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	decoded, _, err := DecodeWith(reg, wire, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	value, _ := decoded.Field("b")
	if !value.Borrowed() {
		t.Fatal("decode must borrow")
	}
	owned := value.Copy()
	if owned.Borrowed() {
		t.Fatal("copy must own")
	}
	index := bytes.Index(wire, []byte("hello"))
	for i := index; i < index+5; i++ {
		wire[i] = 'X'
	}
	if v, _ := value.String(); v != "XXXXX" {
		t.Fatalf("borrowed must alias input, got %q", v)
	}
	if v, _ := owned.String(); v != "hello" {
		t.Fatalf("copy must not alias, got %q", v)
	}
}

func TestDecodeIntoArenaReuse(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	plan, _ := reg.PlanByName("holder")
	build := func() []byte {
		obj := NewObject(plan)
		obj.Set("name", VString("abc"))
		obj.Set("body", VObject(buildInner(t, reg, 5, "five")))
		wire, err := Encode(obj)
		if err != nil {
			t.Fatal(err)
		}
		return wire
	}
	wire := build()
	arena := &Arena{}
	target := &Object{}
	if err := DecodeIntoWith(reg, target, wire, Limits{}, arena); err != nil {
		t.Fatal(err)
	}
	firstObjects := len(arena.objects)
	arena.Reset()
	if err := DecodeIntoWith(reg, target, build(), Limits{}, arena); err != nil {
		t.Fatal(err)
	}
	if len(arena.objects) != firstObjects {
		t.Fatalf("arena grew: %d -> %d", firstObjects, len(arena.objects))
	}
	if v, ok := target.At("body.b"); !ok {
		t.Fatal("body.b missing")
	} else if s, ok := v.String(); !ok || s != "five" {
		t.Fatalf("body.b = %v", v)
	}
}

func TestLimits(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	plan, _ := reg.PlanByName("rec")
	build := func(depth int) []byte {
		var obj *Object
		for index := 0; index < depth; index++ {
			next := NewObject(plan)
			next.Set("n", VInt32(int32(index)))
			if obj != nil {
				next.Set("next", VObject(obj))
			}
			obj = next
		}
		wire, err := Encode(obj)
		if err != nil {
			t.Fatal(err)
		}
		return wire
	}
	wire := build(8)
	limits := Limits{MaxInput: 1 << 20, MaxBytes: 1 << 20, MaxVector: 1024, MaxDepth: 3}
	if _, _, err := DecodeWith(reg, wire, limits); !errors.Is(err, ErrLimit) {
		t.Fatalf("depth: want ErrLimit, got %v", err)
	}
	if _, _, err := DecodeWith(reg, wire, Limits{}); err != nil {
		t.Fatal(err)
	}
	vecPlan, _ := reg.PlanByName("vec")
	_ = vecPlan
	raw := []byte{0x06, 0xcc, 0xbb, 0xaa, 1, 0, 0, 0, 0xff, 0xff, 0xff, 0x7f}
	if _, _, err := DecodeWith(reg, raw, Limits{}); !errors.Is(err, ErrLimit) {
		t.Fatalf("vector: want ErrLimit, got %v", err)
	}
	bigPlan, _ := reg.PlanByName("big")
	big := NewObject(bigPlan)
	big.Set("s", VString(string(bytes.Repeat([]byte{'z'}, 200))))
	wireBig, err := Encode(big)
	if err != nil {
		t.Fatal(err)
	}
	tight := Limits{MaxInput: 1 << 20, MaxBytes: 100, MaxVector: 1024, MaxDepth: 64}
	if _, _, err := DecodeWith(reg, wireBig, tight); !errors.Is(err, ErrLimit) {
		t.Fatalf("bytes: want ErrLimit, got %v", err)
	}
}

func TestRealSchemasCompile(t *testing.T) {
	paths := []string{
		"../schema/testdata/desktop_api_layer237.tl",
		"../schema/testdata/desktop_mtproto.tl",
	}
	compiled := make([]*Registry, 0, 2)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		decls, err := tlparse.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		reg, err := Compile(decls)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if reg.Len() != len(decls) {
			t.Fatalf("%s: %d != %d", path, reg.Len(), len(decls))
		}
		if reg.Checksum() == 0 {
			t.Fatal("checksum missing")
		}
		compiled = append(compiled, reg)
	}
	plan, ok := compiled[0].PlanByName("message")
	if !ok {
		t.Fatal("message plan missing")
	}
	if _, ok := plan.names["flags2"]; !ok {
		t.Fatal("flags2 missing")
	}
	views := plan.ops[plan.names["views"]]
	forwards := plan.ops[plan.names["forwards"]]
	if views.slot != forwards.slot || views.bit != forwards.bit {
		t.Fatal("views/forwards must share one bit")
	}
	msg := NewObject(plan)
	msg.Set("views", VInt32(2))
	if _, ok := msg.flagWord(views.slot); ok {
		t.Fatal("partial shared flag group accepted")
	}
	msg.Set("forwards", VInt32(3))
	if word, ok := msg.flagWord(views.slot); !ok || word != 1<<views.bit {
		t.Fatal("shared group missing")
	}
	if plan.Len() < 30 {
		t.Fatalf("message ops = %d", plan.Len())
	}
}
