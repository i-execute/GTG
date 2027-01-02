package botapi

import (
	"bytes"
	"strconv"
	"unicode/utf8"
)

// fastDecodeUpdate accepts the compact update_id + message envelope.
// Preserve encoding/json merge semantics for existing messages. A nested
// decode must consume the entire body before either field is committed.
func fastDecodeUpdate(data []byte, dst *Update) bool {
	if dst.Message != nil {
		return false
	}
	body, ok := bytes.CutPrefix(data, []byte(`{"update_id":`))
	if !ok {
		return false
	}
	id, end, ok := scanJSONInt64(body, 0)
	if !ok {
		return false
	}
	body, ok = bytes.CutPrefix(body[end:], []byte(`,"message":`))
	if !ok || len(body) < 3 || body[len(body)-1] != '}' || body[0] != '{' {
		return false
	}
	if !decodeSimpleMessage(body[:len(body)-1], nil, dst) {
		return false
	}
	dst.UpdateID = id
	return true
}

// fastDecodeMessage decodes common Bot API Message JSON payloads without
// reflection. Any unknown, nested complex, escaped, or null field returns
// false without mutating dst so Result.Decode falls back to encoding/json.
func fastDecodeMessage(data []byte, dst *Message) bool {
	// encoding/json merges objects and writes through existing pointers.
	// Keep the fast path only for fresh destinations of the fields we handle.
	if dst.Chat != (Chat{}) || dst.From != nil || dst.SenderChat != nil || dst.ViaBot != nil ||
		dst.Text != nil || dst.Caption != nil || dst.EditDate != nil || dst.MessageThreadID != nil ||
		dst.MediaGroupID != nil || dst.AuthorSignature != nil || dst.EffectID != nil ||
		dst.BusinessConnectionID != nil || dst.SenderTag != nil || dst.HasMediaSpoiler != nil ||
		dst.HasProtectedContent != nil || dst.IsTopicMessage != nil || dst.IsAutomaticForward != nil ||
		dst.IsFromOffline != nil || dst.IsPaidPost != nil || dst.ShowCaptionAboveMedia != nil ||
		dst.PaidStarCount != nil || dst.SenderBoostCount != nil || dst.MigrateToChatID != nil ||
		dst.MigrateFromChatID != nil {
		return false
	}
	return decodeSimpleMessage(data, dst, nil)
}

type messageFields struct {
	from User
	text string
}

