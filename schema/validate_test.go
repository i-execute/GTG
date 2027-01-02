package schema

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func fixtureOptions() ValidateOptions {
	return ValidateOptions{
		BuiltinLayer:    100,
		MinDeclarations: 4,
		MaxDeclarations: 100,
		MinCRCRatio:     0.9,
		TDLibLayer:      func(ctx context.Context) (int, error) { return 101, nil },
	}
}

func TestCanonicalKnownCRCs(t *testing.T) {
	cases := []string{
		"boolFalse#bc799737 = Bool;",
		"error#c4b9f9bb code:int text:string = Error;",
		"vector#1cb5c415 {t:Type} # [ t ] = Vector t;",
		"messages.dialogs#2dfdd993 flags:# topics:flags.0?Vector<ForumTopic> dialogs:Vector<Dialog> messages:Vector<Message> chats:Vector<Chat> users:Vector<User> = messages.Dialogs;",
	}
	for _, line := range cases {
		canonical, _, ok := canonicalDeclaration(line)
		if !ok {
			t.Fatalf("parse %q", line)
		}
		report := CheckCRC([]byte(line))
		if report.Matches != 1 || report.Total != 1 {
			t.Fatalf("crc mismatch for %q (canonical %q): %+v", line, canonical, report)
		}
	}
}

func TestCheckCRCDetectsCorruption(t *testing.T) {
	good := fixtureAPI(100, baseFixtureDecls())
	report := CheckCRC(good)
	if report.Total == 0 || report.Mismatch != 0 {
		t.Fatalf("fixture must be crc clean: %+v", report)
	}
	corrupted := strings.Replace(string(good), "bc799737", "deadbeef", 1)
	report = CheckCRC([]byte(corrupted))
	if report.Mismatch == 0 {
		t.Fatal("corrupted id must not match")
	}
}

func TestValidateAcceptsAdjacentLayers(t *testing.T) {
	options := fixtureOptions()
	for _, layer := range []int{100, 101} {
		bundle := fixtureBundle(layer, baseFixtureDecls())
		report, schemaValue, err := Validate(context.Background(), bundle, options)
		if err != nil {
			t.Fatalf("layer %d: %v", layer, err)
		}
		if schemaValue == nil || report.Layer != layer || report.CRCRatio < 0.9 {
			t.Fatalf("layer %d report %+v", layer, report)
		}
	}
}

func TestValidateRejectsLowerLayer(t *testing.T) {
	options := fixtureOptions()
	bundle := fixtureBundle(99, baseFixtureDecls())
	if _, _, err := Validate(context.Background(), bundle, options); err == nil {
		t.Fatal("expected lower layer rejection")
	} else if !errors.Is(err, ErrValidate) {
		t.Fatalf("err = %v", err)
	}
	options.AllowLower = true
	report, _, err := Validate(context.Background(), bundle, options)
	if err != nil {
		t.Fatalf("allow lower: %v", err)
	}
	if len(report.Warnings) == 0 {
		t.Fatal("expected lower layer warning")
	}
}

func TestValidateRejectsCRCPlummet(t *testing.T) {
	options := fixtureOptions()
	options.MinCRCRatio = 0.99
	bundle := fixtureBundle(100, baseFixtureDecls())
	corrupted := strings.Replace(string(bundle.API), "bc799737", "deadbeef", 1)
	bundle.API = []byte(corrupted)
	if _, _, err := Validate(context.Background(), bundle, options); err == nil || !strings.Contains(err.Error(), "crc") {
		t.Fatalf("expected crc failure, got %v", err)
	}
}

func TestValidateRejectsDuplicateConstructor(t *testing.T) {
	options := fixtureOptions()
	decls := baseFixtureDecls()
	decls = append(decls, fixtureDecl{name: "inputPeerClone", result: "InputPeer"})
	bundle := fixtureBundle(100, decls)
	line := fixtureLine(fixtureDecl{name: "inputPeerCopy", result: "InputPeer"})
	clone := strings.Replace(line, "inputPeerCopy", "inputPeerChat", 1)
	bundle.API = append(bundle.API, []byte(clone)...)
	if _, _, err := Validate(context.Background(), bundle, options); err == nil {
		t.Fatal("expected duplicate rejection")
	}
}

func TestValidateRejectsDeclarationCount(t *testing.T) {
	options := fixtureOptions()
	options.MinDeclarations = 10000
	bundle := fixtureBundle(100, baseFixtureDecls())
	if _, _, err := Validate(context.Background(), bundle, options); err == nil || !strings.Contains(err.Error(), "declaration count") {
		t.Fatalf("expected count failure, got %v", err)
	}
}

func TestValidateTDLibCrossCheck(t *testing.T) {
	options := fixtureOptions()
	bundle := fixtureBundle(100, baseFixtureDecls())
	options.TDLibLayer = func(ctx context.Context) (int, error) { return 0, errors.New("network down") }
	report, _, err := Validate(context.Background(), bundle, options)
	if err != nil {
		t.Fatalf("tdlib outage must warn, not fail: %v", err)
	}
	if report.TDLibChecked || len(report.Warnings) == 0 {
		t.Fatalf("report %+v", report)
	}
	options.TDLibLayer = func(ctx context.Context) (int, error) { return 90, nil }
	if _, _, err := Validate(context.Background(), bundle, options); err == nil {
		t.Fatal("tdlib below builtin must fail")
	}
}

func TestParseMode(t *testing.T) {
	for input, want := range map[string]Mode{"": ModePinned, "pinned": ModePinned, "TRACK": ModeTrack, "offline": ModeOffline} {
		got, err := ParseMode(input)
		if err != nil || got != want {
			t.Fatalf("ParseMode(%q) = %v, %v", input, got, err)
		}
	}
	if _, err := ParseMode("live"); err == nil {
		t.Fatal("expected unknown mode error")
	}
}
