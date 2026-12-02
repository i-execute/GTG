package communities

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedCommunitiesParticipantJoinedChats interface {
	core.Value
	isBoxedCommunitiesParticipantJoinedChats()
}
type BoxedCommunitiesPeerLinkRequests interface {
	core.Value
	isBoxedCommunitiesPeerLinkRequests()
}

type MethodCommunitiesCreate_A63859EC struct {
	FFlags1  uint32
	FHidden2 bool
	FTitle3  core.String
	FAbout4  *core.String
	FPeer5   core.Value
}

func (*MethodCommunitiesCreate_A63859EC) TLID() uint32   { return 0xa63859ec }
func (*MethodCommunitiesCreate_A63859EC) TLName() string { return "communities.create" }
func NewMethodCommunitiesCreate_A63859EC() *MethodCommunitiesCreate_A63859EC {
	return &MethodCommunitiesCreate_A63859EC{}
}

type MethodCommunitiesGetJoinedCommunities_A663E830 struct {
}

func (*MethodCommunitiesGetJoinedCommunities_A663E830) TLID() uint32 { return 0xa663e830 }
func (*MethodCommunitiesGetJoinedCommunities_A663E830) TLName() string {
	return "communities.getJoinedCommunities"
}
func NewMethodCommunitiesGetJoinedCommunities_A663E830() *MethodCommunitiesGetJoinedCommunities_A663E830 {
	return &MethodCommunitiesGetJoinedCommunities_A663E830{}
}

type MethodCommunitiesGetParticipantJoinedChats_F87EABAB struct {
	FCommunity1   core.Value
	FParticipant2 core.Value
}

func (*MethodCommunitiesGetParticipantJoinedChats_F87EABAB) TLID() uint32 { return 0xf87eabab }
func (*MethodCommunitiesGetParticipantJoinedChats_F87EABAB) TLName() string {
	return "communities.getParticipantJoinedChats"
}
func NewMethodCommunitiesGetParticipantJoinedChats_F87EABAB() *MethodCommunitiesGetParticipantJoinedChats_F87EABAB {
	return &MethodCommunitiesGetParticipantJoinedChats_F87EABAB{}
}

type MethodCommunitiesGetPeerLinkRequests_93773344 struct {
	FCommunity1 core.Value
	FOffset2    core.String
	FLimit3     int32
}

func (*MethodCommunitiesGetPeerLinkRequests_93773344) TLID() uint32 { return 0x93773344 }
func (*MethodCommunitiesGetPeerLinkRequests_93773344) TLName() string {
	return "communities.getPeerLinkRequests"
}
func NewMethodCommunitiesGetPeerLinkRequests_93773344() *MethodCommunitiesGetPeerLinkRequests_93773344 {
	return &MethodCommunitiesGetPeerLinkRequests_93773344{}
}

type ConstructorCommunitiesParticipantJoinedChats_8D78512A struct {
	FCreatorChatIds1 []int64
	FJoinedChatIds2  []int64
	FChats3          []core.Value
	FUsers4          []core.Value
}

func (*ConstructorCommunitiesParticipantJoinedChats_8D78512A) TLID() uint32 { return 0x8d78512a }
func (*ConstructorCommunitiesParticipantJoinedChats_8D78512A) TLName() string {
	return "communities.participantJoinedChats"
}
func (*ConstructorCommunitiesParticipantJoinedChats_8D78512A) isBoxedCommunitiesParticipantJoinedChats() {
}
func NewConstructorCommunitiesParticipantJoinedChats_8D78512A() *ConstructorCommunitiesParticipantJoinedChats_8D78512A {
	return &ConstructorCommunitiesParticipantJoinedChats_8D78512A{}
}

type ConstructorCommunitiesPeerLinkRequests_2244AFAD struct {
	FFlags1      uint32
	FTotalCount2 int32
	FRequests3   []core.Value
	FNextOffset4 *core.String
	FChats5      []core.Value
	FUsers6      []core.Value
}

func (*ConstructorCommunitiesPeerLinkRequests_2244AFAD) TLID() uint32 { return 0x2244afad }
func (*ConstructorCommunitiesPeerLinkRequests_2244AFAD) TLName() string {
	return "communities.peerLinkRequests"
}
func (*ConstructorCommunitiesPeerLinkRequests_2244AFAD) isBoxedCommunitiesPeerLinkRequests() {}
func NewConstructorCommunitiesPeerLinkRequests_2244AFAD() *ConstructorCommunitiesPeerLinkRequests_2244AFAD {
	return &ConstructorCommunitiesPeerLinkRequests_2244AFAD{}
}

type MethodCommunitiesToggleAllPeerLinkRequestApproval_BFE3DD3D struct {
	FFlags1     uint32
	FReject2    bool
	FCommunity3 core.Value
}

func (*MethodCommunitiesToggleAllPeerLinkRequestApproval_BFE3DD3D) TLID() uint32 { return 0xbfe3dd3d }
func (*MethodCommunitiesToggleAllPeerLinkRequestApproval_BFE3DD3D) TLName() string {
	return "communities.toggleAllPeerLinkRequestApproval"
}
func NewMethodCommunitiesToggleAllPeerLinkRequestApproval_BFE3DD3D() *MethodCommunitiesToggleAllPeerLinkRequestApproval_BFE3DD3D {
	return &MethodCommunitiesToggleAllPeerLinkRequestApproval_BFE3DD3D{}
}

type MethodCommunitiesToggleCommunityCollapsedInDialogs_D766E3EA struct {
	FFlags1     uint32
	FCollapsed2 bool
	FCommunity3 core.Value
}

