package hot

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedMessage interface {
	core.Value
	isBoxedMessage()
}
type BoxedUpdates interface {
	core.Value
	isBoxedUpdates()
}
type BoxedMessagesMessages interface {
	core.Value
	isBoxedMessagesMessages()
}
type BoxedUpdatesDifference interface {
	core.Value
	isBoxedUpdatesDifference()
}

type ConstructorMessage_7600B9D3 struct {
	FFlags1                    uint32
	FOut2                      bool
	FMentioned3                bool
	FMediaUnread4              bool
	FSilent5                   bool
	FPost6                     bool
	FFromScheduled7            bool
	FLegacy8                   bool
	FEditHide9                 bool
	FPinned10                  bool
	FNoforwards11              bool
	FInvertMedia12             bool
	FFlags213                  uint32
	FOffline14                 bool
	FVideoProcessingPending15  bool
	FPaidSuggestedPostStars16  bool
	FPaidSuggestedPostTon17    bool
	FId18                      int32
	FFromId19                  core.Value
	FFromBoostsApplied20       *int32
	FFromRank21                *core.String
	FPeerId22                  core.Value
	FSavedPeerId23             core.Value
	FFwdFrom24                 core.Value
	FViaBotId25                *int64
	FViaBusinessBotId26        *int64
	FGuestchatViaFrom27        core.Value
	FReplyTo28                 core.Value
	FDate29                    int32
	FMessage30                 core.String
	FMedia31                   core.Value
	FReplyMarkup32             core.Value
	FEntities33                *[]core.Value
	FViews34                   *int32
	FForwards35                *int32
	FReplies36                 core.Value
	FEditDate37                *int32
	FPostAuthor38              *core.String
	FGroupedId39               *int64
	FReactions40               core.Value
	FRestrictionReason41       *[]core.Value
	FTtlPeriod42               *int32
	FQuickReplyShortcutId43    *int32
	FEffect44                  *int64
	FFactcheck45               core.Value
	FReportDeliveryUntilDate46 *int32
	FPaidMessageStars47        *int64
	FSuggestedPost48           core.Value
	FScheduleRepeatPeriod49    *int32
	FSummaryFromLanguage50     *core.String
	FRichMessage51             core.Value
}

func (*ConstructorMessage_7600B9D3) TLID() uint32    { return 0x7600b9d3 }
func (*ConstructorMessage_7600B9D3) TLName() string  { return "message" }
func (*ConstructorMessage_7600B9D3) isBoxedMessage() {}
func NewConstructorMessage_7600B9D3() *ConstructorMessage_7600B9D3 {
	return &ConstructorMessage_7600B9D3{}
}

type ConstructorMessageService_7A800E0A struct {
	FFlags1                uint32
	FOut2                  bool
	FMentioned3            bool
	FMediaUnread4          bool
	FReactionsArePossible5 bool
	FSilent6               bool
	FPost7                 bool
	FLegacy8               bool
	FId9                   int32
	FFromId10              core.Value
	FPeerId11              core.Value
	FSavedPeerId12         core.Value
	FReplyTo13             core.Value
	FDate14                int32
	FAction15              core.Value
	FReactions16           core.Value
	FTtlPeriod17           *int32
}

func (*ConstructorMessageService_7A800E0A) TLID() uint32    { return 0x7a800e0a }
func (*ConstructorMessageService_7A800E0A) TLName() string  { return "messageService" }
func (*ConstructorMessageService_7A800E0A) isBoxedMessage() {}
func NewConstructorMessageService_7A800E0A() *ConstructorMessageService_7A800E0A {
	return &ConstructorMessageService_7A800E0A{}
}

type ConstructorMessagesChannelMessages_C776BA4E struct {
	FFlags1          uint32
	FInexact2        bool
	FPts3            int32
	FCount4          int32
	FOffsetIdOffset5 *int32
	FMessages6       []core.Value
	FTopics7         []core.Value
	FChats8          []core.Value
	FUsers9          []core.Value
}

func (*ConstructorMessagesChannelMessages_C776BA4E) TLID() uint32 { return 0xc776ba4e }
func (*ConstructorMessagesChannelMessages_C776BA4E) TLName() string {
	return "messages.channelMessages"
}
func (*ConstructorMessagesChannelMessages_C776BA4E) isBoxedMessagesMessages() {}
func NewConstructorMessagesChannelMessages_C776BA4E() *ConstructorMessagesChannelMessages_C776BA4E {
	return &ConstructorMessagesChannelMessages_C776BA4E{}
}

