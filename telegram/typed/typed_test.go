package typed_test

import (
	"bytes"
	"testing"

	"github.com/i-execute/GTG/internal/tlgen"
	"github.com/i-execute/GTG/telegram/typed"
	"github.com/i-execute/GTG/telegram/typed/base00"
	"github.com/i-execute/GTG/telegram/typed/hot"
)

func TestPinnedRegistryTypedRoundTrip(t *testing.T) {
	registry, err := typed.NewRegistry(typed.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	value := &base00.ConstructorError_C4B9F9BB{FCode1: 400, FText2: []byte("bad request")}
	buffer := make([]byte, 128)
	count, err := registry.EncodeInto(buffer, value)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := registry.DecodeBorrowed(buffer[:count])
	if err != nil {
		t.Fatal(err)
	}
	result, ok := decoded.(*base00.ConstructorError_C4B9F9BB)
	if !ok || result.FCode1 != value.FCode1 || !bytes.Equal(result.FText2, value.FText2) {
		t.Fatalf("decoded = %#v", decoded)
	}
}

func TestDynamicBridge(t *testing.T) {
	registry, err := typed.NewRegistry(typed.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	original := &base00.ConstructorError_C4B9F9BB{FCode1: 401, FText2: []byte("unauthorized")}
	dynamic, err := registry.ToDynamic(original)
	if err != nil {
		t.Fatal(err)
	}
	fromDynamic, err := registry.FromDynamic(dynamic)
	if err != nil {
		t.Fatal(err)
	}
	converted := fromDynamic.(*base00.ConstructorError_C4B9F9BB)
	if converted.FCode1 != original.FCode1 || !bytes.Equal(converted.FText2, original.FText2) {
		t.Fatalf("converted = %#v", converted)
	}
	schema := tlgen.Schema()
	dynamicBytes, err := typed.EncodeDynamicCall(schema, dynamic.Name, dynamic.Fields)
	if err != nil {
		t.Fatal(err)
	}
	typedBytes, err := registry.EncodeAppend(make([]byte, 0, len(dynamicBytes)), original)
	if err != nil || !bytes.Equal(dynamicBytes, typedBytes) {
		t.Fatalf("bytes err=%v dynamic=%x typed=%x", err, dynamicBytes, typedBytes)
	}
	decoded, unknown, err := typed.DecodeDynamicCall(schema, dynamicBytes, true)
	if err != nil || unknown != nil || decoded.Name != dynamic.Name {
		t.Fatalf("decoded=%#v unknown=%#v err=%v", decoded, unknown, err)
	}
}

func TestPinnedHotWrappers(t *testing.T) {
	registry, err := typed.NewRegistry(typed.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	value := &hot.ConstructorUpdatesTooLong_E317AF7E{}
	buffer := make([]byte, 512)
	count, err := registry.EncodeInto(buffer, value)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := registry.DecodeOwned(buffer[:count])
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := decoded.(*hot.ConstructorUpdatesTooLong_E317AF7E); !ok {
		t.Fatalf("decoded = %T", decoded)
	}
	if (&hot.ConstructorMessage_7600B9D3{}).TLName() != "message" || (&hot.MethodMessagesGetHistory_4423E6C5{}).TLName() != "messages.getHistory" {
		t.Fatal("missing typed method wrapper")
	}
}
