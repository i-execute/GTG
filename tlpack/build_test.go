package tlpack

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func buildMiniDecls() []tl.Declaration {
	return []tl.Declaration{
		{
			Name:        "peerUser",
			Constructor: 0x59511722,
			Result:      "Peer",
			Fields: []tl.Field{
				{Name: "user_id", Type: "long", Flag: -1},
			},
		},
		{
			Name:        "msg",
			Constructor: 0x11223344,
			Result:      "Msg",
			Fields: []tl.Field{
				{Name: "flags", Type: "#", Flag: -1},
				{Name: "out", Type: "flags.1?true", Flag: 1},
				{Name: "id", Type: "int", Flag: -1},
				{Name: "peer_id", Type: "Peer", Flag: -1},
				{Name: "text", Type: "string", Flag: -1},
				{Name: "views", Type: "flags.10?int", Flag: 10},
				{Name: "forwards", Type: "flags.10?int", Flag: 10},
			},
		},
	}
}

func TestBuildAndBuildAny(t *testing.T) {
	reg, err := Compile(buildMiniDecls())
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	// Build with explicit tlpack.Value fields.
	peerObj, err := reg.Build("peerUser", map[string]Value{
		"user_id": VInt64(42),
	})
	if err != nil {
		t.Fatalf("Build peerUser: %v", err)
	}
	msgObj, err := reg.Build("msg", map[string]Value{
		"out":     VTrue(),
		"id":      VInt32(7),
		"peer_id": VObject(peerObj),
		"text":    VString("hello"),
	})
	if err != nil {
		t.Fatalf("Build msg: %v", err)
	}
	wire1, err := Encode(msgObj)
	if err != nil {
		t.Fatalf("Encode msg: %v", err)
	}

	// BuildAny with native Go types + nested map constructor.
	msgAny, err := reg.BuildAny("msg", map[string]any{
		"out": true,
		"id":  7,
		"peer_id": map[string]any{
			"_":       "peerUser",
			"user_id": 42,
		},
		"text": "hello",
	})
	if err != nil {
		t.Fatalf("BuildAny msg: %v", err)
	}
	wire2, err := Encode(msgAny)
	if err != nil {
		t.Fatalf("Encode BuildAny: %v", err)
	}
	if !bytes.Equal(wire1, wire2) {
		t.Fatalf("wire mismatch: %x vs %x", wire1, wire2)
	}

	// Validation: unknown field and missing required field must fail.
	if _, err := reg.Build("peerUser", map[string]Value{"user_id": VInt64(1), "extra": VInt32(2)}); err == nil {
		t.Fatal("expected unknown field error")
	}
	if _, err := reg.Build("peerUser", map[string]Value{}); err == nil {
		t.Fatal("expected missing required field error")
	}
	if _, err := reg.BuildAny("msg", map[string]any{
		"id":      7,
		"peer_id": map[string]any{"_": "peerUser", "user_id": 42},
		"text":    12345, // wrong type
	}); err == nil {
		t.Fatal("expected type mismatch error")
	}
}

func TestObjectDynamicRoundTrip(t *testing.T) {
	reg, err := Compile(buildMiniDecls())
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	orig, err := reg.BuildAny("msg", map[string]any{
		"out":      true,
		"id":       99,
		"peer_id":  map[string]any{"_": "peerUser", "user_id": int64(777)},
		"text":     "roundtrip",
		"views":    10,
		"forwards": 3,
	})
	if err != nil {
		t.Fatalf("BuildAny: %v", err)
	}
	dyn := ObjectToDynamic(orig)
	if dyn.Name != "msg" {
		t.Fatalf("dyn.Name = %q", dyn.Name)
	}
	back, err := DynamicToObject(reg, dyn)
	if err != nil {
		t.Fatalf("DynamicToObject: %v", err)
	}
	w1, err := Encode(orig)
	if err != nil {
		t.Fatal(err)
	}
	w2, err := Encode(back)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(w1, w2) {
		t.Fatalf("roundtrip bytes mismatch: %x vs %x", w1, w2)
	}
}

func TestDecodeResultRPCErrorOnVectorMethod(t *testing.T) {
	decls := append(buildMiniDecls(), tl.Declaration{
		Name:        "rpc_error",
		Constructor: 0x2144ca19,
		Result:      "RpcError",
		Fields: []tl.Field{
			{Name: "error_code", Type: "int", Flag: -1},
			{Name: "error_message", Type: "string", Flag: -1},
		},
	})
	reg, err := Compile(decls)
	if err != nil {
		t.Fatal(err)
	}
	rpcErrObj, err := reg.Build("rpc_error", map[string]Value{
		"error_code":    VInt32(401),
		"error_message": VString("AUTH_KEY_UNREGISTERED"),
	})
	if err != nil {
		t.Fatal(err)
	}
	raw, err := Encode(rpcErrObj)
	if err != nil {
		t.Fatal(err)
	}
	val, unknown, err := DecodeResult(reg, raw, DefaultLimits(), "Vector<Peer>")
	if err != nil || unknown != nil {
		t.Fatalf("DecodeResult rpc_error on Vector<Peer>: val=%v unknown=%v err=%v", val, unknown, err)
	}
	got, ok := val.Object()
	if !ok || got.Plan().Name != "rpc_error" {
		t.Fatalf("expected rpc_error object, got %v", val)
	}
	msg, _ := got.Field("error_message")
	text, _ := msg.String()
	if text != "AUTH_KEY_UNREGISTERED" {
		t.Fatalf("error_message = %q", text)
	}
}

