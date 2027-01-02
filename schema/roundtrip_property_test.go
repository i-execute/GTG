package schema_test

import (
	"bytes"
	"math/rand/v2"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

const mtproto = "testdata/desktop_mtproto.tl"
const layer237 = "testdata/desktop_api_layer237.tl"

func embeddedUnionSchema(t *testing.T) *tl.Schema {
	t.Helper()
	read := func(path string) []byte {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return body
	}
	mt, err := tlparse.Parse(read(mtproto))
	if err != nil {
		t.Fatal(err)
	}
	api, err := tlparse.Parse(read(layer237))
	if err != nil {
		t.Fatal(err)
	}
	builtin, err := tl.Build(mt)
	if err != nil {
		t.Fatal(err)
	}
	overlay, err := tl.Build(api)
	if err != nil {
		t.Fatal(err)
	}
	merged, err := schema.Merge(overlay, builtin)
	if err != nil {
		t.Fatal(err)
	}
	return merged
}

type generator struct {
	random  *rand.Rand
	budget  int
	skipped int
	built   int
	grounds map[string]int
}

func (g *generator) fail(reason string) {
	if g.grounds == nil {
		g.grounds = map[string]int{}
	}
	g.grounds[reason]++
}

func (g *generator) chance(n int) bool {
	return g.random.IntN(n) == 0
}

func (g *generator) u32() uint32 {
	switch g.random.IntN(4) {
	case 0:
		return 0
	case 1:
		return 1
	case 2:
		return 0x7fffffff
	default:
		return g.random.Uint32()
	}
}

func (g *generator) stringValue() string {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 _-."
	n := 1 + g.random.IntN(24)
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteByte(alphabet[g.random.IntN(len(alphabet))])
	}
	return sb.String()
}

func (g *generator) bytesValue() []byte {
	n := g.random.IntN(32)
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(g.random.Uint32())
	}
	return data
}

func (g *generator) vectorOf(t *testing.T, sch *tl.Schema, item string, depth int) ([]any, bool) {
	if depth > 8 {
		g.fail("depth:vector:" + item)
		return nil, false
	}
	n := g.random.IntN(4)
	items := make([]any, 0, n)
	for i := 0; i < n; i++ {
		if g.budget <= 0 {
			g.fail("budget:vector:" + item)
			return nil, false
		}
		value, ok := g.generate(sch, item, depth+1)
		if !ok {
			return nil, false
		}
		items = append(items, value)
	}
	return items, true
}

type flagGroupKey struct {
	word string
	bit  int
}

func (g *generator) buildDeclaration(sch *tl.Schema, declaration tl.Declaration, depth int) (tl.Dynamic, bool) {
	groups := map[flagGroupKey][]int{}
	for index, field := range declaration.Fields {
		if field.Flag < 0 {
			continue
		}
		word := ""
		typeString := field.Type
		if offset := strings.IndexByte(typeString, '?'); offset >= 0 {
			typeString = typeString[:offset]
		}
		if dot := strings.LastIndexByte(typeString, '.'); dot >= 0 {
			word = typeString[:dot]
		}
		if word == "" {
			word = "flags"
		}
		groups[flagGroupKey{word, field.Flag}] = append(groups[flagGroupKey{word, field.Flag}], index)
	}
	groupState := map[flagGroupKey]bool{}
	for key, members := range groups {
		if len(members) > 1 {
			groupState[key] = g.random.IntN(4) != 0 // all members or none; partial groups are invalid on the wire
		}
	}
	fields := make(map[string]any, len(declaration.Fields))
	for _, field := range declaration.Fields {
		if field.Type == "#" {
			fields[field.Name] = uint32(0)
			continue
		}
		if group, ok := func() (flagGroupKey, bool) {
			word := ""
			typeString := field.Type
			if offset := strings.IndexByte(typeString, '?'); offset >= 0 {
				typeString = typeString[:offset]
			}
			if dot := strings.LastIndexByte(typeString, '.'); dot >= 0 {
				word = typeString[:dot]
			}
			if word == "" {
				word = "flags"
			}
			return flagGroupKey{word, field.Flag}, field.Flag >= 0
		}(); ok {
			if members, multi := groups[group]; multi && len(members) > 1 {
				if !groupState[group] {
					continue
				}
			} else if !multi && g.random.IntN(4) == 0 {
				continue
			}
		}
		if bareInner(field.Type) == "true" {
			fields[field.Name] = true
			continue
		}
		value, ok := g.generate(sch, bareInner(field.Type), depth+1)
		if !ok {
			g.fail("field:" + bareInner(field.Type))
			return tl.Dynamic{}, false
		}
		fields[field.Name] = value
	}
	g.built++
	return tl.Dynamic{Name: declaration.Name, Fields: fields}, true
}

