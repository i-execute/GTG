package schema

import (
	"testing"
)

func TestModeFileRoundtrip(t *testing.T) {
	dir := t.TempDir()
	mode, err := ReadMode(dir)
	if err != nil || mode != ModePinned {
		t.Fatalf("default mode = %v, %v", mode, err)
	}
	if err := WriteMode(dir, ModeTrack); err != nil {
		t.Fatalf("write: %v", err)
	}
	mode, err = ReadMode(dir)
	if err != nil || mode != ModeTrack {
		t.Fatalf("read = %v, %v", mode, err)
	}
	if err := WriteMode(dir, Mode("live")); err == nil {
		t.Fatal("unknown mode must be rejected")
	}
	if got := ModeFromDirOr(dir, "offline"); got != ModeOffline {
		t.Fatalf("flag override = %v", got)
	}
	if got := ModeFromDirOr(dir, ""); got != ModeTrack {
		t.Fatalf("file mode = %v", got)
	}
	if got := ModeFromDirOr(t.TempDir(), ""); got != ModePinned {
		t.Fatalf("missing file = %v", got)
	}
}

func TestMergePrefersCacheAndKeepsWireDecls(t *testing.T) {
	builtinDecls := append(baseFixtureDecls(), fixtureDecl{name: "legacy.wire", fields: "payload:bytes", result: "Object"})
	builtin, err := BuildSchema(fixtureAPI(100, builtinDecls), fixtureMTProto())
	if err != nil {
		t.Fatal(err)
	}
	cacheDecls := []fixtureDecl{
		{name: "boolFalse", result: "Bool"},
		{name: "boolTrue", result: "Bool"},
		{name: "error", fields: "code:int text:string", result: "Error"},
		{name: "inputPeerSelf", result: "InputPeer"},
		{name: "inputPeerChat", fields: "chat_id:long", result: "InputPeer"},
		{name: "configSimple", fields: "date:int expires:int", result: "Config"},
		{name: "help.getConfig", result: "Config", funct: true},
		{name: "users.getUsers", fields: "id:Vector<InputUser>", result: "Vector<User>", funct: true},
		{name: "messages.sendMessage", fields: "peer:InputPeer message:string random_id:long", result: "Updates", funct: true},
		{name: "tomorrow.method", fields: "token:string", result: "Config", funct: true},
	}
	cache, err := BuildSchema(fixtureAPI(101, cacheDecls), fixtureMTProto())
	if err != nil {
		t.Fatal(err)
	}
	merged, err := Merge(cache, builtin)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if _, ok := merged.Declaration("tomorrow.method"); !ok {
		t.Fatal("cache-only method must survive the merge")
	}
	if _, ok := merged.Declaration("resPQ"); !ok {
		t.Fatal("wire declaration from the builtin schema must survive the merge")
	}
	if _, ok := merged.Declaration("legacy.wire"); !ok {
		t.Fatal("builtin-only declaration must survive the merge")
	}
	if declaration, ok := merged.Declaration("messages.sendMessage"); !ok || declaration.Constructor != cacheDeclarationID(t, "messages.sendMessage") {
		t.Fatalf("cache declaration must win: %#v", declaration)
	}
	again, err := Merge(cache, builtin)
	if err != nil {
		t.Fatal(err)
	}
	if len(merged.Declarations()) != len(again.Declarations()) {
		t.Fatal("merge must be deterministic in size")
	}
	seen := map[string]uint32{}
	for _, declaration := range merged.Declarations() {
		seen[declaration.Name] = declaration.Constructor
	}
	for _, declaration := range again.Declarations() {
		if seen[declaration.Name] != declaration.Constructor {
			t.Fatal("merge must be deterministic")
		}
	}
	if _, err := Merge(nil, builtin); err != nil {
		t.Fatalf("nil cache: %v", err)
	}
	if _, err := Merge(cache, nil); err == nil {
		t.Fatal("nil builtin must be rejected")
	}
}

func cacheDeclarationID(t *testing.T, name string) uint32 {
	t.Helper()
	declarations, err := BuildSchema(fixtureAPI(101, baseFixtureDecls()), fixtureMTProto())
	if err != nil {
		t.Fatal(err)
	}
	declaration, ok := declarations.Declaration(name)
	if !ok {
		t.Fatalf("missing %s", name)
	}
	return declaration.Constructor
}

func TestDiffReportsEvolution(t *testing.T) {
	oldSchema, err := BuildSchema(fixtureAPI(100, baseFixtureDecls()), fixtureMTProto())
	if err != nil {
		t.Fatal(err)
	}
	evolved := append(baseFixtureDecls(),
		fixtureDecl{name: "tomorrow.method", result: "Config", funct: true},
	)
	newSchema, err := BuildSchema(fixtureAPI(101, evolved), fixtureMTProto())
	if err != nil {
		t.Fatal(err)
	}
	report := DiffSchemas(newSchema, oldSchema)
	report.CacheLayer = 101
	report.BuiltinLayer = 100
	if len(report.Added) != 1 || report.Added[0].Name != "tomorrow.method" {
		t.Fatalf("added = %#v", report.Added)
	}
	if len(report.Removed) != 0 || len(report.Changed) != 0 {
		t.Fatalf("removed=%#v changed=%#v", report.Removed, report.Changed)
	}
	summary := report.Summary()
	if summary == "" {
		t.Fatal("empty summary")
	}
	if len(report.Examples(5)) == 0 {
		t.Fatal("examples must not be empty")
	}
}
