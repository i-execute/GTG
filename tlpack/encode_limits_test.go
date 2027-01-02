package tlpack

import (
	"bytes"
	"errors"
	"testing"
)

func TestEncoderRejectsNilAndCyclicObjects(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	plan, _ := reg.PlanByName("holder")
	holder := NewObject(plan)
	holder.Set("name", VString("private-value"))
	holder.Set("body", VObject(nil))
	backing := bytes.Repeat([]byte{0x71}, 256)
	prefix := append([]byte(nil), backing[:3]...)
	if _, err := EncodeInto(backing[:3], holder); !errors.Is(err, ErrCodec) {
		t.Fatal("nil nested object", err)
	}
	if !bytes.Equal(backing[:3], prefix) || bytes.Contains(backing[3:], []byte("private-value")) {
		t.Fatal("failed encode damaged prefix or retained partial fields")
	}
	plan, _ = reg.PlanByName("rec")
	rec := NewObject(plan)
	rec.Set("n", VInt32(1))
	rec.Set("next", VObject(rec))
	if _, err := Encode(rec); !errors.Is(err, ErrLimit) {
		t.Fatal("cyclic bare object was not bounded", err)
	}
	boxedReg := compileText(t, "node#aabbcc20 flags:# child:flags.0?Node = Node;\n")
	plan, _ = boxedReg.PlanByName("node")
	node := NewObject(plan)
	node.Set("child", VObject(node))
	if _, err := Encode(node); !errors.Is(err, ErrLimit) {
		t.Fatal("cyclic boxed object was not bounded", err)
	}
}

func TestEncodeAppendPreservesUnalignedPrefix(t *testing.T) {
	reg := compileText(t, miniSchemaV2)
	obj := buildInner(t, reg, 7, "x")
	wire, err := Encode(obj)
	if err != nil {
		t.Fatal(err)
	}
	for offset := 0; offset < 8; offset++ {
		prefix := bytes.Repeat([]byte{0x71}, offset)
		appended, err := EncodeInto(prefix, obj)
		if err != nil || !bytes.Equal(appended, append(bytes.Repeat([]byte{0x71}, offset), wire...)) {
			t.Fatalf("prefix offset=%d changed the encoded object: %v", offset, err)
		}
	}
}

func TestEncodeAcrossShortMessageBoundary(t *testing.T) {
	reg := compileText(t, "data#aabbcc21 body:bytes = Data;\n")
	plan, _ := reg.PlanByName("data")
	obj := NewObject(plan)
	for _, n := range []int{0, 183, 187, 188, 254, 4096} {
		payload := bytes.Repeat([]byte{0x71}, n)
		obj.Set("body", BorrowBytes(payload))
		want, err := EncodeTo(make([]byte, 0, n+12), obj)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Encode(obj)
		clear(payload)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("wire mismatch for %d payload bytes: %v", n, err)
		}
	}
}

func TestEncoderRejectsLengthTruncationAndOversizedOutput(t *testing.T) {
	reg := compileText(t, "data#aabbcc21 first:bytes second:bytes = Data;\n")
	plan, _ := reg.PlanByName("data")
	obj := NewObject(plan)
	large := make([]byte, 1<<24)
	obj.Set("first", BorrowBytes(large))
	obj.Set("second", VBytes(nil))
	if _, err := Encode(obj); !errors.Is(err, ErrLimit) {
		t.Fatal("24-bit byte length overflow was accepted", err)
	}
	obj.Set("first", BorrowBytes(large[:len(large)-1]))
	obj.Set("second", BorrowBytes(large[:len(large)-1]))
	if _, err := Encode(obj); !errors.Is(err, ErrLimit) {
		t.Fatal("oversized aggregate output was accepted", err)
	}
}

func TestEncoderRequiresTrueFlagValue(t *testing.T) {
	reg := compileText(t, "data#aabbcc22 flags:# yes:flags.0?true = Data;\n")
	plan, _ := reg.PlanByName("data")
	obj := NewObject(plan)
	obj.Set("yes", VInt32(1))
	if _, err := Encode(obj); !errors.Is(err, ErrCodec) {
		t.Fatal("non-true value set a presence flag", err)
	}
}

func TestEncoderRejectsWrongBoxedConstructorType(t *testing.T) {
	reg := compileText(t, "peer#aabbcc23 = InputPeer;\nuser#aabbcc24 = InputUser;\n---functions---\nsend#aabbcc25 peer:InputPeer = Bool;\n")
	requestPlan, _ := reg.PlanByName("send")
	userPlan, _ := reg.PlanByName("user")
	request := NewObject(requestPlan)
	request.Set("peer", VObject(NewObject(userPlan)))
	if _, err := Encode(request); !errors.Is(err, ErrCodec) {
		t.Fatal("InputUser accepted where InputPeer was required", err)
	}
}
