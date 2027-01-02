package tlparse

import "testing"

func TestParseFlagsFunctionsAndPrefixDeduplication(t *testing.T) {
	source := []byte("thing#aabbccdd flags:# enabled:flags.0?true name:flags.1?string = Thing;\n---functions---\ncallPrefix#01020304 token:string = Error;\ncall#01020304 {X:Type} token:string query:!X = X;\n")
	declarations, err := Parse(source)
	if err != nil || len(declarations) != 2 {
		t.Fatal(err)
	}
	if declarations[0].Name != "thing" || declarations[0].Fields[1].Flag != 0 || declarations[1].Name != "call" || !declarations[1].Function {
		t.Fatal("parse mismatch")
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte("node#01020304 value:int = Node;"))
	f.Fuzz(func(t *testing.T, source []byte) {
		_, _ = Parse(source)
	})
}

func TestParseSkipsCommentedDeclarations(t *testing.T) {
	source := []byte("// LAYER 236\n//help.configSimple#d997c3c5 date:int expires:int dc_id:int = help.ConfigSimple;\nactive#aabb0001 = Thing;\nlegacy#01020304 gone:int = Thing; // trailing note\n")
	declarations, err := Parse(source)
	if err != nil || len(declarations) != 2 {
		t.Fatalf("declarations=%d err=%v", len(declarations), err)
	}
	if declarations[0].Name != "active" || declarations[1].Name != "legacy" {
		t.Fatalf("names %q %q", declarations[0].Name, declarations[1].Name)
	}
	if len(declarations[1].Fields) != 1 {
		t.Fatalf("inline comment leaked: %+v", declarations[1])
	}
}
