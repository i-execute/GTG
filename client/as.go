package client

import (
	"reflect"
	"sync"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

var (
	converterLock    sync.RWMutex
	converters       = map[reflect.Type]func(tl.Dynamic) (any, bool){}
	objectConverters = map[reflect.Type]func(*tlpack.Object) (any, bool){}
)

func RegisterConverter(sample any, convert func(tl.Dynamic) (any, bool)) error {
	if sample == nil || convert == nil {
		return ErrRPC
	}
	converterLock.Lock()
	converters[reflect.TypeOf(sample)] = convert
	converterLock.Unlock()
	return nil
}

func RegisterObjectConverter(sample any, convert func(*tlpack.Object) (any, bool)) error {
	if sample == nil || convert == nil {
		return ErrRPC
	}
	converterLock.Lock()
	objectConverters[reflect.TypeOf(sample)] = convert
	converterLock.Unlock()
	return nil
}

func As[T any](result *Result) (T, bool) {
	var zero T
	if result == nil {
		return zero, false
	}
	target := reflect.TypeOf(&zero).Elem()
	converterLock.RLock()
	convert, ok := converters[target]
	objConvert, objOK := objectConverters[target]
	converterLock.RUnlock()
	if ok {
		value, ok := convert(result.value)
		if !ok {
			return zero, false
		}
		typed, ok := value.(T)
		return typed, ok
	}
	if objOK {
		reg := tlpack.Current()
		if reg == nil {
			reg = schema.BuiltinRegistry()
		}
		obj, err := tlpack.DynamicToObject(reg, result.value)
		if err != nil {
			return zero, false
		}
		value, ok := objConvert(obj)
		if !ok {
			return zero, false
		}
		typed, ok := value.(T)
		return typed, ok
	}
	return zero, false
}

func ObjectAs[T any](result *ObjectResult) (T, bool) {
	var zero T
	if result == nil || result.object == nil {
		return zero, false
	}
	converterLock.RLock()
	convert, ok := objectConverters[reflect.TypeOf(&zero).Elem()]
	converterLock.RUnlock()
	if !ok {
		return zero, false
	}
	value, ok := convert(result.object)
	if !ok {
		return zero, false
	}
	typed, ok := value.(T)
	return typed, ok
}

func init() {
	_ = RegisterObjectConverter(views.Message{}, func(o *tlpack.Object) (any, bool) { return views.MessageOf(o) })
	_ = RegisterObjectConverter(views.User{}, func(o *tlpack.Object) (any, bool) { return views.UserOf(o) })
	_ = RegisterObjectConverter(views.Chat{}, func(o *tlpack.Object) (any, bool) { return views.ChatOf(o) })
	_ = RegisterObjectConverter(views.Channel{}, func(o *tlpack.Object) (any, bool) { return views.ChannelOf(o) })
	_ = RegisterObjectConverter(views.Peer{}, func(o *tlpack.Object) (any, bool) { return views.PeerOf(o) })
	_ = RegisterObjectConverter(views.Update{}, func(o *tlpack.Object) (any, bool) { return views.UpdateOf(o) })
	_ = RegisterObjectConverter(views.Dialog{}, func(o *tlpack.Object) (any, bool) { return views.DialogOf(o) })
	_ = RegisterObjectConverter(views.Config{}, func(o *tlpack.Object) (any, bool) { return views.ConfigOf(o) })
	_ = RegisterObjectConverter(views.SentCode{}, func(o *tlpack.Object) (any, bool) { return views.SentCodeOf(o) })
	_ = RegisterObjectConverter(views.Authorization{}, func(o *tlpack.Object) (any, bool) { return views.AuthorizationOf(o) })
	_ = RegisterObjectConverter(views.LoginToken{}, func(o *tlpack.Object) (any, bool) { return views.LoginTokenOf(o) })
	_ = RegisterObjectConverter(views.UpdatesState{}, func(o *tlpack.Object) (any, bool) { return views.UpdatesStateOf(o) })
	_ = RegisterObjectConverter(views.UpdatesDifference{}, func(o *tlpack.Object) (any, bool) { return views.UpdatesDifferenceOf(o) })
	_ = RegisterObjectConverter(views.UploadFile{}, func(o *tlpack.Object) (any, bool) { return views.UploadFileOf(o) })
	_ = RegisterObjectConverter(views.ExportedAuthorization{}, func(o *tlpack.Object) (any, bool) { return views.ExportedAuthorizationOf(o) })
}