type MethodMessagesGetHistory_4423E6C5 struct {
	FPeer1       core.Value
	FOffsetId2   int32
	FOffsetDate3 int32
	FAddOffset4  int32
	FLimit5      int32
	FMaxId6      int32
	FMinId7      int32
	FHash8       int64
}

func (*MethodMessagesGetHistory_4423E6C5) TLID() uint32   { return 0x4423e6c5 }
func (*MethodMessagesGetHistory_4423E6C5) TLName() string { return "messages.getHistory" }
func NewMethodMessagesGetHistory_4423E6C5() *MethodMessagesGetHistory_4423E6C5 {
	return &MethodMessagesGetHistory_4423E6C5{}
}

type ConstructorMessagesMessages_1D73E7EA struct {
	FMessages1 []core.Value
	FTopics2   []core.Value
	FChats3    []core.Value
	FUsers4    []core.Value
}

func (*ConstructorMessagesMessages_1D73E7EA) TLID() uint32             { return 0x1d73e7ea }
func (*ConstructorMessagesMessages_1D73E7EA) TLName() string           { return "messages.messages" }
func (*ConstructorMessagesMessages_1D73E7EA) isBoxedMessagesMessages() {}
func NewConstructorMessagesMessages_1D73E7EA() *ConstructorMessagesMessages_1D73E7EA {
	return &ConstructorMessagesMessages_1D73E7EA{}
}

type ConstructorMessagesMessagesSlice_5F206716 struct {
	FFlags1          uint32
	FInexact2        bool
	FCount3          int32
	FNextRate4       *int32
	FOffsetIdOffset5 *int32
	FSearchFlood6    core.Value
	FMessages7       []core.Value
	FTopics8         []core.Value
	FChats9          []core.Value
	FUsers10         []core.Value
}

func (*ConstructorMessagesMessagesSlice_5F206716) TLID() uint32             { return 0x5f206716 }
func (*ConstructorMessagesMessagesSlice_5F206716) TLName() string           { return "messages.messagesSlice" }
func (*ConstructorMessagesMessagesSlice_5F206716) isBoxedMessagesMessages() {}
func NewConstructorMessagesMessagesSlice_5F206716() *ConstructorMessagesMessagesSlice_5F206716 {
	return &ConstructorMessagesMessagesSlice_5F206716{}
}

type ConstructorUpdates_74AE4240 struct {
	FUpdates1 []core.Value
	FUsers2   []core.Value
	FChats3   []core.Value
	FDate4    int32
	FSeq5     int32
}

func (*ConstructorUpdates_74AE4240) TLID() uint32    { return 0x74ae4240 }
func (*ConstructorUpdates_74AE4240) TLName() string  { return "updates" }
func (*ConstructorUpdates_74AE4240) isBoxedUpdates() {}
func NewConstructorUpdates_74AE4240() *ConstructorUpdates_74AE4240 {
	return &ConstructorUpdates_74AE4240{}
}

type ConstructorUpdatesDifference_00F49CA0 struct {
	FNewMessages1          []core.Value
	FNewEncryptedMessages2 []core.Value
	FOtherUpdates3         []core.Value
	FChats4                []core.Value
	FUsers5                []core.Value
	FState6                core.Value
}

func (*ConstructorUpdatesDifference_00F49CA0) TLID() uint32              { return 0x00f49ca0 }
func (*ConstructorUpdatesDifference_00F49CA0) TLName() string            { return "updates.difference" }
func (*ConstructorUpdatesDifference_00F49CA0) isBoxedUpdatesDifference() {}
func NewConstructorUpdatesDifference_00F49CA0() *ConstructorUpdatesDifference_00F49CA0 {
	return &ConstructorUpdatesDifference_00F49CA0{}
}

type ConstructorUpdatesDifferenceEmpty_5D75A138 struct {
	FDate1 int32
	FSeq2  int32
}

func (*ConstructorUpdatesDifferenceEmpty_5D75A138) TLID() uint32              { return 0x5d75a138 }
func (*ConstructorUpdatesDifferenceEmpty_5D75A138) TLName() string            { return "updates.differenceEmpty" }
func (*ConstructorUpdatesDifferenceEmpty_5D75A138) isBoxedUpdatesDifference() {}
func NewConstructorUpdatesDifferenceEmpty_5D75A138() *ConstructorUpdatesDifferenceEmpty_5D75A138 {
	return &ConstructorUpdatesDifferenceEmpty_5D75A138{}
}

