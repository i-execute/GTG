package runtime

import (
	"bytes"
	"testing"
)

func TestDecodeBotUpdateBorrowsAndCopies(t *testing.T) {
	data := []byte(`{"update_id":8,"message":{"message_id":3,"date":4,"from":{"id":5,"is_bot":false,"first_name":"Ada"},"chat":{"id":6,"type":"private"},"text":"hello","document":{"file_id":"one","file_unique_id":"two","file_name":"sample.txt","file_size":7}}}`)
	update, err := DecodeBotUpdate(data)
	if err != nil {
		t.Fatal(err)
	}
	if update.Transport != TransportBotAPI || update.ID != 8 || update.Message == nil || update.Message.Text.String() != "hello" || update.Message.Document == nil || update.Message.Document.Name.String() != "sample.txt" {
		t.Fatalf("update = %#v", update)
	}
	copied := update.Copy()
	position := bytes.Index(data, []byte("hello"))
	if position < 0 {
		t.Fatal("missing borrowed text")
	}
	copy(data[position:], "world")
	if update.Message.Text.String() != "world" {
		t.Fatal("update does not borrow source")
	}
	if copied.Message == nil || copied.Message.Text.String() != "hello" {
		t.Fatal("copy does not own data")
	}
	update.Release()
	if update.Raw != nil || update.Message != nil {
		t.Fatal("release retained data")
	}
}

func TestDecodeBotUpdateVariants(t *testing.T) {
	data := []byte(`{"update_id":9,"callback_query":{"id":"c","from":{"id":1,"first_name":"A","is_bot":false},"message":{"message_id":2,"date":3,"chat":{"id":4,"type":"private"}},"data":"x"},"inline_query":{"id":"i","from":{"id":1,"first_name":"A","is_bot":false},"query":"q","offset":""},"chat_member":{"chat":{"id":4,"type":"private"},"from":{"id":1,"first_name":"A","is_bot":false}}}`)
	update, err := DecodeBotUpdate(data)
	if err != nil {
		t.Fatal(err)
	}
	if update.CallbackQuery == nil || update.CallbackQuery.Data.String() != "x" || update.InlineQuery == nil || update.InlineQuery.Query.String() != "q" || update.ChatMember == nil {
		t.Fatalf("update = %#v", update)
	}
	if update.PrimaryMessage() == nil || update.PrimaryMessage().ID != 2 {
		t.Fatal("primary message missing")
	}
}

func TestDecodeBotUpdateRejectsInvalid(t *testing.T) {
	for _, data := range [][]byte{nil, []byte(`[]`), []byte(`{"update_id":-1}`), []byte(`{"message":{}}`), []byte(`{`)} {
		if _, err := DecodeBotUpdate(data); err == nil {
			t.Fatalf("accepted %q", data)
		}
	}
}
