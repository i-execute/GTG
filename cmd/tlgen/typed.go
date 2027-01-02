package main

import (
	"bytes"
	"fmt"
	"github.com/i-execute/GTG/internal/mask"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/i-execute/GTG/tl"
)

type typedGroup struct {
	Name         string
	Declarations []tl.Declaration
}

func generateTypedPackages(declarations []tl.Declaration, destination string) error {
	if destination == "" {
		return nil
	}
	groups := typedGroups(declarations)
	if err := os.RemoveAll(destination); err != nil {
		return err
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	for _, group := range groups {
		data, err := renderTypedGroup(group)
		if err != nil {
			return err
		}
		formatted, err := format.Source(data)
		if err != nil {
			return err
		}
		directory := filepath.Join(destination, group.Name)
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(directory, "types_generated.go"), formatted, 0o644); err != nil {
			return err
		}
	}
	root, err := renderTypedRoot(groups)
	if err != nil {
		return err
	}
	formatted, err := format.Source(root)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(destination, "registry_generated.go"), formatted, 0o644)
}

func typedGroups(declarations []tl.Declaration) []typedGroup {
	hot := make(map[int]struct{})
	for index, declaration := range declarations {
		if isHotDeclaration(declaration) {
			hot[index] = struct{}{}
		}
	}
	grouped := make(map[string][]tl.Declaration)
	base := make([]tl.Declaration, 0)
	for index, declaration := range declarations {
		if _, ok := hot[index]; ok {
			grouped["hot"] = append(grouped["hot"], declaration)
			continue
		}
		name := typedNamespace(declaration.Name)
		if name == "base" {
			base = append(base, declaration)
			continue
		}
		grouped[name] = append(grouped[name], declaration)
	}
	for index := 0; index < len(base); index += 160 {
		end := index + 160
		if end > len(base) {
			end = len(base)
		}
		grouped[fmt.Sprintf("base%02d", index/160)] = append([]tl.Declaration(nil), base[index:end]...)
	}
	var result []typedGroup
	for name, values := range grouped {
		sort.Slice(values, func(left, right int) bool {
			if values[left].Name != values[right].Name {
				return values[left].Name < values[right].Name
			}
			return values[left].Constructor < values[right].Constructor
		})
		for index := 0; index < len(values); index += 220 {
			end := index + 220
			if end > len(values) {
				end = len(values)
			}
			groupName := name
			if len(values) > 220 {
				groupName = fmt.Sprintf("%s%02d", name, index/220)
			}
			result = append(result, typedGroup{Name: groupName, Declarations: append([]tl.Declaration(nil), values[index:end]...)})
		}
	}
	sort.Slice(result, func(left, right int) bool { return result[left].Name < result[right].Name })
	return result
}

func isHotDeclaration(declaration tl.Declaration) bool {
	switch declaration.Name {
	case "message", "messageService", "updates", "updatesCombined", "updatesTooLong", mask.UpdatesDifference.String(), mask.UpdatesDifferenceSlice.String(), mask.UpdatesDifferenceEmpty.String(), mask.UpdatesDifferenceTooLong.String(), mask.MessagesMessages.String(), mask.MessagesMessagesSlice.String(), mask.MessagesChannelMessages.String(), mask.MessagesGetHistory.String():
		return true
	}
	return false
}

func typedNamespace(name string) string {
	index := strings.IndexByte(name, '.')
	if index < 0 {
		return "base"
	}
	value := generatedIdentifier(name[:index])
	if value == "" {
		return "base"
	}
	return strings.ToLower(value)
}

func typedNamedType(value string) string {
	value = typedBare(value)
	if element, ok := typedVector(value); ok {
		value = element
	}
	switch value {
	case "#", "int", "long", "double", "string", "bytes", "int128", "int256", "true", "X", "Object", "Type":
		return ""
	}
	return value
}

func renderTypedRoot(groups []typedGroup) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("package typed\n\n")
	out.WriteString("import (\n")
	out.WriteString("\t\"github.com/i-execute/GTG/tl\"\n")
	out.WriteString("\tcore \"github.com/i-execute/GTG/telegram/tltyped\"\n")
	for _, group := range groups {
		out.WriteString("\t")
		out.WriteString(group.Name)
		out.WriteString(" \"github.com/i-execute/GTG/telegram/typed/")
		out.WriteString(group.Name)
		out.WriteString("\"\n")
	}
	out.WriteString(")\n\n")
	out.WriteString("type Value = core.Value\n")
	out.WriteString("type Unknown = core.Unknown\n")
	out.WriteString("type Limits = core.Limits\n")
	out.WriteString("type Registry = core.Registry\n\n")
	out.WriteString("func DefaultLimits() Limits { return core.DefaultLimits() }\n\n")
	out.WriteString("func NewRegistry(limits Limits) (*Registry, error) {\n")
	out.WriteString("result, err := core.NewRegistry(limits)\nif err != nil { return nil, err }\n")
	for _, group := range groups {
		out.WriteString("if err := ")
		out.WriteString(group.Name)
		out.WriteString(".Register(result); err != nil { return nil, err }\n")
	}
	out.WriteString("return result, nil\n}\n\n")
	out.WriteString("func EncodeDynamicCall(schema *tl.Schema, name string, fields map[string]any) ([]byte, error) { return schema.Encode(tl.Dynamic{Name:name, Fields:fields}) }\n\n")
	out.WriteString("func DecodeDynamicCall(schema *tl.Schema, data []byte, borrowed bool) (tl.Dynamic, *tl.Unknown, error) { if borrowed { return schema.DecodeZeroCopy(data) }; return schema.Decode(data) }\n")
	return out.Bytes(), nil
}

