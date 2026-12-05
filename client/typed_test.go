package client

import (
	"testing"

	"github.com/i-execute/GTG/internal/tlgen"
	"github.com/i-execute/GTG/telegram/typed"
	"github.com/i-execute/GTG/telegram/typed/base00"
)

func TestDecodeTypedResult(t *testing.T) {
	registry, err := typed.NewRegistry(typed.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	input := &base00.ConstructorUserEmpty_D3BC4B7A{FId1: 12}
	data, err := encodeTyped(registry, input)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(data)
	client := &Client{schema: tlgen.Schema(), typed: registry}
	value, err := client.decodeTypedResult(data)
	if err != nil {
		t.Fatal(err)
	}
	user, ok := value.(*base00.ConstructorUserEmpty_D3BC4B7A)
	if !ok || user.FId1 != 12 {
		t.Fatal("typed result")
	}
}
