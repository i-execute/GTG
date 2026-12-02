package channels

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedChannelsAdminLogResults interface {
	core.Value
	isBoxedChannelsAdminLogResults()
}
type BoxedChannelsChannelParticipant interface {
	core.Value
	isBoxedChannelsChannelParticipant()
}
type BoxedChannelsChannelParticipants interface {
	core.Value
	isBoxedChannelsChannelParticipants()
}
type BoxedChannelsSendAsPeers interface {
	core.Value
	isBoxedChannelsSendAsPeers()
}
type BoxedChannelsSponsoredMessageReportResult interface {
	core.Value
	isBoxedChannelsSponsoredMessageReportResult()
}

type ConstructorChannelsAdminLogResults_ED8AF74D struct {
	FEvents1 []core.Value
	FChats2  []core.Value
	FUsers3  []core.Value
}

func (*ConstructorChannelsAdminLogResults_ED8AF74D) TLID() uint32 { return 0xed8af74d }
func (*ConstructorChannelsAdminLogResults_ED8AF74D) TLName() string {
	return "channels.adminLogResults"
}
func (*ConstructorChannelsAdminLogResults_ED8AF74D) isBoxedChannelsAdminLogResults() {}
func NewConstructorChannelsAdminLogResults_ED8AF74D() *ConstructorChannelsAdminLogResults_ED8AF74D {
	return &ConstructorChannelsAdminLogResults_ED8AF74D{}
}

type ConstructorChannelsChannelParticipant_DFB80317 struct {
	FParticipant1 core.Value
	FChats2       []core.Value
	FUsers3       []core.Value
}

func (*ConstructorChannelsChannelParticipant_DFB80317) TLID() uint32 { return 0xdfb80317 }
func (*ConstructorChannelsChannelParticipant_DFB80317) TLName() string {
	return "channels.channelParticipant"
}
func (*ConstructorChannelsChannelParticipant_DFB80317) isBoxedChannelsChannelParticipant() {}
func NewConstructorChannelsChannelParticipant_DFB80317() *ConstructorChannelsChannelParticipant_DFB80317 {
	return &ConstructorChannelsChannelParticipant_DFB80317{}
}

type ConstructorChannelsChannelParticipants_9AB0FEAF struct {
	FCount1        int32
	FParticipants2 []core.Value
	FChats3        []core.Value
	FUsers4        []core.Value
}

func (*ConstructorChannelsChannelParticipants_9AB0FEAF) TLID() uint32 { return 0x9ab0feaf }
func (*ConstructorChannelsChannelParticipants_9AB0FEAF) TLName() string {
	return "channels.channelParticipants"
}
func (*ConstructorChannelsChannelParticipants_9AB0FEAF) isBoxedChannelsChannelParticipants() {}
func NewConstructorChannelsChannelParticipants_9AB0FEAF() *ConstructorChannelsChannelParticipants_9AB0FEAF {
	return &ConstructorChannelsChannelParticipants_9AB0FEAF{}
}

type ConstructorChannelsChannelParticipantsNotModified_F0173FE9 struct {
}

func (*ConstructorChannelsChannelParticipantsNotModified_F0173FE9) TLID() uint32 { return 0xf0173fe9 }
func (*ConstructorChannelsChannelParticipantsNotModified_F0173FE9) TLName() string {
	return "channels.channelParticipantsNotModified"
}
func (*ConstructorChannelsChannelParticipantsNotModified_F0173FE9) isBoxedChannelsChannelParticipants() {
}
func NewConstructorChannelsChannelParticipantsNotModified_F0173FE9() *ConstructorChannelsChannelParticipantsNotModified_F0173FE9 {
	return &ConstructorChannelsChannelParticipantsNotModified_F0173FE9{}
}

type MethodChannelsCheckSearchPostsFlood_22567115 struct {
	FFlags1 uint32
	FQuery2 *core.String
}

func (*MethodChannelsCheckSearchPostsFlood_22567115) TLID() uint32 { return 0x22567115 }
func (*MethodChannelsCheckSearchPostsFlood_22567115) TLName() string {
	return "channels.checkSearchPostsFlood"
}
func NewMethodChannelsCheckSearchPostsFlood_22567115() *MethodChannelsCheckSearchPostsFlood_22567115 {
	return &MethodChannelsCheckSearchPostsFlood_22567115{}
}

type MethodChannelsCheckUsername_10E6BD2C struct {
	FChannel1  core.Value
	FUsername2 core.String
}

func (*MethodChannelsCheckUsername_10E6BD2C) TLID() uint32   { return 0x10e6bd2c }
func (*MethodChannelsCheckUsername_10E6BD2C) TLName() string { return "channels.checkUsername" }
func NewMethodChannelsCheckUsername_10E6BD2C() *MethodChannelsCheckUsername_10E6BD2C {
	return &MethodChannelsCheckUsername_10E6BD2C{}
}

type MethodChannelsConvertToGigagroup_0B290C69 struct {
	FChannel1 core.Value
}

func (*MethodChannelsConvertToGigagroup_0B290C69) TLID() uint32 { return 0x0b290c69 }
func (*MethodChannelsConvertToGigagroup_0B290C69) TLName() string {
	return "channels.convertToGigagroup"
}
func NewMethodChannelsConvertToGigagroup_0B290C69() *MethodChannelsConvertToGigagroup_0B290C69 {
	return &MethodChannelsConvertToGigagroup_0B290C69{}
}

type MethodChannelsCreateChannel_91006707 struct {
	FFlags1      uint32
	FBroadcast2  bool
	FMegagroup3  bool
	FForImport4  bool
	FForum5      bool
	FTitle6      core.String
	FAbout7      core.String
	FGeoPoint8   core.Value
	FAddress9    *core.String
	FTtlPeriod10 *int32
}

func (*MethodChannelsCreateChannel_91006707) TLID() uint32   { return 0x91006707 }
func (*MethodChannelsCreateChannel_91006707) TLName() string { return "channels.createChannel" }
func NewMethodChannelsCreateChannel_91006707() *MethodChannelsCreateChannel_91006707 {
	return &MethodChannelsCreateChannel_91006707{}
}

type MethodChannelsDeactivateAllUsernames_0A245DD3 struct {
	FChannel1 core.Value
}

func (*MethodChannelsDeactivateAllUsernames_0A245DD3) TLID() uint32 { return 0x0a245dd3 }
func (*MethodChannelsDeactivateAllUsernames_0A245DD3) TLName() string {
	return "channels.deactivateAllUsernames"
}
func NewMethodChannelsDeactivateAllUsernames_0A245DD3() *MethodChannelsDeactivateAllUsernames_0A245DD3 {
	return &MethodChannelsDeactivateAllUsernames_0A245DD3{}
}