// For an update, allocate the Message only after the simple parse succeeds.
// Complex messages fall back to encoding/json without a second Message.
func decodeSimpleMessage(data []byte, dst *Message, update *Update) bool {
	n := len(data)
	i := skipJSONSpace(data, 0)
	if i >= n || data[i] != '{' {
		return false
	}
	i = skipJSONSpace(data, i+1)

	var (
		hasMessageID              bool
		messageID                 int64
		hasDate                   bool
		date                      int64
		hasChat                   bool
		chat                      Chat
		hasFrom                   bool
		from                      User
		hasSenderChat             bool
		senderChat                Chat
		hasViaBot                 bool
		viaBot                    User
		entities, captionEntities *[]MessageEntity
		hasText                   bool
		text                      string
		hasCaption                bool
		caption                   string
		hasEditDate               bool
		editDate                  int64
		hasThreadID               bool
		threadID                  int64
		hasMediaGroupID           bool
		mediaGroupID              string
		hasAuthorSig              bool
		authorSig                 string
		hasEffectID               bool
		effectID                  string
		hasBusinessConnID         bool
		businessConnID            string
		hasSenderTag              bool
		senderTag                 string
		hasMediaSpoiler           bool
		mediaSpoiler              bool
		hasProtectedContent       bool
		protectedContent          bool
		hasIsTopicMessage         bool
		isTopicMessage            bool
		hasIsAutomaticForward     bool
		isAutomaticForward        bool
		hasIsFromOffline          bool
		isFromOffline             bool
		hasIsPaidPost             bool
		isPaidPost                bool
		hasShowCaptionAbove       bool
		showCaptionAbove          bool
		hasPaidStarCount          bool
		paidStarCount             int64
		hasSenderBoostCount       bool
		senderBoostCount          int64
		hasMigrateToChatID        bool
		migrateToChatID           int64
		hasMigrateFromChatID      bool
		migrateFromChatID         int64
	)
	if i < n && data[i] == '}' {
		return update == nil && skipJSONSpace(data, i+1) == n
	}

	for {
		key, next, ok := scanPlainJSONString(data, i)
		if !ok {
			return false
		}
		i = skipJSONSpace(data, next)
		if i >= n || data[i] != ':' {
			return false
		}
		i = skipJSONSpace(data, i+1)
		if i >= n {
			return false
		}
		switch string(key) {
		case "message_id":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			messageID, hasMessageID, i = v, true, end
		case "date":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			date, hasDate, i = v, true, end
		case "chat":
			end, ok := fastDecodeChatAt(data, i, &chat)
			if !ok {
				return false
			}
			hasChat, i = true, end
		case "from":
			end, ok := fastDecodeUserAt(data, i, &from, &chat)
			if !ok {
				return false
			}
			hasFrom, i = true, end
		case "sender_chat":
			end, ok := fastDecodeChatAt(data, i, &senderChat)
			if !ok {
				return false
			}
			hasSenderChat, i = true, end
		case "via_bot":
			end, ok := fastDecodeUserAt(data, i, &viaBot, nil)
			if !ok {
				return false
			}
			hasViaBot, i = true, end
		case "entities":
			if entities != nil || dst != nil && dst.Entities != nil {
				return false
			}
			entities, i, ok = scanEntities(data, i)
			if !ok {
				return false
			}
		case "caption_entities":
			if captionEntities != nil || dst != nil && dst.CaptionEntities != nil {
				return false
			}
			captionEntities, i, ok = scanEntities(data, i)
			if !ok {
				return false
			}
		case "text":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return false
			}
			text, hasText, i = string(v), true, end
		case "caption":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return false
			}
			caption, hasCaption, i = string(v), true, end
		case "edit_date":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			editDate, hasEditDate, i = v, true, end
		case "message_thread_id":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			threadID, hasThreadID, i = v, true, end
		case "media_group_id":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return false
			}
			mediaGroupID, hasMediaGroupID, i = string(v), true, end
		case "author_signature":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return false
			}
			authorSig, hasAuthorSig, i = string(v), true, end
		case "effect_id":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return false
			}
			effectID, hasEffectID, i = string(v), true, end
		case "business_connection_id":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return false
			}
			businessConnID, hasBusinessConnID, i = string(v), true, end
		case "sender_tag":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return false
			}
			senderTag, hasSenderTag, i = string(v), true, end
		case "has_media_spoiler":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return false
			}
			mediaSpoiler, hasMediaSpoiler, i = v, true, end
		case "has_protected_content":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return false
			}
			protectedContent, hasProtectedContent, i = v, true, end
		case "is_topic_message":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return false
			}
			isTopicMessage, hasIsTopicMessage, i = v, true, end
		case "is_automatic_forward":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return false
			}
			isAutomaticForward, hasIsAutomaticForward, i = v, true, end
		case "is_from_offline":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return false
			}
			isFromOffline, hasIsFromOffline, i = v, true, end
		case "is_paid_post":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return false
			}
			isPaidPost, hasIsPaidPost, i = v, true, end
		case "show_caption_above_media":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return false
			}
			showCaptionAbove, hasShowCaptionAbove, i = v, true, end
		case "paid_star_count":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			paidStarCount, hasPaidStarCount, i = v, true, end
		case "sender_boost_count":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			senderBoostCount, hasSenderBoostCount, i = v, true, end
		case "migrate_to_chat_id":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			migrateToChatID, hasMigrateToChatID, i = v, true, end
		case "migrate_from_chat_id":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return false
			}
			migrateFromChatID, hasMigrateFromChatID, i = v, true, end
		default:
			return false
		}
		i = skipJSONSpace(data, i)
		if i >= n {
			return false
		}
		if data[i] == ',' {
			i = skipJSONSpace(data, i+1)
			continue
		}
		if data[i] == '}' {
			if skipJSONSpace(data, i+1) != n {
				return false
			}
			break
		}
		return false
	}

	var fields *messageFields
	if update != nil {
		// Keep entity lists (including URLs) independent of retained text and
		// sender pointers. Plain messages can still share one allocation.
		if hasFrom && hasText && entities == nil && captionEntities == nil {
			m := new(struct {
				Message
				messageFields
			})
			dst, fields = &m.Message, &m.messageFields
		} else {
			dst = new(Message)
		}
		update.Message = dst
	}
	if hasMessageID {
		dst.MessageID = messageID
	}
	if hasDate {
		dst.Date = date
	}
	if hasChat {
		dst.Chat = chat
	}
	if entities != nil {
		dst.Entities = entities
	}
	if captionEntities != nil {
		dst.CaptionEntities = captionEntities
	}
	if hasFrom && hasText {
		// Both pointer fields are owned by this message.
		if fields == nil {
			fields = new(messageFields)
		}
		fields.from, fields.text = from, text
		dst.From, dst.Text = &fields.from, &fields.text
	} else if hasFrom {
		u := from
		dst.From = &u
	} else if hasText {
		s := text
		dst.Text = &s
	}
	if hasSenderChat {
		c := senderChat
		dst.SenderChat = &c
	}
	if hasViaBot {
		u := viaBot
		dst.ViaBot = &u
	}
	if hasCaption {
		s := caption
		dst.Caption = &s
	}
	if hasEditDate {
		v := editDate
		dst.EditDate = &v
	}
	if hasThreadID {
		v := threadID
		dst.MessageThreadID = &v
	}
	if hasMediaGroupID {
		s := mediaGroupID
		dst.MediaGroupID = &s
	}
	if hasAuthorSig {
		s := authorSig
		dst.AuthorSignature = &s
	}
	if hasEffectID {
		s := effectID
		dst.EffectID = &s
	}
	if hasBusinessConnID {
		s := businessConnID
		dst.BusinessConnectionID = &s
	}
	if hasSenderTag {
		s := senderTag
		dst.SenderTag = &s
	}
	if hasMediaSpoiler {
		v := mediaSpoiler
		dst.HasMediaSpoiler = &v
	}
	if hasProtectedContent {
		v := protectedContent
		dst.HasProtectedContent = &v
	}
	if hasIsTopicMessage {
		v := isTopicMessage
		dst.IsTopicMessage = &v
	}
	if hasIsAutomaticForward {
		v := isAutomaticForward
		dst.IsAutomaticForward = &v
	}
	if hasIsFromOffline {
		v := isFromOffline
		dst.IsFromOffline = &v
	}
	if hasIsPaidPost {
		v := isPaidPost
		dst.IsPaidPost = &v
	}
	if hasShowCaptionAbove {
		v := showCaptionAbove
		dst.ShowCaptionAboveMedia = &v
	}
	if hasPaidStarCount {
		v := paidStarCount
		dst.PaidStarCount = &v
	}
	if hasSenderBoostCount {
		v := senderBoostCount
		dst.SenderBoostCount = &v
	}
	if hasMigrateToChatID {
		v := migrateToChatID
		dst.MigrateToChatID = &v
	}
	if hasMigrateFromChatID {
		v := migrateFromChatID
		dst.MigrateFromChatID = &v
	}
	return true
}