func TestBuildAnyInt64PrecisionAndSafety(t *testing.T) {
	reg, err := Compile(buildMiniDecls())
	if err != nil {
		t.Fatal(err)
	}
	// Exact int64 > 2^53 must be preserved.
	const want int64 = 9007199254740993
	obj, err := reg.BuildAny("peerUser", map[string]any{"user_id": want})
	if err != nil {
		t.Fatalf("int64: %v", err)
	}
	v, _ := obj.Field("user_id")
	if got, _ := v.Int64(); got != want {
		t.Fatalf("int64 got=%d want=%d", got, want)
	}
	// Exact decimal string must be accepted.
	obj, err = reg.BuildAny("peerUser", map[string]any{"user_id": "9007199254740993"})
	if err != nil {
		t.Fatalf("decimal string: %v", err)
	}
	v, _ = obj.Field("user_id")
	if got, _ := v.Int64(); got != want {
		t.Fatalf("decimal string got=%d want=%d", got, want)
	}
	// Negative decimal string and json.Number must be accepted.
	obj, err = reg.BuildAny("peerUser", map[string]any{"user_id": json.Number("-9223372036854775808")})
	if err != nil {
		t.Fatalf("json.Number MinInt64: %v", err)
	}
	v, _ = obj.Field("user_id")
	if got, _ := v.Int64(); got != math.MinInt64 {
		t.Fatalf("json.Number got=%d want=%d", got, int64(math.MinInt64))
	}
	// Safe float64 within 2^53-1 is allowed.
	obj, err = reg.BuildAny("peerUser", map[string]any{"user_id": float64(9007199254740991)})
	if err != nil {
		t.Fatalf("safe float64: %v", err)
	}
	v, _ = obj.Field("user_id")
	if got, _ := v.Int64(); got != 9007199254740991 {
		t.Fatalf("safe float64 got=%d", got)
	}
	// Unsafe float64 values (loss of precision or 2^63 wrap) MUST be rejected.
	for _, bad := range []any{
		float64(9007199254740992),
		float64(9007199254740993),
		float64(1 << 63),
		-float64(1 << 63),
		math.NaN(),
		math.Inf(1),
		12.5,
		" 123 ",
		"0x10",
		"9223372036854775808",
	} {
		if _, err := reg.BuildAny("peerUser", map[string]any{"user_id": bad}); err == nil {
			t.Fatalf("unsafe value %#v (%T) was accepted for int64", bad, bad)
		}
	}
}

func TestBuildAnyRejectsCyclesAndWrongUnion(t *testing.T) {
	reg := compileText(t, `
node#aabbcc20 flags:# child:flags.0?Node = Node;
peer#aabbcc23 = InputPeer;
user#aabbcc24 = InputUser;
---functions---
wrap#aabbcc26 {X:Type} query:!X = X;
send#aabbcc25 peer:InputPeer = Bool;
`)
	// Cyclic map graph.
	cyclic := map[string]any{"_": "node"}
	cyclic["child"] = cyclic
	if _, err := reg.BuildAny("node", cyclic); !errors.Is(err, ErrLimit) {
		t.Fatalf("cyclic map accepted: %v", err)
	}
	// Cyclic *Object passed to BuildAny.
	nodePlan, _ := reg.PlanByName("node")
	cObj := NewObject(nodePlan)
	cObj.Set("child", VObject(cObj))
	if _, err := reg.BuildAny("node", map[string]any{"child": cObj}); !errors.Is(err, ErrLimit) {
		t.Fatalf("cyclic *Object accepted: %v", err)
	}
	// Wrong union type in Build and BuildAny.
	userPlan, _ := reg.PlanByName("user")
	userObj := NewObject(userPlan)
	if _, err := reg.Build("send", map[string]Value{"peer": VObject(userObj)}); err == nil {
		t.Fatal("Build accepted InputUser for InputPeer")
	}
	if _, err := reg.BuildAny("send", map[string]any{"peer": userObj}); err == nil {
		t.Fatal("BuildAny accepted InputUser for InputPeer")
	}
	// Generic !X must require a function, not a constructor.
	if _, err := reg.BuildAny("wrap", map[string]any{"query": map[string]any{"_": "peer"}}); err == nil {
		t.Fatal("BuildAny accepted non-function for !X query")
	}
	if _, err := reg.BuildAny("wrap", map[string]any{"query": map[string]any{"_": "send", "peer": map[string]any{"_": "peer"}}}); err != nil {
		t.Fatalf("BuildAny rejected valid generic !X function: %v", err)
	}
}
