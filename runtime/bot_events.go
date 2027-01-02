package runtime

import (
	"bytes"
	"encoding/json"
)

func (x Update) botEvent(name string) ([]byte, bool) {
	if x.Transport != TransportBotAPI || name == "" || name == "update_id" {
		return nil, false
	}
	raw, ok := objectField(x.Raw, name)
	return raw, ok && !bytes.Equal(raw, []byte("null"))
}

func (x Update) BotEvent(name string) (json.RawMessage, bool) {
	raw, ok := x.botEvent(name)
	if !ok {
		return nil, false
	}
	return bytes.Clone(raw), true
}

func (x Update) DecodeBotEvent(name string, dst any) error {
	raw, ok := x.botEvent(name)
	if !ok {
		return ErrUpdate
	}
	return json.Unmarshal(raw, dst)
}

func BotEvent(name string) Filter {
	return func(u Update) bool { _, ok := u.botEvent(name); return ok }
}