// scanEntities handles flat formatting spans. Nested users, escaped strings
// and future fields go through encoding/json with the entire message.
func scanEntities(data []byte, i int) (*[]MessageEntity, int, bool) {
	if i >= len(data) || data[i] != '[' {
		return nil, 0, false
	}
	i = skipJSONSpace(data, i+1)
	items := []MessageEntity{}
	if i < len(data) && data[i] == ']' {
		return &items, i + 1, true
	}
	for i < len(data) && data[i] == '{' {
		i = skipJSONSpace(data, i+1)
		var item MessageEntity
		for {
			key, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return nil, 0, false
			}
			i = skipJSONSpace(data, end)
			if i >= len(data) || data[i] != ':' {
				return nil, 0, false
			}
			i = skipJSONSpace(data, i+1)
			switch string(key) {
			case "type", "url", "custom_emoji_id", "language":
				value, next, ok := scanPlainJSONString(data, i)
				if !ok {
					return nil, 0, false
				}
				i = next
				switch string(key) {
				case "type":
					item.Type = string(value)
				case "url":
					s := string(value)
					item.URL = &s
				case "custom_emoji_id":
					s := string(value)
					item.CustomEmojiID = &s
				case "language":
					s := string(value)
					item.Language = &s
				}
			case "offset":
				item.Offset, i, ok = scanJSONInt64(data, i)
			case "length":
				item.Length, i, ok = scanJSONInt64(data, i)
			default:
				return nil, 0, false
			}
			if !ok {
				return nil, 0, false
			}
			i = skipJSONSpace(data, i)
			if i < len(data) && data[i] == '}' {
				break
			}
			if i >= len(data) || data[i] != ',' {
				return nil, 0, false
			}
			i = skipJSONSpace(data, i+1)
		}
		items = append(items, item)
		i = skipJSONSpace(data, i+1)
		if i < len(data) && data[i] == ']' {
			return &items, i + 1, true
		}
		if i >= len(data) || data[i] != ',' {
			break
		}
		i = skipJSONSpace(data, i+1)
	}
	return nil, 0, false
}

