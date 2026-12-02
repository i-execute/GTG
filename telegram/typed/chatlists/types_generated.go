package chatlists

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedChatlistsChatlistInvite interface {
	core.Value
	isBoxedChatlistsChatlistInvite()
}
type BoxedChatlistsChatlistUpdates interface {
	core.Value
	isBoxedChatlistsChatlistUpdates()
}
type BoxedChatlistsExportedChatlistInvite interface {
	core.Value
	isBoxedChatlistsExportedChatlistInvite()
}
type BoxedChatlistsExportedInvites interface {
	core.Value
	isBoxedChatlistsExportedInvites()
}

type ConstructorChatlistsChatlistInvite_F10ECE2F struct {
	FFlags1          uint32
	FTitleNoanimate2 bool
	FTitle3          core.Value
	FEmoticon4       *core.String
	FPeers5          []core.Value
	FChats6          []core.Value
	FUsers7          []core.Value
}

func (*ConstructorChatlistsChatlistInvite_F10ECE2F) TLID() uint32 { return 0xf10ece2f }
func (*ConstructorChatlistsChatlistInvite_F10ECE2F) TLName() string {
	return "chatlists.chatlistInvite"
}
func (*ConstructorChatlistsChatlistInvite_F10ECE2F) isBoxedChatlistsChatlistInvite() {}
func NewConstructorChatlistsChatlistInvite_F10ECE2F() *ConstructorChatlistsChatlistInvite_F10ECE2F {
	return &ConstructorChatlistsChatlistInvite_F10ECE2F{}
}

type ConstructorChatlistsChatlistInviteAlready_FA87F659 struct {
	FFilterId1     int32
	FMissingPeers2 []core.Value
	FAlreadyPeers3 []core.Value
	FChats4        []core.Value
	FUsers5        []core.Value
}

func (*ConstructorChatlistsChatlistInviteAlready_FA87F659) TLID() uint32 { return 0xfa87f659 }
func (*ConstructorChatlistsChatlistInviteAlready_FA87F659) TLName() string {
	return "chatlists.chatlistInviteAlready"
}
func (*ConstructorChatlistsChatlistInviteAlready_FA87F659) isBoxedChatlistsChatlistInvite() {}
func NewConstructorChatlistsChatlistInviteAlready_FA87F659() *ConstructorChatlistsChatlistInviteAlready_FA87F659 {
	return &ConstructorChatlistsChatlistInviteAlready_FA87F659{}
}

type ConstructorChatlistsChatlistUpdates_93BD878D struct {
	FMissingPeers1 []core.Value
	FChats2        []core.Value
	FUsers3        []core.Value
}

func (*ConstructorChatlistsChatlistUpdates_93BD878D) TLID() uint32 { return 0x93bd878d }
func (*ConstructorChatlistsChatlistUpdates_93BD878D) TLName() string {
	return "chatlists.chatlistUpdates"
}
func (*ConstructorChatlistsChatlistUpdates_93BD878D) isBoxedChatlistsChatlistUpdates() {}
func NewConstructorChatlistsChatlistUpdates_93BD878D() *ConstructorChatlistsChatlistUpdates_93BD878D {
	return &ConstructorChatlistsChatlistUpdates_93BD878D{}
}

type MethodChatlistsCheckChatlistInvite_41C10FFF struct {
	FSlug1 core.String
}

func (*MethodChatlistsCheckChatlistInvite_41C10FFF) TLID() uint32 { return 0x41c10fff }
func (*MethodChatlistsCheckChatlistInvite_41C10FFF) TLName() string {
	return "chatlists.checkChatlistInvite"
}
func NewMethodChatlistsCheckChatlistInvite_41C10FFF() *MethodChatlistsCheckChatlistInvite_41C10FFF {
	return &MethodChatlistsCheckChatlistInvite_41C10FFF{}
}

type MethodChatlistsDeleteExportedInvite_719C5C5E struct {
	FChatlist1 core.Value
	FSlug2     core.String
}

