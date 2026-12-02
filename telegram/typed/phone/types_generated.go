package phone

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedPhoneExportedGroupCallInvite interface {
	core.Value
	isBoxedPhoneExportedGroupCallInvite()
}
type BoxedPhoneGroupCall interface {
	core.Value
	isBoxedPhoneGroupCall()
}
type BoxedPhoneGroupCallStars interface {
	core.Value
	isBoxedPhoneGroupCallStars()
}
type BoxedPhoneGroupCallStreamChannels interface {
	core.Value
	isBoxedPhoneGroupCallStreamChannels()
}
type BoxedPhoneGroupCallStreamRtmpUrl interface {
	core.Value
	isBoxedPhoneGroupCallStreamRtmpUrl()
}
type BoxedPhoneGroupParticipants interface {
	core.Value
	isBoxedPhoneGroupParticipants()
}
type BoxedPhoneJoinAsPeers interface {
	core.Value
	isBoxedPhoneJoinAsPeers()
}
type BoxedPhonePhoneCall interface {
	core.Value
	isBoxedPhonePhoneCall()
}

type MethodPhoneAcceptCall_3BD2B4A0 struct {
	FPeer1     core.Value
	FGB2       core.Bytes
	FProtocol3 core.Value
}

func (*MethodPhoneAcceptCall_3BD2B4A0) TLID() uint32   { return 0x3bd2b4a0 }
func (*MethodPhoneAcceptCall_3BD2B4A0) TLName() string { return "phone.acceptCall" }
func NewMethodPhoneAcceptCall_3BD2B4A0() *MethodPhoneAcceptCall_3BD2B4A0 {
	return &MethodPhoneAcceptCall_3BD2B4A0{}
}

type MethodPhoneCheckGroupCall_B59CF977 struct {
	FCall1    core.Value
	FSources2 []int32
}

func (*MethodPhoneCheckGroupCall_B59CF977) TLID() uint32   { return 0xb59cf977 }
func (*MethodPhoneCheckGroupCall_B59CF977) TLName() string { return "phone.checkGroupCall" }
func NewMethodPhoneCheckGroupCall_B59CF977() *MethodPhoneCheckGroupCall_B59CF977 {
	return &MethodPhoneCheckGroupCall_B59CF977{}
}

type MethodPhoneConfirmCall_2EFE1722 struct {
	FPeer1           core.Value
	FGA2             core.Bytes
	FKeyFingerprint3 int64
	FProtocol4       core.Value
}

func (*MethodPhoneConfirmCall_2EFE1722) TLID() uint32   { return 0x2efe1722 }
func (*MethodPhoneConfirmCall_2EFE1722) TLName() string { return "phone.confirmCall" }
func NewMethodPhoneConfirmCall_2EFE1722() *MethodPhoneConfirmCall_2EFE1722 {
	return &MethodPhoneConfirmCall_2EFE1722{}
}

type MethodPhoneCreateConferenceCall_7D0444BB struct {
	FFlags1        uint32
	FMuted2        bool
	FVideoStopped3 bool
	FJoin4         bool
	FRandomId5     int32
	FPublicKey6    *core.Int256
	FBlock7        *core.Bytes
	FParams8       core.Value
}

func (*MethodPhoneCreateConferenceCall_7D0444BB) TLID() uint32   { return 0x7d0444bb }
func (*MethodPhoneCreateConferenceCall_7D0444BB) TLName() string { return "phone.createConferenceCall" }
func NewMethodPhoneCreateConferenceCall_7D0444BB() *MethodPhoneCreateConferenceCall_7D0444BB {
	return &MethodPhoneCreateConferenceCall_7D0444BB{}
}

type MethodPhoneCreateGroupCall_48CDC6D8 struct {
	FFlags1        uint32
	FRtmpStream2   bool
	FPeer3         core.Value
	FRandomId4     int32
	FTitle5        *core.String
	FScheduleDate6 *int32
}

func (*MethodPhoneCreateGroupCall_48CDC6D8) TLID() uint32   { return 0x48cdc6d8 }
func (*MethodPhoneCreateGroupCall_48CDC6D8) TLName() string { return "phone.createGroupCall" }
func NewMethodPhoneCreateGroupCall_48CDC6D8() *MethodPhoneCreateGroupCall_48CDC6D8 {
	return &MethodPhoneCreateGroupCall_48CDC6D8{}
}

type MethodPhoneDeclineConferenceCallInvite_3C479971 struct {
	FMsgId1 int32
}

func (*MethodPhoneDeclineConferenceCallInvite_3C479971) TLID() uint32 { return 0x3c479971 }
func (*MethodPhoneDeclineConferenceCallInvite_3C479971) TLName() string {
	return "phone.declineConferenceCallInvite"
}
func NewMethodPhoneDeclineConferenceCallInvite_3C479971() *MethodPhoneDeclineConferenceCallInvite_3C479971 {
	return &MethodPhoneDeclineConferenceCallInvite_3C479971{}
}

type MethodPhoneDeleteConferenceCallParticipants_8CA60525 struct {
	FFlags1    uint32
	FOnlyLeft2 bool
	FKick3     bool
	FCall4     core.Value
	FIds5      []int64
	FBlock6    core.Bytes
}

func (*MethodPhoneDeleteConferenceCallParticipants_8CA60525) TLID() uint32 { return 0x8ca60525 }
func (*MethodPhoneDeleteConferenceCallParticipants_8CA60525) TLName() string {
	return "phone.deleteConferenceCallParticipants"
}
func NewMethodPhoneDeleteConferenceCallParticipants_8CA60525() *MethodPhoneDeleteConferenceCallParticipants_8CA60525 {
	return &MethodPhoneDeleteConferenceCallParticipants_8CA60525{}
}

type MethodPhoneDeleteGroupCallMessages_F64F54F7 struct {
	FFlags1      uint32
	FReportSpam2 bool
	FCall3       core.Value
	FMessages4   []int32
}