func fastDecodeChat(data []byte, dst *Chat) bool {
	if *dst != (Chat{}) {
		return false
	}
	i := skipJSONSpace(data, 0)
	var staged Chat
	end, ok := fastDecodeChatAt(data, i, &staged)
	if !ok || skipJSONSpace(data, end) != len(data) {
		return false
	}
	*dst = staged
	return true
}

func fastDecodeChatAt(data []byte, i int, dst *Chat) (int, bool) {
	type chatNames struct{ first, username string }
	var names *chatNames
	n := len(data)
	if i >= n || data[i] != '{' {
		return 0, false
	}
	i = skipJSONSpace(data, i+1)
	if i < n && data[i] == '}' {
		return i + 1, true
	}
	for {
		key, next, ok := scanPlainJSONString(data, i)
		if !ok {
			return 0, false
		}
		i = skipJSONSpace(data, next)
		if i >= n || data[i] != ':' {
			return 0, false
		}
		i = skipJSONSpace(data, i+1)
		if i >= n {
			return 0, false
		}
		switch string(key) {
		case "id":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return 0, false
			}
			dst.ID, i = v, end
		case "type":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			switch string(v) {
			case "private":
				dst.Type = "private"
			case "group":
				dst.Type = "group"
			case "supergroup":
				dst.Type = "supergroup"
			case "channel":
				dst.Type = "channel"
			default:
				dst.Type = string(v)
			}
			i = end
		case "title":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			s := string(v)
			dst.Title, i = &s, end
		case "username":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			if names == nil {
				names = new(chatNames)
			}
			names.username = string(v)
			dst.Username, i = &names.username, end
		case "first_name":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			if names == nil {
				names = new(chatNames)
			}
			names.first = string(v)
			dst.FirstName, i = &names.first, end
		case "last_name":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			s := string(v)
			dst.LastName, i = &s, end
		case "is_forum":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return 0, false
			}
			b := v
			dst.IsForum, i = &b, end
		case "is_direct_messages":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return 0, false
			}
			b := v
			dst.IsDirectMessages, i = &b, end
		default:
			return 0, false
		}
		i = skipJSONSpace(data, i)
		if i >= n {
			return 0, false
		}
		if data[i] == ',' {
			i = skipJSONSpace(data, i+1)
			continue
		}
		if data[i] == '}' {
			return i + 1, true
		}
		return 0, false
	}
}