func (*MethodChatlistsDeleteExportedInvite_719C5C5E) TLID() uint32 { return 0x719c5c5e }
func (*MethodChatlistsDeleteExportedInvite_719C5C5E) TLName() string {
	return "chatlists.deleteExportedInvite"
}
func NewMethodChatlistsDeleteExportedInvite_719C5C5E() *MethodChatlistsDeleteExportedInvite_719C5C5E {
	return &MethodChatlistsDeleteExportedInvite_719C5C5E{}
}

type MethodChatlistsEditExportedInvite_653DB63D struct {
	FFlags1    uint32
	FChatlist2 core.Value
	FSlug3     core.String
	FTitle4    *core.String
	FPeers5    *[]core.Value
}

func (*MethodChatlistsEditExportedInvite_653DB63D) TLID() uint32 { return 0x653db63d }
func (*MethodChatlistsEditExportedInvite_653DB63D) TLName() string {
	return "chatlists.editExportedInvite"
}
func NewMethodChatlistsEditExportedInvite_653DB63D() *MethodChatlistsEditExportedInvite_653DB63D {
	return &MethodChatlistsEditExportedInvite_653DB63D{}
}

type MethodChatlistsExportChatlistInvite_8472478E struct {
	FChatlist1 core.Value
	FTitle2    core.String
	FPeers3    []core.Value
}

func (*MethodChatlistsExportChatlistInvite_8472478E) TLID() uint32 { return 0x8472478e }
func (*MethodChatlistsExportChatlistInvite_8472478E) TLName() string {
	return "chatlists.exportChatlistInvite"
}
func NewMethodChatlistsExportChatlistInvite_8472478E() *MethodChatlistsExportChatlistInvite_8472478E {
	return &MethodChatlistsExportChatlistInvite_8472478E{}
}

type ConstructorChatlistsExportedChatlistInvite_10E6E3A6 struct {
	FFilter1 core.Value
	FInvite2 core.Value
}

func (*ConstructorChatlistsExportedChatlistInvite_10E6E3A6) TLID() uint32 { return 0x10e6e3a6 }
func (*ConstructorChatlistsExportedChatlistInvite_10E6E3A6) TLName() string {
	return "chatlists.exportedChatlistInvite"
}
func (*ConstructorChatlistsExportedChatlistInvite_10E6E3A6) isBoxedChatlistsExportedChatlistInvite() {
}
func NewConstructorChatlistsExportedChatlistInvite_10E6E3A6() *ConstructorChatlistsExportedChatlistInvite_10E6E3A6 {
	return &ConstructorChatlistsExportedChatlistInvite_10E6E3A6{}
}

type ConstructorChatlistsExportedInvites_10AB6DC7 struct {
	FInvites1 []core.Value
	FChats2   []core.Value
	FUsers3   []core.Value
}

func (*ConstructorChatlistsExportedInvites_10AB6DC7) TLID() uint32 { return 0x10ab6dc7 }
func (*ConstructorChatlistsExportedInvites_10AB6DC7) TLName() string {
	return "chatlists.exportedInvites"
}
func (*ConstructorChatlistsExportedInvites_10AB6DC7) isBoxedChatlistsExportedInvites() {}
func NewConstructorChatlistsExportedInvites_10AB6DC7() *ConstructorChatlistsExportedInvites_10AB6DC7 {
	return &ConstructorChatlistsExportedInvites_10AB6DC7{}
}

type MethodChatlistsGetChatlistUpdates_89419521 struct {
	FChatlist1 core.Value
}

func (*MethodChatlistsGetChatlistUpdates_89419521) TLID() uint32 { return 0x89419521 }
func (*MethodChatlistsGetChatlistUpdates_89419521) TLName() string {
	return "chatlists.getChatlistUpdates"
}
func NewMethodChatlistsGetChatlistUpdates_89419521() *MethodChatlistsGetChatlistUpdates_89419521 {
	return &MethodChatlistsGetChatlistUpdates_89419521{}
}