type ConstructorUpdatesDifferenceSlice_A8FB1981 struct {
	FNewMessages1          []core.Value
	FNewEncryptedMessages2 []core.Value
	FOtherUpdates3         []core.Value
	FChats4                []core.Value
	FUsers5                []core.Value
	FIntermediateState6    core.Value
}

func (*ConstructorUpdatesDifferenceSlice_A8FB1981) TLID() uint32              { return 0xa8fb1981 }
func (*ConstructorUpdatesDifferenceSlice_A8FB1981) TLName() string            { return "updates.differenceSlice" }
func (*ConstructorUpdatesDifferenceSlice_A8FB1981) isBoxedUpdatesDifference() {}
func NewConstructorUpdatesDifferenceSlice_A8FB1981() *ConstructorUpdatesDifferenceSlice_A8FB1981 {
	return &ConstructorUpdatesDifferenceSlice_A8FB1981{}
}

type ConstructorUpdatesDifferenceTooLong_4AFE8F6D struct {
	FPts1 int32
}

func (*ConstructorUpdatesDifferenceTooLong_4AFE8F6D) TLID() uint32 { return 0x4afe8f6d }
func (*ConstructorUpdatesDifferenceTooLong_4AFE8F6D) TLName() string {
	return "updates.differenceTooLong"
}
func (*ConstructorUpdatesDifferenceTooLong_4AFE8F6D) isBoxedUpdatesDifference() {}
func NewConstructorUpdatesDifferenceTooLong_4AFE8F6D() *ConstructorUpdatesDifferenceTooLong_4AFE8F6D {
	return &ConstructorUpdatesDifferenceTooLong_4AFE8F6D{}
}

type ConstructorUpdatesCombined_725B04C3 struct {
	FUpdates1  []core.Value
	FUsers2    []core.Value
	FChats3    []core.Value
	FDate4     int32
	FSeqStart5 int32
	FSeq6      int32
}

func (*ConstructorUpdatesCombined_725B04C3) TLID() uint32    { return 0x725b04c3 }
func (*ConstructorUpdatesCombined_725B04C3) TLName() string  { return "updatesCombined" }
func (*ConstructorUpdatesCombined_725B04C3) isBoxedUpdates() {}
func NewConstructorUpdatesCombined_725B04C3() *ConstructorUpdatesCombined_725B04C3 {
	return &ConstructorUpdatesCombined_725B04C3{}
}

type ConstructorUpdatesTooLong_E317AF7E struct {
}

