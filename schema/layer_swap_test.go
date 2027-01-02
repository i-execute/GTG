package schema_test

import (
	"context"
	"embed"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/i-execute/GTG/schema"
)

//go:embed testdata/desktop_api_layer236.tl testdata/desktop_api_layer237.tl testdata/desktop_mtproto.tl
var desktopFixtures embed.FS

func desktopBundle(t *testing.T, layer int) schema.DesktopBundle {
	t.Helper()
	api, err := desktopFixtures.ReadFile(fmt.Sprintf("testdata/desktop_api_layer%d.tl", layer))
	if err != nil {
		t.Fatal(err)
	}
	mtproto, err := desktopFixtures.ReadFile("testdata/desktop_mtproto.tl")
	if err != nil {
		t.Fatal(err)
	}
	return schema.DesktopBundle{
		API:     api,
		MTProto: mtproto,
		Meta:    schema.DesktopMeta{Layer: layer, Source: "fixture", Commit: "fixture", FetchedAt: time.Unix(0, 0).UTC()},
	}
}

func fixtureValidateOptions(builtinLayer int) schema.ValidateOptions {
	return schema.ValidateOptions{
		BuiltinLayer: builtinLayer,
		BuiltinDecls: 2657,
		TDLibLayer:   func(context.Context) (int, error) { return 234, nil },
	}
}

// TestAdjacentLayerSwap covers loading two saved neighbouring layers, adopting
// a layer change at runtime and every rollback trigger: corruption, layer below
// the builtin one, and an oversized bundle.
func TestAdjacentLayerSwap(t *testing.T) {
	ctx := context.Background()
	opts := fixtureValidateOptions(233)
	runtime := schema.NewRuntime(schema.ModeTrack, schema.Builtin(), 233, false)

	// Load layer 236 and adopt it.
	report236, schema236, err := schema.Validate(ctx, desktopBundle(t, 236), opts)
	if err != nil {
		t.Fatalf("layer 236 must validate: %v", err)
	}
	if report236.Layer != 236 || report236.CRCRatio < 0.70 {
		t.Fatalf("report236 = %+v", report236)
	}
	if err := runtime.AdoptValidated(&schema.Accepted{Schema: schema236, Layer: 236}, report236, desktopBundle(t, 236).Meta); err != nil {
		t.Fatalf("adopt 236: %v", err)
	}
	if got := runtime.Current().Layer; got != 236 {
		t.Fatalf("Current().Layer = %d", got)
	}

	// Live swap to the neighbouring layer 237.
	bundle237 := desktopBundle(t, 237)
	report237, schema237, err := schema.Validate(ctx, bundle237, opts)
	if err != nil {
		t.Fatalf("layer 237 must validate: %v", err)
	}
	if report237.Layer != 237 {
		t.Fatalf("report237 = %+v", report237)
	}
	if err := runtime.AdoptValidated(&schema.Accepted{Schema: schema237, Layer: 237}, report237, bundle237.Meta); err != nil {
		t.Fatalf("adopt 237: %v", err)
	}
	if got := runtime.Current().Layer; got != 237 {
		t.Fatalf("Current().Layer = %d after swap", got)
	}

	// Rollback trigger: a bundle below the builtin layer is rejected and the
	// active layer stays untouched unless allow-lower is set.
	strict := schema.NewRuntime(schema.ModeTrack, schema.Builtin(), 237, false)
	if err := strict.AdoptValidated(&schema.Accepted{Schema: schema236, Layer: 236}, report236, desktopBundle(t, 236).Meta); err == nil {
		t.Fatal("layer below builtin must be rejected")
	}
	if got := runtime.Current().Layer; got != 237 {
		t.Fatalf("rejected lower layer must not change Current().Layer, got %d", got)
	}
	lenient := schema.NewRuntime(schema.ModeTrack, schema.Builtin(), 237, true)
	if err := lenient.AdoptValidated(&schema.Accepted{Schema: schema236, Layer: 236}, report236, desktopBundle(t, 236).Meta); err != nil {
		t.Fatalf("allow-lower must accept: %v", err)
	}
	if got := lenient.Current().Layer; got != 236 {
		t.Fatalf("explicit lower adopt = %d", got)
	}

	// Rollback trigger: corruption in api.tl or mtproto.tl is rejected and the
	// previously adopted layer stays active.
	corruptAPI := desktopBundle(t, 237)
	corruptAPI.API = corruptBytes(corruptAPI.API)
	if _, _, err := schema.Validate(ctx, corruptAPI, opts); err == nil {
		t.Fatal("corrupted api.tl must be rejected")
	}
	corruptMT := desktopBundle(t, 237)
	corruptMT.MTProto = corruptBytes(corruptMT.MTProto)
	if _, _, err := schema.Validate(ctx, corruptMT, opts); err == nil {
		t.Fatal("corrupted mtproto.tl must be rejected")
	}

	// Rollback trigger: an oversized bundle is rejected before parsing.
	oversized := desktopBundle(t, 237)
	oversized.API = make([]byte, 16<<20+1)
	if _, _, err := schema.Validate(ctx, oversized, opts); err == nil {
		t.Fatal("oversized bundle must be rejected")
	}

	if got := runtime.Current().Layer; got != 237 {
		t.Fatalf("failed validations must keep the active layer, got %d", got)
	}
}

func corruptBytes(input []byte) []byte {
	out := make([]byte, len(input))
	copy(out, input)
	for index := range out {
		if index%3 == 0 {
			out[index] ^= 0x20
		}
	}
	return out
}

// TestBuildDeterminism: building the same bytes twice yields the identical
// declaration sequence.
func TestBuildDeterminism(t *testing.T) {
	bundle := desktopBundle(t, 237)
	first, err := schema.BuildSchema(bundle.API, bundle.MTProto)
	if err != nil {
		t.Fatal(err)
	}
	second, err := schema.BuildSchema(bundle.API, bundle.MTProto)
	if err != nil {
		t.Fatal(err)
	}
	firstDecls := first.Declarations()
	secondDecls := second.Declarations()
	if len(firstDecls) != len(secondDecls) {
		t.Fatalf("sizes differ: %d != %d", len(firstDecls), len(secondDecls))
	}
	for index := range firstDecls {
		if !reflect.DeepEqual(firstDecls[index], secondDecls[index]) {
			t.Fatalf("declaration %d differs: %+v != %+v", index, firstDecls[index], secondDecls[index])
		}
	}
}