type MethodChannelsDeleteChannel_C0111FE3 struct {
	FChannel1 core.Value
}

func (*MethodChannelsDeleteChannel_C0111FE3) TLID() uint32   { return 0xc0111fe3 }
func (*MethodChannelsDeleteChannel_C0111FE3) TLName() string { return "channels.deleteChannel" }
func NewMethodChannelsDeleteChannel_C0111FE3() *MethodChannelsDeleteChannel_C0111FE3 {
	return &MethodChannelsDeleteChannel_C0111FE3{}
}

type MethodChannelsDeleteHistory_9BAA9647 struct {
	FFlags1       uint32
	FForEveryone2 bool
	FChannel3     core.Value
	FMaxId4       int32
}

func (*MethodChannelsDeleteHistory_9BAA9647) TLID() uint32   { return 0x9baa9647 }
func (*MethodChannelsDeleteHistory_9BAA9647) TLName() string { return "channels.deleteHistory" }
func NewMethodChannelsDeleteHistory_9BAA9647() *MethodChannelsDeleteHistory_9BAA9647 {
	return &MethodChannelsDeleteHistory_9BAA9647{}
}

type MethodChannelsDeleteMessages_84C1FD4E struct {
	FChannel1 core.Value
	FId2      []int32
}

func (*MethodChannelsDeleteMessages_84C1FD4E) TLID() uint32   { return 0x84c1fd4e }
func (*MethodChannelsDeleteMessages_84C1FD4E) TLName() string { return "channels.deleteMessages" }
func NewMethodChannelsDeleteMessages_84C1FD4E() *MethodChannelsDeleteMessages_84C1FD4E {
	return &MethodChannelsDeleteMessages_84C1FD4E{}
}

type MethodChannelsDeleteParticipantHistory_367544DB struct {
	FChannel1     core.Value
	FParticipant2 core.Value
}

func (*MethodChannelsDeleteParticipantHistory_367544DB) TLID() uint32 { return 0x367544db }
func (*MethodChannelsDeleteParticipantHistory_367544DB) TLName() string {
	return "channels.deleteParticipantHistory"
}
func NewMethodChannelsDeleteParticipantHistory_367544DB() *MethodChannelsDeleteParticipantHistory_367544DB {
	return &MethodChannelsDeleteParticipantHistory_367544DB{}
}

type MethodChannelsEditAdmin_9A98AD68 struct {
	FFlags1       uint32
	FChannel2     core.Value
	FUserId3      core.Value
	FAdminRights4 core.Value
	FRank5        *core.String
}

func (*MethodChannelsEditAdmin_9A98AD68) TLID() uint32   { return 0x9a98ad68 }
func (*MethodChannelsEditAdmin_9A98AD68) TLName() string { return "channels.editAdmin" }
func NewMethodChannelsEditAdmin_9A98AD68() *MethodChannelsEditAdmin_9A98AD68 {
	return &MethodChannelsEditAdmin_9A98AD68{}
}

type MethodChannelsEditBanned_96E6CD81 struct {
	FChannel1      core.Value
	FParticipant2  core.Value
	FBannedRights3 core.Value
}

func (*MethodChannelsEditBanned_96E6CD81) TLID() uint32   { return 0x96e6cd81 }
func (*MethodChannelsEditBanned_96E6CD81) TLName() string { return "channels.editBanned" }
func NewMethodChannelsEditBanned_96E6CD81() *MethodChannelsEditBanned_96E6CD81 {
	return &MethodChannelsEditBanned_96E6CD81{}
}

type MethodChannelsEditLocation_58E63F6D struct {
	FChannel1  core.Value
	FGeoPoint2 core.Value
	FAddress3  core.String
}

func (*MethodChannelsEditLocation_58E63F6D) TLID() uint32   { return 0x58e63f6d }
func (*MethodChannelsEditLocation_58E63F6D) TLName() string { return "channels.editLocation" }
func NewMethodChannelsEditLocation_58E63F6D() *MethodChannelsEditLocation_58E63F6D {
	return &MethodChannelsEditLocation_58E63F6D{}
}

type MethodChannelsEditPhoto_F12E57C9 struct {
	FChannel1 core.Value
	FPhoto2   core.Value
}

func (*MethodChannelsEditPhoto_F12E57C9) TLID() uint32   { return 0xf12e57c9 }
func (*MethodChannelsEditPhoto_F12E57C9) TLName() string { return "channels.editPhoto" }
func NewMethodChannelsEditPhoto_F12E57C9() *MethodChannelsEditPhoto_F12E57C9 {
	return &MethodChannelsEditPhoto_F12E57C9{}
}

type MethodChannelsEditTitle_566DECD0 struct {
	FChannel1 core.Value
	FTitle2   core.String
}

func (*MethodChannelsEditTitle_566DECD0) TLID() uint32   { return 0x566decd0 }
func (*MethodChannelsEditTitle_566DECD0) TLName() string { return "channels.editTitle" }
func NewMethodChannelsEditTitle_566DECD0() *MethodChannelsEditTitle_566DECD0 {
	return &MethodChannelsEditTitle_566DECD0{}
}

type MethodChannelsExportMessageLink_E63FADEB struct {
	FFlags1   uint32
	FGrouped2 bool
	FThread3  bool
	FChannel4 core.Value
	FId5      int32
}

func (*MethodChannelsExportMessageLink_E63FADEB) TLID() uint32   { return 0xe63fadeb }
func (*MethodChannelsExportMessageLink_E63FADEB) TLName() string { return "channels.exportMessageLink" }
func NewMethodChannelsExportMessageLink_E63FADEB() *MethodChannelsExportMessageLink_E63FADEB {
	return &MethodChannelsExportMessageLink_E63FADEB{}
}

type MethodChannelsGetAdminLog_33DDF480 struct {
	FFlags1        uint32
	FChannel2      core.Value
	FQ3            core.String
	FEventsFilter4 core.Value
	FAdmins5       *[]core.Value
	FMaxId6        int64
	FMinId7        int64
	FLimit8        int32
}

func (*MethodChannelsGetAdminLog_33DDF480) TLID() uint32   { return 0x33ddf480 }
func (*MethodChannelsGetAdminLog_33DDF480) TLName() string { return "channels.getAdminLog" }
func NewMethodChannelsGetAdminLog_33DDF480() *MethodChannelsGetAdminLog_33DDF480 {
	return &MethodChannelsGetAdminLog_33DDF480{}
}

type MethodChannelsGetAdminedPublicChannels_F8B036AF struct {
	FFlags1            uint32
	FByLocation2       bool
	FCheckLimit3       bool
	FForPersonal4      bool
	FForCommunityPeer5 bool
}

