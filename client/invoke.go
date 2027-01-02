package client

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/i-execute/GTG/tl"
)

var ErrParam = errors.New("gtg: invalid method parameter")

type Params map[string]any

type Result struct {
	value tl.Dynamic
}

func (x *Result) Name() string {
	if x == nil {
		return ""
	}
	return x.value.Name
}

func (x *Result) Value() tl.Dynamic {
	if x == nil {
		return tl.Dynamic{}
	}
	return x.value
}

func (x *Result) Get(path string) any {
	if x == nil || path == "" {
		return nil
	}
	var current any = x.value.Fields
	for _, segment := range strings.Split(path, ".") {
		switch value := current.(type) {
		case tl.Dynamic:
			next, ok := value.Fields[segment]
			if !ok {
				return nil
			}
			current = next
		case map[string]any:
			next, ok := value[segment]
			if !ok {
				return nil
			}
			current = next
		case []any:
			index, err := strconv.ParseUint(segment, 10, strconv.IntSize)
			if err != nil || index >= uint64(len(value)) {
				return nil
			}
			current = value[index]
		default:
			return nil
		}
	}
	return current
}

func (x *Client) Invoke(ctx context.Context, name string, params Params) (*Result, error) {
	if x == nil || name == "" {
		return nil, ErrRPC
	}
	schema := x.schemaNow()
	declaration, ok := schema.Declaration(name)
	if !ok || !declaration.Function {
		return nil, fmt.Errorf("%w: unknown method %q", ErrRPC, name)
	}
	prepared, err := prepareParams(schema, declaration, params)
	if err != nil {
		return nil, err
	}
	value, err := x.Call(ctx, tl.Dynamic{Name: name, Fields: prepared})
	if err != nil {
		return nil, err
	}
	return &Result{value: value}, nil
}

func (x *Managed) Invoke(ctx context.Context, name string, params Params) (*Result, error) {
	if x == nil || name == "" {
		return nil, ErrLifecycle
	}
	schema := tlgenSchemaFor(x)
	declaration, ok := schema.Declaration(name)
	if !ok || !declaration.Function {
		return nil, fmt.Errorf("%w: unknown method %q", ErrRPC, name)
	}
	prepared, err := prepareParams(schema, declaration, params)
	if err != nil {
		return nil, err
	}
	value, err := x.Call(ctx, tl.Dynamic{Name: name, Fields: prepared})
	if err != nil {
		return nil, err
	}
	return &Result{value: value}, nil
}

func tlgenSchemaFor(x *Managed) *tl.Schema {
	return x.ActiveSchema()
}

func prepareParams(schema *tl.Schema, declaration tl.Declaration, params Params) (map[string]any, error) {
	return prepareParamsDepth(schema, declaration, params, 0)
}

func prepareParamsDepth(schema *tl.Schema, declaration tl.Declaration, params Params, depth int) (map[string]any, error) {
	if depth > 24 {
		return nil, fmt.Errorf("%w: request nesting too deep", ErrParam)
	}
	known := make(map[string]tl.Field, len(declaration.Fields))
	for _, field := range declaration.Fields {
		known[field.Name] = field
	}
	for key := range params {
		if _, ok := known[key]; !ok {
			return nil, fmt.Errorf("%w: %s: unknown field %q", ErrParam, declaration.Name, key)
		}
	}
	result := make(map[string]any, len(params))
	for _, field := range declaration.Fields {
		supplied, present := params[field.Name]
		if field.Type == "#" {
			if !present {
				continue
			}
			mask, err := flagMask(supplied)
			if err != nil {
				return nil, fmt.Errorf("%w: %s.%s: %v", ErrParam, declaration.Name, field.Name, err)
			}
			result[field.Name] = mask
			continue
		}
		if field.Flag >= 0 && !present {
			continue
		}
		if !present {
			return nil, fmt.Errorf("%w: %s: missing required field %q of type %s", ErrParam, declaration.Name, field.Name, field.Type)
		}
		normalized, err := normalizeValue(schema, strings.TrimPrefix(bareTypeName(field.Type), "%"), supplied, depth)
		if err != nil {
			return nil, fmt.Errorf("%w: %s.%s: %v", ErrParam, declaration.Name, field.Name, err)
		}
		result[field.Name] = normalized
	}
	return result, nil
}

func flagMask(value any) (uint32, error) {
	switch value := value.(type) {
	case uint32:
		return value, nil
	case int32:
		if value >= 0 {
			return uint32(value), nil
		}
	case int:
		if value >= 0 && int64(value) <= math.MaxUint32 {
			return uint32(value), nil
		}
	case int64:
		if value >= 0 && value <= math.MaxUint32 {
			return uint32(value), nil
		}
	case float64:
		if value >= 0 && value <= math.MaxUint32 && value == math.Trunc(value) {
			return uint32(value), nil
		}
	}
	return 0, fmt.Errorf("flag mask must be an unsigned32-bit integer, got %T", value)
}