func (*MethodPhoneDeleteGroupCallMessages_F64F54F7) TLID() uint32 { return 0xf64f54f7 }
func (*MethodPhoneDeleteGroupCallMessages_F64F54F7) TLName() string {
	return "phone.deleteGroupCallMessages"
}
func NewMethodPhoneDeleteGroupCallMessages_F64F54F7() *MethodPhoneDeleteGroupCallMessages_F64F54F7 {
	return &MethodPhoneDeleteGroupCallMessages_F64F54F7{}
}

type MethodPhoneDeleteGroupCallParticipantMessages_1DBFECA0 struct {
	FFlags1       uint32
	FReportSpam2  bool
	FCall3        core.Value
	FParticipant4 core.Value
}

func (*MethodPhoneDeleteGroupCallParticipantMessages_1DBFECA0) TLID() uint32 { return 0x1dbfeca0 }
func (*MethodPhoneDeleteGroupCallParticipantMessages_1DBFECA0) TLName() string {
	return "phone.deleteGroupCallParticipantMessages"
}
func NewMethodPhoneDeleteGroupCallParticipantMessages_1DBFECA0() *MethodPhoneDeleteGroupCallParticipantMessages_1DBFECA0 {
	return &MethodPhoneDeleteGroupCallParticipantMessages_1DBFECA0{}
}

type MethodPhoneDiscardCall_B2CBC1C0 struct {
	FFlags1        uint32
	FVideo2        bool
	FPeer3         core.Value
	FDuration4     int32
	FReason5       core.Value
	FConnectionId6 int64
}

func (*MethodPhoneDiscardCall_B2CBC1C0) TLID() uint32   { return 0xb2cbc1c0 }
func (*MethodPhoneDiscardCall_B2CBC1C0) TLName() string { return "phone.discardCall" }
func NewMethodPhoneDiscardCall_B2CBC1C0() *MethodPhoneDiscardCall_B2CBC1C0 {
	return &MethodPhoneDiscardCall_B2CBC1C0{}
}

type MethodPhoneDiscardGroupCall_7A777135 struct {
	FCall1 core.Value
}

func (*MethodPhoneDiscardGroupCall_7A777135) TLID() uint32   { return 0x7a777135 }
func (*MethodPhoneDiscardGroupCall_7A777135) TLName() string { return "phone.discardGroupCall" }
func NewMethodPhoneDiscardGroupCall_7A777135() *MethodPhoneDiscardGroupCall_7A777135 {
	return &MethodPhoneDiscardGroupCall_7A777135{}
}

type MethodPhoneEditGroupCallParticipant_A5273ABF struct {
	FFlags1              uint32
	FCall2               core.Value
	FParticipant3        core.Value
	FMuted4              core.Value
	FVolume5             *int32
	FRaiseHand6          core.Value
	FVideoStopped7       core.Value
	FVideoPaused8        core.Value
	FPresentationPaused9 core.Value
}

func (*MethodPhoneEditGroupCallParticipant_A5273ABF) TLID() uint32 { return 0xa5273abf }
func (*MethodPhoneEditGroupCallParticipant_A5273ABF) TLName() string {
	return "phone.editGroupCallParticipant"
}
func NewMethodPhoneEditGroupCallParticipant_A5273ABF() *MethodPhoneEditGroupCallParticipant_A5273ABF {
	return &MethodPhoneEditGroupCallParticipant_A5273ABF{}
}

type MethodPhoneEditGroupCallTitle_1CA6AC0A struct {
	FCall1  core.Value
	FTitle2 core.String
}

func (*MethodPhoneEditGroupCallTitle_1CA6AC0A) TLID() uint32   { return 0x1ca6ac0a }
func (*MethodPhoneEditGroupCallTitle_1CA6AC0A) TLName() string { return "phone.editGroupCallTitle" }
func NewMethodPhoneEditGroupCallTitle_1CA6AC0A() *MethodPhoneEditGroupCallTitle_1CA6AC0A {
	return &MethodPhoneEditGroupCallTitle_1CA6AC0A{}
}

type MethodPhoneExportGroupCallInvite_E6AA647F struct {
	FFlags1         uint32
	FCanSelfUnmute2 bool
	FCall3          core.Value
}

func (*MethodPhoneExportGroupCallInvite_E6AA647F) TLID() uint32 { return 0xe6aa647f }
func (*MethodPhoneExportGroupCallInvite_E6AA647F) TLName() string {
	return "phone.exportGroupCallInvite"
}
func NewMethodPhoneExportGroupCallInvite_E6AA647F() *MethodPhoneExportGroupCallInvite_E6AA647F {
	return &MethodPhoneExportGroupCallInvite_E6AA647F{}
}

type ConstructorPhoneExportedGroupCallInvite_204BD158 struct {
	FLink1 core.String
}

func (*ConstructorPhoneExportedGroupCallInvite_204BD158) TLID() uint32 { return 0x204bd158 }
func (*ConstructorPhoneExportedGroupCallInvite_204BD158) TLName() string {
	return "phone.exportedGroupCallInvite"
}
func (*ConstructorPhoneExportedGroupCallInvite_204BD158) isBoxedPhoneExportedGroupCallInvite() {}
func NewConstructorPhoneExportedGroupCallInvite_204BD158() *ConstructorPhoneExportedGroupCallInvite_204BD158 {
	return &ConstructorPhoneExportedGroupCallInvite_204BD158{}
}

type MethodPhoneGetCallConfig_55451FA9 struct {
}

func (*MethodPhoneGetCallConfig_55451FA9) TLID() uint32   { return 0x55451fa9 }
func (*MethodPhoneGetCallConfig_55451FA9) TLName() string { return "phone.getCallConfig" }
func NewMethodPhoneGetCallConfig_55451FA9() *MethodPhoneGetCallConfig_55451FA9 {
	return &MethodPhoneGetCallConfig_55451FA9{}
}

