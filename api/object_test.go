package api

import (
	"context"
	"errors"
	"testing"

	"github.com/i-execute/GTG/client"
	"github.com/i-execute/GTG/tlpack"
)

type objectRecorder struct {
	client.Client
	name   string
	fields map[string]tlpack.Value
}

func (r *objectRecorder) InvokeObject(_ context.Context, name string, fields map[string]tlpack.Value) (*client.ObjectResult, error) {
	// Validate the real schema shape, including missing fields and flags.
	if _, err := r.BuildObject(name, fields); err != nil {
		return nil, err
	}
	r.name, r.fields = name, fields
	return nil, nil
}

func TestObjectBotAndUserRequests(t *testing.T) {
	r := &objectRecorder{}
	x, err := NewObjectClient(r)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = x.AuthorizeBot(ctx, 123, "synthetic-hash", "synthetic-token"); err != nil {
		t.Fatal(err)
	}
	if r.name != "auth.importBotAuthorization" {
		t.Fatal(r.name)
	}
	if _, err = x.GetMe(ctx); err != nil {
		t.Fatal(err)
	}
	if r.name != "users.getUsers" {
		t.Fatal(r.name)
	}
	items, ok := r.fields["id"].List()
	if !ok || len(items) != 1 {
		t.Fatal("self vector missing")
	}
	peer, err := x.Build("inputPeerSelf", nil)
	if err != nil {
		t.Fatal(err)
	}
	const id int64 = 9007199254740993
	if _, err = x.SendText(ctx, peer, "hello", id); err != nil {
		t.Fatal(err)
	}
	actual, _ := r.fields["random_id"].Int64()
	if r.name != "messages.sendMessage" || actual != id {
		t.Fatal("send identity lost")
	}
	if _, err = x.Invoke(ctx, "help.getConfig", nil); err != nil {
		t.Fatal(err)
	}
	if r.name != "help.getConfig" {
		t.Fatal("generic RPC missing")
	}
}

func TestObjectAPIRejectsInvalidInputs(t *testing.T) {
	x, _ := NewObjectClient(&objectRecorder{})
	if _, err := NewObjectClient(nil); err == nil {
		t.Fatal("nil caller accepted")
	}
	if _, err := x.AuthorizeBot(context.Background(), 0, "hash", "token"); err == nil {
		t.Fatal("invalid credentials accepted")
	}
	if _, err := x.SendText(context.Background(), nil, "hello", 1); err == nil {
		t.Fatal("nil peer accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := x.Invoke(ctx, "help.getConfig", nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := x.Invoke(nil, "help.getConfig", nil); err == nil {
		t.Fatal("nil context accepted")
	}
}
