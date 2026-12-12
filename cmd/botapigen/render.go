package main

import (
	"fmt"
	"go/format"
	"sort"
	"strings"
	"unicode"
)

func render(spec specification) ([]byte, error) {
	var builder strings.Builder
	builder.WriteString("package botapi\n\n")
	builder.WriteString("import (\n\"context\"\n\"encoding/json\"\n)\n\n")
	builder.WriteString("const GeneratedSchemaDigest = ")
	builder.WriteString(fmt.Sprintf("%q\n\n", spec.Digest))
	builder.WriteString("const GeneratedSchemaRevision = ")
	builder.WriteString(fmt.Sprintf("%q\n\n", spec.Revision))
	unions := unionSpecs(spec)
	unionNames := make(map[string]struct{}, len(unions))
	for _, value := range unions {
		unionNames[value.Name] = struct{}{}
	}
	objectNames := make(map[string]struct{}, len(spec.Types))
	for _, value := range spec.Types {
		objectNames[value.Name] = struct{}{}
	}
	for _, value := range spec.Types {
		if _, ok := unionNames[value.Name]; !ok {
			writeObjectType(&builder, value, unionNames, objectNames)
		}
	}
	for _, value := range unions {
		writeUnion(&builder, value, spec)
	}
	builder.WriteString("var generatedTypes = []TypeInfo{\n")
	for _, value := range spec.Types {
		writeTypeInfo(&builder, value)
	}
	builder.WriteString("}\n\nvar generatedMethods = []MethodInfo{\n")
	for _, value := range spec.Methods {
		writeMethodInfo(&builder, value)
	}
	builder.WriteString("}\n\n")
	builder.WriteString("type GeneratedClient struct { Client *Client }\n\n")
	builder.WriteString("func (x GeneratedClient) call(ctx context.Context, method string, params Params) (Result, error) {\n")
	builder.WriteString("if x.Client == nil { return Result{}, ErrConfig }; return x.Client.Call(ctx, method, params)\n}\n\n")
	for _, value := range spec.Types {
		name := goName(value.Name)
		builder.WriteString("type Generated")
		builder.WriteString(name)
		builder.WriteString(" struct { Object }\n")
		builder.WriteString("func DecodeGenerated")
		builder.WriteString(name)
		builder.WriteString("(value Object) Generated")
		builder.WriteString(name)
		builder.WriteString(" { return Generated")
		builder.WriteString(name)
		builder.WriteString("{Object: value.Clone()} }\n\n")
	}
	for _, value := range spec.Methods {
		writeMethod(&builder, value, unionNames)
	}
	return format.Source([]byte(builder.String()))
}

type unionSpec struct {
	Name     string
	Variants []string
}

