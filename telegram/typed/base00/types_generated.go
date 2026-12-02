package base00

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedAccessPointRule interface {
	core.Value
	isBoxedAccessPointRule()
}
type BoxedBool interface {
	core.Value
	isBoxedBool()
}
type BoxedChat interface {
	core.Value
	isBoxedChat()
}
type BoxedChatFull interface {
	core.Value
	isBoxedChatFull()
}
type BoxedChatParticipant interface {
	core.Value
	isBoxedChatParticipant()
}
type BoxedChatParticipants interface {
	core.Value
	isBoxedChatParticipants()
}
type BoxedChatPhoto interface {
	core.Value
	isBoxedChatPhoto()
}
type BoxedError interface {
	core.Value
	isBoxedError()
}
type BoxedInputChatPhoto interface {
	core.Value
	isBoxedInputChatPhoto()
}
type BoxedInputContact interface {
	core.Value
	isBoxedInputContact()
}
type BoxedInputFile interface {
	core.Value
	isBoxedInputFile()
}
type BoxedInputFileLocation interface {
	core.Value
	isBoxedInputFileLocation()
}
type BoxedInputGeoPoint interface {
	core.Value
	isBoxedInputGeoPoint()
}
type BoxedInputMedia interface {
	core.Value
	isBoxedInputMedia()
}
type BoxedInputPeer interface {
	core.Value
	isBoxedInputPeer()
}
type BoxedInputPhoto interface {
	core.Value
	isBoxedInputPhoto()
}
type BoxedInputUser interface {
	core.Value
	isBoxedInputUser()
}
type BoxedIpPort interface {
	core.Value
	isBoxedIpPort()
}
type BoxedMessage interface {
	core.Value
	isBoxedMessage()
}
type BoxedMessageAction interface {
	core.Value
	isBoxedMessageAction()
}
type BoxedMessageMedia interface {
	core.Value
	isBoxedMessageMedia()
}
type BoxedPeer interface {
	core.Value
	isBoxedPeer()
}
type BoxedTrue interface {
	core.Value
	isBoxedTrue()
}
type BoxedUser interface {
	core.Value
	isBoxedUser()
}
type BoxedUserProfilePhoto interface {
	core.Value
	isBoxedUserProfilePhoto()
}
type BoxedUserStatus interface {
	core.Value
	isBoxedUserStatus()
}
type BoxedVectorT interface {
	core.Value
	isBoxedVectorT()
}

type ConstructorAccessPointRule_4679B65F struct {
	FPhonePrefixRules1 core.String
	FDcId2             int32
	FIps3              []core.Value
}

func (*ConstructorAccessPointRule_4679B65F) TLID() uint32            { return 0x4679b65f }
func (*ConstructorAccessPointRule_4679B65F) TLName() string          { return "accessPointRule" }
func (*ConstructorAccessPointRule_4679B65F) isBoxedAccessPointRule() {}
func NewConstructorAccessPointRule_4679B65F() *ConstructorAccessPointRule_4679B65F {
	return &ConstructorAccessPointRule_4679B65F{}
}

type ConstructorBoolFalse_BC799737 struct {
}

func (*ConstructorBoolFalse_BC799737) TLID() uint32   { return 0xbc799737 }
func (*ConstructorBoolFalse_BC799737) TLName() string { return "boolFalse" }
func (*ConstructorBoolFalse_BC799737) isBoxedBool()   {}
func NewConstructorBoolFalse_BC799737() *ConstructorBoolFalse_BC799737 {
	return &ConstructorBoolFalse_BC799737{}
}

type ConstructorBoolTrue_997275B5 struct {
}

func (*ConstructorBoolTrue_997275B5) TLID() uint32   { return 0x997275b5 }
func (*ConstructorBoolTrue_997275B5) TLName() string { return "boolTrue" }
func (*ConstructorBoolTrue_997275B5) isBoxedBool()   {}
func NewConstructorBoolTrue_997275B5() *ConstructorBoolTrue_997275B5 {
	return &ConstructorBoolTrue_997275B5{}
}

type ConstructorChannel_7AD15240 struct {
	FFlags1                     uint32
	FCreator2                   bool
	FLeft3                      bool
	FBroadcast4                 bool
	FVerified5                  bool
	FMegagroup6                 bool
	FRestricted7                bool
	FSignatures8                bool
	FMin9                       bool
	FScam10                     bool
	FHasLink11                  bool
	FHasGeo12                   bool
	FSlowmodeEnabled13          bool
	FCallActive14               bool
	FCallNotEmpty15             bool
	FFake16                     bool
	FGigagroup17                bool
	FNoforwards18               bool
	FJoinToSend19               bool
	FJoinRequest20              bool
	FForum21                    bool
	FFlags222                   uint32
	FStoriesHidden23            bool
	FStoriesHiddenMin24         bool
	FStoriesUnavailable25       bool
	FSignatureProfiles26        bool
	FAutotranslation27          bool
	FBroadcastMessagesAllowed28 bool
	FMonoforum29                bool
	FForumTabs30                bool
	FInNews31                   bool
	FForumSidebar32             bool
	FId33                       int64
	FAccessHash34               *int64
	FTitle35                    core.String
	FUsername36                 *core.String
	FPhoto37                    core.Value
	FDate38                     int32
	FRestrictionReason39        *[]core.Value
	FAdminRights40              core.Value
	FBannedRights41             core.Value
	FDefaultBannedRights42      core.Value
	FParticipantsCount43        *int32
	FUsernames44                *[]core.Value
	FStoriesMaxId45             core.Value
	FColor46                    core.Value
	FProfileColor47             core.Value
	FEmojiStatus48              core.Value
	FLevel49                    *int32
	FSubscriptionUntilDate50    *int32
	FBotVerificationIcon51      *int64
	FSendPaidMessagesStars52    *int64
	FLinkedMonoforumId53        *int64
	FLinkedCommunityId54        *int64
	FPinnedMsgId55              *int32
}

func (*ConstructorChannel_7AD15240) TLID() uint32   { return 0x7ad15240 }
func (*ConstructorChannel_7AD15240) TLName() string { return "channel" }
func (*ConstructorChannel_7AD15240) isBoxedChat()   {}
func NewConstructorChannel_7AD15240() *ConstructorChannel_7AD15240 {
	return &ConstructorChannel_7AD15240{}
}

type ConstructorChannelForbidden_17D493D5 struct {
	FFlags1      uint32
	FBroadcast2  bool
	FMegagroup3  bool
	FMonoforum4  bool
	FId5         int64
	FAccessHash6 int64
	FTitle7      core.String
	FUntilDate8  *int32
}

func (*ConstructorChannelForbidden_17D493D5) TLID() uint32   { return 0x17d493d5 }
func (*ConstructorChannelForbidden_17D493D5) TLName() string { return "channelForbidden" }
func (*ConstructorChannelForbidden_17D493D5) isBoxedChat()   {}
func NewConstructorChannelForbidden_17D493D5() *ConstructorChannelForbidden_17D493D5 {
	return &ConstructorChannelForbidden_17D493D5{}
}

type ConstructorChannelFull_C4C4DD40 struct {
	FFlags1                   uint32
	FCanViewParticipants2     bool
	FCanSetUsername3          bool
	FCanSetStickers4          bool
	FHiddenPrehistory5        bool
	FCanSetLocation6          bool
	FHasScheduled7            bool
	FCanViewStats8            bool
	FBlocked9                 bool
	FFlags210                 uint32
	FCanDeleteChannel11       bool
	FAntispam12               bool
	FParticipantsHidden13     bool
	FTranslationsDisabled14   bool
	FStoriesPinnedAvailable15 bool
	FViewForumAsMessages16    bool
	FRestrictedSponsored17    bool
	FCanViewRevenue18         bool
	FPaidMediaAllowed19       bool
	FCanViewStarsRevenue20    bool
	FPaidReactionsAvailable21 bool
	FStargiftsAvailable22     bool
	FPaidMessagesAvailable23  bool
	FHasWelcomeMessages24     bool
	FId25                     int64
	FAbout26                  core.String
	FParticipantsCount27      *int32
	FAdminsCount28            *int32
	FKickedCount29            *int32
	FBannedCount30            *int32
	FOnlineCount31            *int32
	FReadInboxMaxId32         int32
	FReadOutboxMaxId33        int32
	FUnreadCount34            int32
	FChatPhoto35              core.Value
	FNotifySettings36         core.Value
	FExportedInvite37         core.Value
	FBotInfo38                []core.Value
	FMigratedFromChatId39     *int64
	FMigratedFromMaxId40      *int32
	FPinnedMsgId41            *int32
	FStickerset42             core.Value
	FAvailableMinId43         *int32
	FFolderId44               *int32
	FLinkedChatId45           *int64
	FLocation46               core.Value
	FSlowmodeSeconds47        *int32
	FSlowmodeNextSendDate48   *int32
	FStatsDc49                *int32
	FPts50                    int32
	FCall51                   core.Value
	FTtlPeriod52              *int32
	FPendingSuggestions53     *[]core.String
	FGroupcallDefaultJoinAs54 core.Value
	FThemeEmoticon55          *core.String
	FRequestsPending56        *int32
	FRecentRequesters57       *[]int64
	FDefaultSendAs58          core.Value
	FAvailableReactions59     core.Value
	FReactionsLimit60         *int32
	FStories61                core.Value
	FWallpaper62              core.Value
	FBoostsApplied63          *int32
	FBoostsUnrestrict64       *int32
	FEmojiset65               core.Value
	FBotVerification66        core.Value
	FStargiftsCount67         *int32
	FSendPaidMessagesStars68  *int64
	FMainTab69                core.Value
	FGuardBotId70             *int64
	FShareTheme71             core.Value
}

func (*ConstructorChannelFull_C4C4DD40) TLID() uint32     { return 0xc4c4dd40 }
func (*ConstructorChannelFull_C4C4DD40) TLName() string   { return "channelFull" }
func (*ConstructorChannelFull_C4C4DD40) isBoxedChatFull() {}
func NewConstructorChannelFull_C4C4DD40() *ConstructorChannelFull_C4C4DD40 {
	return &ConstructorChannelFull_C4C4DD40{}
}

type ConstructorChat_41CBF256 struct {
	FFlags1                uint32
	FCreator2              bool
	FLeft3                 bool
	FDeactivated4          bool
	FCallActive5           bool
	FCallNotEmpty6         bool
	FNoforwards7           bool
	FId8                   int64
	FTitle9                core.String
	FPhoto10               core.Value
	FParticipantsCount11   int32
	FDate12                int32
	FVersion13             int32
	FMigratedTo14          core.Value
	FAdminRights15         core.Value
	FDefaultBannedRights16 core.Value
}

func (*ConstructorChat_41CBF256) TLID() uint32               { return 0x41cbf256 }
func (*ConstructorChat_41CBF256) TLName() string             { return "chat" }
func (*ConstructorChat_41CBF256) isBoxedChat()               {}
func NewConstructorChat_41CBF256() *ConstructorChat_41CBF256 { return &ConstructorChat_41CBF256{} }

type ConstructorChatEmpty_29562865 struct {
	FId1 int64
}

func (*ConstructorChatEmpty_29562865) TLID() uint32   { return 0x29562865 }
func (*ConstructorChatEmpty_29562865) TLName() string { return "chatEmpty" }
func (*ConstructorChatEmpty_29562865) isBoxedChat()   {}
func NewConstructorChatEmpty_29562865() *ConstructorChatEmpty_29562865 {
	return &ConstructorChatEmpty_29562865{}
}

type ConstructorChatForbidden_6592A1A7 struct {
	FId1    int64
	FTitle2 core.String
}

func (*ConstructorChatForbidden_6592A1A7) TLID() uint32   { return 0x6592a1a7 }
func (*ConstructorChatForbidden_6592A1A7) TLName() string { return "chatForbidden" }
func (*ConstructorChatForbidden_6592A1A7) isBoxedChat()   {}
func NewConstructorChatForbidden_6592A1A7() *ConstructorChatForbidden_6592A1A7 {
	return &ConstructorChatForbidden_6592A1A7{}
}

type ConstructorChatFull_2633421B struct {
	FFlags1                   uint32
	FCanSetUsername2          bool
	FHasScheduled3            bool
	FTranslationsDisabled4    bool
	FHasWelcomeMessages5      bool
	FId6                      int64
	FAbout7                   core.String
	FParticipants8            core.Value
	FChatPhoto9               core.Value
	FNotifySettings10         core.Value
	FExportedInvite11         core.Value
	FBotInfo12                *[]core.Value
	FPinnedMsgId13            *int32
	FFolderId14               *int32
	FCall15                   core.Value
	FTtlPeriod16              *int32
	FGroupcallDefaultJoinAs17 core.Value
	FThemeEmoticon18          *core.String
	FRequestsPending19        *int32
	FRecentRequesters20       *[]int64
	FAvailableReactions21     core.Value
	FReactionsLimit22         *int32
}

func (*ConstructorChatFull_2633421B) TLID() uint32     { return 0x2633421b }
func (*ConstructorChatFull_2633421B) TLName() string   { return "chatFull" }
func (*ConstructorChatFull_2633421B) isBoxedChatFull() {}
func NewConstructorChatFull_2633421B() *ConstructorChatFull_2633421B {
	return &ConstructorChatFull_2633421B{}
}

type ConstructorChatParticipant_38E79FDE struct {
	FFlags1     uint32
	FUserId2    int64
	FInviterId3 int64
	FDate4      int32
	FRank5      *core.String
}

func (*ConstructorChatParticipant_38E79FDE) TLID() uint32            { return 0x38e79fde }
func (*ConstructorChatParticipant_38E79FDE) TLName() string          { return "chatParticipant" }
func (*ConstructorChatParticipant_38E79FDE) isBoxedChatParticipant() {}
func NewConstructorChatParticipant_38E79FDE() *ConstructorChatParticipant_38E79FDE {
	return &ConstructorChatParticipant_38E79FDE{}
}

type ConstructorChatParticipantAdmin_0360D5D2 struct {
	FFlags1     uint32
	FUserId2    int64
	FInviterId3 int64
	FDate4      int32
	FRank5      *core.String
}

func (*ConstructorChatParticipantAdmin_0360D5D2) TLID() uint32            { return 0x0360d5d2 }
func (*ConstructorChatParticipantAdmin_0360D5D2) TLName() string          { return "chatParticipantAdmin" }
func (*ConstructorChatParticipantAdmin_0360D5D2) isBoxedChatParticipant() {}
func NewConstructorChatParticipantAdmin_0360D5D2() *ConstructorChatParticipantAdmin_0360D5D2 {
	return &ConstructorChatParticipantAdmin_0360D5D2{}
}

type ConstructorChatParticipantCreator_E1F867B8 struct {
	FFlags1  uint32
	FUserId2 int64
	FRank3   *core.String
}

func (*ConstructorChatParticipantCreator_E1F867B8) TLID() uint32            { return 0xe1f867b8 }
func (*ConstructorChatParticipantCreator_E1F867B8) TLName() string          { return "chatParticipantCreator" }
func (*ConstructorChatParticipantCreator_E1F867B8) isBoxedChatParticipant() {}
func NewConstructorChatParticipantCreator_E1F867B8() *ConstructorChatParticipantCreator_E1F867B8 {
	return &ConstructorChatParticipantCreator_E1F867B8{}
}

type ConstructorChatParticipants_3CBC93F8 struct {
	FChatId1       int64
	FParticipants2 []core.Value
	FVersion3      int32
}

func (*ConstructorChatParticipants_3CBC93F8) TLID() uint32             { return 0x3cbc93f8 }
func (*ConstructorChatParticipants_3CBC93F8) TLName() string           { return "chatParticipants" }
func (*ConstructorChatParticipants_3CBC93F8) isBoxedChatParticipants() {}
func NewConstructorChatParticipants_3CBC93F8() *ConstructorChatParticipants_3CBC93F8 {
	return &ConstructorChatParticipants_3CBC93F8{}
}

type ConstructorChatParticipantsForbidden_8763D3E1 struct {
	FFlags1           uint32
	FChatId2          int64
	FSelfParticipant3 core.Value
}

func (*ConstructorChatParticipantsForbidden_8763D3E1) TLID() uint32 { return 0x8763d3e1 }
func (*ConstructorChatParticipantsForbidden_8763D3E1) TLName() string {
	return "chatParticipantsForbidden"
}
func (*ConstructorChatParticipantsForbidden_8763D3E1) isBoxedChatParticipants() {}
func NewConstructorChatParticipantsForbidden_8763D3E1() *ConstructorChatParticipantsForbidden_8763D3E1 {
	return &ConstructorChatParticipantsForbidden_8763D3E1{}
}

type ConstructorChatPhoto_1C6E1C11 struct {
	FFlags1         uint32
	FHasVideo2      bool
	FPhotoId3       int64
	FStrippedThumb4 *core.Bytes
	FDcId5          int32
}

func (*ConstructorChatPhoto_1C6E1C11) TLID() uint32      { return 0x1c6e1c11 }
func (*ConstructorChatPhoto_1C6E1C11) TLName() string    { return "chatPhoto" }
func (*ConstructorChatPhoto_1C6E1C11) isBoxedChatPhoto() {}
func NewConstructorChatPhoto_1C6E1C11() *ConstructorChatPhoto_1C6E1C11 {
	return &ConstructorChatPhoto_1C6E1C11{}
}

type ConstructorChatPhotoEmpty_37C1011C struct {
}

func (*ConstructorChatPhotoEmpty_37C1011C) TLID() uint32      { return 0x37c1011c }
func (*ConstructorChatPhotoEmpty_37C1011C) TLName() string    { return "chatPhotoEmpty" }
func (*ConstructorChatPhotoEmpty_37C1011C) isBoxedChatPhoto() {}
func NewConstructorChatPhotoEmpty_37C1011C() *ConstructorChatPhotoEmpty_37C1011C {
	return &ConstructorChatPhotoEmpty_37C1011C{}
}

type ConstructorCommunity_65EFE954 struct {
	FFlags1                uint32
	FCreator2              bool
	FLeft3                 bool
	FMin4                  bool
	FFlags25               uint32
	FCollapsedInDialogs6   bool
	FId7                   int64
	FAccessHash8           *int64
	FTitle9                core.String
	FPhoto10               core.Value
	FDate11                int32
	FAdminRights12         core.Value
	FDefaultBannedRights13 core.Value
}

func (*ConstructorCommunity_65EFE954) TLID() uint32   { return 0x65efe954 }
func (*ConstructorCommunity_65EFE954) TLName() string { return "community" }
func (*ConstructorCommunity_65EFE954) isBoxedChat()   {}
func NewConstructorCommunity_65EFE954() *ConstructorCommunity_65EFE954 {
	return &ConstructorCommunity_65EFE954{}
}

type ConstructorCommunityForbidden_FD3CDAB8 struct {
	FFlags1      uint32
	FId2         int64
	FAccessHash3 *int64
	FTitle4      core.String
}

func (*ConstructorCommunityForbidden_FD3CDAB8) TLID() uint32   { return 0xfd3cdab8 }
func (*ConstructorCommunityForbidden_FD3CDAB8) TLName() string { return "communityForbidden" }
func (*ConstructorCommunityForbidden_FD3CDAB8) isBoxedChat()   {}
func NewConstructorCommunityForbidden_FD3CDAB8() *ConstructorCommunityForbidden_FD3CDAB8 {
	return &ConstructorCommunityForbidden_FD3CDAB8{}
}

type ConstructorCommunityFull_CBB7A507 struct {
	FFlags1                   uint32
	FId2                      int64
	FAbout3                   core.String
	FChatPhoto4               core.Value
	FLinkedPeers5             []core.Value
	FAdminsCount6             *int32
	FKickedCount7             *int32
	FPeerLinkRequestsPending8 *int32
}

func (*ConstructorCommunityFull_CBB7A507) TLID() uint32     { return 0xcbb7a507 }
func (*ConstructorCommunityFull_CBB7A507) TLName() string   { return "communityFull" }
func (*ConstructorCommunityFull_CBB7A507) isBoxedChatFull() {}
func NewConstructorCommunityFull_CBB7A507() *ConstructorCommunityFull_CBB7A507 {
	return &ConstructorCommunityFull_CBB7A507{}
}

type ConstructorError_C4B9F9BB struct {
	FCode1 int32
	FText2 core.String
}

func (*ConstructorError_C4B9F9BB) TLID() uint32                { return 0xc4b9f9bb }
func (*ConstructorError_C4B9F9BB) TLName() string              { return "error" }
func (*ConstructorError_C4B9F9BB) isBoxedError()               {}
func NewConstructorError_C4B9F9BB() *ConstructorError_C4B9F9BB { return &ConstructorError_C4B9F9BB{} }

type ConstructorInputChatPhoto_8953AD37 struct {
	FId1 core.Value
}

func (*ConstructorInputChatPhoto_8953AD37) TLID() uint32           { return 0x8953ad37 }
func (*ConstructorInputChatPhoto_8953AD37) TLName() string         { return "inputChatPhoto" }
func (*ConstructorInputChatPhoto_8953AD37) isBoxedInputChatPhoto() {}
func NewConstructorInputChatPhoto_8953AD37() *ConstructorInputChatPhoto_8953AD37 {
	return &ConstructorInputChatPhoto_8953AD37{}
}

type ConstructorInputChatPhotoEmpty_1CA48F57 struct {
}

func (*ConstructorInputChatPhotoEmpty_1CA48F57) TLID() uint32           { return 0x1ca48f57 }
func (*ConstructorInputChatPhotoEmpty_1CA48F57) TLName() string         { return "inputChatPhotoEmpty" }
func (*ConstructorInputChatPhotoEmpty_1CA48F57) isBoxedInputChatPhoto() {}
func NewConstructorInputChatPhotoEmpty_1CA48F57() *ConstructorInputChatPhotoEmpty_1CA48F57 {
	return &ConstructorInputChatPhotoEmpty_1CA48F57{}
}