func (*MethodChannelsGetAdminedPublicChannels_F8B036AF) TLID() uint32 { return 0xf8b036af }
func (*MethodChannelsGetAdminedPublicChannels_F8B036AF) TLName() string {
	return "channels.getAdminedPublicChannels"
}
func NewMethodChannelsGetAdminedPublicChannels_F8B036AF() *MethodChannelsGetAdminedPublicChannels_F8B036AF {
	return &MethodChannelsGetAdminedPublicChannels_F8B036AF{}
}

type MethodChannelsGetChannelRecommendations_25A71742 struct {
	FFlags1   uint32
	FChannel2 core.Value
}

func (*MethodChannelsGetChannelRecommendations_25A71742) TLID() uint32 { return 0x25a71742 }
func (*MethodChannelsGetChannelRecommendations_25A71742) TLName() string {
	return "channels.getChannelRecommendations"
}
func NewMethodChannelsGetChannelRecommendations_25A71742() *MethodChannelsGetChannelRecommendations_25A71742 {
	return &MethodChannelsGetChannelRecommendations_25A71742{}
}

type MethodChannelsGetChannels_0A7F6BBB struct {
	FId1 []core.Value
}

func (*MethodChannelsGetChannels_0A7F6BBB) TLID() uint32   { return 0x0a7f6bbb }
func (*MethodChannelsGetChannels_0A7F6BBB) TLName() string { return "channels.getChannels" }
func NewMethodChannelsGetChannels_0A7F6BBB() *MethodChannelsGetChannels_0A7F6BBB {
	return &MethodChannelsGetChannels_0A7F6BBB{}
}

type MethodChannelsGetFullChannel_08736A09 struct {
	FChannel1 core.Value
}

func (*MethodChannelsGetFullChannel_08736A09) TLID() uint32   { return 0x08736a09 }
func (*MethodChannelsGetFullChannel_08736A09) TLName() string { return "channels.getFullChannel" }
func NewMethodChannelsGetFullChannel_08736A09() *MethodChannelsGetFullChannel_08736A09 {
	return &MethodChannelsGetFullChannel_08736A09{}
}

type MethodChannelsGetGroupsForDiscussion_F5DAD378 struct {
}

func (*MethodChannelsGetGroupsForDiscussion_F5DAD378) TLID() uint32 { return 0xf5dad378 }
func (*MethodChannelsGetGroupsForDiscussion_F5DAD378) TLName() string {
	return "channels.getGroupsForDiscussion"
}
func NewMethodChannelsGetGroupsForDiscussion_F5DAD378() *MethodChannelsGetGroupsForDiscussion_F5DAD378 {
	return &MethodChannelsGetGroupsForDiscussion_F5DAD378{}
}

type MethodChannelsGetInactiveChannels_11E831EE struct {
}

func (*MethodChannelsGetInactiveChannels_11E831EE) TLID() uint32 { return 0x11e831ee }
func (*MethodChannelsGetInactiveChannels_11E831EE) TLName() string {
	return "channels.getInactiveChannels"
}
func NewMethodChannelsGetInactiveChannels_11E831EE() *MethodChannelsGetInactiveChannels_11E831EE {
	return &MethodChannelsGetInactiveChannels_11E831EE{}
}

type MethodChannelsGetLeftChannels_8341ECC0 struct {
	FOffset1 int32
}

func (*MethodChannelsGetLeftChannels_8341ECC0) TLID() uint32   { return 0x8341ecc0 }
func (*MethodChannelsGetLeftChannels_8341ECC0) TLName() string { return "channels.getLeftChannels" }
func NewMethodChannelsGetLeftChannels_8341ECC0() *MethodChannelsGetLeftChannels_8341ECC0 {
	return &MethodChannelsGetLeftChannels_8341ECC0{}
}

type MethodChannelsGetMessageAuthor_ECE2A0E6 struct {
	FChannel1 core.Value
	FId2      int32
}

func (*MethodChannelsGetMessageAuthor_ECE2A0E6) TLID() uint32   { return 0xece2a0e6 }
func (*MethodChannelsGetMessageAuthor_ECE2A0E6) TLName() string { return "channels.getMessageAuthor" }
func NewMethodChannelsGetMessageAuthor_ECE2A0E6() *MethodChannelsGetMessageAuthor_ECE2A0E6 {
	return &MethodChannelsGetMessageAuthor_ECE2A0E6{}
}

type MethodChannelsGetMessages_AD8C9A23 struct {
	FChannel1 core.Value
	FId2      []core.Value
}

func (*MethodChannelsGetMessages_AD8C9A23) TLID() uint32   { return 0xad8c9a23 }
func (*MethodChannelsGetMessages_AD8C9A23) TLName() string { return "channels.getMessages" }
func NewMethodChannelsGetMessages_AD8C9A23() *MethodChannelsGetMessages_AD8C9A23 {
	return &MethodChannelsGetMessages_AD8C9A23{}
}

type MethodChannelsGetParticipant_A0AB6CC6 struct {
	FChannel1     core.Value
	FParticipant2 core.Value
}

func (*MethodChannelsGetParticipant_A0AB6CC6) TLID() uint32   { return 0xa0ab6cc6 }
func (*MethodChannelsGetParticipant_A0AB6CC6) TLName() string { return "channels.getParticipant" }
func NewMethodChannelsGetParticipant_A0AB6CC6() *MethodChannelsGetParticipant_A0AB6CC6 {
	return &MethodChannelsGetParticipant_A0AB6CC6{}
}

type MethodChannelsGetParticipants_77CED9D0 struct {
	FChannel1 core.Value
	FFilter2  core.Value
	FOffset3  int32
	FLimit4   int32
	FHash5    int64
}

func (*MethodChannelsGetParticipants_77CED9D0) TLID() uint32   { return 0x77ced9d0 }
func (*MethodChannelsGetParticipants_77CED9D0) TLName() string { return "channels.getParticipants" }
func NewMethodChannelsGetParticipants_77CED9D0() *MethodChannelsGetParticipants_77CED9D0 {
	return &MethodChannelsGetParticipants_77CED9D0{}
}

type MethodChannelsGetSendAs_E785A43F struct {
	FFlags1            uint32
	FForPaidReactions2 bool
	FForLiveStories3   bool
	FPeer4             core.Value
}

func (*MethodChannelsGetSendAs_E785A43F) TLID() uint32   { return 0xe785a43f }
func (*MethodChannelsGetSendAs_E785A43F) TLName() string { return "channels.getSendAs" }
func NewMethodChannelsGetSendAs_E785A43F() *MethodChannelsGetSendAs_E785A43F {
	return &MethodChannelsGetSendAs_E785A43F{}
}