type MethodPhoneGetGroupCall_041845DB struct {
	FCall1  core.Value
	FLimit2 int32
}

func (*MethodPhoneGetGroupCall_041845DB) TLID() uint32   { return 0x041845db }
func (*MethodPhoneGetGroupCall_041845DB) TLName() string { return "phone.getGroupCall" }
func NewMethodPhoneGetGroupCall_041845DB() *MethodPhoneGetGroupCall_041845DB {
	return &MethodPhoneGetGroupCall_041845DB{}
}

type MethodPhoneGetGroupCallChainBlocks_EE9F88A6 struct {
	FCall1       core.Value
	FSubChainId2 int32
	FOffset3     int32
	FLimit4      int32
}

func (*MethodPhoneGetGroupCallChainBlocks_EE9F88A6) TLID() uint32 { return 0xee9f88a6 }
func (*MethodPhoneGetGroupCallChainBlocks_EE9F88A6) TLName() string {
	return "phone.getGroupCallChainBlocks"
}
func NewMethodPhoneGetGroupCallChainBlocks_EE9F88A6() *MethodPhoneGetGroupCallChainBlocks_EE9F88A6 {
	return &MethodPhoneGetGroupCallChainBlocks_EE9F88A6{}
}

type MethodPhoneGetGroupCallJoinAs_EF7C213A struct {
	FPeer1 core.Value
}

func (*MethodPhoneGetGroupCallJoinAs_EF7C213A) TLID() uint32   { return 0xef7c213a }
func (*MethodPhoneGetGroupCallJoinAs_EF7C213A) TLName() string { return "phone.getGroupCallJoinAs" }
func NewMethodPhoneGetGroupCallJoinAs_EF7C213A() *MethodPhoneGetGroupCallJoinAs_EF7C213A {
	return &MethodPhoneGetGroupCallJoinAs_EF7C213A{}
}

type MethodPhoneGetGroupCallStars_6F636302 struct {
	FCall1 core.Value
}

func (*MethodPhoneGetGroupCallStars_6F636302) TLID() uint32   { return 0x6f636302 }
func (*MethodPhoneGetGroupCallStars_6F636302) TLName() string { return "phone.getGroupCallStars" }
func NewMethodPhoneGetGroupCallStars_6F636302() *MethodPhoneGetGroupCallStars_6F636302 {
	return &MethodPhoneGetGroupCallStars_6F636302{}
}

type MethodPhoneGetGroupCallStreamChannels_1AB21940 struct {
	FCall1 core.Value
}

func (*MethodPhoneGetGroupCallStreamChannels_1AB21940) TLID() uint32 { return 0x1ab21940 }
func (*MethodPhoneGetGroupCallStreamChannels_1AB21940) TLName() string {
	return "phone.getGroupCallStreamChannels"
}
func NewMethodPhoneGetGroupCallStreamChannels_1AB21940() *MethodPhoneGetGroupCallStreamChannels_1AB21940 {
	return &MethodPhoneGetGroupCallStreamChannels_1AB21940{}
}

type MethodPhoneGetGroupCallStreamRtmpUrl_5AF4C73A struct {
	FFlags1     uint32
	FLiveStory2 bool
	FPeer3      core.Value
	FRevoke4    core.Value
}

func (*MethodPhoneGetGroupCallStreamRtmpUrl_5AF4C73A) TLID() uint32 { return 0x5af4c73a }
func (*MethodPhoneGetGroupCallStreamRtmpUrl_5AF4C73A) TLName() string {
	return "phone.getGroupCallStreamRtmpUrl"
}
func NewMethodPhoneGetGroupCallStreamRtmpUrl_5AF4C73A() *MethodPhoneGetGroupCallStreamRtmpUrl_5AF4C73A {
	return &MethodPhoneGetGroupCallStreamRtmpUrl_5AF4C73A{}
}

type MethodPhoneGetGroupParticipants_C558D8AB struct {
	FCall1    core.Value
	FIds2     []core.Value
	FSources3 []int32
	FOffset4  core.String
	FLimit5   int32
}

func (*MethodPhoneGetGroupParticipants_C558D8AB) TLID() uint32   { return 0xc558d8ab }
func (*MethodPhoneGetGroupParticipants_C558D8AB) TLName() string { return "phone.getGroupParticipants" }
func NewMethodPhoneGetGroupParticipants_C558D8AB() *MethodPhoneGetGroupParticipants_C558D8AB {
	return &MethodPhoneGetGroupParticipants_C558D8AB{}
}

type ConstructorPhoneGroupCall_9E727AAD struct {
	FCall1                   core.Value
	FParticipants2           []core.Value
	FParticipantsNextOffset3 core.String
	FChats4                  []core.Value
	FUsers5                  []core.Value
}

func (*ConstructorPhoneGroupCall_9E727AAD) TLID() uint32           { return 0x9e727aad }
func (*ConstructorPhoneGroupCall_9E727AAD) TLName() string         { return "phone.groupCall" }
func (*ConstructorPhoneGroupCall_9E727AAD) isBoxedPhoneGroupCall() {}
func NewConstructorPhoneGroupCall_9E727AAD() *ConstructorPhoneGroupCall_9E727AAD {
	return &ConstructorPhoneGroupCall_9E727AAD{}
}

type ConstructorPhoneGroupCallStars_9D1DBD26 struct {
	FTotalStars1 int64
	FTopDonors2  []core.Value
	FChats3      []core.Value
	FUsers4      []core.Value
}

func (*ConstructorPhoneGroupCallStars_9D1DBD26) TLID() uint32                { return 0x9d1dbd26 }
func (*ConstructorPhoneGroupCallStars_9D1DBD26) TLName() string              { return "phone.groupCallStars" }
func (*ConstructorPhoneGroupCallStars_9D1DBD26) isBoxedPhoneGroupCallStars() {}
func NewConstructorPhoneGroupCallStars_9D1DBD26() *ConstructorPhoneGroupCallStars_9D1DBD26 {
	return &ConstructorPhoneGroupCallStars_9D1DBD26{}
}