type ConstructorInputChatUploadedPhoto_BDCDAEC0 struct {
	FFlags1            uint32
	FFile2             core.Value
	FVideo3            core.Value
	FVideoStartTs4     *float64
	FVideoEmojiMarkup5 core.Value
}

func (*ConstructorInputChatUploadedPhoto_BDCDAEC0) TLID() uint32           { return 0xbdcdaec0 }
func (*ConstructorInputChatUploadedPhoto_BDCDAEC0) TLName() string         { return "inputChatUploadedPhoto" }
func (*ConstructorInputChatUploadedPhoto_BDCDAEC0) isBoxedInputChatPhoto() {}
func NewConstructorInputChatUploadedPhoto_BDCDAEC0() *ConstructorInputChatUploadedPhoto_BDCDAEC0 {
	return &ConstructorInputChatUploadedPhoto_BDCDAEC0{}
}

type ConstructorInputDocumentFileLocation_BAD07584 struct {
	FId1            int64
	FAccessHash2    int64
	FFileReference3 core.Bytes
	FThumbSize4     core.String
}

func (*ConstructorInputDocumentFileLocation_BAD07584) TLID() uint32 { return 0xbad07584 }
func (*ConstructorInputDocumentFileLocation_BAD07584) TLName() string {
	return "inputDocumentFileLocation"
}
func (*ConstructorInputDocumentFileLocation_BAD07584) isBoxedInputFileLocation() {}
func NewConstructorInputDocumentFileLocation_BAD07584() *ConstructorInputDocumentFileLocation_BAD07584 {
	return &ConstructorInputDocumentFileLocation_BAD07584{}
}

type ConstructorInputEncryptedFileLocation_F5235D55 struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputEncryptedFileLocation_F5235D55) TLID() uint32 { return 0xf5235d55 }
func (*ConstructorInputEncryptedFileLocation_F5235D55) TLName() string {
	return "inputEncryptedFileLocation"
}
func (*ConstructorInputEncryptedFileLocation_F5235D55) isBoxedInputFileLocation() {}
func NewConstructorInputEncryptedFileLocation_F5235D55() *ConstructorInputEncryptedFileLocation_F5235D55 {
	return &ConstructorInputEncryptedFileLocation_F5235D55{}
}

type ConstructorInputFile_F52FF27F struct {
	FId1          int64
	FParts2       int32
	FName3        core.String
	FMd5Checksum4 core.String
}

func (*ConstructorInputFile_F52FF27F) TLID() uint32      { return 0xf52ff27f }
func (*ConstructorInputFile_F52FF27F) TLName() string    { return "inputFile" }
func (*ConstructorInputFile_F52FF27F) isBoxedInputFile() {}
func NewConstructorInputFile_F52FF27F() *ConstructorInputFile_F52FF27F {
	return &ConstructorInputFile_F52FF27F{}
}

type ConstructorInputFileBig_FA4F0BB5 struct {
	FId1    int64
	FParts2 int32
	FName3  core.String
}

func (*ConstructorInputFileBig_FA4F0BB5) TLID() uint32      { return 0xfa4f0bb5 }
func (*ConstructorInputFileBig_FA4F0BB5) TLName() string    { return "inputFileBig" }
func (*ConstructorInputFileBig_FA4F0BB5) isBoxedInputFile() {}
func NewConstructorInputFileBig_FA4F0BB5() *ConstructorInputFileBig_FA4F0BB5 {
	return &ConstructorInputFileBig_FA4F0BB5{}
}

type ConstructorInputFileLocation_DFDAABE1 struct {
	FVolumeId1      int64
	FLocalId2       int32
	FSecret3        int64
	FFileReference4 core.Bytes
}

func (*ConstructorInputFileLocation_DFDAABE1) TLID() uint32              { return 0xdfdaabe1 }
func (*ConstructorInputFileLocation_DFDAABE1) TLName() string            { return "inputFileLocation" }
func (*ConstructorInputFileLocation_DFDAABE1) isBoxedInputFileLocation() {}
func NewConstructorInputFileLocation_DFDAABE1() *ConstructorInputFileLocation_DFDAABE1 {
	return &ConstructorInputFileLocation_DFDAABE1{}
}

type ConstructorInputFileStoryDocument_62DC8B48 struct {
	FId1 core.Value
}

func (*ConstructorInputFileStoryDocument_62DC8B48) TLID() uint32      { return 0x62dc8b48 }
func (*ConstructorInputFileStoryDocument_62DC8B48) TLName() string    { return "inputFileStoryDocument" }
func (*ConstructorInputFileStoryDocument_62DC8B48) isBoxedInputFile() {}
func NewConstructorInputFileStoryDocument_62DC8B48() *ConstructorInputFileStoryDocument_62DC8B48 {
	return &ConstructorInputFileStoryDocument_62DC8B48{}
}

type ConstructorInputGeoPoint_48222FAF struct {
	FFlags1          uint32
	FLat2            float64
	FLong3           float64
	FAccuracyRadius4 *int32
}

func (*ConstructorInputGeoPoint_48222FAF) TLID() uint32          { return 0x48222faf }
func (*ConstructorInputGeoPoint_48222FAF) TLName() string        { return "inputGeoPoint" }
func (*ConstructorInputGeoPoint_48222FAF) isBoxedInputGeoPoint() {}
func NewConstructorInputGeoPoint_48222FAF() *ConstructorInputGeoPoint_48222FAF {
	return &ConstructorInputGeoPoint_48222FAF{}
}

type ConstructorInputGeoPointEmpty_E4C123D6 struct {
}

func (*ConstructorInputGeoPointEmpty_E4C123D6) TLID() uint32          { return 0xe4c123d6 }
func (*ConstructorInputGeoPointEmpty_E4C123D6) TLName() string        { return "inputGeoPointEmpty" }
func (*ConstructorInputGeoPointEmpty_E4C123D6) isBoxedInputGeoPoint() {}
func NewConstructorInputGeoPointEmpty_E4C123D6() *ConstructorInputGeoPointEmpty_E4C123D6 {
	return &ConstructorInputGeoPointEmpty_E4C123D6{}
}

type ConstructorInputGroupCallStream_0598A92A struct {
	FFlags1        uint32
	FCall2         core.Value
	FTimeMs3       int64
	FScale4        int32
	FVideoChannel5 *int32
	FVideoQuality6 *int32
}

func (*ConstructorInputGroupCallStream_0598A92A) TLID() uint32              { return 0x0598a92a }
func (*ConstructorInputGroupCallStream_0598A92A) TLName() string            { return "inputGroupCallStream" }
func (*ConstructorInputGroupCallStream_0598A92A) isBoxedInputFileLocation() {}
func NewConstructorInputGroupCallStream_0598A92A() *ConstructorInputGroupCallStream_0598A92A {
	return &ConstructorInputGroupCallStream_0598A92A{}
}

type ConstructorInputMediaContact_F8AB7DFB struct {
	FPhoneNumber1 core.String
	FFirstName2   core.String
	FLastName3    core.String
	FVcard4       core.String
}

func (*ConstructorInputMediaContact_F8AB7DFB) TLID() uint32       { return 0xf8ab7dfb }
func (*ConstructorInputMediaContact_F8AB7DFB) TLName() string     { return "inputMediaContact" }
func (*ConstructorInputMediaContact_F8AB7DFB) isBoxedInputMedia() {}
func NewConstructorInputMediaContact_F8AB7DFB() *ConstructorInputMediaContact_F8AB7DFB {
	return &ConstructorInputMediaContact_F8AB7DFB{}
}

type ConstructorInputMediaDice_E66FBF7B struct {
	FEmoticon1 core.String
}

func (*ConstructorInputMediaDice_E66FBF7B) TLID() uint32       { return 0xe66fbf7b }
func (*ConstructorInputMediaDice_E66FBF7B) TLName() string     { return "inputMediaDice" }
func (*ConstructorInputMediaDice_E66FBF7B) isBoxedInputMedia() {}
func NewConstructorInputMediaDice_E66FBF7B() *ConstructorInputMediaDice_E66FBF7B {
	return &ConstructorInputMediaDice_E66FBF7B{}
}

type ConstructorInputMediaDocument_A8763AB5 struct {
	FFlags1          uint32
	FSpoiler2        bool
	FId3             core.Value
	FVideoCover4     core.Value
	FVideoTimestamp5 *int32
	FTtlSeconds6     *int32
	FQuery7          *core.String
}

func (*ConstructorInputMediaDocument_A8763AB5) TLID() uint32       { return 0xa8763ab5 }
func (*ConstructorInputMediaDocument_A8763AB5) TLName() string     { return "inputMediaDocument" }
func (*ConstructorInputMediaDocument_A8763AB5) isBoxedInputMedia() {}
func NewConstructorInputMediaDocument_A8763AB5() *ConstructorInputMediaDocument_A8763AB5 {
	return &ConstructorInputMediaDocument_A8763AB5{}
}

type ConstructorInputMediaDocumentExternal_779600F9 struct {
	FFlags1          uint32
	FSpoiler2        bool
	FUrl3            core.String
	FTtlSeconds4     *int32
	FVideoCover5     core.Value
	FVideoTimestamp6 *int32
}

func (*ConstructorInputMediaDocumentExternal_779600F9) TLID() uint32 { return 0x779600f9 }
func (*ConstructorInputMediaDocumentExternal_779600F9) TLName() string {
	return "inputMediaDocumentExternal"
}
func (*ConstructorInputMediaDocumentExternal_779600F9) isBoxedInputMedia() {}
func NewConstructorInputMediaDocumentExternal_779600F9() *ConstructorInputMediaDocumentExternal_779600F9 {
	return &ConstructorInputMediaDocumentExternal_779600F9{}
}

type ConstructorInputMediaEmpty_9664F57F struct {
}

func (*ConstructorInputMediaEmpty_9664F57F) TLID() uint32       { return 0x9664f57f }
func (*ConstructorInputMediaEmpty_9664F57F) TLName() string     { return "inputMediaEmpty" }
func (*ConstructorInputMediaEmpty_9664F57F) isBoxedInputMedia() {}
func NewConstructorInputMediaEmpty_9664F57F() *ConstructorInputMediaEmpty_9664F57F {
	return &ConstructorInputMediaEmpty_9664F57F{}
}

type ConstructorInputMediaGame_D33F43F3 struct {
	FId1 core.Value
}

func (*ConstructorInputMediaGame_D33F43F3) TLID() uint32       { return 0xd33f43f3 }
func (*ConstructorInputMediaGame_D33F43F3) TLName() string     { return "inputMediaGame" }
func (*ConstructorInputMediaGame_D33F43F3) isBoxedInputMedia() {}
func NewConstructorInputMediaGame_D33F43F3() *ConstructorInputMediaGame_D33F43F3 {
	return &ConstructorInputMediaGame_D33F43F3{}
}

type ConstructorInputMediaGeoLive_971FA843 struct {
	FFlags1                       uint32
	FStopped2                     bool
	FGeoPoint3                    core.Value
	FHeading4                     *int32
	FPeriod5                      *int32
	FProximityNotificationRadius6 *int32
}

func (*ConstructorInputMediaGeoLive_971FA843) TLID() uint32       { return 0x971fa843 }
func (*ConstructorInputMediaGeoLive_971FA843) TLName() string     { return "inputMediaGeoLive" }
func (*ConstructorInputMediaGeoLive_971FA843) isBoxedInputMedia() {}
func NewConstructorInputMediaGeoLive_971FA843() *ConstructorInputMediaGeoLive_971FA843 {
	return &ConstructorInputMediaGeoLive_971FA843{}
}

type ConstructorInputMediaGeoPoint_F9C44144 struct {
	FGeoPoint1 core.Value
}

func (*ConstructorInputMediaGeoPoint_F9C44144) TLID() uint32       { return 0xf9c44144 }
func (*ConstructorInputMediaGeoPoint_F9C44144) TLName() string     { return "inputMediaGeoPoint" }
func (*ConstructorInputMediaGeoPoint_F9C44144) isBoxedInputMedia() {}
func NewConstructorInputMediaGeoPoint_F9C44144() *ConstructorInputMediaGeoPoint_F9C44144 {
	return &ConstructorInputMediaGeoPoint_F9C44144{}
}

type ConstructorInputMediaInvoice_405FEF0D struct {
	FFlags1          uint32
	FTitle2          core.String
	FDescription3    core.String
	FPhoto4          core.Value
	FInvoice5        core.Value
	FPayload6        core.Bytes
	FProvider7       *core.String
	FProviderData8   core.Value
	FStartParam9     *core.String
	FExtendedMedia10 core.Value
}

func (*ConstructorInputMediaInvoice_405FEF0D) TLID() uint32       { return 0x405fef0d }
func (*ConstructorInputMediaInvoice_405FEF0D) TLName() string     { return "inputMediaInvoice" }
func (*ConstructorInputMediaInvoice_405FEF0D) isBoxedInputMedia() {}
func NewConstructorInputMediaInvoice_405FEF0D() *ConstructorInputMediaInvoice_405FEF0D {
	return &ConstructorInputMediaInvoice_405FEF0D{}
}

type ConstructorInputMediaPaidMedia_C4103386 struct {
	FFlags1         uint32
	FStarsAmount2   int64
	FExtendedMedia3 []core.Value
	FPayload4       *core.String
}

func (*ConstructorInputMediaPaidMedia_C4103386) TLID() uint32       { return 0xc4103386 }
func (*ConstructorInputMediaPaidMedia_C4103386) TLName() string     { return "inputMediaPaidMedia" }
func (*ConstructorInputMediaPaidMedia_C4103386) isBoxedInputMedia() {}
func NewConstructorInputMediaPaidMedia_C4103386() *ConstructorInputMediaPaidMedia_C4103386 {
	return &ConstructorInputMediaPaidMedia_C4103386{}
}

type ConstructorInputMediaPhoto_E3AF4434 struct {
	FFlags1      uint32
	FSpoiler2    bool
	FLivePhoto3  bool
	FId4         core.Value
	FTtlSeconds5 *int32
	FVideo6      core.Value
}

func (*ConstructorInputMediaPhoto_E3AF4434) TLID() uint32       { return 0xe3af4434 }
func (*ConstructorInputMediaPhoto_E3AF4434) TLName() string     { return "inputMediaPhoto" }
func (*ConstructorInputMediaPhoto_E3AF4434) isBoxedInputMedia() {}
func NewConstructorInputMediaPhoto_E3AF4434() *ConstructorInputMediaPhoto_E3AF4434 {
	return &ConstructorInputMediaPhoto_E3AF4434{}
}

type ConstructorInputMediaPhotoExternal_E5BBFE1A struct {
	FFlags1      uint32
	FSpoiler2    bool
	FUrl3        core.String
	FTtlSeconds4 *int32
}

func (*ConstructorInputMediaPhotoExternal_E5BBFE1A) TLID() uint32       { return 0xe5bbfe1a }
func (*ConstructorInputMediaPhotoExternal_E5BBFE1A) TLName() string     { return "inputMediaPhotoExternal" }
func (*ConstructorInputMediaPhotoExternal_E5BBFE1A) isBoxedInputMedia() {}
func NewConstructorInputMediaPhotoExternal_E5BBFE1A() *ConstructorInputMediaPhotoExternal_E5BBFE1A {
	return &ConstructorInputMediaPhotoExternal_E5BBFE1A{}
}

type ConstructorInputMediaPoll_883A4108 struct {
	FFlags1            uint32
	FPoll2             core.Value
	FCorrectAnswers3   *[]int32
	FAttachedMedia4    core.Value
	FSolution5         *core.String
	FSolutionEntities6 *[]core.Value
	FSolutionMedia7    core.Value
}

func (*ConstructorInputMediaPoll_883A4108) TLID() uint32       { return 0x883a4108 }
func (*ConstructorInputMediaPoll_883A4108) TLName() string     { return "inputMediaPoll" }
func (*ConstructorInputMediaPoll_883A4108) isBoxedInputMedia() {}
func NewConstructorInputMediaPoll_883A4108() *ConstructorInputMediaPoll_883A4108 {
	return &ConstructorInputMediaPoll_883A4108{}
}

type ConstructorInputMediaStakeDice_F3A9244A struct {
	FGameHash1   core.String
	FTonAmount2  int64
	FClientSeed3 core.Bytes
}

func (*ConstructorInputMediaStakeDice_F3A9244A) TLID() uint32       { return 0xf3a9244a }
func (*ConstructorInputMediaStakeDice_F3A9244A) TLName() string     { return "inputMediaStakeDice" }
func (*ConstructorInputMediaStakeDice_F3A9244A) isBoxedInputMedia() {}
func NewConstructorInputMediaStakeDice_F3A9244A() *ConstructorInputMediaStakeDice_F3A9244A {
	return &ConstructorInputMediaStakeDice_F3A9244A{}
}

type ConstructorInputMediaStory_89FDD778 struct {
	FPeer1 core.Value
	FId2   int32
}

func (*ConstructorInputMediaStory_89FDD778) TLID() uint32       { return 0x89fdd778 }
func (*ConstructorInputMediaStory_89FDD778) TLName() string     { return "inputMediaStory" }
func (*ConstructorInputMediaStory_89FDD778) isBoxedInputMedia() {}
func NewConstructorInputMediaStory_89FDD778() *ConstructorInputMediaStory_89FDD778 {
	return &ConstructorInputMediaStory_89FDD778{}
}

type ConstructorInputMediaTodo_9FC55FDE struct {
	FTodo1 core.Value
}

func (*ConstructorInputMediaTodo_9FC55FDE) TLID() uint32       { return 0x9fc55fde }
func (*ConstructorInputMediaTodo_9FC55FDE) TLName() string     { return "inputMediaTodo" }
func (*ConstructorInputMediaTodo_9FC55FDE) isBoxedInputMedia() {}
func NewConstructorInputMediaTodo_9FC55FDE() *ConstructorInputMediaTodo_9FC55FDE {
	return &ConstructorInputMediaTodo_9FC55FDE{}
}

type ConstructorInputMediaUploadedDocument_037C9330 struct {
	FFlags1           uint32
	FNosoundVideo2    bool
	FForceFile3       bool
	FSpoiler4         bool
	FFile5            core.Value
	FThumb6           core.Value
	FMimeType7        core.String
	FAttributes8      []core.Value
	FStickers9        *[]core.Value
	FVideoCover10     core.Value
	FVideoTimestamp11 *int32
	FTtlSeconds12     *int32
}

func (*ConstructorInputMediaUploadedDocument_037C9330) TLID() uint32 { return 0x037c9330 }
func (*ConstructorInputMediaUploadedDocument_037C9330) TLName() string {
	return "inputMediaUploadedDocument"
}
func (*ConstructorInputMediaUploadedDocument_037C9330) isBoxedInputMedia() {}
func NewConstructorInputMediaUploadedDocument_037C9330() *ConstructorInputMediaUploadedDocument_037C9330 {
	return &ConstructorInputMediaUploadedDocument_037C9330{}
}

type ConstructorInputMediaUploadedPhoto_7D8375DA struct {
	FFlags1      uint32
	FSpoiler2    bool
	FLivePhoto3  bool
	FFile4       core.Value
	FStickers5   *[]core.Value
	FTtlSeconds6 *int32
	FVideo7      core.Value
}

func (*ConstructorInputMediaUploadedPhoto_7D8375DA) TLID() uint32       { return 0x7d8375da }
func (*ConstructorInputMediaUploadedPhoto_7D8375DA) TLName() string     { return "inputMediaUploadedPhoto" }
func (*ConstructorInputMediaUploadedPhoto_7D8375DA) isBoxedInputMedia() {}
func NewConstructorInputMediaUploadedPhoto_7D8375DA() *ConstructorInputMediaUploadedPhoto_7D8375DA {
	return &ConstructorInputMediaUploadedPhoto_7D8375DA{}
}

type ConstructorInputMediaVenue_C13D1C11 struct {
	FGeoPoint1  core.Value
	FTitle2     core.String
	FAddress3   core.String
	FProvider4  core.String
	FVenueId5   core.String
	FVenueType6 core.String
}

func (*ConstructorInputMediaVenue_C13D1C11) TLID() uint32       { return 0xc13d1c11 }
func (*ConstructorInputMediaVenue_C13D1C11) TLName() string     { return "inputMediaVenue" }
func (*ConstructorInputMediaVenue_C13D1C11) isBoxedInputMedia() {}
func NewConstructorInputMediaVenue_C13D1C11() *ConstructorInputMediaVenue_C13D1C11 {
	return &ConstructorInputMediaVenue_C13D1C11{}
}

type ConstructorInputMediaWebPage_C21B8849 struct {
	FFlags1           uint32
	FForceLargeMedia2 bool
	FForceSmallMedia3 bool
	FOptional4        bool
	FUrl5             core.String
}

func (*ConstructorInputMediaWebPage_C21B8849) TLID() uint32       { return 0xc21b8849 }
func (*ConstructorInputMediaWebPage_C21B8849) TLName() string     { return "inputMediaWebPage" }
func (*ConstructorInputMediaWebPage_C21B8849) isBoxedInputMedia() {}
func NewConstructorInputMediaWebPage_C21B8849() *ConstructorInputMediaWebPage_C21B8849 {
	return &ConstructorInputMediaWebPage_C21B8849{}
}

type ConstructorInputMediaWidget_44F6C04E struct {
	FFlags1        uint32
	FAllowQueries2 bool
	FSharedWidget3 bool
	FWidth4        int32
	FHeight5       int32
	FHtml6         core.String
	FPublicData7   *core.String
	FChatData8     *core.String
}

func (*ConstructorInputMediaWidget_44F6C04E) TLID() uint32       { return 0x44f6c04e }
func (*ConstructorInputMediaWidget_44F6C04E) TLName() string     { return "inputMediaWidget" }
func (*ConstructorInputMediaWidget_44F6C04E) isBoxedInputMedia() {}
func NewConstructorInputMediaWidget_44F6C04E() *ConstructorInputMediaWidget_44F6C04E {
	return &ConstructorInputMediaWidget_44F6C04E{}
}

