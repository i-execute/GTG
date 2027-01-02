package runtime

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"github.com/i-execute/GTG/internal/mask"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/i-execute/GTG/entities"
	"github.com/i-execute/GTG/schema"
	"github.com/i-execute/GTG/tl"
	"github.com/i-execute/GTG/updates"
)

var ErrMTProto = errors.New("gtg runtime: mtproto rejected")

type MTProtoTransport interface {
	Run(context.Context, Handler) error
	Send(context.Context, int64, FormattedText) error
}

type BotAuthorizer interface {
	AuthorizeBot(context.Context, []byte) (tl.Dynamic, error)
}

type MTProtoAdapter struct {
	mu        sync.Mutex
	caller    updates.Caller
	state     *updates.State
	cache     *entities.Cache
	interval  time.Duration
	running   bool
	unhandled *updates.Handler
}

func NewMTProtoAdapter(caller updates.Caller, state *updates.State, cache *entities.Cache, interval time.Duration) (*MTProtoAdapter, error) {
	if caller == nil || state == nil || cache == nil || interval < 100*time.Millisecond || interval > time.Minute {
		return nil, ErrMTProto
	}
	return &MTProtoAdapter{caller: caller, state: state, cache: cache, interval: interval}, nil
}

func (x *MTProtoAdapter) OnUnhandled(handler updates.Handler) error {
	if x == nil {
		return ErrMTProto
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.running {
		return ErrMTProto
	}
	if handler == nil {
		x.unhandled = nil
	} else {
		x.unhandled = &handler
	}
	return nil
}

func (x *MTProtoAdapter) AuthorizeBot(ctx context.Context, token []byte) error {
	if x == nil || ctx == nil || len(token) == 0 {
		return ErrMTProto
	}
	if s, ok := x.caller.(interface {
		AuthorizeBotSession(context.Context, []byte) error
	}); ok {
		return s.AuthorizeBotSession(ctx, token)
	}
	authorizer, ok := x.caller.(BotAuthorizer)
	if !ok {
		return ErrTransport
	}
	_, err := authorizer.AuthorizeBot(ctx, token)
	return err
}

func (x *MTProtoAdapter) Run(ctx context.Context, dispatch Handler) error {
	if x == nil || ctx == nil || dispatch == nil {
		return ErrMTProto
	}
	x.mu.Lock()
	if x.running {
		x.mu.Unlock()
		return ErrMTProto
	}
	x.running = true
	unhandled := x.unhandled
	x.mu.Unlock()
	defer func() {
		x.mu.Lock()
		x.running = false
		x.mu.Unlock()
	}()
	engine, err := updates.NewTelegramEngine(x.state, x.caller, x.cache, func(ctx context.Context, value tl.Dynamic) error {
		active, sourced := updates.DecodingSchema(ctx)
		if !sourced {
			if source, ok := x.caller.(interface{ ActiveSchema() *tl.Schema }); ok {
				active = source.ActiveSchema()
			}
		}
		updates, err := DecodeMTProtoUpdateWithSchema(value, active)
		if err != nil {
			return err
		}
		if len(updates) == 0 && unhandled != nil {
			return (*unhandled)(ctx, value)
		}
		for index := range updates {
			update := updates[index]
			if sourced && active == nil {
				if m := update.PrimaryMessage(); m != nil {
					m.Raw = nil
				}
			}
			err := dispatch(ctx, update)
			update.Release()
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if source, ok := x.caller.(dynamicUpdateStream); ok && source.UpdateStreamEnabled() {
		return runPush(ctx, source, engine, 15*time.Minute)
	}
	fetch := engine.CatchUp
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := fetch(ctx); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		fetch = engine.Recover
		timer := time.NewTimer(x.interval)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (x *MTProtoAdapter) Send(ctx context.Context, chatID int64, text FormattedText) error {
	return x.sendText(ctx, ReplyTarget{ChatID: chatID}, text)
}

func (x *MTProtoAdapter) sendText(ctx context.Context, target ReplyTarget, text FormattedText) error {
	chatID := target.ChatID
	if x == nil || x.cache == nil || ctx == nil || chatID == 0 || text.Text == "" {
		return ErrMTProto
	}
	if !utf8.ValidString(text.Text) {
		return ErrFormat
	}
	peer, ok := x.cache.PeerByMarkedID(chatID)
	if !ok {
		return entities.ErrEntity
	}
	var randomID [8]byte
	if _, err := rand.Read(randomID[:]); err != nil {
		return err
	}
	fields := map[string]any{
		"peer":      peer,
		"message":   text.Text,
		"random_id": int64(binary.LittleEndian.Uint64(randomID[:])),
	}
	if len(text.Entities) != 0 {
		ents, err := text.MTProtoEntitiesWithCache(x.cache)
		if err != nil {
			return err
		}
		items := make([]any, len(ents))
		for i, ent := range ents {
			items[i] = ent
		}
		fields["entities"] = items
	}
	active, send, err := x.outbound(ctx)
	if err != nil {
		return err
	}
	method := mask.MessagesSendMessage.String()
	if reply, ok := target.nativeReply(); ok {
		if target.MessageID > 0 && target.TopicID == 0 && scalarTextReply(active, method) {
			fields["reply_to_msg_id"] = int32(target.MessageID)
		} else {
			fields["reply_to"] = reply
		}
	}
	_, err = checkedOutbound(ctx, active, send, tl.Dynamic{Name: method, Fields: fields})
	return err
}

func DecodeMTProtoMessageValue(value tl.Dynamic) *Message {
	return DecodeMTProtoMessageWithSchema(value, nil)
}

func DecodeMTProtoMessageWithSchema(value tl.Dynamic, active *tl.Schema) *Message {
	return decodeMTProtoMessage(value, active)
}

func DecodeMTProtoUpdate(value tl.Dynamic) ([]Update, error) {
	return DecodeMTProtoUpdateWithSchema(value, nil)
}

func DecodeMTProtoUpdateWithSchema(value tl.Dynamic, active *tl.Schema) ([]Update, error) {
	out, err := projectMTProtoUpdate(value, active)
	if err == nil && len(out) > 0 {
		original := copySource(value)
		for i := range out {
			out[i].native = &original
		}
	}
	return out, err
}

func (x Update) NativeEvent() (tl.Dynamic, bool) {
	if x.Transport != TransportMTProto || x.native == nil {
		return tl.Dynamic{}, false
	}
	return copySource(*x.native), true
}

func projectMTProtoUpdate(value tl.Dynamic, active *tl.Schema) ([]Update, error) {
	switch value.Name {
	case "updateNewMessage", "updateNewChannelMessage", "updateEditMessage", "updateEditChannelMessage":
		message, ok := value.Fields["message"].(tl.Dynamic)
		if !ok {
			return nil, ErrMTProto
		}
		if message.Name != "message" && message.Name != "messageService" {
			return nil, nil
		}
		converted := decodeMTProtoMessage(message, active)
		if converted == nil {
			return nil, ErrMTProto
		}
		update := Update{Transport: TransportMTProto}
		switch value.Name {
		case "updateNewMessage":
			update.Message = converted
		case "updateNewChannelMessage":
			if dynamicBool(message.Fields["post"]) {
				update.ChannelPost = converted
			} else {
				update.Message = converted
			}
		case "updateEditMessage":
			update.EditedMessage = converted
		case "updateEditChannelMessage":
			if dynamicBool(message.Fields["post"]) {
				update.EditedChannelPost = converted
			} else {
				update.EditedMessage = converted
			}
		}
		update.ID = converted.ID
		return []Update{update}, nil
	case "updateShortMessage":
		message := decodeMTProtoShortMessage(value, false)
		if message == nil {
			return nil, ErrMTProto
		}
		return []Update{{ID: message.ID, Transport: TransportMTProto, Message: message}}, nil
	case "updateShortChatMessage":
		message := decodeMTProtoShortMessage(value, true)
		if message == nil {
			return nil, ErrMTProto
		}
		return []Update{{ID: message.ID, Transport: TransportMTProto, Message: message}}, nil
	case "updateBotCallbackQuery", "updateInlineBotCallbackQuery", "updateBusinessBotCallbackQuery":
		callback := decodeMTProtoCallback(value, active)
		if callback == nil {
			return nil, ErrMTProto
		}
		return []Update{{Transport: TransportMTProto, CallbackQuery: callback}}, nil
	case "updateDeleteMessages", "updateDeleteChannelMessages":
		update := Update{Transport: TransportMTProto}
		if value.Name == "updateDeleteChannelMessages" {
			var ok bool
			update.DeletedChatID, ok = markedField(entities.Channel, value.Fields["channel_id"])
			if !ok {
				return nil, ErrMTProto
			}
		}
		switch ids := value.Fields["messages"].(type) {
		case []any:
			update.DeletedMessages = make([]int32, len(ids))
			for i, raw := range ids {
				id, ok := dynamicInt64(raw)
				if !ok || id <= 0 || id > 1<<31-1 {
					return nil, ErrMTProto
				}
				update.DeletedMessages[i] = int32(id)
			}
		case []int32:
			for _, id := range ids {
				if id <= 0 {
					return nil, ErrMTProto
				}
			}
			update.DeletedMessages = append([]int32(nil), ids...)
		default:
			return nil, ErrMTProto
		}
		return []Update{update}, nil
	case "updateMessageReactions", "updateBotMessageReaction", "updateBotMessageReactions":
		reactions := decodeMTReactionUpdate(value)
		if reactions == nil {
			return nil, ErrMTProto
		}
		return []Update{{Transport: TransportMTProto, Reactions: reactions}}, nil
	case "updateChatParticipant", "updateChannelParticipant":
		update := Update{Transport: TransportMTProto}
		member := &ChatMemberUpdate{}
		peerName := "peerChat"
		if value.Name == "updateChannelParticipant" {
			peerName = "peerChannel"
		}
		member.Chat = dynamicChat(tl.Dynamic{Name: peerName, Fields: value.Fields})
		if member.Chat.ID == 0 {
			return nil, ErrMTProto
		}
		if actor, ok := value.Fields["actor_id"]; ok {
			member.From.ID, _ = markedField(entities.User, actor)
		}
		if user, ok := value.Fields["user_id"]; ok {
			member.UserID, _ = markedField(entities.User, user)
		}
		before, knownBefore := mtMemberPresent(value.Fields["prev_participant"])
		after, knownAfter := mtMemberPresent(value.Fields["new_participant"])
		if knownBefore && knownAfter {
			member.Joined, member.Left = !before && after, before && !after
		}
		update.ChatMember = member
		return []Update{update}, nil
	case "updateBotInlineSend":
		userID, ok := markedField(entities.User, value.Fields["user_id"])
		resultID, rOK := value.Fields["id"].(string)
		query, qOK := value.Fields["query"].(string)
		if !ok || userID == 0 || !rOK || len(resultID) == 0 || !qOK {
			return nil, ErrMTProto
		}
		r := &ChosenInlineResult{ResultID: telegramText(resultID), Query: telegramText(query), From: User{ID: userID}}
		if p, ok := mtLocation(value.Fields["geo"]); ok {
			r.Origin = &p
		}
		if raw, has := value.Fields["msg_id"]; has {
			target, ok := inlineTarget(raw, active)
			if !ok {
				return nil, ErrMTProto
			}
			r.MTProtoInlineID = &target
		}
		return []Update{{Transport: TransportMTProto, ChosenInlineResult: r}}, nil
	case "updateBotInlineQuery":
		query := decodeMTProtoInlineQuery(value)
		if query == nil {
			return nil, ErrMTProto
		}
		return []Update{{Transport: TransportMTProto, InlineQuery: query}}, nil
	default:
		return nil, nil
	}
}

func mtMemberPresent(value any) (bool, bool) {
	if value == nil {
		return false, true
	}
	p, ok := value.(tl.Dynamic)
	if !ok {
		return false, false
	}
	switch p.Name {
	case "chatParticipant", "chatParticipantAdmin", "chatParticipantCreator", "channelParticipant", "channelParticipantSelf", "channelParticipantCreator", "channelParticipantAdmin":
		return true, true
	case "channelParticipantLeft":
		return false, true
	case "channelParticipantBanned":
		return !dynamicBool(p.Fields["left"]), true
	default:
		return false, false
	}
}

func decodeMTProtoMessage(value tl.Dynamic, active *tl.Schema) *Message {
	if value.Name != "message" && value.Name != "messageService" {
		return nil
	}

	identifier, ok := dynamicInt64(value.Fields["id"])
	if !ok || identifier <= 0 {
		return nil
	}
	peer, modern := value.Fields["peer_id"]
	chat := dynamicChat(peer)
	var legacySender int64
	if !modern && isLegacyRecipient(active, value) {
		chat = dynamicChat(value.Fields["to_id"])
		if raw, ok := value.Fields["from_id"]; ok {
			var valid bool
			sender, exact := raw.(int32)
			legacySender, valid = markedField(entities.User, sender)
			if !exact || !valid {
				return nil
			}
		}
		if chat.Type.Equal("private") && !dynamicBool(value.Fields["out"]) {
			chat.ID = legacySender
		}
	}
	if chat.ID == 0 {
		return nil
	}
	if chat.Type.Equal("channel") && !dynamicBool(value.Fields["post"]) {
		chat.Type = Bytes("supergroup")
	}
	text, _ := value.Fields["message"].(string)
	message := &Message{Attrs: value.Fields, ID: identifier, Chat: chat, Text: telegramText(text), Raw: nil}
	if date, ok := dynamicInt64(value.Fields["date"]); ok {
		message.Date = date
	}
	if legacySender != 0 {
		message.From = &User{ID: legacySender}
	} else if peer, present := value.Fields["from_id"]; present {
		if from := dynamicUser(peer); from.ID != 0 {
			message.From = &from
		} else if sender := dynamicChat(peer); sender.ID < 0 {
			if sender.ID == chat.ID {
				sender = chat
			}
			message.SenderChat = &sender
		}
	} else if chat.Type.Equal("channel") && dynamicBool(value.Fields["post"]) {
		sender := chat
		message.SenderChat = &sender
	} else if chat.Type.Equal("private") && !dynamicBool(value.Fields["out"]) {
		message.From = &User{ID: chat.ID}
	}
	applyMTProtoFields(message, value)
	if !modern && message.Reply == nil {
		if reply, ok := value.Fields["reply_to_msg_id"].(int32); ok && reply > 0 {
			message.Reply = &ReplyInfo{MessageID: int64(reply)}
		}
	}
	if active == nil {
		active = schema.Builtin()
	}
	if encoded, err := active.EncodeStrict(value); err == nil {
		message.Raw = encoded
	}
	return message
}

func isLegacyRecipient(active *tl.Schema, value tl.Dynamic) bool {
	if active == nil || value.Fields["to_id"] == nil {
		return false
	}
	d, ok := active.Declaration(value.Name)
	if !ok {
		return false
	}
	found := false
	for _, f := range d.Fields {
		switch f.Name {
		case "peer_id":
			return false
		case "to_id":
			found = f.Flag < 0 && f.Type == "Peer"
		}
	}
	return found
}

func decodeMTProtoShortMessage(value tl.Dynamic, group bool) *Message {
	identifier, idOK := dynamicInt64(value.Fields["id"])
	senderField := "user_id"
	if group {
		senderField = "from_id"
	}
	userID, ok := markedField(entities.User, value.Fields[senderField])
	if !idOK || identifier <= 0 || !ok || userID <= 0 {
		return nil
	}
	chat := Chat{ID: userID, Type: Bytes("private")}
	if group {
		chatID, ok := markedField(entities.Chat, value.Fields["chat_id"])
		if !ok {
			return nil
		}
		chat = Chat{ID: chatID, Type: Bytes("group")}
	}
	text, _ := value.Fields["message"].(string)
	message := &Message{Attrs: value.Fields, ID: identifier, Chat: chat, Text: telegramText(text)}
	applyMTProtoFields(message, value)
	if group || !message.Outgoing {
		message.From = &User{ID: userID}
	}
	if date, ok := dynamicInt64(value.Fields["date"]); ok {
		message.Date = date
	}
	return message
}

func decodeMTProtoCallback(value tl.Dynamic, active *tl.Schema) *CallbackQuery {
	identifier, idOK := dynamicInt64(value.Fields["query_id"])
	userID, userOK := markedField(entities.User, value.Fields["user_id"])
	if !idOK || !userOK || identifier == 0 || userID <= 0 {
		return nil
	}
	q := &CallbackQuery{ID: Bytes(strconv.FormatInt(identifier, 10)), From: User{ID: userID}}
	if ci, ok := dynamicInt64(value.Fields["chat_instance"]); ok {
		q.ChatInstance = Bytes(strconv.FormatInt(ci, 10))
	}
	if game, ok := value.Fields["game_short_name"].(string); ok {
		q.GameShortName = telegramText(game)
	}
	if raw, ok := value.Fields["data"].([]byte); ok {
		if utf8.Valid(raw) {
			q.Data = telegramText(string(raw))
		} else {
			q.Data = Bytes(bytes.Clone(raw))
			q.binaryPayload = bytes.Clone(raw)
		}
	}
	switch value.Name {
	case "updateInlineBotCallbackQuery":
		target, ok := inlineTarget(value.Fields["msg_id"], active)
		if !ok {
			return nil
		}
		q.MTProtoInlineID = &target
	case "updateBusinessBotCallbackQuery":
		m, ok := value.Fields["message"].(tl.Dynamic)
		if !ok {
			return nil
		}
		q.Message = decodeMTProtoMessage(m, active)
		if q.Message == nil {
			return nil
		}
		id, ok := value.Fields["connection_id"].(string)
		if !ok || id == "" {
			return nil
		}
		q.BusinessConnectionID = telegramText(id)
	default:
		chat := dynamicChat(value.Fields["peer"])
		messageID, messageOK := dynamicInt64(value.Fields["msg_id"])
		if chat.ID == 0 || !messageOK || messageID <= 0 {
			return nil
		}
		q.Message = &Message{ID: messageID, Chat: chat}
	}
	return q
}

func inlineTarget(raw any, active *tl.Schema) (tl.Dynamic, bool) {
	target, ok := raw.(tl.Dynamic)
	if !ok {
		return tl.Dynamic{}, false
	}
	if active == nil {
		active = schema.Builtin()
	}
	d, ok := active.Declaration(target.Name)
	return target, ok && !d.Function && d.Result == "InputBotInlineMessageID"
}

func decodeMTProtoInlineQuery(value tl.Dynamic) *InlineQuery {
	identifier, idOK := dynamicInt64(value.Fields["query_id"])
	userID, userOK := markedField(entities.User, value.Fields["user_id"])
	query, queryOK := value.Fields["query"].(string)
	if !idOK || !userOK || !queryOK || identifier == 0 || userID == 0 {
		return nil
	}
	offset, _ := value.Fields["offset"].(string)
	q := &InlineQuery{ID: Bytes(strconv.FormatInt(identifier, 10)), From: User{ID: userID}, Query: telegramText(query), Offset: telegramText(offset)}
	if p, ok := mtLocation(value.Fields["geo"]); ok {
		q.Origin = &p
	}
	if p, ok := value.Fields["peer_type"].(tl.Dynamic); ok {
		switch p.Name {
		case "inlineQueryPeerTypeSameBotPM":
			q.ChatType = Bytes("sender")
		case "inlineQueryPeerTypePM", "inlineQueryPeerTypeBotPM":
			q.ChatType = Bytes("private")
		case "inlineQueryPeerTypeChat":
			q.ChatType = Bytes("group")
		case "inlineQueryPeerTypeMegagroup":
			q.ChatType = Bytes("supergroup")
		case "inlineQueryPeerTypeBroadcast":
			q.ChatType = Bytes("channel")
		}
	}
	return q
}

func markedField(kind entities.Kind, raw any) (int64, bool) {
	n, ok := dynamicInt64(raw)
	if !ok {
		return 0, false
	}
	return entities.MarkedID(kind, n)
}
func dynamicChat(value any) Chat {
	d, ok := value.(tl.Dynamic)
	if !ok {
		return Chat{}
	}
	var id int64
	var kind string
	switch d.Name {
	case "peerUser":
		id, ok = markedField(entities.User, d.Fields["user_id"])
		kind = "private"
	case "peerChat":
		id, ok = markedField(entities.Chat, d.Fields["chat_id"])
		kind = "group"
	case "peerChannel":
		id, ok = markedField(entities.Channel, d.Fields["channel_id"])
		kind = "channel"
	default:
		return Chat{}
	}
	if !ok {
		return Chat{}
	}
	return Chat{ID: id, Type: Bytes(kind)}
}
func dynamicUser(value any) User {
	d, ok := value.(tl.Dynamic)
	if !ok || d.Name != "peerUser" {
		return User{}
	}
	id, ok := markedField(entities.User, d.Fields["user_id"])
	if !ok {
		return User{}
	}
	return User{ID: id}
}

func dynamicInt64(value any) (int64, bool) {
	switch value := value.(type) {
	case int:
		return int64(value), true
	case int32:
		return int64(value), true
	case int64:
		return value, true
	}
	return 0, false
}