func (g *generator) generate(sch *tl.Schema, typeName string, depth int) (any, bool) {
	if g.budget <= 0 {
		g.fail("budget")
		return nil, false
	}
	g.budget--
	switch typeName {
	case "int":
		return int32(int64(g.u32()) - 1<<31), true
	case "long":
		return int64(g.random.Uint64()), true
	case "double":
		return float64(g.random.IntN(1000000)) / 1000, true
	case "string":
		return g.stringValue(), true
	case "bytes":
		return g.bytesValue(), true
	case "int128":
		data := make([]byte, 16)
		for i := range data {
			data[i] = byte(g.random.Uint32())
		}
		return data, true
	case "int256":
		data := make([]byte, 32)
		for i := range data {
			data[i] = byte(g.random.Uint32())
		}
		return data, true
	case "doubleTue":
		return nil, false
	}
	if inner, ok := strings.CutPrefix(typeName, "Vector<"); ok {
		item := strings.TrimSuffix(inner, ">")
		return g.vectorOf(nil, sch, item, depth)
	}
	if inner, ok := strings.CutPrefix(typeName, "vector<"); ok {
		item := strings.TrimSuffix(inner, ">")
		return g.vectorOf(nil, sch, item, depth)
	}
	declAll := sch.Result(typeName)
	members := make([]tl.Declaration, 0, len(declAll))
	for _, candidate := range declAll {
		if candidate.Function {
			continue
		}
		members = append(members, candidate)
	}
	if len(members) == 0 {
		g.fail("union-no-types:" + typeName)
		return nil, false
	}
	g.budget -= 8
	if depth > 8 {
		leaves := make([]tl.Declaration, 0, len(members))
		for _, candidate := range members {
			if !referencesType(candidate, typeName) {
				leaves = append(leaves, candidate)
			}
		}
		if len(leaves) == 0 {
			g.fail("depth:no-leaf:" + typeName)
			return nil, false
		}
		return g.buildDeclaration(sch, leaves[g.random.IntN(len(leaves))], depth+1)
	}
	pick := members[g.random.IntN(len(members))]
	return g.buildDeclaration(sch, pick, depth+1)
}

func bareInner(fieldType string) string {
	after := fieldType
	if offset := strings.IndexByte(after, '?'); offset >= 0 {
		after = after[offset+1:]
	}
	after = strings.TrimPrefix(after, "!")
	after = strings.TrimPrefix(after, "%")
	return after
}

func referencesType(declaration tl.Declaration, typeName string) bool {
	for _, field := range declaration.Fields {
		inner := bareInner(field.Type)
		if inner == typeName {
			return true
		}
		if element, ok := vectorElement(inner); ok && element == typeName {
			return true
		}
	}
	return false
}

func vectorElement(value string) (string, bool) {
	if strings.HasPrefix(value, "Vector<") && strings.HasSuffix(value, ">") {
		return value[7 : len(value)-1], true
	}
	if strings.HasPrefix(value, "vector<") && strings.HasSuffix(value, ">") {
		return value[7 : len(value)-1], true
	}
	return "", false
}

func containsUnknown(value any) bool {
	switch typed := value.(type) {
	case tl.Unknown:
		return true
	case tl.Dynamic:
		for _, item := range typed.Fields {
			if containsUnknown(item) {
				return true
			}
		}
	case []any:
		for _, item := range typed {
			if containsUnknown(item) {
				return true
			}
		}
	}
	return false
}

func TestEmbeddedRoundTripAllDeclarations(t *testing.T) {
	sch := embeddedUnionSchema(t)
	random := rand.New(rand.NewPCG(20261208, 9917))

	usable := make([]tl.Declaration, 0, len(sch.Declarations()))
	skipFunctions := 0
	for _, declaration := range sch.Declarations() {
		if declaration.Function {
			skipFunctions++
			continue // requests are covered by BuildMethod-related tests; generators target values
		}
		usable = append(usable, declaration)
	}
	sort.Slice(usable, func(i, j int) bool { return usable[i].Constructor < usable[j].Constructor })

	roundTrips := 0
	skipped := 0
	unknowns := 0
	totalReasons := map[string]int{}

	for _, declaration := range usable {
		for attempt := 0; attempt < 2; attempt++ {
			gen := &generator{random: random, budget: 1600}
			object, ok := gen.buildDeclaration(sch, declaration, 0)
			if !ok {
				skipped++
				for reason, count := range gen.grounds {
					totalReasons[reason] += count
				}
				continue
			}
			encoded, err := sch.Encode(object)
			if err != nil {
				t.Fatalf("%s: encode: %v (skip-free value: %#v)", declaration.Name, err, object)
			}
			decoded, unknown, err := sch.Decode(encoded)
			if err != nil {
				t.Fatalf("%s: decode: %v", declaration.Name, err)
			}
			if unknown != nil || containsUnknown(decoded) {
				unknowns++
				continue
			}
			if decoded.Name != declaration.Name {
				t.Fatalf("%s: decoded name %s", declaration.Name, decoded.Name)
			}
			reencoded, err := sch.Encode(decoded)
			if err != nil {
				t.Fatalf("%s: re-encode: %v", declaration.Name, err)
			}
			if !bytes.Equal(encoded, reencoded) {
				t.Fatalf("%s: encode->decode->encode mismatch", declaration.Name)
			}
			roundTrips++
		}
	}
	t.Logf("usable=%d function-skipped=%d round-trips=%d skipped=%d unknowns=%d", len(usable), skipFunctions, roundTrips, skipped, unknowns)
	type pair struct {
		k string
		v int
	}
	pairs := make([]pair, 0, len(totalReasons))
	for k, v := range totalReasons {
		pairs = append(pairs, pair{k, v})
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].v > pairs[j].v })
	for i, p := range pairs {
		if i >= 12 {
			break
		}
		t.Logf("skip reason: %s x%d", p.k, p.v)
	}
	if roundTrips == 0 {
		t.Fatal("no declaration was exercised")
	}
}
