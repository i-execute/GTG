package gtg

import (
	"context"
	"testing"

	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/telegram/typed"
	"github.com/i-execute/GTG/telegram/typed/auth"
	"github.com/i-execute/GTG/telegram/typed/base00"
	"github.com/i-execute/GTG/telegram/typed/messages01"
)

type fakeCaller struct{ values []typed.Value }

func (x *fakeCaller) CallTyped(_ context.Context, value typed.Value) (typed.Value, error) {
	x.values = append(x.values, value)
	return &base00.ConstructorUserEmpty_D3BC4B7A{FId1: 1}, nil
}

func (*fakeCaller) Close() error { return nil }

func TestBotUsesTypedRequests(t *testing.T) {
	caller := &fakeCaller{}
	bot, err := NewBot(WithTransport(MTProto), WithMTProto(caller), WithBotToken("test-token"), WithAPI(1, "test-hash"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bot.Authorize(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := caller.values[0].(*auth.MethodAuthImportBotAuthorization_67A3FF2C); !ok {
		t.Fatal("authorization request")
	}
	peer := &base00.ConstructorInputPeerUser_DDE8A54C{FUserId1: 1, FAccessHash2: 2}
	if _, err := bot.Send(context.Background(), peer, runtime.Plain("hello")); err != nil {
		t.Fatal(err)
	}
	if _, ok := caller.values[1].(*messages01.MethodMessagesSendMessage_FEF48F62); !ok {
		t.Fatal("send request")
	}
}
