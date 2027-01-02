package schema

import (
	"context"
	"testing"

	"github.com/i-execute/GTG/tl"
)

func builtinForTest(t *testing.T) *tl.Schema {
	t.Helper()
	declarations, err := parseFixtureDeclsForBuiltin()
	if err != nil {
		t.Fatal(err)
	}
	return declarations
}

func parseFixtureDeclsForBuiltin() (*tl.Schema, error) {
	return BuildSchema(fixtureAPI(100, baseFixtureDecls()), fixtureMTProto())
}

func TestRuntimeAdoptAndRollback(t *testing.T) {
	runtime := NewRuntime(ModeTrack, builtinForTest(t), 100, false)
	if runtime.Current().Layer != 100 || runtime.Mode() != ModeTrack {
		t.Fatalf("initial state %+v", runtime.Current())
	}
	options := fixtureOptions()
	upgradedBundle := fixtureBundle(101, baseFixtureDecls())
	report, schemaValue, err := Validate(context.Background(), upgradedBundle, options)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := runtime.AdoptValidated(&Accepted{Schema: schemaValue, Layer: 101}, report, upgradedBundle.Meta); err != nil {
		t.Fatalf("adopt: %v", err)
	}
	if runtime.Current().Layer != 101 || runtime.Current().Report.Layer != 101 {
		t.Fatalf("current %+v", runtime.Current())
	}
	lowerBundle := fixtureBundle(99, baseFixtureDecls())
	_, lowerSchema, err := Validate(context.Background(), lowerBundle, fixtureOptionsAllowLower())
	if err != nil {
		t.Fatalf("validate lower: %v", err)
	}
	if err := runtime.Adopt(&Accepted{Schema: lowerSchema, Layer: 99}); err == nil {
		t.Fatal("expected lower layer refusal")
	}
	if runtime.Current().Layer != 101 {
		t.Fatal("rollback must keep previous accepted schema")
	}
	if runtime.LastError() == nil {
		t.Fatal("expected recorded adoption error")
	}
}

func fixtureOptionsAllowLower() ValidateOptions {
	options := fixtureOptions()
	options.AllowLower = true
	return options
}

func TestRuntimeResetToBuiltin(t *testing.T) {
	runtime := NewRuntime(ModePinned, builtinForTest(t), 100, false)
	bundle := fixtureBundle(102, baseFixtureDecls())
	report, schemaValue, err := Validate(context.Background(), bundle, fixtureOptions())
	if err != nil {
		t.Fatal(err)
	}
	if err := runtime.AdoptValidated(&Accepted{Schema: schemaValue, Layer: 102}, report, bundle.Meta); err != nil {
		t.Fatal(err)
	}
	runtime.ResetToBuiltin()
	if runtime.Current().Layer != 100 || runtime.LastError() != nil {
		t.Fatalf("reset state layer=%d err=%v", runtime.Current().Layer, runtime.LastError())
	}
}
