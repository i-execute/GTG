package runtime

import (
	"math"
	"strings"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/tl"
)

type nativeEntityData struct {
	constructor, typ string
	extra            map[string]any
	opaque           bool
}

// HTML ID links supply an ID, not a Telegram profile or native extension.
var htmlIDMention = &nativeEntityData{typ: "text_mention"}

func (e Entity) NativeExtensions() (string, map[string]any, bool) {
	if e.native == nil || e.native == htmlIDMention {
		return "", nil, false
	}
	return e.native.constructor, copyDynamicFields(e.native.extra), true
}

func (e *Entity) retainNativeFields(item tl.Dynamic, mapped bool) {
	if !mapped && !strings.HasPrefix(item.Name, "messageEntity") {
		return
	}
	if mapped && len(item.Fields) == 2 && item.Fields["offset"] != nil && item.Fields["length"] != nil {
		return
	}
	var extra map[string]any
	for k, v := range item.Fields {
		if k == "offset" || k == "length" || mapped && mappedEntityKey(e.Type, k) {
			continue
		}
		if extra == nil {
			extra = make(map[string]any)
		}
		extra[k] = v
	}
	if !mapped || len(extra) > 0 {
		e.native = &nativeEntityData{constructor: item.Name, typ: e.Type, extra: copyDynamicFields(extra), opaque: !mapped}
	}
}

func mappedEntityKey(typ, key string) bool {
	switch typ {
	case "text_link":
		return key == "url"
	case "pre":
		return key == "language"
	case "custom_emoji":
		return key == "document_id"
	case "text_mention":
		return key == "user_id"
	case "blockquote", "expandable_blockquote":
		return key == "flags" || key == "collapsed"
	case "date_time":
		switch key {
		case "flags", "date", "relative", "short_time", "long_time", "short_date", "long_date", "day_of_week":
			return true
		}
	}
	return false
}

func (e Entity) mtprotoEntity(cache *entities.Cache) (tl.Dynamic, error) {
	if e.Offset < 0 || e.Length <= 0 || e.Length > math.MaxInt32 || e.Offset > math.MaxInt32-e.Length {
		return tl.Dynamic{}, ErrFormat
	}
	if e.native != nil && e.native.typ != e.Type {
		return tl.Dynamic{}, ErrFormat
	}
	var out tl.Dynamic
	if e.native != nil && e.native.opaque {
		out = tl.Dynamic{Name: e.native.constructor, Fields: map[string]any{"offset": int32(e.Offset), "length": int32(e.Length)}}
	} else if e.Type == "text_mention" {
		if cache == nil || e.User == nil || e.User.ID < 1 {
			return tl.Dynamic{}, ErrFormat
		}
		user, ok := cache.GetKind(entities.User, e.User.ID)
		if !ok || user.Min || user.AccessHash == 0 {
			return tl.Dynamic{}, ErrFormat
		}
		target := tl.Dynamic{Name: "inputUser", Fields: map[string]any{"user_id": user.ID, "access_hash": user.AccessHash}}
		out = tl.Dynamic{Name: "inputMessageEntityMentionName", Fields: map[string]any{"offset": int32(e.Offset), "length": int32(e.Length), "user_id": target}}
	} else {
		var ok bool
		out, ok = entityToTL(e)
		if !ok {
			return tl.Dynamic{}, ErrFormat
		}
	}
	if e.native != nil {
		for k, v := range copyDynamicFields(e.native.extra) {
			if _, exists := out.Fields[k]; exists {
				return tl.Dynamic{}, ErrFormat
			}
			out.Fields[k] = v
		}
	}
	return out, nil
}