type MethodChatlistsGetExportedInvites_CE03DA83 struct {
	FChatlist1 core.Value
}

func (*MethodChatlistsGetExportedInvites_CE03DA83) TLID() uint32 { return 0xce03da83 }
func (*MethodChatlistsGetExportedInvites_CE03DA83) TLName() string {
	return "chatlists.getExportedInvites"
}
func NewMethodChatlistsGetExportedInvites_CE03DA83() *MethodChatlistsGetExportedInvites_CE03DA83 {
	return &MethodChatlistsGetExportedInvites_CE03DA83{}
}

type MethodChatlistsGetLeaveChatlistSuggestions_FDBCD714 struct {
	FChatlist1 core.Value
}

func (*MethodChatlistsGetLeaveChatlistSuggestions_FDBCD714) TLID() uint32 { return 0xfdbcd714 }
func (*MethodChatlistsGetLeaveChatlistSuggestions_FDBCD714) TLName() string {
	return "chatlists.getLeaveChatlistSuggestions"
}
func NewMethodChatlistsGetLeaveChatlistSuggestions_FDBCD714() *MethodChatlistsGetLeaveChatlistSuggestions_FDBCD714 {
	return &MethodChatlistsGetLeaveChatlistSuggestions_FDBCD714{}
}

type MethodChatlistsHideChatlistUpdates_66E486FB struct {
	FChatlist1 core.Value
}

func (*MethodChatlistsHideChatlistUpdates_66E486FB) TLID() uint32 { return 0x66e486fb }
func (*MethodChatlistsHideChatlistUpdates_66E486FB) TLName() string {
	return "chatlists.hideChatlistUpdates"
}
func NewMethodChatlistsHideChatlistUpdates_66E486FB() *MethodChatlistsHideChatlistUpdates_66E486FB {
	return &MethodChatlistsHideChatlistUpdates_66E486FB{}
}

type MethodChatlistsJoinChatlistInvite_A6B1E39A struct {
	FSlug1  core.String
	FPeers2 []core.Value
}

func (*MethodChatlistsJoinChatlistInvite_A6B1E39A) TLID() uint32 { return 0xa6b1e39a }
func (*MethodChatlistsJoinChatlistInvite_A6B1E39A) TLName() string {
	return "chatlists.joinChatlistInvite"
}
func NewMethodChatlistsJoinChatlistInvite_A6B1E39A() *MethodChatlistsJoinChatlistInvite_A6B1E39A {
	return &MethodChatlistsJoinChatlistInvite_A6B1E39A{}
}

type MethodChatlistsJoinChatlistUpdates_E089F8F5 struct {
	FChatlist1 core.Value
	FPeers2    []core.Value
}

func (*MethodChatlistsJoinChatlistUpdates_E089F8F5) TLID() uint32 { return 0xe089f8f5 }
func (*MethodChatlistsJoinChatlistUpdates_E089F8F5) TLName() string {
	return "chatlists.joinChatlistUpdates"
}
func NewMethodChatlistsJoinChatlistUpdates_E089F8F5() *MethodChatlistsJoinChatlistUpdates_E089F8F5 {
	return &MethodChatlistsJoinChatlistUpdates_E089F8F5{}
}

type MethodChatlistsLeaveChatlist_74FAE13A struct {
	FChatlist1 core.Value
	FPeers2    []core.Value
}

