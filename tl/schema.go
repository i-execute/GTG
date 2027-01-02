package tl

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var ErrSchema = errors.New("gtg: invalid TL schema")
var ErrLimit = errors.New("gtg: TL decode limit exceeded")
var ErrMethod = errors.New("gtg: TL method rejected")

type Limits struct {
	MaxInput  int
	MaxBytes  int
	MaxVector int
	MaxDepth  int
}

func DefaultLimits() Limits {
	return Limits{MaxInput: 32 << 20, MaxBytes: 16 << 20, MaxVector: 1 << 20, MaxDepth: 64}
}

func (x Limits) normalized() (Limits, bool) {
	if x.MaxInput == 0 && x.MaxBytes == 0 && x.MaxVector == 0 && x.MaxDepth == 0 {
		return DefaultLimits(), true
	}
	if x.MaxInput < 4 || x.MaxBytes < 0 || x.MaxVector < 0 || x.MaxDepth < 1 || x.MaxBytes > x.MaxInput {
		return Limits{}, false
	}
	return x, true
}

type Field struct {
	Name string
	Type string
	Flag int
}

func (x *Schema) BuildMethod(name string, fields map[string]any) (Dynamic, error) {
	if x == nil {
		return Dynamic{}, ErrSchema
	}
	declaration, ok := x.declaration(name)
	if !ok || !declaration.Function {
		return Dynamic{}, fmt.Errorf("%w: %s is not a method", ErrMethod, name)
	}
	merged := make(map[string]any, len(fields)+1)
	for key, value := range fields {
		merged[key] = value
	}
	missing := make([]string, 0, 4)
	for _, field := range declaration.Fields {
		if field.Flag != -1 || field.Type == "#" {
			continue
		}
		if _, ok := merged[field.Name]; !ok {
			missing = append(missing, field.Name)
		}
	}
	if len(missing) > 0 {
		return Dynamic{}, fmt.Errorf("%w: %s missing %s", ErrMethod, name, strings.Join(missing, ","))
	}
	return Dynamic{Name: declaration.Name, Fields: merged}, nil
}

type Declaration struct {
	Name        string
	Constructor uint32
	Result      string
	Fields      []Field
	Function    bool
}

type Schema struct {
	byName        map[string]int
	byConstructor map[uint32]int
	byResult      map[string]int
	resultNext    []int
	declarations  []Declaration
}

// Len returns the number of registered declarations without materializing a copy.
func (s *Schema) Len() int {
	if s == nil {
		return 0
	}
	return len(s.declarations)
}

func (s *Schema) Names() []string {
	if s == nil {
		return nil
	}
	out := make([]string, 0, len(s.declarations))
	for _, d := range s.declarations {
		out = append(out, d.Name)
	}
	return out
}

func Build(input []Declaration) (*Schema, error) {
	if len(input) == 0 {
		return nil, ErrSchema
	}
	return buildOwned(cloneDeclarations(input))
}
func buildOwned(input []Declaration) (*Schema, error) {
	result := &Schema{byName: make(map[string]int, len(input)), byConstructor: make(map[uint32]int, len(input)), byResult: make(map[string]int, len(input)/3), resultNext: make([]int, len(input))}
	result.declarations = input
	var scratch fieldValidator
	for index, declaration := range result.declarations {
		if !scratch.valid(declaration) {
			return nil, fmt.Errorf("%w: invalid %s", ErrSchema, declaration.Name)
		}
		if _, exists := result.byName[declaration.Name]; exists {
			return nil, fmt.Errorf("%w: duplicate name %s", ErrSchema, declaration.Name)
		}
		if _, exists := result.byConstructor[declaration.Constructor]; exists {
			return nil, fmt.Errorf("%w: duplicate constructor %08x", ErrSchema, declaration.Constructor)
		}
		result.byName[declaration.Name] = index
		result.byConstructor[declaration.Constructor] = index
		result.resultNext[index] = result.byResult[declaration.Result]
		result.byResult[declaration.Result] = index + 1
	}
	return result, nil
}

func (x *Schema) declaration(name string) (Declaration, bool) {
	if x == nil {
		return Declaration{}, false
	}
	index, ok := x.byName[name]
	if !ok {
		return Declaration{}, false
	}
	return x.declarations[index], true
}

func (x *Schema) constructor(value uint32) (Declaration, bool) {
	if x == nil {
		return Declaration{}, false
	}
	index, ok := x.byConstructor[value]
	if !ok {
		return Declaration{}, false
	}
	return x.declarations[index], true
}

