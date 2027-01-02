package runtime

import (
	"bytes"
	"math"
	"math/bits"
	"strconv"
	"strings"

	"github.com/i-execute/GTG/tl"
)

type MessageKind uint8

const (
	KindUnknown MessageKind = iota
	KindText
	KindPhoto
	KindVideo
	KindAnimation
	KindSticker
	KindVoice
	KindVideoNote
	KindAudio
	KindDocument
	KindLocation
	KindVenue
	KindContact
	KindPoll
	KindDice
	KindGame
	KindStory
	KindWebPage
	KindService
)

func (x MessageKind) String() string {
	switch x {
	case KindText:
		return "text"
	case KindPhoto:
		return "photo"
	case KindVideo:
		return "video"
	case KindAnimation:
		return "animation"
	case KindSticker:
		return "sticker"
	case KindVoice:
		return "voice"
	case KindVideoNote:
		return "video_note"
	case KindAudio:
		return "audio"
	case KindDocument:
		return "document"
	case KindLocation:
		return "location"
	case KindVenue:
		return "venue"
	case KindContact:
		return "contact"
	case KindPoll:
		return "poll"
	case KindDice:
		return "dice"
	case KindGame:
		return "game"
	case KindStory:
		return "story"
	case KindWebPage:
		return "web_page"
	case KindService:
		return "service"
	default:
		return "unknown"
	}
}

func ParseMessageKind(value string) MessageKind {
	switch strings.ToLower(value) {
	case "text":
		return KindText
	case "photo":
		return KindPhoto
	case "video":
		return KindVideo
	case "animation":
		return KindAnimation
	case "sticker":
		return KindSticker
	case "voice":
		return KindVoice
	case "video_note", "videonote":
		return KindVideoNote
	case "audio":
		return KindAudio
	case "document":
		return KindDocument
	case "location":
		return KindLocation
	case "venue":
		return KindVenue
	case "contact":
		return KindContact
	case "poll":
		return KindPoll
	case "dice":
		return KindDice
	case "game":
		return KindGame
	case "story":
		return KindStory
	case "web_page", "webpage":
		return KindWebPage
	case "service":
		return KindService
	default:
		return KindUnknown
	}
}

type ReplyInfo struct {
	Unresolved      bool
	QuoteRich       []tl.Dynamic
	StoryID         int64
	ChecklistTaskID int64
	PollOption      []byte
	MessageID       int64
	PeerID          int64
	TopicID         int64
	QuotePosition   *int32
	QuoteEntities   []Entity
	Quote           Bytes
	Raw             []byte
}

type ForwardInfo struct {
	FromUser  *User
	FromChat  *Chat
	FromName  Bytes
	Date      int64
	Signature Bytes
	Raw       []byte
}

type PhotoSize struct {
	Raw              []byte
	Type             Bytes
	Width            int64
	Height           int64
	Size             int64
	ProgressiveSizes []int32
	Data             []byte
	FileID           Bytes
	Unique           Bytes
}

type PhotoMedia struct {
	ID            int64
	AccessHash    int64
	FileReference []byte
	Width         int64
	Height        int64
	HasSpoiler    bool
	Live          bool
	Clip          *DocumentMedia
	Sizes         []PhotoSize
	FileID        Bytes
	FileUniqueID  Bytes
}

type DocumentMedia struct {
	ID              int64
	AccessHash      int64
	FileReference   []byte
	MIME            Bytes
	Name            Bytes
	Size            int64
	Duration        int64
	DurationSeconds float64
	Width           int64
	Height          int64
	Title           Bytes
	Performer       Bytes
	Waveform        []byte
	Voice           bool
	Round           bool
	Animated        bool
	Sticker         bool
	StickerFormat   Bytes
	Emoji           bool
	HasSpoiler      bool
	FileID          Bytes
	FileUniqueID    Bytes
}

type LocationMedia struct {
	Latitude  float64
	Longitude float64
	Live      bool
	Heading   int64
	Period    int64
	Radius    int64
	Accuracy  float64
}

type VenueMedia struct {
	Location  LocationMedia
	Title     Bytes
	Address   Bytes
	Provider  Bytes
	VenueID   Bytes
	VenueType Bytes
}

type ContactMedia struct {
	Phone     Bytes
	FirstName Bytes
	LastName  Bytes
	VCard     Bytes
	UserID    int64
}

type PollAnswer struct {
	Text    Bytes
	Voters  int64
	Chosen  bool
	Correct bool
	Raw     []byte
}

type PollMedia struct {
	Question    Bytes
	Answers     []PollAnswer
	Multiple    bool
	Quiz        bool
	Anonymous   bool
	Closed      bool
	OpenPeriod  int64
	CloseDate   int64
	TotalVoters int64
	Source      tl.Dynamic
	Raw         []byte
}

type DiceMedia struct {
	Emoticon Bytes
	Value    int64
}

type WebPageMedia struct {
	ID          int64
	URL         Bytes
	Title       Bytes
	Description Bytes
	Source      tl.Dynamic
	Raw         []byte
}

type GameMedia struct {
	Title       Bytes
	Description Bytes
	Source      tl.Dynamic
	Raw         []byte
}

type StoryMedia struct {
	PeerID int64
	ID     int64
	Source tl.Dynamic
	Raw    []byte
}

type Media struct {
	Kind     MessageKind
	Raw      []byte
	Photo    *PhotoMedia
	Document *DocumentMedia
	Location *LocationMedia
	Venue    *VenueMedia
	Contact  *ContactMedia
	Poll     *PollMedia
	Dice     *DiceMedia
	WebPage  *WebPageMedia
	Game     *GameMedia
	Story    *StoryMedia
	Source   tl.Dynamic
}

func (x *Message) IsMedia() bool {
	if x == nil {
		return false
	}
	switch x.Kind {
	case KindPhoto, KindVideo, KindAnimation, KindSticker, KindVoice, KindVideoNote, KindAudio, KindDocument, KindLocation, KindVenue, KindContact, KindPoll, KindDice, KindGame, KindStory, KindWebPage:
		return true
	default:
		return false
	}
}

func (x *Message) documentMedia(kind MessageKind) *DocumentMedia {
	if x == nil || x.Kind != kind || x.Media == nil {
		return nil
	}
	return x.Media.Document
}

func (x *Message) Photo() *PhotoMedia {
	if x == nil || x.Kind != KindPhoto || x.Media == nil {
		return nil
	}
	return x.Media.Photo
}