func bareTypeName(value string) string {
	if offset := strings.IndexByte(value, '?'); offset >= 0 {
		value = value[offset+1:]
	}
	return value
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

func normalizeValue(schema *tl.Schema, typeName string, value any, depth int) (any, error) {
	if depth > 24 {
		return nil, fmt.Errorf("nesting too deep for %s", typeName)
	}
	if strings.HasPrefix(typeName, "!") {
		return coerceDynamic(schema, typeName[1:], value, depth, false, true)
	}
	switch typeName {
	case "int":
		return coerceInt32(value)
	case "long":
		return coerceInt64(value)
	case "double":
		if number, ok := value.(float64); ok {
			return number, nil
		}
		return nil, fmt.Errorf("want double, got %T", value)
	case "string":
		if text, ok := value.(string); ok {
			return text, nil
		}
		return nil, fmt.Errorf("want string, got %T", value)
	case "bytes":
		if data, ok := value.([]byte); ok {
			return data, nil
		}
		return nil, fmt.Errorf("want bytes, got %T", value)
	case "int128":
		return coerceFixed(value, 16)
	case "int256":
		return coerceFixed(value, 32)
	case "true":
		if flag, ok := value.(bool); ok {
			return flag, nil
		}
		return nil, fmt.Errorf("want boolean flag, got %T", value)
	case "Bool":
		return coerceBool(value)
	case "X":
		return coerceDynamic(schema, typeName, value, depth, false, false)
	}
	if element, ok := vectorElement(typeName); ok {
		return coerceVector(schema, element, value, depth)
	}
	return coerceDynamic(schema, typeName, value, depth, true, false)
}

func coerceInt32(value any) (int32, error) {
	switch value := value.(type) {
	case int32:
		return value, nil
	case int:
		if int64(value) >= math.MinInt32 && int64(value) <= math.MaxInt32 {
			return int32(value), nil
		}
	case int64:
		if value >= math.MinInt32 && value <= math.MaxInt32 {
			return int32(value), nil
		}
	case float64:
		if value == math.Trunc(value) && value >= math.MinInt32 && value <= math.MaxInt32 {
			return int32(value), nil
		}
	}
	return 0, fmt.Errorf("want int32, got %T", value)
}

func coerceInt64(value any) (int64, error) {
	switch value := value.(type) {
	case int64:
		return value, nil
	case int:
		return int64(value), nil
	case int32:
		return int64(value), nil
	case string:
		if n, err := strconv.ParseInt(value, 10, 64); err == nil {
			return n, nil
		}
	case float64:
		if !math.IsNaN(value) && !math.IsInf(value, 0) && value == math.Trunc(value) && value >= -(1<<53-1) && value <= 1<<53-1 {
			return int64(value), nil
		}
	}
	return 0, fmt.Errorf("want exact int64 (large values need int64 or decimal string), got %T", value)
}

func coerceFixed(value any, size int) ([]byte, error) {
	data, ok := value.([]byte)
	if !ok || len(data) != size {
		return nil, fmt.Errorf("want %d raw bytes, got %T", size, value)
	}
	return data, nil
}

func coerceBool(value any) (any, error) {
	switch value := value.(type) {
	case bool:
		if value {
			return tl.Dynamic{Name: "boolTrue", Fields: map[string]any{}}, nil
		}
		return tl.Dynamic{Name: "boolFalse", Fields: map[string]any{}}, nil
	case tl.Dynamic:
		if value.Name == "boolTrue" || value.Name == "boolFalse" {
			return value, nil
		}
		return nil, fmt.Errorf("want Bool, got dynamic %q", value.Name)
	case map[string]any:
		name, ok := value["_"].(string)
		if !ok || (name != "boolTrue" && name != "boolFalse") {
			return nil, fmt.Errorf("want Bool object")
		}
		return tl.Dynamic{Name: name, Fields: map[string]any{}}, nil
	}
	return nil, fmt.Errorf("want Bool, got %T", value)
}

func coerceVector(schema *tl.Schema, element string, value any, depth int) ([]any, error) {
	reflected := reflect.ValueOf(value)
	if reflected.Kind() != reflect.Slice && reflected.Kind() != reflect.Array {
		return nil, fmt.Errorf("want vector, got %T", value)
	}
	items := make([]any, reflected.Len())
	for index := 0; index < reflected.Len(); index++ {
		normalized, err := normalizeValue(schema, element, reflected.Index(index).Interface(), depth+1)
		if err != nil {
			return nil, fmt.Errorf("item %d: %v", index, err)
		}
		items[index] = normalized
	}
	return items, nil
}

func coerceDynamic(schema *tl.Schema, typeName string, value any, depth int, requireResult, query bool) (any, error) {
	var dynamic tl.Dynamic
	switch value := value.(type) {
	case tl.Dynamic:
		dynamic = value
	case map[string]any:
		name, ok := value["_"].(string)
		if !ok {
			return nil, fmt.Errorf("want %s object with \"_\" name, got map", typeName)
		}
		fields := make(map[string]any, len(value)-1)
		for key, item := range value {
			if key == "_" {
				continue
			}
			fields[key] = item
		}
		dynamic = tl.Dynamic{Name: name, Fields: fields}
	default:
		return nil, fmt.Errorf("want %s object, got %T", typeName, value)
	}
	if dynamic.Name == "" {
		return nil, fmt.Errorf("want %s object with a constructor name", typeName)
	}
	declaration, ok := schema.Declaration(dynamic.Name)
	if !ok {
		return nil, fmt.Errorf("unknown constructor %q for type %s", dynamic.Name, typeName)
	}
	if declaration.Function && !query {
		return nil, fmt.Errorf("%q is a method, not a value of type %s", dynamic.Name, typeName)
	}
	if query && !declaration.Function {
		return nil, fmt.Errorf("%q is a constructor, not a query method", dynamic.Name)
	}
	if requireResult && typeName != "X" && declaration.Result != typeName {
		return nil, fmt.Errorf("constructor %q produces %s, want %s", dynamic.Name, declaration.Result, typeName)
	}
	prepared, err := prepareParamsDepth(schema, declaration, Params(dynamic.Fields), depth+1)
	if err != nil {
		return nil, err
	}
	return tl.Dynamic{Name: dynamic.Name, Fields: prepared}, nil
}