func unionSpecs(spec specification) []unionSpec {
	result := make([]unionSpec, 0)
	for _, value := range spec.Types {
		if len(value.Variants) > 1 {
			result = append(result, unionSpec{Name: value.Name, Variants: append([]string(nil), value.Variants...)})
		}
	}
	synthetic := []unionSpec{
		{Name: "ReplyMarkup", Variants: []string{"ForceReply", "InlineKeyboardMarkup", "ReplyKeyboardMarkup", "ReplyKeyboardRemove"}},
		{Name: "InputMedia", Variants: []string{"InputMediaAnimation", "InputMediaAudio", "InputMediaDocument", "InputMediaPhoto", "InputMediaVideo", "InputMediaVoiceNote"}},
	}
	for _, value := range synthetic {
		known := false
		for _, existing := range result {
			if existing.Name == value.Name {
				known = true
				break
			}
		}
		if !known {
			result = append(result, value)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}

func writeUnion(builder *strings.Builder, union unionSpec, spec specification) {
	name := goName(union.Name)
	marker := strings.ToLower(name[:1]) + name[1:]
	builder.WriteString("type ")
	builder.WriteString(name)
	builder.WriteString(" interface { ")
	builder.WriteString(marker)
	builder.WriteString("() }\n")
	builder.WriteString("type Unknown")
	builder.WriteString(name)
	builder.WriteString(" struct { Object Object }\n")
	builder.WriteString("func (Unknown")
	builder.WriteString(name)
	builder.WriteString(") ")
	builder.WriteString(marker)
	builder.WriteString("() {}\n")
	for _, variant := range union.Variants {
		builder.WriteString("func (")
		builder.WriteString(goName(variant))
		builder.WriteString(") ")
		builder.WriteString(marker)
		builder.WriteString("() {}\n")
	}
	builder.WriteString("func Decode")
	builder.WriteString(name)
	builder.WriteString("(value Object) ")
	builder.WriteString(name)
	builder.WriteString(" {\n")
	for _, variant := range union.Variants {
		key, tag := unionDiscriminator(variant, spec)
		if key == "" {
			continue
		}
		if tag != "" {
			builder.WriteString("if valueType, ok := value.String(\"type\"); ok && valueType == ")
			builder.WriteString(fmt.Sprintf("%q", tag))
			builder.WriteString(" { return decode")
			builder.WriteString(name)
			builder.WriteString(goName(variant))
			builder.WriteString("(value) }\n")
		} else {
			builder.WriteString("if _, ok := value[")
			builder.WriteString(fmt.Sprintf("%q", key))
			builder.WriteString("]; ok { return decode")
			builder.WriteString(name)
			builder.WriteString(goName(variant))
			builder.WriteString("(value) }\n")
		}
	}
	builder.WriteString("return Unknown")
	builder.WriteString(name)
	builder.WriteString("{Object: value.Clone()}\n}\n")
	for _, variant := range union.Variants {
		builder.WriteString("func decode")
		builder.WriteString(name)
		builder.WriteString(goName(variant))
		builder.WriteString("(value Object) ")
		builder.WriteString(name)
		builder.WriteString(" { raw, err := json.Marshal(value); if err != nil { return Unknown")
		builder.WriteString(name)
		builder.WriteString("{Object: value.Clone()} }; var result ")
		builder.WriteString(goName(variant))
		builder.WriteString("; if json.Unmarshal(raw, &result) != nil { return Unknown")
		builder.WriteString(name)
		builder.WriteString("{Object: value.Clone()} }; return result }\n")
	}
	builder.WriteString("\n")
}

func unionDiscriminator(name string, spec specification) (string, string) {
	for _, value := range spec.Types {
		if value.Name != name {
			continue
		}
		for _, field := range value.Fields {
			if field.Name == "type" && field.Variant != "" {
				return "type", field.Variant
			}
		}
		for _, field := range value.Fields {
			if !field.Optional && field.Name != "type" {
				return field.Name, ""
			}
		}
	}
	return "", ""
}

func writeObjectType(builder *strings.Builder, value typeSpec, unions map[string]struct{}, objects map[string]struct{}) {
	name := goName(value.Name)
	builder.WriteString("type ")
	builder.WriteString(name)
	builder.WriteString(" struct {\n")
	for _, field := range value.Fields {
		builder.WriteString(goFieldName(field.Name))
		builder.WriteByte(' ')
		builder.WriteString(objectFieldType(field, unions, objects))
		builder.WriteString(" `json:")
		builder.WriteString(fmt.Sprintf("%q", jsonTag(field)))
		builder.WriteString("`\n")
	}
	builder.WriteString("}\n\n")
}

func writeTypeInfo(builder *strings.Builder, value typeSpec) {
	builder.WriteString("{Name: ")
	builder.WriteString(fmt.Sprintf("%q", value.Name))
	builder.WriteString(", Fields: []FieldInfo{")
	for _, field := range value.Fields {
		builder.WriteString("{Name: ")
		builder.WriteString(fmt.Sprintf("%q", field.Name))
		builder.WriteString(", Type: ")
		builder.WriteString(fmt.Sprintf("%q", field.Type))
		builder.WriteString(fmt.Sprintf(", Optional: %t},", field.Optional))
	}
	builder.WriteString("}, Variants: []string{")
	for _, variant := range value.Variants {
		builder.WriteString(fmt.Sprintf("%q,", variant))
	}
	builder.WriteString("}},\n")
}

func writeMethodInfo(builder *strings.Builder, value methodSpec) {
	builder.WriteString("{Name: ")
	builder.WriteString(fmt.Sprintf("%q", value.Name))
	builder.WriteString(", Parameters: []FieldInfo{")
	for _, field := range value.Parameters {
		builder.WriteString("{Name: ")
		builder.WriteString(fmt.Sprintf("%q", field.Name))
		builder.WriteString(", Type: ")
		builder.WriteString(fmt.Sprintf("%q", field.Type))
		builder.WriteString(fmt.Sprintf(", Optional: %t},", field.Optional))
	}
	builder.WriteString("}},\n")
}

func writeMethod(builder *strings.Builder, value methodSpec, unions map[string]struct{}) {
	name := goName(value.Name)
	builder.WriteString("type ")
	builder.WriteString(name)
	builder.WriteString("Params struct {\n")
	for _, field := range value.Parameters {
		builder.WriteString(goFieldName(field.Name))
		builder.WriteByte(' ')
		builder.WriteString(requestFieldType(field, unions))
		builder.WriteString(" `json:")
		builder.WriteString(fmt.Sprintf("%q", jsonTag(field)))
		builder.WriteString("`\n")
	}
	builder.WriteString("}\n")
	builder.WriteString("func (x ")
	builder.WriteString(name)
	builder.WriteString("Params) Params() Params {\nresult := Params{}\n")
	for _, field := range value.Parameters {
		fieldName := goFieldName(field.Name)
		if field.Optional {
			if requestBaseType(field.Type, unions) == "any" || isUnionType(field.Type, unions) {
				builder.WriteString("if x.")
				builder.WriteString(fieldName)
				builder.WriteString(" != nil { result[")
				builder.WriteString(fmt.Sprintf("%q", field.Name))
				builder.WriteString("] = x.")
				builder.WriteString(fieldName)
				builder.WriteString(" }\n")
			} else {
				builder.WriteString("if x.")
				builder.WriteString(fieldName)
				builder.WriteString(" != nil { result[")
				builder.WriteString(fmt.Sprintf("%q", field.Name))
				builder.WriteString("] = *x.")
				builder.WriteString(fieldName)
				builder.WriteString(" }\n")
			}
		} else {
			builder.WriteString("result[")
			builder.WriteString(fmt.Sprintf("%q", field.Name))
			builder.WriteString("] = x.")
			builder.WriteString(fieldName)
			builder.WriteByte('\n')
		}
	}
	builder.WriteString("return result\n}\n")
	builder.WriteString("func (x GeneratedClient) ")
	builder.WriteString(name)
	builder.WriteString("(ctx context.Context, params ")
	builder.WriteString(name)
	builder.WriteString("Params) (Result, error) { return x.call(ctx, ")
	builder.WriteString(fmt.Sprintf("%q", value.Name))
	builder.WriteString(", params.Params()) }\n\n")
}

func objectFieldType(field fieldSpec, unions map[string]struct{}, objects map[string]struct{}) string {
	base := objectBaseType(field.Type, unions, objects)
	if field.Optional && !isUnionType(field.Type, unions) && base != "any" && base != "json.RawMessage" {
		return "*" + base
	}
	return base
}

func requestFieldType(field fieldSpec, unions map[string]struct{}) string {
	base := requestBaseType(field.Type, unions)
	if field.Optional && base != "any" && !isUnionType(field.Type, unions) {
		return "*" + base
	}
	return base
}

func isUnionType(value string, unions map[string]struct{}) bool {
	return unionName(value, unions) != ""
}

func unionName(value string, unions map[string]struct{}) string {
	prefix := ""
	if strings.HasPrefix(value, "Array of ") {
		prefix = "[]"
		value = strings.TrimPrefix(value, "Array of ")
	}
	if _, ok := unions[value]; ok {
		return prefix + goName(value)
	}
	if strings.Contains(value, "InlineKeyboardMarkup") && strings.Contains(value, "ReplyKeyboardMarkup") && strings.Contains(value, "ReplyKeyboardRemove") && strings.Contains(value, "ForceReply") {
		return prefix + "ReplyMarkup"
	}
	if strings.Contains(value, "InputMediaAudio") && strings.Contains(value, "InputMediaDocument") && strings.Contains(value, "InputMediaPhoto") && strings.Contains(value, "InputMediaVideo") {
		return prefix + "InputMedia"
	}
	return ""
}

func objectBaseType(value string, unions map[string]struct{}, objects map[string]struct{}) string {
	if union := unionName(value, unions); union != "" {
		return union
	}
	if strings.HasPrefix(value, "Array of ") {
		return "[]" + objectBaseType(strings.TrimPrefix(value, "Array of "), unions, objects)
	}
	switch value {
	case "String":
		return "string"
	case "Integer":
		return "int64"
	case "Float":
		return "float64"
	case "Boolean", "True":
		return "bool"
	default:
		if _, ok := objects[value]; ok {
			return goName(value)
		}
		return "json.RawMessage"
	}
}

func requestBaseType(value string, unions map[string]struct{}) string {
	if union := unionName(value, unions); union != "" {
		return union
	}
	if strings.HasPrefix(value, "Array of ") {
		item := requestBaseType(strings.TrimPrefix(value, "Array of "), unions)
		if item == "any" {
			return "[]any"
		}
		return "[]" + item
	}
	switch value {
	case "String":
		return "string"
	case "Integer":
		return "int64"
	case "Float":
		return "float64"
	case "Boolean", "True":
		return "bool"
	case "InputFile":
		return "Upload"
	default:
		return "any"
	}
}

func jsonTag(field fieldSpec) string {
	if field.Optional {
		return field.Name + ",omitempty"
	}
	return field.Name
}

func goFieldName(value string) string {
	parts := strings.FieldsFunc(value, func(letter rune) bool { return letter == '_' || letter == '.' })
	for index := range parts {
		parts[index] = goName(parts[index])
		switch parts[index] {
		case "Id":
			parts[index] = "ID"
		case "Url":
			parts[index] = "URL"
		case "Api":
			parts[index] = "API"
		case "Http":
			parts[index] = "HTTP"
		case "Tls":
			parts[index] = "TLS"
		}
	}
	return strings.Join(parts, "")
}

func goName(value string) string {
	if value == "" {
		return ""
	}
	letters := []rune(value)
	letters[0] = unicode.ToUpper(letters[0])
	return string(letters)
}
