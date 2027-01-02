package testschema

import (
	"bytes"
	"fmt"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"

	"github.com/i-execute/GTG/schema"
)

func Next(t testing.TB, schemaDir string) schema.DesktopBundle {
	t.Helper()
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join(schemaDir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	current := schema.BuiltinLayer()
	marker := func(n int) []byte { return []byte(fmt.Sprintf("// LAYER %d\n", n)) }
	api := read("builtin_api.tl")
	if current <= 0 || bytes.Count(api, marker(current)) != 1 {
		t.Fatalf("cannot find unique layer %d in builtin input", current)
	}
	api = bytes.Replace(api, marker(current), marker(current+1), 1)
	line := func(name, tail string) string {
		if _, ok := schema.Builtin().Declaration(name); ok {
			t.Fatalf("test name already published: %s", name)
		}
		return fmt.Sprintf("%s#%08x %s;\n", name, crc32.ChecksumIEEE([]byte(name+" "+tail)), tail)
	}
	api = append(api, []byte("\n---types---\n"+line("futureConfig", "expires:int = FutureConfig")+"---functions---\n"+line("messages.sendFuture", "flags:# peer:InputPeer message:string = FutureConfig"))...)
	return schema.DesktopBundle{API: api, MTProto: read("builtin_mtproto.tl"), Meta: schema.DesktopMeta{Layer: current + 1, Source: "synthetic-future-layer"}}
}