type ConstructorPhoneGroupCallStreamChannels_D0E482B2 struct {
	FChannels1 []core.Value
}

func (*ConstructorPhoneGroupCallStreamChannels_D0E482B2) TLID() uint32 { return 0xd0e482b2 }
func (*ConstructorPhoneGroupCallStreamChannels_D0E482B2) TLName() string {
	return "phone.groupCallStreamChannels"
}
func (*ConstructorPhoneGroupCallStreamChannels_D0E482B2) isBoxedPhoneGroupCallStreamChannels() {}
func NewConstructorPhoneGroupCallStreamChannels_D0E482B2() *ConstructorPhoneGroupCallStreamChannels_D0E482B2 {
	return &ConstructorPhoneGroupCallStreamChannels_D0E482B2{}
}

type ConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432 struct {
	FUrl1 core.String
	FKey2 core.String
}

func (*ConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432) TLID() uint32 { return 0x2dbf3432 }
func (*ConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432) TLName() string {
	return "phone.groupCallStreamRtmpUrl"
}
func (*ConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432) isBoxedPhoneGroupCallStreamRtmpUrl() {}
func NewConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432() *ConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432 {
	return &ConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432{}
}

type ConstructorPhoneGroupParticipants_F47751B6 struct {
	FCount1        int32
	FParticipants2 []core.Value
	FNextOffset3   core.String
	FChats4        []core.Value
	FUsers5        []core.Value
	FVersion6      int32
}

func (*ConstructorPhoneGroupParticipants_F47751B6) TLID() uint32                   { return 0xf47751b6 }
func (*ConstructorPhoneGroupParticipants_F47751B6) TLName() string                 { return "phone.groupParticipants" }
func (*ConstructorPhoneGroupParticipants_F47751B6) isBoxedPhoneGroupParticipants() {}
func NewConstructorPhoneGroupParticipants_F47751B6() *ConstructorPhoneGroupParticipants_F47751B6 {
	return &ConstructorPhoneGroupParticipants_F47751B6{}
}

type MethodPhoneInviteConferenceCallParticipant_BCF22685 struct {
	FFlags1  uint32
	FVideo2  bool
	FCall3   core.Value
	FUserId4 core.Value
}

func (*MethodPhoneInviteConferenceCallParticipant_BCF22685) TLID() uint32 { return 0xbcf22685 }
func (*MethodPhoneInviteConferenceCallParticipant_BCF22685) TLName() string {
	return "phone.inviteConferenceCallParticipant"
}
func NewMethodPhoneInviteConferenceCallParticipant_BCF22685() *MethodPhoneInviteConferenceCallParticipant_BCF22685 {
	return &MethodPhoneInviteConferenceCallParticipant_BCF22685{}
}

type MethodPhoneInviteToGroupCall_7B393160 struct {
	FCall1  core.Value
	FUsers2 []core.Value
}

func (*MethodPhoneInviteToGroupCall_7B393160) TLID() uint32   { return 0x7b393160 }
func (*MethodPhoneInviteToGroupCall_7B393160) TLName() string { return "phone.inviteToGroupCall" }
func NewMethodPhoneInviteToGroupCall_7B393160() *MethodPhoneInviteToGroupCall_7B393160 {
	return &MethodPhoneInviteToGroupCall_7B393160{}
}

type ConstructorPhoneJoinAsPeers_AFE5623F struct {
	FPeers1 []core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorPhoneJoinAsPeers_AFE5623F) TLID() uint32             { return 0xafe5623f }
func (*ConstructorPhoneJoinAsPeers_AFE5623F) TLName() string           { return "phone.joinAsPeers" }
func (*ConstructorPhoneJoinAsPeers_AFE5623F) isBoxedPhoneJoinAsPeers() {}
func NewConstructorPhoneJoinAsPeers_AFE5623F() *ConstructorPhoneJoinAsPeers_AFE5623F {
	return &ConstructorPhoneJoinAsPeers_AFE5623F{}
}

type MethodPhoneJoinGroupCall_8FB53057 struct {
	FFlags1        uint32
	FMuted2        bool
	FVideoStopped3 bool
	FCall4         core.Value
	FJoinAs5       core.Value
	FInviteHash6   *core.String
	FPublicKey7    *core.Int256
	FBlock8        *core.Bytes
	FParams9       core.Value
}

func (*MethodPhoneJoinGroupCall_8FB53057) TLID() uint32   { return 0x8fb53057 }
func (*MethodPhoneJoinGroupCall_8FB53057) TLName() string { return "phone.joinGroupCall" }
func NewMethodPhoneJoinGroupCall_8FB53057() *MethodPhoneJoinGroupCall_8FB53057 {
	return &MethodPhoneJoinGroupCall_8FB53057{}
}

type MethodPhoneJoinGroupCallPresentation_CBEA6BC4 struct {
	FCall1   core.Value
	FParams2 core.Value
}

func (*MethodPhoneJoinGroupCallPresentation_CBEA6BC4) TLID() uint32 { return 0xcbea6bc4 }
func (*MethodPhoneJoinGroupCallPresentation_CBEA6BC4) TLName() string {
	return "phone.joinGroupCallPresentation"
}
func NewMethodPhoneJoinGroupCallPresentation_CBEA6BC4() *MethodPhoneJoinGroupCallPresentation_CBEA6BC4 {
	return &MethodPhoneJoinGroupCallPresentation_CBEA6BC4{}
}

type MethodPhoneLeaveGroupCall_500377F9 struct {
	FCall1   core.Value
	FSource2 int32
}