type MethodChannelsInviteToChannel_C9E33D54 struct {
	FChannel1 core.Value
	FUsers2   []core.Value
}

func (*MethodChannelsInviteToChannel_C9E33D54) TLID() uint32   { return 0xc9e33d54 }
func (*MethodChannelsInviteToChannel_C9E33D54) TLName() string { return "channels.inviteToChannel" }
func NewMethodChannelsInviteToChannel_C9E33D54() *MethodChannelsInviteToChannel_C9E33D54 {
	return &MethodChannelsInviteToChannel_C9E33D54{}
}

type MethodChannelsJoinChannel_7F6A1E22 struct {
	FChannel1 core.Value
}

func (*MethodChannelsJoinChannel_7F6A1E22) TLID() uint32   { return 0x7f6a1e22 }
func (*MethodChannelsJoinChannel_7F6A1E22) TLName() string { return "channels.joinChannel" }
func NewMethodChannelsJoinChannel_7F6A1E22() *MethodChannelsJoinChannel_7F6A1E22 {
	return &MethodChannelsJoinChannel_7F6A1E22{}
}

type MethodChannelsLeaveChannel_F836AA95 struct {
	FChannel1 core.Value
}

func (*MethodChannelsLeaveChannel_F836AA95) TLID() uint32   { return 0xf836aa95 }
func (*MethodChannelsLeaveChannel_F836AA95) TLName() string { return "channels.leaveChannel" }
func NewMethodChannelsLeaveChannel_F836AA95() *MethodChannelsLeaveChannel_F836AA95 {
	return &MethodChannelsLeaveChannel_F836AA95{}
}

type MethodChannelsReadHistory_CC104937 struct {
	FChannel1 core.Value
	FMaxId2   int32
}

func (*MethodChannelsReadHistory_CC104937) TLID() uint32   { return 0xcc104937 }
func (*MethodChannelsReadHistory_CC104937) TLName() string { return "channels.readHistory" }
func NewMethodChannelsReadHistory_CC104937() *MethodChannelsReadHistory_CC104937 {
	return &MethodChannelsReadHistory_CC104937{}
}

type MethodChannelsReadMessageContents_EAB5DC38 struct {
	FChannel1 core.Value
	FId2      []int32
}

func (*MethodChannelsReadMessageContents_EAB5DC38) TLID() uint32 { return 0xeab5dc38 }
func (*MethodChannelsReadMessageContents_EAB5DC38) TLName() string {
	return "channels.readMessageContents"
}
func NewMethodChannelsReadMessageContents_EAB5DC38() *MethodChannelsReadMessageContents_EAB5DC38 {
	return &MethodChannelsReadMessageContents_EAB5DC38{}
}

type MethodChannelsReorderUsernames_B45CED1D struct {
	FChannel1 core.Value
	FOrder2   []core.String
}

func (*MethodChannelsReorderUsernames_B45CED1D) TLID() uint32   { return 0xb45ced1d }
func (*MethodChannelsReorderUsernames_B45CED1D) TLName() string { return "channels.reorderUsernames" }
func NewMethodChannelsReorderUsernames_B45CED1D() *MethodChannelsReorderUsernames_B45CED1D {
	return &MethodChannelsReorderUsernames_B45CED1D{}
}

type MethodChannelsReportAntiSpamFalsePositive_A850A693 struct {
	FChannel1 core.Value
	FMsgId2   int32
}

func (*MethodChannelsReportAntiSpamFalsePositive_A850A693) TLID() uint32 { return 0xa850a693 }
func (*MethodChannelsReportAntiSpamFalsePositive_A850A693) TLName() string {
	return "channels.reportAntiSpamFalsePositive"
}
func NewMethodChannelsReportAntiSpamFalsePositive_A850A693() *MethodChannelsReportAntiSpamFalsePositive_A850A693 {
	return &MethodChannelsReportAntiSpamFalsePositive_A850A693{}
}

type MethodChannelsReportSpam_F44A8315 struct {
	FChannel1     core.Value
	FParticipant2 core.Value
	FId3          []int32
}

func (*MethodChannelsReportSpam_F44A8315) TLID() uint32   { return 0xf44a8315 }
func (*MethodChannelsReportSpam_F44A8315) TLName() string { return "channels.reportSpam" }
func NewMethodChannelsReportSpam_F44A8315() *MethodChannelsReportSpam_F44A8315 {
	return &MethodChannelsReportSpam_F44A8315{}
}

type MethodChannelsRestrictSponsoredMessages_9AE91519 struct {
	FChannel1    core.Value
	FRestricted2 core.Value
}

func (*MethodChannelsRestrictSponsoredMessages_9AE91519) TLID() uint32 { return 0x9ae91519 }
func (*MethodChannelsRestrictSponsoredMessages_9AE91519) TLName() string {
	return "channels.restrictSponsoredMessages"
}
func NewMethodChannelsRestrictSponsoredMessages_9AE91519() *MethodChannelsRestrictSponsoredMessages_9AE91519 {
	return &MethodChannelsRestrictSponsoredMessages_9AE91519{}
}

type MethodChannelsSearchPosts_F2C4F24D struct {
	FFlags1          uint32
	FHashtag2        *core.String
	FQuery3          *core.String
	FOffsetRate4     int32
	FOffsetPeer5     core.Value
	FOffsetId6       int32
	FLimit7          int32
	FAllowPaidStars8 *int64
}

func (*MethodChannelsSearchPosts_F2C4F24D) TLID() uint32   { return 0xf2c4f24d }
func (*MethodChannelsSearchPosts_F2C4F24D) TLName() string { return "channels.searchPosts" }
func NewMethodChannelsSearchPosts_F2C4F24D() *MethodChannelsSearchPosts_F2C4F24D {
	return &MethodChannelsSearchPosts_F2C4F24D{}
}

type ConstructorChannelsSendAsPeers_F496B0C6 struct {
	FPeers1 []core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorChannelsSendAsPeers_F496B0C6) TLID() uint32                { return 0xf496b0c6 }
func (*ConstructorChannelsSendAsPeers_F496B0C6) TLName() string              { return "channels.sendAsPeers" }
func (*ConstructorChannelsSendAsPeers_F496B0C6) isBoxedChannelsSendAsPeers() {}
func NewConstructorChannelsSendAsPeers_F496B0C6() *ConstructorChannelsSendAsPeers_F496B0C6 {
	return &ConstructorChannelsSendAsPeers_F496B0C6{}
}

