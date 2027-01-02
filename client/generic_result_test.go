package client

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/i-execute/GTG/internal/bootstrap"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func TestEncryptedGenericWrapperReturnsVector(t *testing.T) {
	_, x, _ := startFakeClient(t, func(request tl.Dynamic) ([]byte, error) {
		if request.Name == "invokeWithoutUpdates" {
			return bootstrap.FakeUserVector(9007199254740993)
		}
		return bootstrap.FakeDefaultResult(request.Name)
	})
	query, err := x.BuildObject("users.getUsers", map[string]tlpack.Value{"id": tlpack.VList(nil)})
	if err != nil {
		t.Fatal(err)
	}
	result, err := x.InvokeObject(context.Background(), "invokeWithoutUpdates", map[string]tlpack.Value{"query": tlpack.VObject(query)})
	if err != nil || len(result.List()) != 1 {
		t.Fatal("generic vector response", err)
	}
	obj, _ := result.List()[0].Object()
	id, _ := obj.Field("id")
	if actual, _ := id.Int64(); actual != 9007199254740993 {
		t.Fatal("generic result precision", actual)
	}
	legacy, err := x.Call(context.Background(), tl.Dynamic{Name: "invokeWithoutUpdates", Fields: map[string]any{"query": tl.Dynamic{Name: "users.getUsers", Fields: map[string]any{"id": []any{}}}}})
	if err != nil {
		t.Fatal(err)
	}
	if items, ok := legacy.Fields["items"].([]any); !ok || len(items) != 1 {
		t.Fatal("legacy generic vector", legacy.Name)
	}
	if _, err := x.Invoke(context.Background(), "invokeWithoutUpdates", Params{"query": map[string]any{"_": "users.getUsers", "id": []any{}}}); err != nil {
		t.Fatal("map query wrapper", err)
	}
	cyclic := map[string]any{"_": "invokeWithoutUpdates"}
	cyclic["query"] = cyclic
	if _, err := x.Invoke(context.Background(), "invokeWithoutUpdates", Params{"query": cyclic}); err == nil {
		t.Fatal("cyclic map query accepted")
	}
}

func TestObjectScalarResultOwnershipAndRPCError(t *testing.T) {
	x := &Client{}
	emptyVector := binary.LittleEndian.AppendUint32(nil, 0x1cb5c415)
	emptyVector = binary.LittleEndian.AppendUint32(emptyVector, 0)
	empty, _, err := x.decodeObjectResult(emptyVector, x.registryNow(), "Vector<User>")
	if err != nil || empty.Value().Kind() != tlpack.KindList || len(empty.List()) != 0 {
		t.Fatal("empty vector lost its result kind", err)
	}
	wire := []byte{4, 'o', 'w', 'n', 's', 0, 0, 0}
	result, _, err := x.decodeObjectResult(wire, x.registryNow(), "string")
	if err != nil {
		t.Fatal(err)
	}
	clear(wire)
	if text, _ := result.Value().String(); text != "owns" {
		t.Fatal("scalar buffer cleared")
	}
	wire = binary.LittleEndian.AppendUint64(nil, 9007199254740993)
	result, _, err = x.decodeObjectResult(wire, x.registryNow(), "long")
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := result.Value().Int64(); n != 9007199254740993 {
		t.Fatal("scalar precision", n)
	}
	legacy, _, err := x.decodeResult(wire, "long")
	if err != nil || legacy.Fields["value"] != int64(9007199254740993) {
		t.Fatal("legacy scalar", err)
	}
	errWire := objectWire(t, "rpc_error", map[string]any{"error_code": int32(400), "error_message": "TEST_ERROR"})
	if _, _, err := x.decodeObjectResult(errWire, x.registryNow(), "long"); err == nil {
		t.Fatal("scalar RPC error accepted")
	}
	if _, _, err := x.decodeResult(errWire, "long"); err == nil {
		t.Fatal("legacy scalar RPC error accepted")
	}
}
