package views

import (
	"os"
	"testing"

	"github.com/i-execute/GTG/internal/tlparse"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/tlpack"
)

func registry(t testing.TB) *tlpack.Registry {
	t.Helper()
	paths := []string{
		"../schema/testdata/desktop_api_layer237.tl",
		"../schema/testdata/desktop_mtproto.tl",
	}
	decls := make([]tl.Declaration, 0, 4096)
	seen := map[uint32]bool{}
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := tlparse.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed {
			if seen[decl.Constructor] {
				continue
			}
			seen[decl.Constructor] = true
			decls = append(decls, decl)
		}
	}
	reg, err := tlpack.Compile(decls)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func build(t *testing.T, reg *tlpack.Registry, name string, fields map[string]tlpack.Value) *tlpack.Object {
	t.Helper()
	plan, ok := reg.PlanByName(name)
	if !ok {
		t.Fatalf("missing %s", name)
	}
	obj := tlpack.NewObject(plan)
	for key, value := range fields {
		if !obj.Set(key, value) {
			t.Fatalf("%s: set %s failed", name, key)
		}
	}
	return obj
}

func TestMessageView(t *testing.T) {
	reg := registry(t)
	peer := build(t, reg, "peerChannel", map[string]tlpack.Value{"channel_id": tlpack.VInt64(77)})
	inner := build(t, reg, "message", map[string]tlpack.Value{
		"flags":   tlpack.VInt32(0),
		"id":      tlpack.VInt32(5),
		"peer_id": tlpack.VObject(peer),
		"date":    tlpack.VInt32(1700000000),
		"message": tlpack.VString("hello"),
	})
	wrapped, ok := MessageOf(inner)
	if !ok {
		t.Fatal("MessageOf failed")
	}
	if id, ok := wrapped.ID(); !ok || id != 5 {
		t.Fatalf("id = %v %v", id, ok)
	}
	if text, ok := wrapped.Message(); !ok || text != "hello" {
		t.Fatalf("message = %q", text)
	}
	got, ok := wrapped.Peer()
	if !ok {
		t.Fatal("peer missing")
	}
	if channel, ok := got.ID(); !ok || channel != 77 {
		t.Fatalf("peer id = %v", channel)
	}
	if got.Kind() != "peerChannel" {
		t.Fatalf("peer kind = %s", got.Kind())
	}
	if wrapped.IsOut() {
		t.Fatal("out must be false")
	}
	user := build(t, reg, "user", map[string]tlpack.Value{"id": tlpack.VInt64(1)})
	if _, ok := MessageOf(user); ok {
		t.Fatal("MessageOf must reject user")
	}
}

func TestPeerUserView(t *testing.T) {
	reg := registry(t)
	obj := build(t, reg, "peerUser", map[string]tlpack.Value{"user_id": tlpack.VInt64(42)})
	peer, ok := PeerOf(obj)
	if !ok {
		t.Fatal("PeerOf failed")
	}
	if id, ok := peer.ID(); !ok || id != 42 {
		t.Fatalf("id = %v", id)
	}
	if peer.Kind() != "peerUser" {
		t.Fatalf("kind = %s", peer.Kind())
	}
}

func TestUserChatChannelViews(t *testing.T) {
	reg := registry(t)
	user := build(t, reg, "user", map[string]tlpack.Value{
		"id":         tlpack.VInt64(10),
		"first_name": tlpack.VString("Ada"),
		"username":   tlpack.VString("ada"),
	})
	view, ok := UserOf(user)
	if !ok {
		t.Fatal("UserOf failed")
	}
	if name, _ := view.FirstName(); name != "Ada" {
		t.Fatalf("first name = %q", name)
	}
	if view.IsBot() {
		t.Fatal("bot flag")
	}
	channel := build(t, reg, "channel", map[string]tlpack.Value{
		"id":          tlpack.VInt64(20),
		"title":       tlpack.VString("News"),
		"broadcast":   tlpack.VTrue(),
		"access_hash": tlpack.VInt64(99),
	})
	channelView, ok := ChannelOf(channel)
	if !ok {
		t.Fatal("ChannelOf failed")
	}
	if !channelView.IsBroadcast() {
		t.Fatal("broadcast flag")
	}
	if hash, ok := channelView.AccessHash(); !ok || hash != 99 {
		t.Fatalf("access hash = %v", hash)
	}
	chat := build(t, reg, "chat", map[string]tlpack.Value{
		"id":    tlpack.VInt64(30),
		"title": tlpack.VString("Room"),
	})
	chatView, ok := ChatOf(chat)
	if !ok {
		t.Fatal("ChatOf failed")
	}
	if title, _ := chatView.Title(); title != "Room" {
		t.Fatalf("title = %q", title)
	}
	if _, ok := ChatOf(channel); !ok {
		t.Fatal("channel must belong to Chat union")
	}
	if _, ok := ChannelOf(chat); ok {
		t.Fatal("ChannelOf must reject plain chat")
	}
}