func (x *Schema) Declaration(name string) (Declaration, bool) {
	d, ok := x.declaration(name)
	d.Fields = slices.Clone(d.Fields)
	return d, ok
}

// SameDeclaration compares the complete declaration, not just its ID, without
// exposing the immutable field arrays to either caller.
func (x *Schema) SameDeclaration(name string, other *Schema) bool {
	a, oka := x.declaration(name)
	b, okb := other.declaration(name)
	return oka && okb && a.Constructor == b.Constructor && a.Function == b.Function && a.Result == b.Result && slices.Equal(a.Fields, b.Fields)
}

func (x *Schema) Constructor(value uint32) (Declaration, bool) {
	d, ok := x.constructor(value)
	d.Fields = slices.Clone(d.Fields)
	return d, ok
}

// Header returns declaration metadata without materializing fields.
func (x *Schema) Header(name string) (Declaration, bool) {
	d, ok := x.declaration(name)
	d.Fields = nil
	return d, ok
}

func (x *Schema) Result(name string) []Declaration {
	if x == nil {
		return nil
	}
	first := x.byResult[name]
	if first == 0 {
		return nil
	}
	n := 0
	for i := first; i != 0; i = x.resultNext[i-1] {
		n++
	}
	out := make([]Declaration, 0, n)
	for i := first; i != 0; i = x.resultNext[i-1] {
		out = append(out, x.declarations[i-1])
	}
	slices.SortFunc(out, func(a, b Declaration) int { return cmp.Compare(a.Name, b.Name) })
	return detachFields(out)
}

func (x *Schema) Declarations() []Declaration {
	if x == nil {
		return nil
	}
	return cloneDeclarations(x.declarations)
}

func cloneDeclarations(in []Declaration) []Declaration {
	return detachFields(slices.Clone(in))
}

func detachFields(out []Declaration) []Declaration {
	n := 0
	for i := range out {
		n += len(out[i].Fields)
	}
	slab := make([]Field, n)
	for i := range out {
		size := len(out[i].Fields)
		if size == 0 {
			out[i].Fields = nil
			continue
		}
		dst := slab[:size:size]
		copy(dst, out[i].Fields)
		out[i].Fields = dst
		slab = slab[size:]
	}
	return out
}

func validName(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= ' ' {
			switch s[i] {
			case ' ', '\t', '\r', '\n':
				return false
			}
		}
	}
	return true
}

func validType(s string) bool {
	if len(s) == 0 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] == '\r' || s[i] == '\n' {
			return false
		}
	}
	return true
}

type fieldValidator struct {
	seen     map[string]string
	capacity int
}

func (scratch *fieldValidator) valid(value Declaration) bool {
	if !validName(value.Name) || !validType(value.Result) {
		return false
	}
	var seen map[string]string
	if len(value.Fields) > 8 {
		n := len(value.Fields)
		if scratch.seen == nil || n > scratch.capacity*2 || scratch.capacity/8 > n {
			scratch.seen = make(map[string]string, n)
			scratch.capacity = n
		} else {
			clear(scratch.seen)
		}
		seen = scratch.seen
	}
	lookup := func(name string, prior int) (string, bool) {
		if seen != nil {
			v, ok := seen[name]
			return v, ok
		}
		for _, prev := range value.Fields[:prior] {
			if prev.Name == name {
				return prev.Type, true
			}
		}
		return "", false
	}
	for ord, field := range value.Fields {
		if !validName(field.Name) || !validType(field.Type) || field.Flag < -1 || field.Flag > 31 {
			return false
		}
		if field.Type == "#" && field.Flag != -1 {
			return false
		}
		if _, dup := lookup(field.Name, ord); dup {
			return false
		}
		question := strings.IndexByte(field.Type, '?')
		if field.Flag >= 0 {
			if question <= 0 {
				return false
			}
			prefix := field.Type[:question]
			dot := strings.LastIndexByte(prefix, '.')
			if dot <= 0 || question+1 == len(field.Type) {
				return false
			}
			if flagword, _ := lookup(prefix[:dot], ord); flagword != "#" {
				return false
			}
			bit, err := strconv.Atoi(prefix[dot+1:])
			if err != nil || bit != field.Flag {
				return false
			}
		} else if question >= 0 {
			return false
		}
		if seen != nil {
			seen[field.Name] = field.Type
		}
	}
	return true
}