type MethodChannelsSetBoostsToUnblockRestrictions_AD399CEE struct {
	FChannel1 core.Value
	FBoosts2  int32
}

func (*MethodChannelsSetBoostsToUnblockRestrictions_AD399CEE) TLID() uint32 { return 0xad399cee }
func (*MethodChannelsSetBoostsToUnblockRestrictions_AD399CEE) TLName() string {
	return "channels.setBoostsToUnblockRestrictions"
}
func NewMethodChannelsSetBoostsToUnblockRestrictions_AD399CEE() *MethodChannelsSetBoostsToUnblockRestrictions_AD399CEE {
	return &MethodChannelsSetBoostsToUnblockRestrictions_AD399CEE{}
}

type MethodChannelsSetDiscussionGroup_40582BB2 struct {
	FBroadcast1 core.Value
	FGroup2     core.Value
}

func (*MethodChannelsSetDiscussionGroup_40582BB2) TLID() uint32 { return 0x40582bb2 }
func (*MethodChannelsSetDiscussionGroup_40582BB2) TLName() string {
	return "channels.setDiscussionGroup"
}
func NewMethodChannelsSetDiscussionGroup_40582BB2() *MethodChannelsSetDiscussionGroup_40582BB2 {
	return &MethodChannelsSetDiscussionGroup_40582BB2{}
}

type MethodChannelsSetEmojiStickers_3CD930B7 struct {
	FChannel1    core.Value
	FStickerset2 core.Value
}

func (*MethodChannelsSetEmojiStickers_3CD930B7) TLID() uint32   { return 0x3cd930b7 }
func (*MethodChannelsSetEmojiStickers_3CD930B7) TLName() string { return "channels.setEmojiStickers" }
func NewMethodChannelsSetEmojiStickers_3CD930B7() *MethodChannelsSetEmojiStickers_3CD930B7 {
	return &MethodChannelsSetEmojiStickers_3CD930B7{}
}

type MethodChannelsSetMainProfileTab_3583FCB1 struct {
	FChannel1 core.Value
	FTab2     core.Value
}

func (*MethodChannelsSetMainProfileTab_3583FCB1) TLID() uint32   { return 0x3583fcb1 }
func (*MethodChannelsSetMainProfileTab_3583FCB1) TLName() string { return "channels.setMainProfileTab" }
func NewMethodChannelsSetMainProfileTab_3583FCB1() *MethodChannelsSetMainProfileTab_3583FCB1 {
	return &MethodChannelsSetMainProfileTab_3583FCB1{}
}

type MethodChannelsSetStickers_EA8CA4F9 struct {
	FChannel1    core.Value
	FStickerset2 core.Value
}

func (*MethodChannelsSetStickers_EA8CA4F9) TLID() uint32   { return 0xea8ca4f9 }
func (*MethodChannelsSetStickers_EA8CA4F9) TLName() string { return "channels.setStickers" }
func NewMethodChannelsSetStickers_EA8CA4F9() *MethodChannelsSetStickers_EA8CA4F9 {
	return &MethodChannelsSetStickers_EA8CA4F9{}
}

type ConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F struct {
}

func (*ConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F) TLID() uint32 {
	return 0x3e3bcf2f
}
func (*ConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F) TLName() string {
	return "channels.sponsoredMessageReportResultAdsHidden"
}
func (*ConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F) isBoxedChannelsSponsoredMessageReportResult() {
}
func NewConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F() *ConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F {
	return &ConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F{}
}

type ConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42 struct {
	FTitle1   core.String
	FOptions2 []core.Value
}

func (*ConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42) TLID() uint32 {
	return 0x846f9e42
}
func (*ConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42) TLName() string {
	return "channels.sponsoredMessageReportResultChooseOption"
}
func (*ConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42) isBoxedChannelsSponsoredMessageReportResult() {
}
func NewConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42() *ConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42 {
	return &ConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42{}
}

type ConstructorChannelsSponsoredMessageReportResultReported_AD798849 struct {
}

func (*ConstructorChannelsSponsoredMessageReportResultReported_AD798849) TLID() uint32 {
	return 0xad798849
}
func (*ConstructorChannelsSponsoredMessageReportResultReported_AD798849) TLName() string {
	return "channels.sponsoredMessageReportResultReported"
}
func (*ConstructorChannelsSponsoredMessageReportResultReported_AD798849) isBoxedChannelsSponsoredMessageReportResult() {
}
func NewConstructorChannelsSponsoredMessageReportResultReported_AD798849() *ConstructorChannelsSponsoredMessageReportResultReported_AD798849 {
	return &ConstructorChannelsSponsoredMessageReportResultReported_AD798849{}
}

type MethodChannelsToggleAntiSpam_68F3E4EB struct {
	FChannel1 core.Value
	FEnabled2 core.Value
}

func (*MethodChannelsToggleAntiSpam_68F3E4EB) TLID() uint32   { return 0x68f3e4eb }
func (*MethodChannelsToggleAntiSpam_68F3E4EB) TLName() string { return "channels.toggleAntiSpam" }
func NewMethodChannelsToggleAntiSpam_68F3E4EB() *MethodChannelsToggleAntiSpam_68F3E4EB {
	return &MethodChannelsToggleAntiSpam_68F3E4EB{}
}

type MethodChannelsToggleAutotranslation_167FC0A1 struct {
	FChannel1 core.Value
	FEnabled2 core.Value
}

func (*MethodChannelsToggleAutotranslation_167FC0A1) TLID() uint32 { return 0x167fc0a1 }
func (*MethodChannelsToggleAutotranslation_167FC0A1) TLName() string {
	return "channels.toggleAutotranslation"
}
func NewMethodChannelsToggleAutotranslation_167FC0A1() *MethodChannelsToggleAutotranslation_167FC0A1 {
	return &MethodChannelsToggleAutotranslation_167FC0A1{}
}

type MethodChannelsToggleForum_A2952B54 struct {
	FChannel1 core.Value
	FEnabled2 core.Value
	FTabs3    core.Value
	FSidebar4 core.Value
}

func (*MethodChannelsToggleForum_A2952B54) TLID() uint32   { return 0xa2952b54 }
func (*MethodChannelsToggleForum_A2952B54) TLName() string { return "channels.toggleForum" }
func NewMethodChannelsToggleForum_A2952B54() *MethodChannelsToggleForum_A2952B54 {
	return &MethodChannelsToggleForum_A2952B54{}
}

type MethodChannelsToggleJoinRequest_0ECC2618 struct {
	FFlags1          uint32
	FApplyToInvites2 bool
	FChannel3        core.Value
	FEnabled4        core.Value
	FGuardBot5       core.Value
}