func (*MethodChatlistsLeaveChatlist_74FAE13A) TLID() uint32   { return 0x74fae13a }
func (*MethodChatlistsLeaveChatlist_74FAE13A) TLName() string { return "chatlists.leaveChatlist" }
func NewMethodChatlistsLeaveChatlist_74FAE13A() *MethodChatlistsLeaveChatlist_74FAE13A {
	return &MethodChatlistsLeaveChatlist_74FAE13A{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "chatlists.chatlistInvite", Constructor: 0xf10ece2f, Result: "chatlists.ChatlistInvite", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title_noanimate", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "title", Type: "TextWithEntities", Flag: -1, Index: 2}, {Name: "emoticon", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "peers", Type: "Vector<Peer>", Flag: -1, Index: 4}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 5}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorChatlistsChatlistInvite_F10ECE2F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.chatlistInviteAlready", Constructor: 0xfa87f659, Result: "chatlists.ChatlistInvite", Function: false, Fields: []core.Field{{Name: "filter_id", Type: "int", Flag: -1, Index: 0}, {Name: "missing_peers", Type: "Vector<Peer>", Flag: -1, Index: 1}, {Name: "already_peers", Type: "Vector<Peer>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorChatlistsChatlistInviteAlready_FA87F659{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.chatlistUpdates", Constructor: 0x93bd878d, Result: "chatlists.ChatlistUpdates", Function: false, Fields: []core.Field{{Name: "missing_peers", Type: "Vector<Peer>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChatlistsChatlistUpdates_93BD878D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.checkChatlistInvite", Constructor: 0x41c10fff, Result: "chatlists.ChatlistInvite", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChatlistsCheckChatlistInvite_41C10FFF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.deleteExportedInvite", Constructor: 0x719c5c5e, Result: "Bool", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}, {Name: "slug", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChatlistsDeleteExportedInvite_719C5C5E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.editExportedInvite", Constructor: 0x653db63d, Result: "ExportedChatlistInvite", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 1}, {Name: "slug", Type: "string", Flag: -1, Index: 2}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "peers", Type: "flags.2?Vector<InputPeer>", Flag: 2, Index: 4}}}, func() core.Value { return &MethodChatlistsEditExportedInvite_653DB63D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.exportChatlistInvite", Constructor: 0x8472478e, Result: "chatlists.ExportedChatlistInvite", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "peers", Type: "Vector<InputPeer>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodChatlistsExportChatlistInvite_8472478E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.exportedChatlistInvite", Constructor: 0x10e6e3a6, Result: "chatlists.ExportedChatlistInvite", Function: false, Fields: []core.Field{{Name: "filter", Type: "DialogFilter", Flag: -1, Index: 0}, {Name: "invite", Type: "ExportedChatlistInvite", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChatlistsExportedChatlistInvite_10E6E3A6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.exportedInvites", Constructor: 0x10ab6dc7, Result: "chatlists.ExportedInvites", Function: false, Fields: []core.Field{{Name: "invites", Type: "Vector<ExportedChatlistInvite>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChatlistsExportedInvites_10AB6DC7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.getChatlistUpdates", Constructor: 0x89419521, Result: "chatlists.ChatlistUpdates", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChatlistsGetChatlistUpdates_89419521{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.getExportedInvites", Constructor: 0xce03da83, Result: "chatlists.ExportedInvites", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChatlistsGetExportedInvites_CE03DA83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.getLeaveChatlistSuggestions", Constructor: 0xfdbcd714, Result: "Vector<Peer>", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChatlistsGetLeaveChatlistSuggestions_FDBCD714{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.hideChatlistUpdates", Constructor: 0x66e486fb, Result: "Bool", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChatlistsHideChatlistUpdates_66E486FB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.joinChatlistInvite", Constructor: 0xa6b1e39a, Result: "Updates", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}, {Name: "peers", Type: "Vector<InputPeer>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChatlistsJoinChatlistInvite_A6B1E39A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.joinChatlistUpdates", Constructor: 0xe089f8f5, Result: "Updates", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}, {Name: "peers", Type: "Vector<InputPeer>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChatlistsJoinChatlistUpdates_E089F8F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatlists.leaveChatlist", Constructor: 0x74fae13a, Result: "Updates", Function: true, Fields: []core.Field{{Name: "chatlist", Type: "InputChatlist", Flag: -1, Index: 0}, {Name: "peers", Type: "Vector<InputPeer>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChatlistsLeaveChatlist_74FAE13A{} }); err != nil {
		return err
	}
	return nil
}
