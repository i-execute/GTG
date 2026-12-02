package runtime

import (
	"bytes"
	"encoding/json"
	"errors"
)

var ErrUpdate = errors.New("gtg runtime: invalid update")

type Transport uint8

const (
	TransportBotAPI Transport = iota + 1
	TransportMTProto
)

type Bytes []byte

type User struct {
	ID        int64
	Username  Bytes
	FirstName Bytes
	LastName  Bytes
	IsBot     bool
	Raw       []byte
}

type Chat struct {
	ID       int64
	Type     Bytes
	Title    Bytes
	Username Bytes
	Raw      []byte
}

type File struct {
	ID       Bytes
	UniqueID Bytes
	Name     Bytes
	MIMEType Bytes
	Size     int64
	Raw      []byte
}

type Message struct {
	ID       int64
	Date     int64
	Chat     Chat
	From     *User
	Text     Bytes
	Caption  Bytes
	Document *File
	Raw      []byte
}

type CallbackQuery struct {
	ID              Bytes
	From            User
	Message         *Message
	InlineMessageID Bytes
	Data            Bytes
	Raw             []byte
}

type InlineQuery struct {
	ID       Bytes
	From     User
	Query    Bytes
	Offset   Bytes
	Location []byte
	Raw      []byte
}

type ChosenInlineResult struct {
	ResultID Bytes
	From     User
	Query    Bytes
	Raw      []byte
}

type ChatMemberUpdate struct {
	Chat Chat
	From User
	Raw  []byte
}

type Update struct {
	ID                 int64
	Transport          Transport
	Message            *Message
	EditedMessage      *Message
	ChannelPost        *Message
	EditedChannelPost  *Message
	CallbackQuery      *CallbackQuery
	InlineQuery        *InlineQuery
	ChosenInlineResult *ChosenInlineResult
	ChatMember         *ChatMemberUpdate
	MyChatMember       *ChatMemberUpdate
	Raw                []byte
}

func (x Bytes) String() string {
	if len(x) == 0 {
		return ""
	}
	if bytes.IndexByte(x, '\\') < 0 && bytes.IndexByte(x, '"') < 0 {
		return string(x)
	}
	quoted := make([]byte, 0, len(x)+2)
	quoted = append(quoted, '"')
	quoted = append(quoted, x...)
	quoted = append(quoted, '"')
	var value string
	if json.Unmarshal(quoted, &value) != nil {
		return ""
	}
	return value
}

func (x Bytes) Equal(value string) bool {
	return x.String() == value
}

func (x Bytes) Copy() Bytes {
	return append(Bytes(nil), x...)
}

func (x Update) Copy() Update {
	return Update{
		ID:                 x.ID,
		Transport:          x.Transport,
		Message:            copyMessage(x.Message),
		EditedMessage:      copyMessage(x.EditedMessage),
		ChannelPost:        copyMessage(x.ChannelPost),
		EditedChannelPost:  copyMessage(x.EditedChannelPost),
		CallbackQuery:      copyCallbackQuery(x.CallbackQuery),
		InlineQuery:        copyInlineQuery(x.InlineQuery),
		ChosenInlineResult: copyChosenInlineResult(x.ChosenInlineResult),
		ChatMember:         copyChatMemberUpdate(x.ChatMember),
		MyChatMember:       copyChatMemberUpdate(x.MyChatMember),
		Raw:                append([]byte(nil), x.Raw...),
	}
}

func (x *Update) Release() {
	if x == nil {
		return
	}
	*x = Update{}
}

func (x Update) PrimaryMessage() *Message {
	if x.Message != nil {
		return x.Message
	}
	if x.EditedMessage != nil {
		return x.EditedMessage
	}
	if x.ChannelPost != nil {
		return x.ChannelPost
	}
	if x.EditedChannelPost != nil {
		return x.EditedChannelPost
	}
	if x.CallbackQuery != nil {
		return x.CallbackQuery.Message
	}
	return nil
}

