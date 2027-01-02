package gtg

import (
	"context"
	"testing"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/runtime"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

type fakeCaller struct {
	reg     *tlpack.Registry
	objects []*tlpack.Object
	invoked []string
}

func (x *fakeCaller) CallObject(_ context.Context, obj *tlpack.Object) (*client.ObjectResult, error) {
	x.objects = append(x.objects, obj)
	return &client.ObjectResult{}, nil
}

func (x *fakeCaller) InvokeAny(_ context.Context, method string, _ client.Params) (*client.ObjectResult, error) {
	x.invoked = append(x.invoked, method)
	return &client.ObjectResult{}, nil
}

func (x *fakeCaller) ActiveRegistry() *tlpack.Registry {
	if x.reg != nil {
		return x.reg
	}
	return schema.BuiltinRegistry()
}

func (*fakeCaller) Close() error { return nil }

func TestBotUsesDynamicObjectRequests(t *testing.T) {
	caller := &fakeCaller{reg: schema.BuiltinRegistry()}
	bot, err := NewBot(WithTransport(MTProto), WithMTProto(caller), WithBotToken("test-token"), WithAPI(1, "test-hash"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bot.Authorize(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(caller.objects) != 1 || caller.objects[0].Plan().Name != "auth.importBotAuthorization" {
		t.Fatalf("authorization request = %v", caller.objects)
	}
	peer, err := views.InputPeerUser(caller.reg, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bot.Send(context.Background(), peer, runtime.Plain("hello")); err != nil {
		t.Fatal(err)
	}
	if len(caller.objects) != 2 || caller.objects[1].Plan().Name != "messages.sendMessage" {
		t.Fatalf("send request = %v", caller.objects[1])
	}
	if _, err := bot.Edit(context.Background(), peer, 10, runtime.Plain("updated")); err != nil {
		t.Fatal(err)
	}
	if caller.objects[2].Plan().Name != "messages.editMessage" {
		t.Fatalf("edit request = %v", caller.objects[2].Plan().Name)
	}
	if _, err := bot.Delete(context.Background(), true, 10); err != nil {
		t.Fatal(err)
	}
	if caller.objects[3].Plan().Name != "messages.deleteMessages" {
		t.Fatalf("delete request = %v", caller.objects[3].Plan().Name)
	}
	if _, err := bot.Invoke(context.Background(), "help.getConfig", nil); err != nil {
		t.Fatal(err)
	}
	if len(caller.invoked) != 1 || caller.invoked[0] != "help.getConfig" {
		t.Fatalf("invoked = %v", caller.invoked)
	}
}

func TestUserDynamicFacade(t *testing.T) {
	caller := &fakeCaller{reg: schema.BuiltinRegistry()}
	user, err := NewUser(WithUserMTProto(caller))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := user.GetMe(context.Background()); err != nil {
		t.Fatal(err)
	}
	if caller.objects[0].Plan().Name != "users.getUsers" {
		t.Fatalf("getMe = %s", caller.objects[0].Plan().Name)
	}
	if _, err := user.SendSaved(context.Background(), runtime.Plain("note")); err != nil {
		t.Fatal(err)
	}
	if caller.objects[1].Plan().Name != "messages.sendMessage" {
		t.Fatalf("sendSaved = %s", caller.objects[1].Plan().Name)
	}
}