func (*MethodPhoneLeaveGroupCall_500377F9) TLID() uint32   { return 0x500377f9 }
func (*MethodPhoneLeaveGroupCall_500377F9) TLName() string { return "phone.leaveGroupCall" }
func NewMethodPhoneLeaveGroupCall_500377F9() *MethodPhoneLeaveGroupCall_500377F9 {
	return &MethodPhoneLeaveGroupCall_500377F9{}
}

type MethodPhoneLeaveGroupCallPresentation_1C50D144 struct {
	FCall1 core.Value
}

func (*MethodPhoneLeaveGroupCallPresentation_1C50D144) TLID() uint32 { return 0x1c50d144 }
func (*MethodPhoneLeaveGroupCallPresentation_1C50D144) TLName() string {
	return "phone.leaveGroupCallPresentation"
}
func NewMethodPhoneLeaveGroupCallPresentation_1C50D144() *MethodPhoneLeaveGroupCallPresentation_1C50D144 {
	return &MethodPhoneLeaveGroupCallPresentation_1C50D144{}
}

type ConstructorPhonePhoneCall_EC82E140 struct {
	FPhoneCall1 core.Value
	FUsers2     []core.Value
}

func (*ConstructorPhonePhoneCall_EC82E140) TLID() uint32           { return 0xec82e140 }
func (*ConstructorPhonePhoneCall_EC82E140) TLName() string         { return "phone.phoneCall" }
func (*ConstructorPhonePhoneCall_EC82E140) isBoxedPhonePhoneCall() {}
func NewConstructorPhonePhoneCall_EC82E140() *ConstructorPhonePhoneCall_EC82E140 {
	return &ConstructorPhonePhoneCall_EC82E140{}
}

type MethodPhoneReceivedCall_17D54F61 struct {
	FPeer1 core.Value
}

func (*MethodPhoneReceivedCall_17D54F61) TLID() uint32   { return 0x17d54f61 }
func (*MethodPhoneReceivedCall_17D54F61) TLName() string { return "phone.receivedCall" }
func NewMethodPhoneReceivedCall_17D54F61() *MethodPhoneReceivedCall_17D54F61 {
	return &MethodPhoneReceivedCall_17D54F61{}
}

type MethodPhoneRequestCall_42FF96ED struct {
	FFlags1    uint32
	FVideo2    bool
	FUserId3   core.Value
	FRandomId4 int32
	FGAHash5   core.Bytes
	FProtocol6 core.Value
}

func (*MethodPhoneRequestCall_42FF96ED) TLID() uint32   { return 0x42ff96ed }
func (*MethodPhoneRequestCall_42FF96ED) TLName() string { return "phone.requestCall" }
func NewMethodPhoneRequestCall_42FF96ED() *MethodPhoneRequestCall_42FF96ED {
	return &MethodPhoneRequestCall_42FF96ED{}
}

type MethodPhoneSaveCallDebug_277ADD7E struct {
	FPeer1  core.Value
	FDebug2 core.Value
}

func (*MethodPhoneSaveCallDebug_277ADD7E) TLID() uint32   { return 0x277add7e }
func (*MethodPhoneSaveCallDebug_277ADD7E) TLName() string { return "phone.saveCallDebug" }
func NewMethodPhoneSaveCallDebug_277ADD7E() *MethodPhoneSaveCallDebug_277ADD7E {
	return &MethodPhoneSaveCallDebug_277ADD7E{}
}

type MethodPhoneSaveCallLog_41248786 struct {
	FPeer1 core.Value
	FFile2 core.Value
}

func (*MethodPhoneSaveCallLog_41248786) TLID() uint32   { return 0x41248786 }
func (*MethodPhoneSaveCallLog_41248786) TLName() string { return "phone.saveCallLog" }
func NewMethodPhoneSaveCallLog_41248786() *MethodPhoneSaveCallLog_41248786 {
	return &MethodPhoneSaveCallLog_41248786{}
}

type MethodPhoneSaveDefaultGroupCallJoinAs_575E1F8C struct {
	FPeer1   core.Value
	FJoinAs2 core.Value
}

func (*MethodPhoneSaveDefaultGroupCallJoinAs_575E1F8C) TLID() uint32 { return 0x575e1f8c }
func (*MethodPhoneSaveDefaultGroupCallJoinAs_575E1F8C) TLName() string {
	return "phone.saveDefaultGroupCallJoinAs"
}
func NewMethodPhoneSaveDefaultGroupCallJoinAs_575E1F8C() *MethodPhoneSaveDefaultGroupCallJoinAs_575E1F8C {
	return &MethodPhoneSaveDefaultGroupCallJoinAs_575E1F8C{}
}

type MethodPhoneSaveDefaultSendAs_4167ADD1 struct {
	FCall1   core.Value
	FSendAs2 core.Value
}

func (*MethodPhoneSaveDefaultSendAs_4167ADD1) TLID() uint32   { return 0x4167add1 }
func (*MethodPhoneSaveDefaultSendAs_4167ADD1) TLName() string { return "phone.saveDefaultSendAs" }
func NewMethodPhoneSaveDefaultSendAs_4167ADD1() *MethodPhoneSaveDefaultSendAs_4167ADD1 {
	return &MethodPhoneSaveDefaultSendAs_4167ADD1{}
}

type MethodPhoneSendConferenceCallBroadcast_C6701900 struct {
	FCall1  core.Value
	FBlock2 core.Bytes
}

func (*MethodPhoneSendConferenceCallBroadcast_C6701900) TLID() uint32 { return 0xc6701900 }
func (*MethodPhoneSendConferenceCallBroadcast_C6701900) TLName() string {
	return "phone.sendConferenceCallBroadcast"
}
func NewMethodPhoneSendConferenceCallBroadcast_C6701900() *MethodPhoneSendConferenceCallBroadcast_C6701900 {
	return &MethodPhoneSendConferenceCallBroadcast_C6701900{}
}

type MethodPhoneSendGroupCallEncryptedMessage_E5AFA56D struct {
	FCall1             core.Value
	FEncryptedMessage2 core.Bytes
}