func fastDecodeUser(data []byte, dst *User) bool {
	if *dst != (User{}) {
		return false
	}
	i := skipJSONSpace(data, 0)
	var staged User
	end, ok := fastDecodeUserAt(data, i, &staged, nil)
	if !ok || skipJSONSpace(data, end) != len(data) {
		return false
	}
	*dst = staged
	return true
}

func fastDecodeUserAt(data []byte, i int, dst *User, chat *Chat) (int, bool) {
	n := len(data)
	if i >= n || data[i] != '{' {
		return 0, false
	}
	i = skipJSONSpace(data, i+1)
	if i < n && data[i] == '}' {
		return i + 1, true
	}
	for {
		key, next, ok := scanPlainJSONString(data, i)
		if !ok {
			return 0, false
		}
		i = skipJSONSpace(data, next)
		if i >= n || data[i] != ':' {
			return 0, false
		}
		i = skipJSONSpace(data, i+1)
		if i >= n {
			return 0, false
		}
		switch string(key) {
		case "id":
			v, end, ok := scanJSONInt64(data, i)
			if !ok {
				return 0, false
			}
			dst.ID, i = v, end
		case "is_bot":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return 0, false
			}
			dst.IsBot, i = v, end
		case "first_name":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			// In private chats these immutable strings often match. Keep
			// the optional pointer fields independently writable.
			if chat != nil && chat.FirstName != nil && string(v) == *chat.FirstName {
				dst.FirstName = *chat.FirstName
			} else {
				dst.FirstName = string(v)
			}
			i = end
		case "last_name":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			s := string(v)
			dst.LastName, i = &s, end
		case "username":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			var s string
			if chat != nil && chat.Username != nil && string(v) == *chat.Username {
				s = *chat.Username
			} else {
				s = string(v)
			}
			dst.Username, i = &s, end
		case "language_code":
			v, end, ok := scanPlainJSONString(data, i)
			if !ok {
				return 0, false
			}
			s := string(v)
			dst.LanguageCode, i = &s, end
		case "is_premium":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return 0, false
			}
			b := v
			dst.IsPremium, i = &b, end
		case "added_to_attachment_menu":
			v, end, ok := scanJSONBool(data, i)
			if !ok {
				return 0, false
			}
			b := v
			dst.AddedToAttachmentMenu, i = &b, end
		default:
			return 0, false
		}
		i = skipJSONSpace(data, i)
		if i >= n {
			return 0, false
		}
		if data[i] == ',' {
			i = skipJSONSpace(data, i+1)
			continue
		}
		if data[i] == '}' {
			return i + 1, true
		}
		return 0, false
	}
}

func scanPlainJSONString(data []byte, i int) ([]byte, int, bool) {
	n := len(data)
	if i >= n || data[i] != '"' {
		return nil, 0, false
	}
	start := i + 1
	i = start
	hasHigh := false
	for i < n {
		c := data[i]
		if c == '"' {
			raw := data[start:i]
			if hasHigh && !utf8.Valid(raw) {
				return nil, 0, false
			}
			return raw, i + 1, true
		}
		if c == '\\' || c < 0x20 {
			return nil, 0, false
		}
		if c >= utf8.RuneSelf {
			hasHigh = true
		}
		i++
	}
	return nil, 0, false
}

