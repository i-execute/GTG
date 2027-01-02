package client

import (
	"context"
	"crypto/rand"
	"github.com/i-execute/GTG/internal/testschema"
	"sync/atomic"
	"testing"

	"github.com/i-execute/GTG/core"
	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func tomorrowSchemas(t *testing.T) (*tl.Schema, *tl.Schema) {
	t.Helper()
	next := testschema.Next(t, "../schema")
	_, parsed, err := schema.Validate(context.Background(), next, schema.ValidateOptions{
		BuiltinLayer: schema.BuiltinLayer(), BuiltinDecls: schema.BuiltinDeclarations(), SkipTDLib: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	merged, err := schema.Merge(parsed, schema.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := merged.Declaration("messages.sendFuture"); !ok {
		t.Fatal("future method missing")
	}
	return merged, schema.Builtin()
}

// TestTomorrowMethod covers the acceptance chain: the client builds tomorrow's
// request by name from the adopted schema, the wire fake decodes it, and the
// reply with a constructor unknown to the old schema decodes dynamically by
// names.
func TestTomorrowMethod(t *testing.T) {
	nextSchema, currentSchema := tomorrowSchemas(t)

	server, err := bootstrap.StartFake(bootstrap.FakeConfig{Handshake: true})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetSchema(nextSchema)

	reply, err := nextSchema.Encode(tl.Dynamic{Name: "futureConfig", Fields: map[string]any{
		"expires": int32(123),
	}})
	if err != nil {
		t.Fatal(err)
	}
	// The fake zeroes the payload it sends; keep our own copy for the old-schema view.
	replyCopy := append([]byte(nil), reply...)

	var sawTomorrow atomic.Bool
	server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
		if request.Name != "messages.sendFuture" {
			return bootstrap.FakeDefaultResult(request.Name)
		}
		sawTomorrow.Store(true)
		message, ok := request.Fields["message"].(string)
		if !ok || message != "hi" {
			t.Errorf("message field = %#v", request.Fields["message"])
			return nil, bootstrap.ErrFake
		}
		return reply, nil
	})

	public, _ := server.PublicKey()
	auth, err := bootstrap.CreateAuthKeyWithKeys(context.Background(), server.Addr(), bootstrap.Intermediate, false, 1, []core.RSAPublicKey{public}, rand.Reader)
	if err != nil {
		t.Fatalf("handshake: %v", err)
	}
	defer auth.Close()
	connection, err := Dial(context.Background(), configFromAuth(auth))
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()
	if err := connection.SetSchema(nextSchema, schema.BuiltinLayer()+1); err != nil {
		t.Fatal(err)
	}
	value, err := connection.Invoke(context.Background(), "messages.sendFuture", Params{
		"peer":    map[string]any{"_": "inputPeerSelf"},
		"message": "hi",
	})
	if err != nil {
		t.Fatalf("tomorrow's method must work by name: %v", err)
	}
	if !sawTomorrow.Load() {
		t.Fatal("wire fake never saw messages.sendFuture")
	}
	if expires := value.Get("expires"); expires != int32(123) {
		t.Fatalf("expires = %#v", expires)
	}

	// The same reply decoded against the old schema cannot name the constructor
	// and stays available as raw data keyed by its id — while the client above
	// read the field by name through the dynamic path (no typed Go struct exists
	// for futureConfig).
	_, unknown, err := currentSchema.Decode(replyCopy)
	if err != nil {
		t.Fatalf("old schema must decode the reply dynamically: %v", err)
	}
	futureID, ok := nextSchema.Declaration("futureConfig")
	if !ok {
		t.Fatal("futureConfig missing")
	}
	if unknown == nil || unknown.Constructor != futureID.Constructor {
		t.Fatalf("unknown = %#v, want constructor %#x", unknown, futureID.Constructor)
	}
	if len(unknown.Data) < 8 {
		t.Fatalf("raw data = %#x", unknown.Data)
	}
}