type ConstructorInputMediaWidgetId_7C855CB5 struct {
	FFlags1    uint32
	FWidgetId2 int64
	FChatData3 *core.String
}

func (*ConstructorInputMediaWidgetId_7C855CB5) TLID() uint32       { return 0x7c855cb5 }
func (*ConstructorInputMediaWidgetId_7C855CB5) TLName() string     { return "inputMediaWidgetId" }
func (*ConstructorInputMediaWidgetId_7C855CB5) isBoxedInputMedia() {}
func NewConstructorInputMediaWidgetId_7C855CB5() *ConstructorInputMediaWidgetId_7C855CB5 {
	return &ConstructorInputMediaWidgetId_7C855CB5{}
}

type ConstructorInputPeerChannel_27BCBBFC struct {
	FChannelId1  int64
	FAccessHash2 int64
}

func (*ConstructorInputPeerChannel_27BCBBFC) TLID() uint32      { return 0x27bcbbfc }
func (*ConstructorInputPeerChannel_27BCBBFC) TLName() string    { return "inputPeerChannel" }
func (*ConstructorInputPeerChannel_27BCBBFC) isBoxedInputPeer() {}
func NewConstructorInputPeerChannel_27BCBBFC() *ConstructorInputPeerChannel_27BCBBFC {
	return &ConstructorInputPeerChannel_27BCBBFC{}
}

type ConstructorInputPeerChannelFromMessage_BD2A0840 struct {
	FPeer1      core.Value
	FMsgId2     int32
	FChannelId3 int64
}

func (*ConstructorInputPeerChannelFromMessage_BD2A0840) TLID() uint32 { return 0xbd2a0840 }
func (*ConstructorInputPeerChannelFromMessage_BD2A0840) TLName() string {
	return "inputPeerChannelFromMessage"
}
func (*ConstructorInputPeerChannelFromMessage_BD2A0840) isBoxedInputPeer() {}
func NewConstructorInputPeerChannelFromMessage_BD2A0840() *ConstructorInputPeerChannelFromMessage_BD2A0840 {
	return &ConstructorInputPeerChannelFromMessage_BD2A0840{}
}

type ConstructorInputPeerChat_35A95CB9 struct {
	FChatId1 int64
}

func (*ConstructorInputPeerChat_35A95CB9) TLID() uint32      { return 0x35a95cb9 }
func (*ConstructorInputPeerChat_35A95CB9) TLName() string    { return "inputPeerChat" }
func (*ConstructorInputPeerChat_35A95CB9) isBoxedInputPeer() {}
func NewConstructorInputPeerChat_35A95CB9() *ConstructorInputPeerChat_35A95CB9 {
	return &ConstructorInputPeerChat_35A95CB9{}
}

type ConstructorInputPeerEmpty_7F3B18EA struct {
}

func (*ConstructorInputPeerEmpty_7F3B18EA) TLID() uint32      { return 0x7f3b18ea }
func (*ConstructorInputPeerEmpty_7F3B18EA) TLName() string    { return "inputPeerEmpty" }
func (*ConstructorInputPeerEmpty_7F3B18EA) isBoxedInputPeer() {}
func NewConstructorInputPeerEmpty_7F3B18EA() *ConstructorInputPeerEmpty_7F3B18EA {
	return &ConstructorInputPeerEmpty_7F3B18EA{}
}

type ConstructorInputPeerPhotoFileLocation_37257E99 struct {
	FFlags1   uint32
	FBig2     bool
	FPeer3    core.Value
	FPhotoId4 int64
}

func (*ConstructorInputPeerPhotoFileLocation_37257E99) TLID() uint32 { return 0x37257e99 }
func (*ConstructorInputPeerPhotoFileLocation_37257E99) TLName() string {
	return "inputPeerPhotoFileLocation"
}
func (*ConstructorInputPeerPhotoFileLocation_37257E99) isBoxedInputFileLocation() {}
func NewConstructorInputPeerPhotoFileLocation_37257E99() *ConstructorInputPeerPhotoFileLocation_37257E99 {
	return &ConstructorInputPeerPhotoFileLocation_37257E99{}
}

type ConstructorInputPeerPhotoFileLocationLegacy_27D69997 struct {
	FFlags1    uint32
	FBig2      bool
	FPeer3     core.Value
	FVolumeId4 int64
	FLocalId5  int32
}

func (*ConstructorInputPeerPhotoFileLocationLegacy_27D69997) TLID() uint32 { return 0x27d69997 }
func (*ConstructorInputPeerPhotoFileLocationLegacy_27D69997) TLName() string {
	return "inputPeerPhotoFileLocationLegacy"
}
func (*ConstructorInputPeerPhotoFileLocationLegacy_27D69997) isBoxedInputFileLocation() {}
func NewConstructorInputPeerPhotoFileLocationLegacy_27D69997() *ConstructorInputPeerPhotoFileLocationLegacy_27D69997 {
	return &ConstructorInputPeerPhotoFileLocationLegacy_27D69997{}
}

type ConstructorInputPeerSelf_7DA07EC9 struct {
}

func (*ConstructorInputPeerSelf_7DA07EC9) TLID() uint32      { return 0x7da07ec9 }
func (*ConstructorInputPeerSelf_7DA07EC9) TLName() string    { return "inputPeerSelf" }
func (*ConstructorInputPeerSelf_7DA07EC9) isBoxedInputPeer() {}
func NewConstructorInputPeerSelf_7DA07EC9() *ConstructorInputPeerSelf_7DA07EC9 {
	return &ConstructorInputPeerSelf_7DA07EC9{}
}

type ConstructorInputPeerUser_DDE8A54C struct {
	FUserId1     int64
	FAccessHash2 int64
}

func (*ConstructorInputPeerUser_DDE8A54C) TLID() uint32      { return 0xdde8a54c }
func (*ConstructorInputPeerUser_DDE8A54C) TLName() string    { return "inputPeerUser" }
func (*ConstructorInputPeerUser_DDE8A54C) isBoxedInputPeer() {}
func NewConstructorInputPeerUser_DDE8A54C() *ConstructorInputPeerUser_DDE8A54C {
	return &ConstructorInputPeerUser_DDE8A54C{}
}

type ConstructorInputPeerUserFromMessage_A87B0A1C struct {
	FPeer1   core.Value
	FMsgId2  int32
	FUserId3 int64
}

func (*ConstructorInputPeerUserFromMessage_A87B0A1C) TLID() uint32 { return 0xa87b0a1c }
func (*ConstructorInputPeerUserFromMessage_A87B0A1C) TLName() string {
	return "inputPeerUserFromMessage"
}
func (*ConstructorInputPeerUserFromMessage_A87B0A1C) isBoxedInputPeer() {}
func NewConstructorInputPeerUserFromMessage_A87B0A1C() *ConstructorInputPeerUserFromMessage_A87B0A1C {
	return &ConstructorInputPeerUserFromMessage_A87B0A1C{}
}

type ConstructorInputPhoneContact_6A1DC4BE struct {
	FFlags1     uint32
	FClientId2  int64
	FPhone3     core.String
	FFirstName4 core.String
	FLastName5  core.String
	FNote6      core.Value
}

func (*ConstructorInputPhoneContact_6A1DC4BE) TLID() uint32         { return 0x6a1dc4be }
func (*ConstructorInputPhoneContact_6A1DC4BE) TLName() string       { return "inputPhoneContact" }
func (*ConstructorInputPhoneContact_6A1DC4BE) isBoxedInputContact() {}
func NewConstructorInputPhoneContact_6A1DC4BE() *ConstructorInputPhoneContact_6A1DC4BE {
	return &ConstructorInputPhoneContact_6A1DC4BE{}
}

type ConstructorInputPhoto_3BB3B94A struct {
	FId1            int64
	FAccessHash2    int64
	FFileReference3 core.Bytes
}

func (*ConstructorInputPhoto_3BB3B94A) TLID() uint32       { return 0x3bb3b94a }
func (*ConstructorInputPhoto_3BB3B94A) TLName() string     { return "inputPhoto" }
func (*ConstructorInputPhoto_3BB3B94A) isBoxedInputPhoto() {}
func NewConstructorInputPhoto_3BB3B94A() *ConstructorInputPhoto_3BB3B94A {
	return &ConstructorInputPhoto_3BB3B94A{}
}

type ConstructorInputPhotoEmpty_1CD7BF0D struct {
}

func (*ConstructorInputPhotoEmpty_1CD7BF0D) TLID() uint32       { return 0x1cd7bf0d }
func (*ConstructorInputPhotoEmpty_1CD7BF0D) TLName() string     { return "inputPhotoEmpty" }
func (*ConstructorInputPhotoEmpty_1CD7BF0D) isBoxedInputPhoto() {}
func NewConstructorInputPhotoEmpty_1CD7BF0D() *ConstructorInputPhotoEmpty_1CD7BF0D {
	return &ConstructorInputPhotoEmpty_1CD7BF0D{}
}

type ConstructorInputPhotoFileLocation_40181FFE struct {
	FId1            int64
	FAccessHash2    int64
	FFileReference3 core.Bytes
	FThumbSize4     core.String
}

func (*ConstructorInputPhotoFileLocation_40181FFE) TLID() uint32              { return 0x40181ffe }
func (*ConstructorInputPhotoFileLocation_40181FFE) TLName() string            { return "inputPhotoFileLocation" }
func (*ConstructorInputPhotoFileLocation_40181FFE) isBoxedInputFileLocation() {}
func NewConstructorInputPhotoFileLocation_40181FFE() *ConstructorInputPhotoFileLocation_40181FFE {
	return &ConstructorInputPhotoFileLocation_40181FFE{}
}

type ConstructorInputPhotoLegacyFileLocation_D83466F3 struct {
	FId1            int64
	FAccessHash2    int64
	FFileReference3 core.Bytes
	FVolumeId4      int64
	FLocalId5       int32
	FSecret6        int64
}

func (*ConstructorInputPhotoLegacyFileLocation_D83466F3) TLID() uint32 { return 0xd83466f3 }
func (*ConstructorInputPhotoLegacyFileLocation_D83466F3) TLName() string {
	return "inputPhotoLegacyFileLocation"
}
func (*ConstructorInputPhotoLegacyFileLocation_D83466F3) isBoxedInputFileLocation() {}
func NewConstructorInputPhotoLegacyFileLocation_D83466F3() *ConstructorInputPhotoLegacyFileLocation_D83466F3 {
	return &ConstructorInputPhotoLegacyFileLocation_D83466F3{}
}

type ConstructorInputSecureFileLocation_CBC7EE28 struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputSecureFileLocation_CBC7EE28) TLID() uint32              { return 0xcbc7ee28 }
func (*ConstructorInputSecureFileLocation_CBC7EE28) TLName() string            { return "inputSecureFileLocation" }
func (*ConstructorInputSecureFileLocation_CBC7EE28) isBoxedInputFileLocation() {}
func NewConstructorInputSecureFileLocation_CBC7EE28() *ConstructorInputSecureFileLocation_CBC7EE28 {
	return &ConstructorInputSecureFileLocation_CBC7EE28{}
}

type ConstructorInputStickerSetThumb_9D84F3DB struct {
	FStickerset1   core.Value
	FThumbVersion2 int32
}

func (*ConstructorInputStickerSetThumb_9D84F3DB) TLID() uint32              { return 0x9d84f3db }
func (*ConstructorInputStickerSetThumb_9D84F3DB) TLName() string            { return "inputStickerSetThumb" }
func (*ConstructorInputStickerSetThumb_9D84F3DB) isBoxedInputFileLocation() {}
func NewConstructorInputStickerSetThumb_9D84F3DB() *ConstructorInputStickerSetThumb_9D84F3DB {
	return &ConstructorInputStickerSetThumb_9D84F3DB{}
}

type ConstructorInputStickerSetThumbLegacy_0DBAEAE9 struct {
	FStickerset1 core.Value
	FVolumeId2   int64
	FLocalId3    int32
}

func (*ConstructorInputStickerSetThumbLegacy_0DBAEAE9) TLID() uint32 { return 0x0dbaeae9 }
func (*ConstructorInputStickerSetThumbLegacy_0DBAEAE9) TLName() string {
	return "inputStickerSetThumbLegacy"
}
func (*ConstructorInputStickerSetThumbLegacy_0DBAEAE9) isBoxedInputFileLocation() {}
func NewConstructorInputStickerSetThumbLegacy_0DBAEAE9() *ConstructorInputStickerSetThumbLegacy_0DBAEAE9 {
	return &ConstructorInputStickerSetThumbLegacy_0DBAEAE9{}
}

type ConstructorInputTakeoutFileLocation_29BE5899 struct {
}

func (*ConstructorInputTakeoutFileLocation_29BE5899) TLID() uint32 { return 0x29be5899 }
func (*ConstructorInputTakeoutFileLocation_29BE5899) TLName() string {
	return "inputTakeoutFileLocation"
}
func (*ConstructorInputTakeoutFileLocation_29BE5899) isBoxedInputFileLocation() {}
func NewConstructorInputTakeoutFileLocation_29BE5899() *ConstructorInputTakeoutFileLocation_29BE5899 {
	return &ConstructorInputTakeoutFileLocation_29BE5899{}
}

type ConstructorInputUser_F21158C6 struct {
	FUserId1     int64
	FAccessHash2 int64
}

func (*ConstructorInputUser_F21158C6) TLID() uint32      { return 0xf21158c6 }
func (*ConstructorInputUser_F21158C6) TLName() string    { return "inputUser" }
func (*ConstructorInputUser_F21158C6) isBoxedInputUser() {}
func NewConstructorInputUser_F21158C6() *ConstructorInputUser_F21158C6 {
	return &ConstructorInputUser_F21158C6{}
}

type ConstructorInputUserEmpty_B98886CF struct {
}

func (*ConstructorInputUserEmpty_B98886CF) TLID() uint32      { return 0xb98886cf }
func (*ConstructorInputUserEmpty_B98886CF) TLName() string    { return "inputUserEmpty" }
func (*ConstructorInputUserEmpty_B98886CF) isBoxedInputUser() {}
func NewConstructorInputUserEmpty_B98886CF() *ConstructorInputUserEmpty_B98886CF {
	return &ConstructorInputUserEmpty_B98886CF{}
}

type ConstructorInputUserFromMessage_1DA448E2 struct {
	FPeer1   core.Value
	FMsgId2  int32
	FUserId3 int64
}

func (*ConstructorInputUserFromMessage_1DA448E2) TLID() uint32      { return 0x1da448e2 }
func (*ConstructorInputUserFromMessage_1DA448E2) TLName() string    { return "inputUserFromMessage" }
func (*ConstructorInputUserFromMessage_1DA448E2) isBoxedInputUser() {}
func NewConstructorInputUserFromMessage_1DA448E2() *ConstructorInputUserFromMessage_1DA448E2 {
	return &ConstructorInputUserFromMessage_1DA448E2{}
}

type ConstructorInputUserSelf_F7C1B13F struct {
}

func (*ConstructorInputUserSelf_F7C1B13F) TLID() uint32      { return 0xf7c1b13f }
func (*ConstructorInputUserSelf_F7C1B13F) TLName() string    { return "inputUserSelf" }
func (*ConstructorInputUserSelf_F7C1B13F) isBoxedInputUser() {}
func NewConstructorInputUserSelf_F7C1B13F() *ConstructorInputUserSelf_F7C1B13F {
	return &ConstructorInputUserSelf_F7C1B13F{}
}

type MethodInvokeWithApnsSecret_0DAE54F8 struct {
	FNonce1  core.String
	FSecret2 core.String
	FQuery3  core.Value
}

func (*MethodInvokeWithApnsSecret_0DAE54F8) TLID() uint32   { return 0x0dae54f8 }
func (*MethodInvokeWithApnsSecret_0DAE54F8) TLName() string { return "invokeWithApnsSecret" }
func NewMethodInvokeWithApnsSecret_0DAE54F8() *MethodInvokeWithApnsSecret_0DAE54F8 {
	return &MethodInvokeWithApnsSecret_0DAE54F8{}
}

type MethodInvokeWithBusinessConnection_DD289F8E struct {
	FConnectionId1 core.String
	FQuery2        core.Value
}

func (*MethodInvokeWithBusinessConnection_DD289F8E) TLID() uint32 { return 0xdd289f8e }
func (*MethodInvokeWithBusinessConnection_DD289F8E) TLName() string {
	return "invokeWithBusinessConnection"
}
func NewMethodInvokeWithBusinessConnection_DD289F8E() *MethodInvokeWithBusinessConnection_DD289F8E {
	return &MethodInvokeWithBusinessConnection_DD289F8E{}
}

type MethodInvokeWithGooglePlayIntegrity_1DF92984 struct {
	FNonce1 core.String
	FToken2 core.String
	FQuery3 core.Value
}

func (*MethodInvokeWithGooglePlayIntegrity_1DF92984) TLID() uint32 { return 0x1df92984 }
func (*MethodInvokeWithGooglePlayIntegrity_1DF92984) TLName() string {
	return "invokeWithGooglePlayIntegrity"
}
func NewMethodInvokeWithGooglePlayIntegrity_1DF92984() *MethodInvokeWithGooglePlayIntegrity_1DF92984 {
	return &MethodInvokeWithGooglePlayIntegrity_1DF92984{}
}

type MethodInvokeWithReCaptcha_ADBB0F94 struct {
	FToken1 core.String
	FQuery2 core.Value
}

func (*MethodInvokeWithReCaptcha_ADBB0F94) TLID() uint32   { return 0xadbb0f94 }
func (*MethodInvokeWithReCaptcha_ADBB0F94) TLName() string { return "invokeWithReCaptcha" }
func NewMethodInvokeWithReCaptcha_ADBB0F94() *MethodInvokeWithReCaptcha_ADBB0F94 {
	return &MethodInvokeWithReCaptcha_ADBB0F94{}
}

type ConstructorIpPort_D433AD73 struct {
	FIpv41 int32
	FPort2 int32
}

func (*ConstructorIpPort_D433AD73) TLID() uint32   { return 0xd433ad73 }
func (*ConstructorIpPort_D433AD73) TLName() string { return "ipPort" }
func (*ConstructorIpPort_D433AD73) isBoxedIpPort() {}
func NewConstructorIpPort_D433AD73() *ConstructorIpPort_D433AD73 {
	return &ConstructorIpPort_D433AD73{}
}

type ConstructorIpPortSecret_37982646 struct {
	FIpv41   int32
	FPort2   int32
	FSecret3 core.Bytes
}

func (*ConstructorIpPortSecret_37982646) TLID() uint32   { return 0x37982646 }
func (*ConstructorIpPortSecret_37982646) TLName() string { return "ipPortSecret" }
func (*ConstructorIpPortSecret_37982646) isBoxedIpPort() {}
func NewConstructorIpPortSecret_37982646() *ConstructorIpPortSecret_37982646 {
	return &ConstructorIpPortSecret_37982646{}
}

type ConstructorMessageActionBotAllowed_C516D679 struct {
	FFlags1       uint32
	FAttachMenu2  bool
	FFromRequest3 bool
	FDomain4      *core.String
	FApp5         core.Value
}

func (*ConstructorMessageActionBotAllowed_C516D679) TLID() uint32          { return 0xc516d679 }
func (*ConstructorMessageActionBotAllowed_C516D679) TLName() string        { return "messageActionBotAllowed" }
func (*ConstructorMessageActionBotAllowed_C516D679) isBoxedMessageAction() {}
func NewConstructorMessageActionBotAllowed_C516D679() *ConstructorMessageActionBotAllowed_C516D679 {
	return &ConstructorMessageActionBotAllowed_C516D679{}
}

type ConstructorMessageActionChannelCreate_95D2AC92 struct {
	FTitle1 core.String
}

func (*ConstructorMessageActionChannelCreate_95D2AC92) TLID() uint32 { return 0x95d2ac92 }
func (*ConstructorMessageActionChannelCreate_95D2AC92) TLName() string {
	return "messageActionChannelCreate"
}
func (*ConstructorMessageActionChannelCreate_95D2AC92) isBoxedMessageAction() {}
func NewConstructorMessageActionChannelCreate_95D2AC92() *ConstructorMessageActionChannelCreate_95D2AC92 {
	return &ConstructorMessageActionChannelCreate_95D2AC92{}
}

type ConstructorMessageActionChannelMigrateFrom_EA3948E9 struct {
	FTitle1  core.String
	FChatId2 int64
}

func (*ConstructorMessageActionChannelMigrateFrom_EA3948E9) TLID() uint32 { return 0xea3948e9 }
func (*ConstructorMessageActionChannelMigrateFrom_EA3948E9) TLName() string {
	return "messageActionChannelMigrateFrom"
}
func (*ConstructorMessageActionChannelMigrateFrom_EA3948E9) isBoxedMessageAction() {}
func NewConstructorMessageActionChannelMigrateFrom_EA3948E9() *ConstructorMessageActionChannelMigrateFrom_EA3948E9 {
	return &ConstructorMessageActionChannelMigrateFrom_EA3948E9{}
}

type ConstructorMessageActionChatAddUser_15CEFD00 struct {
	FUsers1 []int64
}

func (*ConstructorMessageActionChatAddUser_15CEFD00) TLID() uint32 { return 0x15cefd00 }
func (*ConstructorMessageActionChatAddUser_15CEFD00) TLName() string {
	return "messageActionChatAddUser"
}
func (*ConstructorMessageActionChatAddUser_15CEFD00) isBoxedMessageAction() {}
func NewConstructorMessageActionChatAddUser_15CEFD00() *ConstructorMessageActionChatAddUser_15CEFD00 {
	return &ConstructorMessageActionChatAddUser_15CEFD00{}
}

type ConstructorMessageActionChatCreate_BD47CBAD struct {
	FTitle1 core.String
	FUsers2 []int64
}