func DecodeBotUpdate(data []byte) (Update, error) {
	if len(data) == 0 || !json.Valid(data) {
		return Update{}, ErrUpdate
	}
	identifier, ok := objectField(data, "update_id")
	if !ok {
		return Update{}, ErrUpdate
	}
	id, ok := integer(identifier)
	if !ok || id < 0 {
		return Update{}, ErrUpdate
	}
	result := Update{ID: id, Transport: TransportBotAPI, Raw: data}
	result.Message = decodeMessageField(data, "message")
	result.EditedMessage = decodeMessageField(data, "edited_message")
	result.ChannelPost = decodeMessageField(data, "channel_post")
	result.EditedChannelPost = decodeMessageField(data, "edited_channel_post")
	if value, ok := objectField(data, "callback_query"); ok {
		result.CallbackQuery = decodeCallbackQuery(value)
	}
	if value, ok := objectField(data, "inline_query"); ok {
		result.InlineQuery = decodeInlineQuery(value)
	}
	if value, ok := objectField(data, "chosen_inline_result"); ok {
		result.ChosenInlineResult = decodeChosenInlineResult(value)
	}
	if value, ok := objectField(data, "chat_member"); ok {
		result.ChatMember = decodeChatMemberUpdate(value)
	}
	if value, ok := objectField(data, "my_chat_member"); ok {
		result.MyChatMember = decodeChatMemberUpdate(value)
	}
	return result, nil
}

func decodeMessageField(data []byte, name string) *Message {
	value, ok := objectField(data, name)
	if !ok {
		return nil
	}
	return decodeMessage(value)
}

func decodeMessage(data []byte) *Message {
	identifier, ok := objectField(data, "message_id")
	if !ok {
		return nil
	}
	id, ok := integer(identifier)
	if !ok || id <= 0 {
		return nil
	}
	chatValue, ok := objectField(data, "chat")
	if !ok {
		return nil
	}
	chat := decodeChat(chatValue)
	if chat.ID == 0 {
		return nil
	}
	result := &Message{ID: id, Chat: chat, Raw: data}
	if date, ok := objectField(data, "date"); ok {
		result.Date, _ = integer(date)
	}
	if from, ok := objectField(data, "from"); ok {
		value := decodeUser(from)
		if value.ID != 0 {
			result.From = &value
		}
	}
	result.Text = stringField(data, "text")
	result.Caption = stringField(data, "caption")
	if document, ok := objectField(data, "document"); ok {
		result.Document = decodeFile(document)
	}
	return result
}

func decodeCallbackQuery(data []byte) *CallbackQuery {
	identifier := stringField(data, "id")
	from, ok := objectField(data, "from")
	if len(identifier) == 0 || !ok {
		return nil
	}
	result := &CallbackQuery{ID: identifier, From: decodeUser(from), Raw: data}
	result.Data = stringField(data, "data")
	result.InlineMessageID = stringField(data, "inline_message_id")
	if message, ok := objectField(data, "message"); ok {
		result.Message = decodeMessage(message)
	}
	return result
}

func decodeInlineQuery(data []byte) *InlineQuery {
	identifier := stringField(data, "id")
	from, ok := objectField(data, "from")
	if len(identifier) == 0 || !ok {
		return nil
	}
	result := &InlineQuery{ID: identifier, From: decodeUser(from), Query: stringField(data, "query"), Offset: stringField(data, "offset"), Raw: data}
	if location, ok := objectField(data, "location"); ok {
		result.Location = location
	}
	return result
}

func decodeChosenInlineResult(data []byte) *ChosenInlineResult {
	resultID := stringField(data, "result_id")
	from, ok := objectField(data, "from")
	if len(resultID) == 0 || !ok {
		return nil
	}
	return &ChosenInlineResult{ResultID: resultID, From: decodeUser(from), Query: stringField(data, "query"), Raw: data}
}

