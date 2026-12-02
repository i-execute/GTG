package ephemeral

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedEphemeralWelcomeMessages interface {
	core.Value
	isBoxedEphemeralWelcomeMessages()
}

type MethodEphemeralDeleteAllWelcomeMessages_734F9721 struct {
	FPeer1 core.Value
}

func (*MethodEphemeralDeleteAllWelcomeMessages_734F9721) TLID() uint32 { return 0x734f9721 }
func (*MethodEphemeralDeleteAllWelcomeMessages_734F9721) TLName() string {
	return "ephemeral.deleteAllWelcomeMessages"
}
func NewMethodEphemeralDeleteAllWelcomeMessages_734F9721() *MethodEphemeralDeleteAllWelcomeMessages_734F9721 {
	return &MethodEphemeralDeleteAllWelcomeMessages_734F9721{}
}

type MethodEphemeralDeleteMessage_92F6E797 struct {
	FFlags1      uint32
	FPeer2       core.Value
	FReceiverId3 core.Value
	FId4         int32
}

func (*MethodEphemeralDeleteMessage_92F6E797) TLID() uint32   { return 0x92f6e797 }
func (*MethodEphemeralDeleteMessage_92F6E797) TLName() string { return "ephemeral.deleteMessage" }
func NewMethodEphemeralDeleteMessage_92F6E797() *MethodEphemeralDeleteMessage_92F6E797 {
	return &MethodEphemeralDeleteMessage_92F6E797{}
}

type MethodEphemeralDeleteWelcomeMessage_E882A9E1 struct {
	FPeer1 core.Value
	FId2   int32
}

func (*MethodEphemeralDeleteWelcomeMessage_E882A9E1) TLID() uint32 { return 0xe882a9e1 }
func (*MethodEphemeralDeleteWelcomeMessage_E882A9E1) TLName() string {
	return "ephemeral.deleteWelcomeMessage"
}
func NewMethodEphemeralDeleteWelcomeMessage_E882A9E1() *MethodEphemeralDeleteWelcomeMessage_E882A9E1 {
	return &MethodEphemeralDeleteWelcomeMessage_E882A9E1{}
}

type MethodEphemeralEditMessage_CF9C725B struct {
	FFlags1        uint32
	FInvertMedia2  bool
	FWelcome3      bool
	FPeer4         core.Value
	FReceiverId5   core.Value
	FId6           int32
	FMessage7      *core.String
	FMedia8        core.Value
	FEntities9     *[]core.Value
	FReplyMarkup10 core.Value
	FRichMessage11 core.Value
}

func (*MethodEphemeralEditMessage_CF9C725B) TLID() uint32   { return 0xcf9c725b }
func (*MethodEphemeralEditMessage_CF9C725B) TLName() string { return "ephemeral.editMessage" }
func NewMethodEphemeralEditMessage_CF9C725B() *MethodEphemeralEditMessage_CF9C725B {
	return &MethodEphemeralEditMessage_CF9C725B{}
}

type MethodEphemeralGetCallbackAnswer_3FA464C8 struct {
	FFlags1 uint32
	FPeer2  core.Value
	FId3    int32
	FData4  *core.Bytes
}

func (*MethodEphemeralGetCallbackAnswer_3FA464C8) TLID() uint32 { return 0x3fa464c8 }
func (*MethodEphemeralGetCallbackAnswer_3FA464C8) TLName() string {
	return "ephemeral.getCallbackAnswer"
}
func NewMethodEphemeralGetCallbackAnswer_3FA464C8() *MethodEphemeralGetCallbackAnswer_3FA464C8 {
	return &MethodEphemeralGetCallbackAnswer_3FA464C8{}
}

type MethodEphemeralGetWelcomeMessages_DB9AC18D struct {
	FPeer1 core.Value
	FHash2 int64
}

func (*MethodEphemeralGetWelcomeMessages_DB9AC18D) TLID() uint32 { return 0xdb9ac18d }
func (*MethodEphemeralGetWelcomeMessages_DB9AC18D) TLName() string {
	return "ephemeral.getWelcomeMessages"
}
func NewMethodEphemeralGetWelcomeMessages_DB9AC18D() *MethodEphemeralGetWelcomeMessages_DB9AC18D {
	return &MethodEphemeralGetWelcomeMessages_DB9AC18D{}
}

type MethodEphemeralReportMessage_8704F2BF struct {
	FPeer1    core.Value
	FId2      int32
	FOption3  core.Bytes
	FMessage4 core.String
}

func (*MethodEphemeralReportMessage_8704F2BF) TLID() uint32   { return 0x8704f2bf }
func (*MethodEphemeralReportMessage_8704F2BF) TLName() string { return "ephemeral.reportMessage" }
func NewMethodEphemeralReportMessage_8704F2BF() *MethodEphemeralReportMessage_8704F2BF {
	return &MethodEphemeralReportMessage_8704F2BF{}
}

type MethodEphemeralSendMessage_BA8D5F35 struct {
	FFlags1        uint32
	FInvertMedia2  bool
	FWelcome3      bool
	FAnchor4       bool
	FNoforwards5   bool
	FPeer6         core.Value
	FReceiverId7   core.Value
	FQueryId8      *int64
	FMessage9      core.String
	FEntities10    *[]core.Value
	FMedia11       core.Value
	FReplyMarkup12 core.Value
	FRichMessage13 core.Value
	FRandomId14    int64
	FReplyTo15     core.Value
}