func (*MethodPhoneSendGroupCallEncryptedMessage_E5AFA56D) TLID() uint32 { return 0xe5afa56d }
func (*MethodPhoneSendGroupCallEncryptedMessage_E5AFA56D) TLName() string {
	return "phone.sendGroupCallEncryptedMessage"
}
func NewMethodPhoneSendGroupCallEncryptedMessage_E5AFA56D() *MethodPhoneSendGroupCallEncryptedMessage_E5AFA56D {
	return &MethodPhoneSendGroupCallEncryptedMessage_E5AFA56D{}
}

type MethodPhoneSendGroupCallMessage_B1D11410 struct {
	FFlags1          uint32
	FCall2           core.Value
	FRandomId3       int64
	FMessage4        core.Value
	FAllowPaidStars5 *int64
	FSendAs6         core.Value
}

func (*MethodPhoneSendGroupCallMessage_B1D11410) TLID() uint32   { return 0xb1d11410 }
func (*MethodPhoneSendGroupCallMessage_B1D11410) TLName() string { return "phone.sendGroupCallMessage" }
func NewMethodPhoneSendGroupCallMessage_B1D11410() *MethodPhoneSendGroupCallMessage_B1D11410 {
	return &MethodPhoneSendGroupCallMessage_B1D11410{}
}

type MethodPhoneSendSignalingData_FF7A9383 struct {
	FPeer1 core.Value
	FData2 core.Bytes
}

func (*MethodPhoneSendSignalingData_FF7A9383) TLID() uint32   { return 0xff7a9383 }
func (*MethodPhoneSendSignalingData_FF7A9383) TLName() string { return "phone.sendSignalingData" }
func NewMethodPhoneSendSignalingData_FF7A9383() *MethodPhoneSendSignalingData_FF7A9383 {
	return &MethodPhoneSendSignalingData_FF7A9383{}
}

type MethodPhoneSetCallRating_59EAD627 struct {
	FFlags1          uint32
	FUserInitiative2 bool
	FPeer3           core.Value
	FRating4         int32
	FComment5        core.String
}

func (*MethodPhoneSetCallRating_59EAD627) TLID() uint32   { return 0x59ead627 }
func (*MethodPhoneSetCallRating_59EAD627) TLName() string { return "phone.setCallRating" }
func NewMethodPhoneSetCallRating_59EAD627() *MethodPhoneSetCallRating_59EAD627 {
	return &MethodPhoneSetCallRating_59EAD627{}
}

type MethodPhoneStartScheduledGroupCall_5680E342 struct {
	FCall1 core.Value
}

func (*MethodPhoneStartScheduledGroupCall_5680E342) TLID() uint32 { return 0x5680e342 }
func (*MethodPhoneStartScheduledGroupCall_5680E342) TLName() string {
	return "phone.startScheduledGroupCall"
}
func NewMethodPhoneStartScheduledGroupCall_5680E342() *MethodPhoneStartScheduledGroupCall_5680E342 {
	return &MethodPhoneStartScheduledGroupCall_5680E342{}
}

type MethodPhoneToggleGroupCallRecord_F128C708 struct {
	FFlags1         uint32
	FStart2         bool
	FVideo3         bool
	FCall4          core.Value
	FTitle5         *core.String
	FVideoPortrait6 core.Value
}

func (*MethodPhoneToggleGroupCallRecord_F128C708) TLID() uint32 { return 0xf128c708 }
func (*MethodPhoneToggleGroupCallRecord_F128C708) TLName() string {
	return "phone.toggleGroupCallRecord"
}
func NewMethodPhoneToggleGroupCallRecord_F128C708() *MethodPhoneToggleGroupCallRecord_F128C708 {
	return &MethodPhoneToggleGroupCallRecord_F128C708{}
}

type MethodPhoneToggleGroupCallSettings_974392F2 struct {
	FFlags1                 uint32
	FResetInviteHash2       bool
	FCall3                  core.Value
	FJoinMuted4             core.Value
	FMessagesEnabled5       core.Value
	FSendPaidMessagesStars6 *int64
}

func (*MethodPhoneToggleGroupCallSettings_974392F2) TLID() uint32 { return 0x974392f2 }
func (*MethodPhoneToggleGroupCallSettings_974392F2) TLName() string {
	return "phone.toggleGroupCallSettings"
}
func NewMethodPhoneToggleGroupCallSettings_974392F2() *MethodPhoneToggleGroupCallSettings_974392F2 {
	return &MethodPhoneToggleGroupCallSettings_974392F2{}
}

type MethodPhoneToggleGroupCallStartSubscription_219C34E6 struct {
	FCall1       core.Value
	FSubscribed2 core.Value
}