func decodeChatMemberUpdate(data []byte) *ChatMemberUpdate {
	chatValue, chatOK := objectField(data, "chat")
	fromValue, fromOK := objectField(data, "from")
	if !chatOK || !fromOK {
		return nil
	}
	chat := decodeChat(chatValue)
	from := decodeUser(fromValue)
	if chat.ID == 0 || from.ID == 0 {
		return nil
	}
	return &ChatMemberUpdate{Chat: chat, From: from, Raw: data}
}

func decodeUser(data []byte) User {
	identifier, ok := objectField(data, "id")
	if !ok {
		return User{}
	}
	id, ok := integer(identifier)
	if !ok || id == 0 {
		return User{}
	}
	result := User{ID: id, Raw: data, Username: stringField(data, "username"), FirstName: stringField(data, "first_name"), LastName: stringField(data, "last_name")}
	if bot, ok := objectField(data, "is_bot"); ok {
		result.IsBot = bytes.Equal(bot, []byte("true"))
	}
	return result
}

func decodeChat(data []byte) Chat {
	identifier, ok := objectField(data, "id")
	if !ok {
		return Chat{}
	}
	id, ok := integer(identifier)
	if !ok || id == 0 {
		return Chat{}
	}
	return Chat{ID: id, Type: stringField(data, "type"), Title: stringField(data, "title"), Username: stringField(data, "username"), Raw: data}
}

func decodeFile(data []byte) *File {
	identifier := stringField(data, "file_id")
	if len(identifier) == 0 {
		return nil
	}
	result := &File{ID: identifier, UniqueID: stringField(data, "file_unique_id"), Name: stringField(data, "file_name"), MIMEType: stringField(data, "mime_type"), Raw: data}
	if size, ok := objectField(data, "file_size"); ok {
		result.Size, _ = integer(size)
	}
	return result
}

func copyMessage(value *Message) *Message {
	if value == nil {
		return nil
	}
	result := *value
	result.Chat = copyChat(value.Chat)
	result.Raw = append([]byte(nil), value.Raw...)
	if value.From != nil {
		from := copyUser(*value.From)
		result.From = &from
	}
	result.Text = value.Text.Copy()
	result.Caption = value.Caption.Copy()
	result.Document = copyFile(value.Document)
	return &result
}

func copyCallbackQuery(value *CallbackQuery) *CallbackQuery {
	if value == nil {
		return nil
	}
	result := *value
	result.ID = value.ID.Copy()
	result.From = copyUser(value.From)
	result.Message = copyMessage(value.Message)
	result.InlineMessageID = value.InlineMessageID.Copy()
	result.Data = value.Data.Copy()
	result.Raw = append([]byte(nil), value.Raw...)
	return &result
}

func copyInlineQuery(value *InlineQuery) *InlineQuery {
	if value == nil {
		return nil
	}
	result := *value
	result.ID = value.ID.Copy()
	result.From = copyUser(value.From)
	result.Query = value.Query.Copy()
	result.Offset = value.Offset.Copy()
	result.Location = append([]byte(nil), value.Location...)
	result.Raw = append([]byte(nil), value.Raw...)
	return &result
}

func copyChosenInlineResult(value *ChosenInlineResult) *ChosenInlineResult {
	if value == nil {
		return nil
	}
	result := *value
	result.ResultID = value.ResultID.Copy()
	result.From = copyUser(value.From)
	result.Query = value.Query.Copy()
	result.Raw = append([]byte(nil), value.Raw...)
	return &result
}

func copyChatMemberUpdate(value *ChatMemberUpdate) *ChatMemberUpdate {
	if value == nil {
		return nil
	}
	result := *value
	result.Chat = copyChat(value.Chat)
	result.From = copyUser(value.From)
	result.Raw = append([]byte(nil), value.Raw...)
	return &result
}

func copyUser(value User) User {
	value.Username = value.Username.Copy()
	value.FirstName = value.FirstName.Copy()
	value.LastName = value.LastName.Copy()
	value.Raw = append([]byte(nil), value.Raw...)
	return value
}

func copyChat(value Chat) Chat {
	value.Type = value.Type.Copy()
	value.Title = value.Title.Copy()
	value.Username = value.Username.Copy()
	value.Raw = append([]byte(nil), value.Raw...)
	return value
}

