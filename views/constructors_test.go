package views_test

import (
	"testing"

	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tlpack"
	"github.com/i-execute/GTG/views"
)

func roundTrip(t *testing.T, reg *tlpack.Registry, obj *tlpack.Object) *tlpack.Object {
	t.Helper()
	wire, err := tlpack.Encode(obj)
	if err != nil {
		t.Fatalf("encode %s: %v", obj.Plan().Name, err)
	}
	back, unk, err := tlpack.DecodeWith(reg, wire, tlpack.DefaultLimits())
	if err != nil || unk != nil {
		t.Fatalf("decode %s: unk=%v err=%v", obj.Plan().Name, unk, err)
	}
	if back.Plan().Name != obj.Plan().Name {
		t.Fatalf("decoded %q want %q", back.Plan().Name, obj.Plan().Name)
	}
	return back
}

func TestConstructorsRoundTrip(t *testing.T) {
	reg := schema.BuiltinRegistry()

	peerSelf, err := views.InputPeerSelf(reg)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, reg, peerSelf)

	peerUser, err := views.InputPeerUser(reg, 101, 202)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, reg, peerUser)

	peerChat, err := views.InputPeerChat(reg, 303)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, reg, peerChat)

	peerChan, err := views.InputPeerChannel(reg, 404, 505)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, reg, peerChan)

	userSelf, err := views.InputUserSelf(reg)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, reg, userSelf)

	cfg, err := views.HelpGetConfig(reg)
	if err != nil {
		t.Fatal(err)
	}
	initConn, err := views.InitConnection(reg, 12345, "GTG", "Go", "0.2", "en", cfg)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := views.InvokeWithLayer(reg, int32(schema.BuiltinLayer()), initConn)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, reg, wrapped)

	if obj, err := views.UsersGetUsers(reg, userSelf); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.AuthImportBotAuthorization(reg, 12345, "hash", "123:tok"); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.AuthSendCode(reg, "+1234567890", 12345, "hash"); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.AuthSignIn(reg, "+1234567890", "codehash", "12345"); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.AuthExportLoginToken(reg, 12345, "hash", nil); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.AuthExportAuthorization(reg, 2); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.AuthImportAuthorization(reg, 99, []byte("secret-bytes")); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	reply, err := views.InputReplyToMessage(reg, 42, "quoted")
	if err != nil {
		t.Fatal(err)
	}
	if obj, err := views.MessagesSendMessage(reg, peerUser, "hello", views.SendMessageOptions{Silent: true, ReplyTo: reply}); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.MessagesEditMessage(reg, peerUser, 42, "edited", nil); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.MessagesDeleteMessages(reg, true, 1, 2, 3); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	inChan, err := views.InputChannel(reg, 404, 505)
	if err != nil {
		t.Fatal(err)
	}
	if obj, err := views.ChannelsDeleteMessages(reg, inChan, 10, 11); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.MessagesGetHistory(reg, peerSelf, 0, 20); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.MessagesGetDialogs(reg, 20); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.UpdatesGetState(reg); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.UpdatesGetDifference(reg, 1, 2, 3); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	loc, err := views.InputDocumentFileLocation(reg, 10, 20, []byte{1, 2, 3}, "")
	if err != nil {
		t.Fatal(err)
	}
	if obj, err := views.UploadGetFile(reg, loc, 0, 512*1024, true); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.UploadSaveFilePart(reg, 999, 0, []byte("chunk")); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.UploadSaveBigFilePart(reg, 999, 0, 4, []byte("chunk")); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.MsgsAck(reg, 1, 2); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}

	if obj, err := views.PingDelayDisconnect(reg, 777, 30); err != nil {
		t.Fatal(err)
	} else {
		roundTrip(t, reg, obj)
	}
}

func TestProtocolViews(t *testing.T) {
	reg := schema.BuiltinRegistry()

	exp, err := reg.Build("auth.exportedAuthorization", map[string]tlpack.Value{
		"id":    tlpack.VInt64(55),
		"bytes": tlpack.VBytes([]byte("auth-blob")),
	})
	if err != nil {
		t.Fatal(err)
	}
	ev, ok := views.ExportedAuthorizationOf(exp)
	if !ok {
		t.Fatal("ExportedAuthorizationOf failed")
	}
	if id, _ := ev.ID(); id != 55 {
		t.Fatalf("id = %d", id)
	}
	if b, _ := ev.Bytes(); string(b) != "auth-blob" {
		t.Fatalf("bytes = %q", string(b))
	}

	uf, err := reg.Build("upload.file", map[string]tlpack.Value{
		"type":  tlpack.VObject(mustBuild(t, reg, "storage.filePartial")),
		"mtime": tlpack.VInt32(1700000000),
		"bytes": tlpack.VBytes([]byte("payload")),
	})
	if err != nil {
		t.Fatal(err)
	}
	ufv, ok := views.UploadFileOf(uf)
	if !ok {
		t.Fatal("UploadFileOf failed")
	}
	if b, _ := ufv.Bytes(); string(b) != "payload" {
		t.Fatalf("file bytes = %q", string(b))
	}
}

func mustBuild(t *testing.T, reg *tlpack.Registry, name string) *tlpack.Object {
	t.Helper()
	obj, err := reg.Build(name, nil)
	if err != nil {
		t.Fatalf("build %s: %v", name, err)
	}
	return obj
}
