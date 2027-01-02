package runtime

import (
	"reflect"
	"strings"
)

var messageFieldAliases = map[string]string{
	"sender":     "From",
	"sender_id":  "From",
	"message_id": "ID",
	"chat_id":    "Chat",
	"body":       "Text",
	"content":    "Text",
}

func (x *Message) Sender() *User {
	if x == nil {
		return nil
	}
	return x.From
}

func (x *Message) Get(name string) any {
	if x == nil || name == "" {
		return nil
	}
	if x.Attrs != nil {
		if value, ok := x.Attrs[name]; ok {
			return value
		}
		lowered := strings.ToLower(name)
		for key, value := range x.Attrs {
			if strings.ToLower(key) == lowered {
				return value
			}
		}
	}
	fieldName, ok := messageFieldAliases[strings.ToLower(name)]
	if !ok {
		fieldName = name
	}
	return structFieldByName(x, fieldName)
}

func structFieldByName(target any, name string) any {
	value := reflect.ValueOf(target)
	for value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}
	if value.Kind() != reflect.Struct {
		return nil
	}
	lowered := strings.ToLower(name)
	for index := 0; index < value.NumField(); index++ {
		field := value.Type().Field(index)
		if field.PkgPath != "" {
			continue
		}
		if strings.ToLower(field.Name) != lowered {
			continue
		}
		item := value.Field(index)
		switch item.Kind() {
		case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice:
			if item.IsNil() {
				return nil
			}
		}
		return item.Interface()
	}
	return nil
}