func scanJSONInt64(data []byte, i int) (int64, int, bool) {
	n := len(data)
	if i >= n {
		return 0, 0, false
	}
	start := i
	if data[i] == '-' {
		i++
		if i >= n {
			return 0, 0, false
		}
	}
	if data[i] == '0' {
		i++
		if i < n && data[i] >= '0' && data[i] <= '9' {
			return 0, 0, false
		}
	} else if data[i] >= '1' && data[i] <= '9' {
		i++
		for i < n && data[i] >= '0' && data[i] <= '9' {
			i++
		}
	} else {
		return 0, 0, false
	}
	if i < n && (data[i] == '.' || data[i] == 'e' || data[i] == 'E') {
		return 0, 0, false
	}
	digits := i - start
	if data[start] != '-' && digits <= 18 {
		var v int64
		for p := start; p < i; p++ {
			v = v*10 + int64(data[p]-'0')
		}
		return v, i, true
	}
	v, err := strconv.ParseInt(string(data[start:i]), 10, 64)
	if err != nil {
		return 0, 0, false
	}
	return v, i, true
}

func scanJSONBool(data []byte, i int) (bool, int, bool) {
	n := len(data)
	if i+4 <= n && data[i] == 't' && data[i+1] == 'r' && data[i+2] == 'u' && data[i+3] == 'e' {
		return true, i + 4, true
	}
	if i+5 <= n && data[i] == 'f' && data[i+1] == 'a' && data[i+2] == 'l' && data[i+3] == 's' && data[i+4] == 'e' {
		return false, i + 5, true
	}
	return false, 0, false
}

// encodeSmallFlatParams encodes small flat JSON requests on a 256-byte stack
// buffer to avoid sync.Pool contention under high worker concurrency.
// Returns handled=false when a value requires JSON escaping or exceeds 256 B.
func encodeSmallFlatParams(params Params, keys []string, limit int64) ([]byte, bool, error) {
	var stack [256]byte
	b := append(stack[:0], '{')
	for i, k := range keys {
		if i != 0 {
			b = append(b, ',')
		}
		if len(b)+len(k)+4 > len(stack) {
			clear(b)
			return nil, false, nil
		}
		b = append(b, '"')
		b = append(b, k...)
		b = append(b, '"', ':')
		switch v := params[k].(type) {
		case string:
			if int64(len(v)) > limit-int64(len(b)) {
				clear(b)
				return nil, true, ErrLimit
			}
			if len(b)+len(v)+3 > len(stack) || !isPlainJSONString(v) {
				clear(b)
				return nil, false, nil
			}
			b = append(b, '"')
			b = append(b, v...)
			b = append(b, '"')
		case int:
			if len(b)+22 > len(stack) {
				clear(b)
				return nil, false, nil
			}
			b = strconv.AppendInt(b, int64(v), 10)
		case int32:
			if len(b)+13 > len(stack) {
				clear(b)
				return nil, false, nil
			}
			b = strconv.AppendInt(b, int64(v), 10)
		case int64:
			if len(b)+22 > len(stack) {
				clear(b)
				return nil, false, nil
			}
			b = strconv.AppendInt(b, v, 10)
		case bool:
			if len(b)+6 > len(stack) {
				clear(b)
				return nil, false, nil
			}
			b = strconv.AppendBool(b, v)
		case nil:
			if len(b)+5 > len(stack) {
				clear(b)
				return nil, false, nil
			}
			b = append(b, "null"...)
		}
		if int64(len(b)) >= limit {
			clear(b)
			return nil, true, ErrLimit
		}
	}
	b = append(b, '}')
	if int64(len(b)) > limit {
		clear(b)
		return nil, true, ErrLimit
	}
	out := make([]byte, len(b))
	copy(out, b)
	clear(b)
	return out, true, nil
}

func isPlainJSONString(value string) bool {
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c >= utf8.RuneSelf {
			r, size := utf8.DecodeRuneInString(value[i:])
			if (r != utf8.RuneError || size > 1) && r != '\u2028' && r != '\u2029' {
				i += size - 1
				continue
			}
			return false
		}
		if c < 0x20 || c == '"' || c == '\\' || c == '&' || c == '<' || c == '>' {
			return false
		}
	}
	return true
}