func (x *Message) Sticker() *DocumentMedia   { return x.documentMedia(KindSticker) }
func (x *Message) Animation() *DocumentMedia { return x.documentMedia(KindAnimation) }
func (x *Message) Video() *DocumentMedia     { return x.documentMedia(KindVideo) }
func (x *Message) Voice() *DocumentMedia     { return x.documentMedia(KindVoice) }
func (x *Message) VideoNote() *DocumentMedia { return x.documentMedia(KindVideoNote) }
func (x *Message) Audio() *DocumentMedia     { return x.documentMedia(KindAudio) }
func (x *Message) Document() *DocumentMedia  { return x.documentMedia(KindDocument) }

func (x *Message) Location() *LocationMedia {
	if x == nil || x.Media == nil {
		return nil
	}
	if x.Kind == KindLocation {
		return x.Media.Location
	}
	if x.Kind == KindVenue && x.Media.Venue != nil {
		return &x.Media.Venue.Location
	}
	return nil
}

func (x *Message) Venue() *VenueMedia {
	if x == nil || x.Kind != KindVenue || x.Media == nil {
		return nil
	}
	return x.Media.Venue
}

func (x *Message) Contact() *ContactMedia {
	if x == nil || x.Kind != KindContact || x.Media == nil {
		return nil
	}
	return x.Media.Contact
}

func (x *Message) Poll() *PollMedia {
	if x == nil || x.Kind != KindPoll || x.Media == nil {
		return nil
	}
	return x.Media.Poll
}

func (x *Message) Dice() *DiceMedia {
	if x == nil || x.Kind != KindDice || x.Media == nil {
		return nil
	}
	return x.Media.Dice
}

func (x *Message) Game() *GameMedia {
	if x == nil || x.Kind != KindGame || x.Media == nil {
		return nil
	}
	return x.Media.Game
}

func (x *Message) Story() *StoryMedia {
	if x == nil || x.Kind != KindStory || x.Media == nil {
		return nil
	}
	return x.Media.Story
}

func (x *Message) WebPage() *WebPageMedia {
	if x == nil || x.Kind != KindWebPage || x.Media == nil {
		return nil
	}
	return x.Media.WebPage
}

func decodeBotEntities(data []byte, name string) []Entity {
	value, ok := objectField(data, name)
	if !ok {
		return nil
	}
	return decodeBotEntitiesValue(value)
}

func decodeBotEntitiesValue(value []byte) []Entity {
	if len(value) < 2 || value[0] != '[' {
		return nil
	}
	items := scanArray(value)
	if len(items) == 0 {
		return nil
	}
	result := make([]Entity, 0, len(items))
	for _, item := range items {
		entity := Entity{Raw: append([]byte(nil), item...)}
		const (
			fieldKind uint16 = 1 << iota
			fieldOffset
			fieldLength
			fieldURL
			fieldLanguage
			fieldEmoji
			fieldUser
			fieldUnix
			fieldDateFormat
		)
		var seen uint16
		visitObjectFields(item, func(key, raw []byte) {
			var bit uint16
			switch string(key) {
			case "type":
				bit = fieldKind
			case "offset":
				bit = fieldOffset
			case "length":
				bit = fieldLength
			case "url":
				bit = fieldURL
			case "language":
				bit = fieldLanguage
			case "custom_emoji_id":
				bit = fieldEmoji
			case "unix_time":
				bit = fieldUnix
			case "date_time_format":
				bit = fieldDateFormat
			case "user":
				bit = fieldUser
			default:
				return
			}
			if seen&bit != 0 {
				return
			}
			seen |= bit
			switch bit {
			case fieldKind:
				entity.Type = rawString(raw).String()
			case fieldOffset:
				n, _ := integer(raw)
				entity.Offset = int(n)
			case fieldLength:
				n, _ := integer(raw)
				entity.Length = int(n)
			case fieldURL:
				entity.URL = rawString(raw).String()
			case fieldLanguage:
				entity.Language = rawString(raw).String()
			case fieldEmoji:
				entity.CustomEmojiID = rawString(raw).String()
			case fieldUnix:
				if n, ok := integer(raw); ok {
					entity.UnixTime = &n
				}
			case fieldDateFormat:
				entity.DateTimeFormat = rawString(raw).String()
			case fieldUser:
				u := decodeUser(raw)
				if u.ID != 0 {
					entity.User = &u
				}
			}
		})
		result = append(result, entity)
	}
	return result
}

func scanArray(data []byte) [][]byte {
	index := skipSpace(data, 0)
	if index >= len(data) || data[index] != '[' {
		return nil
	}
	index++
	var result [][]byte
	for {
		index = skipSpace(data, index)
		if index >= len(data) || data[index] == ']' {
			return result
		}
		end, ok := scanValue(data, index)
		if !ok {
			return result
		}
		result = append(result, data[index:end])
		index = skipSpace(data, end)
		if index < len(data) && data[index] == ',' {
			index++
		}
	}
}

