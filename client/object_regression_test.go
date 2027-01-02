package client

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func objectWire(t *testing.T, name string, fields map[string]any) []byte {
	t.Helper()
	data, err := schema.Builtin().Encode(tl.Dynamic{Name: name, Fields: fields})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestObjectResultOwnsBuffers(t *testing.T) {
	reg, err := tlpack.Compile(schema.Builtin().Declarations())
	if err != nil {
		t.Fatal(err)
	}
	for _, vector := range []bool{false, true} {
		for _, compressed := range []bool{false, true} {
			wire := objectWire(t, "error", map[string]any{"code": int32(7), "text": "retained response"})
			resultType := "Error"
			if vector {
				wire = append([]byte{0x15, 0xc4, 0xb5, 0x1c, 1, 0, 0, 0}, wire...)
				resultType = "Vector<Error>"
			}
			if compressed {
				var buf bytes.Buffer
				z := gzip.NewWriter(&buf)
				if _, err := z.Write(wire); err != nil {
					t.Fatal(err)
				}
				if err := z.Close(); err != nil {
					t.Fatal(err)
				}
				wire = objectWire(t, "gzip_packed", map[string]any{"packed_data": string(buf.Bytes())})
			}
			result, matched, err := (&Client{}).decodeObjectResult(wire, reg, resultType)
			if err != nil || !matched {
				t.Fatalf("decode: %v", err)
			}
			clear(wire)
			obj := result.Object()
			if vector {
				obj, _ = result.List()[0].Object()
			}
			value, _ := obj.Field("text")
			text, _ := value.String()
			if text != "retained response" {
				t.Fatalf("vector=%v gzip=%v: returned buffer was cleared", vector, compressed)
			}
		}
	}
}

func TestObjectVectorRPCError(t *testing.T) {
	reg, err := tlpack.Compile(schema.Builtin().Declarations())
	if err != nil {
		t.Fatal(err)
	}
	wire := objectWire(t, "rpc_error", map[string]any{"error_code": int32(420), "error_message": "FLOOD_WAIT_3"})
	_, matched, err := (&Client{}).decodeObjectResult(wire, reg, "Vector<User>")
	var rpc *RPCError
	if !matched || !errors.As(err, &rpc) || rpc.FloodWait != 3 {
		t.Fatalf("expected RPC flood wait, got %v", err)
	}
}

func TestSetSchemaDoesNotChangeGlobalRegistry(t *testing.T) {
	before := tlpack.Current()
	t.Cleanup(func() { tlpack.Set(before) })
	if err := (&Client{}).SetSchema(schema.Builtin(), 237); err != nil {
		t.Fatal(err)
	}
	if tlpack.Current() != before {
		t.Fatal("client schema modified the process-wide registry")
	}
}

func TestObjectSchemasAreIsolatedAndTransactional(t *testing.T) {
	makeSchema := func(name string, id uint32) *tl.Schema {
		t.Helper()
		decls := append(schema.Builtin().Declarations(), tl.Declaration{Name: name, Constructor: id, Result: "Bool", Function: true})
		s, err := tl.Build(decls)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	a, b := &Client{}, &Client{}
	sa, sb := makeSchema("test.first", 0x11223340), makeSchema("test.second", 0x11223341)
	if err := a.SetSchema(sa, 237); err != nil {
		t.Fatal(err)
	}
	if err := b.SetSchema(sb, 238); err != nil {
		t.Fatal(err)
	}
	if _, ok := a.registryNow().PlanByName("test.second"); ok {
		t.Fatal("second client leaked into first")
	}
	if _, ok := b.registryNow().PlanByName("test.first"); ok {
		t.Fatal("first client leaked into second")
	}
	if _, ok := a.registryNow().PlanByName("test.first"); !ok {
		t.Fatal("missing accepted method")
	}
	broken, err := tl.Build([]tl.Declaration{{Name: "broken", Constructor: 0x11223342, Result: "Broken", Fields: []tl.Field{{Name: "field", Type: "%MissingType", Flag: -1}}}})
	if err != nil {
		t.Fatal(err)
	}
	reg := a.registryNow()
	if err := a.SetSchema(broken, 999); err == nil {
		t.Fatal("invalid registry accepted")
	}
	if a.ActiveLayer() != 237 || a.ActiveSchema() != sa || a.registryNow() != reg {
		t.Fatal("failed schema adoption modified the client")
	}
}

func TestBuildObjectUsesClientSchema(t *testing.T) {
	x := &Client{}
	peer, err := x.BuildObject("inputPeerSelf", nil)
	if err != nil {
		t.Fatal(err)
	}
	request, err := x.BuildObject("messages.sendMessage", map[string]tlpack.Value{
		"peer": tlpack.VObject(peer), "message": tlpack.VString("hello"), "random_id": tlpack.VInt64(9007199254740993),
	})
	if err != nil {
		t.Fatal(err)
	}
	v, _ := request.Field("random_id")
	id, ok := v.Int64()
	if !ok || id != 9007199254740993 {
		t.Fatal("int64 precision lost")
	}
	if _, err := x.BuildObject("inputPeerSelf", map[string]tlpack.Value{"typo": tlpack.VTrue()}); !errors.Is(err, ErrParam) {
		t.Fatalf("unknown field: %v", err)
	}
	if _, err := x.BuildObject("messages.sendMessage", nil); !errors.Is(err, ErrParam) {
		t.Fatalf("missing required fields: %v", err)
	}
	if _, err := x.BuildObject("unknown.constructor", nil); !errors.Is(err, ErrParam) {
		t.Fatalf("unknown declaration: %v", err)
	}
}

func TestInvokeObjectEncryptedWireOwnership(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 256)
	salt := [8]byte{9}
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
		if request.Name == "help.getNearestDc" {
			return schema.Builtin().Encode(tl.Dynamic{Name: "nearestDc", Fields: map[string]any{"country": "TEST", "this_dc": int32(2), "nearest_dc": int32(2)}})
		}
		return bootstrap.FakeDefaultResult(request.Name)
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	x, err := Dial(ctx, Config{Endpoint: server.Addr(), Transport: Intermediate, AuthKey: key, ServerSalt: salt, APIID: 123, APIHash: []byte("synthetic-hash"), DeviceModel: "test", SystemVersion: "test", AppVersion: "test", Language: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	result, err := x.InvokeObject(ctx, "help.getNearestDc", nil)
	if err != nil {
		t.Fatal(err)
	}
	country, ok := result.At("country")
	text, _ := country.String()
	if !ok || text != "TEST" {
		t.Fatalf("wire result was cleared: %q", text)
	}
}

func TestCloseInterruptsInFlightObjectRPC(t *testing.T) {
	t.Run("request-response", func(t *testing.T) { testCloseInterruptsInFlightObjectRPC(t, 0) })
	t.Run("continuous", func(t *testing.T) { testCloseInterruptsInFlightObjectRPC(t, 8) })
}

func testCloseInterruptsInFlightObjectRPC(t *testing.T, buffer int) {
	t.Helper()
	key := bytes.Repeat([]byte{7}, 256)
	salt := [8]byte{9}
	server, err := bootstrap.StartFake(bootstrap.FakeConfig{AuthKey: key, Salt: salt})
	if err != nil {
		t.Fatal(err)
	}
	entered, release := make(chan struct{}), make(chan struct{})
	defer func() { close(release); _ = server.Close() }()
	server.SetHandler(func(request tl.Dynamic) ([]byte, error) {
		if request.Name == "help.getNearestDc" {
			close(entered)
			<-release
		}
		return bootstrap.FakeDefaultResult(request.Name)
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	x, err := Dial(ctx, Config{UpdateBuffer: buffer, Endpoint: server.Addr(), Transport: Intermediate, AuthKey: key, ServerSalt: salt, APIID: 123, APIHash: []byte("synthetic-hash"), DeviceModel: "test", SystemVersion: "test", AppVersion: "test", Language: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer x.Close()
	rpcDone := make(chan error, 1)
	go func() { _, err := x.InvokeObject(ctx, "help.getNearestDc", nil); rpcDone <- err }()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("RPC never reached server")
	}
	closed := make(chan error, 1)
	go func() { closed <- x.Close() }()
	select {
	case err := <-closed:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(500 * time.Millisecond):
		cancel()
		<-closed
		t.Fatal("Close did not interrupt RPC")
	}
	select {
	case err := <-rpcDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("RPC error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("RPC did not finish")
	}
}
