package views

import "github.com/i-execute/GTG/tlpack"

type Peer struct{ obj *tlpack.Object }

func PeerOf(obj *tlpack.Object) (Peer, bool) {
	if !resultIs(obj, "Peer") {
		return Peer{}, false
	}
	return Peer{obj: obj}, true
}

func (p Peer) Object() *tlpack.Object { return p.obj }

func (p Peer) Kind() string {
	if p.obj == nil {
		return ""
	}
	return p.obj.Plan().Name
}

func (p Peer) ID() (int64, bool) {
	for _, name := range []string{"user_id", "chat_id", "channel_id"} {
		if value, ok := optInt64(p.obj, name); ok {
			return value, true
		}
	}
	return 0, false
}

func (p Peer) MessageID() (int32, bool) {
	return optInt32(p.obj, "msg_id")
}

type User struct{ obj *tlpack.Object }

func UserOf(obj *tlpack.Object) (User, bool) {
	if !resultIs(obj, "User") {
		return User{}, false
	}
	return User{obj: obj}, true
}

func (u User) Object() *tlpack.Object { return u.obj }

func (u User) Kind() string {
	if u.obj == nil {
		return ""
	}
	return u.obj.Plan().Name
}

func (u User) ID() (int64, bool)         { return optInt64(u.obj, "id") }
func (u User) AccessHash() (int64, bool) { return optInt64(u.obj, "access_hash") }
func (u User) FirstName() (string, bool) { return optString(u.obj, "first_name") }
func (u User) LastName() (string, bool)  { return optString(u.obj, "last_name") }
func (u User) Username() (string, bool)  { return optString(u.obj, "username") }
func (u User) Phone() (string, bool)     { return optString(u.obj, "phone") }
func (u User) LangCode() (string, bool)  { return optString(u.obj, "lang_code") }

func (u User) IsBot() bool        { return optBool(u.obj, "bot") }
func (u User) IsPremium() bool    { return optBool(u.obj, "premium") }
func (u User) IsVerified() bool   { return optBool(u.obj, "verified") }
func (u User) IsScam() bool       { return optBool(u.obj, "scam") }
func (u User) IsFake() bool       { return optBool(u.obj, "fake") }
func (u User) IsRestricted() bool { return optBool(u.obj, "restricted") }
func (u User) IsSupport() bool    { return optBool(u.obj, "support") }
func (u User) IsMin() bool        { return optBool(u.obj, "min") }

func (u User) Photo() *tlpack.Object { return optObject(u.obj, "photo") }
func (u User) Status() *tlpack.Object {
	return optObject(u.obj, "status")
}

func (u User) Get(name string) (tlpack.Value, bool) {
	return u.obj.Field(name)
}

type Chat struct{ obj *tlpack.Object }

func ChatOf(obj *tlpack.Object) (Chat, bool) {
	if !resultIs(obj, "Chat") {
		return Chat{}, false
	}
	return Chat{obj: obj}, true
}

func (c Chat) Object() *tlpack.Object { return c.obj }

func (c Chat) Kind() string {
	if c.obj == nil {
		return ""
	}
	return c.obj.Plan().Name
}

func (c Chat) ID() (int64, bool)     { return optInt64(c.obj, "id") }
func (c Chat) Title() (string, bool) { return optString(c.obj, "title") }
func (c Chat) ParticipantsCount() (int32, bool) {
	return optInt32(c.obj, "participants_count")
}
func (c Chat) Date() (int32, bool)    { return optInt32(c.obj, "date") }
func (c Chat) Version() (int32, bool) { return optInt32(c.obj, "version") }

func (c Chat) Photo() *tlpack.Object      { return optObject(c.obj, "photo") }
func (c Chat) MigratedTo() *tlpack.Object { return optObject(c.obj, "migrated_to") }
func (c Chat) Deactivated() bool          { return optBool(c.obj, "deactivated") }
func (c Chat) Left() bool                 { return optBool(c.obj, "left") }
func (c Chat) IsKicked() bool             { return optBool(c.obj, "kicked") }

type Channel struct{ obj *tlpack.Object }

func ChannelOf(obj *tlpack.Object) (Channel, bool) {
	if !resultIs(obj, "Chat") || (!nameIs(obj, "channel") && !nameIs(obj, "channelForbidden")) {
		return Channel{}, false
	}
	return Channel{obj: obj}, true
}

func (c Channel) Object() *tlpack.Object { return c.obj }

func (c Channel) Kind() string {
	if c.obj == nil {
		return ""
	}
	return c.obj.Plan().Name
}

func (c Channel) ID() (int64, bool)         { return optInt64(c.obj, "id") }
func (c Channel) AccessHash() (int64, bool) { return optInt64(c.obj, "access_hash") }
func (c Channel) Title() (string, bool)     { return optString(c.obj, "title") }
func (c Channel) Username() (string, bool)  { return optString(c.obj, "username") }
func (c Channel) Date() (int32, bool)       { return optInt32(c.obj, "date") }
func (c Channel) ParticipantsCount() (int32, bool) {
	return optInt32(c.obj, "participants_count")
}

func (c Channel) Photo() *tlpack.Object { return optObject(c.obj, "photo") }

func (c Channel) IsBroadcast() bool { return optBool(c.obj, "broadcast") }
func (c Channel) IsMegaGroup() bool { return optBool(c.obj, "megagroup") }
func (c Channel) IsMin() bool       { return optBool(c.obj, "min") }
func (c Channel) IsForum() bool     { return optBool(c.obj, "forum") }
func (c Channel) IsCreator() bool   { return optBool(c.obj, "creator") }
func (c Channel) IsLeft() bool      { return optBool(c.obj, "left") }
func (c Channel) IsVerified() bool  { return optBool(c.obj, "verified") }
func (c Channel) IsFake() bool      { return optBool(c.obj, "fake") }
func (c Channel) IsGigaGroup() bool { return optBool(c.obj, "gigagroup") }
func (c Channel) IsSlowModeEnabled() bool {
	return optBool(c.obj, "slowmode_enabled")
}

func (c Channel) Get(name string) (tlpack.Value, bool) {
	return c.obj.Field(name)
}