func (*MethodPhoneToggleGroupCallStartSubscription_219C34E6) TLID() uint32 { return 0x219c34e6 }
func (*MethodPhoneToggleGroupCallStartSubscription_219C34E6) TLName() string {
	return "phone.toggleGroupCallStartSubscription"
}
func NewMethodPhoneToggleGroupCallStartSubscription_219C34E6() *MethodPhoneToggleGroupCallStartSubscription_219C34E6 {
	return &MethodPhoneToggleGroupCallStartSubscription_219C34E6{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "phone.acceptCall", Constructor: 0x3bd2b4a0, Result: "phone.PhoneCall", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 0}, {Name: "g_b", Type: "bytes", Flag: -1, Index: 1}, {Name: "protocol", Type: "PhoneCallProtocol", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPhoneAcceptCall_3BD2B4A0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.checkGroupCall", Constructor: 0xb59cf977, Result: "Vector<int>", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "sources", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneCheckGroupCall_B59CF977{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.confirmCall", Constructor: 0x2efe1722, Result: "phone.PhoneCall", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 0}, {Name: "g_a", Type: "bytes", Flag: -1, Index: 1}, {Name: "key_fingerprint", Type: "long", Flag: -1, Index: 2}, {Name: "protocol", Type: "PhoneCallProtocol", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhoneConfirmCall_2EFE1722{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.createConferenceCall", Constructor: 0x7d0444bb, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "muted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "video_stopped", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "join", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "random_id", Type: "int", Flag: -1, Index: 4}, {Name: "public_key", Type: "flags.3?int256", Flag: 3, Index: 5}, {Name: "block", Type: "flags.3?bytes", Flag: 3, Index: 6}, {Name: "params", Type: "flags.3?DataJSON", Flag: 3, Index: 7}}}, func() core.Value { return &MethodPhoneCreateConferenceCall_7D0444BB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.createGroupCall", Constructor: 0x48cdc6d8, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "rtmp_stream", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "random_id", Type: "int", Flag: -1, Index: 3}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "schedule_date", Type: "flags.1?int", Flag: 1, Index: 5}}}, func() core.Value { return &MethodPhoneCreateGroupCall_48CDC6D8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.declineConferenceCallInvite", Constructor: 0x3c479971, Result: "Updates", Function: true, Fields: []core.Field{{Name: "msg_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneDeclineConferenceCallInvite_3C479971{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.deleteConferenceCallParticipants", Constructor: 0x8ca60525, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "only_left", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "kick", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 3}, {Name: "ids", Type: "Vector<long>", Flag: -1, Index: 4}, {Name: "block", Type: "bytes", Flag: -1, Index: 5}}}, func() core.Value { return &MethodPhoneDeleteConferenceCallParticipants_8CA60525{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.deleteGroupCallMessages", Constructor: 0xf64f54f7, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "report_spam", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 2}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhoneDeleteGroupCallMessages_F64F54F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.deleteGroupCallParticipantMessages", Constructor: 0x1dbfeca0, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "report_spam", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 2}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhoneDeleteGroupCallParticipantMessages_1DBFECA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.discardCall", Constructor: 0xb2cbc1c0, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "video", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 2}, {Name: "duration", Type: "int", Flag: -1, Index: 3}, {Name: "reason", Type: "PhoneCallDiscardReason", Flag: -1, Index: 4}, {Name: "connection_id", Type: "long", Flag: -1, Index: 5}}}, func() core.Value { return &MethodPhoneDiscardCall_B2CBC1C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.discardGroupCall", Constructor: 0x7a777135, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneDiscardGroupCall_7A777135{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.editGroupCallParticipant", Constructor: 0xa5273abf, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 1}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "muted", Type: "flags.0?Bool", Flag: 0, Index: 3}, {Name: "volume", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "raise_hand", Type: "flags.2?Bool", Flag: 2, Index: 5}, {Name: "video_stopped", Type: "flags.3?Bool", Flag: 3, Index: 6}, {Name: "video_paused", Type: "flags.4?Bool", Flag: 4, Index: 7}, {Name: "presentation_paused", Type: "flags.5?Bool", Flag: 5, Index: 8}}}, func() core.Value { return &MethodPhoneEditGroupCallParticipant_A5273ABF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.editGroupCallTitle", Constructor: 0x1ca6ac0a, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneEditGroupCallTitle_1CA6AC0A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.exportGroupCallInvite", Constructor: 0xe6aa647f, Result: "phone.ExportedGroupCallInvite", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_self_unmute", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPhoneExportGroupCallInvite_E6AA647F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.exportedGroupCallInvite", Constructor: 0x204bd158, Result: "phone.ExportedGroupCallInvite", Function: false, Fields: []core.Field{{Name: "link", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPhoneExportedGroupCallInvite_204BD158{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getCallConfig", Constructor: 0x55451fa9, Result: "DataJSON", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodPhoneGetCallConfig_55451FA9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getGroupCall", Constructor: 0x041845db, Result: "phone.GroupCall", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneGetGroupCall_041845DB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getGroupCallChainBlocks", Constructor: 0xee9f88a6, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "sub_chain_id", Type: "int", Flag: -1, Index: 1}, {Name: "offset", Type: "int", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhoneGetGroupCallChainBlocks_EE9F88A6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getGroupCallJoinAs", Constructor: 0xef7c213a, Result: "phone.JoinAsPeers", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneGetGroupCallJoinAs_EF7C213A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getGroupCallStars", Constructor: 0x6f636302, Result: "phone.GroupCallStars", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneGetGroupCallStars_6F636302{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getGroupCallStreamChannels", Constructor: 0x1ab21940, Result: "phone.GroupCallStreamChannels", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneGetGroupCallStreamChannels_1AB21940{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getGroupCallStreamRtmpUrl", Constructor: 0x5af4c73a, Result: "phone.GroupCallStreamRtmpUrl", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "live_story", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "revoke", Type: "Bool", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhoneGetGroupCallStreamRtmpUrl_5AF4C73A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.getGroupParticipants", Constructor: 0xc558d8ab, Result: "phone.GroupParticipants", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "ids", Type: "Vector<InputPeer>", Flag: -1, Index: 1}, {Name: "sources", Type: "Vector<int>", Flag: -1, Index: 2}, {Name: "offset", Type: "string", Flag: -1, Index: 3}, {Name: "limit", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodPhoneGetGroupParticipants_C558D8AB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.groupCall", Constructor: 0x9e727aad, Result: "phone.GroupCall", Function: false, Fields: []core.Field{{Name: "call", Type: "GroupCall", Flag: -1, Index: 0}, {Name: "participants", Type: "Vector<GroupCallParticipant>", Flag: -1, Index: 1}, {Name: "participants_next_offset", Type: "string", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorPhoneGroupCall_9E727AAD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.groupCallStars", Constructor: 0x9d1dbd26, Result: "phone.GroupCallStars", Function: false, Fields: []core.Field{{Name: "total_stars", Type: "long", Flag: -1, Index: 0}, {Name: "top_donors", Type: "Vector<GroupCallDonor>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPhoneGroupCallStars_9D1DBD26{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.groupCallStreamChannels", Constructor: 0xd0e482b2, Result: "phone.GroupCallStreamChannels", Function: false, Fields: []core.Field{{Name: "channels", Type: "Vector<GroupCallStreamChannel>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPhoneGroupCallStreamChannels_D0E482B2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.groupCallStreamRtmpUrl", Constructor: 0x2dbf3432, Result: "phone.GroupCallStreamRtmpUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "key", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPhoneGroupCallStreamRtmpUrl_2DBF3432{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.groupParticipants", Constructor: 0xf47751b6, Result: "phone.GroupParticipants", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "participants", Type: "Vector<GroupCallParticipant>", Flag: -1, Index: 1}, {Name: "next_offset", Type: "string", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "version", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorPhoneGroupParticipants_F47751B6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.inviteConferenceCallParticipant", Constructor: 0xbcf22685, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "video", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 2}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhoneInviteConferenceCallParticipant_BCF22685{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.inviteToGroupCall", Constructor: 0x7b393160, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<InputUser>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneInviteToGroupCall_7B393160{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.joinAsPeers", Constructor: 0xafe5623f, Result: "phone.JoinAsPeers", Function: false, Fields: []core.Field{{Name: "peers", Type: "Vector<Peer>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPhoneJoinAsPeers_AFE5623F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.joinGroupCall", Constructor: 0x8fb53057, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "muted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "video_stopped", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 3}, {Name: "join_as", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "invite_hash", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "public_key", Type: "flags.3?int256", Flag: 3, Index: 6}, {Name: "block", Type: "flags.3?bytes", Flag: 3, Index: 7}, {Name: "params", Type: "DataJSON", Flag: -1, Index: 8}}}, func() core.Value { return &MethodPhoneJoinGroupCall_8FB53057{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.joinGroupCallPresentation", Constructor: 0xcbea6bc4, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "params", Type: "DataJSON", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneJoinGroupCallPresentation_CBEA6BC4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.leaveGroupCall", Constructor: 0x500377f9, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "source", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneLeaveGroupCall_500377F9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.leaveGroupCallPresentation", Constructor: 0x1c50d144, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneLeaveGroupCallPresentation_1C50D144{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.phoneCall", Constructor: 0xec82e140, Result: "phone.PhoneCall", Function: false, Fields: []core.Field{{Name: "phone_call", Type: "PhoneCall", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPhonePhoneCall_EC82E140{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.receivedCall", Constructor: 0x17d54f61, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneReceivedCall_17D54F61{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.requestCall", Constructor: 0x42ff96ed, Result: "phone.PhoneCall", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "video", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 2}, {Name: "random_id", Type: "int", Flag: -1, Index: 3}, {Name: "g_a_hash", Type: "bytes", Flag: -1, Index: 4}, {Name: "protocol", Type: "PhoneCallProtocol", Flag: -1, Index: 5}}}, func() core.Value { return &MethodPhoneRequestCall_42FF96ED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.saveCallDebug", Constructor: 0x277add7e, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 0}, {Name: "debug", Type: "DataJSON", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneSaveCallDebug_277ADD7E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.saveCallLog", Constructor: 0x41248786, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 0}, {Name: "file", Type: "InputFile", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneSaveCallLog_41248786{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.saveDefaultGroupCallJoinAs", Constructor: 0x575e1f8c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "join_as", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneSaveDefaultGroupCallJoinAs_575E1F8C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.saveDefaultSendAs", Constructor: 0x4167add1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "send_as", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneSaveDefaultSendAs_4167ADD1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.sendConferenceCallBroadcast", Constructor: 0xc6701900, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "block", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneSendConferenceCallBroadcast_C6701900{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.sendGroupCallEncryptedMessage", Constructor: 0xe5afa56d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "encrypted_message", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneSendGroupCallEncryptedMessage_E5AFA56D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.sendGroupCallMessage", Constructor: 0xb1d11410, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 1}, {Name: "random_id", Type: "long", Flag: -1, Index: 2}, {Name: "message", Type: "TextWithEntities", Flag: -1, Index: 3}, {Name: "allow_paid_stars", Type: "flags.0?long", Flag: 0, Index: 4}, {Name: "send_as", Type: "flags.1?InputPeer", Flag: 1, Index: 5}}}, func() core.Value { return &MethodPhoneSendGroupCallMessage_B1D11410{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.sendSignalingData", Constructor: 0xff7a9383, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 0}, {Name: "data", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneSendSignalingData_FF7A9383{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.setCallRating", Constructor: 0x59ead627, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_initiative", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPhoneCall", Flag: -1, Index: 2}, {Name: "rating", Type: "int", Flag: -1, Index: 3}, {Name: "comment", Type: "string", Flag: -1, Index: 4}}}, func() core.Value { return &MethodPhoneSetCallRating_59EAD627{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.startScheduledGroupCall", Constructor: 0x5680e342, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhoneStartScheduledGroupCall_5680E342{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.toggleGroupCallRecord", Constructor: 0xf128c708, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "start", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "video", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 3}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "video_portrait", Type: "flags.2?Bool", Flag: 2, Index: 5}}}, func() core.Value { return &MethodPhoneToggleGroupCallRecord_F128C708{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.toggleGroupCallSettings", Constructor: 0x974392f2, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reset_invite_hash", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 2}, {Name: "join_muted", Type: "flags.0?Bool", Flag: 0, Index: 3}, {Name: "messages_enabled", Type: "flags.2?Bool", Flag: 2, Index: 4}, {Name: "send_paid_messages_stars", Type: "flags.3?long", Flag: 3, Index: 5}}}, func() core.Value { return &MethodPhoneToggleGroupCallSettings_974392F2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phone.toggleGroupCallStartSubscription", Constructor: 0x219c34e6, Result: "Updates", Function: true, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "subscribed", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPhoneToggleGroupCallStartSubscription_219C34E6{} }); err != nil {
		return err
	}
	return nil
}
