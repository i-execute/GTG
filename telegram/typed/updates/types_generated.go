package updates

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedUpdatesChannelDifference interface {
	core.Value
	isBoxedUpdatesChannelDifference()
}
type BoxedUpdatesState interface {
	core.Value
	isBoxedUpdatesState()
}

type ConstructorUpdatesChannelDifference_2064674E struct {
	FFlags1        uint32
	FFinal2        bool
	FPts3          int32
	FTimeout4      *int32
	FNewMessages5  []core.Value
	FOtherUpdates6 []core.Value
	FChats7        []core.Value
	FUsers8        []core.Value
}

func (*ConstructorUpdatesChannelDifference_2064674E) TLID() uint32 { return 0x2064674e }
func (*ConstructorUpdatesChannelDifference_2064674E) TLName() string {
	return "updates.channelDifference"
}
func (*ConstructorUpdatesChannelDifference_2064674E) isBoxedUpdatesChannelDifference() {}
func NewConstructorUpdatesChannelDifference_2064674E() *ConstructorUpdatesChannelDifference_2064674E {
	return &ConstructorUpdatesChannelDifference_2064674E{}
}

type ConstructorUpdatesChannelDifferenceEmpty_3E11AFFB struct {
	FFlags1   uint32
	FFinal2   bool
	FPts3     int32
	FTimeout4 *int32
}

func (*ConstructorUpdatesChannelDifferenceEmpty_3E11AFFB) TLID() uint32 { return 0x3e11affb }
func (*ConstructorUpdatesChannelDifferenceEmpty_3E11AFFB) TLName() string {
	return "updates.channelDifferenceEmpty"
}
func (*ConstructorUpdatesChannelDifferenceEmpty_3E11AFFB) isBoxedUpdatesChannelDifference() {}
func NewConstructorUpdatesChannelDifferenceEmpty_3E11AFFB() *ConstructorUpdatesChannelDifferenceEmpty_3E11AFFB {
	return &ConstructorUpdatesChannelDifferenceEmpty_3E11AFFB{}
}

type ConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE struct {
	FFlags1    uint32
	FFinal2    bool
	FTimeout3  *int32
	FDialog4   core.Value
	FMessages5 []core.Value
	FChats6    []core.Value
	FUsers7    []core.Value
}

func (*ConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE) TLID() uint32 { return 0xa4bcc6fe }
func (*ConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE) TLName() string {
	return "updates.channelDifferenceTooLong"
}
func (*ConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE) isBoxedUpdatesChannelDifference() {}
func NewConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE() *ConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE {
	return &ConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE{}
}

type MethodUpdatesGetChannelDifference_03173D78 struct {
	FFlags1   uint32
	FForce2   bool
	FChannel3 core.Value
	FFilter4  core.Value
	FPts5     int32
	FLimit6   int32
}

func (*MethodUpdatesGetChannelDifference_03173D78) TLID() uint32 { return 0x03173d78 }
func (*MethodUpdatesGetChannelDifference_03173D78) TLName() string {
	return "updates.getChannelDifference"
}
func NewMethodUpdatesGetChannelDifference_03173D78() *MethodUpdatesGetChannelDifference_03173D78 {
	return &MethodUpdatesGetChannelDifference_03173D78{}
}

type MethodUpdatesGetDifference_19C2F763 struct {
	FFlags1         uint32
	FPts2           int32
	FPtsLimit3      *int32
	FPtsTotalLimit4 *int32
	FDate5          int32
	FQts6           int32
	FQtsLimit7      *int32
}

func (*MethodUpdatesGetDifference_19C2F763) TLID() uint32   { return 0x19c2f763 }
func (*MethodUpdatesGetDifference_19C2F763) TLName() string { return "updates.getDifference" }
func NewMethodUpdatesGetDifference_19C2F763() *MethodUpdatesGetDifference_19C2F763 {
	return &MethodUpdatesGetDifference_19C2F763{}
}

type MethodUpdatesGetState_EDD4882A struct {
}

func (*MethodUpdatesGetState_EDD4882A) TLID() uint32   { return 0xedd4882a }
func (*MethodUpdatesGetState_EDD4882A) TLName() string { return "updates.getState" }
func NewMethodUpdatesGetState_EDD4882A() *MethodUpdatesGetState_EDD4882A {
	return &MethodUpdatesGetState_EDD4882A{}
}

type ConstructorUpdatesState_A56C2A3E struct {
	FPts1         int32
	FQts2         int32
	FDate3        int32
	FSeq4         int32
	FUnreadCount5 int32
}

func (*ConstructorUpdatesState_A56C2A3E) TLID() uint32         { return 0xa56c2a3e }
func (*ConstructorUpdatesState_A56C2A3E) TLName() string       { return "updates.state" }
func (*ConstructorUpdatesState_A56C2A3E) isBoxedUpdatesState() {}
func NewConstructorUpdatesState_A56C2A3E() *ConstructorUpdatesState_A56C2A3E {
	return &ConstructorUpdatesState_A56C2A3E{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "updates.channelDifference", Constructor: 0x2064674e, Result: "updates.ChannelDifference", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "final", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "pts", Type: "int", Flag: -1, Index: 2}, {Name: "timeout", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "new_messages", Type: "Vector<Message>", Flag: -1, Index: 4}, {Name: "other_updates", Type: "Vector<Update>", Flag: -1, Index: 5}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 6}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorUpdatesChannelDifference_2064674E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.channelDifferenceEmpty", Constructor: 0x3e11affb, Result: "updates.ChannelDifference", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "final", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "pts", Type: "int", Flag: -1, Index: 2}, {Name: "timeout", Type: "flags.1?int", Flag: 1, Index: 3}}}, func() core.Value { return &ConstructorUpdatesChannelDifferenceEmpty_3E11AFFB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.channelDifferenceTooLong", Constructor: 0xa4bcc6fe, Result: "updates.ChannelDifference", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "final", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "timeout", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "dialog", Type: "Dialog", Flag: -1, Index: 3}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 4}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 5}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorUpdatesChannelDifferenceTooLong_A4BCC6FE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.getChannelDifference", Constructor: 0x03173d78, Result: "updates.ChannelDifference", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "filter", Type: "ChannelMessagesFilter", Flag: -1, Index: 3}, {Name: "pts", Type: "int", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodUpdatesGetChannelDifference_03173D78{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.getDifference", Constructor: 0x19c2f763, Result: "updates.Difference", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_limit", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "pts_total_limit", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "qts", Type: "int", Flag: -1, Index: 5}, {Name: "qts_limit", Type: "flags.2?int", Flag: 2, Index: 6}}}, func() core.Value { return &MethodUpdatesGetDifference_19C2F763{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.getState", Constructor: 0xedd4882a, Result: "updates.State", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodUpdatesGetState_EDD4882A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updates.state", Constructor: 0xa56c2a3e, Result: "updates.State", Function: false, Fields: []core.Field{{Name: "pts", Type: "int", Flag: -1, Index: 0}, {Name: "qts", Type: "int", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "seq", Type: "int", Flag: -1, Index: 3}, {Name: "unread_count", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdatesState_A56C2A3E{} }); err != nil {
		return err
	}
	return nil
}
