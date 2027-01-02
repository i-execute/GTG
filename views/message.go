package views

import "github.com/i-execute/GTG/tlpack"

type Message struct{ obj *tlpack.Object }

func MessageOf(obj *tlpack.Object) (Message, bool) {
	if !resultIs(obj, "Message") {
		return Message{}, false
	}
	return Message{obj: obj}, true
}

func (m Message) Object() *tlpack.Object { return m.obj }

func (m Message) Kind() string {
	if m.obj == nil {
		return ""
	}
	return m.obj.Plan().Name
}

func (m Message) ID() (int32, bool)   { return optInt32(m.obj, "id") }
func (m Message) Date() (int32, bool) { return optInt32(m.obj, "date") }
func (m Message) Message() (string, bool) {
	return optString(m.obj, "message")
}
func (m Message) GroupedID() (int64, bool)   { return optInt64(m.obj, "grouped_id") }
func (m Message) EditDate() (int32, bool)    { return optInt32(m.obj, "edit_date") }
func (m Message) Views() (int32, bool)       { return optInt32(m.obj, "views") }
func (m Message) Forwards() (int32, bool)    { return optInt32(m.obj, "forwards") }
func (m Message) TtlPeriod() (int32, bool)   { return optInt32(m.obj, "ttl_period") }
func (m Message) PostAuthor() (string, bool) { return optString(m.obj, "post_author") }

func (m Message) Peer() (Peer, bool) {
	return PeerOf(optObject(m.obj, "peer_id"))
}

func (m Message) From() (Peer, bool) {
	return PeerOf(optObject(m.obj, "from_id"))
}

func (m Message) SavedPeer() (Peer, bool) {
	return PeerOf(optObject(m.obj, "saved_peer_id"))
}

func (m Message) Media() (MessageMedia, bool) {
	return MessageMediaOf(optObject(m.obj, "media"))
}

func (m Message) FwdFrom() *tlpack.Object {
	return optObject(m.obj, "fwd_from")
}

func (m Message) ReplyTo() *tlpack.Object {
	return optObject(m.obj, "reply_to")
}

func (m Message) ReplyMarkup() *tlpack.Object {
	return optObject(m.obj, "reply_markup")
}

func (m Message) Reactions() *tlpack.Object {
	return optObject(m.obj, "reactions")
}

func (m Message) Entities() ([]tlpack.Value, bool) {
	return optList(m.obj, "entities")
}

func (m Message) IsOut() bool           { return optBool(m.obj, "out") }
func (m Message) IsMentioned() bool     { return optBool(m.obj, "mentioned") }
func (m Message) IsMediaUnread() bool   { return optBool(m.obj, "media_unread") }
func (m Message) IsSilent() bool        { return optBool(m.obj, "silent") }
func (m Message) IsPost() bool          { return optBool(m.obj, "post") }
func (m Message) IsFromScheduled() bool { return optBool(m.obj, "from_scheduled") }
func (m Message) IsLegacy() bool        { return optBool(m.obj, "legacy") }
func (m Message) IsEditHide() bool      { return optBool(m.obj, "edit_hide") }
func (m Message) IsPinned() bool        { return optBool(m.obj, "pinned") }
func (m Message) IsNoForwards() bool    { return optBool(m.obj, "noforwards") }
func (m Message) IsInvertMedia() bool   { return optBool(m.obj, "invert_media") }
func (m Message) IsOffline() bool       { return optBool(m.obj, "offline") }

func (m Message) Get(name string) (tlpack.Value, bool) {
	return m.obj.Field(name)
}

type MessageMedia struct{ obj *tlpack.Object }

func MessageMediaOf(obj *tlpack.Object) (MessageMedia, bool) {
	if !resultIs(obj, "MessageMedia") {
		return MessageMedia{}, false
	}
	return MessageMedia{obj: obj}, true
}

func (m MessageMedia) Object() *tlpack.Object { return m.obj }

func (m MessageMedia) Kind() string {
	if m.obj == nil {
		return ""
	}
	return m.obj.Plan().Name
}

func (m MessageMedia) AsPhoto() (Photo, bool) {
	return PhotoOf(optObject(m.obj, "photo"))
}

func (m MessageMedia) AsDocument() (Document, bool) {
	return DocumentOf(optObject(m.obj, "document"))
}

func (m MessageMedia) WebPage() *tlpack.Object {
	return optObject(m.obj, "webpage")
}

func (m MessageMedia) Geo() *tlpack.Object {
	return optObject(m.obj, "geo")
}

func (m MessageMedia) Poll() *tlpack.Object {
	return optObject(m.obj, "poll")
}

func (m MessageMedia) Game() *tlpack.Object {
	return optObject(m.obj, "game")
}

func (m MessageMedia) Story() *tlpack.Object {
	return optObject(m.obj, "story")
}

func (m MessageMedia) Get(name string) (tlpack.Value, bool) {
	return m.obj.Field(name)
}

type Document struct{ obj *tlpack.Object }

func DocumentOf(obj *tlpack.Object) (Document, bool) {
	if !resultIs(obj, "Document") {
		return Document{}, false
	}
	return Document{obj: obj}, true
}

func (d Document) Object() *tlpack.Object { return d.obj }

func (d Document) Kind() string {
	if d.obj == nil {
		return ""
	}
	return d.obj.Plan().Name
}

func (d Document) ID() (int64, bool)         { return optInt64(d.obj, "id") }
func (d Document) AccessHash() (int64, bool) { return optInt64(d.obj, "access_hash") }
func (d Document) Date() (int32, bool)       { return optInt32(d.obj, "date") }
func (d Document) Size() (int64, bool)       { return optInt64(d.obj, "size") }
func (d Document) MimeType() (string, bool)  { return optString(d.obj, "mime_type") }
func (d Document) DCID() (int32, bool)       { return optInt32(d.obj, "dc_id") }

func (d Document) FileReference() ([]byte, bool) {
	return optBytes(d.obj, "file_reference")
}

func (d Document) Thumbs() ([]tlpack.Value, bool) {
	return optList(d.obj, "thumbs")
}

func (d Document) Attributes() ([]tlpack.Value, bool) {
	return optList(d.obj, "attributes")
}

type Photo struct{ obj *tlpack.Object }

func PhotoOf(obj *tlpack.Object) (Photo, bool) {
	if !resultIs(obj, "Photo") {
		return Photo{}, false
	}
	return Photo{obj: obj}, true
}

func (p Photo) Object() *tlpack.Object { return p.obj }

func (p Photo) Kind() string {
	if p.obj == nil {
		return ""
	}
	return p.obj.Plan().Name
}

func (p Photo) ID() (int64, bool)         { return optInt64(p.obj, "id") }
func (p Photo) AccessHash() (int64, bool) { return optInt64(p.obj, "access_hash") }
func (p Photo) Date() (int32, bool)       { return optInt32(p.obj, "date") }
func (p Photo) DCID() (int32, bool)       { return optInt32(p.obj, "dc_id") }

func (p Photo) FileReference() ([]byte, bool) {
	return optBytes(p.obj, "file_reference")
}

func (p Photo) Sizes() ([]tlpack.Value, bool) {
	return optList(p.obj, "sizes")
}

func (p Photo) HasStickers() bool { return optBool(p.obj, "has_stickers") }