func (*ConstructorMessageActionChatCreate_BD47CBAD) TLID() uint32          { return 0xbd47cbad }
func (*ConstructorMessageActionChatCreate_BD47CBAD) TLName() string        { return "messageActionChatCreate" }
func (*ConstructorMessageActionChatCreate_BD47CBAD) isBoxedMessageAction() {}
func NewConstructorMessageActionChatCreate_BD47CBAD() *ConstructorMessageActionChatCreate_BD47CBAD {
	return &ConstructorMessageActionChatCreate_BD47CBAD{}
}

type ConstructorMessageActionChatDeletePhoto_95E3FBEF struct {
}

func (*ConstructorMessageActionChatDeletePhoto_95E3FBEF) TLID() uint32 { return 0x95e3fbef }
func (*ConstructorMessageActionChatDeletePhoto_95E3FBEF) TLName() string {
	return "messageActionChatDeletePhoto"
}
func (*ConstructorMessageActionChatDeletePhoto_95E3FBEF) isBoxedMessageAction() {}
func NewConstructorMessageActionChatDeletePhoto_95E3FBEF() *ConstructorMessageActionChatDeletePhoto_95E3FBEF {
	return &ConstructorMessageActionChatDeletePhoto_95E3FBEF{}
}

type ConstructorMessageActionChatDeleteUser_A43F30CC struct {
	FUserId1 int64
}

func (*ConstructorMessageActionChatDeleteUser_A43F30CC) TLID() uint32 { return 0xa43f30cc }
func (*ConstructorMessageActionChatDeleteUser_A43F30CC) TLName() string {
	return "messageActionChatDeleteUser"
}
func (*ConstructorMessageActionChatDeleteUser_A43F30CC) isBoxedMessageAction() {}
func NewConstructorMessageActionChatDeleteUser_A43F30CC() *ConstructorMessageActionChatDeleteUser_A43F30CC {
	return &ConstructorMessageActionChatDeleteUser_A43F30CC{}
}

type ConstructorMessageActionChatEditPhoto_7FCB13A8 struct {
	FPhoto1 core.Value
}

func (*ConstructorMessageActionChatEditPhoto_7FCB13A8) TLID() uint32 { return 0x7fcb13a8 }
func (*ConstructorMessageActionChatEditPhoto_7FCB13A8) TLName() string {
	return "messageActionChatEditPhoto"
}
func (*ConstructorMessageActionChatEditPhoto_7FCB13A8) isBoxedMessageAction() {}
func NewConstructorMessageActionChatEditPhoto_7FCB13A8() *ConstructorMessageActionChatEditPhoto_7FCB13A8 {
	return &ConstructorMessageActionChatEditPhoto_7FCB13A8{}
}

type ConstructorMessageActionChatEditTitle_B5A1CE5A struct {
	FTitle1 core.String
}

func (*ConstructorMessageActionChatEditTitle_B5A1CE5A) TLID() uint32 { return 0xb5a1ce5a }
func (*ConstructorMessageActionChatEditTitle_B5A1CE5A) TLName() string {
	return "messageActionChatEditTitle"
}
func (*ConstructorMessageActionChatEditTitle_B5A1CE5A) isBoxedMessageAction() {}
func NewConstructorMessageActionChatEditTitle_B5A1CE5A() *ConstructorMessageActionChatEditTitle_B5A1CE5A {
	return &ConstructorMessageActionChatEditTitle_B5A1CE5A{}
}

type ConstructorMessageActionChatJoinedByLink_031224C3 struct {
	FInviterId1 int64
}

func (*ConstructorMessageActionChatJoinedByLink_031224C3) TLID() uint32 { return 0x031224c3 }
func (*ConstructorMessageActionChatJoinedByLink_031224C3) TLName() string {
	return "messageActionChatJoinedByLink"
}
func (*ConstructorMessageActionChatJoinedByLink_031224C3) isBoxedMessageAction() {}
func NewConstructorMessageActionChatJoinedByLink_031224C3() *ConstructorMessageActionChatJoinedByLink_031224C3 {
	return &ConstructorMessageActionChatJoinedByLink_031224C3{}
}

type ConstructorMessageActionChatJoinedByRequest_EBBCA3CB struct {
}

func (*ConstructorMessageActionChatJoinedByRequest_EBBCA3CB) TLID() uint32 { return 0xebbca3cb }
func (*ConstructorMessageActionChatJoinedByRequest_EBBCA3CB) TLName() string {
	return "messageActionChatJoinedByRequest"
}
func (*ConstructorMessageActionChatJoinedByRequest_EBBCA3CB) isBoxedMessageAction() {}
func NewConstructorMessageActionChatJoinedByRequest_EBBCA3CB() *ConstructorMessageActionChatJoinedByRequest_EBBCA3CB {
	return &ConstructorMessageActionChatJoinedByRequest_EBBCA3CB{}
}

type ConstructorMessageActionChatMigrateTo_E1037F92 struct {
	FChannelId1 int64
}

func (*ConstructorMessageActionChatMigrateTo_E1037F92) TLID() uint32 { return 0xe1037f92 }
func (*ConstructorMessageActionChatMigrateTo_E1037F92) TLName() string {
	return "messageActionChatMigrateTo"
}
func (*ConstructorMessageActionChatMigrateTo_E1037F92) isBoxedMessageAction() {}
func NewConstructorMessageActionChatMigrateTo_E1037F92() *ConstructorMessageActionChatMigrateTo_E1037F92 {
	return &ConstructorMessageActionChatMigrateTo_E1037F92{}
}

type ConstructorMessageActionContactSignUp_F3F25F76 struct {
}

func (*ConstructorMessageActionContactSignUp_F3F25F76) TLID() uint32 { return 0xf3f25f76 }
func (*ConstructorMessageActionContactSignUp_F3F25F76) TLName() string {
	return "messageActionContactSignUp"
}
func (*ConstructorMessageActionContactSignUp_F3F25F76) isBoxedMessageAction() {}
func NewConstructorMessageActionContactSignUp_F3F25F76() *ConstructorMessageActionContactSignUp_F3F25F76 {
	return &ConstructorMessageActionContactSignUp_F3F25F76{}
}

type ConstructorMessageActionCustomAction_FAE69F56 struct {
	FMessage1 core.String
}

func (*ConstructorMessageActionCustomAction_FAE69F56) TLID() uint32 { return 0xfae69f56 }
func (*ConstructorMessageActionCustomAction_FAE69F56) TLName() string {
	return "messageActionCustomAction"
}
func (*ConstructorMessageActionCustomAction_FAE69F56) isBoxedMessageAction() {}
func NewConstructorMessageActionCustomAction_FAE69F56() *ConstructorMessageActionCustomAction_FAE69F56 {
	return &ConstructorMessageActionCustomAction_FAE69F56{}
}

type ConstructorMessageActionEmpty_B6AEF7B0 struct {
}

func (*ConstructorMessageActionEmpty_B6AEF7B0) TLID() uint32          { return 0xb6aef7b0 }
func (*ConstructorMessageActionEmpty_B6AEF7B0) TLName() string        { return "messageActionEmpty" }
func (*ConstructorMessageActionEmpty_B6AEF7B0) isBoxedMessageAction() {}
func NewConstructorMessageActionEmpty_B6AEF7B0() *ConstructorMessageActionEmpty_B6AEF7B0 {
	return &ConstructorMessageActionEmpty_B6AEF7B0{}
}

type ConstructorMessageActionGameScore_92A72876 struct {
	FGameId1 int64
	FScore2  int32
}

func (*ConstructorMessageActionGameScore_92A72876) TLID() uint32          { return 0x92a72876 }
func (*ConstructorMessageActionGameScore_92A72876) TLName() string        { return "messageActionGameScore" }
func (*ConstructorMessageActionGameScore_92A72876) isBoxedMessageAction() {}
func NewConstructorMessageActionGameScore_92A72876() *ConstructorMessageActionGameScore_92A72876 {
	return &ConstructorMessageActionGameScore_92A72876{}
}

type ConstructorMessageActionGeoProximityReached_98E0D697 struct {
	FFromId1   core.Value
	FToId2     core.Value
	FDistance3 int32
}

func (*ConstructorMessageActionGeoProximityReached_98E0D697) TLID() uint32 { return 0x98e0d697 }
func (*ConstructorMessageActionGeoProximityReached_98E0D697) TLName() string {
	return "messageActionGeoProximityReached"
}
func (*ConstructorMessageActionGeoProximityReached_98E0D697) isBoxedMessageAction() {}
func NewConstructorMessageActionGeoProximityReached_98E0D697() *ConstructorMessageActionGeoProximityReached_98E0D697 {
	return &ConstructorMessageActionGeoProximityReached_98E0D697{}
}

type ConstructorMessageActionGiftCode_31C48347 struct {
	FFlags1          uint32
	FViaGiveaway2    bool
	FUnclaimed3      bool
	FBoostPeer4      core.Value
	FDays5           int32
	FSlug6           core.String
	FCurrency7       *core.String
	FAmount8         *int64
	FCryptoCurrency9 *core.String
	FCryptoAmount10  *int64
	FMessage11       core.Value
}

func (*ConstructorMessageActionGiftCode_31C48347) TLID() uint32          { return 0x31c48347 }
func (*ConstructorMessageActionGiftCode_31C48347) TLName() string        { return "messageActionGiftCode" }
func (*ConstructorMessageActionGiftCode_31C48347) isBoxedMessageAction() {}
func NewConstructorMessageActionGiftCode_31C48347() *ConstructorMessageActionGiftCode_31C48347 {
	return &ConstructorMessageActionGiftCode_31C48347{}
}

type ConstructorMessageActionGiftPremium_48E91302 struct {
	FFlags1          uint32
	FCurrency2       core.String
	FAmount3         int64
	FDays4           int32
	FCryptoCurrency5 *core.String
	FCryptoAmount6   *int64
	FMessage7        core.Value
}

func (*ConstructorMessageActionGiftPremium_48E91302) TLID() uint32 { return 0x48e91302 }
func (*ConstructorMessageActionGiftPremium_48E91302) TLName() string {
	return "messageActionGiftPremium"
}
func (*ConstructorMessageActionGiftPremium_48E91302) isBoxedMessageAction() {}
func NewConstructorMessageActionGiftPremium_48E91302() *ConstructorMessageActionGiftPremium_48E91302 {
	return &ConstructorMessageActionGiftPremium_48E91302{}
}

type ConstructorMessageActionGiveawayLaunch_A80F51E4 struct {
	FFlags1 uint32
	FStars2 *int64
}

func (*ConstructorMessageActionGiveawayLaunch_A80F51E4) TLID() uint32 { return 0xa80f51e4 }
func (*ConstructorMessageActionGiveawayLaunch_A80F51E4) TLName() string {
	return "messageActionGiveawayLaunch"
}
func (*ConstructorMessageActionGiveawayLaunch_A80F51E4) isBoxedMessageAction() {}
func NewConstructorMessageActionGiveawayLaunch_A80F51E4() *ConstructorMessageActionGiveawayLaunch_A80F51E4 {
	return &ConstructorMessageActionGiveawayLaunch_A80F51E4{}
}

type ConstructorMessageActionGiveawayResults_87E2F155 struct {
	FFlags1          uint32
	FStars2          bool
	FWinnersCount3   int32
	FUnclaimedCount4 int32
}

func (*ConstructorMessageActionGiveawayResults_87E2F155) TLID() uint32 { return 0x87e2f155 }
func (*ConstructorMessageActionGiveawayResults_87E2F155) TLName() string {
	return "messageActionGiveawayResults"
}
func (*ConstructorMessageActionGiveawayResults_87E2F155) isBoxedMessageAction() {}
func NewConstructorMessageActionGiveawayResults_87E2F155() *ConstructorMessageActionGiveawayResults_87E2F155 {
	return &ConstructorMessageActionGiveawayResults_87E2F155{}
}

type ConstructorMessageActionGroupCall_7A0D7F42 struct {
	FFlags1    uint32
	FCall2     core.Value
	FDuration3 *int32
}

func (*ConstructorMessageActionGroupCall_7A0D7F42) TLID() uint32          { return 0x7a0d7f42 }
func (*ConstructorMessageActionGroupCall_7A0D7F42) TLName() string        { return "messageActionGroupCall" }
func (*ConstructorMessageActionGroupCall_7A0D7F42) isBoxedMessageAction() {}
func NewConstructorMessageActionGroupCall_7A0D7F42() *ConstructorMessageActionGroupCall_7A0D7F42 {
	return &ConstructorMessageActionGroupCall_7A0D7F42{}
}

type ConstructorMessageActionGroupCallScheduled_B3A07661 struct {
	FCall1         core.Value
	FScheduleDate2 int32
}

func (*ConstructorMessageActionGroupCallScheduled_B3A07661) TLID() uint32 { return 0xb3a07661 }
func (*ConstructorMessageActionGroupCallScheduled_B3A07661) TLName() string {
	return "messageActionGroupCallScheduled"
}
func (*ConstructorMessageActionGroupCallScheduled_B3A07661) isBoxedMessageAction() {}
func NewConstructorMessageActionGroupCallScheduled_B3A07661() *ConstructorMessageActionGroupCallScheduled_B3A07661 {
	return &ConstructorMessageActionGroupCallScheduled_B3A07661{}
}

type ConstructorMessageActionHistoryClear_9FBAB604 struct {
}

func (*ConstructorMessageActionHistoryClear_9FBAB604) TLID() uint32 { return 0x9fbab604 }
func (*ConstructorMessageActionHistoryClear_9FBAB604) TLName() string {
	return "messageActionHistoryClear"
}
func (*ConstructorMessageActionHistoryClear_9FBAB604) isBoxedMessageAction() {}
func NewConstructorMessageActionHistoryClear_9FBAB604() *ConstructorMessageActionHistoryClear_9FBAB604 {
	return &ConstructorMessageActionHistoryClear_9FBAB604{}
}

type ConstructorMessageActionInviteToGroupCall_502F92F7 struct {
	FCall1  core.Value
	FUsers2 []int64
}

func (*ConstructorMessageActionInviteToGroupCall_502F92F7) TLID() uint32 { return 0x502f92f7 }
func (*ConstructorMessageActionInviteToGroupCall_502F92F7) TLName() string {
	return "messageActionInviteToGroupCall"
}
func (*ConstructorMessageActionInviteToGroupCall_502F92F7) isBoxedMessageAction() {}
func NewConstructorMessageActionInviteToGroupCall_502F92F7() *ConstructorMessageActionInviteToGroupCall_502F92F7 {
	return &ConstructorMessageActionInviteToGroupCall_502F92F7{}
}

type ConstructorMessageActionPaymentSent_C624B16E struct {
	FFlags1                 uint32
	FRecurringInit2         bool
	FRecurringUsed3         bool
	FCurrency4              core.String
	FTotalAmount5           int64
	FInvoiceSlug6           *core.String
	FSubscriptionUntilDate7 *int32
}

func (*ConstructorMessageActionPaymentSent_C624B16E) TLID() uint32 { return 0xc624b16e }
func (*ConstructorMessageActionPaymentSent_C624B16E) TLName() string {
	return "messageActionPaymentSent"
}
func (*ConstructorMessageActionPaymentSent_C624B16E) isBoxedMessageAction() {}
func NewConstructorMessageActionPaymentSent_C624B16E() *ConstructorMessageActionPaymentSent_C624B16E {
	return &ConstructorMessageActionPaymentSent_C624B16E{}
}

type ConstructorMessageActionPaymentSentMe_FFA00CCC struct {
	FFlags1                  uint32
	FRecurringInit2          bool
	FRecurringUsed3          bool
	FCurrency4               core.String
	FTotalAmount5            int64
	FPayload6                core.Bytes
	FInfo7                   core.Value
	FShippingOptionId8       *core.String
	FCharge9                 core.Value
	FSubscriptionUntilDate10 *int32
}

func (*ConstructorMessageActionPaymentSentMe_FFA00CCC) TLID() uint32 { return 0xffa00ccc }
func (*ConstructorMessageActionPaymentSentMe_FFA00CCC) TLName() string {
	return "messageActionPaymentSentMe"
}
func (*ConstructorMessageActionPaymentSentMe_FFA00CCC) isBoxedMessageAction() {}
func NewConstructorMessageActionPaymentSentMe_FFA00CCC() *ConstructorMessageActionPaymentSentMe_FFA00CCC {
	return &ConstructorMessageActionPaymentSentMe_FFA00CCC{}
}

type ConstructorMessageActionPhoneCall_80E11A7F struct {
	FFlags1    uint32
	FVideo2    bool
	FCallId3   int64
	FReason4   core.Value
	FDuration5 *int32
}

func (*ConstructorMessageActionPhoneCall_80E11A7F) TLID() uint32          { return 0x80e11a7f }
func (*ConstructorMessageActionPhoneCall_80E11A7F) TLName() string        { return "messageActionPhoneCall" }
func (*ConstructorMessageActionPhoneCall_80E11A7F) isBoxedMessageAction() {}
func NewConstructorMessageActionPhoneCall_80E11A7F() *ConstructorMessageActionPhoneCall_80E11A7F {
	return &ConstructorMessageActionPhoneCall_80E11A7F{}
}

type ConstructorMessageActionPinMessage_94BD38ED struct {
}

func (*ConstructorMessageActionPinMessage_94BD38ED) TLID() uint32          { return 0x94bd38ed }
func (*ConstructorMessageActionPinMessage_94BD38ED) TLName() string        { return "messageActionPinMessage" }
func (*ConstructorMessageActionPinMessage_94BD38ED) isBoxedMessageAction() {}
func NewConstructorMessageActionPinMessage_94BD38ED() *ConstructorMessageActionPinMessage_94BD38ED {
	return &ConstructorMessageActionPinMessage_94BD38ED{}
}

type ConstructorMessageActionRequestedPeer_31518E9B struct {
	FButtonId1 int32
	FPeers2    []core.Value
}

func (*ConstructorMessageActionRequestedPeer_31518E9B) TLID() uint32 { return 0x31518e9b }
func (*ConstructorMessageActionRequestedPeer_31518E9B) TLName() string {
	return "messageActionRequestedPeer"
}
func (*ConstructorMessageActionRequestedPeer_31518E9B) isBoxedMessageAction() {}
func NewConstructorMessageActionRequestedPeer_31518E9B() *ConstructorMessageActionRequestedPeer_31518E9B {
	return &ConstructorMessageActionRequestedPeer_31518E9B{}
}

type ConstructorMessageActionScreenshotTaken_4792929B struct {
}

func (*ConstructorMessageActionScreenshotTaken_4792929B) TLID() uint32 { return 0x4792929b }
func (*ConstructorMessageActionScreenshotTaken_4792929B) TLName() string {
	return "messageActionScreenshotTaken"
}
func (*ConstructorMessageActionScreenshotTaken_4792929B) isBoxedMessageAction() {}
func NewConstructorMessageActionScreenshotTaken_4792929B() *ConstructorMessageActionScreenshotTaken_4792929B {
	return &ConstructorMessageActionScreenshotTaken_4792929B{}
}

type ConstructorMessageActionSecureValuesSent_D95C6154 struct {
	FTypes1 []core.Value
}

func (*ConstructorMessageActionSecureValuesSent_D95C6154) TLID() uint32 { return 0xd95c6154 }
func (*ConstructorMessageActionSecureValuesSent_D95C6154) TLName() string {
	return "messageActionSecureValuesSent"
}
func (*ConstructorMessageActionSecureValuesSent_D95C6154) isBoxedMessageAction() {}
func NewConstructorMessageActionSecureValuesSent_D95C6154() *ConstructorMessageActionSecureValuesSent_D95C6154 {
	return &ConstructorMessageActionSecureValuesSent_D95C6154{}
}

type ConstructorMessageActionSecureValuesSentMe_1B287353 struct {
	FValues1      []core.Value
	FCredentials2 core.Value
}

func (*ConstructorMessageActionSecureValuesSentMe_1B287353) TLID() uint32 { return 0x1b287353 }
func (*ConstructorMessageActionSecureValuesSentMe_1B287353) TLName() string {
	return "messageActionSecureValuesSentMe"
}
func (*ConstructorMessageActionSecureValuesSentMe_1B287353) isBoxedMessageAction() {}
func NewConstructorMessageActionSecureValuesSentMe_1B287353() *ConstructorMessageActionSecureValuesSentMe_1B287353 {
	return &ConstructorMessageActionSecureValuesSentMe_1B287353{}
}

type ConstructorMessageActionSetChatTheme_B91BBD3A struct {
	FTheme1 core.Value
}

func (*ConstructorMessageActionSetChatTheme_B91BBD3A) TLID() uint32 { return 0xb91bbd3a }
func (*ConstructorMessageActionSetChatTheme_B91BBD3A) TLName() string {
	return "messageActionSetChatTheme"
}
func (*ConstructorMessageActionSetChatTheme_B91BBD3A) isBoxedMessageAction() {}
func NewConstructorMessageActionSetChatTheme_B91BBD3A() *ConstructorMessageActionSetChatTheme_B91BBD3A {
	return &ConstructorMessageActionSetChatTheme_B91BBD3A{}
}

type ConstructorMessageActionSetChatWallPaper_5060A3F4 struct {
	FFlags1     uint32
	FSame2      bool
	FForBoth3   bool
	FWallpaper4 core.Value
}

func (*ConstructorMessageActionSetChatWallPaper_5060A3F4) TLID() uint32 { return 0x5060a3f4 }
func (*ConstructorMessageActionSetChatWallPaper_5060A3F4) TLName() string {
	return "messageActionSetChatWallPaper"
}
func (*ConstructorMessageActionSetChatWallPaper_5060A3F4) isBoxedMessageAction() {}
func NewConstructorMessageActionSetChatWallPaper_5060A3F4() *ConstructorMessageActionSetChatWallPaper_5060A3F4 {
	return &ConstructorMessageActionSetChatWallPaper_5060A3F4{}
}

type ConstructorMessageActionSetMessagesTTL_3C134D7B struct {
	FFlags1           uint32
	FPeriod2          int32
	FAutoSettingFrom3 *int64
}