func copyFile(value *File) *File {
	if value == nil {
		return nil
	}
	result := *value
	result.ID = value.ID.Copy()
	result.UniqueID = value.UniqueID.Copy()
	result.Name = value.Name.Copy()
	result.MIMEType = value.MIMEType.Copy()
	result.Raw = append([]byte(nil), value.Raw...)
	return &result
}

func objectField(data []byte, wanted string) ([]byte, bool) {
	index := skipSpace(data, 0)
	if index >= len(data) || data[index] != '{' {
		return nil, false
	}
	index++
	for {
		index = skipSpace(data, index)
		if index >= len(data) || data[index] == '}' {
			return nil, false
		}
		keyStart := index
		keyEnd, ok := scanString(data, index)
		if !ok {
			return nil, false
		}
		index = skipSpace(data, keyEnd)
		if index >= len(data) || data[index] != ':' {
			return nil, false
		}
		index = skipSpace(data, index+1)
		valueStart := index
		valueEnd, ok := scanValue(data, index)
		if !ok {
			return nil, false
		}
		if stringTokenEqual(data[keyStart:keyEnd], wanted) {
			return data[valueStart:valueEnd], true
		}
		index = skipSpace(data, valueEnd)
		if index >= len(data) || data[index] == '}' {
			return nil, false
		}
		if data[index] != ',' {
			return nil, false
		}
		index++
	}
}

func stringField(data []byte, name string) Bytes {
	value, ok := objectField(data, name)
	if !ok || len(value) < 2 || value[0] != '"' || value[len(value)-1] != '"' {
		return nil
	}
	return Bytes(value[1 : len(value)-1])
}

func integer(data []byte) (int64, bool) {
	if len(data) == 0 {
		return 0, false
	}
	negative := false
	index := 0
	if data[0] == '-' {
		negative = true
		index++
	}
	if index == len(data) {
		return 0, false
	}
	var value int64
	for ; index < len(data); index++ {
		if data[index] < '0' || data[index] > '9' || value > (1<<63-1)/10 {
			return 0, false
		}
		value = value*10 + int64(data[index]-'0')
	}
	if negative {
		return -value, true
	}
	return value, true
}

func stringTokenEqual(token []byte, wanted string) bool {
	return len(token) == len(wanted)+2 && token[0] == '"' && token[len(token)-1] == '"' && bytes.Equal(token[1:len(token)-1], []byte(wanted))
}

func skipSpace(data []byte, index int) int {
	for index < len(data) && (data[index] == ' ' || data[index] == '\n' || data[index] == '\r' || data[index] == '\t') {
		index++
	}
	return index
}

func scanString(data []byte, index int) (int, bool) {
	if index >= len(data) || data[index] != '"' {
		return 0, false
	}
	for index = index + 1; index < len(data); index++ {
		switch data[index] {
		case '\\':
			index++
			if index >= len(data) {
				return 0, false
			}
		case '"':
			return index + 1, true
		}
	}
	return 0, false
}

func scanValue(data []byte, index int) (int, bool) {
	if index >= len(data) {
		return 0, false
	}
	switch data[index] {
	case '"':
		return scanString(data, index)
	case '{':
		return scanComposite(data, index, '{', '}')
	case '[':
		return scanComposite(data, index, '[', ']')
	default:
		end := index
		for end < len(data) && data[end] != ',' && data[end] != '}' && data[end] != ']' && data[end] != ' ' && data[end] != '\n' && data[end] != '\r' && data[end] != '\t' {
			end++
		}
		if end == index {
			return 0, false
		}
		return end, true
	}
}

func scanComposite(data []byte, index int, open, close byte) (int, bool) {
	depth := 0
	for index < len(data) {
		switch data[index] {
		case '"':
			end, ok := scanString(data, index)
			if !ok {
				return 0, false
			}
			index = end
			continue
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return index + 1, true
			}
		}
		index++
	}
	return 0, false
}