func (*ConstructorUpdatesTooLong_E317AF7E) TLID() uint32    { return 0xe317af7e }
func (*ConstructorUpdatesTooLong_E317AF7E) TLName() string  { return "updatesTooLong" }
func (*ConstructorUpdatesTooLong_E317AF7E) isBoxedUpdates() {}
func NewConstructorUpdatesTooLong_E317AF7E() *ConstructorUpdatesTooLong_E317AF7E {
	return &ConstructorUpdatesTooLong_E317AF7E{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "message", Constructor: 0x7600b9d3, Result: "Message", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "out", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "mentioned", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "media_unread", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "silent", Type: "flags.13?true", Flag: 13, Index: 4}, {Name: "post", Type: "flags.14?true", Flag: 14, Index: 5}, {Name: "from_scheduled", Type: "flags.18?true", Flag: 18, Index: 6}, {Name: "legacy", Type: "flags.19?true", Flag: 19, Index: 7}, {Name: "edit_hide", Type: "flags.21?true", Flag: 21, Index: 8}, {Name: "pinned", Type: "flags.24?true", Flag: 24, Index: 9}, {Name: "noforwards", Type: "flags.26?true", Flag: 26, Index: 10}, {Name: "invert_media", Type: "flags.27?true", Flag: 27, Index: 11}, {Name: "flags2", Type: "#", Flag: -1, Index: 12}, {Name: "offline", Type: "flags2.1?true", Flag: 1, Index: 13}, {Name: "video_processing_pending", Type: "flags2.4?true", Flag: 4, Index: 14}, {Name: "paid_suggested_post_stars", Type: "flags2.8?true", Flag: 8, Index: 15}, {Name: "paid_suggested_post_ton", Type: "flags2.9?true", Flag: 9, Index: 16}, {Name: "id", Type: "int", Flag: -1, Index: 17}, {Name: "from_id", Type: "flags.8?Peer", Flag: 8, Index: 18}, {Name: "from_boosts_applied", Type: "flags.29?int", Flag: 29, Index: 19}, {Name: "from_rank", Type: "flags2.12?string", Flag: 12, Index: 20}, {Name: "peer_id", Type: "Peer", Flag: -1, Index: 21}, {Name: "saved_peer_id", Type: "flags.28?Peer", Flag: 28, Index: 22}, {Name: "fwd_from", Type: "flags.2?MessageFwdHeader", Flag: 2, Index: 23}, {Name: "via_bot_id", Type: "flags.11?long", Flag: 11, Index: 24}, {Name: "via_business_bot_id", Type: "flags2.0?long", Flag: 0, Index: 25}, {Name: "guestchat_via_from", Type: "flags2.19?Peer", Flag: 19, Index: 26}, {Name: "reply_to", Type: "flags.3?MessageReplyHeader", Flag: 3, Index: 27}, {Name: "date", Type: "int", Flag: -1, Index: 28}, {Name: "message", Type: "string", Flag: -1, Index: 29}, {Name: "media", Type: "flags.9?MessageMedia", Flag: 9, Index: 30}, {Name: "reply_markup", Type: "flags.6?ReplyMarkup", Flag: 6, Index: 31}, {Name: "entities", Type: "flags.7?Vector<MessageEntity>", Flag: 7, Index: 32}, {Name: "views", Type: "flags.10?int", Flag: 10, Index: 33}, {Name: "forwards", Type: "flags.10?int", Flag: 10, Index: 34}, {Name: "replies", Type: "flags.23?MessageReplies", Flag: 23, Index: 35}, {Name: "edit_date", Type: "flags.15?int", Flag: 15, Index: 36}, {Name: "post_author", Type: "flags.16?string", Flag: 16, Index: 37}, {Name: "grouped_id", Type: "flags.17?long", Flag: 17, Index: 38}, {Name: "reactions", Type: "flags.20?MessageReactions", Flag: 20, Index: 39}, {Name: "restriction_reason", Type: "flags.22?Vector<RestrictionReason>", Flag: 22, Index: 40}, {Name: "ttl_period", Type: "flags.25?int", Flag: 25, Index: 41}, {Name: "quick_reply_shortcut_id", Type: "flags.30?int", Flag: 30, Index: 42}, {Name: "effect", Type: "flags2.2?long", Flag: 2, Index: 43}, {Name: "factcheck", Type: "flags2.3?FactCheck", Flag: 3, Index: 44}, {Name: "report_delivery_until_date", Type: "flags2.5?int", Flag: 5, Index: 45}, {Name: "paid_message_stars", Type: "flags2.6?long", Flag: 6, Index: 46}, {Name: "suggested_post", Type: "flags2.7?SuggestedPost", Flag: 7, Index: 47}, {Name: "schedule_repeat_period", Type: "flags2.10?int", Flag: 10, Index: 48}, {Name: "summary_from_language", Type: "flags2.11?string", Flag: 11, Index: 49}, {Name: "rich_message", Type: "flags2.13?RichMessage", Flag: 13, Index: 50}}}, func() core.Value { return &ConstructorMessage_7600B9D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageService", Constructor: 0x7a800e0a, Result: "Message", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "out", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "mentioned", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "media_unread", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "reactions_are_possible", Type: "flags.9?true", Flag: 9, Index: 4}, {Name: "silent", Type: "flags.13?true", Flag: 13, Index: 5}, {Name: "post", Type: "flags.14?true", Flag: 14, Index: 6}, {Name: "legacy", Type: "flags.19?true", Flag: 19, Index: 7}, {Name: "id", Type: "int", Flag: -1, Index: 8}, {Name: "from_id", Type: "flags.8?Peer", Flag: 8, Index: 9}, {Name: "peer_id", Type: "Peer", Flag: -1, Index: 10}, {Name: "saved_peer_id", Type: "flags.28?Peer", Flag: 28, Index: 11}, {Name: "reply_to", Type: "flags.3?MessageReplyHeader", Flag: 3, Index: 12}, {Name: "date", Type: "int", Flag: -1, Index: 13}, {Name: "action", Type: "MessageAction", Flag: -1, Index: 14}, {Name: "reactions", Type: "flags.20?MessageReactions", Flag: 20, Index: 15}, {Name: "ttl_period", Type: "flags.25?int", Flag: 25, Index: 16}}}, func() core.Value { return &ConstructorMessageService_7A800E0A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.channelMessages", Constructor: 0xc776ba4e, Result: "messages.Messages", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "inexact", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "pts", Type: "int", Flag: -1, Index: 2}, {Name: "count", Type: "int", Flag: -1, Index: 3}, {Name: "offset_id_offset", Type: "flags.2?int", Flag: 2, Index: 4}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 5}, {Name: "topics", Type: "Vector<ForumTopic>", Flag: -1, Index: 6}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 7}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorMessagesChannelMessages_C776BA4E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getHistory", Constructor: 0x4423e6c5, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "offset_id", Type: "int", Flag: -1, Index: 1}, {Name: "offset_date", Type: "int", Flag: -1, Index: 2}, {Name: "add_offset", Type: "int", Flag: -1, Index: 3}, {Name: "limit", Type: "int", Flag: -1, Index: 4}, {Name: "max_id", Type: "int", Flag: -1, Index: 5}, {Name: "min_id", Type: "int", Flag: -1, Index: 6}, {Name: "hash", Type: "long", Flag: -1, Index: 7}}}, func() core.Value { return &MethodMessagesGetHistory_4423E6C5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.messages", Constructor: 0x1d73e7ea, Result: "messages.Messages", Function: false, Fields: []core.Field{{Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 0}, {Name: "topics", Type: "Vector<ForumTopic>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesMessages_1D73E7EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.messagesSlice", Constructor: 0x5f206716, Result: "messages.Messages", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "inexact", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "count", Type: "int", Flag: -1, Index: 2}, {Name: "next_rate", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "offset_id_offset", Type: "flags.2?int", Flag: 2, Index: 4}, {Name: "search_flood", Type: "flags.3?SearchPostsFlood", Flag: 3, Index: 5}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 6}, {Name: "topics", Type: "Vector<ForumTopic>", Flag: -1, Index: 7}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 8}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 9}}}, func() core.Value { return &ConstructorMessagesMessagesSlice_5F206716{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates", Constructor: 0x74ae4240, Result: "Updates", Function: false, Fields: []core.Field{{Name: "updates", Type: "Vector<Update>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "seq", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdates_74AE4240{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.difference", Constructor: 0x00f49ca0, Result: "updates.Difference", Function: false, Fields: []core.Field{{Name: "new_messages", Type: "Vector<Message>", Flag: -1, Index: 0}, {Name: "new_encrypted_messages", Type: "Vector<EncryptedMessage>", Flag: -1, Index: 1}, {Name: "other_updates", Type: "Vector<Update>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "state", Type: "updates.State", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdatesDifference_00F49CA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.differenceEmpty", Constructor: 0x5d75a138, Result: "updates.Difference", Function: false, Fields: []core.Field{{Name: "date", Type: "int", Flag: -1, Index: 0}, {Name: "seq", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdatesDifferenceEmpty_5D75A138{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.differenceSlice", Constructor: 0xa8fb1981, Result: "updates.Difference", Function: false, Fields: []core.Field{{Name: "new_messages", Type: "Vector<Message>", Flag: -1, Index: 0}, {Name: "new_encrypted_messages", Type: "Vector<EncryptedMessage>", Flag: -1, Index: 1}, {Name: "other_updates", Type: "Vector<Update>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "intermediate_state", Type: "updates.State", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdatesDifferenceSlice_A8FB1981{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.differenceTooLong", Constructor: 0x4afe8f6d, Result: "updates.Difference", Function: false, Fields: []core.Field{{Name: "pts", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdatesDifferenceTooLong_4AFE8F6D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatesCombined", Constructor: 0x725b04c3, Result: "Updates", Function: false, Fields: []core.Field{{Name: "updates", Type: "Vector<Update>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "seq_start", Type: "int", Flag: -1, Index: 4}, {Name: "seq", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdatesCombined_725B04C3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatesTooLong", Constructor: 0xe317af7e, Result: "Updates", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdatesTooLong_E317AF7E{} }); err != nil {
		return err
	}
	return nil
}
