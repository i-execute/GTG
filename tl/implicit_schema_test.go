package tl_test

import (
	"bytes"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"testing"
)

func TestImplicitOfficialCombinatorNumbers(t *testing.T) {
	src := []byte("bytes=Bytes;int128 4* [int] = Int128;int ? = Int;\nlong ? = Long;\nstring ? = String;\nvector {t:Type} # [ t ] = Vector t;\nuser id:int first_name:string last_name:string = User;\n---functions---\ngetUsers users:Vector<User> = Vector<User>;")
	s, e := tl.ParseSchema(src)
	if e != nil {
		t.Fatal(e)
	}
	if s.Len() != 2 {
		t.Fatalf("native prelude is not ordinary empty objects: %d", s.Len())
	}
	user, ok := s.Declaration("user")
	if !ok || user.Constructor != 0xd23c81a3 || len(user.Fields) != 3 {
		t.Fatalf("official constructor: %+v", user)
	}
	fn, ok := s.Declaration("getUsers")
	if !ok || !fn.Function || len(fn.Fields) != 1 {
		t.Fatalf("missing method: %+v", fn)
	}
	reg, e := tlpack.Compile(s.Declarations())
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = reg.EncodeAnyTo(nil, "getUsers", map[string]any{"users": []any{map[string]any{"_": "user", "id": 13, "first_name": "Ada", "last_name": "Lee"}}}); e != nil {
		t.Fatal(e)
	}
}

func TestImplicitNumbersAgainstTDLibCompiler(t *testing.T) {
	src := `int ? = Int; long ? = Long; string ? = String; bytes = Bytes;
true#3fedd339 = True;
vector#1cb5c415 {t:Type} # [ t ] = Vector t;
testChild x:int = TestChild;
testOrdinary flags:# enabled:flags.0?true blob:bytes more:flags.1?bytes children:Vector<TestChild> = TestOrdinary;
testNested lists:Vector<Vector<int>> = TestNested;
testBare nested:%TestChild = TestBare;
dummyHttpWait = HttpWait;
rsa_public_key n:string e:string = RSAPublicKey;
---functions---
test.generic {X:Type} q:!X = X;
test.batch items:Vector<TestChild> = Vector<TestChild>;
test.nested = Vector<Vector<TestChild>>;
test.useConfigSimple = help.ConfigSimple;
test.parseInputAppEvent = InputAppEvent;`
	identities := map[string]uint32{"testChild": 0x823d1770, "testOrdinary": 0xad25b23c, "testNested": 0x82f5112e, "testBare": 0x31b71796,
		"test.generic": 0x0755dcb4, "test.batch": 0xa9e0b3d4, "test.nested": 0x4cc163df, "dummyHttpWait": 0xc937ca2e, "rsa_public_key": 0x7a19cb76,
		"test.useConfigSimple": 0xf9b7b23d, "test.parseInputAppEvent": 0xbb0d87f1}
	s, e := tl.ParseSchema([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	reg, e := tlpack.Compile(s.Declarations())
	if e != nil {
		t.Fatal(e)
	}
	for name, id := range identities {
		plan, ok := reg.Plan(id)
		if !ok || plan.Name != name {
			t.Errorf("%s: wrong computed ID %08x", name, id)
		}
	}
	direct, _, e := reg.EncodeAnyTo(nil, "test.useConfigSimple", map[string]any{})
	if e != nil || !bytes.Equal(direct, []byte{0x3d, 0xb2, 0xb7, 0xf9}) {
		t.Fatalf("request %x: %v", direct, e)
	}
	for _, bad := range []string{"testChild x:int = TestChild;\ncollision#823d1770 = Other;", "weird x:Unsupported<Shape> = Weird;", "future x:int = Future", "ok#fd = Good; broken;"} {
		if _, e := tl.ParseSchema([]byte(bad)); e == nil {
			t.Fatalf("invalid or unsupported signature accepted: %s", bad)
		}
	}
}
