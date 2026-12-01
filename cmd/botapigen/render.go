package main

import (
	"fmt"
	"go/format"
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
	for _, value := range spec.Types {
		writeObjectType(&builder, value)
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
		writeMethod(&builder, value)
	}
	return format.Source([]byte(builder.String()))
}

func writeObjectType(builder *strings.Builder, value typeSpec) {
	name := goName(value.Name)
	builder.WriteString("type ")
	builder.WriteString(name)
	builder.WriteString(" struct {\n")
	for _, field := range value.Fields {
		builder.WriteString(goFieldName(field.Name))
		builder.WriteByte(' ')
		builder.WriteString(objectFieldType(field))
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

func writeMethod(builder *strings.Builder, value methodSpec) {
	name := goName(value.Name)
	builder.WriteString("type ")
	builder.WriteString(name)
	builder.WriteString("Params struct {\n")
	for _, field := range value.Parameters {
		builder.WriteString(goFieldName(field.Name))
		builder.WriteByte(' ')
		builder.WriteString(requestFieldType(field))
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
			if requestBaseType(field.Type) == "any" {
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

func objectFieldType(field fieldSpec) string {
	base := objectBaseType(field.Type)
	if field.Optional {
		return "*" + base
	}
	return base
}

func requestFieldType(field fieldSpec) string {
	base := requestBaseType(field.Type)
	if field.Optional && base != "any" {
		return "*" + base
	}
	return base
}

func objectBaseType(value string) string {
	if strings.HasPrefix(value, "Array of ") {
		return "[]" + objectBaseType(strings.TrimPrefix(value, "Array of "))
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
		return "json.RawMessage"
	}
}

func requestBaseType(value string) string {
	if strings.HasPrefix(value, "Array of ") {
		item := requestBaseType(strings.TrimPrefix(value, "Array of "))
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