func (*ConstructorMessageActionSetMessagesTTL_3C134D7B) TLID() uint32 { return 0x3c134d7b }
func (*ConstructorMessageActionSetMessagesTTL_3C134D7B) TLName() string {
	return "messageActionSetMessagesTTL"
}
func (*ConstructorMessageActionSetMessagesTTL_3C134D7B) isBoxedMessageAction() {}
func NewConstructorMessageActionSetMessagesTTL_3C134D7B() *ConstructorMessageActionSetMessagesTTL_3C134D7B {
	return &ConstructorMessageActionSetMessagesTTL_3C134D7B{}
}

type ConstructorMessageActionSuggestProfilePhoto_57DE635E struct {
	FPhoto1 core.Value
}

func (*ConstructorMessageActionSuggestProfilePhoto_57DE635E) TLID() uint32 { return 0x57de635e }
func (*ConstructorMessageActionSuggestProfilePhoto_57DE635E) TLName() string {
	return "messageActionSuggestProfilePhoto"
}
func (*ConstructorMessageActionSuggestProfilePhoto_57DE635E) isBoxedMessageAction() {}
func NewConstructorMessageActionSuggestProfilePhoto_57DE635E() *ConstructorMessageActionSuggestProfilePhoto_57DE635E {
	return &ConstructorMessageActionSuggestProfilePhoto_57DE635E{}
}

type ConstructorMessageActionTopicCreate_0D999256 struct {
	FFlags1        uint32
	FTitleMissing2 bool
	FTitle3        core.String
	FIconColor4    int32
	FIconEmojiId5  *int64
}

func (*ConstructorMessageActionTopicCreate_0D999256) TLID() uint32 { return 0x0d999256 }
func (*ConstructorMessageActionTopicCreate_0D999256) TLName() string {
	return "messageActionTopicCreate"
}
func (*ConstructorMessageActionTopicCreate_0D999256) isBoxedMessageAction() {}
func NewConstructorMessageActionTopicCreate_0D999256() *ConstructorMessageActionTopicCreate_0D999256 {
	return &ConstructorMessageActionTopicCreate_0D999256{}
}

type ConstructorMessageActionTopicEdit_C0944820 struct {
	FFlags1       uint32
	FTitle2       *core.String
	FIconEmojiId3 *int64
	FClosed4      core.Value
	FHidden5      core.Value
}

func (*ConstructorMessageActionTopicEdit_C0944820) TLID() uint32          { return 0xc0944820 }
func (*ConstructorMessageActionTopicEdit_C0944820) TLName() string        { return "messageActionTopicEdit" }
func (*ConstructorMessageActionTopicEdit_C0944820) isBoxedMessageAction() {}
func NewConstructorMessageActionTopicEdit_C0944820() *ConstructorMessageActionTopicEdit_C0944820 {
	return &ConstructorMessageActionTopicEdit_C0944820{}
}

type ConstructorMessageActionWebViewDataSent_B4C38CB5 struct {
	FText1 core.String
}

func (*ConstructorMessageActionWebViewDataSent_B4C38CB5) TLID() uint32 { return 0xb4c38cb5 }
func (*ConstructorMessageActionWebViewDataSent_B4C38CB5) TLName() string {
	return "messageActionWebViewDataSent"
}
func (*ConstructorMessageActionWebViewDataSent_B4C38CB5) isBoxedMessageAction() {}
func NewConstructorMessageActionWebViewDataSent_B4C38CB5() *ConstructorMessageActionWebViewDataSent_B4C38CB5 {
	return &ConstructorMessageActionWebViewDataSent_B4C38CB5{}
}

type ConstructorMessageActionWebViewDataSentMe_47DD8079 struct {
	FText1 core.String
	FData2 core.String
}

func (*ConstructorMessageActionWebViewDataSentMe_47DD8079) TLID() uint32 { return 0x47dd8079 }
func (*ConstructorMessageActionWebViewDataSentMe_47DD8079) TLName() string {
	return "messageActionWebViewDataSentMe"
}
func (*ConstructorMessageActionWebViewDataSentMe_47DD8079) isBoxedMessageAction() {}
func NewConstructorMessageActionWebViewDataSentMe_47DD8079() *ConstructorMessageActionWebViewDataSentMe_47DD8079 {
	return &ConstructorMessageActionWebViewDataSentMe_47DD8079{}
}

type ConstructorMessageEmpty_90A6CA84 struct {
	FFlags1  uint32
	FId2     int32
	FPeerId3 core.Value
}

func (*ConstructorMessageEmpty_90A6CA84) TLID() uint32    { return 0x90a6ca84 }
func (*ConstructorMessageEmpty_90A6CA84) TLName() string  { return "messageEmpty" }
func (*ConstructorMessageEmpty_90A6CA84) isBoxedMessage() {}
func NewConstructorMessageEmpty_90A6CA84() *ConstructorMessageEmpty_90A6CA84 {
	return &ConstructorMessageEmpty_90A6CA84{}
}

type ConstructorMessageMediaContact_70322949 struct {
	FPhoneNumber1 core.String
	FFirstName2   core.String
	FLastName3    core.String
	FVcard4       core.String
	FUserId5      int64
}

func (*ConstructorMessageMediaContact_70322949) TLID() uint32         { return 0x70322949 }
func (*ConstructorMessageMediaContact_70322949) TLName() string       { return "messageMediaContact" }
func (*ConstructorMessageMediaContact_70322949) isBoxedMessageMedia() {}
func NewConstructorMessageMediaContact_70322949() *ConstructorMessageMediaContact_70322949 {
	return &ConstructorMessageMediaContact_70322949{}
}

type ConstructorMessageMediaDice_08CBEC07 struct {
	FFlags1       uint32
	FValue2       int32
	FEmoticon3    core.String
	FGameOutcome4 core.Value
}

func (*ConstructorMessageMediaDice_08CBEC07) TLID() uint32         { return 0x08cbec07 }
func (*ConstructorMessageMediaDice_08CBEC07) TLName() string       { return "messageMediaDice" }
func (*ConstructorMessageMediaDice_08CBEC07) isBoxedMessageMedia() {}
func NewConstructorMessageMediaDice_08CBEC07() *ConstructorMessageMediaDice_08CBEC07 {
	return &ConstructorMessageMediaDice_08CBEC07{}
}

type ConstructorMessageMediaDocument_52D8CCD9 struct {
	FFlags1           uint32
	FNopremium2       bool
	FSpoiler3         bool
	FVideo4           bool
	FRound5           bool
	FVoice6           bool
	FDocument7        core.Value
	FAltDocuments8    *[]core.Value
	FVideoCover9      core.Value
	FVideoTimestamp10 *int32
	FTtlSeconds11     *int32
}

func (*ConstructorMessageMediaDocument_52D8CCD9) TLID() uint32         { return 0x52d8ccd9 }
func (*ConstructorMessageMediaDocument_52D8CCD9) TLName() string       { return "messageMediaDocument" }
func (*ConstructorMessageMediaDocument_52D8CCD9) isBoxedMessageMedia() {}
func NewConstructorMessageMediaDocument_52D8CCD9() *ConstructorMessageMediaDocument_52D8CCD9 {
	return &ConstructorMessageMediaDocument_52D8CCD9{}
}

type ConstructorMessageMediaEmpty_3DED6320 struct {
}

func (*ConstructorMessageMediaEmpty_3DED6320) TLID() uint32         { return 0x3ded6320 }
func (*ConstructorMessageMediaEmpty_3DED6320) TLName() string       { return "messageMediaEmpty" }
func (*ConstructorMessageMediaEmpty_3DED6320) isBoxedMessageMedia() {}
func NewConstructorMessageMediaEmpty_3DED6320() *ConstructorMessageMediaEmpty_3DED6320 {
	return &ConstructorMessageMediaEmpty_3DED6320{}
}

type ConstructorMessageMediaGame_FDB19008 struct {
	FGame1 core.Value
}

func (*ConstructorMessageMediaGame_FDB19008) TLID() uint32         { return 0xfdb19008 }
func (*ConstructorMessageMediaGame_FDB19008) TLName() string       { return "messageMediaGame" }
func (*ConstructorMessageMediaGame_FDB19008) isBoxedMessageMedia() {}
func NewConstructorMessageMediaGame_FDB19008() *ConstructorMessageMediaGame_FDB19008 {
	return &ConstructorMessageMediaGame_FDB19008{}
}

type ConstructorMessageMediaGeo_56E0D474 struct {
	FGeo1 core.Value
}

func (*ConstructorMessageMediaGeo_56E0D474) TLID() uint32         { return 0x56e0d474 }
func (*ConstructorMessageMediaGeo_56E0D474) TLName() string       { return "messageMediaGeo" }
func (*ConstructorMessageMediaGeo_56E0D474) isBoxedMessageMedia() {}
func NewConstructorMessageMediaGeo_56E0D474() *ConstructorMessageMediaGeo_56E0D474 {
	return &ConstructorMessageMediaGeo_56E0D474{}
}

type ConstructorMessageMediaGeoLive_B940C666 struct {
	FFlags1                       uint32
	FGeo2                         core.Value
	FHeading3                     *int32
	FPeriod4                      int32
	FProximityNotificationRadius5 *int32
}

func (*ConstructorMessageMediaGeoLive_B940C666) TLID() uint32         { return 0xb940c666 }
func (*ConstructorMessageMediaGeoLive_B940C666) TLName() string       { return "messageMediaGeoLive" }
func (*ConstructorMessageMediaGeoLive_B940C666) isBoxedMessageMedia() {}
func NewConstructorMessageMediaGeoLive_B940C666() *ConstructorMessageMediaGeoLive_B940C666 {
	return &ConstructorMessageMediaGeoLive_B940C666{}
}

type ConstructorMessageMediaGiveaway_AA073BEB struct {
	FFlags1              uint32
	FOnlyNewSubscribers2 bool
	FWinnersAreVisible3  bool
	FChannels4           []int64
	FCountriesIso25      *[]core.String
	FPrizeDescription6   *core.String
	FQuantity7           int32
	FMonths8             *int32
	FStars9              *int64
	FUntilDate10         int32
}

func (*ConstructorMessageMediaGiveaway_AA073BEB) TLID() uint32         { return 0xaa073beb }
func (*ConstructorMessageMediaGiveaway_AA073BEB) TLName() string       { return "messageMediaGiveaway" }
func (*ConstructorMessageMediaGiveaway_AA073BEB) isBoxedMessageMedia() {}
func NewConstructorMessageMediaGiveaway_AA073BEB() *ConstructorMessageMediaGiveaway_AA073BEB {
	return &ConstructorMessageMediaGiveaway_AA073BEB{}
}

type ConstructorMessageMediaGiveawayResults_CEAA3EA1 struct {
	FFlags1                uint32
	FOnlyNewSubscribers2   bool
	FRefunded3             bool
	FChannelId4            int64
	FAdditionalPeersCount5 *int32
	FLaunchMsgId6          int32
	FWinnersCount7         int32
	FUnclaimedCount8       int32
	FWinners9              []int64
	FMonths10              *int32
	FStars11               *int64
	FPrizeDescription12    *core.String
	FUntilDate13           int32
}

func (*ConstructorMessageMediaGiveawayResults_CEAA3EA1) TLID() uint32 { return 0xceaa3ea1 }
func (*ConstructorMessageMediaGiveawayResults_CEAA3EA1) TLName() string {
	return "messageMediaGiveawayResults"
}
func (*ConstructorMessageMediaGiveawayResults_CEAA3EA1) isBoxedMessageMedia() {}
func NewConstructorMessageMediaGiveawayResults_CEAA3EA1() *ConstructorMessageMediaGiveawayResults_CEAA3EA1 {
	return &ConstructorMessageMediaGiveawayResults_CEAA3EA1{}
}

type ConstructorMessageMediaInvoice_F6A548D3 struct {
	FFlags1                    uint32
	FShippingAddressRequested2 bool
	FTest3                     bool
	FTitle4                    core.String
	FDescription5              core.String
	FPhoto6                    core.Value
	FReceiptMsgId7             *int32
	FCurrency8                 core.String
	FTotalAmount9              int64
	FStartParam10              core.String
	FExtendedMedia11           core.Value
}

func (*ConstructorMessageMediaInvoice_F6A548D3) TLID() uint32         { return 0xf6a548d3 }
func (*ConstructorMessageMediaInvoice_F6A548D3) TLName() string       { return "messageMediaInvoice" }
func (*ConstructorMessageMediaInvoice_F6A548D3) isBoxedMessageMedia() {}
func NewConstructorMessageMediaInvoice_F6A548D3() *ConstructorMessageMediaInvoice_F6A548D3 {
	return &ConstructorMessageMediaInvoice_F6A548D3{}
}

type ConstructorMessageMediaPaidMedia_A8852491 struct {
	FStarsAmount1   int64
	FExtendedMedia2 []core.Value
}

func (*ConstructorMessageMediaPaidMedia_A8852491) TLID() uint32         { return 0xa8852491 }
func (*ConstructorMessageMediaPaidMedia_A8852491) TLName() string       { return "messageMediaPaidMedia" }
func (*ConstructorMessageMediaPaidMedia_A8852491) isBoxedMessageMedia() {}
func NewConstructorMessageMediaPaidMedia_A8852491() *ConstructorMessageMediaPaidMedia_A8852491 {
	return &ConstructorMessageMediaPaidMedia_A8852491{}
}

type ConstructorMessageMediaPhoto_E216EB63 struct {
	FFlags1      uint32
	FSpoiler2    bool
	FLivePhoto3  bool
	FPhoto4      core.Value
	FTtlSeconds5 *int32
	FVideo6      core.Value
}

func (*ConstructorMessageMediaPhoto_E216EB63) TLID() uint32         { return 0xe216eb63 }
func (*ConstructorMessageMediaPhoto_E216EB63) TLName() string       { return "messageMediaPhoto" }
func (*ConstructorMessageMediaPhoto_E216EB63) isBoxedMessageMedia() {}
func NewConstructorMessageMediaPhoto_E216EB63() *ConstructorMessageMediaPhoto_E216EB63 {
	return &ConstructorMessageMediaPhoto_E216EB63{}
}

type ConstructorMessageMediaPoll_773F4E66 struct {
	FFlags1         uint32
	FPoll2          core.Value
	FResults3       core.Value
	FAttachedMedia4 core.Value
}

func (*ConstructorMessageMediaPoll_773F4E66) TLID() uint32         { return 0x773f4e66 }
func (*ConstructorMessageMediaPoll_773F4E66) TLName() string       { return "messageMediaPoll" }
func (*ConstructorMessageMediaPoll_773F4E66) isBoxedMessageMedia() {}
func NewConstructorMessageMediaPoll_773F4E66() *ConstructorMessageMediaPoll_773F4E66 {
	return &ConstructorMessageMediaPoll_773F4E66{}
}

type ConstructorMessageMediaStory_68CB6283 struct {
	FFlags1      uint32
	FViaMention2 bool
	FPeer3       core.Value
	FId4         int32
	FStory5      core.Value
}

func (*ConstructorMessageMediaStory_68CB6283) TLID() uint32         { return 0x68cb6283 }
func (*ConstructorMessageMediaStory_68CB6283) TLName() string       { return "messageMediaStory" }
func (*ConstructorMessageMediaStory_68CB6283) isBoxedMessageMedia() {}
func NewConstructorMessageMediaStory_68CB6283() *ConstructorMessageMediaStory_68CB6283 {
	return &ConstructorMessageMediaStory_68CB6283{}
}

type ConstructorMessageMediaToDo_8A53B014 struct {
	FFlags1       uint32
	FTodo2        core.Value
	FCompletions3 *[]core.Value
}

func (*ConstructorMessageMediaToDo_8A53B014) TLID() uint32         { return 0x8a53b014 }
func (*ConstructorMessageMediaToDo_8A53B014) TLName() string       { return "messageMediaToDo" }
func (*ConstructorMessageMediaToDo_8A53B014) isBoxedMessageMedia() {}
func NewConstructorMessageMediaToDo_8A53B014() *ConstructorMessageMediaToDo_8A53B014 {
	return &ConstructorMessageMediaToDo_8A53B014{}
}

type ConstructorMessageMediaUnsupported_9F84F49E struct {
}

func (*ConstructorMessageMediaUnsupported_9F84F49E) TLID() uint32         { return 0x9f84f49e }
func (*ConstructorMessageMediaUnsupported_9F84F49E) TLName() string       { return "messageMediaUnsupported" }
func (*ConstructorMessageMediaUnsupported_9F84F49E) isBoxedMessageMedia() {}
func NewConstructorMessageMediaUnsupported_9F84F49E() *ConstructorMessageMediaUnsupported_9F84F49E {
	return &ConstructorMessageMediaUnsupported_9F84F49E{}
}

type ConstructorMessageMediaVenue_2EC0533F struct {
	FGeo1       core.Value
	FTitle2     core.String
	FAddress3   core.String
	FProvider4  core.String
	FVenueId5   core.String
	FVenueType6 core.String
}

func (*ConstructorMessageMediaVenue_2EC0533F) TLID() uint32         { return 0x2ec0533f }
func (*ConstructorMessageMediaVenue_2EC0533F) TLName() string       { return "messageMediaVenue" }
func (*ConstructorMessageMediaVenue_2EC0533F) isBoxedMessageMedia() {}
func NewConstructorMessageMediaVenue_2EC0533F() *ConstructorMessageMediaVenue_2EC0533F {
	return &ConstructorMessageMediaVenue_2EC0533F{}
}

type ConstructorMessageMediaVideoStream_CA5CAB89 struct {
	FFlags1      uint32
	FRtmpStream2 bool
	FCall3       core.Value
}

func (*ConstructorMessageMediaVideoStream_CA5CAB89) TLID() uint32         { return 0xca5cab89 }
func (*ConstructorMessageMediaVideoStream_CA5CAB89) TLName() string       { return "messageMediaVideoStream" }
func (*ConstructorMessageMediaVideoStream_CA5CAB89) isBoxedMessageMedia() {}
func NewConstructorMessageMediaVideoStream_CA5CAB89() *ConstructorMessageMediaVideoStream_CA5CAB89 {
	return &ConstructorMessageMediaVideoStream_CA5CAB89{}
}

type ConstructorMessageMediaWebPage_DDF10C3B struct {
	FFlags1           uint32
	FForceLargeMedia2 bool
	FForceSmallMedia3 bool
	FManual4          bool
	FSafe5            bool
	FWebpage6         core.Value
}

func (*ConstructorMessageMediaWebPage_DDF10C3B) TLID() uint32         { return 0xddf10c3b }
func (*ConstructorMessageMediaWebPage_DDF10C3B) TLName() string       { return "messageMediaWebPage" }
func (*ConstructorMessageMediaWebPage_DDF10C3B) isBoxedMessageMedia() {}
func NewConstructorMessageMediaWebPage_DDF10C3B() *ConstructorMessageMediaWebPage_DDF10C3B {
	return &ConstructorMessageMediaWebPage_DDF10C3B{}
}

type ConstructorMessageMediaWidget_2238F214 struct {
	FFlags1           uint32
	FIsCopy2          bool
	FCanQuery3        bool
	FBackgroundQuery4 bool
	FWidth5           int32
	FHeight6          int32
	FPayload7         core.Bytes
	FPublicData8      *core.String
	FPublicDataHash9  *int64
	FChatData10       *core.String
	FWidgetId11       *int64
}

func (*ConstructorMessageMediaWidget_2238F214) TLID() uint32         { return 0x2238f214 }
func (*ConstructorMessageMediaWidget_2238F214) TLName() string       { return "messageMediaWidget" }
func (*ConstructorMessageMediaWidget_2238F214) isBoxedMessageMedia() {}
func NewConstructorMessageMediaWidget_2238F214() *ConstructorMessageMediaWidget_2238F214 {
	return &ConstructorMessageMediaWidget_2238F214{}
}

type ConstructorPeerChannel_A2A5371E struct {
	FChannelId1 int64
}

func (*ConstructorPeerChannel_A2A5371E) TLID() uint32   { return 0xa2a5371e }
func (*ConstructorPeerChannel_A2A5371E) TLName() string { return "peerChannel" }
func (*ConstructorPeerChannel_A2A5371E) isBoxedPeer()   {}
func NewConstructorPeerChannel_A2A5371E() *ConstructorPeerChannel_A2A5371E {
	return &ConstructorPeerChannel_A2A5371E{}
}

type ConstructorPeerChat_36C6019A struct {
	FChatId1 int64
}

func (*ConstructorPeerChat_36C6019A) TLID() uint32   { return 0x36c6019a }
func (*ConstructorPeerChat_36C6019A) TLName() string { return "peerChat" }
func (*ConstructorPeerChat_36C6019A) isBoxedPeer()   {}
func NewConstructorPeerChat_36C6019A() *ConstructorPeerChat_36C6019A {
	return &ConstructorPeerChat_36C6019A{}
}

type ConstructorPeerUser_59511722 struct {
	FUserId1 int64
}

func (*ConstructorPeerUser_59511722) TLID() uint32   { return 0x59511722 }
func (*ConstructorPeerUser_59511722) TLName() string { return "peerUser" }
func (*ConstructorPeerUser_59511722) isBoxedPeer()   {}
func NewConstructorPeerUser_59511722() *ConstructorPeerUser_59511722 {
	return &ConstructorPeerUser_59511722{}
}

type ConstructorTrue_3FEDD339 struct {
}

func (*ConstructorTrue_3FEDD339) TLID() uint32               { return 0x3fedd339 }
func (*ConstructorTrue_3FEDD339) TLName() string             { return "true" }
func (*ConstructorTrue_3FEDD339) isBoxedTrue()               {}
func NewConstructorTrue_3FEDD339() *ConstructorTrue_3FEDD339 { return &ConstructorTrue_3FEDD339{} }

