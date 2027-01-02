package runtime

import (
	"bytes"
	"fmt"
	"math"
	"strings"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
)

func BuildSendMediaRequestWithSchema(peer tl.Dynamic, message *Message, randomID int64, cache *entities.Cache, active *tl.Schema) (tl.Dynamic, error) {
	if active == nil {
		active = schema.Builtin()
	}
	media, err := InputMediaFromMessageWithSchema(message, active)
	if err != nil {
		return tl.Dynamic{}, err
	}
	request, err := buildSingleMediaRequest(peer, message, media, randomID, cache, true)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return checkedMediaRequest(active, request)
}

func BuildMultiMediaRequestWithSchema(peer tl.Dynamic, messages []Message, randomIDs []int64, cache *entities.Cache, active *tl.Schema) (tl.Dynamic, error) {
	if active == nil {
		active = schema.Builtin()
	}
	request, err := buildMultiMediaRequest(peer, messages, randomIDs, cache, active)
	if err != nil {
		return tl.Dynamic{}, err
	}
	return checkedMediaRequest(active, request)
}

func checkedMediaRequest(active *tl.Schema, request tl.Dynamic) (tl.Dynamic, error) {
	value, err := projectMediaValue(active, request, 0)
	if err != nil {
		return tl.Dynamic{}, err
	}
	checked := value.(tl.Dynamic)
	if _, err = active.EncodedSize(checked); err != nil {
		return tl.Dynamic{}, fmt.Errorf("%w: %s: %v", ErrInputMedia, request.Name, err)
	}
	return checked, nil
}

func projectMediaValue(active *tl.Schema, value any, depth int) (any, error) {
	if depth >= tl.DefaultLimits().MaxDepth {
		return nil, ErrInputMedia
	}
	switch v := value.(type) {
	case tl.Dynamic:
		d, ok := active.Declaration(v.Name)
		if !ok {
			return nil, fmt.Errorf("%w: missing %s", ErrInputMedia, v.Name)
		}
		f := make(map[string]any, len(v.Fields))
		seen := 0
		for _, field := range d.Fields {
			raw, present := v.Fields[field.Name]
			if !present {
				continue
			}
			seen++
			if field.Type == "#" {
				continue
			}
			switch n := raw.(type) {
			case int64:
				if field.Type == "int" || field.Flag >= 0 && strings.HasSuffix(field.Type, "?int") {
					if n < math.MinInt32 || n > math.MaxInt32 {
						return nil, fmt.Errorf("%w: %s.%s does not fit int32", ErrInputMedia, v.Name, field.Name)
					}
					raw = int32(n)
				}
			case int32:
				if field.Type == "long" || field.Flag >= 0 && strings.HasSuffix(field.Type, "?long") {
					raw = int64(n)
				}
			}
			item, e := projectMediaValue(active, raw, depth+1)
			if e != nil {
				return nil, e
			}
			f[field.Name] = item
		}
		if seen != len(v.Fields) {
			prev, _ := schema.Builtin().Declaration(v.Name)
			for key, item := range v.Fields {
				if _, ok := f[key]; ok {
					continue
				}
				if isMediaFlagWord(d, key) || inactiveMediaField(prev, key, item) {
					continue
				}
				return nil, fmt.Errorf("%w: %s.%s absent from active schema", ErrInputMedia, v.Name, key)
			}
		}
		return declaredMediaFields(d, f)
	case []byte:
		return bytes.Clone(v), nil
	case []any:
		if len(v) > tl.DefaultLimits().MaxVector {
			return nil, ErrInputMedia
		}
		out := make([]any, len(v))
		for i, item := range v {
			x, e := projectMediaValue(active, item, depth+1)
			if e != nil {
				return nil, e
			}
			out[i] = x
		}
		return out, nil
	default:
		return value, nil
	}
}

func isMediaFlagWord(d tl.Declaration, key string) bool {
	for _, f := range d.Fields {
		if f.Name == key {
			return f.Type == "#"
		}
	}
	return false
}

func inactiveMediaField(d tl.Declaration, key string, value any) bool {
	for _, f := range d.Fields {
		if f.Name != key {
			continue
		}
		if f.Type == "#" {
			return true
		}
		disabled, ok := value.(bool)
		return ok && !disabled && f.Flag >= 0 && strings.HasSuffix(f.Type, "?true")
	}
	return false
}
