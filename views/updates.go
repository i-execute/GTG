package views

import "github.com/i-execute/GTG/tlpack"

type Update struct{ obj *tlpack.Object }

func UpdateOf(obj *tlpack.Object) (Update, bool) {
	if !resultIs(obj, "Update") {
		return Update{}, false
	}
	return Update{obj: obj}, true
}

func (u Update) Object() *tlpack.Object { return u.obj }

func (u Update) Kind() string {
	if u.obj == nil {
		return ""
	}
	return u.obj.Plan().Name
}

func (u Update) Pts() (int32, bool)      { return optInt32(u.obj, "pts") }
func (u Update) PtsCount() (int32, bool) { return optInt32(u.obj, "pts_count") }
func (u Update) Date() (int32, bool)     { return optInt32(u.obj, "date") }
func (u Update) Seq() (int32, bool)      { return optInt32(u.obj, "seq") }

func (u Update) ChannelID() (int64, bool) {
	return optInt64(u.obj, "channel_id")
}

func (u Update) UserID() (int64, bool) {
	return optInt64(u.obj, "user_id")
}

func (u Update) Message() (Message, bool) {
	return MessageOf(optObject(u.obj, "message"))
}

func (u Update) Peer() (Peer, bool) {
	return PeerOf(optObject(u.obj, "peer"))
}

func (u Update) MessageIDs() ([]tlpack.Value, bool) {
	return optList(u.obj, "messages")
}

func (u Update) AsNewMessage() (Message, bool) {
	if u.Kind() != "updateNewMessage" {
		return Message{}, false
	}
	return u.Message()
}

func (u Update) AsEditMessage() (Message, bool) {
	if u.Kind() != "updateEditMessage" {
		return Message{}, false
	}
	return u.Message()
}

func (u Update) AsNewChannelMessage() (Message, bool) {
	if u.Kind() != "updateNewChannelMessage" {
		return Message{}, false
	}
	return u.Message()
}

func (u Update) AsEditChannelMessage() (Message, bool) {
	if u.Kind() != "updateEditChannelMessage" {
		return Message{}, false
	}
	return u.Message()
}

func (u Update) AsNewScheduledMessage() (Message, bool) {
	if u.Kind() != "updateNewScheduledMessage" {
		return Message{}, false
	}
	return u.Message()
}

func (u Update) AsDeleteMessages() ([]tlpack.Value, bool) {
	if u.Kind() != "updateDeleteMessages" {
		return nil, false
	}
	return u.MessageIDs()
}

func (u Update) AsDeleteChannelMessages() (int64, []tlpack.Value, bool) {
	if u.Kind() != "updateDeleteChannelMessages" {
		return 0, nil, false
	}
	channel, ok := u.ChannelID()
	if !ok {
		return 0, nil, false
	}
	messages, ok := u.MessageIDs()
	return channel, messages, ok
}

func (u Update) AsUserStatus() (*tlpack.Object, bool) {
	if u.Kind() != "updateUserStatus" {
		return nil, false
	}
	status := optObject(u.obj, "status")
	return status, status != nil
}

func (u Update) AsUserName() (int64, string, string, string, bool) {
	if u.Kind() != "updateUserName" {
		return 0, "", "", "", false
	}
	user, ok := u.UserID()
	if !ok {
		return 0, "", "", "", false
	}
	first, _ := optString(u.obj, "first_name")
	last, _ := optString(u.obj, "last_name")
	username, _ := optString(u.obj, "username")
	return user, first, last, username, true
}

func (u Update) AsChatParticipants() *tlpack.Object {
	if u.Kind() != "updateChatParticipants" {
		return nil
	}
	return optObject(u.obj, "participants")
}

func (u Update) AsChannelTooLong() (int64, bool) {
	if u.Kind() != "updateChannelTooLong" {
		return 0, false
	}
	return u.ChannelID()
}

func (u Update) AsReadHistoryInbox() (Peer, int32, bool) {
	if u.Kind() != "updateReadHistoryInbox" {
		return Peer{}, 0, false
	}
	peer, ok := u.Peer()
	if !ok {
		return Peer{}, 0, false
	}
	max, _ := optInt32(u.obj, "max_id")
	return peer, max, true
}

func (u Update) AsReadChannelInbox() (int64, int32, bool) {
	if u.Kind() != "updateReadChannelInbox" {
		return 0, 0, false
	}
	channel, ok := u.ChannelID()
	if !ok {
		return 0, 0, false
	}
	max, _ := optInt32(u.obj, "max_id")
	return channel, max, true
}

func (u Update) Get(name string) (tlpack.Value, bool) {
	return u.obj.Field(name)
}

type Dialog struct{ obj *tlpack.Object }

func DialogOf(obj *tlpack.Object) (Dialog, bool) {
	if !resultIs(obj, "Dialog") {
		return Dialog{}, false
	}
	return Dialog{obj: obj}, true
}

func (d Dialog) Object() *tlpack.Object { return d.obj }

func (d Dialog) Peer() (Peer, bool) {
	return PeerOf(optObject(d.obj, "peer"))
}

func (d Dialog) TopMessage() (int32, bool) {
	return optInt32(d.obj, "top_message")
}

func (d Dialog) ReadInboxMaxID() (int32, bool) {
	return optInt32(d.obj, "read_inbox_max_id")
}

func (d Dialog) ReadOutboxMaxID() (int32, bool) {
	return optInt32(d.obj, "read_outbox_max_id")
}

func (d Dialog) UnreadCount() (int32, bool) {
	return optInt32(d.obj, "unread_count")
}

func (d Dialog) UnreadMentionsCount() (int32, bool) {
	return optInt32(d.obj, "unread_mentions_count")
}

func (d Dialog) IsPinned() bool { return optBool(d.obj, "pinned") }

func (d Dialog) Get(name string) (tlpack.Value, bool) {
	return d.obj.Field(name)
}

type Error struct{ obj *tlpack.Object }

func ErrorOf(obj *tlpack.Object) (Error, bool) {
	if !nameIs(obj, "error") {
		return Error{}, false
	}
	return Error{obj: obj}, true
}

func (e Error) Object() *tlpack.Object { return e.obj }

func (e Error) Code() (int32, bool) {
	return optInt32(e.obj, "code")
}

func (e Error) Text() (string, bool) {
	return optString(e.obj, "text")
}