func renderTypedGroup(group typedGroup) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("package ")
	out.WriteString(group.Name)
	out.WriteString("\n\n")
	out.WriteString("import core \"github.com/i-execute/GTG/telegram/tltyped\"\n\n")
	results := make(map[string]struct{})
	for _, declaration := range group.Declarations {
		if declaration.Function {
			continue
		}
		results[declaration.Result] = struct{}{}
	}
	resultNames := make([]string, 0, len(results))
	for result := range results {
		resultNames = append(resultNames, result)
	}
	sort.Strings(resultNames)
	for _, result := range resultNames {
		name := "Boxed" + generatedIdentifier(result)
		out.WriteString("type ")
		out.WriteString(name)
		out.WriteString(" interface { core.Value; is")
		out.WriteString(name)
		out.WriteString("() }\n")
	}
	if len(resultNames) != 0 {
		out.WriteString("\n")
	}
	for _, declaration := range group.Declarations {
		name := generatedTypeName(declaration)
		out.WriteString("type ")
		out.WriteString(name)
		out.WriteString(" struct {\n")
		for index, field := range declaration.Fields {
			out.WriteString(generatedFieldName(field.Name, index))
			out.WriteByte(' ')
			out.WriteString(typedFieldType(field))
			out.WriteByte('\n')
		}
		out.WriteString("}\n")
		out.WriteString("func (*")
		out.WriteString(name)
		out.WriteString(") TLID() uint32 { return ")
		out.WriteString(fmt.Sprintf("0x%08x", declaration.Constructor))
		out.WriteString(" }\n")
		out.WriteString("func (*")
		out.WriteString(name)
		out.WriteString(") TLName() string { return ")
		out.WriteString(strconv.Quote(declaration.Name))
		out.WriteString(" }\n")
		if !declaration.Function {
			boxed := "Boxed" + generatedIdentifier(declaration.Result)
			out.WriteString("func (*")
			out.WriteString(name)
			out.WriteString(") is")
			out.WriteString(boxed)
			out.WriteString("() {}\n")
		}
		out.WriteString("func New")
		out.WriteString(name)
		out.WriteString("() *")
		out.WriteString(name)
		out.WriteString(" { return &")
		out.WriteString(name)
		out.WriteString("{} }\n\n")
	}
	out.WriteString("func Register(registry *core.Registry) error {\n")
	for _, declaration := range group.Declarations {
		name := generatedTypeName(declaration)
		out.WriteString("if err := registry.Register(core.Descriptor{Name:")
		out.WriteString(strconv.Quote(declaration.Name))
		out.WriteString(",Constructor:")
		out.WriteString(fmt.Sprintf("0x%08x", declaration.Constructor))
		out.WriteString(",Result:")
		out.WriteString(strconv.Quote(declaration.Result))
		out.WriteString(",Function:")
		out.WriteString(strconv.FormatBool(declaration.Function))
		out.WriteString(",Fields:[]core.Field{")
		for index, field := range declaration.Fields {
			out.WriteString("{Name:")
			out.WriteString(strconv.Quote(field.Name))
			out.WriteString(",Type:")
			out.WriteString(strconv.Quote(field.Type))
			out.WriteString(",Flag:")
			out.WriteString(strconv.Itoa(field.Flag))
			out.WriteString(",Index:")
			out.WriteString(strconv.Itoa(index))
			out.WriteString("},")
		}
		out.WriteString("}},func() core.Value { return &")
		out.WriteString(name)
		out.WriteString("{} }); err != nil { return err }\n")
	}
	out.WriteString("return nil\n}\n")
	return out.Bytes(), nil
}

func typedFieldType(field tl.Field) string {
	base := typedBaseType(field.Type)
	if field.Flag < 0 || typedBare(field.Type) == "true" || base == "core.Value" {
		return base
	}
	return "*" + base
}

func typedBaseType(value string) string {
	bare := typedBare(value)
	if element, ok := typedVector(bare); ok {
		return "[]" + typedBaseType(element)
	}
	switch bare {
	case "#":
		return "uint32"
	case "int":
		return "int32"
	case "long":
		return "int64"
	case "double":
		return "float64"
	case "string":
		return "core.String"
	case "bytes":
		return "core.Bytes"
	case "int128":
		return "core.Int128"
	case "int256":
		return "core.Int256"
	case "true":
		return "bool"
	default:
		return "core.Value"
	}
}

func typedBare(value string) string {
	if index := strings.IndexByte(value, '?'); index >= 0 {
		value = value[index+1:]
	}
	value = strings.TrimPrefix(value, "!")
	value = strings.TrimPrefix(value, "%")
	return value
}

func typedVector(value string) (string, bool) {
	if strings.HasPrefix(value, "Vector<") && strings.HasSuffix(value, ">") {
		return value[7 : len(value)-1], true
	}
	if strings.HasPrefix(value, "vector<") && strings.HasSuffix(value, ">") {
		return value[7 : len(value)-1], true
	}
	return "", false
}