func (*MethodChannelsToggleJoinRequest_0ECC2618) TLID() uint32   { return 0x0ecc2618 }
func (*MethodChannelsToggleJoinRequest_0ECC2618) TLName() string { return "channels.toggleJoinRequest" }
func NewMethodChannelsToggleJoinRequest_0ECC2618() *MethodChannelsToggleJoinRequest_0ECC2618 {
	return &MethodChannelsToggleJoinRequest_0ECC2618{}
}

type MethodChannelsToggleJoinToSend_E4CB9580 struct {
	FChannel1 core.Value
	FEnabled2 core.Value
}

func (*MethodChannelsToggleJoinToSend_E4CB9580) TLID() uint32   { return 0xe4cb9580 }
func (*MethodChannelsToggleJoinToSend_E4CB9580) TLName() string { return "channels.toggleJoinToSend" }
func NewMethodChannelsToggleJoinToSend_E4CB9580() *MethodChannelsToggleJoinToSend_E4CB9580 {
	return &MethodChannelsToggleJoinToSend_E4CB9580{}
}

type MethodChannelsToggleParticipantsHidden_6A6E7854 struct {
	FChannel1 core.Value
	FEnabled2 core.Value
}

func (*MethodChannelsToggleParticipantsHidden_6A6E7854) TLID() uint32 { return 0x6a6e7854 }
func (*MethodChannelsToggleParticipantsHidden_6A6E7854) TLName() string {
	return "channels.toggleParticipantsHidden"
}
func NewMethodChannelsToggleParticipantsHidden_6A6E7854() *MethodChannelsToggleParticipantsHidden_6A6E7854 {
	return &MethodChannelsToggleParticipantsHidden_6A6E7854{}
}

type MethodChannelsTogglePreHistoryHidden_EABBB94C struct {
	FChannel1 core.Value
	FEnabled2 core.Value
}

func (*MethodChannelsTogglePreHistoryHidden_EABBB94C) TLID() uint32 { return 0xeabbb94c }
func (*MethodChannelsTogglePreHistoryHidden_EABBB94C) TLName() string {
	return "channels.togglePreHistoryHidden"
}
func NewMethodChannelsTogglePreHistoryHidden_EABBB94C() *MethodChannelsTogglePreHistoryHidden_EABBB94C {
	return &MethodChannelsTogglePreHistoryHidden_EABBB94C{}
}

type MethodChannelsToggleSignatures_418D549C struct {
	FFlags1             uint32
	FSignaturesEnabled2 bool
	FProfilesEnabled3   bool
	FChannel4           core.Value
}

func (*MethodChannelsToggleSignatures_418D549C) TLID() uint32   { return 0x418d549c }
func (*MethodChannelsToggleSignatures_418D549C) TLName() string { return "channels.toggleSignatures" }
func NewMethodChannelsToggleSignatures_418D549C() *MethodChannelsToggleSignatures_418D549C {
	return &MethodChannelsToggleSignatures_418D549C{}
}

type MethodChannelsToggleSlowMode_EDD49EF0 struct {
	FChannel1 core.Value
	FSeconds2 int32
}

func (*MethodChannelsToggleSlowMode_EDD49EF0) TLID() uint32   { return 0xedd49ef0 }
func (*MethodChannelsToggleSlowMode_EDD49EF0) TLName() string { return "channels.toggleSlowMode" }
func NewMethodChannelsToggleSlowMode_EDD49EF0() *MethodChannelsToggleSlowMode_EDD49EF0 {
	return &MethodChannelsToggleSlowMode_EDD49EF0{}
}

type MethodChannelsToggleUsername_50F24105 struct {
	FChannel1  core.Value
	FUsername2 core.String
	FActive3   core.Value
}

func (*MethodChannelsToggleUsername_50F24105) TLID() uint32   { return 0x50f24105 }
func (*MethodChannelsToggleUsername_50F24105) TLName() string { return "channels.toggleUsername" }
func NewMethodChannelsToggleUsername_50F24105() *MethodChannelsToggleUsername_50F24105 {
	return &MethodChannelsToggleUsername_50F24105{}
}

type MethodChannelsToggleViewForumAsMessages_9738BB15 struct {
	FChannel1 core.Value
	FEnabled2 core.Value
}

func (*MethodChannelsToggleViewForumAsMessages_9738BB15) TLID() uint32 { return 0x9738bb15 }
func (*MethodChannelsToggleViewForumAsMessages_9738BB15) TLName() string {
	return "channels.toggleViewForumAsMessages"
}
func NewMethodChannelsToggleViewForumAsMessages_9738BB15() *MethodChannelsToggleViewForumAsMessages_9738BB15 {
	return &MethodChannelsToggleViewForumAsMessages_9738BB15{}
}

type MethodChannelsUpdateColor_D8AA3671 struct {
	FFlags1             uint32
	FForProfile2        bool
	FChannel3           core.Value
	FColor4             *int32
	FBackgroundEmojiId5 *int64
}

func (*MethodChannelsUpdateColor_D8AA3671) TLID() uint32   { return 0xd8aa3671 }
func (*MethodChannelsUpdateColor_D8AA3671) TLName() string { return "channels.updateColor" }
func NewMethodChannelsUpdateColor_D8AA3671() *MethodChannelsUpdateColor_D8AA3671 {
	return &MethodChannelsUpdateColor_D8AA3671{}
}

type MethodChannelsUpdateEmojiStatus_F0D3E6A8 struct {
	FChannel1     core.Value
	FEmojiStatus2 core.Value
}

func (*MethodChannelsUpdateEmojiStatus_F0D3E6A8) TLID() uint32   { return 0xf0d3e6a8 }
func (*MethodChannelsUpdateEmojiStatus_F0D3E6A8) TLName() string { return "channels.updateEmojiStatus" }
func NewMethodChannelsUpdateEmojiStatus_F0D3E6A8() *MethodChannelsUpdateEmojiStatus_F0D3E6A8 {
	return &MethodChannelsUpdateEmojiStatus_F0D3E6A8{}
}

type MethodChannelsUpdatePaidMessagesPrice_4B12327B struct {
	FFlags1                    uint32
	FBroadcastMessagesAllowed2 bool
	FChannel3                  core.Value
	FSendPaidMessagesStars4    int64
}

func (*MethodChannelsUpdatePaidMessagesPrice_4B12327B) TLID() uint32 { return 0x4b12327b }
func (*MethodChannelsUpdatePaidMessagesPrice_4B12327B) TLName() string {
	return "channels.updatePaidMessagesPrice"
}
func NewMethodChannelsUpdatePaidMessagesPrice_4B12327B() *MethodChannelsUpdatePaidMessagesPrice_4B12327B {
	return &MethodChannelsUpdatePaidMessagesPrice_4B12327B{}
}