func TestUpdateDispatch(t *testing.T) {
	reg := registry(t)
	inner := build(t, reg, "message", map[string]tlpack.Value{
		"id":      tlpack.VInt32(1),
		"peer_id": tlpack.VObject(build(t, reg, "peerUser", map[string]tlpack.Value{"user_id": tlpack.VInt64(1)})),
		"date":    tlpack.VInt32(2),
		"message": tlpack.VString("x"),
	})
	update := build(t, reg, "updateNewMessage", map[string]tlpack.Value{
		"message":   tlpack.VObject(inner),
		"pts":       tlpack.VInt32(3),
		"pts_count": tlpack.VInt32(1),
	})
	view, ok := UpdateOf(update)
	if !ok {
		t.Fatal("UpdateOf failed")
	}
	if view.Kind() != "updateNewMessage" {
		t.Fatalf("kind = %s", view.Kind())
	}
	message, ok := view.AsNewMessage()
	if !ok {
		t.Fatal("AsNewMessage failed")
	}
	if id, _ := message.ID(); id != 1 {
		t.Fatalf("id = %v", id)
	}
	if pts, _ := view.Pts(); pts != 3 {
		t.Fatalf("pts = %v", pts)
	}
	if _, ok := view.AsEditMessage(); ok {
		t.Fatal("AsEditMessage must reject")
	}
	del := build(t, reg, "updateDeleteMessages", map[string]tlpack.Value{
		"messages":  tlpack.VList([]tlpack.Value{tlpack.VInt32(1), tlpack.VInt32(2)}),
		"pts":       tlpack.VInt32(4),
		"pts_count": tlpack.VInt32(2),
	})
	delView, _ := UpdateOf(del)
	if ids, ok := delView.AsDeleteMessages(); !ok || len(ids) != 2 {
		t.Fatalf("delete ids = %v", ids)
	}
	name := build(t, reg, "updateUserName", map[string]tlpack.Value{
		"user_id":    tlpack.VInt64(5),
		"first_name": tlpack.VString("Bob"),
		"last_name":  tlpack.VString("K"),
		"usernames":  tlpack.VList(nil),
	})
	nameView, _ := UpdateOf(name)
	if id, first, _, _, ok := nameView.AsUserName(); !ok || id != 5 || first != "Bob" {
		t.Fatalf("user name = %v %q", id, first)
	}
}

func TestMediaDocumentDialogError(t *testing.T) {
	reg := registry(t)
	photo := build(t, reg, "photo", map[string]tlpack.Value{
		"id":          tlpack.VInt64(1),
		"access_hash": tlpack.VInt64(2),
		"date":        tlpack.VInt32(3),
	})
	photoMedia := build(t, reg, "messageMediaPhoto", map[string]tlpack.Value{
		"photo": tlpack.VObject(photo),
	})
	media, ok := MessageMediaOf(photoMedia)
	if !ok {
		t.Fatal("MessageMediaOf failed")
	}
	if media.Kind() != "messageMediaPhoto" {
		t.Fatalf("kind = %s", media.Kind())
	}
	got, ok := media.AsPhoto()
	if !ok {
		t.Fatal("AsPhoto failed")
	}
	if id, _ := got.ID(); id != 1 {
		t.Fatalf("photo id = %v", id)
	}
	dialog := build(t, reg, "dialog", map[string]tlpack.Value{
		"flags":              tlpack.VInt32(0),
		"peer":               tlpack.VObject(build(t, reg, "peerUser", map[string]tlpack.Value{"user_id": tlpack.VInt64(3)})),
		"top_message":        tlpack.VInt32(9),
		"read_inbox_max_id":  tlpack.VInt32(8),
		"read_outbox_max_id": tlpack.VInt32(7),
		"unread_count":       tlpack.VInt32(2),
	})
	dialogView, ok := DialogOf(dialog)
	if !ok {
		t.Fatal("DialogOf failed")
	}
	if top, _ := dialogView.TopMessage(); top != 9 {
		t.Fatalf("top = %v", top)
	}
	errObj := build(t, reg, "error", map[string]tlpack.Value{
		"code": tlpack.VInt32(400),
		"text": tlpack.VString("BAD_REQUEST"),
	})
	errView, ok := ErrorOf(errObj)
	if !ok {
		t.Fatal("ErrorOf failed")
	}
	if code, _ := errView.Code(); code != 400 {
		t.Fatalf("code = %v", code)
	}
	if text, _ := errView.Text(); text != "BAD_REQUEST" {
		t.Fatalf("text = %q", text)
	}
}
