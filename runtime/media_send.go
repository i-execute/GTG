package runtime

import (
	"bytes"
	"errors"
	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/internal/mask"
	"github.com/i-execute/GTG/schema"
	"math"
	"strconv"
	"strings"

	"github.com/i-execute/GTG/tl"
)

var ErrInputMedia = errors.New("gtg runtime: input media rejected")

func entityToTL(value Entity) (tl.Dynamic, bool) {
	if value.Offset < 0 || value.Length <= 0 || value.Length > math.MaxInt32 || value.Offset > math.MaxInt32-value.Length {
		return tl.Dynamic{}, false
	}
	offset := int32(value.Offset)
	length := int32(value.Length)
	switch value.Type {
	case "date_time":
		return dateTimeTL(value, offset, length)
	case "bank_card_number":
		return tl.Dynamic{Name: "messageEntityBankCard", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "ton_address":
		return tl.Dynamic{Name: "messageEntityTonAddress", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "mention":
		return tl.Dynamic{Name: "messageEntityMention", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "hashtag":
		return tl.Dynamic{Name: "messageEntityHashtag", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "cashtag":
		return tl.Dynamic{Name: "messageEntityCashtag", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "bot_command":
		return tl.Dynamic{Name: "messageEntityBotCommand", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "url":
		return tl.Dynamic{Name: "messageEntityUrl", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "email":
		return tl.Dynamic{Name: "messageEntityEmail", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "phone_number":
		return tl.Dynamic{Name: "messageEntityPhone", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "bold":
		return tl.Dynamic{Name: "messageEntityBold", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "italic":
		return tl.Dynamic{Name: "messageEntityItalic", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "underline":
		return tl.Dynamic{Name: "messageEntityUnderline", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "strike", "strikethrough":
		return tl.Dynamic{Name: "messageEntityStrike", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "spoiler":
		return tl.Dynamic{Name: "messageEntitySpoiler", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "code":
		return tl.Dynamic{Name: "messageEntityCode", Fields: map[string]any{"offset": offset, "length": length}}, true
	case "pre":
		return tl.Dynamic{Name: "messageEntityPre", Fields: map[string]any{"offset": offset, "length": length, "language": string(value.Language)}}, true
	case "blockquote", "expandable_blockquote":
		return tl.Dynamic{Name: "messageEntityBlockquote", Fields: map[string]any{"offset": offset, "length": length, "collapsed": value.Type == "expandable_blockquote"}}, true
	case "text_link":
		if value.URL == "" {
			return tl.Dynamic{}, false
		}
		return tl.Dynamic{Name: "messageEntityTextUrl", Fields: map[string]any{"offset": offset, "length": length, "url": string(value.URL)}}, true
	case "text_mention":
		if value.User == nil {
			return tl.Dynamic{}, false
		}
		return tl.Dynamic{Name: "messageEntityMentionName", Fields: map[string]any{"offset": offset, "length": length, "user_id": value.User.ID}}, true
	case "custom_emoji":
		identifier, err := strconv.ParseInt(value.CustomEmojiID, 10, 64)
		if err != nil || identifier <= 0 {
			return tl.Dynamic{}, false
		}
		return tl.Dynamic{Name: "messageEntityCustomEmoji", Fields: map[string]any{"offset": offset, "length": length, "document_id": identifier}}, true
	default:
		return tl.Dynamic{}, false
	}
}

func entitiesToTL(values []Entity) *[]any {
	if len(values) == 0 {
		return nil
	}
	result := make([]any, 0, len(values))
	for _, value := range values {
		if converted, ok := entityToTL(value); ok {
			result = append(result, converted)
		}
	}
	if len(result) == 0 {
		return nil
	}
	return &result
}

func inputPeerMarkedID(peer tl.Dynamic) int64 {
	name := ""
	switch peer.Name {
	case "inputPeerUser", "inputPeerUserFromMessage":
		name = "peerUser"
	case "inputPeerChat":
		name = "peerChat"
	case "inputPeerChannel", "inputPeerChannelFromMessage":
		name = "peerChannel"
	default:
		return 0
	}
	return dynamicChat(tl.Dynamic{Name: name, Fields: peer.Fields}).ID
}

func replyToTL(message *Message, destination tl.Dynamic, cache *entities.Cache) (tl.Dynamic, error) {
	value := message.Reply
	if value != nil && value.Unresolved {
		return tl.Dynamic{}, ErrInputMedia
	}
	if value != nil && value.StoryID != 0 {
		if value.StoryID < 1 || value.StoryID > math.MaxInt32 || value.PeerID == 0 || value.MessageID != 0 || value.TopicID != 0 || len(value.Quote) != 0 || value.QuotePosition != nil || len(value.QuoteEntities) != 0 || value.QuoteRich != nil || value.ChecklistTaskID != 0 || len(value.PollOption) != 0 {
			return tl.Dynamic{}, ErrInputMedia
		}
		peer := destination
		if inputPeerMarkedID(peer) != value.PeerID {
			if cache == nil {
				return tl.Dynamic{}, ErrInputMedia
			}
			var ok bool
			if peer, ok = cache.PeerByMarkedID(value.PeerID); !ok {
				return tl.Dynamic{}, ErrInputMedia
			}
		}
		return tl.Dynamic{Name: "inputReplyToStory", Fields: map[string]any{"peer": peer, "story_id": int32(value.StoryID)}}, nil
	}
	if value != nil && value.PeerID == 0 && message.Chat.ID != 0 && inputPeerMarkedID(destination) != message.Chat.ID {
		return tl.Dynamic{}, ErrInputMedia
	}
	if value == nil || value.MessageID < 1 || value.MessageID > math.MaxInt32 || value.TopicID < 0 || value.TopicID > math.MaxInt32 {
		return tl.Dynamic{}, ErrInputMedia
	}
	if value.ChecklistTaskID < 0 || value.ChecklistTaskID > math.MaxInt32 || value.ChecklistTaskID != 0 && len(value.PollOption) != 0 {
		return tl.Dynamic{}, ErrInputMedia
	}
	fields := map[string]any{"reply_to_msg_id": int32(value.MessageID)}
	if value.ChecklistTaskID != 0 {
		fields["todo_item_id"] = int32(value.ChecklistTaskID)
	}
	if len(value.PollOption) != 0 {
		fields["poll_option"] = bytes.Clone(value.PollOption)
	}
	if value.PeerID != 0 {
		peer := destination
		if inputPeerMarkedID(peer) != value.PeerID {
			if cache == nil {
				return tl.Dynamic{}, ErrInputMedia
			}
			var ok bool
			if peer, ok = cache.PeerByMarkedID(value.PeerID); !ok {
				return tl.Dynamic{}, ErrInputMedia
			}
		}
		fields["reply_to_peer_id"] = peer
	}
	if value.TopicID > 1 && value.TopicID != value.MessageID {
		fields["top_msg_id"] = int32(value.TopicID)
	}
	if len(value.Quote) > 0 {
		fields["quote_text"] = value.Quote.String()
	}
	if value.QuoteRich != nil {
		items := make([]any, len(value.QuoteRich))
		g := make(eventGraph)
		for i, node := range value.QuoteRich {
			if node.Name == "" {
				return tl.Dynamic{}, ErrInputMedia
			}
			items[i] = g.copy(node)
		}
		fields["quote_rich"] = items
	}
	if value.QuotePosition != nil {
		if *value.QuotePosition < 0 || len(value.Quote) == 0 {
			return tl.Dynamic{}, ErrInputMedia
		}
		fields["quote_offset"] = *value.QuotePosition
	}
	if len(value.QuoteEntities) > 0 {
		out, e := (FormattedText{Text: value.Quote.String(), Entities: value.QuoteEntities}).MTProtoEntitiesWithCache(cache)
		if e != nil {
			return tl.Dynamic{}, e
		}
		items := make([]any, len(out))
		for i := range out {
			items[i] = out[i]
		}
		fields["quote_entities"] = items
	}
	return tl.Dynamic{Name: "inputReplyToMessage", Fields: fields}, nil
}

func inputPhotoDynamic(value *PhotoMedia) tl.Dynamic {
	return tl.Dynamic{Name: "inputPhoto", Fields: map[string]any{
		"id":             value.ID,
		"access_hash":    value.AccessHash,
		"file_reference": value.FileReference,
	}}
}

func inputDocumentDynamic(value *DocumentMedia) tl.Dynamic {
	return tl.Dynamic{Name: "inputDocument", Fields: map[string]any{
		"id":             value.ID,
		"access_hash":    value.AccessHash,
		"file_reference": value.FileReference,
	}}
}

func inputGeoDynamic(value LocationMedia) (tl.Dynamic, error) {
	if !validCoordinates(value.Latitude, value.Longitude) || math.IsNaN(value.Accuracy) || value.Accuracy < 0 || value.Accuracy > math.MaxInt32 {
		return tl.Dynamic{}, ErrInputMedia
	}
	f := map[string]any{"lat": value.Latitude, "long": value.Longitude}
	if value.Accuracy > 0 {
		f["accuracy_radius"] = int32(math.Ceil(value.Accuracy))
	}
	return tl.Dynamic{Name: "inputGeoPoint", Fields: f}, nil
}

func pollToTL(value *PollMedia, active *tl.Schema) tl.Dynamic {
	if value == nil {
		return tl.Dynamic{}
	}
	if value.Source.Name == "messageMediaPoll" {
		if poll, ok := value.Source.Fields["poll"].(tl.Dynamic); ok {
			return tl.Dynamic{Name: "poll", Fields: copyDynamicFields(poll.Fields)}
		}
	}
	fields := map[string]any{"id": int64(0)}
	if hasTLField(active, "poll", "hash") {
		fields["hash"] = int64(0)
	}
	answers := make([]any, 0, len(value.Answers))
	for _, answer := range value.Answers {
		answers = append(answers, tl.Dynamic{Name: "pollAnswer", Fields: map[string]any{
			"flags":  int32(0),
			"text":   tl.Dynamic{Name: "textWithEntities", Fields: map[string]any{"text": answer.Text.String(), "entities": []any{}}},
			"option": []byte(strconv.Itoa(len(answers))),
		}})
	}
	fields["question"] = tl.Dynamic{Name: "textWithEntities", Fields: map[string]any{"text": value.Question.String(), "entities": []any{}}}
	fields["answers"] = answers
	if value.Multiple {
		fields["multiple_choice"] = true
	}
	if value.Quiz {
		fields["quiz"] = true
	}
	if value.Closed {
		fields["closed"] = true
	}
	if raw, explicit := objectField(value.Raw, "is_anonymous"); explicit && string(raw) == "false" {
		fields["public_voters"] = true
	}
	if value.OpenPeriod > 0 {
		fields["close_period"] = int32(value.OpenPeriod)
	}
	if value.CloseDate > 0 {
		fields["close_date"] = int32(value.CloseDate)
	}
	return tl.Dynamic{Name: "poll", Fields: fields}
}

func inputPollKeys(poll *PollMedia, converted tl.Dynamic, active *tl.Schema) ([]any, error) {
	decl, ok := active.Declaration("inputMediaPoll")
	if !ok {
		return nil, ErrInputMedia
	}
	format := ""
	for _, f := range decl.Fields {
		if f.Name == "correct_answers" {
			_, format, _ = strings.Cut(f.Type, "?")
			break
		}
	}
	if format != "Vector<int>" && format != "Vector<bytes>" {
		return nil, ErrInputMedia
	}
	opts := dynamicList(converted.Fields["answers"])
	if len(opts) != len(poll.Answers) {
		return nil, ErrInputMedia
	}
	var keys []any
	for idx, answer := range poll.Answers {
		if answer.Correct {
			if format == "Vector<int>" {
				keys = append(keys, int32(idx))
			} else {
				option, ok := opts[idx].Fields["option"].([]byte)
				if !ok {
					return nil, ErrInputMedia
				}
				keys = append(keys, append([]byte(nil), option...))
			}
		}
	}
	if len(keys) == 0 {
		return nil, ErrInputMedia
	}
	return keys, nil
}

func optionalInputInt(source tl.Dynamic, field string, fields map[string]any) error {
	v, found := source.Fields[field]
	if !found {
		return nil
	}
	n, ok := dynamicInt64(v)
	if !ok || n < 0 || n > math.MaxInt32 {
		return ErrInputMedia
	}
	fields[field] = int32(n)
	return nil
}

func namedMediaFields(active *tl.Schema, name string, fields map[string]any) (tl.Dynamic, error) {
	if active == nil {
		active = schema.Builtin()
	}
	d, ok := active.Declaration(name)
	if !ok {
		return tl.Dynamic{}, ErrInputMedia
	}
	return declaredMediaFields(d, fields)
}

func declaredMediaFields(d tl.Declaration, fields map[string]any) (tl.Dynamic, error) {
	supplied, matches := len(fields), 0
	for _, f := range d.Fields {
		if f.Type == "#" {
			fields[f.Name] = int32(0)
			continue
		}
		v, present := fields[f.Name]
		if !present {
			if f.Flag < 0 {
				return tl.Dynamic{}, ErrInputMedia
			}
			continue
		}
		matches++
		if f.Flag < 0 {
			continue
		}
		prefix, typ, _ := strings.Cut(f.Type, "?")
		if typ == "true" {
			enabled, ok := v.(bool)
			if !ok {
				return tl.Dynamic{}, ErrInputMedia
			}
			if !enabled {
				continue
			}
		}
		word, _, _ := strings.Cut(prefix, ".")
		bits, _ := fields[word].(int32)
		fields[word] = int32(uint32(bits) | uint32(1)<<uint(f.Flag))
	}
	if supplied != matches {
		return tl.Dynamic{}, ErrInputMedia
	}
	return tl.Dynamic{Name: d.Name, Fields: fields}, nil
}

func mediaReference(raw any, kind string) (tl.Dynamic, error) {
	value, ok := raw.(tl.Dynamic)
	if !ok || value.Name != kind {
		return tl.Dynamic{}, ErrInputMedia
	}
	id, idOK := dynamicInt64(value.Fields["id"])
	hash, hashOK := dynamicInt64(value.Fields["access_hash"])
	ref, refOK := value.Fields["file_reference"].([]byte)
	if !idOK || id == 0 || !hashOK || !refOK {
		return tl.Dynamic{}, ErrInputMedia
	}
	name := "inputDocument"
	if kind == "photo" {
		name = "inputPhoto"
	}
	return tl.Dynamic{Name: name, Fields: map[string]any{"id": id, "access_hash": hash, "file_reference": append([]byte(nil), ref...)}}, nil
}

func InputMediaFromMessage(value *Message) (tl.Dynamic, error) {
	return InputMediaFromMessageWithSchema(value, nil)
}

func InputMediaFromMessageWithSchema(value *Message, active *tl.Schema) (tl.Dynamic, error) {
	if value == nil || value.Media == nil || value.HasProtectedContent || dynamicBool(value.Attrs["noforwards"]) || dynamicBool(value.Attrs["has_protected_content"]) {
		return tl.Dynamic{}, ErrInputMedia
	}
	switch value.Kind {
	case KindPhoto:
		photo := value.Media.Photo
		if photo == nil || photo.ID == 0 {
			return tl.Dynamic{}, ErrInputMedia
		}

		fields := map[string]any{"id": inputPhotoDynamic(photo)}
		if photo.HasSpoiler || value.HasSpoiler {

			fields["spoiler"] = true
		}
		source := value.Media.Source
		if err := optionalInputInt(source, "ttl_seconds", fields); err != nil {
			return tl.Dynamic{}, err
		}
		clip, hasClip := source.Fields["video"]
		if photo.Live || dynamicBool(source.Fields["live_photo"]) || hasClip {
			video, err := mediaReference(clip, "document")
			if err != nil {
				return tl.Dynamic{}, err
			}

			fields["live_photo"] = true
			fields["video"] = video
		}
		return namedMediaFields(active, "inputMediaPhoto", fields)
	case KindVideo, KindAnimation, KindSticker, KindVoice, KindVideoNote, KindAudio, KindDocument:
		document := value.Media.Document
		if document == nil || document.ID == 0 {
			return tl.Dynamic{}, ErrInputMedia
		}

		fields := map[string]any{"id": inputDocumentDynamic(document)}
		if document.HasSpoiler || value.HasSpoiler {

			fields["spoiler"] = true
		}
		source := value.Media.Source
		if err := optionalInputInt(source, "ttl_seconds", fields); err != nil {
			return tl.Dynamic{}, err
		}
		if err := optionalInputInt(source, "video_timestamp", fields); err != nil {
			return tl.Dynamic{}, err
		}
		if cover, ok := source.Fields["video_cover"]; ok {
			photo, err := mediaReference(cover, "photo")
			if err != nil {
				return tl.Dynamic{}, err
			}

			fields["video_cover"] = photo
		}
		return namedMediaFields(active, "inputMediaDocument", fields)
	case KindLocation:
		location := value.Media.Location
		if location == nil {
			return tl.Dynamic{}, ErrInputMedia
		}
		point, err := inputGeoDynamic(*location)
		if err != nil {
			return tl.Dynamic{}, err
		}
		if location.Live {
			if location.Period < 1 || location.Period > math.MaxInt32 || location.Heading < 0 || location.Heading > 360 || location.Radius < 0 || location.Radius > math.MaxInt32 {
				return tl.Dynamic{}, ErrInputMedia
			}
			fields := map[string]any{"geo_point": point, "period": int32(location.Period)}
			if location.Heading > 0 {
				fields["heading"] = int32(location.Heading)
			}
			if location.Radius > 0 {
				fields["proximity_notification_radius"] = int32(location.Radius)
			}
			return tl.Dynamic{Name: "inputMediaGeoLive", Fields: fields}, nil
		}
		return tl.Dynamic{Name: "inputMediaGeoPoint", Fields: map[string]any{"geo_point": point}}, nil
	case KindVenue:
		venue := value.Media.Venue
		if venue == nil {
			return tl.Dynamic{}, ErrInputMedia
		}
		point, err := inputGeoDynamic(venue.Location)
		if err != nil {
			return tl.Dynamic{}, err
		}
		return tl.Dynamic{Name: "inputMediaVenue", Fields: map[string]any{
			"geo_point":  point,
			"title":      venue.Title.String(),
			"address":    venue.Address.String(),
			"provider":   venue.Provider.String(),
			"venue_id":   venue.VenueID.String(),
			"venue_type": venue.VenueType.String(),
		}}, nil
	case KindContact:
		contact := value.Media.Contact
		if contact == nil {
			return tl.Dynamic{}, ErrInputMedia
		}
		return tl.Dynamic{Name: "inputMediaContact", Fields: map[string]any{
			"phone_number": contact.Phone.String(),
			"first_name":   contact.FirstName.String(),
			"last_name":    contact.LastName.String(),
			"vcard":        contact.VCard.String(),
		}}, nil
	case KindDice:
		dice := value.Media.Dice
		if dice == nil || len(dice.Emoticon) == 0 {
			return tl.Dynamic{}, ErrInputMedia
		}
		return tl.Dynamic{Name: "inputMediaDice", Fields: map[string]any{"emoticon": dice.Emoticon.String()}}, nil
	case KindPoll:
		poll := value.Media.Poll
		if poll == nil {
			return tl.Dynamic{}, ErrInputMedia
		}
		if poll.OpenPeriod < 0 || poll.OpenPeriod > math.MaxInt32 || poll.CloseDate < 0 || poll.CloseDate > math.MaxInt32 {
			return tl.Dynamic{}, ErrInputMedia
		}
		if active == nil {
			active = schema.Builtin()
		}
		converted := pollToTL(poll, active)
		fields := map[string]any{"poll": converted}
		if poll.Quiz {
			opts, err := inputPollKeys(poll, converted, active)
			if err != nil {
				return tl.Dynamic{}, err
			}
			fields["correct_answers"] = opts
		}
		if err := fillPollAttachments(poll, converted, fields, active); err != nil {
			return tl.Dynamic{}, err
		}
		return tl.Dynamic{Name: "inputMediaPoll", Fields: fields}, nil
	case KindWebPage:
		page := value.Media.WebPage
		if page == nil || len(page.URL) == 0 {
			return tl.Dynamic{}, ErrInputMedia
		}
		return tl.Dynamic{Name: "inputMediaWebPage", Fields: map[string]any{"flags": int32(0), "url": page.URL.String()}}, nil
	default:
		return tl.Dynamic{}, ErrInputMedia
	}
}

func SendMediaRequest(peer tl.Dynamic, value *Message, media tl.Dynamic, randomID int64) tl.Dynamic {
	request, _ := BuildSendMediaRequest(peer, value, media, randomID)
	return request
}

func BuildSendMediaRequest(peer tl.Dynamic, value *Message, media tl.Dynamic, randomID int64) (tl.Dynamic, error) {
	return BuildSendMediaRequestWithCache(peer, value, media, randomID, nil)
}

func BuildSendMediaRequestWithCache(peer tl.Dynamic, value *Message, media tl.Dynamic, randomID int64, cache *entities.Cache) (tl.Dynamic, error) {
	return buildSingleMediaRequest(peer, value, media, randomID, cache, false)
}

func buildSingleMediaRequest(peer tl.Dynamic, value *Message, media tl.Dynamic, randomID int64, cache *entities.Cache, strictTopic bool) (tl.Dynamic, error) {
	if peer.Name == "" || media.Name == "" || randomID == 0 {
		return tl.Dynamic{}, ErrInputMedia
	}
	fields := map[string]any{"peer": peer, "media": media, "message": "", "random_id": randomID}
	var flags int32
	if value != nil {
		text, spans := value.Caption, value.CaptionEntities
		if value.Kind == KindText {
			text, spans = value.Text, value.Entities
		}
		content := FormattedText{Text: text.String(), Entities: spans}
		ents, err := content.MTProtoEntitiesWithCache(cache)
		if err != nil {
			return tl.Dynamic{}, err
		}
		fields["message"] = content.Text
		if len(ents) > 0 {
			items := make([]any, len(ents))
			for i := range ents {
				items[i] = ents[i]
			}
			fields["entities"] = items
			flags |= 1 << 3
		}
		var route mediaDelivery
		if e := route.merge(value, peer, cache, strictTopic); e != nil {
			return tl.Dynamic{}, e
		}
		flags |= route.apply(fields)
	}
	fields["flags"] = flags
	return tl.Dynamic{Name: mask.MessagesSendMedia.String(), Fields: fields}, nil
}

func SendMultiMediaRequest(peer tl.Dynamic, messages []Message, randomIDs []int64) tl.Dynamic {
	r, _ := BuildMultiMediaRequest(peer, messages, randomIDs)
	return r
}

func albumKind(kind MessageKind) MessageKind {
	switch kind {
	case KindPhoto, KindVideo:
		return KindPhoto
	case KindDocument, KindAudio:
		return kind
	}
	return KindUnknown
}

func BuildMultiMediaRequest(peer tl.Dynamic, messages []Message, randomIDs []int64) (tl.Dynamic, error) {
	return BuildMultiMediaRequestWithCache(peer, messages, randomIDs, nil)
}

func BuildMultiMediaRequestWithCache(peer tl.Dynamic, messages []Message, randomIDs []int64, cache *entities.Cache) (tl.Dynamic, error) {
	return buildMultiMediaRequest(peer, messages, randomIDs, cache, nil)
}

func buildMultiMediaRequest(peer tl.Dynamic, messages []Message, randomIDs []int64, cache *entities.Cache, active *tl.Schema) (tl.Dynamic, error) {
	if peer.Name == "" || len(messages) < 2 || len(messages) > 10 || len(randomIDs) != len(messages) {
		return tl.Dynamic{}, ErrInputMedia
	}
	category := albumKind(messages[0].Kind)
	if category == KindUnknown {
		return tl.Dynamic{}, ErrInputMedia
	}
	var route mediaDelivery
	ids := make(map[int64]struct{}, len(messages))
	items := make([]any, 0, len(messages))
	for index := range messages {
		m := &messages[index]
		id := randomIDs[index]
		if id == 0 || albumKind(m.Kind) != category {
			return tl.Dynamic{}, ErrInputMedia
		}
		if _, duplicate := ids[id]; duplicate {
			return tl.Dynamic{}, ErrInputMedia
		}
		ids[id] = struct{}{}
		media, err := InputMediaFromMessageWithSchema(m, active)
		if err != nil {
			return tl.Dynamic{}, err
		}
		if e := route.merge(m, peer, cache, active != nil); e != nil {
			return tl.Dynamic{}, e
		}
		caption := m.Caption.String()
		entities, err := (FormattedText{Text: caption, Entities: m.CaptionEntities}).MTProtoEntitiesWithCache(cache)
		if err != nil {
			return tl.Dynamic{}, err
		}
		fields := map[string]any{"flags": int32(0), "media": media, "random_id": id, "message": caption}
		if len(entities) > 0 {
			f := make([]any, len(entities))
			for j, e := range entities {
				f[j] = e
			}
			fields["entities"] = f
			fields["flags"] = int32(1)
		}
		items = append(items, tl.Dynamic{Name: "inputSingleMedia", Fields: fields})
	}
	fields := map[string]any{"peer": peer, "multi_media": items}
	fields["flags"] = route.apply(fields)
	return tl.Dynamic{Name: mask.MessagesSendMultiMedia.String(), Fields: fields}, nil
}

func ForwardMessagesRequest(fromPeer, toPeer tl.Dynamic, id int64, randomID int64) tl.Dynamic {
	if id < 1 || id > math.MaxInt32 || randomID == 0 || fromPeer.Name == "" || toPeer.Name == "" {
		return tl.Dynamic{}
	}
	return tl.Dynamic{
		Name: mask.MessagesForwardMessages.String(),
		Fields: map[string]any{
			"flags":       int32(1 << 11),
			"drop_author": true,
			"from_peer":   fromPeer,
			"to_peer":     toPeer,
			"id":          []any{int32(id)},
			"random_id":   []any{randomID},
		},
	}
}

func GetMessagesRequest(id int64) tl.Dynamic {
	if id < 1 || id > math.MaxInt32 {
		return tl.Dynamic{}
	}
	return tl.Dynamic{Name: mask.MessagesGetMessages.String(), Fields: map[string]any{"id": []any{tl.Dynamic{Name: "inputMessageID", Fields: map[string]any{"id": int32(id)}}}}}
}

func GetChannelMessagesRequest(channel tl.Dynamic, id int64) (tl.Dynamic, error) {
	r := GetMessagesRequest(id)
	if r.Name == "" || (channel.Name != "inputChannel" && channel.Name != "inputChannelFromMessage") {
		return tl.Dynamic{}, ErrInputMedia
	}
	r.Name = "channels.getMessages"
	r.Fields["channel"] = channel
	return r, nil
}
