package tlpack

import (
	"errors"
	"testing"
)

func TestBoxedResultContract(t *testing.T) {
	r := compileText(t, miniSchemaV2+"rpc_error#2144ca19 error_code:int error_message:string = RpcError;\n")
	inner := buildInner(t, r, 4, "value")
	wire, err := Encode(inner)
	if err != nil {
		t.Fatal(err)
	}
	for _, expr := range []string{"Inner", "Object", "X", ""} {
		v, u, err := DecodeResult(r, wire, Limits{}, expr)
		if err != nil || u != nil || v.Kind() != KindObject {
			t.Fatalf("%q: %v, %v", expr, u, err)
		}
	}
	if _, _, err := DecodeResult(r, wire, Limits{}, "Holder"); !errors.Is(err, ErrCodec) {
		t.Fatalf("unrelated result type accepted: %v", err)
	}
	plan, _ := r.PlanByName("rpc_error")
	rpc := NewObject(plan)
	rpc.Set("error_code", VInt32(400))
	rpc.Set("error_message", VString("bad request"))
	wire, err = Encode(rpc)
	if err != nil {
		t.Fatal(err)
	}
	for _, expr := range []string{"Inner", "int", "Vector<Inner>"} {
		v, u, err := DecodeResult(r, wire, Limits{}, expr)
		if err != nil || u != nil {
			t.Fatalf("RPC error (%q): %v %v", expr, u, err)
		}
		obj, ok := v.Object()
		if !ok || obj.Plan() != plan {
			t.Fatal(expr)
		}
	}
}