func (*MethodEphemeralSendMessage_BA8D5F35) TLID() uint32   { return 0xba8d5f35 }
func (*MethodEphemeralSendMessage_BA8D5F35) TLName() string { return "ephemeral.sendMessage" }
func NewMethodEphemeralSendMessage_BA8D5F35() *MethodEphemeralSendMessage_BA8D5F35 {
	return &MethodEphemeralSendMessage_BA8D5F35{}
}

type ConstructorEphemeralWelcomeMessages_104FC872 struct {
	FHash1     int64
	FMessages2 []core.Value
}

func (*ConstructorEphemeralWelcomeMessages_104FC872) TLID() uint32 { return 0x104fc872 }
func (*ConstructorEphemeralWelcomeMessages_104FC872) TLName() string {
	return "ephemeral.welcomeMessages"
}
func (*ConstructorEphemeralWelcomeMessages_104FC872) isBoxedEphemeralWelcomeMessages() {}
func NewConstructorEphemeralWelcomeMessages_104FC872() *ConstructorEphemeralWelcomeMessages_104FC872 {
	return &ConstructorEphemeralWelcomeMessages_104FC872{}
}

type ConstructorEphemeralWelcomeMessagesNotModified_59FFDB31 struct {
}

func (*ConstructorEphemeralWelcomeMessagesNotModified_59FFDB31) TLID() uint32 { return 0x59ffdb31 }
func (*ConstructorEphemeralWelcomeMessagesNotModified_59FFDB31) TLName() string {
	return "ephemeral.welcomeMessagesNotModified"
}
func (*ConstructorEphemeralWelcomeMessagesNotModified_59FFDB31) isBoxedEphemeralWelcomeMessages() {}
func NewConstructorEphemeralWelcomeMessagesNotModified_59FFDB31() *ConstructorEphemeralWelcomeMessagesNotModified_59FFDB31 {
	return &ConstructorEphemeralWelcomeMessagesNotModified_59FFDB31{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "ephemeral.deleteAllWelcomeMessages", Constructor: 0x734f9721, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodEphemeralDeleteAllWelcomeMessages_734F9721{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.deleteMessage", Constructor: 0x92f6e797, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "receiver_id", Type: "InputUser", Flag: -1, Index: 2}, {Name: "id", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodEphemeralDeleteMessage_92F6E797{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.deleteWelcomeMessage", Constructor: 0xe882a9e1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodEphemeralDeleteWelcomeMessage_E882A9E1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.editMessage", Constructor: 0xcf9c725b, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "welcome", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "peer", Type: "flags.7?InputPeer", Flag: 7, Index: 3}, {Name: "receiver_id", Type: "InputUser", Flag: -1, Index: 4}, {Name: "id", Type: "int", Flag: -1, Index: 5}, {Name: "message", Type: "flags.0?string", Flag: 0, Index: 6}, {Name: "media", Type: "flags.3?InputMedia", Flag: 3, Index: 7}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 8}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 9}, {Name: "rich_message", Type: "flags.4?InputRichMessage", Flag: 4, Index: 10}}}, func() core.Value { return &MethodEphemeralEditMessage_CF9C725B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.getCallbackAnswer", Constructor: 0x3fa464c8, Result: "messages.BotCallbackAnswer", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "data", Type: "flags.1?bytes", Flag: 1, Index: 3}}}, func() core.Value { return &MethodEphemeralGetCallbackAnswer_3FA464C8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.getWelcomeMessages", Constructor: 0xdb9ac18d, Result: "ephemeral.WelcomeMessages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodEphemeralGetWelcomeMessages_DB9AC18D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.reportMessage", Constructor: 0x8704f2bf, Result: "ReportResult", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "option", Type: "bytes", Flag: -1, Index: 2}, {Name: "message", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodEphemeralReportMessage_8704F2BF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.sendMessage", Constructor: 0xba8d5f35, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.6?true", Flag: 6, Index: 1}, {Name: "welcome", Type: "flags.7?true", Flag: 7, Index: 2}, {Name: "anchor", Type: "flags.9?true", Flag: 9, Index: 3}, {Name: "noforwards", Type: "flags.10?true", Flag: 10, Index: 4}, {Name: "peer", Type: "flags.8?InputPeer", Flag: 8, Index: 5}, {Name: "receiver_id", Type: "InputUser", Flag: -1, Index: 6}, {Name: "query_id", Type: "flags.0?long", Flag: 0, Index: 7}, {Name: "message", Type: "string", Flag: -1, Index: 8}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 9}, {Name: "media", Type: "flags.2?InputMedia", Flag: 2, Index: 10}, {Name: "reply_markup", Type: "flags.3?ReplyMarkup", Flag: 3, Index: 11}, {Name: "rich_message", Type: "flags.4?InputRichMessage", Flag: 4, Index: 12}, {Name: "random_id", Type: "long", Flag: -1, Index: 13}, {Name: "reply_to", Type: "flags.5?InputReplyTo", Flag: 5, Index: 14}}}, func() core.Value { return &MethodEphemeralSendMessage_BA8D5F35{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.welcomeMessages", Constructor: 0x104fc872, Result: "ephemeral.WelcomeMessages", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<EphemeralMessage>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorEphemeralWelcomeMessages_104FC872{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ephemeral.welcomeMessagesNotModified", Constructor: 0x59ffdb31, Result: "ephemeral.WelcomeMessages", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorEphemeralWelcomeMessagesNotModified_59FFDB31{} }); err != nil {
		return err
	}
	return nil
}
