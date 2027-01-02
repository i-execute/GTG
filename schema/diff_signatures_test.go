package schema

import (
	"strings"
	"testing"
)

func TestDiffSameIDTracksSignatureChanges(t *testing.T) {
	a, e := BuildSchema([]byte("node#cc001122 id:long = Node;"))
	if e != nil {
		t.Fatal(e)
	}
	for _, src := range []string{"node#cc001122 id:long flags:# next:flags.0?string = Node;", "---functions---\nnode#cc001122 id:long = Node;", "node#cc001122 id:long = Other;"} {
		b, e := BuildSchema([]byte(src))
		if e != nil {
			t.Fatal(e)
		}
		r := DiffSchemas(b, a)
		if len(r.Changed) != 1 || len(r.Added)+len(r.Removed) != 0 || !strings.Contains(r.Examples(1)[0], "signature") {
			t.Fatal(r)
		}
	}
}