type ConstructorUser_B1B8CC83 struct {
	FFlags1                    uint32
	FSelf2                     bool
	FContact3                  bool
	FMutualContact4            bool
	FDeleted5                  bool
	FBot6                      bool
	FBotChatHistory7           bool
	FBotNochats8               bool
	FVerified9                 bool
	FRestricted10              bool
	FMin11                     bool
	FBotInlineGeo12            bool
	FSupport13                 bool
	FScam14                    bool
	FApplyMinPhoto15           bool
	FFake16                    bool
	FBotAttachMenu17           bool
	FPremium18                 bool
	FAttachMenuEnabled19       bool
	FFlags220                  uint32
	FBotCanEdit21              bool
	FCloseFriend22             bool
	FStoriesHidden23           bool
	FStoriesUnavailable24      bool
	FContactRequirePremium25   bool
	FBotBusiness26             bool
	FBotHasMainApp27           bool
	FBotForumView28            bool
	FBotForumCanManageTopics29 bool
	FBotCanManageBots30        bool
	FBotGuestchat31            bool
	FBotGuard32                bool
	FBotForumSidebar33         bool
	FId34                      int64
	FAccessHash35              *int64
	FFirstName36               *core.String
	FLastName37                *core.String
	FUsername38                *core.String
	FPhone39                   *core.String
	FPhoto40                   core.Value
	FStatus41                  core.Value
	FBotInfoVersion42          *int32
	FRestrictionReason43       *[]core.Value
	FBotInlinePlaceholder44    *core.String
	FLangCode45                *core.String
	FEmojiStatus46             core.Value
	FUsernames47               *[]core.Value
	FStoriesMaxId48            core.Value
	FColor49                   core.Value
	FProfileColor50            core.Value
	FBotActiveUsers51          *int32
	FBotVerificationIcon52     *int64
	FSendPaidMessagesStars53   *int64
	FLinkedCommunityId54       *int64
}

func (*ConstructorUser_B1B8CC83) TLID() uint32               { return 0xb1b8cc83 }
func (*ConstructorUser_B1B8CC83) TLName() string             { return "user" }
func (*ConstructorUser_B1B8CC83) isBoxedUser()               {}
func NewConstructorUser_B1B8CC83() *ConstructorUser_B1B8CC83 { return &ConstructorUser_B1B8CC83{} }

type ConstructorUserEmpty_D3BC4B7A struct {
	FId1 int64
}

func (*ConstructorUserEmpty_D3BC4B7A) TLID() uint32   { return 0xd3bc4b7a }
func (*ConstructorUserEmpty_D3BC4B7A) TLName() string { return "userEmpty" }
func (*ConstructorUserEmpty_D3BC4B7A) isBoxedUser()   {}
func NewConstructorUserEmpty_D3BC4B7A() *ConstructorUserEmpty_D3BC4B7A {
	return &ConstructorUserEmpty_D3BC4B7A{}
}

type ConstructorUserProfilePhoto_82D1F706 struct {
	FFlags1         uint32
	FHasVideo2      bool
	FPersonal3      bool
	FPhotoId4       int64
	FStrippedThumb5 *core.Bytes
	FDcId6          int32
}

func (*ConstructorUserProfilePhoto_82D1F706) TLID() uint32             { return 0x82d1f706 }
func (*ConstructorUserProfilePhoto_82D1F706) TLName() string           { return "userProfilePhoto" }
func (*ConstructorUserProfilePhoto_82D1F706) isBoxedUserProfilePhoto() {}
func NewConstructorUserProfilePhoto_82D1F706() *ConstructorUserProfilePhoto_82D1F706 {
	return &ConstructorUserProfilePhoto_82D1F706{}
}

type ConstructorUserProfilePhotoEmpty_4F11BAE1 struct {
}

func (*ConstructorUserProfilePhotoEmpty_4F11BAE1) TLID() uint32             { return 0x4f11bae1 }
func (*ConstructorUserProfilePhotoEmpty_4F11BAE1) TLName() string           { return "userProfilePhotoEmpty" }
func (*ConstructorUserProfilePhotoEmpty_4F11BAE1) isBoxedUserProfilePhoto() {}
func NewConstructorUserProfilePhotoEmpty_4F11BAE1() *ConstructorUserProfilePhotoEmpty_4F11BAE1 {
	return &ConstructorUserProfilePhotoEmpty_4F11BAE1{}
}

type ConstructorUserStatusEmpty_09D05049 struct {
}

func (*ConstructorUserStatusEmpty_09D05049) TLID() uint32       { return 0x09d05049 }
func (*ConstructorUserStatusEmpty_09D05049) TLName() string     { return "userStatusEmpty" }
func (*ConstructorUserStatusEmpty_09D05049) isBoxedUserStatus() {}
func NewConstructorUserStatusEmpty_09D05049() *ConstructorUserStatusEmpty_09D05049 {
	return &ConstructorUserStatusEmpty_09D05049{}
}

type ConstructorUserStatusLastMonth_65899777 struct {
	FFlags1 uint32
	FByMe2  bool
}

func (*ConstructorUserStatusLastMonth_65899777) TLID() uint32       { return 0x65899777 }
func (*ConstructorUserStatusLastMonth_65899777) TLName() string     { return "userStatusLastMonth" }
func (*ConstructorUserStatusLastMonth_65899777) isBoxedUserStatus() {}
func NewConstructorUserStatusLastMonth_65899777() *ConstructorUserStatusLastMonth_65899777 {
	return &ConstructorUserStatusLastMonth_65899777{}
}

type ConstructorUserStatusLastWeek_541A1D1A struct {
	FFlags1 uint32
	FByMe2  bool
}

func (*ConstructorUserStatusLastWeek_541A1D1A) TLID() uint32       { return 0x541a1d1a }
func (*ConstructorUserStatusLastWeek_541A1D1A) TLName() string     { return "userStatusLastWeek" }
func (*ConstructorUserStatusLastWeek_541A1D1A) isBoxedUserStatus() {}
func NewConstructorUserStatusLastWeek_541A1D1A() *ConstructorUserStatusLastWeek_541A1D1A {
	return &ConstructorUserStatusLastWeek_541A1D1A{}
}

type ConstructorUserStatusOffline_008C703F struct {
	FWasOnline1 int32
}

func (*ConstructorUserStatusOffline_008C703F) TLID() uint32       { return 0x008c703f }
func (*ConstructorUserStatusOffline_008C703F) TLName() string     { return "userStatusOffline" }
func (*ConstructorUserStatusOffline_008C703F) isBoxedUserStatus() {}
func NewConstructorUserStatusOffline_008C703F() *ConstructorUserStatusOffline_008C703F {
	return &ConstructorUserStatusOffline_008C703F{}
}

type ConstructorUserStatusOnline_EDB93949 struct {
	FExpires1 int32
}

func (*ConstructorUserStatusOnline_EDB93949) TLID() uint32       { return 0xedb93949 }
func (*ConstructorUserStatusOnline_EDB93949) TLName() string     { return "userStatusOnline" }
func (*ConstructorUserStatusOnline_EDB93949) isBoxedUserStatus() {}
func NewConstructorUserStatusOnline_EDB93949() *ConstructorUserStatusOnline_EDB93949 {
	return &ConstructorUserStatusOnline_EDB93949{}
}

type ConstructorUserStatusRecently_7B197DC8 struct {
	FFlags1 uint32
	FByMe2  bool
}

func (*ConstructorUserStatusRecently_7B197DC8) TLID() uint32       { return 0x7b197dc8 }
func (*ConstructorUserStatusRecently_7B197DC8) TLName() string     { return "userStatusRecently" }
func (*ConstructorUserStatusRecently_7B197DC8) isBoxedUserStatus() {}
func NewConstructorUserStatusRecently_7B197DC8() *ConstructorUserStatusRecently_7B197DC8 {
	return &ConstructorUserStatusRecently_7B197DC8{}
}

type ConstructorVector_1CB5C415 struct {
}

