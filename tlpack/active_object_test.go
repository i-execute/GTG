package tlpack

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestEncodeForActiveRegistryChecksNestedAndEquivalentPlans(t *testing.T) {
	const spec = `member#812a2011 id:int = Member;
---functions---
test.batch#812a2012 items:Vector<Member> = long;
test.bare#812a2013 item:%member = long;
test.wrap#812a2014 {X:Type} query:!X = X;`
	old := compileText(t, spec)
	equivalent := compileText(t, spec)
	active := compileText(t, strings.Replace(spec, "id:int", "id:long", 1))
	member, err := old.BuildAny("member", map[string]any{"id": 11})
	if err != nil {
		t.Fatal(err)
	}
	build := func(reg *Registry, name string, vals map[string]Value) *Object {
		t.Helper()
		obj, e := reg.Build(name, vals)
		if e != nil {
			t.Fatal(e)
		}
		return obj
	}
	batch := build(old, "test.batch", map[string]Value{"items": VList([]Value{VObject(member)})})
	bare := build(old, "test.bare", map[string]Value{"item": VObject(member)})
	query := build(old, "test.wrap", map[string]Value{"query": VObject(batch)})
	for _, q := range []*Object{member, batch, bare, query} {
		want, e := Encode(q)
		if e != nil {
			t.Fatal(e)
		}
		for _, reg := range []*Registry{old, equivalent} {
			prefix := []byte{9, 8, 7}
			got, e := reg.EncodeTo(prefix, q)
			if e != nil || !bytes.Equal(got, append(prefix, want...)) || reg.ValidateObject(q) != nil {
				t.Fatalf("compatible plan: %v", e)
			}
		}
		buf := make([]byte, 3, 200)
		copy(buf, []byte{9, 8, 7})
		_, e = active.EncodeTo(buf, q)
		if !errors.Is(e, ErrSchema) || !errors.Is(active.ValidateObject(q), ErrSchema) || !bytes.Equal(buf, []byte{9, 8, 7}) || !bytes.Equal(buf[3:cap(buf)], make([]byte, cap(buf)-3)) {
			t.Fatal("obsolete nested plan emitted", q.Plan().Name, e)
		}
	}
	if _, _, e := active.EncodeAnyTo(nil, "test.batch", map[string]any{"items": []any{member}}); !errors.Is(e, ErrSchema) {
		t.Fatalf("foreign plan via map: %v", e)
	}
}
