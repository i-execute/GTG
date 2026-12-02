package runtime

import "testing"

func FuzzDecodeBotUpdate(f *testing.F) {
	f.Add([]byte(`{"update_id":1,"message":{"message_id":1,"date":1,"chat":{"id":1,"type":"private"},"text":"hello"}}`))
	f.Add([]byte(`{"update_id":2,"callback_query":{"id":"id","from":{"id":1,"first_name":"A","is_bot":false},"data":"x"}}`))
	f.Add([]byte(`{`))
	f.Fuzz(func(t *testing.T, data []byte) {
		update, err := DecodeBotUpdate(data)
		if err != nil {
			return
		}
		if update.Transport != TransportBotAPI || update.Raw == nil || update.ID < 0 {
			t.Fatalf("invalid accepted update %#v", update)
		}
		copy := update.Copy()
		update.Release()
		if copy.Transport != TransportBotAPI || copy.ID < 0 {
			t.Fatalf("invalid copied update %#v", copy)
		}
		copy.Release()
	})
}
