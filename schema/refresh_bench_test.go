package schema

import (
	"context"
	"os"
	"testing"
)

func BenchmarkResolvePinned(b *testing.B) {
	Builtin()
	BuiltinRegistry()
	b.ReportAllocs()
	for b.Loop() {
		result, err := Resolve(context.Background(), ResolveOptions{Mode: ModePinned})
		if err != nil || result.Report.Declarations == 0 {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateDesktop(b *testing.B) {
	api, err := os.ReadFile("testdata/desktop_api_layer237.tl")
	if err != nil {
		b.Fatal(err)
	}
	mt, err := os.ReadFile("testdata/desktop_mtproto.tl")
	if err != nil {
		b.Fatal(err)
	}
	opt := ValidateOptions{SkipTDLib: true, BuiltinLayer: BuiltinLayer()}
	bundle := DesktopBundle{API: api, MTProto: mt, Meta: DesktopMeta{Layer: 237}}
	b.ReportAllocs()
	for b.Loop() {
		r, s, err := Validate(context.Background(), bundle, opt)
		if err != nil || s.Len() != r.Declarations {
			b.Fatalf("%+v %v", r, err)
		}
	}
}