type MethodChannelsUpdateUsername_3514B3DE struct {
	FChannel1  core.Value
	FUsername2 core.String
}

func (*MethodChannelsUpdateUsername_3514B3DE) TLID() uint32   { return 0x3514b3de }
func (*MethodChannelsUpdateUsername_3514B3DE) TLName() string { return "channels.updateUsername" }
func NewMethodChannelsUpdateUsername_3514B3DE() *MethodChannelsUpdateUsername_3514B3DE {
	return &MethodChannelsUpdateUsername_3514B3DE{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "channels.adminLogResults", Constructor: 0xed8af74d, Result: "channels.AdminLogResults", Function: false, Fields: []core.Field{{Name: "events", Type: "Vector<ChannelAdminLogEvent>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChannelsAdminLogResults_ED8AF74D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.channelParticipant", Constructor: 0xdfb80317, Result: "channels.ChannelParticipant", Function: false, Fields: []core.Field{{Name: "participant", Type: "ChannelParticipant", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChannelsChannelParticipant_DFB80317{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.channelParticipants", Constructor: 0x9ab0feaf, Result: "channels.ChannelParticipants", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "participants", Type: "Vector<ChannelParticipant>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorChannelsChannelParticipants_9AB0FEAF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.channelParticipantsNotModified", Constructor: 0xf0173fe9, Result: "channels.ChannelParticipants", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelsChannelParticipantsNotModified_F0173FE9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.checkSearchPostsFlood", Constructor: 0x22567115, Result: "SearchPostsFlood", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query", Type: "flags.0?string", Flag: 0, Index: 1}}}, func() core.Value { return &MethodChannelsCheckSearchPostsFlood_22567115{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.checkUsername", Constructor: 0x10e6bd2c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "username", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsCheckUsername_10E6BD2C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.convertToGigagroup", Constructor: 0x0b290c69, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsConvertToGigagroup_0B290C69{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.createChannel", Constructor: 0x91006707, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "broadcast", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "megagroup", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "for_import", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "forum", Type: "flags.5?true", Flag: 5, Index: 4}, {Name: "title", Type: "string", Flag: -1, Index: 5}, {Name: "about", Type: "string", Flag: -1, Index: 6}, {Name: "geo_point", Type: "flags.2?InputGeoPoint", Flag: 2, Index: 7}, {Name: "address", Type: "flags.2?string", Flag: 2, Index: 8}, {Name: "ttl_period", Type: "flags.4?int", Flag: 4, Index: 9}}}, func() core.Value { return &MethodChannelsCreateChannel_91006707{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.deactivateAllUsernames", Constructor: 0x0a245dd3, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsDeactivateAllUsernames_0A245DD3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.deleteChannel", Constructor: 0xc0111fe3, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsDeleteChannel_C0111FE3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.deleteHistory", Constructor: 0x9baa9647, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "for_everyone", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "max_id", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodChannelsDeleteHistory_9BAA9647{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.deleteMessages", Constructor: 0x84c1fd4e, Result: "messages.AffectedMessages", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsDeleteMessages_84C1FD4E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.deleteParticipantHistory", Constructor: 0x367544db, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsDeleteParticipantHistory_367544DB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.editAdmin", Constructor: 0x9a98ad68, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 1}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 2}, {Name: "admin_rights", Type: "ChatAdminRights", Flag: -1, Index: 3}, {Name: "rank", Type: "flags.0?string", Flag: 0, Index: 4}}}, func() core.Value { return &MethodChannelsEditAdmin_9A98AD68{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.editBanned", Constructor: 0x96e6cd81, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "banned_rights", Type: "ChatBannedRights", Flag: -1, Index: 2}}}, func() core.Value { return &MethodChannelsEditBanned_96E6CD81{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.editLocation", Constructor: 0x58e63f6d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 1}, {Name: "address", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodChannelsEditLocation_58E63F6D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.editPhoto", Constructor: 0xf12e57c9, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "photo", Type: "InputChatPhoto", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsEditPhoto_F12E57C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.editTitle", Constructor: 0x566decd0, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsEditTitle_566DECD0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.exportMessageLink", Constructor: 0xe63fadeb, Result: "ExportedMessageLink", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "grouped", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "thread", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 3}, {Name: "id", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodChannelsExportMessageLink_E63FADEB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getAdminLog", Constructor: 0x33ddf480, Result: "channels.AdminLogResults", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 1}, {Name: "q", Type: "string", Flag: -1, Index: 2}, {Name: "events_filter", Type: "flags.0?ChannelAdminLogEventsFilter", Flag: 0, Index: 3}, {Name: "admins", Type: "flags.1?Vector<InputUser>", Flag: 1, Index: 4}, {Name: "max_id", Type: "long", Flag: -1, Index: 5}, {Name: "min_id", Type: "long", Flag: -1, Index: 6}, {Name: "limit", Type: "int", Flag: -1, Index: 7}}}, func() core.Value { return &MethodChannelsGetAdminLog_33DDF480{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getAdminedPublicChannels", Constructor: 0xf8b036af, Result: "messages.Chats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "by_location", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "check_limit", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "for_personal", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "for_community_peer", Type: "flags.3?true", Flag: 3, Index: 4}}}, func() core.Value { return &MethodChannelsGetAdminedPublicChannels_F8B036AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getChannelRecommendations", Constructor: 0x25a71742, Result: "messages.Chats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel", Type: "flags.0?InputChannel", Flag: 0, Index: 1}}}, func() core.Value { return &MethodChannelsGetChannelRecommendations_25A71742{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getChannels", Constructor: 0x0a7f6bbb, Result: "messages.Chats", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<InputChannel>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsGetChannels_0A7F6BBB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getFullChannel", Constructor: 0x08736a09, Result: "messages.ChatFull", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsGetFullChannel_08736A09{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getGroupsForDiscussion", Constructor: 0xf5dad378, Result: "messages.Chats", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodChannelsGetGroupsForDiscussion_F5DAD378{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getInactiveChannels", Constructor: 0x11e831ee, Result: "messages.InactiveChats", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodChannelsGetInactiveChannels_11E831EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getLeftChannels", Constructor: 0x8341ecc0, Result: "messages.Chats", Function: true, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsGetLeftChannels_8341ECC0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getMessageAuthor", Constructor: 0xece2a0e6, Result: "User", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsGetMessageAuthor_ECE2A0E6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getMessages", Constructor: 0xad8c9a23, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<InputMessage>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsGetMessages_AD8C9A23{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getParticipant", Constructor: 0xa0ab6cc6, Result: "channels.ChannelParticipant", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsGetParticipant_A0AB6CC6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getParticipants", Constructor: 0x77ced9d0, Result: "channels.ChannelParticipants", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "filter", Type: "ChannelParticipantsFilter", Flag: -1, Index: 1}, {Name: "offset", Type: "int", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}, {Name: "hash", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &MethodChannelsGetParticipants_77CED9D0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.getSendAs", Constructor: 0xe785a43f, Result: "channels.SendAsPeers", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "for_paid_reactions", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "for_live_stories", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}}}, func() core.Value { return &MethodChannelsGetSendAs_E785A43F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.inviteToChannel", Constructor: 0xc9e33d54, Result: "messages.InvitedUsers", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<InputUser>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsInviteToChannel_C9E33D54{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.joinChannel", Constructor: 0x7f6a1e22, Result: "messages.ChatInviteJoinResult", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsJoinChannel_7F6A1E22{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.leaveChannel", Constructor: 0xf836aa95, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &MethodChannelsLeaveChannel_F836AA95{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.readHistory", Constructor: 0xcc104937, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "max_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsReadHistory_CC104937{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.readMessageContents", Constructor: 0xeab5dc38, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsReadMessageContents_EAB5DC38{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.reorderUsernames", Constructor: 0xb45ced1d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "order", Type: "Vector<string>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsReorderUsernames_B45CED1D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.reportAntiSpamFalsePositive", Constructor: 0xa850a693, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsReportAntiSpamFalsePositive_A850A693{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.reportSpam", Constructor: 0xf44a8315, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodChannelsReportSpam_F44A8315{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.restrictSponsoredMessages", Constructor: 0x9ae91519, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "restricted", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsRestrictSponsoredMessages_9AE91519{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.searchPosts", Constructor: 0xf2c4f24d, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "hashtag", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "query", Type: "flags.1?string", Flag: 1, Index: 2}, {Name: "offset_rate", Type: "int", Flag: -1, Index: 3}, {Name: "offset_peer", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "offset_id", Type: "int", Flag: -1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}, {Name: "allow_paid_stars", Type: "flags.2?long", Flag: 2, Index: 7}}}, func() core.Value { return &MethodChannelsSearchPosts_F2C4F24D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.sendAsPeers", Constructor: 0xf496b0c6, Result: "channels.SendAsPeers", Function: false, Fields: []core.Field{{Name: "peers", Type: "Vector<SendAsPeer>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChannelsSendAsPeers_F496B0C6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.setBoostsToUnblockRestrictions", Constructor: 0xad399cee, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "boosts", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsSetBoostsToUnblockRestrictions_AD399CEE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.setDiscussionGroup", Constructor: 0x40582bb2, Result: "Bool", Function: true, Fields: []core.Field{{Name: "broadcast", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "group", Type: "InputChannel", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsSetDiscussionGroup_40582BB2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.setEmojiStickers", Constructor: 0x3cd930b7, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsSetEmojiStickers_3CD930B7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.setMainProfileTab", Constructor: 0x3583fcb1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "tab", Type: "ProfileTab", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsSetMainProfileTab_3583FCB1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.setStickers", Constructor: 0xea8ca4f9, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsSetStickers_EA8CA4F9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.sponsoredMessageReportResultAdsHidden", Constructor: 0x3e3bcf2f, Result: "channels.SponsoredMessageReportResult", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelsSponsoredMessageReportResultAdsHidden_3E3BCF2F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.sponsoredMessageReportResultChooseOption", Constructor: 0x846f9e42, Result: "channels.SponsoredMessageReportResult", Function: false, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}, {Name: "options", Type: "Vector<SponsoredMessageReportOption>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelsSponsoredMessageReportResultChooseOption_846F9E42{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.sponsoredMessageReportResultReported", Constructor: 0xad798849, Result: "channels.SponsoredMessageReportResult", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelsSponsoredMessageReportResultReported_AD798849{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleAntiSpam", Constructor: 0x68f3e4eb, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsToggleAntiSpam_68F3E4EB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleAutotranslation", Constructor: 0x167fc0a1, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsToggleAutotranslation_167FC0A1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleForum", Constructor: 0xa2952b54, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}, {Name: "tabs", Type: "Bool", Flag: -1, Index: 2}, {Name: "sidebar", Type: "Bool", Flag: -1, Index: 3}}}, func() core.Value { return &MethodChannelsToggleForum_A2952B54{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleJoinRequest", Constructor: 0x0ecc2618, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "apply_to_invites", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 3}, {Name: "guard_bot", Type: "flags.0?InputUser", Flag: 0, Index: 4}}}, func() core.Value { return &MethodChannelsToggleJoinRequest_0ECC2618{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleJoinToSend", Constructor: 0xe4cb9580, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsToggleJoinToSend_E4CB9580{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleParticipantsHidden", Constructor: 0x6a6e7854, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsToggleParticipantsHidden_6A6E7854{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.togglePreHistoryHidden", Constructor: 0xeabbb94c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsTogglePreHistoryHidden_EABBB94C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleSignatures", Constructor: 0x418d549c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "signatures_enabled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "profiles_enabled", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 3}}}, func() core.Value { return &MethodChannelsToggleSignatures_418D549C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleSlowMode", Constructor: 0xedd49ef0, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "seconds", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsToggleSlowMode_EDD49EF0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleUsername", Constructor: 0x50f24105, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "username", Type: "string", Flag: -1, Index: 1}, {Name: "active", Type: "Bool", Flag: -1, Index: 2}}}, func() core.Value { return &MethodChannelsToggleUsername_50F24105{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.toggleViewForumAsMessages", Constructor: 0x9738bb15, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsToggleViewForumAsMessages_9738BB15{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.updateColor", Constructor: 0xd8aa3671, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "for_profile", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "color", Type: "flags.2?int", Flag: 2, Index: 3}, {Name: "background_emoji_id", Type: "flags.0?long", Flag: 0, Index: 4}}}, func() core.Value { return &MethodChannelsUpdateColor_D8AA3671{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.updateEmojiStatus", Constructor: 0xf0d3e6a8, Result: "Updates", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "emoji_status", Type: "EmojiStatus", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsUpdateEmojiStatus_F0D3E6A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.updatePaidMessagesPrice", Constructor: 0x4b12327b, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "broadcast_messages_allowed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 2}, {Name: "send_paid_messages_stars", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &MethodChannelsUpdatePaidMessagesPrice_4B12327B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channels.updateUsername", Constructor: 0x3514b3de, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}, {Name: "username", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodChannelsUpdateUsername_3514B3DE{} }); err != nil {
		return err
	}
	return nil
}