func (*ConstructorVector_1CB5C415) TLID() uint32    { return 0x1cb5c415 }
func (*ConstructorVector_1CB5C415) TLName() string  { return "vector" }
func (*ConstructorVector_1CB5C415) isBoxedVectorT() {}
func NewConstructorVector_1CB5C415() *ConstructorVector_1CB5C415 {
	return &ConstructorVector_1CB5C415{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "accessPointRule", Constructor: 0x4679b65f, Result: "AccessPointRule", Function: false, Fields: []core.Field{{Name: "phone_prefix_rules", Type: "string", Flag: -1, Index: 0}, {Name: "dc_id", Type: "int", Flag: -1, Index: 1}, {Name: "ips", Type: "vector<IpPort>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorAccessPointRule_4679B65F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "boolFalse", Constructor: 0xbc799737, Result: "Bool", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBoolFalse_BC799737{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "boolTrue", Constructor: 0x997275b5, Result: "Bool", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBoolTrue_997275B5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channel", Constructor: 0x7ad15240, Result: "Chat", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "creator", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "left", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "broadcast", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "verified", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "megagroup", Type: "flags.8?true", Flag: 8, Index: 5}, {Name: "restricted", Type: "flags.9?true", Flag: 9, Index: 6}, {Name: "signatures", Type: "flags.11?true", Flag: 11, Index: 7}, {Name: "min", Type: "flags.12?true", Flag: 12, Index: 8}, {Name: "scam", Type: "flags.19?true", Flag: 19, Index: 9}, {Name: "has_link", Type: "flags.20?true", Flag: 20, Index: 10}, {Name: "has_geo", Type: "flags.21?true", Flag: 21, Index: 11}, {Name: "slowmode_enabled", Type: "flags.22?true", Flag: 22, Index: 12}, {Name: "call_active", Type: "flags.23?true", Flag: 23, Index: 13}, {Name: "call_not_empty", Type: "flags.24?true", Flag: 24, Index: 14}, {Name: "fake", Type: "flags.25?true", Flag: 25, Index: 15}, {Name: "gigagroup", Type: "flags.26?true", Flag: 26, Index: 16}, {Name: "noforwards", Type: "flags.27?true", Flag: 27, Index: 17}, {Name: "join_to_send", Type: "flags.28?true", Flag: 28, Index: 18}, {Name: "join_request", Type: "flags.29?true", Flag: 29, Index: 19}, {Name: "forum", Type: "flags.30?true", Flag: 30, Index: 20}, {Name: "flags2", Type: "#", Flag: -1, Index: 21}, {Name: "stories_hidden", Type: "flags2.1?true", Flag: 1, Index: 22}, {Name: "stories_hidden_min", Type: "flags2.2?true", Flag: 2, Index: 23}, {Name: "stories_unavailable", Type: "flags2.3?true", Flag: 3, Index: 24}, {Name: "signature_profiles", Type: "flags2.12?true", Flag: 12, Index: 25}, {Name: "autotranslation", Type: "flags2.15?true", Flag: 15, Index: 26}, {Name: "broadcast_messages_allowed", Type: "flags2.16?true", Flag: 16, Index: 27}, {Name: "monoforum", Type: "flags2.17?true", Flag: 17, Index: 28}, {Name: "forum_tabs", Type: "flags2.19?true", Flag: 19, Index: 29}, {Name: "in_news", Type: "flags2.21?true", Flag: 21, Index: 30}, {Name: "forum_sidebar", Type: "flags2.23?true", Flag: 23, Index: 31}, {Name: "id", Type: "long", Flag: -1, Index: 32}, {Name: "access_hash", Type: "flags.13?long", Flag: 13, Index: 33}, {Name: "title", Type: "string", Flag: -1, Index: 34}, {Name: "username", Type: "flags.6?string", Flag: 6, Index: 35}, {Name: "photo", Type: "ChatPhoto", Flag: -1, Index: 36}, {Name: "date", Type: "int", Flag: -1, Index: 37}, {Name: "restriction_reason", Type: "flags.9?Vector<RestrictionReason>", Flag: 9, Index: 38}, {Name: "admin_rights", Type: "flags.14?ChatAdminRights", Flag: 14, Index: 39}, {Name: "banned_rights", Type: "flags.15?ChatBannedRights", Flag: 15, Index: 40}, {Name: "default_banned_rights", Type: "flags.18?ChatBannedRights", Flag: 18, Index: 41}, {Name: "participants_count", Type: "flags.17?int", Flag: 17, Index: 42}, {Name: "usernames", Type: "flags2.0?Vector<Username>", Flag: 0, Index: 43}, {Name: "stories_max_id", Type: "flags2.4?RecentStory", Flag: 4, Index: 44}, {Name: "color", Type: "flags2.7?PeerColor", Flag: 7, Index: 45}, {Name: "profile_color", Type: "flags2.8?PeerColor", Flag: 8, Index: 46}, {Name: "emoji_status", Type: "flags2.9?EmojiStatus", Flag: 9, Index: 47}, {Name: "level", Type: "flags2.10?int", Flag: 10, Index: 48}, {Name: "subscription_until_date", Type: "flags2.11?int", Flag: 11, Index: 49}, {Name: "bot_verification_icon", Type: "flags2.13?long", Flag: 13, Index: 50}, {Name: "send_paid_messages_stars", Type: "flags2.14?long", Flag: 14, Index: 51}, {Name: "linked_monoforum_id", Type: "flags2.18?long", Flag: 18, Index: 52}, {Name: "linked_community_id", Type: "flags2.20?long", Flag: 20, Index: 53}, {Name: "pinned_msg_id", Type: "flags2.22?int", Flag: 22, Index: 54}}}, func() core.Value { return &ConstructorChannel_7AD15240{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelForbidden", Constructor: 0x17d493d5, Result: "Chat", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "broadcast", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "megagroup", Type: "flags.8?true", Flag: 8, Index: 2}, {Name: "monoforum", Type: "flags.10?true", Flag: 10, Index: 3}, {Name: "id", Type: "long", Flag: -1, Index: 4}, {Name: "access_hash", Type: "long", Flag: -1, Index: 5}, {Name: "title", Type: "string", Flag: -1, Index: 6}, {Name: "until_date", Type: "flags.16?int", Flag: 16, Index: 7}}}, func() core.Value { return &ConstructorChannelForbidden_17D493D5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelFull", Constructor: 0xc4c4dd40, Result: "ChatFull", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_view_participants", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "can_set_username", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "can_set_stickers", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "hidden_prehistory", Type: "flags.10?true", Flag: 10, Index: 4}, {Name: "can_set_location", Type: "flags.16?true", Flag: 16, Index: 5}, {Name: "has_scheduled", Type: "flags.19?true", Flag: 19, Index: 6}, {Name: "can_view_stats", Type: "flags.20?true", Flag: 20, Index: 7}, {Name: "blocked", Type: "flags.22?true", Flag: 22, Index: 8}, {Name: "flags2", Type: "#", Flag: -1, Index: 9}, {Name: "can_delete_channel", Type: "flags2.0?true", Flag: 0, Index: 10}, {Name: "antispam", Type: "flags2.1?true", Flag: 1, Index: 11}, {Name: "participants_hidden", Type: "flags2.2?true", Flag: 2, Index: 12}, {Name: "translations_disabled", Type: "flags2.3?true", Flag: 3, Index: 13}, {Name: "stories_pinned_available", Type: "flags2.5?true", Flag: 5, Index: 14}, {Name: "view_forum_as_messages", Type: "flags2.6?true", Flag: 6, Index: 15}, {Name: "restricted_sponsored", Type: "flags2.11?true", Flag: 11, Index: 16}, {Name: "can_view_revenue", Type: "flags2.12?true", Flag: 12, Index: 17}, {Name: "paid_media_allowed", Type: "flags2.14?true", Flag: 14, Index: 18}, {Name: "can_view_stars_revenue", Type: "flags2.15?true", Flag: 15, Index: 19}, {Name: "paid_reactions_available", Type: "flags2.16?true", Flag: 16, Index: 20}, {Name: "stargifts_available", Type: "flags2.19?true", Flag: 19, Index: 21}, {Name: "paid_messages_available", Type: "flags2.20?true", Flag: 20, Index: 22}, {Name: "has_welcome_messages", Type: "flags2.24?true", Flag: 24, Index: 23}, {Name: "id", Type: "long", Flag: -1, Index: 24}, {Name: "about", Type: "string", Flag: -1, Index: 25}, {Name: "participants_count", Type: "flags.0?int", Flag: 0, Index: 26}, {Name: "admins_count", Type: "flags.1?int", Flag: 1, Index: 27}, {Name: "kicked_count", Type: "flags.2?int", Flag: 2, Index: 28}, {Name: "banned_count", Type: "flags.2?int", Flag: 2, Index: 29}, {Name: "online_count", Type: "flags.13?int", Flag: 13, Index: 30}, {Name: "read_inbox_max_id", Type: "int", Flag: -1, Index: 31}, {Name: "read_outbox_max_id", Type: "int", Flag: -1, Index: 32}, {Name: "unread_count", Type: "int", Flag: -1, Index: 33}, {Name: "chat_photo", Type: "Photo", Flag: -1, Index: 34}, {Name: "notify_settings", Type: "PeerNotifySettings", Flag: -1, Index: 35}, {Name: "exported_invite", Type: "flags.23?ExportedChatInvite", Flag: 23, Index: 36}, {Name: "bot_info", Type: "Vector<BotInfo>", Flag: -1, Index: 37}, {Name: "migrated_from_chat_id", Type: "flags.4?long", Flag: 4, Index: 38}, {Name: "migrated_from_max_id", Type: "flags.4?int", Flag: 4, Index: 39}, {Name: "pinned_msg_id", Type: "flags.5?int", Flag: 5, Index: 40}, {Name: "stickerset", Type: "flags.8?StickerSet", Flag: 8, Index: 41}, {Name: "available_min_id", Type: "flags.9?int", Flag: 9, Index: 42}, {Name: "folder_id", Type: "flags.11?int", Flag: 11, Index: 43}, {Name: "linked_chat_id", Type: "flags.14?long", Flag: 14, Index: 44}, {Name: "location", Type: "flags.15?ChannelLocation", Flag: 15, Index: 45}, {Name: "slowmode_seconds", Type: "flags.17?int", Flag: 17, Index: 46}, {Name: "slowmode_next_send_date", Type: "flags.18?int", Flag: 18, Index: 47}, {Name: "stats_dc", Type: "flags.12?int", Flag: 12, Index: 48}, {Name: "pts", Type: "int", Flag: -1, Index: 49}, {Name: "call", Type: "flags.21?InputGroupCall", Flag: 21, Index: 50}, {Name: "ttl_period", Type: "flags.24?int", Flag: 24, Index: 51}, {Name: "pending_suggestions", Type: "flags.25?Vector<string>", Flag: 25, Index: 52}, {Name: "groupcall_default_join_as", Type: "flags.26?Peer", Flag: 26, Index: 53}, {Name: "theme_emoticon", Type: "flags.27?string", Flag: 27, Index: 54}, {Name: "requests_pending", Type: "flags.28?int", Flag: 28, Index: 55}, {Name: "recent_requesters", Type: "flags.28?Vector<long>", Flag: 28, Index: 56}, {Name: "default_send_as", Type: "flags.29?Peer", Flag: 29, Index: 57}, {Name: "available_reactions", Type: "flags.30?ChatReactions", Flag: 30, Index: 58}, {Name: "reactions_limit", Type: "flags2.13?int", Flag: 13, Index: 59}, {Name: "stories", Type: "flags2.4?PeerStories", Flag: 4, Index: 60}, {Name: "wallpaper", Type: "flags2.7?WallPaper", Flag: 7, Index: 61}, {Name: "boosts_applied", Type: "flags2.8?int", Flag: 8, Index: 62}, {Name: "boosts_unrestrict", Type: "flags2.9?int", Flag: 9, Index: 63}, {Name: "emojiset", Type: "flags2.10?StickerSet", Flag: 10, Index: 64}, {Name: "bot_verification", Type: "flags2.17?BotVerification", Flag: 17, Index: 65}, {Name: "stargifts_count", Type: "flags2.18?int", Flag: 18, Index: 66}, {Name: "send_paid_messages_stars", Type: "flags2.21?long", Flag: 21, Index: 67}, {Name: "main_tab", Type: "flags2.22?ProfileTab", Flag: 22, Index: 68}, {Name: "guard_bot_id", Type: "flags2.23?long", Flag: 23, Index: 69}, {Name: "share_theme", Type: "flags2.25?ShareTheme", Flag: 25, Index: 70}}}, func() core.Value { return &ConstructorChannelFull_C4C4DD40{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chat", Constructor: 0x41cbf256, Result: "Chat", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "creator", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "left", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "deactivated", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "call_active", Type: "flags.23?true", Flag: 23, Index: 4}, {Name: "call_not_empty", Type: "flags.24?true", Flag: 24, Index: 5}, {Name: "noforwards", Type: "flags.25?true", Flag: 25, Index: 6}, {Name: "id", Type: "long", Flag: -1, Index: 7}, {Name: "title", Type: "string", Flag: -1, Index: 8}, {Name: "photo", Type: "ChatPhoto", Flag: -1, Index: 9}, {Name: "participants_count", Type: "int", Flag: -1, Index: 10}, {Name: "date", Type: "int", Flag: -1, Index: 11}, {Name: "version", Type: "int", Flag: -1, Index: 12}, {Name: "migrated_to", Type: "flags.6?InputChannel", Flag: 6, Index: 13}, {Name: "admin_rights", Type: "flags.14?ChatAdminRights", Flag: 14, Index: 14}, {Name: "default_banned_rights", Type: "flags.18?ChatBannedRights", Flag: 18, Index: 15}}}, func() core.Value { return &ConstructorChat_41CBF256{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatEmpty", Constructor: 0x29562865, Result: "Chat", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChatEmpty_29562865{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatForbidden", Constructor: 0x6592a1a7, Result: "Chat", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChatForbidden_6592A1A7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatFull", Constructor: 0x2633421b, Result: "ChatFull", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_set_username", Type: "flags.7?true", Flag: 7, Index: 1}, {Name: "has_scheduled", Type: "flags.8?true", Flag: 8, Index: 2}, {Name: "translations_disabled", Type: "flags.19?true", Flag: 19, Index: 3}, {Name: "has_welcome_messages", Type: "flags.21?true", Flag: 21, Index: 4}, {Name: "id", Type: "long", Flag: -1, Index: 5}, {Name: "about", Type: "string", Flag: -1, Index: 6}, {Name: "participants", Type: "ChatParticipants", Flag: -1, Index: 7}, {Name: "chat_photo", Type: "flags.2?Photo", Flag: 2, Index: 8}, {Name: "notify_settings", Type: "PeerNotifySettings", Flag: -1, Index: 9}, {Name: "exported_invite", Type: "flags.13?ExportedChatInvite", Flag: 13, Index: 10}, {Name: "bot_info", Type: "flags.3?Vector<BotInfo>", Flag: 3, Index: 11}, {Name: "pinned_msg_id", Type: "flags.6?int", Flag: 6, Index: 12}, {Name: "folder_id", Type: "flags.11?int", Flag: 11, Index: 13}, {Name: "call", Type: "flags.12?InputGroupCall", Flag: 12, Index: 14}, {Name: "ttl_period", Type: "flags.14?int", Flag: 14, Index: 15}, {Name: "groupcall_default_join_as", Type: "flags.15?Peer", Flag: 15, Index: 16}, {Name: "theme_emoticon", Type: "flags.16?string", Flag: 16, Index: 17}, {Name: "requests_pending", Type: "flags.17?int", Flag: 17, Index: 18}, {Name: "recent_requesters", Type: "flags.17?Vector<long>", Flag: 17, Index: 19}, {Name: "available_reactions", Type: "flags.18?ChatReactions", Flag: 18, Index: 20}, {Name: "reactions_limit", Type: "flags.20?int", Flag: 20, Index: 21}}}, func() core.Value { return &ConstructorChatFull_2633421B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatParticipant", Constructor: 0x38e79fde, Result: "ChatParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "inviter_id", Type: "long", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "rank", Type: "flags.0?string", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorChatParticipant_38E79FDE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatParticipantAdmin", Constructor: 0x0360d5d2, Result: "ChatParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "inviter_id", Type: "long", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "rank", Type: "flags.0?string", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorChatParticipantAdmin_0360D5D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatParticipantCreator", Constructor: 0xe1f867b8, Result: "ChatParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "rank", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorChatParticipantCreator_E1F867B8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatParticipants", Constructor: 0x3cbc93f8, Result: "ChatParticipants", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "participants", Type: "Vector<ChatParticipant>", Flag: -1, Index: 1}, {Name: "version", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChatParticipants_3CBC93F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatParticipantsForbidden", Constructor: 0x8763d3e1, Result: "ChatParticipants", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "chat_id", Type: "long", Flag: -1, Index: 1}, {Name: "self_participant", Type: "flags.0?ChatParticipant", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorChatParticipantsForbidden_8763D3E1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatPhoto", Constructor: 0x1c6e1c11, Result: "ChatPhoto", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_video", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "photo_id", Type: "long", Flag: -1, Index: 2}, {Name: "stripped_thumb", Type: "flags.1?bytes", Flag: 1, Index: 3}, {Name: "dc_id", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorChatPhoto_1C6E1C11{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatPhotoEmpty", Constructor: 0x37c1011c, Result: "ChatPhoto", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChatPhotoEmpty_37C1011C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "community", Constructor: 0x65efe954, Result: "Chat", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "creator", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "left", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "min", Type: "flags.12?true", Flag: 12, Index: 3}, {Name: "flags2", Type: "#", Flag: -1, Index: 4}, {Name: "collapsed_in_dialogs", Type: "flags2.20?true", Flag: 20, Index: 5}, {Name: "id", Type: "long", Flag: -1, Index: 6}, {Name: "access_hash", Type: "flags.13?long", Flag: 13, Index: 7}, {Name: "title", Type: "string", Flag: -1, Index: 8}, {Name: "photo", Type: "ChatPhoto", Flag: -1, Index: 9}, {Name: "date", Type: "int", Flag: -1, Index: 10}, {Name: "admin_rights", Type: "flags.14?ChatAdminRights", Flag: 14, Index: 11}, {Name: "default_banned_rights", Type: "flags.18?ChatBannedRights", Flag: 18, Index: 12}}}, func() core.Value { return &ConstructorCommunity_65EFE954{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communityForbidden", Constructor: 0xfd3cdab8, Result: "Chat", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "long", Flag: -1, Index: 1}, {Name: "access_hash", Type: "flags.13?long", Flag: 13, Index: 2}, {Name: "title", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorCommunityForbidden_FD3CDAB8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "communityFull", Constructor: 0xcbb7a507, Result: "ChatFull", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "long", Flag: -1, Index: 1}, {Name: "about", Type: "string", Flag: -1, Index: 2}, {Name: "chat_photo", Type: "Photo", Flag: -1, Index: 3}, {Name: "linked_peers", Type: "Vector<CommunityPeer>", Flag: -1, Index: 4}, {Name: "admins_count", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "kicked_count", Type: "flags.2?int", Flag: 2, Index: 6}, {Name: "peer_link_requests_pending", Type: "flags.0?int", Flag: 0, Index: 7}}}, func() core.Value { return &ConstructorCommunityFull_CBB7A507{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "error", Constructor: 0xc4b9f9bb, Result: "Error", Function: false, Fields: []core.Field{{Name: "code", Type: "int", Flag: -1, Index: 0}, {Name: "text", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorError_C4B9F9BB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChatPhoto", Constructor: 0x8953ad37, Result: "InputChatPhoto", Function: false, Fields: []core.Field{{Name: "id", Type: "InputPhoto", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputChatPhoto_8953AD37{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChatPhotoEmpty", Constructor: 0x1ca48f57, Result: "InputChatPhoto", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputChatPhotoEmpty_1CA48F57{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChatUploadedPhoto", Constructor: 0xbdcdaec0, Result: "InputChatPhoto", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "file", Type: "flags.0?InputFile", Flag: 0, Index: 1}, {Name: "video", Type: "flags.1?InputFile", Flag: 1, Index: 2}, {Name: "video_start_ts", Type: "flags.2?double", Flag: 2, Index: 3}, {Name: "video_emoji_markup", Type: "flags.3?VideoSize", Flag: 3, Index: 4}}}, func() core.Value { return &ConstructorInputChatUploadedPhoto_BDCDAEC0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputDocumentFileLocation", Constructor: 0xbad07584, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 2}, {Name: "thumb_size", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputDocumentFileLocation_BAD07584{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputEncryptedFileLocation", Constructor: 0xf5235d55, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputEncryptedFileLocation_F5235D55{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputFile", Constructor: 0xf52ff27f, Result: "InputFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "parts", Type: "int", Flag: -1, Index: 1}, {Name: "name", Type: "string", Flag: -1, Index: 2}, {Name: "md5_checksum", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputFile_F52FF27F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputFileBig", Constructor: 0xfa4f0bb5, Result: "InputFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "parts", Type: "int", Flag: -1, Index: 1}, {Name: "name", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputFileBig_FA4F0BB5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputFileLocation", Constructor: 0xdfdaabe1, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "volume_id", Type: "long", Flag: -1, Index: 0}, {Name: "local_id", Type: "int", Flag: -1, Index: 1}, {Name: "secret", Type: "long", Flag: -1, Index: 2}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputFileLocation_DFDAABE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputFileStoryDocument", Constructor: 0x62dc8b48, Result: "InputFile", Function: false, Fields: []core.Field{{Name: "id", Type: "InputDocument", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputFileStoryDocument_62DC8B48{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputGeoPoint", Constructor: 0x48222faf, Result: "InputGeoPoint", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "lat", Type: "double", Flag: -1, Index: 1}, {Name: "long", Type: "double", Flag: -1, Index: 2}, {Name: "accuracy_radius", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorInputGeoPoint_48222FAF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputGeoPointEmpty", Constructor: 0xe4c123d6, Result: "InputGeoPoint", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputGeoPointEmpty_E4C123D6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputGroupCallStream", Constructor: 0x0598a92a, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 1}, {Name: "time_ms", Type: "long", Flag: -1, Index: 2}, {Name: "scale", Type: "int", Flag: -1, Index: 3}, {Name: "video_channel", Type: "flags.0?int", Flag: 0, Index: 4}, {Name: "video_quality", Type: "flags.0?int", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorInputGroupCallStream_0598A92A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaContact", Constructor: 0xf8ab7dfb, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "first_name", Type: "string", Flag: -1, Index: 1}, {Name: "last_name", Type: "string", Flag: -1, Index: 2}, {Name: "vcard", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputMediaContact_F8AB7DFB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaDice", Constructor: 0xe66fbf7b, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputMediaDice_E66FBF7B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaDocument", Constructor: 0xa8763ab5, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "spoiler", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "id", Type: "InputDocument", Flag: -1, Index: 2}, {Name: "video_cover", Type: "flags.3?InputPhoto", Flag: 3, Index: 3}, {Name: "video_timestamp", Type: "flags.4?int", Flag: 4, Index: 4}, {Name: "ttl_seconds", Type: "flags.0?int", Flag: 0, Index: 5}, {Name: "query", Type: "flags.1?string", Flag: 1, Index: 6}}}, func() core.Value { return &ConstructorInputMediaDocument_A8763AB5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaDocumentExternal", Constructor: 0x779600f9, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "spoiler", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "url", Type: "string", Flag: -1, Index: 2}, {Name: "ttl_seconds", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "video_cover", Type: "flags.2?InputPhoto", Flag: 2, Index: 4}, {Name: "video_timestamp", Type: "flags.3?int", Flag: 3, Index: 5}}}, func() core.Value { return &ConstructorInputMediaDocumentExternal_779600F9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaEmpty", Constructor: 0x9664f57f, Result: "InputMedia", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMediaEmpty_9664F57F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaGame", Constructor: 0xd33f43f3, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "id", Type: "InputGame", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputMediaGame_D33F43F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaGeoLive", Constructor: 0x971fa843, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stopped", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 2}, {Name: "heading", Type: "flags.2?int", Flag: 2, Index: 3}, {Name: "period", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "proximity_notification_radius", Type: "flags.3?int", Flag: 3, Index: 5}}}, func() core.Value { return &ConstructorInputMediaGeoLive_971FA843{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaGeoPoint", Constructor: 0xf9c44144, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputMediaGeoPoint_F9C44144{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaInvoice", Constructor: 0x405fef0d, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "description", Type: "string", Flag: -1, Index: 2}, {Name: "photo", Type: "flags.0?InputWebDocument", Flag: 0, Index: 3}, {Name: "invoice", Type: "Invoice", Flag: -1, Index: 4}, {Name: "payload", Type: "bytes", Flag: -1, Index: 5}, {Name: "provider", Type: "flags.3?string", Flag: 3, Index: 6}, {Name: "provider_data", Type: "DataJSON", Flag: -1, Index: 7}, {Name: "start_param", Type: "flags.1?string", Flag: 1, Index: 8}, {Name: "extended_media", Type: "flags.2?InputMedia", Flag: 2, Index: 9}}}, func() core.Value { return &ConstructorInputMediaInvoice_405FEF0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaPaidMedia", Constructor: 0xc4103386, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stars_amount", Type: "long", Flag: -1, Index: 1}, {Name: "extended_media", Type: "Vector<InputMedia>", Flag: -1, Index: 2}, {Name: "payload", Type: "flags.0?string", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorInputMediaPaidMedia_C4103386{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaPhoto", Constructor: 0xe3af4434, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "spoiler", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "live_photo", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "id", Type: "InputPhoto", Flag: -1, Index: 3}, {Name: "ttl_seconds", Type: "flags.0?int", Flag: 0, Index: 4}, {Name: "video", Type: "flags.2?InputDocument", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorInputMediaPhoto_E3AF4434{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaPhotoExternal", Constructor: 0xe5bbfe1a, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "spoiler", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "url", Type: "string", Flag: -1, Index: 2}, {Name: "ttl_seconds", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorInputMediaPhotoExternal_E5BBFE1A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaPoll", Constructor: 0x883a4108, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "poll", Type: "Poll", Flag: -1, Index: 1}, {Name: "correct_answers", Type: "flags.0?Vector<int>", Flag: 0, Index: 2}, {Name: "attached_media", Type: "flags.3?InputMedia", Flag: 3, Index: 3}, {Name: "solution", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "solution_entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 5}, {Name: "solution_media", Type: "flags.2?InputMedia", Flag: 2, Index: 6}}}, func() core.Value { return &ConstructorInputMediaPoll_883A4108{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaStakeDice", Constructor: 0xf3a9244a, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "game_hash", Type: "string", Flag: -1, Index: 0}, {Name: "ton_amount", Type: "long", Flag: -1, Index: 1}, {Name: "client_seed", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputMediaStakeDice_F3A9244A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaStory", Constructor: 0x89fdd778, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputMediaStory_89FDD778{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaTodo", Constructor: 0x9fc55fde, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "todo", Type: "TodoList", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputMediaTodo_9FC55FDE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaUploadedDocument", Constructor: 0x037c9330, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "nosound_video", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "force_file", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "spoiler", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "file", Type: "InputFile", Flag: -1, Index: 4}, {Name: "thumb", Type: "flags.2?InputFile", Flag: 2, Index: 5}, {Name: "mime_type", Type: "string", Flag: -1, Index: 6}, {Name: "attributes", Type: "Vector<DocumentAttribute>", Flag: -1, Index: 7}, {Name: "stickers", Type: "flags.0?Vector<InputDocument>", Flag: 0, Index: 8}, {Name: "video_cover", Type: "flags.6?InputPhoto", Flag: 6, Index: 9}, {Name: "video_timestamp", Type: "flags.7?int", Flag: 7, Index: 10}, {Name: "ttl_seconds", Type: "flags.1?int", Flag: 1, Index: 11}}}, func() core.Value { return &ConstructorInputMediaUploadedDocument_037C9330{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaUploadedPhoto", Constructor: 0x7d8375da, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "spoiler", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "live_photo", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "file", Type: "InputFile", Flag: -1, Index: 3}, {Name: "stickers", Type: "flags.0?Vector<InputDocument>", Flag: 0, Index: 4}, {Name: "ttl_seconds", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "video", Type: "flags.3?InputDocument", Flag: 3, Index: 6}}}, func() core.Value { return &ConstructorInputMediaUploadedPhoto_7D8375DA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaVenue", Constructor: 0xc13d1c11, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "address", Type: "string", Flag: -1, Index: 2}, {Name: "provider", Type: "string", Flag: -1, Index: 3}, {Name: "venue_id", Type: "string", Flag: -1, Index: 4}, {Name: "venue_type", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorInputMediaVenue_C13D1C11{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaWebPage", Constructor: 0xc21b8849, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force_large_media", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "force_small_media", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "optional", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "url", Type: "string", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorInputMediaWebPage_C21B8849{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaWidget", Constructor: 0x44f6c04e, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "allow_queries", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "shared_widget", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "width", Type: "int", Flag: -1, Index: 3}, {Name: "height", Type: "int", Flag: -1, Index: 4}, {Name: "html", Type: "string", Flag: -1, Index: 5}, {Name: "public_data", Type: "flags.2?string", Flag: 2, Index: 6}, {Name: "chat_data", Type: "flags.3?string", Flag: 3, Index: 7}}}, func() core.Value { return &ConstructorInputMediaWidget_44F6C04E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaWidgetId", Constructor: 0x7c855cb5, Result: "InputMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "widget_id", Type: "long", Flag: -1, Index: 1}, {Name: "chat_data", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorInputMediaWidgetId_7C855CB5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerChannel", Constructor: 0x27bcbbfc, Result: "InputPeer", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputPeerChannel_27BCBBFC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerChannelFromMessage", Constructor: 0xbd2a0840, Result: "InputPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "channel_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputPeerChannelFromMessage_BD2A0840{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerChat", Constructor: 0x35a95cb9, Result: "InputPeer", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPeerChat_35A95CB9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerEmpty", Constructor: 0x7f3b18ea, Result: "InputPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPeerEmpty_7F3B18EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerPhotoFileLocation", Constructor: 0x37257e99, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "big", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "photo_id", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputPeerPhotoFileLocation_37257E99{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerPhotoFileLocationLegacy", Constructor: 0x27d69997, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "big", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "volume_id", Type: "long", Flag: -1, Index: 3}, {Name: "local_id", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorInputPeerPhotoFileLocationLegacy_27D69997{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerSelf", Constructor: 0x7da07ec9, Result: "InputPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPeerSelf_7DA07EC9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerUser", Constructor: 0xdde8a54c, Result: "InputPeer", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputPeerUser_DDE8A54C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerUserFromMessage", Constructor: 0xa87b0a1c, Result: "InputPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputPeerUserFromMessage_A87B0A1C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPhoneContact", Constructor: 0x6a1dc4be, Result: "InputContact", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "client_id", Type: "long", Flag: -1, Index: 1}, {Name: "phone", Type: "string", Flag: -1, Index: 2}, {Name: "first_name", Type: "string", Flag: -1, Index: 3}, {Name: "last_name", Type: "string", Flag: -1, Index: 4}, {Name: "note", Type: "flags.0?TextWithEntities", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorInputPhoneContact_6A1DC4BE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPhoto", Constructor: 0x3bb3b94a, Result: "InputPhoto", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputPhoto_3BB3B94A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPhotoEmpty", Constructor: 0x1cd7bf0d, Result: "InputPhoto", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPhotoEmpty_1CD7BF0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPhotoFileLocation", Constructor: 0x40181ffe, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 2}, {Name: "thumb_size", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputPhotoFileLocation_40181FFE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPhotoLegacyFileLocation", Constructor: 0xd83466f3, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 2}, {Name: "volume_id", Type: "long", Flag: -1, Index: 3}, {Name: "local_id", Type: "int", Flag: -1, Index: 4}, {Name: "secret", Type: "long", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorInputPhotoLegacyFileLocation_D83466F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSecureFileLocation", Constructor: 0xcbc7ee28, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputSecureFileLocation_CBC7EE28{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetThumb", Constructor: 0x9d84f3db, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "thumb_version", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputStickerSetThumb_9D84F3DB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetThumbLegacy", Constructor: 0x0dbaeae9, Result: "InputFileLocation", Function: false, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "volume_id", Type: "long", Flag: -1, Index: 1}, {Name: "local_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputStickerSetThumbLegacy_0DBAEAE9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputTakeoutFileLocation", Constructor: 0x29be5899, Result: "InputFileLocation", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputTakeoutFileLocation_29BE5899{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputUser", Constructor: 0xf21158c6, Result: "InputUser", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputUser_F21158C6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputUserEmpty", Constructor: 0xb98886cf, Result: "InputUser", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputUserEmpty_B98886CF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputUserFromMessage", Constructor: 0x1da448e2, Result: "InputUser", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputUserFromMessage_1DA448E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputUserSelf", Constructor: 0xf7c1b13f, Result: "InputUser", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputUserSelf_F7C1B13F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "invokeWithApnsSecret", Constructor: 0x0dae54f8, Result: "X", Function: true, Fields: []core.Field{{Name: "nonce", Type: "string", Flag: -1, Index: 0}, {Name: "secret", Type: "string", Flag: -1, Index: 1}, {Name: "query", Type: "!X", Flag: -1, Index: 2}}}, func() core.Value { return &MethodInvokeWithApnsSecret_0DAE54F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "invokeWithBusinessConnection", Constructor: 0xdd289f8e, Result: "X", Function: true, Fields: []core.Field{{Name: "connection_id", Type: "string", Flag: -1, Index: 0}, {Name: "query", Type: "!X", Flag: -1, Index: 1}}}, func() core.Value { return &MethodInvokeWithBusinessConnection_DD289F8E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "invokeWithGooglePlayIntegrity", Constructor: 0x1df92984, Result: "X", Function: true, Fields: []core.Field{{Name: "nonce", Type: "string", Flag: -1, Index: 0}, {Name: "token", Type: "string", Flag: -1, Index: 1}, {Name: "query", Type: "!X", Flag: -1, Index: 2}}}, func() core.Value { return &MethodInvokeWithGooglePlayIntegrity_1DF92984{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "invokeWithReCaptcha", Constructor: 0xadbb0f94, Result: "X", Function: true, Fields: []core.Field{{Name: "token", Type: "string", Flag: -1, Index: 0}, {Name: "query", Type: "!X", Flag: -1, Index: 1}}}, func() core.Value { return &MethodInvokeWithReCaptcha_ADBB0F94{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ipPort", Constructor: 0xd433ad73, Result: "IpPort", Function: false, Fields: []core.Field{{Name: "ipv4", Type: "int", Flag: -1, Index: 0}, {Name: "port", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorIpPort_D433AD73{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "ipPortSecret", Constructor: 0x37982646, Result: "IpPort", Function: false, Fields: []core.Field{{Name: "ipv4", Type: "int", Flag: -1, Index: 0}, {Name: "port", Type: "int", Flag: -1, Index: 1}, {Name: "secret", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorIpPortSecret_37982646{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionBotAllowed", Constructor: 0xc516d679, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "attach_menu", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "from_request", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "domain", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "app", Type: "flags.2?BotApp", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorMessageActionBotAllowed_C516D679{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChannelCreate", Constructor: 0x95d2ac92, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChannelCreate_95D2AC92{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChannelMigrateFrom", Constructor: 0xea3948e9, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}, {Name: "chat_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionChannelMigrateFrom_EA3948E9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatAddUser", Constructor: 0x15cefd00, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "users", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChatAddUser_15CEFD00{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatCreate", Constructor: 0xbd47cbad, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<long>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionChatCreate_BD47CBAD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatDeletePhoto", Constructor: 0x95e3fbef, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionChatDeletePhoto_95E3FBEF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatDeleteUser", Constructor: 0xa43f30cc, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChatDeleteUser_A43F30CC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatEditPhoto", Constructor: 0x7fcb13a8, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "photo", Type: "Photo", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChatEditPhoto_7FCB13A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatEditTitle", Constructor: 0xb5a1ce5a, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChatEditTitle_B5A1CE5A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatJoinedByLink", Constructor: 0x031224c3, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "inviter_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChatJoinedByLink_031224C3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatJoinedByRequest", Constructor: 0xebbca3cb, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionChatJoinedByRequest_EBBCA3CB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatMigrateTo", Constructor: 0xe1037f92, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChatMigrateTo_E1037F92{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionContactSignUp", Constructor: 0xf3f25f76, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionContactSignUp_F3F25F76{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionCustomAction", Constructor: 0xfae69f56, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "message", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionCustomAction_FAE69F56{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionEmpty", Constructor: 0xb6aef7b0, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionEmpty_B6AEF7B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGameScore", Constructor: 0x92a72876, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "game_id", Type: "long", Flag: -1, Index: 0}, {Name: "score", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionGameScore_92A72876{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGeoProximityReached", Constructor: 0x98e0d697, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "from_id", Type: "Peer", Flag: -1, Index: 0}, {Name: "to_id", Type: "Peer", Flag: -1, Index: 1}, {Name: "distance", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageActionGeoProximityReached_98E0D697{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGiftCode", Constructor: 0x31c48347, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "via_giveaway", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "unclaimed", Type: "flags.5?true", Flag: 5, Index: 2}, {Name: "boost_peer", Type: "flags.1?Peer", Flag: 1, Index: 3}, {Name: "days", Type: "int", Flag: -1, Index: 4}, {Name: "slug", Type: "string", Flag: -1, Index: 5}, {Name: "currency", Type: "flags.2?string", Flag: 2, Index: 6}, {Name: "amount", Type: "flags.2?long", Flag: 2, Index: 7}, {Name: "crypto_currency", Type: "flags.3?string", Flag: 3, Index: 8}, {Name: "crypto_amount", Type: "flags.3?long", Flag: 3, Index: 9}, {Name: "message", Type: "flags.4?TextWithEntities", Flag: 4, Index: 10}}}, func() core.Value { return &ConstructorMessageActionGiftCode_31C48347{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGiftPremium", Constructor: 0x48e91302, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "currency", Type: "string", Flag: -1, Index: 1}, {Name: "amount", Type: "long", Flag: -1, Index: 2}, {Name: "days", Type: "int", Flag: -1, Index: 3}, {Name: "crypto_currency", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "crypto_amount", Type: "flags.0?long", Flag: 0, Index: 5}, {Name: "message", Type: "flags.1?TextWithEntities", Flag: 1, Index: 6}}}, func() core.Value { return &ConstructorMessageActionGiftPremium_48E91302{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGiveawayLaunch", Constructor: 0xa80f51e4, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stars", Type: "flags.0?long", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorMessageActionGiveawayLaunch_A80F51E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGiveawayResults", Constructor: 0x87e2f155, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stars", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "winners_count", Type: "int", Flag: -1, Index: 2}, {Name: "unclaimed_count", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessageActionGiveawayResults_87E2F155{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGroupCall", Constructor: 0x7a0d7f42, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 1}, {Name: "duration", Type: "flags.0?int", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorMessageActionGroupCall_7A0D7F42{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGroupCallScheduled", Constructor: 0xb3a07661, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "schedule_date", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionGroupCallScheduled_B3A07661{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionHistoryClear", Constructor: 0x9fbab604, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionHistoryClear_9FBAB604{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionInviteToGroupCall", Constructor: 0x502f92f7, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<long>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionInviteToGroupCall_502F92F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPaymentSent", Constructor: 0xc624b16e, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "recurring_init", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "recurring_used", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "currency", Type: "string", Flag: -1, Index: 3}, {Name: "total_amount", Type: "long", Flag: -1, Index: 4}, {Name: "invoice_slug", Type: "flags.0?string", Flag: 0, Index: 5}, {Name: "subscription_until_date", Type: "flags.4?int", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorMessageActionPaymentSent_C624B16E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPaymentSentMe", Constructor: 0xffa00ccc, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "recurring_init", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "recurring_used", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "currency", Type: "string", Flag: -1, Index: 3}, {Name: "total_amount", Type: "long", Flag: -1, Index: 4}, {Name: "payload", Type: "bytes", Flag: -1, Index: 5}, {Name: "info", Type: "flags.0?PaymentRequestedInfo", Flag: 0, Index: 6}, {Name: "shipping_option_id", Type: "flags.1?string", Flag: 1, Index: 7}, {Name: "charge", Type: "PaymentCharge", Flag: -1, Index: 8}, {Name: "subscription_until_date", Type: "flags.4?int", Flag: 4, Index: 9}}}, func() core.Value { return &ConstructorMessageActionPaymentSentMe_FFA00CCC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPhoneCall", Constructor: 0x80e11a7f, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "video", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "call_id", Type: "long", Flag: -1, Index: 2}, {Name: "reason", Type: "flags.0?PhoneCallDiscardReason", Flag: 0, Index: 3}, {Name: "duration", Type: "flags.1?int", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorMessageActionPhoneCall_80E11A7F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPinMessage", Constructor: 0x94bd38ed, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionPinMessage_94BD38ED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionRequestedPeer", Constructor: 0x31518e9b, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "button_id", Type: "int", Flag: -1, Index: 0}, {Name: "peers", Type: "Vector<Peer>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionRequestedPeer_31518E9B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionScreenshotTaken", Constructor: 0x4792929b, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionScreenshotTaken_4792929B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSecureValuesSent", Constructor: 0xd95c6154, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "types", Type: "Vector<SecureValueType>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionSecureValuesSent_D95C6154{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSecureValuesSentMe", Constructor: 0x1b287353, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "values", Type: "Vector<SecureValue>", Flag: -1, Index: 0}, {Name: "credentials", Type: "SecureCredentialsEncrypted", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionSecureValuesSentMe_1B287353{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSetChatTheme", Constructor: 0xb91bbd3a, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "theme", Type: "ChatTheme", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionSetChatTheme_B91BBD3A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSetChatWallPaper", Constructor: 0x5060a3f4, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "same", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "for_both", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "wallpaper", Type: "WallPaper", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessageActionSetChatWallPaper_5060A3F4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSetMessagesTTL", Constructor: 0x3c134d7b, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "period", Type: "int", Flag: -1, Index: 1}, {Name: "auto_setting_from", Type: "flags.0?long", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorMessageActionSetMessagesTTL_3C134D7B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSuggestProfilePhoto", Constructor: 0x57de635e, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "photo", Type: "Photo", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionSuggestProfilePhoto_57DE635E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionTopicCreate", Constructor: 0x0d999256, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title_missing", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "icon_color", Type: "int", Flag: -1, Index: 3}, {Name: "icon_emoji_id", Type: "flags.0?long", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorMessageActionTopicCreate_0D999256{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionTopicEdit", Constructor: 0xc0944820, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "icon_emoji_id", Type: "flags.1?long", Flag: 1, Index: 2}, {Name: "closed", Type: "flags.2?Bool", Flag: 2, Index: 3}, {Name: "hidden", Type: "flags.3?Bool", Flag: 3, Index: 4}}}, func() core.Value { return &ConstructorMessageActionTopicEdit_C0944820{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionWebViewDataSent", Constructor: 0xb4c38cb5, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "text", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionWebViewDataSent_B4C38CB5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionWebViewDataSentMe", Constructor: 0x47dd8079, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "text", Type: "string", Flag: -1, Index: 0}, {Name: "data", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionWebViewDataSentMe_47DD8079{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEmpty", Constructor: 0x90a6ca84, Result: "Message", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "peer_id", Type: "flags.0?Peer", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorMessageEmpty_90A6CA84{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaContact", Constructor: 0x70322949, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "first_name", Type: "string", Flag: -1, Index: 1}, {Name: "last_name", Type: "string", Flag: -1, Index: 2}, {Name: "vcard", Type: "string", Flag: -1, Index: 3}, {Name: "user_id", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorMessageMediaContact_70322949{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaDice", Constructor: 0x08cbec07, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "value", Type: "int", Flag: -1, Index: 1}, {Name: "emoticon", Type: "string", Flag: -1, Index: 2}, {Name: "game_outcome", Type: "flags.0?messages.EmojiGameOutcome", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorMessageMediaDice_08CBEC07{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaDocument", Constructor: 0x52d8ccd9, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "nopremium", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "spoiler", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "video", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "round", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "voice", Type: "flags.8?true", Flag: 8, Index: 5}, {Name: "document", Type: "flags.0?Document", Flag: 0, Index: 6}, {Name: "alt_documents", Type: "flags.5?Vector<Document>", Flag: 5, Index: 7}, {Name: "video_cover", Type: "flags.9?Photo", Flag: 9, Index: 8}, {Name: "video_timestamp", Type: "flags.10?int", Flag: 10, Index: 9}, {Name: "ttl_seconds", Type: "flags.2?int", Flag: 2, Index: 10}}}, func() core.Value { return &ConstructorMessageMediaDocument_52D8CCD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaEmpty", Constructor: 0x3ded6320, Result: "MessageMedia", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageMediaEmpty_3DED6320{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaGame", Constructor: 0xfdb19008, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "game", Type: "Game", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageMediaGame_FDB19008{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaGeo", Constructor: 0x56e0d474, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "geo", Type: "GeoPoint", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageMediaGeo_56E0D474{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaGeoLive", Constructor: 0xb940c666, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "geo", Type: "GeoPoint", Flag: -1, Index: 1}, {Name: "heading", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "period", Type: "int", Flag: -1, Index: 3}, {Name: "proximity_notification_radius", Type: "flags.1?int", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorMessageMediaGeoLive_B940C666{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaGiveaway", Constructor: 0xaa073beb, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "only_new_subscribers", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "winners_are_visible", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "channels", Type: "Vector<long>", Flag: -1, Index: 3}, {Name: "countries_iso2", Type: "flags.1?Vector<string>", Flag: 1, Index: 4}, {Name: "prize_description", Type: "flags.3?string", Flag: 3, Index: 5}, {Name: "quantity", Type: "int", Flag: -1, Index: 6}, {Name: "months", Type: "flags.4?int", Flag: 4, Index: 7}, {Name: "stars", Type: "flags.5?long", Flag: 5, Index: 8}, {Name: "until_date", Type: "int", Flag: -1, Index: 9}}}, func() core.Value { return &ConstructorMessageMediaGiveaway_AA073BEB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaGiveawayResults", Constructor: 0xceaa3ea1, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "only_new_subscribers", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "refunded", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "channel_id", Type: "long", Flag: -1, Index: 3}, {Name: "additional_peers_count", Type: "flags.3?int", Flag: 3, Index: 4}, {Name: "launch_msg_id", Type: "int", Flag: -1, Index: 5}, {Name: "winners_count", Type: "int", Flag: -1, Index: 6}, {Name: "unclaimed_count", Type: "int", Flag: -1, Index: 7}, {Name: "winners", Type: "Vector<long>", Flag: -1, Index: 8}, {Name: "months", Type: "flags.4?int", Flag: 4, Index: 9}, {Name: "stars", Type: "flags.5?long", Flag: 5, Index: 10}, {Name: "prize_description", Type: "flags.1?string", Flag: 1, Index: 11}, {Name: "until_date", Type: "int", Flag: -1, Index: 12}}}, func() core.Value { return &ConstructorMessageMediaGiveawayResults_CEAA3EA1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaInvoice", Constructor: 0xf6a548d3, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "shipping_address_requested", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "test", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "title", Type: "string", Flag: -1, Index: 3}, {Name: "description", Type: "string", Flag: -1, Index: 4}, {Name: "photo", Type: "flags.0?WebDocument", Flag: 0, Index: 5}, {Name: "receipt_msg_id", Type: "flags.2?int", Flag: 2, Index: 6}, {Name: "currency", Type: "string", Flag: -1, Index: 7}, {Name: "total_amount", Type: "long", Flag: -1, Index: 8}, {Name: "start_param", Type: "string", Flag: -1, Index: 9}, {Name: "extended_media", Type: "flags.4?MessageExtendedMedia", Flag: 4, Index: 10}}}, func() core.Value { return &ConstructorMessageMediaInvoice_F6A548D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaPaidMedia", Constructor: 0xa8852491, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "stars_amount", Type: "long", Flag: -1, Index: 0}, {Name: "extended_media", Type: "Vector<MessageExtendedMedia>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageMediaPaidMedia_A8852491{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaPhoto", Constructor: 0xe216eb63, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "spoiler", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "live_photo", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "photo", Type: "flags.0?Photo", Flag: 0, Index: 3}, {Name: "ttl_seconds", Type: "flags.2?int", Flag: 2, Index: 4}, {Name: "video", Type: "flags.4?Document", Flag: 4, Index: 5}}}, func() core.Value { return &ConstructorMessageMediaPhoto_E216EB63{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaPoll", Constructor: 0x773f4e66, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "poll", Type: "Poll", Flag: -1, Index: 1}, {Name: "results", Type: "PollResults", Flag: -1, Index: 2}, {Name: "attached_media", Type: "flags.0?MessageMedia", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorMessageMediaPoll_773F4E66{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaStory", Constructor: 0x68cb6283, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "via_mention", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "id", Type: "int", Flag: -1, Index: 3}, {Name: "story", Type: "flags.0?StoryItem", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorMessageMediaStory_68CB6283{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaToDo", Constructor: 0x8a53b014, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "todo", Type: "TodoList", Flag: -1, Index: 1}, {Name: "completions", Type: "flags.0?Vector<TodoCompletion>", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorMessageMediaToDo_8A53B014{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaUnsupported", Constructor: 0x9f84f49e, Result: "MessageMedia", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageMediaUnsupported_9F84F49E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaVenue", Constructor: 0x2ec0533f, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "geo", Type: "GeoPoint", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "address", Type: "string", Flag: -1, Index: 2}, {Name: "provider", Type: "string", Flag: -1, Index: 3}, {Name: "venue_id", Type: "string", Flag: -1, Index: 4}, {Name: "venue_type", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorMessageMediaVenue_2EC0533F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaVideoStream", Constructor: 0xca5cab89, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "rtmp_stream", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "call", Type: "InputGroupCall", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageMediaVideoStream_CA5CAB89{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaWebPage", Constructor: 0xddf10c3b, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force_large_media", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "force_small_media", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "manual", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "safe", Type: "flags.4?true", Flag: 4, Index: 4}, {Name: "webpage", Type: "WebPage", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorMessageMediaWebPage_DDF10C3B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageMediaWidget", Constructor: 0x2238f214, Result: "MessageMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "is_copy", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "can_query", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "background_query", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "width", Type: "int", Flag: -1, Index: 4}, {Name: "height", Type: "int", Flag: -1, Index: 5}, {Name: "payload", Type: "bytes", Flag: -1, Index: 6}, {Name: "public_data", Type: "flags.3?string", Flag: 3, Index: 7}, {Name: "public_data_hash", Type: "flags.3?long", Flag: 3, Index: 8}, {Name: "chat_data", Type: "flags.4?string", Flag: 4, Index: 9}, {Name: "widget_id", Type: "flags.5?long", Flag: 5, Index: 10}}}, func() core.Value { return &ConstructorMessageMediaWidget_2238F214{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerChannel", Constructor: 0xa2a5371e, Result: "Peer", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPeerChannel_A2A5371E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerChat", Constructor: 0x36c6019a, Result: "Peer", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPeerChat_36C6019A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerUser", Constructor: 0x59511722, Result: "Peer", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPeerUser_59511722{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "true", Constructor: 0x3fedd339, Result: "True", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTrue_3FEDD339{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "user", Constructor: 0xb1b8cc83, Result: "User", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "self", Type: "flags.10?true", Flag: 10, Index: 1}, {Name: "contact", Type: "flags.11?true", Flag: 11, Index: 2}, {Name: "mutual_contact", Type: "flags.12?true", Flag: 12, Index: 3}, {Name: "deleted", Type: "flags.13?true", Flag: 13, Index: 4}, {Name: "bot", Type: "flags.14?true", Flag: 14, Index: 5}, {Name: "bot_chat_history", Type: "flags.15?true", Flag: 15, Index: 6}, {Name: "bot_nochats", Type: "flags.16?true", Flag: 16, Index: 7}, {Name: "verified", Type: "flags.17?true", Flag: 17, Index: 8}, {Name: "restricted", Type: "flags.18?true", Flag: 18, Index: 9}, {Name: "min", Type: "flags.20?true", Flag: 20, Index: 10}, {Name: "bot_inline_geo", Type: "flags.21?true", Flag: 21, Index: 11}, {Name: "support", Type: "flags.23?true", Flag: 23, Index: 12}, {Name: "scam", Type: "flags.24?true", Flag: 24, Index: 13}, {Name: "apply_min_photo", Type: "flags.25?true", Flag: 25, Index: 14}, {Name: "fake", Type: "flags.26?true", Flag: 26, Index: 15}, {Name: "bot_attach_menu", Type: "flags.27?true", Flag: 27, Index: 16}, {Name: "premium", Type: "flags.28?true", Flag: 28, Index: 17}, {Name: "attach_menu_enabled", Type: "flags.29?true", Flag: 29, Index: 18}, {Name: "flags2", Type: "#", Flag: -1, Index: 19}, {Name: "bot_can_edit", Type: "flags2.1?true", Flag: 1, Index: 20}, {Name: "close_friend", Type: "flags2.2?true", Flag: 2, Index: 21}, {Name: "stories_hidden", Type: "flags2.3?true", Flag: 3, Index: 22}, {Name: "stories_unavailable", Type: "flags2.4?true", Flag: 4, Index: 23}, {Name: "contact_require_premium", Type: "flags2.10?true", Flag: 10, Index: 24}, {Name: "bot_business", Type: "flags2.11?true", Flag: 11, Index: 25}, {Name: "bot_has_main_app", Type: "flags2.13?true", Flag: 13, Index: 26}, {Name: "bot_forum_view", Type: "flags2.16?true", Flag: 16, Index: 27}, {Name: "bot_forum_can_manage_topics", Type: "flags2.17?true", Flag: 17, Index: 28}, {Name: "bot_can_manage_bots", Type: "flags2.18?true", Flag: 18, Index: 29}, {Name: "bot_guestchat", Type: "flags2.19?true", Flag: 19, Index: 30}, {Name: "bot_guard", Type: "flags2.20?true", Flag: 20, Index: 31}, {Name: "bot_forum_sidebar", Type: "flags2.22?true", Flag: 22, Index: 32}, {Name: "id", Type: "long", Flag: -1, Index: 33}, {Name: "access_hash", Type: "flags.0?long", Flag: 0, Index: 34}, {Name: "first_name", Type: "flags.1?string", Flag: 1, Index: 35}, {Name: "last_name", Type: "flags.2?string", Flag: 2, Index: 36}, {Name: "username", Type: "flags.3?string", Flag: 3, Index: 37}, {Name: "phone", Type: "flags.4?string", Flag: 4, Index: 38}, {Name: "photo", Type: "flags.5?UserProfilePhoto", Flag: 5, Index: 39}, {Name: "status", Type: "flags.6?UserStatus", Flag: 6, Index: 40}, {Name: "bot_info_version", Type: "flags.14?int", Flag: 14, Index: 41}, {Name: "restriction_reason", Type: "flags.18?Vector<RestrictionReason>", Flag: 18, Index: 42}, {Name: "bot_inline_placeholder", Type: "flags.19?string", Flag: 19, Index: 43}, {Name: "lang_code", Type: "flags.22?string", Flag: 22, Index: 44}, {Name: "emoji_status", Type: "flags.30?EmojiStatus", Flag: 30, Index: 45}, {Name: "usernames", Type: "flags2.0?Vector<Username>", Flag: 0, Index: 46}, {Name: "stories_max_id", Type: "flags2.5?RecentStory", Flag: 5, Index: 47}, {Name: "color", Type: "flags2.8?PeerColor", Flag: 8, Index: 48}, {Name: "profile_color", Type: "flags2.9?PeerColor", Flag: 9, Index: 49}, {Name: "bot_active_users", Type: "flags2.12?int", Flag: 12, Index: 50}, {Name: "bot_verification_icon", Type: "flags2.14?long", Flag: 14, Index: 51}, {Name: "send_paid_messages_stars", Type: "flags2.15?long", Flag: 15, Index: 52}, {Name: "linked_community_id", Type: "flags2.21?long", Flag: 21, Index: 53}}}, func() core.Value { return &ConstructorUser_B1B8CC83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userEmpty", Constructor: 0xd3bc4b7a, Result: "User", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUserEmpty_D3BC4B7A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userProfilePhoto", Constructor: 0x82d1f706, Result: "UserProfilePhoto", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_video", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "personal", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "photo_id", Type: "long", Flag: -1, Index: 3}, {Name: "stripped_thumb", Type: "flags.1?bytes", Flag: 1, Index: 4}, {Name: "dc_id", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUserProfilePhoto_82D1F706{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userProfilePhotoEmpty", Constructor: 0x4f11bae1, Result: "UserProfilePhoto", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUserProfilePhotoEmpty_4F11BAE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userStatusEmpty", Constructor: 0x09d05049, Result: "UserStatus", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUserStatusEmpty_09D05049{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userStatusLastMonth", Constructor: 0x65899777, Result: "UserStatus", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "by_me", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorUserStatusLastMonth_65899777{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userStatusLastWeek", Constructor: 0x541a1d1a, Result: "UserStatus", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "by_me", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorUserStatusLastWeek_541A1D1A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userStatusOffline", Constructor: 0x008c703f, Result: "UserStatus", Function: false, Fields: []core.Field{{Name: "was_online", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUserStatusOffline_008C703F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userStatusOnline", Constructor: 0xedb93949, Result: "UserStatus", Function: false, Fields: []core.Field{{Name: "expires", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUserStatusOnline_EDB93949{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userStatusRecently", Constructor: 0x7b197dc8, Result: "UserStatus", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "by_me", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorUserStatusRecently_7B197DC8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "vector", Constructor: 0x1cb5c415, Result: "Vector t", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorVector_1CB5C415{} }); err != nil {
		return err
	}
	return nil
}