func (*MethodCommunitiesToggleCommunityCollapsedInDialogs_D766E3EA) TLID() uint32 { return 0xd766e3ea }
func (*MethodCommunitiesToggleCommunityCollapsedInDialogs_D766E3EA) TLName() string {
	return "communities.toggleCommunityCollapsedInDialogs"
}
func NewMethodCommunitiesToggleCommunityCollapsedInDialogs_D766E3EA() *MethodCommunitiesToggleCommunityCollapsedInDialogs_D766E3EA {
	return &MethodCommunitiesToggleCommunityCollapsedInDialogs_D766E3EA{}
}

type MethodCommunitiesToggleParticipantBanned_9967AD0F struct {
	FFlags1       uint32
	FUnban2       bool
	FCommunity3   core.Value
	FParticipant4 core.Value
}

func (*MethodCommunitiesToggleParticipantBanned_9967AD0F) TLID() uint32 { return 0x9967ad0f }
func (*MethodCommunitiesToggleParticipantBanned_9967AD0F) TLName() string {
	return "communities.toggleParticipantBanned"
}
func NewMethodCommunitiesToggleParticipantBanned_9967AD0F() *MethodCommunitiesToggleParticipantBanned_9967AD0F {
	return &MethodCommunitiesToggleParticipantBanned_9967AD0F{}
}

type MethodCommunitiesTogglePeerLink_736DCFEA struct {
	FFlags1     uint32
	FVisible2   bool
	FHidden3    bool
	FDeleted4   bool
	FCommunity5 core.Value
	FPeer6      core.Value
}

func (*MethodCommunitiesTogglePeerLink_736DCFEA) TLID() uint32   { return 0x736dcfea }
func (*MethodCommunitiesTogglePeerLink_736DCFEA) TLName() string { return "communities.togglePeerLink" }
func NewMethodCommunitiesTogglePeerLink_736DCFEA() *MethodCommunitiesTogglePeerLink_736DCFEA {
	return &MethodCommunitiesTogglePeerLink_736DCFEA{}
}

type MethodCommunitiesTogglePeerLinkRequestApproval_8C8219A8 struct {
	FFlags1     uint32
	FReject2    bool
	FCommunity3 core.Value
	FPeer4      core.Value
}

func (*MethodCommunitiesTogglePeerLinkRequestApproval_8C8219A8) TLID() uint32 { return 0x8c8219a8 }
func (*MethodCommunitiesTogglePeerLinkRequestApproval_8C8219A8) TLName() string {
	return "communities.togglePeerLinkRequestApproval"
}
func NewMethodCommunitiesTogglePeerLinkRequestApproval_8C8219A8() *MethodCommunitiesTogglePeerLinkRequestApproval_8C8219A8 {
	return &MethodCommunitiesTogglePeerLinkRequestApproval_8C8219A8{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "communities.create", Constructor: 0xa63859ec, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "hidden", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "about", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 4}}}, func() core.Value { return &MethodCommunitiesCreate_A63859EC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.getJoinedCommunities", Constructor: 0xa663e830, Result: "messages.Chats", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodCommunitiesGetJoinedCommunities_A663E830{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.getParticipantJoinedChats", Constructor: 0xf87eabab, Result: "communities.ParticipantJoinedChats", Function: true, Fields: []core.Field{{Name: "community", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodCommunitiesGetParticipantJoinedChats_F87EABAB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.getPeerLinkRequests", Constructor: 0x93773344, Result: "communities.PeerLinkRequests", Function: true, Fields: []core.Field{{Name: "community", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "offset", Type: "string", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodCommunitiesGetPeerLinkRequests_93773344{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.participantJoinedChats", Constructor: 0x8d78512a, Result: "communities.ParticipantJoinedChats", Function: false, Fields: []core.Field{{Name: "creator_chat_ids", Type: "Vector<long>", Flag: -1, Index: 0}, {Name: "joined_chat_ids", Type: "Vector<long>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorCommunitiesParticipantJoinedChats_8D78512A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.peerLinkRequests", Constructor: 0x2244afad, Result: "communities.PeerLinkRequests", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "total_count", Type: "int", Flag: -1, Index: 1}, {Name: "requests", Type: "Vector<CommunityPeerRequest>", Flag: -1, Index: 2}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorCommunitiesPeerLinkRequests_2244AFAD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.toggleAllPeerLinkRequestApproval", Constructor: 0xbfe3dd3d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reject", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "community", Type: "InputChannel", Flag: -1, Index: 2}}}, func() core.Value { return &MethodCommunitiesToggleAllPeerLinkRequestApproval_BFE3DD3D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.toggleCommunityCollapsedInDialogs", Constructor: 0xd766e3ea, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "collapsed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "community", Type: "InputChannel", Flag: -1, Index: 2}}}, func() core.Value { return &MethodCommunitiesToggleCommunityCollapsedInDialogs_D766E3EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.toggleParticipantBanned", Constructor: 0x9967ad0f, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unban", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "community", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 3}}}, func() core.Value { return &MethodCommunitiesToggleParticipantBanned_9967AD0F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.togglePeerLink", Constructor: 0x736dcfea, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "visible", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "hidden", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "deleted", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "community", Type: "InputChannel", Flag: -1, Index: 4}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 5}}}, func() core.Value { return &MethodCommunitiesTogglePeerLink_736DCFEA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communities.togglePeerLinkRequestApproval", Constructor: 0x8c8219a8, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reject", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "community", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}}}, func() core.Value { return &MethodCommunitiesTogglePeerLinkRequestApproval_8C8219A8{} }); err != nil {
		return err
	}
	return nil
}