func parseFloat(data []byte) (float64, bool) {
	value, ok := integer(data)
	if ok {
		return float64(value), true
	}
	parsed, err := strconv.ParseFloat(string(data), 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func decodeBotReply(data []byte) *ReplyInfo {
	value, ok := objectField(data, "reply_to_message")
	if !ok {
		return nil
	}
	quote, _ := objectField(data, "quote")
	return decodeBotReplyValue(value, quote)
}

func decodeBotReplyValue(value, quote []byte) *ReplyInfo {
	result := &ReplyInfo{Raw: append([]byte(nil), value...)}
	if identifier, ok := objectField(value, "message_id"); ok {
		result.MessageID, _ = integer(identifier)
	}
	if topic, ok := objectField(value, "is_topic_message"); ok && bytes.Equal(topic, []byte("true")) {
		result.TopicID, _ = integer(mustField(value, "message_thread_id"))
	}
	if len(quote) > 0 {
		result.Quote = stringField(quote, "text")
		result.QuoteEntities = decodeBotEntities(quote, "entities")
		if n, ok := integer(mustField(quote, "position")); ok && n >= 0 && n <= math.MaxInt32 {
			p := int32(n)
			result.QuotePosition = &p
		}
	}
	return result
}

func decodeBotForward(data []byte) *ForwardInfo {
	value, ok := objectField(data, "forward_origin")
	if !ok {
		return nil
	}
	return decodeBotForwardValue(value)
}

func decodeBotForwardValue(value []byte) *ForwardInfo {
	result := &ForwardInfo{Raw: append([]byte(nil), value...)}
	if date, ok := objectField(value, "date"); ok {
		result.Date, _ = integer(date)
	}
	result.Signature = stringField(value, "author_signature")
	if sender, ok := objectField(value, "sender_user"); ok {
		user := decodeUser(sender)
		if user.ID != 0 {
			result.FromUser = &user
		}
	}
	if name := stringField(value, "sender_user_name"); len(name) > 0 {
		result.FromName = name
	}
	if sender, ok := objectField(value, "sender_chat"); ok {
		chat := decodeChat(sender)
		if chat.ID != 0 {
			result.FromChat = &chat
		}
	}
	if chat, ok := objectField(value, "chat"); ok {
		decoded := decodeChat(chat)
		if decoded.ID != 0 {
			result.FromChat = &decoded
		}
	}
	return result
}

func largerPhotoSize(next, best PhotoSize) bool {
	nextValid, bestValid := next.Width > 0 && next.Height > 0, best.Width > 0 && best.Height > 0
	if nextValid != bestValid {
		return nextValid
	}
	if nextValid {
		ah, al := bits.Mul64(uint64(next.Width), uint64(next.Height))
		bh, bl := bits.Mul64(uint64(best.Width), uint64(best.Height))
		if ah != bh {
			return ah > bh
		}
		if al != bl {
			return al > bl
		}
	}
	return next.Size > best.Size
}
func decodeBotPhotoSizes(data []byte) *PhotoMedia {
	value, ok := objectField(data, "photo")
	if !ok || len(value) < 2 || value[0] != '[' {
		return nil
	}
	items := scanArray(value)
	result := &PhotoMedia{}
	var best PhotoSize
	haveBest := false
	for _, item := range items {
		size := PhotoSize{Raw: item}
		size.Type = stringField(item, "type")
		if width, ok := objectField(item, "width"); ok {
			size.Width, _ = integer(width)
		}
		if height, ok := objectField(item, "height"); ok {
			size.Height, _ = integer(height)
		}
		if sizeValue, ok := objectField(item, "file_size"); ok {
			size.Size, _ = integer(sizeValue)
		}
		size.FileID = stringField(item, "file_id")
		size.Unique = stringField(item, "file_unique_id")
		nextID, bestID := len(size.FileID) > 0, len(best.FileID) > 0
		if !haveBest || nextID && !bestID || nextID == bestID && largerPhotoSize(size, best) {
			haveBest, best = true, size
			result.FileID = size.FileID
			result.FileUniqueID = size.Unique
			result.Width = size.Width
			result.Height = size.Height
		}
		result.Sizes = append(result.Sizes, size)
	}
	if len(result.Sizes) == 0 {
		return nil
	}
	return result
}

func decodeBotDocumentMedia(data []byte, kind MessageKind) *DocumentMedia {
	result := &DocumentMedia{
		FileID:       stringField(data, "file_id"),
		FileUniqueID: stringField(data, "file_unique_id"),
		MIME:         stringField(data, "mime_type"),
		Name:         stringField(data, "file_name"),
	}
	if width, ok := objectField(data, "width"); ok {
		result.Width, _ = integer(width)
	}
	if height, ok := objectField(data, "height"); ok {
		result.Height, _ = integer(height)
	}
	if duration, ok := objectField(data, "duration"); ok {
		result.Duration, _ = integer(duration)
		result.DurationSeconds = float64(result.Duration)
	}
	if size, ok := objectField(data, "file_size"); ok {
		result.Size, _ = integer(size)
	}
	result.Title = stringField(data, "title")
	result.Performer = stringField(data, "performer")
	switch kind {
	case KindSticker:
		result.Sticker = true
		if emoji := stringField(data, "custom_emoji_id"); len(emoji) > 0 {
			result.Emoji = true
			result.StickerFormat = Bytes([]byte("emoji"))
		} else if animated, ok := objectField(data, "is_animated"); ok && bytes.Equal(animated, []byte("true")) {
			result.StickerFormat = Bytes([]byte("animated"))
			result.Animated = true
		} else if video, ok := objectField(data, "is_video"); ok && bytes.Equal(video, []byte("true")) {
			result.StickerFormat = Bytes([]byte("video"))
		} else {
			result.StickerFormat = Bytes([]byte("static"))
		}
		if bytes.Equal(result.StickerFormat, []byte("animated")) {
			result.Animated = true
		}
	case KindAnimation:
		result.Animated = true
	case KindVoice:
		result.Voice = true
	case KindVideoNote:
		result.Round = true
	}
	return result
}

func validCoordinates(lat, lon float64) bool {
	return lat >= -90 && lat <= 90 && lon >= -180 && lon <= 180
}

func decodeBotLocation(data []byte) (LocationMedia, bool) {
	lat, latOK := parseFloat(mustField(data, "latitude"))
	lon, lonOK := parseFloat(mustField(data, "longitude"))
	if !latOK || !lonOK || !validCoordinates(lat, lon) {
		return LocationMedia{}, false
	}
	result := LocationMedia{Latitude: lat, Longitude: lon}
	if period, ok := objectField(data, "live_period"); ok {
		result.Period, _ = integer(period)
		if result.Period > 0 {
			result.Live = true
		}
	}
	if heading, ok := objectField(data, "heading"); ok {
		result.Heading, _ = integer(heading)
	}
	if radius, ok := objectField(data, "proximity_alert_radius"); ok {
		result.Radius, _ = integer(radius)
	}
	if accuracy, ok := objectField(data, "horizontal_accuracy"); ok {
		result.Accuracy, _ = parseFloat(accuracy)
	}
	return result, true
}

func decodeBotMedia(message *Message, data []byte) bool {
	if value, ok := message.botField("sticker"); ok {
		message.Kind = KindSticker
		message.Media = &Media{Kind: KindSticker, Document: decodeBotDocumentMedia(value, KindSticker), Raw: value}
		return true
	}
	if value, ok := message.botField("animation"); ok {
		message.Kind = KindAnimation
		message.Media = &Media{Kind: KindAnimation, Document: decodeBotDocumentMedia(value, KindAnimation), Raw: value}
		return true
	}
	if live, ok := message.botField("live_photo"); ok && len(live) > 0 && live[0] == '{' {
		photo := decodeBotPhotoSizes(data)
		if photo == nil {
			photo = decodeBotPhotoSizes(live)
		}
		if photo == nil {
			photo = &PhotoMedia{}
		}
		clip := decodeBotDocumentMedia(live, KindVideo)
		if len(clip.FileID) > 0 {
			photo.Clip = clip
		}
		photo.Live = true
		message.Kind = KindPhoto
		message.Media = &Media{Kind: KindPhoto, Photo: photo, Raw: live}
		return true
	}
	if value, ok := message.botField("photo"); ok {
		if photo := decodeBotPhotoSizes(data); photo != nil {
			message.Kind = KindPhoto
			message.Media = &Media{Kind: KindPhoto, Photo: photo, Raw: value}
			return true
		}
	}
	if value, ok := message.botField("video"); ok {
		message.Kind = KindVideo
		message.Media = &Media{Kind: KindVideo, Document: decodeBotDocumentMedia(value, KindVideo), Raw: value}
		return true
	}
	if value, ok := message.botField("voice"); ok {
		message.Kind = KindVoice
		message.Media = &Media{Kind: KindVoice, Document: decodeBotDocumentMedia(value, KindVoice), Raw: value}
		return true
	}
	if value, ok := message.botField("video_note"); ok {
		message.Kind = KindVideoNote
		media := decodeBotDocumentMedia(value, KindVideoNote)
		media.Round = true
		if media.Width == 0 {
			media.Width, _ = integer(mustField(value, "length"))
		}
		message.Media = &Media{Kind: KindVideoNote, Document: media, Raw: value}
		return true
	}
	if value, ok := message.botField("audio"); ok {
		message.Kind = KindAudio
		message.Media = &Media{Kind: KindAudio, Document: decodeBotDocumentMedia(value, KindAudio), Raw: value}
		return true
	}
	if value, ok := message.botField("document"); ok {
		message.Kind = KindDocument
		message.Media = &Media{Kind: KindDocument, Document: decodeBotDocumentMedia(value, KindDocument), Raw: value}
		return true
	}
	if value, ok := message.botField("venue"); ok {
		venue := &VenueMedia{
			Title:     stringField(value, "title"),
			Address:   stringField(value, "address"),
			Provider:  stringField(value, "provider"),
			VenueID:   stringField(value, "venue_id"),
			VenueType: stringField(value, "venue_type"),
		}
		location, valid := decodeBotLocation(mustField(value, "location"))
		if !valid {
			return false
		}
		venue.Location = location
		message.Kind = KindVenue
		message.Media = &Media{Kind: KindVenue, Venue: venue, Raw: value}
		return true
	}
	if value, ok := message.botField("location"); ok {
		location, valid := decodeBotLocation(value)
		if !valid {
			return false
		}
		message.Kind = KindLocation
		message.Media = &Media{Kind: KindLocation, Location: &location, Raw: value}
		return true
	}
	if value, ok := message.botField("contact"); ok {
		contact := &ContactMedia{
			Phone:     stringField(value, "phone_number"),
			FirstName: stringField(value, "first_name"),
			LastName:  stringField(value, "last_name"),
			VCard:     stringField(value, "vcard"),
		}
		if identifier, ok := objectField(value, "user_id"); ok {
			contact.UserID, _ = integer(identifier)
		}
		message.Kind = KindContact
		message.Media = &Media{Kind: KindContact, Contact: contact, Raw: value}
		return true
	}
	if value, ok := message.botField("poll"); ok {
		poll := &PollMedia{Raw: append([]byte(nil), value...)}
		poll.Question = stringField(value, "question")
		if description := stringField(value, "description"); description != nil {
			message.Caption = description
			message.CaptionEntities = decodeBotEntities(value, "description_entities")
		}
		poll.Quiz = stringField(value, "type").Equal("quiz")
		if multiple, ok := objectField(value, "allows_multiple_answers"); ok {
			poll.Multiple = bytes.Equal(multiple, []byte("true"))
		}
		if anonymous, ok := objectField(value, "is_anonymous"); ok {
			poll.Anonymous = bytes.Equal(anonymous, []byte("true"))
		}
		if closed, ok := objectField(value, "is_closed"); ok {
			poll.Closed = bytes.Equal(closed, []byte("true"))
		}
		if period, ok := objectField(value, "open_period"); ok {
			poll.OpenPeriod, _ = integer(period)
		}
		if date, ok := objectField(value, "close_date"); ok {
			poll.CloseDate, _ = integer(date)
		}
		if options, ok := objectField(value, "options"); ok {
			for _, item := range scanArray(options) {
				answer := PollAnswer{Raw: append([]byte(nil), item...), Text: stringField(item, "text")}
				if voters, ok := objectField(item, "voter_count"); ok {
					answer.Voters, _ = integer(voters)
				}
				poll.Answers = append(poll.Answers, answer)
			}
		}
		setCorrect := func(raw []byte) {
			if index, ok := integer(raw); ok && index >= 0 && index < int64(len(poll.Answers)) {
				poll.Answers[index].Correct = true
			}
		}
		if ids, ok := objectField(value, "correct_option_ids"); ok {
			for _, v := range scanArray(ids) {
				setCorrect(v)
			}
		} else if id, ok := objectField(value, "correct_option_id"); ok {
			setCorrect(id)
		}
		if total, ok := objectField(value, "total_voter_count"); ok {
			poll.TotalVoters, _ = integer(total)
		}
		message.Kind = KindPoll
		message.Media = &Media{Kind: KindPoll, Poll: poll, Raw: value}
		return true
	}
	if value, ok := message.botField("dice"); ok {
		dice := &DiceMedia{Emoticon: stringField(value, "emoji")}
		if val, ok := objectField(value, "value"); ok {
			dice.Value, _ = integer(val)
		}
		message.Kind = KindDice
		message.Media = &Media{Kind: KindDice, Dice: dice, Raw: value}
		return true
	}
	if value, ok := message.botField("game"); ok {
		game := &GameMedia{Title: stringField(value, "title"), Description: stringField(value, "description"), Raw: append([]byte(nil), value...)}
		message.Kind = KindGame
		message.Media = &Media{Kind: KindGame, Game: game, Raw: value}
		return true
	}
	if value, ok := message.botField("story"); ok {
		story := &StoryMedia{Raw: append([]byte(nil), value...)}
		if identifier, ok := objectField(value, "id"); ok {
			story.ID, _ = integer(identifier)
		} else if id, ok := objectField(value, "story_id"); ok {
			story.ID, _ = integer(id)
		}
		if ch, ok := objectField(value, "chat"); ok {
			story.PeerID = decodeChat(ch).ID
		}
		message.Kind = KindStory
		message.Media = &Media{Kind: KindStory, Story: story, Raw: value}
		return true
	}
	return false
}

func mustField(data []byte, name string) []byte {
	value, ok := objectField(data, name)
	if !ok {
		return nil
	}
	return value
}

// Attrs already indexes the message for public dynamic access. Skip scanning
// the raw JSON for absent fields, preserving its original slices for hits.
func (m *Message) botField(name string) ([]byte, bool) {
	if m.Attrs != nil {
		if _, ok := m.Attrs[name]; !ok {
			return nil, false
		}
	}
	return objectField(m.Raw, name)
}

var botMediaMarkers = map[string]struct{}{
	"sticker": {}, "animation": {}, "photo": {}, "live_photo": {}, "video": {}, "voice": {}, "video_note": {},
	"audio": {}, "document": {}, "venue": {}, "location": {}, "contact": {}, "poll": {},
	"dice": {}, "game": {}, "story": {},
}

var botServiceMarkers = map[string]struct{}{
	"new_chat_members": {}, "left_chat_member": {}, "new_chat_title": {}, "new_chat_photo": {}, "delete_chat_photo": {},
	"group_chat_created": {}, "supergroup_chat_created": {}, "channel_chat_created": {}, "migrate_from_chat_id": {},
	"migrate_to_chat_id": {}, "pinned_message": {}, "invoice": {}, "successful_payment": {}, "connected_website": {},
	"write_access_allowed": {}, "forum_topic_created": {}, "forum_topic_edited": {}, "forum_topic_closed": {},
	"forum_topic_reopened": {}, "video_chat_started": {}, "video_chat_ended": {}, "video_chat_participants_invited": {},
	"video_chat_scheduled": {}, "message_auto_delete_timer_changed": {}, "proximity_alert_triggered": {},
	"chat_background_set": {}, "gift": {}, "giveaway_created": {}, "giveaway_completed": {}, "giveaway_winners": {},
	"boost_added": {}, "shared": {}, "chat_shared": {}, "users_shared": {}, "checklist": {}, "checklist_tasks_added": {},
	"checklist_tasks_done": {}, "general_forum_topic_hidden": {}, "general_forum_topic_unhidden": {},
	"paid_message_price_changed": {}, "paid_messages_waived": {}, "direct_message_price_changed": {},
	"rich_message": {}, "widget": {}, "ton_wallet_transfer": {}, "unique_gift": {}, "gift_upgrade_sent": {},
}

func decodeBotService(message *Message) bool {
	if message.Attrs != nil {
		for key := range message.Attrs {
			if _, ok := botServiceMarkers[key]; ok {
				return true
			}
		}
		return false
	}
	for marker := range botServiceMarkers {
		if _, ok := message.botField(marker); ok {
			return true
		}
	}
	return false
}

func applyBotMedia(message *Message, data []byte) {
	if date, ok := objectField(data, "date"); ok {
		message.Date, _ = integer(date)
	}
	if from, ok := objectField(data, "from"); ok {
		value := decodeUser(from)
		if value.ID != 0 {
			message.From = &value
		}
	}
	message.Text = stringField(data, "text")
	message.Caption = stringField(data, "caption")
	message.Entities = decodeBotEntities(data, "entities")
	message.CaptionEntities = decodeBotEntities(data, "caption_entities")
	message.Reply = decodeBotReply(data)
	message.Forward = decodeBotForward(data)
	if grouped, ok := objectField(data, "media_group_id"); ok {
		if len(grouped) > 1 && grouped[0] == '"' {
			message.GroupedID, _ = strconv.ParseInt(string(grouped[1:len(grouped)-1]), 10, 64)
		}
	}
	if spoiler, ok := objectField(data, "has_media_spoiler"); ok {
		message.HasSpoiler = bytes.Equal(spoiler, []byte("true"))
	}
	if decodeBotService(message) {
		message.Kind = KindService
		return
	}
	if decodeBotMedia(message, data) {
		if message.Kind == KindPhoto && message.Media != nil && message.Media.Photo != nil && message.HasSpoiler {
			message.Media.Photo.HasSpoiler = true
		}
		if message.Media != nil && message.Media.Document != nil && message.HasSpoiler {
			message.Media.Document.HasSpoiler = true
		}
		return
	}
	if _, ok := objectField(data, "text"); ok {
		message.Kind = KindText
		return
	}
	message.Kind = KindUnknown
}

func dynamicList(value any) []tl.Dynamic {
	switch typed := value.(type) {
	case []tl.Dynamic:
		return typed
	case []any:
		result := make([]tl.Dynamic, 0, len(typed))
		for _, item := range typed {
			if dynamic, ok := item.(tl.Dynamic); ok {
				result = append(result, dynamic)
			}
		}
		return result
	default:
		return nil
	}
}

func dynamicString(value any) string {
	text, _ := value.(string)
	return text
}

func dynamicBytes(value any) []byte {
	data, _ := value.([]byte)
	return append([]byte(nil), data...)
}

func dynamicBool(value any) bool {
	yes, _ := value.(bool)
	return yes
}

func dynamicFloat(value any) float64 {
	switch typed := value.(type) {
	case float64:
		return typed
	case float32:
		return float64(typed)
	case int64:
		return float64(typed)
	case int32:
		return float64(typed)
	case int:
		return float64(typed)
	default:
		return 0
	}
}

func dynamicOptionalInt64(fields map[string]any, name string) (int64, bool) {
	value, ok := fields[name]
	if !ok {
		return 0, false
	}
	return dynamicInt64(value)
}

func decodeMTProtoEntities(value any) []Entity {
	items := dynamicList(value)
	if len(items) == 0 {
		return nil
	}
	result := make([]Entity, 0, len(items))
	for _, item := range items {
		typ, mapped := mtEntityName(item.Name)
		entity := Entity{Type: typ}
		if entity.Type == "blockquote" && dynamicBool(item.Fields["collapsed"]) {
			entity.Type = "expandable_blockquote"
		}
		if offset, ok := dynamicOptionalInt64(item.Fields, "offset"); ok {
			entity.Offset = int(offset)
		}
		if length, ok := dynamicOptionalInt64(item.Fields, "length"); ok {
			entity.Length = int(length)
		}
		if entity.Type == "date_time" {
			if n, ok := dynamicOptionalInt64(item.Fields, "date"); ok {
				if fmt, ok := decodeDateTime(item); ok {
					entity.UnixTime, entity.DateTimeFormat = &n, fmt
				}
			}
		}
		entity.URL = dynamicString(item.Fields["url"])
		entity.Language = dynamicString(item.Fields["language"])
		if custom, ok := dynamicOptionalInt64(item.Fields, "document_id"); ok {
			entity.CustomEmojiID = strconv.FormatInt(custom, 10)
		}
		if peer, ok := item.Fields["user_id"]; ok {
			if identifier, ok := dynamicInt64(peer); ok {
				user := User{ID: identifier}
				entity.User = &user
			}
		}
		entity.retainNativeFields(item, mapped)
		result = append(result, entity)
	}
	return result
}

func mtEntityName(name string) (string, bool) {
	switch name {
	case "messageEntityMention":
		return "mention", true
	case "messageEntityHashtag":
		return "hashtag", true
	case "messageEntityCashtag":
		return "cashtag", true
	case "messageEntityBotCommand":
		return "bot_command", true
	case "messageEntityUrl":
		return "url", true
	case "messageEntityEmail":
		return "email", true
	case "messageEntityPhoneNumber":
		return "phone_number", true
	case "messageEntityBold":
		return "bold", true
	case "messageEntityItalic":
		return "italic", true
	case "messageEntityUnderline":
		return "underline", true
	case "messageEntityStrike":
		return "strike", true
	case "messageEntityPhone":
		return "phone_number", true
	case "messageEntitySpoiler":
		return "spoiler", true
	case "messageEntityCode":
		return "code", true
	case "messageEntityPre":
		return "pre", true
	case "messageEntityTextUrl":
		return "text_link", true
	case "messageEntityTextMention", "messageEntityMentionName":
		return "text_mention", true
	case "messageEntityCustomEmoji":
		return "custom_emoji", true
	case "messageEntityFormattedDate":
		return "date_time", true
	case "messageEntityBankCard":
		return "bank_card_number", true
	case "messageEntityTonAddress":
		return "ton_address", true
	case "messageEntityBlockquote":
		return "blockquote", true
	default:
		trimmed := strings.TrimPrefix(name, "messageEntity")
		if trimmed == "" {
			return "unknown", false
		}
		return strings.ToLower(trimmed[:1]) + trimmed[1:], false
	}
}

func decodeMTProtoReply(value any) *ReplyInfo {
	header, ok := value.(tl.Dynamic)
	if !ok {
		return nil
	}
	if header.Name == "messageReplyStoryHeader" {
		return &ReplyInfo{StoryID: mustInt64(header.Fields["story_id"]), PeerID: dynamicChat(header.Fields["peer"]).ID}
	}
	result := &ReplyInfo{}
	result.ChecklistTaskID, _ = dynamicOptionalInt64(header.Fields, "todo_item_id")
	result.PollOption = dynamicBytes(header.Fields["poll_option"])
	if identifier, ok := dynamicOptionalInt64(header.Fields, "reply_to_msg_id"); ok {
		result.MessageID = identifier
	}
	if peer, ok := header.Fields["reply_to_peer_id"]; ok {
		result.PeerID = dynamicChat(peer).ID
		if result.PeerID == 0 {
			result.Unresolved = true
		}
	}
	if dynamicBool(header.Fields["forum_topic"]) {
		result.TopicID = mustInt64(header.Fields["reply_to_top_id"])
	}
	if n, ok := dynamicOptionalInt64(header.Fields, "quote_offset"); ok && n >= 0 && n <= math.MaxInt32 {
		p := int32(n)
		result.QuotePosition = &p
	}
	if raw, present := header.Fields["quote_rich"]; present {
		switch list := raw.(type) {
		case []any:
			result.QuoteRich = make([]tl.Dynamic, 0, len(list))
			for _, item := range list {
				node, ok := item.(tl.Dynamic)
				if !ok || node.Name == "" {
					result.Unresolved = true
					break
				}
				result.QuoteRich = append(result.QuoteRich, node)
			}
		case []tl.Dynamic:
			result.QuoteRich = list
		default:
			result.Unresolved = true
		}
	}
	result.QuoteEntities = decodeMTProtoEntities(header.Fields["quote_entities"])
	if quote := dynamicString(header.Fields["quote_text"]); quote != "" {
		result.Quote = telegramText(quote)
	}
	if result.MessageID == 0 && result.Quote == nil && result.ChecklistTaskID == 0 && len(result.PollOption) == 0 && result.QuoteRich == nil && !result.Unresolved {
		return nil
	}
	return result
}

func decodeMTProtoForward(value any) *ForwardInfo {
	header, ok := value.(tl.Dynamic)
	if !ok {
		return nil
	}
	result := &ForwardInfo{}
	if date, ok := dynamicOptionalInt64(header.Fields, "date"); ok {
		result.Date = date
	}
	if author := dynamicString(header.Fields["post_author"]); author != "" {
		result.Signature = telegramText(author)
	}
	if name := dynamicString(header.Fields["from_name"]); name != "" {
		result.FromName = telegramText(name)
	}
	if peer, ok := header.Fields["from_id"]; ok {
		chat := dynamicChat(peer)
		if chat.ID != 0 {
			if chat.Type.Equal("private") {
				user := User{ID: chat.ID}
				result.FromUser = &user
			} else {
				result.FromChat = &chat
			}
		}
	}
	if result.Date == 0 && result.FromUser == nil && result.FromChat == nil && result.FromName == nil {
		return nil
	}
	return result
}

func decodeMTProtoPhoto(media tl.Dynamic) *PhotoMedia {
	result := &PhotoMedia{HasSpoiler: dynamicBool(media.Fields["spoiler"]), Live: dynamicBool(media.Fields["live_photo"])}
	if clip, ok := media.Fields["video"].(tl.Dynamic); ok && clip.Name == "document" {
		result.Live = true
		_, result.Clip = decodeMTProtoDocument(tl.Dynamic{Name: "messageMediaDocument", Fields: map[string]any{"video": true, "document": clip}})
	}
	photo, ok := media.Fields["photo"].(tl.Dynamic)
	if !ok {
		return result
	}
	result.ID, _ = dynamicInt64(photo.Fields["id"])
	result.AccessHash, _ = dynamicInt64(photo.Fields["access_hash"])
	result.FileReference = dynamicBytes(photo.Fields["file_reference"])
	var best PhotoSize
	for _, item := range dynamicList(photo.Fields["sizes"]) {
		size := PhotoSize{Type: telegramText(dynamicString(item.Fields["type"]))}
		if width, ok := dynamicOptionalInt64(item.Fields, "w"); ok {
			size.Width = width
		}
		if height, ok := dynamicOptionalInt64(item.Fields, "h"); ok {
			size.Height = height
		}
		if value, ok := dynamicOptionalInt64(item.Fields, "size"); ok {
			size.Size = value
		}
		if data, present := item.Fields["bytes"]; present {
			size.Data = dynamicBytes(data)
			if item.Name == "photoCachedSize" {
				size.Size = int64(len(size.Data))
			}
		}
		if steps, present := item.Fields["sizes"]; present {
			appendStep := func(v int32) {
				size.ProgressiveSizes = append(size.ProgressiveSizes, v)
				if int64(v) > size.Size {
					size.Size = int64(v)
				}
			}
			switch v := steps.(type) {
			case []any:
				for _, step := range v {
					if n, ok := dynamicInt64(step); ok && n >= 0 && n <= math.MaxInt32 {
						appendStep(int32(n))
					}
				}
			case []int32:
				for _, step := range v {
					if step >= 0 {
						appendStep(step)
					}
				}
			}
		}
		if size.Width > 0 && size.Height > 0 && largerPhotoSize(size, best) {
			best = size
			result.Width = size.Width
			result.Height = size.Height
		}
		result.Sizes = append(result.Sizes, size)
	}
	return result
}

func decodeMTProtoDocument(media tl.Dynamic) (MessageKind, *DocumentMedia) {
	document, ok := media.Fields["document"].(tl.Dynamic)
	if !ok {
		return KindUnknown, nil
	}
	result := &DocumentMedia{
		ID:            mustInt64(document.Fields["id"]),
		AccessHash:    mustInt64(document.Fields["access_hash"]),
		FileReference: dynamicBytes(document.Fields["file_reference"]),
		MIME:          telegramText(dynamicString(document.Fields["mime_type"])),
		Size:          mustInt64(document.Fields["size"]),
	}
	voiceFlag := dynamicBool(media.Fields["voice"])
	roundFlag := dynamicBool(media.Fields["round"])
	videoFlag := dynamicBool(media.Fields["video"])
	result.HasSpoiler = dynamicBool(media.Fields["spoiler"])
	var hasSticker, hasAnimated, hasCustomEmoji bool
	var audioDuration, width, height int64
	var videoDuration float64
	var hasAudio, hasVideo bool
	var audioVoice, audioRound bool
	for _, attribute := range dynamicList(document.Fields["attributes"]) {
		switch attribute.Name {
		case "documentAttributeFilename":
			result.Name = telegramText(dynamicString(attribute.Fields["file_name"]))
		case "documentAttributeAudio":
			hasAudio = true
			audioDuration = mustInt64(attribute.Fields["duration"])
			audioVoice = dynamicBool(attribute.Fields["voice"])
			result.Title = telegramText(dynamicString(attribute.Fields["title"]))
			result.Performer = telegramText(dynamicString(attribute.Fields["performer"]))
			if waveform, ok := attribute.Fields["waveform"]; ok {
				result.Waveform = dynamicBytes(waveform)
			}
		case "documentAttributeVideo":
			hasVideo = true
			videoDuration = dynamicFloat(attribute.Fields["duration"])
			if videoDuration < 0 || math.IsNaN(videoDuration) || math.IsInf(videoDuration, 0) {
				videoDuration = 0
			}
			width = mustInt64(attribute.Fields["w"])
			height = mustInt64(attribute.Fields["h"])
			audioRound = dynamicBool(attribute.Fields["round_message"])
		case "documentAttributeAnimated":
			hasAnimated = true
		case "documentAttributeSticker":
			hasSticker = true
		case "documentAttributeCustomEmoji":
			hasCustomEmoji = true
		}
	}
	result.Width, result.Height = width, height
	if hasVideo {
		result.DurationSeconds = videoDuration
		if videoDuration >= float64(math.MaxInt64) {
			result.Duration = math.MaxInt64
		} else {
			result.Duration = int64(videoDuration)
		}
	} else if hasAudio {
		result.Duration, result.DurationSeconds = audioDuration, float64(audioDuration)
	}
	mime := strings.ToLower(string(result.MIME))
	switch {
	case hasCustomEmoji:
		result.Sticker = true
		result.Emoji = true
		result.StickerFormat = Bytes([]byte("emoji"))
		result.Animated = true
		return KindSticker, result
	case hasSticker:
		result.Sticker = true
		switch {
		case hasAnimated || strings.Contains(mime, "tgs"):
			result.StickerFormat = Bytes([]byte("animated"))
			result.Animated = true
		case strings.Contains(mime, "webm") || width > 0 && videoDuration > 0 && !audioRound && strings.Contains(mime, "video"):
			result.StickerFormat = Bytes([]byte("video"))
		default:
			result.StickerFormat = Bytes([]byte("static"))
		}
		return KindSticker, result
	case voiceFlag || audioVoice:
		result.Voice = true
		result.Duration, result.DurationSeconds = audioDuration, float64(audioDuration)
		return KindVoice, result
	case roundFlag || audioRound:
		result.Round = true
		return KindVideoNote, result
	case hasAnimated:
		result.Animated = true
		return KindAnimation, result
	case hasVideo || videoFlag:
		return KindVideo, result
	case hasAudio:
		return KindAudio, result
	default:
		return KindDocument, result
	}
}

func mustInt64(value any) int64 {
	result, _ := dynamicInt64(value)
	return result
}

func mtLocation(raw any) (LocationMedia, bool) {
	geo, ok := raw.(tl.Dynamic)
	if !ok || geo.Name != "geoPoint" {
		return LocationMedia{}, false
	}
	lat, latOK := geo.Fields["lat"].(float64)
	lon, lonOK := geo.Fields["long"].(float64)
	if !latOK || !lonOK || !validCoordinates(lat, lon) {
		return LocationMedia{}, false
	}
	point := LocationMedia{Latitude: lat, Longitude: lon}
	if radius, exists := dynamicOptionalInt64(geo.Fields, "accuracy_radius"); exists {
		point.Accuracy = float64(radius)
	}
	return point, true
}

func decodeMTProtoMedia(message *Message, media tl.Dynamic) {
	message.Media = &Media{Source: media}
	switch media.Name {
	case "messageMediaPhoto":
		message.Media.Kind = KindPhoto
		message.Media.Photo = decodeMTProtoPhoto(media)
		message.Kind = KindPhoto
	case "messageMediaDocument":
		kind, document := decodeMTProtoDocument(media)
		message.Media.Kind = kind
		message.Media.Document = document
		message.Kind = kind
		if kind == KindUnknown && document == nil {
			message.Kind = KindUnknown
		}
	case "messageMediaGeo", "messageMediaGeoLive":
		location, ok := mtLocation(media.Fields["geo"])
		if !ok {
			message.Kind = KindUnknown
			break
		}
		location.Live = media.Name == "messageMediaGeoLive"
		if heading, ok := dynamicOptionalInt64(media.Fields, "heading"); ok {
			location.Heading = heading
		}
		if period, ok := dynamicOptionalInt64(media.Fields, "period"); ok {
			location.Period = period
		}
		if radius, ok := dynamicOptionalInt64(media.Fields, "proximity_notification_radius"); ok {
			location.Radius = radius
		}
		message.Media.Location = &location
		message.Kind = KindLocation
	case "messageMediaVenue":
		venue := &VenueMedia{
			Title:     telegramText(dynamicString(media.Fields["title"])),
			Address:   telegramText(dynamicString(media.Fields["address"])),
			Provider:  telegramText(dynamicString(media.Fields["provider"])),
			VenueID:   telegramText(dynamicString(media.Fields["venue_id"])),
			VenueType: telegramText(dynamicString(media.Fields["venue_type"])),
		}
		var ok bool
		venue.Location, ok = mtLocation(media.Fields["geo"])
		if !ok {
			message.Kind = KindUnknown
			break
		}
		message.Media.Venue = venue
		message.Kind = KindVenue
	case "messageMediaContact":
		contact := &ContactMedia{
			Phone:     telegramText(dynamicString(media.Fields["phone_number"])),
			FirstName: telegramText(dynamicString(media.Fields["first_name"])),
			LastName:  telegramText(dynamicString(media.Fields["last_name"])),
			VCard:     telegramText(dynamicString(media.Fields["vcard"])),
			UserID:    mustInt64(media.Fields["user_id"]),
		}
		message.Media.Contact = contact
		message.Kind = KindContact
	case "messageMediaPoll":
		poll := &PollMedia{Source: media}
		if pollValue, ok := media.Fields["poll"].(tl.Dynamic); ok {
			question, _ := pollValue.Fields["question"].(tl.Dynamic)
			if question.Name == "textWithEntities" || question.Name == "TextWithEntities" {
				poll.Question = telegramText(dynamicString(question.Fields["text"]))
			} else {
				poll.Question = telegramText(dynamicString(pollValue.Fields["question"]))
			}
			poll.Multiple = dynamicBool(pollValue.Fields["multiple_choice"])
			poll.Quiz = dynamicBool(pollValue.Fields["quiz"])
			poll.Closed = dynamicBool(pollValue.Fields["closed"])
			poll.Anonymous = !dynamicBool(pollValue.Fields["public_voters"])
			poll.OpenPeriod = mustInt64(pollValue.Fields["close_period"])
			poll.CloseDate = mustInt64(pollValue.Fields["close_date"])
			results, _ := media.Fields["results"].(tl.Dynamic)
			poll.TotalVoters = mustInt64(results.Fields["total_voters"])
			byOption := make(map[string]tl.Dynamic)
			for _, stat := range dynamicList(results.Fields["results"]) {
				if key, ok := stat.Fields["option"].([]byte); ok {
					byOption[string(key)] = stat
				}
			}
			for _, answer := range dynamicList(pollValue.Fields["answers"]) {
				text, _ := answer.Fields["text"].(tl.Dynamic)
				item := PollAnswer{Raw: nil}
				if text.Name == "textWithEntities" || text.Name == "TextWithEntities" {
					item.Text = telegramText(dynamicString(text.Fields["text"]))
				} else {
					item.Text = telegramText(dynamicString(answer.Fields["text"]))
				}
				if key, ok := answer.Fields["option"].([]byte); ok {
					stat := byOption[string(key)]
					item.Voters = mustInt64(stat.Fields["voters"])
					item.Chosen = dynamicBool(stat.Fields["chosen"])
					item.Correct = dynamicBool(stat.Fields["correct"])
				}
				poll.Answers = append(poll.Answers, item)
			}
		}
		message.Media.Poll = poll
		message.Kind = KindPoll
	case "messageMediaDice":
		dice := &DiceMedia{
			Emoticon: telegramText(dynamicString(media.Fields["emoticon"])),
			Value:    mustInt64(media.Fields["value"]),
		}
		message.Media.Dice = dice
		message.Kind = KindDice
	case "messageMediaWebPage":
		page := &WebPageMedia{Source: media}
		if value, ok := media.Fields["webpage"].(tl.Dynamic); ok {
			page.ID = mustInt64(value.Fields["id"])
			page.URL = telegramText(dynamicString(value.Fields["url"]))
			page.Title = telegramText(dynamicString(value.Fields["title"]))
			page.Description = telegramText(dynamicString(value.Fields["description"]))
		}
		message.Media.WebPage = page
		message.Kind = KindWebPage
	case "messageMediaGame":
		game := &GameMedia{Source: media}
		if value, ok := media.Fields["game"].(tl.Dynamic); ok {
			game.Title = telegramText(dynamicString(value.Fields["title"]))
			game.Description = telegramText(dynamicString(value.Fields["description"]))
		}
		message.Media.Game = game
		message.Kind = KindGame
	case "messageMediaStory":
		story := &StoryMedia{Source: media}
		story.ID = mustInt64(media.Fields["id"])
		if peer, ok := media.Fields["peer"]; ok {
			if chat := dynamicChat(peer); chat.ID != 0 {
				story.PeerID = chat.ID
			}
		}
		message.Media.Story = story
		message.Kind = KindStory
	default:
		message.Kind = KindUnknown
	}
	message.Media.Kind = message.Kind
}

func applyMTProtoFields(message *Message, value tl.Dynamic) {
	message.HasProtectedContent = dynamicBool(value.Fields["noforwards"])
	message.CaptionAboveMedia = dynamicBool(value.Fields["invert_media"])
	if dynamicBool(value.Fields["silent"]) {
		message.Silent = true
	}
	if dynamicBool(value.Fields["out"]) {
		message.Outgoing = true
	}
	if entities := dynamicList(value.Fields["entities"]); len(entities) > 0 {
		message.Entities = decodeMTProtoEntities(value.Fields["entities"])
	}
	if header, ok := value.Fields["reply_to"].(tl.Dynamic); ok {
		message.Reply = decodeMTProtoReply(header)
		if header.Name == "messageReplyHeader" {
			message.IsTopicMessage = dynamicBool(header.Fields["forum_topic"])
			top := mustInt64(header.Fields["reply_to_top_id"])
			if top <= 0 && message.IsTopicMessage && message.Reply != nil && (message.Reply.PeerID == 0 || message.Reply.PeerID == message.Chat.ID) {
				top = message.Reply.MessageID
			}
			if top > 0 && top < message.ID {
				message.MessageThreadID = top
				if message.IsTopicMessage && message.Reply != nil && message.Reply.PeerID == 0 {
					message.Reply.TopicID = top
				}
			}
		}
	}
	if forward := decodeMTProtoForward(value.Fields["fwd_from"]); forward != nil {
		message.Forward = forward
	}
	if grouped, ok := dynamicOptionalInt64(value.Fields, "grouped_id"); ok {
		message.GroupedID = grouped
	}
	if media, ok := value.Fields["media"].(tl.Dynamic); ok {
		decodeMTProtoMedia(message, media)
		if message.IsMedia() && len(message.Text) > 0 {
			message.Caption = message.Text.Copy()
			message.CaptionEntities = copyRuntimeEntities(message.Entities)
		}
		return
	}
	if action, ok := value.Fields["action"].(tl.Dynamic); ok {
		message.Kind = KindService
		message.Media = &Media{Kind: KindService, Source: action}
		if action.Name == "messageActionTopicCreate" {
			message.MessageThreadID = message.ID
			message.IsTopicMessage = true
		}
		return
	}
	if _, hasText := value.Fields["message"]; hasText {
		message.Kind = KindText
		return
	}
	message.Kind = KindUnknown
}
