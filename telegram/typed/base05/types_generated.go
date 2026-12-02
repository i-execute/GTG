package base05

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedAutoDownloadSettings interface {
	core.Value
	isBoxedAutoDownloadSettings()
}
type BoxedBaseTheme interface {
	core.Value
	isBoxedBaseTheme()
}
type BoxedChannelAdminLogEvent interface {
	core.Value
	isBoxedChannelAdminLogEvent()
}
type BoxedChannelAdminLogEventAction interface {
	core.Value
	isBoxedChannelAdminLogEventAction()
}
type BoxedChannelAdminLogEventsFilter interface {
	core.Value
	isBoxedChannelAdminLogEventsFilter()
}
type BoxedChannelLocation interface {
	core.Value
	isBoxedChannelLocation()
}
type BoxedChatAdminRights interface {
	core.Value
	isBoxedChatAdminRights()
}
type BoxedChatBannedRights interface {
	core.Value
	isBoxedChatBannedRights()
}
type BoxedChatOnlines interface {
	core.Value
	isBoxedChatOnlines()
}
type BoxedCodeSettings interface {
	core.Value
	isBoxedCodeSettings()
}
type BoxedDialogPeer interface {
	core.Value
	isBoxedDialogPeer()
}
type BoxedEmojiKeyword interface {
	core.Value
	isBoxedEmojiKeyword()
}
type BoxedEmojiKeywordsDifference interface {
	core.Value
	isBoxedEmojiKeywordsDifference()
}
type BoxedEmojiLanguage interface {
	core.Value
	isBoxedEmojiLanguage()
}
type BoxedEmojiURL interface {
	core.Value
	isBoxedEmojiURL()
}
type BoxedFileHash interface {
	core.Value
	isBoxedFileHash()
}
type BoxedFolder interface {
	core.Value
	isBoxedFolder()
}
type BoxedFolderPeer interface {
	core.Value
	isBoxedFolderPeer()
}
type BoxedInputAppEvent interface {
	core.Value
	isBoxedInputAppEvent()
}
type BoxedInputCheckPasswordSRP interface {
	core.Value
	isBoxedInputCheckPasswordSRP()
}
type BoxedInputClientProxy interface {
	core.Value
	isBoxedInputClientProxy()
}
type BoxedInputDialogPeer interface {
	core.Value
	isBoxedInputDialogPeer()
}
type BoxedInputFolderPeer interface {
	core.Value
	isBoxedInputFolderPeer()
}
type BoxedInputMessage interface {
	core.Value
	isBoxedInputMessage()
}
type BoxedInputSecureFile interface {
	core.Value
	isBoxedInputSecureFile()
}
type BoxedInputSecureValue interface {
	core.Value
	isBoxedInputSecureValue()
}
type BoxedInputSingleMedia interface {
	core.Value
	isBoxedInputSingleMedia()
}
type BoxedInputTheme interface {
	core.Value
	isBoxedInputTheme()
}
type BoxedInputWallPaper interface {
	core.Value
	isBoxedInputWallPaper()
}
type BoxedJSONObjectValue interface {
	core.Value
	isBoxedJSONObjectValue()
}
type BoxedJSONValue interface {
	core.Value
	isBoxedJSONValue()
}
type BoxedPage interface {
	core.Value
	isBoxedPage()
}
type BoxedPageCaption interface {
	core.Value
	isBoxedPageCaption()
}
type BoxedPageListItem interface {
	core.Value
	isBoxedPageListItem()
}
type BoxedPageListOrderedItem interface {
	core.Value
	isBoxedPageListOrderedItem()
}
type BoxedPageRelatedArticle interface {
	core.Value
	isBoxedPageRelatedArticle()
}
type BoxedPageTableCell interface {
	core.Value
	isBoxedPageTableCell()
}
type BoxedPageTableRow interface {
	core.Value
	isBoxedPageTableRow()
}
type BoxedPasswordKdfAlgo interface {
	core.Value
	isBoxedPasswordKdfAlgo()
}
type BoxedPeerLocated interface {
	core.Value
	isBoxedPeerLocated()
}
type BoxedPoll interface {
	core.Value
	isBoxedPoll()
}
type BoxedPollAnswer interface {
	core.Value
	isBoxedPollAnswer()
}
type BoxedPollAnswerVoters interface {
	core.Value
	isBoxedPollAnswerVoters()
}
type BoxedPollResults interface {
	core.Value
	isBoxedPollResults()
}
type BoxedPopularContact interface {
	core.Value
	isBoxedPopularContact()
}
type BoxedRecentMeUrl interface {
	core.Value
	isBoxedRecentMeUrl()
}
type BoxedRestrictionReason interface {
	core.Value
	isBoxedRestrictionReason()
}
type BoxedSavedContact interface {
	core.Value
	isBoxedSavedContact()
}
type BoxedSecureCredentialsEncrypted interface {
	core.Value
	isBoxedSecureCredentialsEncrypted()
}
type BoxedSecureData interface {
	core.Value
	isBoxedSecureData()
}
type BoxedSecureFile interface {
	core.Value
	isBoxedSecureFile()
}
type BoxedSecurePasswordKdfAlgo interface {
	core.Value
	isBoxedSecurePasswordKdfAlgo()
}
type BoxedSecurePlainData interface {
	core.Value
	isBoxedSecurePlainData()
}
type BoxedSecureRequiredType interface {
	core.Value
	isBoxedSecureRequiredType()
}
type BoxedSecureSecretSettings interface {
	core.Value
	isBoxedSecureSecretSettings()
}
type BoxedSecureValue interface {
	core.Value
	isBoxedSecureValue()
}
type BoxedSecureValueError interface {
	core.Value
	isBoxedSecureValueError()
}
type BoxedSecureValueHash interface {
	core.Value
	isBoxedSecureValueHash()
}
type BoxedSecureValueType interface {
	core.Value
	isBoxedSecureValueType()
}
type BoxedStatsURL interface {
	core.Value
	isBoxedStatsURL()
}
type BoxedTheme interface {
	core.Value
	isBoxedTheme()
}
type BoxedUrlAuthResult interface {
	core.Value
	isBoxedUrlAuthResult()
}
type BoxedWallPaperSettings interface {
	core.Value
	isBoxedWallPaperSettings()
}
type BoxedWebAuthorization interface {
	core.Value
	isBoxedWebAuthorization()
}

type ConstructorAutoDownloadSettings_BAA57628 struct {
	FFlags1                          uint32
	FDisabled2                       bool
	FVideoPreloadLarge3              bool
	FAudioPreloadNext4               bool
	FPhonecallsLessData5             bool
	FStoriesPreload6                 bool
	FPhotoSizeMax7                   int32
	FVideoSizeMax8                   int64
	FFileSizeMax9                    int64
	FVideoUploadMaxbitrate10         int32
	FSmallQueueActiveOperationsMax11 int32
	FLargeQueueActiveOperationsMax12 int32
}

func (*ConstructorAutoDownloadSettings_BAA57628) TLID() uint32                 { return 0xbaa57628 }
func (*ConstructorAutoDownloadSettings_BAA57628) TLName() string               { return "autoDownloadSettings" }
func (*ConstructorAutoDownloadSettings_BAA57628) isBoxedAutoDownloadSettings() {}
func NewConstructorAutoDownloadSettings_BAA57628() *ConstructorAutoDownloadSettings_BAA57628 {
	return &ConstructorAutoDownloadSettings_BAA57628{}
}

type ConstructorBaseThemeArctic_5B11125A struct {
}

func (*ConstructorBaseThemeArctic_5B11125A) TLID() uint32      { return 0x5b11125a }
func (*ConstructorBaseThemeArctic_5B11125A) TLName() string    { return "baseThemeArctic" }
func (*ConstructorBaseThemeArctic_5B11125A) isBoxedBaseTheme() {}
func NewConstructorBaseThemeArctic_5B11125A() *ConstructorBaseThemeArctic_5B11125A {
	return &ConstructorBaseThemeArctic_5B11125A{}
}

type ConstructorBaseThemeClassic_C3A12462 struct {
}

func (*ConstructorBaseThemeClassic_C3A12462) TLID() uint32      { return 0xc3a12462 }
func (*ConstructorBaseThemeClassic_C3A12462) TLName() string    { return "baseThemeClassic" }
func (*ConstructorBaseThemeClassic_C3A12462) isBoxedBaseTheme() {}
func NewConstructorBaseThemeClassic_C3A12462() *ConstructorBaseThemeClassic_C3A12462 {
	return &ConstructorBaseThemeClassic_C3A12462{}
}

type ConstructorBaseThemeDay_FBD81688 struct {
}

func (*ConstructorBaseThemeDay_FBD81688) TLID() uint32      { return 0xfbd81688 }
func (*ConstructorBaseThemeDay_FBD81688) TLName() string    { return "baseThemeDay" }
func (*ConstructorBaseThemeDay_FBD81688) isBoxedBaseTheme() {}
func NewConstructorBaseThemeDay_FBD81688() *ConstructorBaseThemeDay_FBD81688 {
	return &ConstructorBaseThemeDay_FBD81688{}
}

type ConstructorBaseThemeNight_B7B31EA8 struct {
}

func (*ConstructorBaseThemeNight_B7B31EA8) TLID() uint32      { return 0xb7b31ea8 }
func (*ConstructorBaseThemeNight_B7B31EA8) TLName() string    { return "baseThemeNight" }
func (*ConstructorBaseThemeNight_B7B31EA8) isBoxedBaseTheme() {}
func NewConstructorBaseThemeNight_B7B31EA8() *ConstructorBaseThemeNight_B7B31EA8 {
	return &ConstructorBaseThemeNight_B7B31EA8{}
}

type ConstructorBaseThemeTinted_6D5F77EE struct {
}

func (*ConstructorBaseThemeTinted_6D5F77EE) TLID() uint32      { return 0x6d5f77ee }
func (*ConstructorBaseThemeTinted_6D5F77EE) TLName() string    { return "baseThemeTinted" }
func (*ConstructorBaseThemeTinted_6D5F77EE) isBoxedBaseTheme() {}
func NewConstructorBaseThemeTinted_6D5F77EE() *ConstructorBaseThemeTinted_6D5F77EE {
	return &ConstructorBaseThemeTinted_6D5F77EE{}
}

type ConstructorChannelAdminLogEvent_1FAD68CD struct {
	FId1     int64
	FDate2   int32
	FUserId3 int64
	FAction4 core.Value
}

func (*ConstructorChannelAdminLogEvent_1FAD68CD) TLID() uint32                 { return 0x1fad68cd }
func (*ConstructorChannelAdminLogEvent_1FAD68CD) TLName() string               { return "channelAdminLogEvent" }
func (*ConstructorChannelAdminLogEvent_1FAD68CD) isBoxedChannelAdminLogEvent() {}
func NewConstructorChannelAdminLogEvent_1FAD68CD() *ConstructorChannelAdminLogEvent_1FAD68CD {
	return &ConstructorChannelAdminLogEvent_1FAD68CD{}
}

type ConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8 struct {
	FPrevValue1 core.Value
	FNewValue2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8) TLID() uint32 {
	return 0xbe4e0ef8
}
func (*ConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8) TLName() string {
	return "channelAdminLogEventActionChangeAvailableReactions"
}
func (*ConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8() *ConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8 {
	return &ConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8{}
}

type ConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1 struct {
	FPrevValue1 core.Value
	FNewValue2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1) TLID() uint32 {
	return 0x3ea9feb1
}
func (*ConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1) TLName() string {
	return "channelAdminLogEventActionChangeEmojiStatus"
}
func (*ConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1() *ConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1 {
	return &ConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1{}
}

type ConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB struct {
	FPrevStickerset1 core.Value
	FNewStickerset2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB) TLID() uint32 {
	return 0x46d840ab
}
func (*ConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB) TLName() string {
	return "channelAdminLogEventActionChangeEmojiStickerSet"
}
func (*ConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB() *ConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB {
	return &ConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB{}
}

type ConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38 struct {
	FPrevValue1 int32
	FNewValue2  int32
}

func (*ConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38) TLID() uint32 {
	return 0x6e941a38
}
func (*ConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38) TLName() string {
	return "channelAdminLogEventActionChangeHistoryTTL"
}
func (*ConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38() *ConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38 {
	return &ConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38{}
}

type ConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8 struct {
	FPrevValue1 int64
	FNewValue2  int64
}

func (*ConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8) TLID() uint32 {
	return 0x050c7ac8
}
func (*ConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8) TLName() string {
	return "channelAdminLogEventActionChangeLinkedChat"
}
func (*ConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8() *ConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8 {
	return &ConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8{}
}

type ConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE struct {
	FPrevValue1 core.Value
	FNewValue2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE) TLID() uint32 { return 0x0e6b76ae }
func (*ConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE) TLName() string {
	return "channelAdminLogEventActionChangeLocation"
}
func (*ConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE() *ConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE {
	return &ConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE{}
}

type ConstructorChannelAdminLogEventActionChangePeerColor_5796E780 struct {
	FPrevValue1 core.Value
	FNewValue2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangePeerColor_5796E780) TLID() uint32 {
	return 0x5796e780
}
func (*ConstructorChannelAdminLogEventActionChangePeerColor_5796E780) TLName() string {
	return "channelAdminLogEventActionChangePeerColor"
}
func (*ConstructorChannelAdminLogEventActionChangePeerColor_5796E780) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangePeerColor_5796E780() *ConstructorChannelAdminLogEventActionChangePeerColor_5796E780 {
	return &ConstructorChannelAdminLogEventActionChangePeerColor_5796E780{}
}

type ConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25 struct {
	FPrevValue1 core.Value
	FNewValue2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25) TLID() uint32 {
	return 0x5e477b25
}
func (*ConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25) TLName() string {
	return "channelAdminLogEventActionChangeProfilePeerColor"
}
func (*ConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25() *ConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25 {
	return &ConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25{}
}

type ConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7 struct {
	FPrevStickerset1 core.Value
	FNewStickerset2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7) TLID() uint32 {
	return 0xb1c3caa7
}
func (*ConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7) TLName() string {
	return "channelAdminLogEventActionChangeStickerSet"
}
func (*ConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7() *ConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7 {
	return &ConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7{}
}

type ConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9 struct {
	FPrevValue1 []core.String
	FNewValue2  []core.String
}

func (*ConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9) TLID() uint32 {
	return 0xf04fb3a9
}
func (*ConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9) TLName() string {
	return "channelAdminLogEventActionChangeUsernames"
}
func (*ConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9() *ConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9 {
	return &ConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9{}
}

type ConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52 struct {
	FPrevValue1 core.Value
	FNewValue2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52) TLID() uint32 {
	return 0x31bb5d52
}
func (*ConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52) TLName() string {
	return "channelAdminLogEventActionChangeWallpaper"
}
func (*ConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52() *ConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52 {
	return &ConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52{}
}

type ConstructorChannelAdminLogEventActionCreateTopic_58707D28 struct {
	FTopic1 core.Value
}

func (*ConstructorChannelAdminLogEventActionCreateTopic_58707D28) TLID() uint32 { return 0x58707d28 }
func (*ConstructorChannelAdminLogEventActionCreateTopic_58707D28) TLName() string {
	return "channelAdminLogEventActionCreateTopic"
}
func (*ConstructorChannelAdminLogEventActionCreateTopic_58707D28) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionCreateTopic_58707D28() *ConstructorChannelAdminLogEventActionCreateTopic_58707D28 {
	return &ConstructorChannelAdminLogEventActionCreateTopic_58707D28{}
}

type ConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A struct {
	FPrevBannedRights1 core.Value
	FNewBannedRights2  core.Value
}

func (*ConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A) TLID() uint32 {
	return 0x2df5fc0a
}
func (*ConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A) TLName() string {
	return "channelAdminLogEventActionDefaultBannedRights"
}
func (*ConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A() *ConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A {
	return &ConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A{}
}

type ConstructorChannelAdminLogEventActionDeleteTopic_AE168909 struct {
	FTopic1 core.Value
}

func (*ConstructorChannelAdminLogEventActionDeleteTopic_AE168909) TLID() uint32 { return 0xae168909 }
func (*ConstructorChannelAdminLogEventActionDeleteTopic_AE168909) TLName() string {
	return "channelAdminLogEventActionDeleteTopic"
}
func (*ConstructorChannelAdminLogEventActionDeleteTopic_AE168909) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionDeleteTopic_AE168909() *ConstructorChannelAdminLogEventActionDeleteTopic_AE168909 {
	return &ConstructorChannelAdminLogEventActionDeleteTopic_AE168909{}
}

type ConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140 struct {
	FCall1 core.Value
}

func (*ConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140) TLID() uint32 {
	return 0xdb9f9140
}
func (*ConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140) TLName() string {
	return "channelAdminLogEventActionDiscardGroupCall"
}
func (*ConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140() *ConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140 {
	return &ConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140{}
}

type ConstructorChannelAdminLogEventActionEditTopic_F06FE208 struct {
	FPrevTopic1 core.Value
	FNewTopic2  core.Value
}

func (*ConstructorChannelAdminLogEventActionEditTopic_F06FE208) TLID() uint32 { return 0xf06fe208 }
func (*ConstructorChannelAdminLogEventActionEditTopic_F06FE208) TLName() string {
	return "channelAdminLogEventActionEditTopic"
}
func (*ConstructorChannelAdminLogEventActionEditTopic_F06FE208) isBoxedChannelAdminLogEventAction() {}
func NewConstructorChannelAdminLogEventActionEditTopic_F06FE208() *ConstructorChannelAdminLogEventActionEditTopic_F06FE208 {
	return &ConstructorChannelAdminLogEventActionEditTopic_F06FE208{}
}

type ConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4 struct {
	FInvite1 core.Value
}

func (*ConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4) TLID() uint32 {
	return 0x5a50fca4
}
func (*ConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4) TLName() string {
	return "channelAdminLogEventActionExportedInviteDelete"
}
func (*ConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4() *ConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4 {
	return &ConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4{}
}

type ConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59 struct {
	FPrevInvite1 core.Value
	FNewInvite2  core.Value
}

func (*ConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59) TLID() uint32 {
	return 0xe90ebb59
}
func (*ConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59) TLName() string {
	return "channelAdminLogEventActionExportedInviteEdit"
}
func (*ConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59() *ConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59 {
	return &ConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59{}
}

type ConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E struct {
	FInvite1 core.Value
}

func (*ConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E) TLID() uint32 {
	return 0x410a134e
}
func (*ConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E) TLName() string {
	return "channelAdminLogEventActionExportedInviteRevoke"
}
func (*ConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E() *ConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E {
	return &ConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E{}
}

type ConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC struct {
	FUserId1   int64
	FPrevRank2 core.String
	FNewRank3  core.String
}

func (*ConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC) TLID() uint32 {
	return 0x5806b4ec
}
func (*ConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC) TLName() string {
	return "channelAdminLogEventActionParticipantEditRank"
}
func (*ConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC() *ConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC {
	return &ConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC{}
}

type ConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158 struct {
	FFlags1       uint32
	FViaChatlist2 bool
	FInvite3      core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158) TLID() uint32 {
	return 0xfe9fc158
}
func (*ConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158) TLName() string {
	return "channelAdminLogEventActionParticipantJoinByInvite"
}
func (*ConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158() *ConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158 {
	return &ConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158{}
}

type ConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A struct {
	FInvite1     core.Value
	FApprovedBy2 int64
}

func (*ConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A) TLID() uint32 {
	return 0xafb6144a
}
func (*ConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A) TLName() string {
	return "channelAdminLogEventActionParticipantJoinByRequest"
}
func (*ConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A() *ConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A {
	return &ConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A{}
}

type ConstructorChannelAdminLogEventActionParticipantMute_F92424D2 struct {
	FParticipant1 core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantMute_F92424D2) TLID() uint32 {
	return 0xf92424d2
}
func (*ConstructorChannelAdminLogEventActionParticipantMute_F92424D2) TLName() string {
	return "channelAdminLogEventActionParticipantMute"
}
func (*ConstructorChannelAdminLogEventActionParticipantMute_F92424D2) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantMute_F92424D2() *ConstructorChannelAdminLogEventActionParticipantMute_F92424D2 {
	return &ConstructorChannelAdminLogEventActionParticipantMute_F92424D2{}
}

type ConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3 struct {
	FPrevParticipant1 core.Value
	FNewParticipant2  core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3) TLID() uint32 {
	return 0x64642db3
}
func (*ConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3) TLName() string {
	return "channelAdminLogEventActionParticipantSubExtend"
}
func (*ConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3() *ConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3 {
	return &ConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3{}
}

type ConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0 struct {
	FParticipant1 core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0) TLID() uint32 {
	return 0xe64429c0
}
func (*ConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0) TLName() string {
	return "channelAdminLogEventActionParticipantUnmute"
}
func (*ConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0() *ConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0 {
	return &ConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0{}
}

type ConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847 struct {
	FParticipant1 core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847) TLID() uint32 {
	return 0x3e7f6847
}
func (*ConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847) TLName() string {
	return "channelAdminLogEventActionParticipantVolume"
}
func (*ConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847() *ConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847 {
	return &ConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847{}
}

type ConstructorChannelAdminLogEventActionPinTopic_5D8D353B struct {
	FFlags1     uint32
	FPrevTopic2 core.Value
	FNewTopic3  core.Value
}

func (*ConstructorChannelAdminLogEventActionPinTopic_5D8D353B) TLID() uint32 { return 0x5d8d353b }
func (*ConstructorChannelAdminLogEventActionPinTopic_5D8D353B) TLName() string {
	return "channelAdminLogEventActionPinTopic"
}
func (*ConstructorChannelAdminLogEventActionPinTopic_5D8D353B) isBoxedChannelAdminLogEventAction() {}
func NewConstructorChannelAdminLogEventActionPinTopic_5D8D353B() *ConstructorChannelAdminLogEventActionPinTopic_5D8D353B {
	return &ConstructorChannelAdminLogEventActionPinTopic_5D8D353B{}
}

type ConstructorChannelAdminLogEventActionSendMessage_278F2868 struct {
	FMessage1 core.Value
}

func (*ConstructorChannelAdminLogEventActionSendMessage_278F2868) TLID() uint32 { return 0x278f2868 }
func (*ConstructorChannelAdminLogEventActionSendMessage_278F2868) TLName() string {
	return "channelAdminLogEventActionSendMessage"
}
func (*ConstructorChannelAdminLogEventActionSendMessage_278F2868) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionSendMessage_278F2868() *ConstructorChannelAdminLogEventActionSendMessage_278F2868 {
	return &ConstructorChannelAdminLogEventActionSendMessage_278F2868{}
}

type ConstructorChannelAdminLogEventActionStartGroupCall_23209745 struct {
	FCall1 core.Value
}

func (*ConstructorChannelAdminLogEventActionStartGroupCall_23209745) TLID() uint32 { return 0x23209745 }
func (*ConstructorChannelAdminLogEventActionStartGroupCall_23209745) TLName() string {
	return "channelAdminLogEventActionStartGroupCall"
}
func (*ConstructorChannelAdminLogEventActionStartGroupCall_23209745) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionStartGroupCall_23209745() *ConstructorChannelAdminLogEventActionStartGroupCall_23209745 {
	return &ConstructorChannelAdminLogEventActionStartGroupCall_23209745{}
}

type ConstructorChannelAdminLogEventActionStopPoll_8F079643 struct {
	FMessage1 core.Value
}

func (*ConstructorChannelAdminLogEventActionStopPoll_8F079643) TLID() uint32 { return 0x8f079643 }
func (*ConstructorChannelAdminLogEventActionStopPoll_8F079643) TLName() string {
	return "channelAdminLogEventActionStopPoll"
}
func (*ConstructorChannelAdminLogEventActionStopPoll_8F079643) isBoxedChannelAdminLogEventAction() {}
func NewConstructorChannelAdminLogEventActionStopPoll_8F079643() *ConstructorChannelAdminLogEventActionStopPoll_8F079643 {
	return &ConstructorChannelAdminLogEventActionStopPoll_8F079643{}
}

type ConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC) TLID() uint32 { return 0x64f36dfc }
func (*ConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC) TLName() string {
	return "channelAdminLogEventActionToggleAntiSpam"
}
func (*ConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC() *ConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC {
	return &ConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC{}
}

type ConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E) TLID() uint32 {
	return 0xc517f77e
}
func (*ConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E) TLName() string {
	return "channelAdminLogEventActionToggleAutotranslation"
}
func (*ConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E() *ConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E {
	return &ConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E{}
}

type ConstructorChannelAdminLogEventActionToggleForum_02CC6383 struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleForum_02CC6383) TLID() uint32 { return 0x02cc6383 }
func (*ConstructorChannelAdminLogEventActionToggleForum_02CC6383) TLName() string {
	return "channelAdminLogEventActionToggleForum"
}
func (*ConstructorChannelAdminLogEventActionToggleForum_02CC6383) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleForum_02CC6383() *ConstructorChannelAdminLogEventActionToggleForum_02CC6383 {
	return &ConstructorChannelAdminLogEventActionToggleForum_02CC6383{}
}

type ConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247 struct {
	FJoinMuted1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247) TLID() uint32 {
	return 0x56d6a247
}
func (*ConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247) TLName() string {
	return "channelAdminLogEventActionToggleGroupCallSetting"
}
func (*ConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247() *ConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247 {
	return &ConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247{}
}

type ConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766 struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766) TLID() uint32 {
	return 0xcb2ac766
}
func (*ConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766) TLName() string {
	return "channelAdminLogEventActionToggleNoForwards"
}
func (*ConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766() *ConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766 {
	return &ConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766{}
}

type ConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1 struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1) TLID() uint32 {
	return 0x5f5c95f1
}
func (*ConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1) TLName() string {
	return "channelAdminLogEventActionTogglePreHistoryHidden"
}
func (*ConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1() *ConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1 {
	return &ConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1{}
}

type ConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79 struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79) TLID() uint32 {
	return 0x60a79c79
}
func (*ConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79) TLName() string {
	return "channelAdminLogEventActionToggleSignatureProfiles"
}
func (*ConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79() *ConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79 {
	return &ConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79{}
}

type ConstructorChannelAdminLogEventActionToggleSlowMode_53909779 struct {
	FPrevValue1 int32
	FNewValue2  int32
}

func (*ConstructorChannelAdminLogEventActionToggleSlowMode_53909779) TLID() uint32 { return 0x53909779 }
func (*ConstructorChannelAdminLogEventActionToggleSlowMode_53909779) TLName() string {
	return "channelAdminLogEventActionToggleSlowMode"
}
func (*ConstructorChannelAdminLogEventActionToggleSlowMode_53909779) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleSlowMode_53909779() *ConstructorChannelAdminLogEventActionToggleSlowMode_53909779 {
	return &ConstructorChannelAdminLogEventActionToggleSlowMode_53909779{}
}

type ConstructorChannelAdminLogEventsFilter_EA107AE4 struct {
	FFlags1      uint32
	FJoin2       bool
	FLeave3      bool
	FInvite4     bool
	FBan5        bool
	FUnban6      bool
	FKick7       bool
	FUnkick8     bool
	FPromote9    bool
	FDemote10    bool
	FInfo11      bool
	FSettings12  bool
	FPinned13    bool
	FEdit14      bool
	FDelete15    bool
	FGroupCall16 bool
	FInvites17   bool
	FSend18      bool
	FForums19    bool
	FSubExtend20 bool
	FEditRank21  bool
}

func (*ConstructorChannelAdminLogEventsFilter_EA107AE4) TLID() uint32 { return 0xea107ae4 }
func (*ConstructorChannelAdminLogEventsFilter_EA107AE4) TLName() string {
	return "channelAdminLogEventsFilter"
}
func (*ConstructorChannelAdminLogEventsFilter_EA107AE4) isBoxedChannelAdminLogEventsFilter() {}
func NewConstructorChannelAdminLogEventsFilter_EA107AE4() *ConstructorChannelAdminLogEventsFilter_EA107AE4 {
	return &ConstructorChannelAdminLogEventsFilter_EA107AE4{}
}

type ConstructorChannelLocation_209B82DB struct {
	FGeoPoint1 core.Value
	FAddress2  core.String
}

func (*ConstructorChannelLocation_209B82DB) TLID() uint32            { return 0x209b82db }
func (*ConstructorChannelLocation_209B82DB) TLName() string          { return "channelLocation" }
func (*ConstructorChannelLocation_209B82DB) isBoxedChannelLocation() {}
func NewConstructorChannelLocation_209B82DB() *ConstructorChannelLocation_209B82DB {
	return &ConstructorChannelLocation_209B82DB{}
}

type ConstructorChannelLocationEmpty_BFB5AD8B struct {
}

func (*ConstructorChannelLocationEmpty_BFB5AD8B) TLID() uint32            { return 0xbfb5ad8b }
func (*ConstructorChannelLocationEmpty_BFB5AD8B) TLName() string          { return "channelLocationEmpty" }
func (*ConstructorChannelLocationEmpty_BFB5AD8B) isBoxedChannelLocation() {}
func NewConstructorChannelLocationEmpty_BFB5AD8B() *ConstructorChannelLocationEmpty_BFB5AD8B {
	return &ConstructorChannelLocationEmpty_BFB5AD8B{}
}

type ConstructorChatAdminRights_5FB224D5 struct {
	FFlags1                  uint32
	FChangeInfo2             bool
	FPostMessages3           bool
	FEditMessages4           bool
	FDeleteMessages5         bool
	FBanUsers6               bool
	FInviteUsers7            bool
	FPinMessages8            bool
	FAddAdmins9              bool
	FAnonymous10             bool
	FManageCall11            bool
	FOther12                 bool
	FManageTopics13          bool
	FPostStories14           bool
	FEditStories15           bool
	FDeleteStories16         bool
	FManageDirectMessages17  bool
	FManageRanks18           bool
	FManageLinkedPeers19     bool
	FManageWelcomeMessages20 bool
}

func (*ConstructorChatAdminRights_5FB224D5) TLID() uint32            { return 0x5fb224d5 }
func (*ConstructorChatAdminRights_5FB224D5) TLName() string          { return "chatAdminRights" }
func (*ConstructorChatAdminRights_5FB224D5) isBoxedChatAdminRights() {}
func NewConstructorChatAdminRights_5FB224D5() *ConstructorChatAdminRights_5FB224D5 {
	return &ConstructorChatAdminRights_5FB224D5{}
}

type ConstructorChatBannedRights_9F120418 struct {
	FFlags1              uint32
	FViewMessages2       bool
	FSendMessages3       bool
	FSendMedia4          bool
	FSendStickers5       bool
	FSendGifs6           bool
	FSendGames7          bool
	FSendInline8         bool
	FEmbedLinks9         bool
	FSendPolls10         bool
	FChangeInfo11        bool
	FInviteUsers12       bool
	FPinMessages13       bool
	FManageTopics14      bool
	FSendPhotos15        bool
	FSendVideos16        bool
	FSendRoundvideos17   bool
	FSendAudios18        bool
	FSendVoices19        bool
	FSendDocs20          bool
	FSendPlain21         bool
	FEditRank22          bool
	FSendReactions23     bool
	FManageLinkedPeers24 bool
	FUntilDate25         int32
}

func (*ConstructorChatBannedRights_9F120418) TLID() uint32             { return 0x9f120418 }
func (*ConstructorChatBannedRights_9F120418) TLName() string           { return "chatBannedRights" }
func (*ConstructorChatBannedRights_9F120418) isBoxedChatBannedRights() {}
func NewConstructorChatBannedRights_9F120418() *ConstructorChatBannedRights_9F120418 {
	return &ConstructorChatBannedRights_9F120418{}
}

type ConstructorChatOnlines_F041E250 struct {
	FOnlines1 int32
}

func (*ConstructorChatOnlines_F041E250) TLID() uint32        { return 0xf041e250 }
func (*ConstructorChatOnlines_F041E250) TLName() string      { return "chatOnlines" }
func (*ConstructorChatOnlines_F041E250) isBoxedChatOnlines() {}
func NewConstructorChatOnlines_F041E250() *ConstructorChatOnlines_F041E250 {
	return &ConstructorChatOnlines_F041E250{}
}

type ConstructorCodeSettings_AD253D78 struct {
	FFlags1           uint32
	FAllowFlashcall2  bool
	FCurrentNumber3   bool
	FAllowAppHash4    bool
	FAllowMissedCall5 bool
	FAllowFirebase6   bool
	FUnknownNumber7   bool
	FLogoutTokens8    *[]core.Bytes
	FToken9           *core.String
	FAppSandbox10     core.Value
}

func (*ConstructorCodeSettings_AD253D78) TLID() uint32         { return 0xad253d78 }
func (*ConstructorCodeSettings_AD253D78) TLName() string       { return "codeSettings" }
func (*ConstructorCodeSettings_AD253D78) isBoxedCodeSettings() {}
func NewConstructorCodeSettings_AD253D78() *ConstructorCodeSettings_AD253D78 {
	return &ConstructorCodeSettings_AD253D78{}
}

type ConstructorDialogPeer_E56DBF05 struct {
	FPeer1 core.Value
}

func (*ConstructorDialogPeer_E56DBF05) TLID() uint32       { return 0xe56dbf05 }
func (*ConstructorDialogPeer_E56DBF05) TLName() string     { return "dialogPeer" }
func (*ConstructorDialogPeer_E56DBF05) isBoxedDialogPeer() {}
func NewConstructorDialogPeer_E56DBF05() *ConstructorDialogPeer_E56DBF05 {
	return &ConstructorDialogPeer_E56DBF05{}
}

type ConstructorDialogPeerCommunity_2F65C8E4 struct {
	FCommunityId1 int64
}

func (*ConstructorDialogPeerCommunity_2F65C8E4) TLID() uint32       { return 0x2f65c8e4 }
func (*ConstructorDialogPeerCommunity_2F65C8E4) TLName() string     { return "dialogPeerCommunity" }
func (*ConstructorDialogPeerCommunity_2F65C8E4) isBoxedDialogPeer() {}
func NewConstructorDialogPeerCommunity_2F65C8E4() *ConstructorDialogPeerCommunity_2F65C8E4 {
	return &ConstructorDialogPeerCommunity_2F65C8E4{}
}

type ConstructorDialogPeerFolder_514519E2 struct {
	FFolderId1 int32
}

func (*ConstructorDialogPeerFolder_514519E2) TLID() uint32       { return 0x514519e2 }
func (*ConstructorDialogPeerFolder_514519E2) TLName() string     { return "dialogPeerFolder" }
func (*ConstructorDialogPeerFolder_514519E2) isBoxedDialogPeer() {}
func NewConstructorDialogPeerFolder_514519E2() *ConstructorDialogPeerFolder_514519E2 {
	return &ConstructorDialogPeerFolder_514519E2{}
}

type ConstructorEmojiKeyword_D5B3B9F9 struct {
	FKeyword1   core.String
	FEmoticons2 []core.String
}

func (*ConstructorEmojiKeyword_D5B3B9F9) TLID() uint32         { return 0xd5b3b9f9 }
func (*ConstructorEmojiKeyword_D5B3B9F9) TLName() string       { return "emojiKeyword" }
func (*ConstructorEmojiKeyword_D5B3B9F9) isBoxedEmojiKeyword() {}
func NewConstructorEmojiKeyword_D5B3B9F9() *ConstructorEmojiKeyword_D5B3B9F9 {
	return &ConstructorEmojiKeyword_D5B3B9F9{}
}

type ConstructorEmojiKeywordDeleted_236DF622 struct {
	FKeyword1   core.String
	FEmoticons2 []core.String
}

func (*ConstructorEmojiKeywordDeleted_236DF622) TLID() uint32         { return 0x236df622 }
func (*ConstructorEmojiKeywordDeleted_236DF622) TLName() string       { return "emojiKeywordDeleted" }
func (*ConstructorEmojiKeywordDeleted_236DF622) isBoxedEmojiKeyword() {}
func NewConstructorEmojiKeywordDeleted_236DF622() *ConstructorEmojiKeywordDeleted_236DF622 {
	return &ConstructorEmojiKeywordDeleted_236DF622{}
}

type ConstructorEmojiKeywordsDifference_5CC761BD struct {
	FLangCode1    core.String
	FFromVersion2 int32
	FVersion3     int32
	FKeywords4    []core.Value
}

func (*ConstructorEmojiKeywordsDifference_5CC761BD) TLID() uint32                    { return 0x5cc761bd }
func (*ConstructorEmojiKeywordsDifference_5CC761BD) TLName() string                  { return "emojiKeywordsDifference" }
func (*ConstructorEmojiKeywordsDifference_5CC761BD) isBoxedEmojiKeywordsDifference() {}
func NewConstructorEmojiKeywordsDifference_5CC761BD() *ConstructorEmojiKeywordsDifference_5CC761BD {
	return &ConstructorEmojiKeywordsDifference_5CC761BD{}
}

type ConstructorEmojiLanguage_B3FB5361 struct {
	FLangCode1 core.String
}

func (*ConstructorEmojiLanguage_B3FB5361) TLID() uint32          { return 0xb3fb5361 }
func (*ConstructorEmojiLanguage_B3FB5361) TLName() string        { return "emojiLanguage" }
func (*ConstructorEmojiLanguage_B3FB5361) isBoxedEmojiLanguage() {}
func NewConstructorEmojiLanguage_B3FB5361() *ConstructorEmojiLanguage_B3FB5361 {
	return &ConstructorEmojiLanguage_B3FB5361{}
}

type ConstructorEmojiURL_A575739D struct {
	FUrl1 core.String
}

func (*ConstructorEmojiURL_A575739D) TLID() uint32     { return 0xa575739d }
func (*ConstructorEmojiURL_A575739D) TLName() string   { return "emojiURL" }
func (*ConstructorEmojiURL_A575739D) isBoxedEmojiURL() {}
func NewConstructorEmojiURL_A575739D() *ConstructorEmojiURL_A575739D {
	return &ConstructorEmojiURL_A575739D{}
}

type ConstructorFileHash_F39B035C struct {
	FOffset1 int64
	FLimit2  int32
	FHash3   core.Bytes
}

func (*ConstructorFileHash_F39B035C) TLID() uint32     { return 0xf39b035c }
func (*ConstructorFileHash_F39B035C) TLName() string   { return "fileHash" }
func (*ConstructorFileHash_F39B035C) isBoxedFileHash() {}
func NewConstructorFileHash_F39B035C() *ConstructorFileHash_F39B035C {
	return &ConstructorFileHash_F39B035C{}
}

type ConstructorFolder_FF544E65 struct {
	FFlags1                     uint32
	FAutofillNewBroadcasts2     bool
	FAutofillPublicGroups3      bool
	FAutofillNewCorrespondents4 bool
	FId5                        int32
	FTitle6                     core.String
	FPhoto7                     core.Value
}

func (*ConstructorFolder_FF544E65) TLID() uint32   { return 0xff544e65 }
func (*ConstructorFolder_FF544E65) TLName() string { return "folder" }
func (*ConstructorFolder_FF544E65) isBoxedFolder() {}
func NewConstructorFolder_FF544E65() *ConstructorFolder_FF544E65 {
	return &ConstructorFolder_FF544E65{}
}

type ConstructorFolderPeer_E9BAA668 struct {
	FPeer1     core.Value
	FFolderId2 int32
}

func (*ConstructorFolderPeer_E9BAA668) TLID() uint32       { return 0xe9baa668 }
func (*ConstructorFolderPeer_E9BAA668) TLName() string     { return "folderPeer" }
func (*ConstructorFolderPeer_E9BAA668) isBoxedFolderPeer() {}
func NewConstructorFolderPeer_E9BAA668() *ConstructorFolderPeer_E9BAA668 {
	return &ConstructorFolderPeer_E9BAA668{}
}

type ConstructorInputAppEvent_1D1B1245 struct {
	FTime1 float64
	FType2 core.String
	FPeer3 int64
	FData4 core.Value
}

func (*ConstructorInputAppEvent_1D1B1245) TLID() uint32          { return 0x1d1b1245 }
func (*ConstructorInputAppEvent_1D1B1245) TLName() string        { return "inputAppEvent" }
func (*ConstructorInputAppEvent_1D1B1245) isBoxedInputAppEvent() {}
func NewConstructorInputAppEvent_1D1B1245() *ConstructorInputAppEvent_1D1B1245 {
	return &ConstructorInputAppEvent_1D1B1245{}
}

type ConstructorInputCheckPasswordEmpty_9880F658 struct {
}

func (*ConstructorInputCheckPasswordEmpty_9880F658) TLID() uint32                  { return 0x9880f658 }
func (*ConstructorInputCheckPasswordEmpty_9880F658) TLName() string                { return "inputCheckPasswordEmpty" }
func (*ConstructorInputCheckPasswordEmpty_9880F658) isBoxedInputCheckPasswordSRP() {}
func NewConstructorInputCheckPasswordEmpty_9880F658() *ConstructorInputCheckPasswordEmpty_9880F658 {
	return &ConstructorInputCheckPasswordEmpty_9880F658{}
}

type ConstructorInputCheckPasswordSRP_D27FF082 struct {
	FSrpId1 int64
	FA2     core.Bytes
	FM13    core.Bytes
}

func (*ConstructorInputCheckPasswordSRP_D27FF082) TLID() uint32                  { return 0xd27ff082 }
func (*ConstructorInputCheckPasswordSRP_D27FF082) TLName() string                { return "inputCheckPasswordSRP" }
func (*ConstructorInputCheckPasswordSRP_D27FF082) isBoxedInputCheckPasswordSRP() {}
func NewConstructorInputCheckPasswordSRP_D27FF082() *ConstructorInputCheckPasswordSRP_D27FF082 {
	return &ConstructorInputCheckPasswordSRP_D27FF082{}
}

type ConstructorInputClientProxy_75588B3F struct {
	FAddress1 core.String
	FPort2    int32
}

func (*ConstructorInputClientProxy_75588B3F) TLID() uint32             { return 0x75588b3f }
func (*ConstructorInputClientProxy_75588B3F) TLName() string           { return "inputClientProxy" }
func (*ConstructorInputClientProxy_75588B3F) isBoxedInputClientProxy() {}
func NewConstructorInputClientProxy_75588B3F() *ConstructorInputClientProxy_75588B3F {
	return &ConstructorInputClientProxy_75588B3F{}
}

type ConstructorInputDialogPeer_FCAAFEB7 struct {
	FPeer1 core.Value
}

func (*ConstructorInputDialogPeer_FCAAFEB7) TLID() uint32            { return 0xfcaafeb7 }
func (*ConstructorInputDialogPeer_FCAAFEB7) TLName() string          { return "inputDialogPeer" }
func (*ConstructorInputDialogPeer_FCAAFEB7) isBoxedInputDialogPeer() {}
func NewConstructorInputDialogPeer_FCAAFEB7() *ConstructorInputDialogPeer_FCAAFEB7 {
	return &ConstructorInputDialogPeer_FCAAFEB7{}
}

type ConstructorInputDialogPeerCommunity_69EF72C4 struct {
	FCommunity1 core.Value
}

func (*ConstructorInputDialogPeerCommunity_69EF72C4) TLID() uint32 { return 0x69ef72c4 }
func (*ConstructorInputDialogPeerCommunity_69EF72C4) TLName() string {
	return "inputDialogPeerCommunity"
}
func (*ConstructorInputDialogPeerCommunity_69EF72C4) isBoxedInputDialogPeer() {}
func NewConstructorInputDialogPeerCommunity_69EF72C4() *ConstructorInputDialogPeerCommunity_69EF72C4 {
	return &ConstructorInputDialogPeerCommunity_69EF72C4{}
}

type ConstructorInputDialogPeerFolder_64600527 struct {
	FFolderId1 int32
}

func (*ConstructorInputDialogPeerFolder_64600527) TLID() uint32            { return 0x64600527 }
func (*ConstructorInputDialogPeerFolder_64600527) TLName() string          { return "inputDialogPeerFolder" }
func (*ConstructorInputDialogPeerFolder_64600527) isBoxedInputDialogPeer() {}
func NewConstructorInputDialogPeerFolder_64600527() *ConstructorInputDialogPeerFolder_64600527 {
	return &ConstructorInputDialogPeerFolder_64600527{}
}

type ConstructorInputFolderPeer_FBD2C296 struct {
	FPeer1     core.Value
	FFolderId2 int32
}

func (*ConstructorInputFolderPeer_FBD2C296) TLID() uint32            { return 0xfbd2c296 }
func (*ConstructorInputFolderPeer_FBD2C296) TLName() string          { return "inputFolderPeer" }
func (*ConstructorInputFolderPeer_FBD2C296) isBoxedInputFolderPeer() {}
func NewConstructorInputFolderPeer_FBD2C296() *ConstructorInputFolderPeer_FBD2C296 {
	return &ConstructorInputFolderPeer_FBD2C296{}
}

type ConstructorInputMessageCallbackQuery_ACFA1A7E struct {
	FId1      int32
	FQueryId2 int64
}

func (*ConstructorInputMessageCallbackQuery_ACFA1A7E) TLID() uint32 { return 0xacfa1a7e }
func (*ConstructorInputMessageCallbackQuery_ACFA1A7E) TLName() string {
	return "inputMessageCallbackQuery"
}
func (*ConstructorInputMessageCallbackQuery_ACFA1A7E) isBoxedInputMessage() {}
func NewConstructorInputMessageCallbackQuery_ACFA1A7E() *ConstructorInputMessageCallbackQuery_ACFA1A7E {
	return &ConstructorInputMessageCallbackQuery_ACFA1A7E{}
}

type ConstructorInputMessageID_A676A322 struct {
	FId1 int32
}

func (*ConstructorInputMessageID_A676A322) TLID() uint32         { return 0xa676a322 }
func (*ConstructorInputMessageID_A676A322) TLName() string       { return "inputMessageID" }
func (*ConstructorInputMessageID_A676A322) isBoxedInputMessage() {}
func NewConstructorInputMessageID_A676A322() *ConstructorInputMessageID_A676A322 {
	return &ConstructorInputMessageID_A676A322{}
}

type ConstructorInputMessagePinned_86872538 struct {
}

func (*ConstructorInputMessagePinned_86872538) TLID() uint32         { return 0x86872538 }
func (*ConstructorInputMessagePinned_86872538) TLName() string       { return "inputMessagePinned" }
func (*ConstructorInputMessagePinned_86872538) isBoxedInputMessage() {}
func NewConstructorInputMessagePinned_86872538() *ConstructorInputMessagePinned_86872538 {
	return &ConstructorInputMessagePinned_86872538{}
}

type ConstructorInputMessageReplyTo_BAD88395 struct {
	FId1 int32
}

func (*ConstructorInputMessageReplyTo_BAD88395) TLID() uint32         { return 0xbad88395 }
func (*ConstructorInputMessageReplyTo_BAD88395) TLName() string       { return "inputMessageReplyTo" }
func (*ConstructorInputMessageReplyTo_BAD88395) isBoxedInputMessage() {}
func NewConstructorInputMessageReplyTo_BAD88395() *ConstructorInputMessageReplyTo_BAD88395 {
	return &ConstructorInputMessageReplyTo_BAD88395{}
}

type ConstructorInputPollAnswer_199FED96 struct {
	FFlags1 uint32
	FText2  core.Value
	FMedia3 core.Value
}

func (*ConstructorInputPollAnswer_199FED96) TLID() uint32       { return 0x199fed96 }
func (*ConstructorInputPollAnswer_199FED96) TLName() string     { return "inputPollAnswer" }
func (*ConstructorInputPollAnswer_199FED96) isBoxedPollAnswer() {}
func NewConstructorInputPollAnswer_199FED96() *ConstructorInputPollAnswer_199FED96 {
	return &ConstructorInputPollAnswer_199FED96{}
}

type ConstructorInputSecureFile_5367E5BE struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputSecureFile_5367E5BE) TLID() uint32            { return 0x5367e5be }
func (*ConstructorInputSecureFile_5367E5BE) TLName() string          { return "inputSecureFile" }
func (*ConstructorInputSecureFile_5367E5BE) isBoxedInputSecureFile() {}
func NewConstructorInputSecureFile_5367E5BE() *ConstructorInputSecureFile_5367E5BE {
	return &ConstructorInputSecureFile_5367E5BE{}
}

type ConstructorInputSecureFileUploaded_3334B0F0 struct {
	FId1          int64
	FParts2       int32
	FMd5Checksum3 core.String
	FFileHash4    core.Bytes
	FSecret5      core.Bytes
}

func (*ConstructorInputSecureFileUploaded_3334B0F0) TLID() uint32            { return 0x3334b0f0 }
func (*ConstructorInputSecureFileUploaded_3334B0F0) TLName() string          { return "inputSecureFileUploaded" }
func (*ConstructorInputSecureFileUploaded_3334B0F0) isBoxedInputSecureFile() {}
func NewConstructorInputSecureFileUploaded_3334B0F0() *ConstructorInputSecureFileUploaded_3334B0F0 {
	return &ConstructorInputSecureFileUploaded_3334B0F0{}
}

type ConstructorInputSecureValue_DB21D0A7 struct {
	FFlags1       uint32
	FType2        core.Value
	FData3        core.Value
	FFrontSide4   core.Value
	FReverseSide5 core.Value
	FSelfie6      core.Value
	FTranslation7 *[]core.Value
	FFiles8       *[]core.Value
	FPlainData9   core.Value
}

func (*ConstructorInputSecureValue_DB21D0A7) TLID() uint32             { return 0xdb21d0a7 }
func (*ConstructorInputSecureValue_DB21D0A7) TLName() string           { return "inputSecureValue" }
func (*ConstructorInputSecureValue_DB21D0A7) isBoxedInputSecureValue() {}
func NewConstructorInputSecureValue_DB21D0A7() *ConstructorInputSecureValue_DB21D0A7 {
	return &ConstructorInputSecureValue_DB21D0A7{}
}

type ConstructorInputSingleMedia_1CC6E91F struct {
	FFlags1    uint32
	FMedia2    core.Value
	FRandomId3 int64
	FMessage4  core.String
	FEntities5 *[]core.Value
}

func (*ConstructorInputSingleMedia_1CC6E91F) TLID() uint32             { return 0x1cc6e91f }
func (*ConstructorInputSingleMedia_1CC6E91F) TLName() string           { return "inputSingleMedia" }
func (*ConstructorInputSingleMedia_1CC6E91F) isBoxedInputSingleMedia() {}
func NewConstructorInputSingleMedia_1CC6E91F() *ConstructorInputSingleMedia_1CC6E91F {
	return &ConstructorInputSingleMedia_1CC6E91F{}
}

type ConstructorInputTheme_3C5693E9 struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputTheme_3C5693E9) TLID() uint32       { return 0x3c5693e9 }
func (*ConstructorInputTheme_3C5693E9) TLName() string     { return "inputTheme" }
func (*ConstructorInputTheme_3C5693E9) isBoxedInputTheme() {}
func NewConstructorInputTheme_3C5693E9() *ConstructorInputTheme_3C5693E9 {
	return &ConstructorInputTheme_3C5693E9{}
}

type ConstructorInputThemeSlug_F5890DF1 struct {
	FSlug1 core.String
}

func (*ConstructorInputThemeSlug_F5890DF1) TLID() uint32       { return 0xf5890df1 }
func (*ConstructorInputThemeSlug_F5890DF1) TLName() string     { return "inputThemeSlug" }
func (*ConstructorInputThemeSlug_F5890DF1) isBoxedInputTheme() {}
func NewConstructorInputThemeSlug_F5890DF1() *ConstructorInputThemeSlug_F5890DF1 {
	return &ConstructorInputThemeSlug_F5890DF1{}
}

type ConstructorInputWallPaper_E630B979 struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputWallPaper_E630B979) TLID() uint32           { return 0xe630b979 }
func (*ConstructorInputWallPaper_E630B979) TLName() string         { return "inputWallPaper" }
func (*ConstructorInputWallPaper_E630B979) isBoxedInputWallPaper() {}
func NewConstructorInputWallPaper_E630B979() *ConstructorInputWallPaper_E630B979 {
	return &ConstructorInputWallPaper_E630B979{}
}

type ConstructorInputWallPaperNoFile_967A462E struct {
	FId1 int64
}

func (*ConstructorInputWallPaperNoFile_967A462E) TLID() uint32           { return 0x967a462e }
func (*ConstructorInputWallPaperNoFile_967A462E) TLName() string         { return "inputWallPaperNoFile" }
func (*ConstructorInputWallPaperNoFile_967A462E) isBoxedInputWallPaper() {}
func NewConstructorInputWallPaperNoFile_967A462E() *ConstructorInputWallPaperNoFile_967A462E {
	return &ConstructorInputWallPaperNoFile_967A462E{}
}

type ConstructorInputWallPaperSlug_72091C80 struct {
	FSlug1 core.String
}

func (*ConstructorInputWallPaperSlug_72091C80) TLID() uint32           { return 0x72091c80 }
func (*ConstructorInputWallPaperSlug_72091C80) TLName() string         { return "inputWallPaperSlug" }
func (*ConstructorInputWallPaperSlug_72091C80) isBoxedInputWallPaper() {}
func NewConstructorInputWallPaperSlug_72091C80() *ConstructorInputWallPaperSlug_72091C80 {
	return &ConstructorInputWallPaperSlug_72091C80{}
}

type ConstructorJsonArray_F7444763 struct {
	FValue1 []core.Value
}

func (*ConstructorJsonArray_F7444763) TLID() uint32      { return 0xf7444763 }
func (*ConstructorJsonArray_F7444763) TLName() string    { return "jsonArray" }
func (*ConstructorJsonArray_F7444763) isBoxedJSONValue() {}
func NewConstructorJsonArray_F7444763() *ConstructorJsonArray_F7444763 {
	return &ConstructorJsonArray_F7444763{}
}

type ConstructorJsonBool_C7345E6A struct {
	FValue1 core.Value
}

func (*ConstructorJsonBool_C7345E6A) TLID() uint32      { return 0xc7345e6a }
func (*ConstructorJsonBool_C7345E6A) TLName() string    { return "jsonBool" }
func (*ConstructorJsonBool_C7345E6A) isBoxedJSONValue() {}
func NewConstructorJsonBool_C7345E6A() *ConstructorJsonBool_C7345E6A {
	return &ConstructorJsonBool_C7345E6A{}
}

type ConstructorJsonNull_3F6D7B68 struct {
}

func (*ConstructorJsonNull_3F6D7B68) TLID() uint32      { return 0x3f6d7b68 }
func (*ConstructorJsonNull_3F6D7B68) TLName() string    { return "jsonNull" }
func (*ConstructorJsonNull_3F6D7B68) isBoxedJSONValue() {}
func NewConstructorJsonNull_3F6D7B68() *ConstructorJsonNull_3F6D7B68 {
	return &ConstructorJsonNull_3F6D7B68{}
}

type ConstructorJsonNumber_2BE0DFA4 struct {
	FValue1 float64
}

func (*ConstructorJsonNumber_2BE0DFA4) TLID() uint32      { return 0x2be0dfa4 }
func (*ConstructorJsonNumber_2BE0DFA4) TLName() string    { return "jsonNumber" }
func (*ConstructorJsonNumber_2BE0DFA4) isBoxedJSONValue() {}
func NewConstructorJsonNumber_2BE0DFA4() *ConstructorJsonNumber_2BE0DFA4 {
	return &ConstructorJsonNumber_2BE0DFA4{}
}

type ConstructorJsonObject_99C1D49D struct {
	FValue1 []core.Value
}

func (*ConstructorJsonObject_99C1D49D) TLID() uint32      { return 0x99c1d49d }
func (*ConstructorJsonObject_99C1D49D) TLName() string    { return "jsonObject" }
func (*ConstructorJsonObject_99C1D49D) isBoxedJSONValue() {}
func NewConstructorJsonObject_99C1D49D() *ConstructorJsonObject_99C1D49D {
	return &ConstructorJsonObject_99C1D49D{}
}

type ConstructorJsonObjectValue_C0DE1BD9 struct {
	FKey1   core.String
	FValue2 core.Value
}

func (*ConstructorJsonObjectValue_C0DE1BD9) TLID() uint32            { return 0xc0de1bd9 }
func (*ConstructorJsonObjectValue_C0DE1BD9) TLName() string          { return "jsonObjectValue" }
func (*ConstructorJsonObjectValue_C0DE1BD9) isBoxedJSONObjectValue() {}
func NewConstructorJsonObjectValue_C0DE1BD9() *ConstructorJsonObjectValue_C0DE1BD9 {
	return &ConstructorJsonObjectValue_C0DE1BD9{}
}

type ConstructorJsonString_B71E767A struct {
	FValue1 core.String
}

func (*ConstructorJsonString_B71E767A) TLID() uint32      { return 0xb71e767a }
func (*ConstructorJsonString_B71E767A) TLName() string    { return "jsonString" }
func (*ConstructorJsonString_B71E767A) isBoxedJSONValue() {}
func NewConstructorJsonString_B71E767A() *ConstructorJsonString_B71E767A {
	return &ConstructorJsonString_B71E767A{}
}

type ConstructorPage_98657F0D struct {
	FFlags1     uint32
	FPart2      bool
	FRtl3       bool
	FV24        bool
	FUrl5       core.String
	FBlocks6    []core.Value
	FPhotos7    []core.Value
	FDocuments8 []core.Value
	FViews9     *int32
}

func (*ConstructorPage_98657F0D) TLID() uint32               { return 0x98657f0d }
func (*ConstructorPage_98657F0D) TLName() string             { return "page" }
func (*ConstructorPage_98657F0D) isBoxedPage()               {}
func NewConstructorPage_98657F0D() *ConstructorPage_98657F0D { return &ConstructorPage_98657F0D{} }

type ConstructorPageCaption_6F747657 struct {
	FText1   core.Value
	FCredit2 core.Value
}

func (*ConstructorPageCaption_6F747657) TLID() uint32        { return 0x6f747657 }
func (*ConstructorPageCaption_6F747657) TLName() string      { return "pageCaption" }
func (*ConstructorPageCaption_6F747657) isBoxedPageCaption() {}
func NewConstructorPageCaption_6F747657() *ConstructorPageCaption_6F747657 {
	return &ConstructorPageCaption_6F747657{}
}

type ConstructorPageListItemBlocks_63CA67AA struct {
	FFlags1    uint32
	FCheckbox2 bool
	FChecked3  bool
	FBlocks4   []core.Value
}

func (*ConstructorPageListItemBlocks_63CA67AA) TLID() uint32         { return 0x63ca67aa }
func (*ConstructorPageListItemBlocks_63CA67AA) TLName() string       { return "pageListItemBlocks" }
func (*ConstructorPageListItemBlocks_63CA67AA) isBoxedPageListItem() {}
func NewConstructorPageListItemBlocks_63CA67AA() *ConstructorPageListItemBlocks_63CA67AA {
	return &ConstructorPageListItemBlocks_63CA67AA{}
}

type ConstructorPageListItemText_2F58683C struct {
	FFlags1    uint32
	FCheckbox2 bool
	FChecked3  bool
	FText4     core.Value
}

func (*ConstructorPageListItemText_2F58683C) TLID() uint32         { return 0x2f58683c }
func (*ConstructorPageListItemText_2F58683C) TLName() string       { return "pageListItemText" }
func (*ConstructorPageListItemText_2F58683C) isBoxedPageListItem() {}
func NewConstructorPageListItemText_2F58683C() *ConstructorPageListItemText_2F58683C {
	return &ConstructorPageListItemText_2F58683C{}
}

type ConstructorPageListOrderedItemBlocks_8FF2D5F0 struct {
	FFlags1    uint32
	FCheckbox2 bool
	FChecked3  bool
	FNum4      *core.String
	FBlocks5   []core.Value
	FValue6    *int32
	FType7     *core.String
}

func (*ConstructorPageListOrderedItemBlocks_8FF2D5F0) TLID() uint32 { return 0x8ff2d5f0 }
func (*ConstructorPageListOrderedItemBlocks_8FF2D5F0) TLName() string {
	return "pageListOrderedItemBlocks"
}
func (*ConstructorPageListOrderedItemBlocks_8FF2D5F0) isBoxedPageListOrderedItem() {}
func NewConstructorPageListOrderedItemBlocks_8FF2D5F0() *ConstructorPageListOrderedItemBlocks_8FF2D5F0 {
	return &ConstructorPageListOrderedItemBlocks_8FF2D5F0{}
}

type ConstructorPageListOrderedItemText_15031189 struct {
	FFlags1    uint32
	FCheckbox2 bool
	FChecked3  bool
	FNum4      *core.String
	FText5     core.Value
	FValue6    *int32
	FType7     *core.String
}

func (*ConstructorPageListOrderedItemText_15031189) TLID() uint32                { return 0x15031189 }
func (*ConstructorPageListOrderedItemText_15031189) TLName() string              { return "pageListOrderedItemText" }
func (*ConstructorPageListOrderedItemText_15031189) isBoxedPageListOrderedItem() {}
func NewConstructorPageListOrderedItemText_15031189() *ConstructorPageListOrderedItemText_15031189 {
	return &ConstructorPageListOrderedItemText_15031189{}
}

type ConstructorPageRelatedArticle_B390DC08 struct {
	FFlags1         uint32
	FUrl2           core.String
	FWebpageId3     int64
	FTitle4         *core.String
	FDescription5   *core.String
	FPhotoId6       *int64
	FAuthor7        *core.String
	FPublishedDate8 *int32
}

func (*ConstructorPageRelatedArticle_B390DC08) TLID() uint32               { return 0xb390dc08 }
func (*ConstructorPageRelatedArticle_B390DC08) TLName() string             { return "pageRelatedArticle" }
func (*ConstructorPageRelatedArticle_B390DC08) isBoxedPageRelatedArticle() {}
func NewConstructorPageRelatedArticle_B390DC08() *ConstructorPageRelatedArticle_B390DC08 {
	return &ConstructorPageRelatedArticle_B390DC08{}
}

type ConstructorPageTableCell_34566B6A struct {
	FFlags1        uint32
	FHeader2       bool
	FAlignCenter3  bool
	FAlignRight4   bool
	FValignMiddle5 bool
	FValignBottom6 bool
	FText7         core.Value
	FColspan8      *int32
	FRowspan9      *int32
}

func (*ConstructorPageTableCell_34566B6A) TLID() uint32          { return 0x34566b6a }
func (*ConstructorPageTableCell_34566B6A) TLName() string        { return "pageTableCell" }
func (*ConstructorPageTableCell_34566B6A) isBoxedPageTableCell() {}
func NewConstructorPageTableCell_34566B6A() *ConstructorPageTableCell_34566B6A {
	return &ConstructorPageTableCell_34566B6A{}
}

type ConstructorPageTableRow_E0C0C5E5 struct {
	FCells1 []core.Value
}

func (*ConstructorPageTableRow_E0C0C5E5) TLID() uint32         { return 0xe0c0c5e5 }
func (*ConstructorPageTableRow_E0C0C5E5) TLName() string       { return "pageTableRow" }
func (*ConstructorPageTableRow_E0C0C5E5) isBoxedPageTableRow() {}
func NewConstructorPageTableRow_E0C0C5E5() *ConstructorPageTableRow_E0C0C5E5 {
	return &ConstructorPageTableRow_E0C0C5E5{}
}

type ConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A struct {
	FSalt11 core.Bytes
	FSalt22 core.Bytes
	FG3     int32
	FP4     core.Bytes
}

func (*ConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A) TLID() uint32 {
	return 0x3a912d4a
}
func (*ConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A) TLName() string {
	return "passwordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow"
}
func (*ConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A) isBoxedPasswordKdfAlgo() {
}
func NewConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A() *ConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A {
	return &ConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A{}
}

type ConstructorPasswordKdfAlgoUnknown_D45AB096 struct {
}

func (*ConstructorPasswordKdfAlgoUnknown_D45AB096) TLID() uint32            { return 0xd45ab096 }
func (*ConstructorPasswordKdfAlgoUnknown_D45AB096) TLName() string          { return "passwordKdfAlgoUnknown" }
func (*ConstructorPasswordKdfAlgoUnknown_D45AB096) isBoxedPasswordKdfAlgo() {}
func NewConstructorPasswordKdfAlgoUnknown_D45AB096() *ConstructorPasswordKdfAlgoUnknown_D45AB096 {
	return &ConstructorPasswordKdfAlgoUnknown_D45AB096{}
}

type ConstructorPeerLocated_CA461B5D struct {
	FPeer1     core.Value
	FExpires2  int32
	FDistance3 int32
}

func (*ConstructorPeerLocated_CA461B5D) TLID() uint32        { return 0xca461b5d }
func (*ConstructorPeerLocated_CA461B5D) TLName() string      { return "peerLocated" }
func (*ConstructorPeerLocated_CA461B5D) isBoxedPeerLocated() {}
func NewConstructorPeerLocated_CA461B5D() *ConstructorPeerLocated_CA461B5D {
	return &ConstructorPeerLocated_CA461B5D{}
}

type ConstructorPeerSelfLocated_F8EC284B struct {
	FExpires1 int32
}

func (*ConstructorPeerSelfLocated_F8EC284B) TLID() uint32        { return 0xf8ec284b }
func (*ConstructorPeerSelfLocated_F8EC284B) TLName() string      { return "peerSelfLocated" }
func (*ConstructorPeerSelfLocated_F8EC284B) isBoxedPeerLocated() {}
func NewConstructorPeerSelfLocated_F8EC284B() *ConstructorPeerSelfLocated_F8EC284B {
	return &ConstructorPeerSelfLocated_F8EC284B{}
}

type ConstructorPoll_966E2DBF struct {
	FId1                     int64
	FFlags2                  uint32
	FClosed3                 bool
	FPublicVoters4           bool
	FMultipleChoice5         bool
	FQuiz6                   bool
	FOpenAnswers7            bool
	FRevotingDisabled8       bool
	FShuffleAnswers9         bool
	FHideResultsUntilClose10 bool
	FCreator11               bool
	FSubscribersOnly12       bool
	FQuestion13              core.Value
	FAnswers14               []core.Value
	FClosePeriod15           *int32
	FCloseDate16             *int32
	FCountriesIso217         *[]core.String
	FHash18                  int64
}

func (*ConstructorPoll_966E2DBF) TLID() uint32               { return 0x966e2dbf }
func (*ConstructorPoll_966E2DBF) TLName() string             { return "poll" }
func (*ConstructorPoll_966E2DBF) isBoxedPoll()               {}
func NewConstructorPoll_966E2DBF() *ConstructorPoll_966E2DBF { return &ConstructorPoll_966E2DBF{} }

type ConstructorPollAnswer_4B7D786A struct {
	FFlags1   uint32
	FText2    core.Value
	FOption3  core.Bytes
	FMedia4   core.Value
	FAddedBy5 core.Value
	FDate6    *int32
}

func (*ConstructorPollAnswer_4B7D786A) TLID() uint32       { return 0x4b7d786a }
func (*ConstructorPollAnswer_4B7D786A) TLName() string     { return "pollAnswer" }
func (*ConstructorPollAnswer_4B7D786A) isBoxedPollAnswer() {}
func NewConstructorPollAnswer_4B7D786A() *ConstructorPollAnswer_4B7D786A {
	return &ConstructorPollAnswer_4B7D786A{}
}

type ConstructorPollAnswerVoters_3645230A struct {
	FFlags1        uint32
	FChosen2       bool
	FCorrect3      bool
	FOption4       core.Bytes
	FVoters5       *int32
	FRecentVoters6 *[]core.Value
}

func (*ConstructorPollAnswerVoters_3645230A) TLID() uint32             { return 0x3645230a }
func (*ConstructorPollAnswerVoters_3645230A) TLName() string           { return "pollAnswerVoters" }
func (*ConstructorPollAnswerVoters_3645230A) isBoxedPollAnswerVoters() {}
func NewConstructorPollAnswerVoters_3645230A() *ConstructorPollAnswerVoters_3645230A {
	return &ConstructorPollAnswerVoters_3645230A{}
}

type ConstructorPollResults_BA7BB15E struct {
	FFlags1            uint32
	FMin2              bool
	FHasUnreadVotes3   bool
	FCanViewStats4     bool
	FResults5          *[]core.Value
	FTotalVoters6      *int32
	FRecentVoters7     *[]core.Value
	FSolution8         *core.String
	FSolutionEntities9 *[]core.Value
	FSolutionMedia10   core.Value
}

func (*ConstructorPollResults_BA7BB15E) TLID() uint32        { return 0xba7bb15e }
func (*ConstructorPollResults_BA7BB15E) TLName() string      { return "pollResults" }
func (*ConstructorPollResults_BA7BB15E) isBoxedPollResults() {}
func NewConstructorPollResults_BA7BB15E() *ConstructorPollResults_BA7BB15E {
	return &ConstructorPollResults_BA7BB15E{}
}

type ConstructorPopularContact_5CE14175 struct {
	FClientId1  int64
	FImporters2 int32
}

func (*ConstructorPopularContact_5CE14175) TLID() uint32           { return 0x5ce14175 }
func (*ConstructorPopularContact_5CE14175) TLName() string         { return "popularContact" }
func (*ConstructorPopularContact_5CE14175) isBoxedPopularContact() {}
func NewConstructorPopularContact_5CE14175() *ConstructorPopularContact_5CE14175 {
	return &ConstructorPopularContact_5CE14175{}
}

type ConstructorRecentMeUrlChat_B2DA71D2 struct {
	FUrl1    core.String
	FChatId2 int64
}

func (*ConstructorRecentMeUrlChat_B2DA71D2) TLID() uint32        { return 0xb2da71d2 }
func (*ConstructorRecentMeUrlChat_B2DA71D2) TLName() string      { return "recentMeUrlChat" }
func (*ConstructorRecentMeUrlChat_B2DA71D2) isBoxedRecentMeUrl() {}
func NewConstructorRecentMeUrlChat_B2DA71D2() *ConstructorRecentMeUrlChat_B2DA71D2 {
	return &ConstructorRecentMeUrlChat_B2DA71D2{}
}

type ConstructorRecentMeUrlChatInvite_EB49081D struct {
	FUrl1        core.String
	FChatInvite2 core.Value
}

func (*ConstructorRecentMeUrlChatInvite_EB49081D) TLID() uint32        { return 0xeb49081d }
func (*ConstructorRecentMeUrlChatInvite_EB49081D) TLName() string      { return "recentMeUrlChatInvite" }
func (*ConstructorRecentMeUrlChatInvite_EB49081D) isBoxedRecentMeUrl() {}
func NewConstructorRecentMeUrlChatInvite_EB49081D() *ConstructorRecentMeUrlChatInvite_EB49081D {
	return &ConstructorRecentMeUrlChatInvite_EB49081D{}
}

type ConstructorRecentMeUrlStickerSet_BC0A57DC struct {
	FUrl1 core.String
	FSet2 core.Value
}

func (*ConstructorRecentMeUrlStickerSet_BC0A57DC) TLID() uint32        { return 0xbc0a57dc }
func (*ConstructorRecentMeUrlStickerSet_BC0A57DC) TLName() string      { return "recentMeUrlStickerSet" }
func (*ConstructorRecentMeUrlStickerSet_BC0A57DC) isBoxedRecentMeUrl() {}
func NewConstructorRecentMeUrlStickerSet_BC0A57DC() *ConstructorRecentMeUrlStickerSet_BC0A57DC {
	return &ConstructorRecentMeUrlStickerSet_BC0A57DC{}
}

type ConstructorRecentMeUrlUnknown_46E1D13D struct {
	FUrl1 core.String
}

func (*ConstructorRecentMeUrlUnknown_46E1D13D) TLID() uint32        { return 0x46e1d13d }
func (*ConstructorRecentMeUrlUnknown_46E1D13D) TLName() string      { return "recentMeUrlUnknown" }
func (*ConstructorRecentMeUrlUnknown_46E1D13D) isBoxedRecentMeUrl() {}
func NewConstructorRecentMeUrlUnknown_46E1D13D() *ConstructorRecentMeUrlUnknown_46E1D13D {
	return &ConstructorRecentMeUrlUnknown_46E1D13D{}
}

type ConstructorRecentMeUrlUser_B92C09E2 struct {
	FUrl1    core.String
	FUserId2 int64
}

func (*ConstructorRecentMeUrlUser_B92C09E2) TLID() uint32        { return 0xb92c09e2 }
func (*ConstructorRecentMeUrlUser_B92C09E2) TLName() string      { return "recentMeUrlUser" }
func (*ConstructorRecentMeUrlUser_B92C09E2) isBoxedRecentMeUrl() {}
func NewConstructorRecentMeUrlUser_B92C09E2() *ConstructorRecentMeUrlUser_B92C09E2 {
	return &ConstructorRecentMeUrlUser_B92C09E2{}
}

type ConstructorRestrictionReason_D072ACB4 struct {
	FPlatform1 core.String
	FReason2   core.String
	FText3     core.String
}

func (*ConstructorRestrictionReason_D072ACB4) TLID() uint32              { return 0xd072acb4 }
func (*ConstructorRestrictionReason_D072ACB4) TLName() string            { return "restrictionReason" }
func (*ConstructorRestrictionReason_D072ACB4) isBoxedRestrictionReason() {}
func NewConstructorRestrictionReason_D072ACB4() *ConstructorRestrictionReason_D072ACB4 {
	return &ConstructorRestrictionReason_D072ACB4{}
}

type ConstructorSavedPhoneContact_1142BD56 struct {
	FPhone1     core.String
	FFirstName2 core.String
	FLastName3  core.String
	FDate4      int32
}

func (*ConstructorSavedPhoneContact_1142BD56) TLID() uint32         { return 0x1142bd56 }
func (*ConstructorSavedPhoneContact_1142BD56) TLName() string       { return "savedPhoneContact" }
func (*ConstructorSavedPhoneContact_1142BD56) isBoxedSavedContact() {}
func NewConstructorSavedPhoneContact_1142BD56() *ConstructorSavedPhoneContact_1142BD56 {
	return &ConstructorSavedPhoneContact_1142BD56{}
}

type ConstructorSecureCredentialsEncrypted_33F0EA47 struct {
	FData1   core.Bytes
	FHash2   core.Bytes
	FSecret3 core.Bytes
}

func (*ConstructorSecureCredentialsEncrypted_33F0EA47) TLID() uint32 { return 0x33f0ea47 }
func (*ConstructorSecureCredentialsEncrypted_33F0EA47) TLName() string {
	return "secureCredentialsEncrypted"
}
func (*ConstructorSecureCredentialsEncrypted_33F0EA47) isBoxedSecureCredentialsEncrypted() {}
func NewConstructorSecureCredentialsEncrypted_33F0EA47() *ConstructorSecureCredentialsEncrypted_33F0EA47 {
	return &ConstructorSecureCredentialsEncrypted_33F0EA47{}
}

type ConstructorSecureData_8AEABEC3 struct {
	FData1     core.Bytes
	FDataHash2 core.Bytes
	FSecret3   core.Bytes
}

func (*ConstructorSecureData_8AEABEC3) TLID() uint32       { return 0x8aeabec3 }
func (*ConstructorSecureData_8AEABEC3) TLName() string     { return "secureData" }
func (*ConstructorSecureData_8AEABEC3) isBoxedSecureData() {}
func NewConstructorSecureData_8AEABEC3() *ConstructorSecureData_8AEABEC3 {
	return &ConstructorSecureData_8AEABEC3{}
}

type ConstructorSecureFile_7D09C27E struct {
	FId1         int64
	FAccessHash2 int64
	FSize3       int64
	FDcId4       int32
	FDate5       int32
	FFileHash6   core.Bytes
	FSecret7     core.Bytes
}

func (*ConstructorSecureFile_7D09C27E) TLID() uint32       { return 0x7d09c27e }
func (*ConstructorSecureFile_7D09C27E) TLName() string     { return "secureFile" }
func (*ConstructorSecureFile_7D09C27E) isBoxedSecureFile() {}
func NewConstructorSecureFile_7D09C27E() *ConstructorSecureFile_7D09C27E {
	return &ConstructorSecureFile_7D09C27E{}
}

type ConstructorSecureFileEmpty_64199744 struct {
}

func (*ConstructorSecureFileEmpty_64199744) TLID() uint32       { return 0x64199744 }
func (*ConstructorSecureFileEmpty_64199744) TLName() string     { return "secureFileEmpty" }
func (*ConstructorSecureFileEmpty_64199744) isBoxedSecureFile() {}
func NewConstructorSecureFileEmpty_64199744() *ConstructorSecureFileEmpty_64199744 {
	return &ConstructorSecureFileEmpty_64199744{}
}

type ConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0 struct {
	FSalt1 core.Bytes
}

func (*ConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0) TLID() uint32 {
	return 0xbbf2dda0
}
func (*ConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0) TLName() string {
	return "securePasswordKdfAlgoPBKDF2HMACSHA512iter100000"
}
func (*ConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0) isBoxedSecurePasswordKdfAlgo() {
}
func NewConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0() *ConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0 {
	return &ConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0{}
}

type ConstructorSecurePasswordKdfAlgoSHA512_86471D92 struct {
	FSalt1 core.Bytes
}

func (*ConstructorSecurePasswordKdfAlgoSHA512_86471D92) TLID() uint32 { return 0x86471d92 }
func (*ConstructorSecurePasswordKdfAlgoSHA512_86471D92) TLName() string {
	return "securePasswordKdfAlgoSHA512"
}
func (*ConstructorSecurePasswordKdfAlgoSHA512_86471D92) isBoxedSecurePasswordKdfAlgo() {}
func NewConstructorSecurePasswordKdfAlgoSHA512_86471D92() *ConstructorSecurePasswordKdfAlgoSHA512_86471D92 {
	return &ConstructorSecurePasswordKdfAlgoSHA512_86471D92{}
}

type ConstructorSecurePasswordKdfAlgoUnknown_004A8537 struct {
}

func (*ConstructorSecurePasswordKdfAlgoUnknown_004A8537) TLID() uint32 { return 0x004a8537 }
func (*ConstructorSecurePasswordKdfAlgoUnknown_004A8537) TLName() string {
	return "securePasswordKdfAlgoUnknown"
}
func (*ConstructorSecurePasswordKdfAlgoUnknown_004A8537) isBoxedSecurePasswordKdfAlgo() {}
func NewConstructorSecurePasswordKdfAlgoUnknown_004A8537() *ConstructorSecurePasswordKdfAlgoUnknown_004A8537 {
	return &ConstructorSecurePasswordKdfAlgoUnknown_004A8537{}
}

type ConstructorSecurePlainEmail_21EC5A5F struct {
	FEmail1 core.String
}

func (*ConstructorSecurePlainEmail_21EC5A5F) TLID() uint32            { return 0x21ec5a5f }
func (*ConstructorSecurePlainEmail_21EC5A5F) TLName() string          { return "securePlainEmail" }
func (*ConstructorSecurePlainEmail_21EC5A5F) isBoxedSecurePlainData() {}
func NewConstructorSecurePlainEmail_21EC5A5F() *ConstructorSecurePlainEmail_21EC5A5F {
	return &ConstructorSecurePlainEmail_21EC5A5F{}
}

type ConstructorSecurePlainPhone_7D6099DD struct {
	FPhone1 core.String
}

func (*ConstructorSecurePlainPhone_7D6099DD) TLID() uint32            { return 0x7d6099dd }
func (*ConstructorSecurePlainPhone_7D6099DD) TLName() string          { return "securePlainPhone" }
func (*ConstructorSecurePlainPhone_7D6099DD) isBoxedSecurePlainData() {}
func NewConstructorSecurePlainPhone_7D6099DD() *ConstructorSecurePlainPhone_7D6099DD {
	return &ConstructorSecurePlainPhone_7D6099DD{}
}

type ConstructorSecureRequiredType_829D99DA struct {
	FFlags1               uint32
	FNativeNames2         bool
	FSelfieRequired3      bool
	FTranslationRequired4 bool
	FType5                core.Value
}

func (*ConstructorSecureRequiredType_829D99DA) TLID() uint32               { return 0x829d99da }
func (*ConstructorSecureRequiredType_829D99DA) TLName() string             { return "secureRequiredType" }
func (*ConstructorSecureRequiredType_829D99DA) isBoxedSecureRequiredType() {}
func NewConstructorSecureRequiredType_829D99DA() *ConstructorSecureRequiredType_829D99DA {
	return &ConstructorSecureRequiredType_829D99DA{}
}

type ConstructorSecureRequiredTypeOneOf_027477B4 struct {
	FTypes1 []core.Value
}

func (*ConstructorSecureRequiredTypeOneOf_027477B4) TLID() uint32               { return 0x027477b4 }
func (*ConstructorSecureRequiredTypeOneOf_027477B4) TLName() string             { return "secureRequiredTypeOneOf" }
func (*ConstructorSecureRequiredTypeOneOf_027477B4) isBoxedSecureRequiredType() {}
func NewConstructorSecureRequiredTypeOneOf_027477B4() *ConstructorSecureRequiredTypeOneOf_027477B4 {
	return &ConstructorSecureRequiredTypeOneOf_027477B4{}
}

type ConstructorSecureSecretSettings_1527BCAC struct {
	FSecureAlgo1     core.Value
	FSecureSecret2   core.Bytes
	FSecureSecretId3 int64
}

func (*ConstructorSecureSecretSettings_1527BCAC) TLID() uint32                 { return 0x1527bcac }
func (*ConstructorSecureSecretSettings_1527BCAC) TLName() string               { return "secureSecretSettings" }
func (*ConstructorSecureSecretSettings_1527BCAC) isBoxedSecureSecretSettings() {}
func NewConstructorSecureSecretSettings_1527BCAC() *ConstructorSecureSecretSettings_1527BCAC {
	return &ConstructorSecureSecretSettings_1527BCAC{}
}

type ConstructorSecureValue_187FA0CA struct {
	FFlags1       uint32
	FType2        core.Value
	FData3        core.Value
	FFrontSide4   core.Value
	FReverseSide5 core.Value
	FSelfie6      core.Value
	FTranslation7 *[]core.Value
	FFiles8       *[]core.Value
	FPlainData9   core.Value
	FHash10       core.Bytes
}

func (*ConstructorSecureValue_187FA0CA) TLID() uint32        { return 0x187fa0ca }
func (*ConstructorSecureValue_187FA0CA) TLName() string      { return "secureValue" }
func (*ConstructorSecureValue_187FA0CA) isBoxedSecureValue() {}
func NewConstructorSecureValue_187FA0CA() *ConstructorSecureValue_187FA0CA {
	return &ConstructorSecureValue_187FA0CA{}
}

type ConstructorSecureValueError_869D758F struct {
	FType1 core.Value
	FHash2 core.Bytes
	FText3 core.String
}

func (*ConstructorSecureValueError_869D758F) TLID() uint32             { return 0x869d758f }
func (*ConstructorSecureValueError_869D758F) TLName() string           { return "secureValueError" }
func (*ConstructorSecureValueError_869D758F) isBoxedSecureValueError() {}
func NewConstructorSecureValueError_869D758F() *ConstructorSecureValueError_869D758F {
	return &ConstructorSecureValueError_869D758F{}
}

type ConstructorSecureValueErrorData_E8A40BD9 struct {
	FType1     core.Value
	FDataHash2 core.Bytes
	FField3    core.String
	FText4     core.String
}

func (*ConstructorSecureValueErrorData_E8A40BD9) TLID() uint32             { return 0xe8a40bd9 }
func (*ConstructorSecureValueErrorData_E8A40BD9) TLName() string           { return "secureValueErrorData" }
func (*ConstructorSecureValueErrorData_E8A40BD9) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorData_E8A40BD9() *ConstructorSecureValueErrorData_E8A40BD9 {
	return &ConstructorSecureValueErrorData_E8A40BD9{}
}

type ConstructorSecureValueErrorFile_7A700873 struct {
	FType1     core.Value
	FFileHash2 core.Bytes
	FText3     core.String
}

func (*ConstructorSecureValueErrorFile_7A700873) TLID() uint32             { return 0x7a700873 }
func (*ConstructorSecureValueErrorFile_7A700873) TLName() string           { return "secureValueErrorFile" }
func (*ConstructorSecureValueErrorFile_7A700873) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorFile_7A700873() *ConstructorSecureValueErrorFile_7A700873 {
	return &ConstructorSecureValueErrorFile_7A700873{}
}

type ConstructorSecureValueErrorFiles_666220E9 struct {
	FType1     core.Value
	FFileHash2 []core.Bytes
	FText3     core.String
}

func (*ConstructorSecureValueErrorFiles_666220E9) TLID() uint32             { return 0x666220e9 }
func (*ConstructorSecureValueErrorFiles_666220E9) TLName() string           { return "secureValueErrorFiles" }
func (*ConstructorSecureValueErrorFiles_666220E9) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorFiles_666220E9() *ConstructorSecureValueErrorFiles_666220E9 {
	return &ConstructorSecureValueErrorFiles_666220E9{}
}

type ConstructorSecureValueErrorFrontSide_00BE3DFA struct {
	FType1     core.Value
	FFileHash2 core.Bytes
	FText3     core.String
}

func (*ConstructorSecureValueErrorFrontSide_00BE3DFA) TLID() uint32 { return 0x00be3dfa }
func (*ConstructorSecureValueErrorFrontSide_00BE3DFA) TLName() string {
	return "secureValueErrorFrontSide"
}
func (*ConstructorSecureValueErrorFrontSide_00BE3DFA) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorFrontSide_00BE3DFA() *ConstructorSecureValueErrorFrontSide_00BE3DFA {
	return &ConstructorSecureValueErrorFrontSide_00BE3DFA{}
}

type ConstructorSecureValueErrorReverseSide_868A2AA5 struct {
	FType1     core.Value
	FFileHash2 core.Bytes
	FText3     core.String
}

func (*ConstructorSecureValueErrorReverseSide_868A2AA5) TLID() uint32 { return 0x868a2aa5 }
func (*ConstructorSecureValueErrorReverseSide_868A2AA5) TLName() string {
	return "secureValueErrorReverseSide"
}
func (*ConstructorSecureValueErrorReverseSide_868A2AA5) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorReverseSide_868A2AA5() *ConstructorSecureValueErrorReverseSide_868A2AA5 {
	return &ConstructorSecureValueErrorReverseSide_868A2AA5{}
}

type ConstructorSecureValueErrorSelfie_E537CED6 struct {
	FType1     core.Value
	FFileHash2 core.Bytes
	FText3     core.String
}

func (*ConstructorSecureValueErrorSelfie_E537CED6) TLID() uint32             { return 0xe537ced6 }
func (*ConstructorSecureValueErrorSelfie_E537CED6) TLName() string           { return "secureValueErrorSelfie" }
func (*ConstructorSecureValueErrorSelfie_E537CED6) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorSelfie_E537CED6() *ConstructorSecureValueErrorSelfie_E537CED6 {
	return &ConstructorSecureValueErrorSelfie_E537CED6{}
}

type ConstructorSecureValueErrorTranslationFile_A1144770 struct {
	FType1     core.Value
	FFileHash2 core.Bytes
	FText3     core.String
}

func (*ConstructorSecureValueErrorTranslationFile_A1144770) TLID() uint32 { return 0xa1144770 }
func (*ConstructorSecureValueErrorTranslationFile_A1144770) TLName() string {
	return "secureValueErrorTranslationFile"
}
func (*ConstructorSecureValueErrorTranslationFile_A1144770) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorTranslationFile_A1144770() *ConstructorSecureValueErrorTranslationFile_A1144770 {
	return &ConstructorSecureValueErrorTranslationFile_A1144770{}
}

type ConstructorSecureValueErrorTranslationFiles_34636DD8 struct {
	FType1     core.Value
	FFileHash2 []core.Bytes
	FText3     core.String
}

func (*ConstructorSecureValueErrorTranslationFiles_34636DD8) TLID() uint32 { return 0x34636dd8 }
func (*ConstructorSecureValueErrorTranslationFiles_34636DD8) TLName() string {
	return "secureValueErrorTranslationFiles"
}
func (*ConstructorSecureValueErrorTranslationFiles_34636DD8) isBoxedSecureValueError() {}
func NewConstructorSecureValueErrorTranslationFiles_34636DD8() *ConstructorSecureValueErrorTranslationFiles_34636DD8 {
	return &ConstructorSecureValueErrorTranslationFiles_34636DD8{}
}

type ConstructorSecureValueHash_ED1ECDB0 struct {
	FType1 core.Value
	FHash2 core.Bytes
}

func (*ConstructorSecureValueHash_ED1ECDB0) TLID() uint32            { return 0xed1ecdb0 }
func (*ConstructorSecureValueHash_ED1ECDB0) TLName() string          { return "secureValueHash" }
func (*ConstructorSecureValueHash_ED1ECDB0) isBoxedSecureValueHash() {}
func NewConstructorSecureValueHash_ED1ECDB0() *ConstructorSecureValueHash_ED1ECDB0 {
	return &ConstructorSecureValueHash_ED1ECDB0{}
}

type ConstructorSecureValueTypeAddress_CBE31E26 struct {
}

func (*ConstructorSecureValueTypeAddress_CBE31E26) TLID() uint32            { return 0xcbe31e26 }
func (*ConstructorSecureValueTypeAddress_CBE31E26) TLName() string          { return "secureValueTypeAddress" }
func (*ConstructorSecureValueTypeAddress_CBE31E26) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeAddress_CBE31E26() *ConstructorSecureValueTypeAddress_CBE31E26 {
	return &ConstructorSecureValueTypeAddress_CBE31E26{}
}

type ConstructorSecureValueTypeBankStatement_89137C0D struct {
}

func (*ConstructorSecureValueTypeBankStatement_89137C0D) TLID() uint32 { return 0x89137c0d }
func (*ConstructorSecureValueTypeBankStatement_89137C0D) TLName() string {
	return "secureValueTypeBankStatement"
}
func (*ConstructorSecureValueTypeBankStatement_89137C0D) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeBankStatement_89137C0D() *ConstructorSecureValueTypeBankStatement_89137C0D {
	return &ConstructorSecureValueTypeBankStatement_89137C0D{}
}

type ConstructorSecureValueTypeDriverLicense_06E425C4 struct {
}

func (*ConstructorSecureValueTypeDriverLicense_06E425C4) TLID() uint32 { return 0x06e425c4 }
func (*ConstructorSecureValueTypeDriverLicense_06E425C4) TLName() string {
	return "secureValueTypeDriverLicense"
}
func (*ConstructorSecureValueTypeDriverLicense_06E425C4) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeDriverLicense_06E425C4() *ConstructorSecureValueTypeDriverLicense_06E425C4 {
	return &ConstructorSecureValueTypeDriverLicense_06E425C4{}
}

type ConstructorSecureValueTypeEmail_8E3CA7EE struct {
}

func (*ConstructorSecureValueTypeEmail_8E3CA7EE) TLID() uint32            { return 0x8e3ca7ee }
func (*ConstructorSecureValueTypeEmail_8E3CA7EE) TLName() string          { return "secureValueTypeEmail" }
func (*ConstructorSecureValueTypeEmail_8E3CA7EE) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeEmail_8E3CA7EE() *ConstructorSecureValueTypeEmail_8E3CA7EE {
	return &ConstructorSecureValueTypeEmail_8E3CA7EE{}
}

type ConstructorSecureValueTypeIdentityCard_A0D0744B struct {
}

func (*ConstructorSecureValueTypeIdentityCard_A0D0744B) TLID() uint32 { return 0xa0d0744b }
func (*ConstructorSecureValueTypeIdentityCard_A0D0744B) TLName() string {
	return "secureValueTypeIdentityCard"
}
func (*ConstructorSecureValueTypeIdentityCard_A0D0744B) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeIdentityCard_A0D0744B() *ConstructorSecureValueTypeIdentityCard_A0D0744B {
	return &ConstructorSecureValueTypeIdentityCard_A0D0744B{}
}

type ConstructorSecureValueTypeInternalPassport_99A48F23 struct {
}

func (*ConstructorSecureValueTypeInternalPassport_99A48F23) TLID() uint32 { return 0x99a48f23 }
func (*ConstructorSecureValueTypeInternalPassport_99A48F23) TLName() string {
	return "secureValueTypeInternalPassport"
}
func (*ConstructorSecureValueTypeInternalPassport_99A48F23) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeInternalPassport_99A48F23() *ConstructorSecureValueTypeInternalPassport_99A48F23 {
	return &ConstructorSecureValueTypeInternalPassport_99A48F23{}
}

type ConstructorSecureValueTypePassport_3DAC6A00 struct {
}

func (*ConstructorSecureValueTypePassport_3DAC6A00) TLID() uint32            { return 0x3dac6a00 }
func (*ConstructorSecureValueTypePassport_3DAC6A00) TLName() string          { return "secureValueTypePassport" }
func (*ConstructorSecureValueTypePassport_3DAC6A00) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypePassport_3DAC6A00() *ConstructorSecureValueTypePassport_3DAC6A00 {
	return &ConstructorSecureValueTypePassport_3DAC6A00{}
}

type ConstructorSecureValueTypePassportRegistration_99E3806A struct {
}

func (*ConstructorSecureValueTypePassportRegistration_99E3806A) TLID() uint32 { return 0x99e3806a }
func (*ConstructorSecureValueTypePassportRegistration_99E3806A) TLName() string {
	return "secureValueTypePassportRegistration"
}
func (*ConstructorSecureValueTypePassportRegistration_99E3806A) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypePassportRegistration_99E3806A() *ConstructorSecureValueTypePassportRegistration_99E3806A {
	return &ConstructorSecureValueTypePassportRegistration_99E3806A{}
}

type ConstructorSecureValueTypePersonalDetails_9D2A81E3 struct {
}

func (*ConstructorSecureValueTypePersonalDetails_9D2A81E3) TLID() uint32 { return 0x9d2a81e3 }
func (*ConstructorSecureValueTypePersonalDetails_9D2A81E3) TLName() string {
	return "secureValueTypePersonalDetails"
}
func (*ConstructorSecureValueTypePersonalDetails_9D2A81E3) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypePersonalDetails_9D2A81E3() *ConstructorSecureValueTypePersonalDetails_9D2A81E3 {
	return &ConstructorSecureValueTypePersonalDetails_9D2A81E3{}
}

type ConstructorSecureValueTypePhone_B320AADB struct {
}

func (*ConstructorSecureValueTypePhone_B320AADB) TLID() uint32            { return 0xb320aadb }
func (*ConstructorSecureValueTypePhone_B320AADB) TLName() string          { return "secureValueTypePhone" }
func (*ConstructorSecureValueTypePhone_B320AADB) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypePhone_B320AADB() *ConstructorSecureValueTypePhone_B320AADB {
	return &ConstructorSecureValueTypePhone_B320AADB{}
}

type ConstructorSecureValueTypeRentalAgreement_8B883488 struct {
}

func (*ConstructorSecureValueTypeRentalAgreement_8B883488) TLID() uint32 { return 0x8b883488 }
func (*ConstructorSecureValueTypeRentalAgreement_8B883488) TLName() string {
	return "secureValueTypeRentalAgreement"
}
func (*ConstructorSecureValueTypeRentalAgreement_8B883488) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeRentalAgreement_8B883488() *ConstructorSecureValueTypeRentalAgreement_8B883488 {
	return &ConstructorSecureValueTypeRentalAgreement_8B883488{}
}

type ConstructorSecureValueTypeTemporaryRegistration_EA02EC33 struct {
}

func (*ConstructorSecureValueTypeTemporaryRegistration_EA02EC33) TLID() uint32 { return 0xea02ec33 }
func (*ConstructorSecureValueTypeTemporaryRegistration_EA02EC33) TLName() string {
	return "secureValueTypeTemporaryRegistration"
}
func (*ConstructorSecureValueTypeTemporaryRegistration_EA02EC33) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeTemporaryRegistration_EA02EC33() *ConstructorSecureValueTypeTemporaryRegistration_EA02EC33 {
	return &ConstructorSecureValueTypeTemporaryRegistration_EA02EC33{}
}

type ConstructorSecureValueTypeUtilityBill_FC36954E struct {
}

func (*ConstructorSecureValueTypeUtilityBill_FC36954E) TLID() uint32 { return 0xfc36954e }
func (*ConstructorSecureValueTypeUtilityBill_FC36954E) TLName() string {
	return "secureValueTypeUtilityBill"
}
func (*ConstructorSecureValueTypeUtilityBill_FC36954E) isBoxedSecureValueType() {}
func NewConstructorSecureValueTypeUtilityBill_FC36954E() *ConstructorSecureValueTypeUtilityBill_FC36954E {
	return &ConstructorSecureValueTypeUtilityBill_FC36954E{}
}

type ConstructorStatsURL_47A971E0 struct {
	FUrl1 core.String
}

func (*ConstructorStatsURL_47A971E0) TLID() uint32     { return 0x47a971e0 }
func (*ConstructorStatsURL_47A971E0) TLName() string   { return "statsURL" }
func (*ConstructorStatsURL_47A971E0) isBoxedStatsURL() {}
func NewConstructorStatsURL_47A971E0() *ConstructorStatsURL_47A971E0 {
	return &ConstructorStatsURL_47A971E0{}
}

type ConstructorTheme_A00E67D6 struct {
	FFlags1          uint32
	FCreator2        bool
	FDefault3        bool
	FForChat4        bool
	FId5             int64
	FAccessHash6     int64
	FSlug7           core.String
	FTitle8          core.String
	FDocument9       core.Value
	FSettings10      *[]core.Value
	FEmoticon11      *core.String
	FInstallsCount12 *int32
}

func (*ConstructorTheme_A00E67D6) TLID() uint32                { return 0xa00e67d6 }
func (*ConstructorTheme_A00E67D6) TLName() string              { return "theme" }
func (*ConstructorTheme_A00E67D6) isBoxedTheme()               {}
func NewConstructorTheme_A00E67D6() *ConstructorTheme_A00E67D6 { return &ConstructorTheme_A00E67D6{} }

type ConstructorUrlAuthResultAccepted_623A8FA0 struct {
	FFlags1 uint32
	FUrl2   *core.String
}

func (*ConstructorUrlAuthResultAccepted_623A8FA0) TLID() uint32          { return 0x623a8fa0 }
func (*ConstructorUrlAuthResultAccepted_623A8FA0) TLName() string        { return "urlAuthResultAccepted" }
func (*ConstructorUrlAuthResultAccepted_623A8FA0) isBoxedUrlAuthResult() {}
func NewConstructorUrlAuthResultAccepted_623A8FA0() *ConstructorUrlAuthResultAccepted_623A8FA0 {
	return &ConstructorUrlAuthResultAccepted_623A8FA0{}
}

type ConstructorUrlAuthResultDefault_A9D6DB1F struct {
}

func (*ConstructorUrlAuthResultDefault_A9D6DB1F) TLID() uint32          { return 0xa9d6db1f }
func (*ConstructorUrlAuthResultDefault_A9D6DB1F) TLName() string        { return "urlAuthResultDefault" }
func (*ConstructorUrlAuthResultDefault_A9D6DB1F) isBoxedUrlAuthResult() {}
func NewConstructorUrlAuthResultDefault_A9D6DB1F() *ConstructorUrlAuthResultDefault_A9D6DB1F {
	return &ConstructorUrlAuthResultDefault_A9D6DB1F{}
}

type ConstructorUrlAuthResultRequest_BDCA6167 struct {
	FFlags1              uint32
	FRequestWriteAccess2 bool
	FRequestPhoneNumber3 bool
	FMatchCodesFirst4    bool
	FIsApp5              bool
	FRequestWallet6      bool
	FBot7                core.Value
	FDomain8             core.String
	FBrowser9            *core.String
	FPlatform10          *core.String
	FIp11                *core.String
	FRegion12            *core.String
	FMatchCodes13        *[]core.String
	FUserIdHint14        *int64
	FVerifiedAppName15   *core.String
	FTcSessionId16       *int64
	FTcClientId17        *core.String
}

func (*ConstructorUrlAuthResultRequest_BDCA6167) TLID() uint32          { return 0xbdca6167 }
func (*ConstructorUrlAuthResultRequest_BDCA6167) TLName() string        { return "urlAuthResultRequest" }
func (*ConstructorUrlAuthResultRequest_BDCA6167) isBoxedUrlAuthResult() {}
func NewConstructorUrlAuthResultRequest_BDCA6167() *ConstructorUrlAuthResultRequest_BDCA6167 {
	return &ConstructorUrlAuthResultRequest_BDCA6167{}
}

type ConstructorWallPaperSettings_372EFCD0 struct {
	FFlags1                 uint32
	FBlur2                  bool
	FMotion3                bool
	FBackgroundColor4       *int32
	FSecondBackgroundColor5 *int32
	FThirdBackgroundColor6  *int32
	FFourthBackgroundColor7 *int32
	FIntensity8             *int32
	FRotation9              *int32
	FEmoticon10             *core.String
}

func (*ConstructorWallPaperSettings_372EFCD0) TLID() uint32              { return 0x372efcd0 }
func (*ConstructorWallPaperSettings_372EFCD0) TLName() string            { return "wallPaperSettings" }
func (*ConstructorWallPaperSettings_372EFCD0) isBoxedWallPaperSettings() {}
func NewConstructorWallPaperSettings_372EFCD0() *ConstructorWallPaperSettings_372EFCD0 {
	return &ConstructorWallPaperSettings_372EFCD0{}
}

type ConstructorWebAuthorization_A6F8F452 struct {
	FHash1        int64
	FBotId2       int64
	FDomain3      core.String
	FBrowser4     core.String
	FPlatform5    core.String
	FDateCreated6 int32
	FDateActive7  int32
	FIp8          core.String
	FRegion9      core.String
}

func (*ConstructorWebAuthorization_A6F8F452) TLID() uint32             { return 0xa6f8f452 }
func (*ConstructorWebAuthorization_A6F8F452) TLName() string           { return "webAuthorization" }
func (*ConstructorWebAuthorization_A6F8F452) isBoxedWebAuthorization() {}
func NewConstructorWebAuthorization_A6F8F452() *ConstructorWebAuthorization_A6F8F452 {
	return &ConstructorWebAuthorization_A6F8F452{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "autoDownloadSettings", Constructor: 0xbaa57628, Result: "AutoDownloadSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "disabled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "video_preload_large", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "audio_preload_next", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "phonecalls_less_data", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "stories_preload", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "photo_size_max", Type: "int", Flag: -1, Index: 6}, {Name: "video_size_max", Type: "long", Flag: -1, Index: 7}, {Name: "file_size_max", Type: "long", Flag: -1, Index: 8}, {Name: "video_upload_maxbitrate", Type: "int", Flag: -1, Index: 9}, {Name: "small_queue_active_operations_max", Type: "int", Flag: -1, Index: 10}, {Name: "large_queue_active_operations_max", Type: "int", Flag: -1, Index: 11}}}, func() core.Value { return &ConstructorAutoDownloadSettings_BAA57628{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "baseThemeArctic", Constructor: 0x5b11125a, Result: "BaseTheme", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBaseThemeArctic_5B11125A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "baseThemeClassic", Constructor: 0xc3a12462, Result: "BaseTheme", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBaseThemeClassic_C3A12462{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "baseThemeDay", Constructor: 0xfbd81688, Result: "BaseTheme", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBaseThemeDay_FBD81688{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "baseThemeNight", Constructor: 0xb7b31ea8, Result: "BaseTheme", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBaseThemeNight_B7B31EA8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "baseThemeTinted", Constructor: 0x6d5f77ee, Result: "BaseTheme", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBaseThemeTinted_6D5F77EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEvent", Constructor: 0x1fad68cd, Result: "ChannelAdminLogEvent", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "date", Type: "int", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "action", Type: "ChannelAdminLogEventAction", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorChannelAdminLogEvent_1FAD68CD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeAvailableReactions", Constructor: 0xbe4e0ef8, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "ChatReactions", Flag: -1, Index: 0}, {Name: "new_value", Type: "ChatReactions", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeAvailableReactions_BE4E0EF8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeEmojiStatus", Constructor: 0x3ea9feb1, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "EmojiStatus", Flag: -1, Index: 0}, {Name: "new_value", Type: "EmojiStatus", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeEmojiStatus_3EA9FEB1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeEmojiStickerSet", Constructor: 0x46d840ab, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "new_stickerset", Type: "InputStickerSet", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeEmojiStickerSet_46D840AB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeHistoryTTL", Constructor: 0x6e941a38, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "int", Flag: -1, Index: 0}, {Name: "new_value", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeHistoryTTL_6E941A38{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeLinkedChat", Constructor: 0x050c7ac8, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "long", Flag: -1, Index: 0}, {Name: "new_value", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeLinkedChat_050C7AC8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeLocation", Constructor: 0x0e6b76ae, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "ChannelLocation", Flag: -1, Index: 0}, {Name: "new_value", Type: "ChannelLocation", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeLocation_0E6B76AE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangePeerColor", Constructor: 0x5796e780, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "PeerColor", Flag: -1, Index: 0}, {Name: "new_value", Type: "PeerColor", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangePeerColor_5796E780{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeProfilePeerColor", Constructor: 0x5e477b25, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "PeerColor", Flag: -1, Index: 0}, {Name: "new_value", Type: "PeerColor", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeProfilePeerColor_5E477B25{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeStickerSet", Constructor: 0xb1c3caa7, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "new_stickerset", Type: "InputStickerSet", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeStickerSet_B1C3CAA7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeUsernames", Constructor: 0xf04fb3a9, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "Vector<string>", Flag: -1, Index: 0}, {Name: "new_value", Type: "Vector<string>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeUsernames_F04FB3A9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeWallpaper", Constructor: 0x31bb5d52, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "WallPaper", Flag: -1, Index: 0}, {Name: "new_value", Type: "WallPaper", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeWallpaper_31BB5D52{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionCreateTopic", Constructor: 0x58707d28, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "topic", Type: "ForumTopic", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionCreateTopic_58707D28{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionDefaultBannedRights", Constructor: 0x2df5fc0a, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_banned_rights", Type: "ChatBannedRights", Flag: -1, Index: 0}, {Name: "new_banned_rights", Type: "ChatBannedRights", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionDefaultBannedRights_2DF5FC0A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionDeleteTopic", Constructor: 0xae168909, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "topic", Type: "ForumTopic", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionDeleteTopic_AE168909{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionDiscardGroupCall", Constructor: 0xdb9f9140, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionDiscardGroupCall_DB9F9140{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionEditTopic", Constructor: 0xf06fe208, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_topic", Type: "ForumTopic", Flag: -1, Index: 0}, {Name: "new_topic", Type: "ForumTopic", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionEditTopic_F06FE208{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionExportedInviteDelete", Constructor: 0x5a50fca4, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "invite", Type: "ExportedChatInvite", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionExportedInviteDelete_5A50FCA4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionExportedInviteEdit", Constructor: 0xe90ebb59, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_invite", Type: "ExportedChatInvite", Flag: -1, Index: 0}, {Name: "new_invite", Type: "ExportedChatInvite", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionExportedInviteEdit_E90EBB59{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionExportedInviteRevoke", Constructor: 0x410a134e, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "invite", Type: "ExportedChatInvite", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionExportedInviteRevoke_410A134E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantEditRank", Constructor: 0x5806b4ec, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "prev_rank", Type: "string", Flag: -1, Index: 1}, {Name: "new_rank", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantEditRank_5806B4EC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantJoinByInvite", Constructor: 0xfe9fc158, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "via_chatlist", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "invite", Type: "ExportedChatInvite", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantJoinByInvite_FE9FC158{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantJoinByRequest", Constructor: 0xafb6144a, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "invite", Type: "ExportedChatInvite", Flag: -1, Index: 0}, {Name: "approved_by", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantJoinByRequest_AFB6144A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantMute", Constructor: 0xf92424d2, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "participant", Type: "GroupCallParticipant", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantMute_F92424D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantSubExtend", Constructor: 0x64642db3, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_participant", Type: "ChannelParticipant", Flag: -1, Index: 0}, {Name: "new_participant", Type: "ChannelParticipant", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantSubExtend_64642DB3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantUnmute", Constructor: 0xe64429c0, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "participant", Type: "GroupCallParticipant", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantUnmute_E64429C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantVolume", Constructor: 0x3e7f6847, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "participant", Type: "GroupCallParticipant", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantVolume_3E7F6847{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionPinTopic", Constructor: 0x5d8d353b, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "prev_topic", Type: "flags.0?ForumTopic", Flag: 0, Index: 1}, {Name: "new_topic", Type: "flags.1?ForumTopic", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionPinTopic_5D8D353B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionSendMessage", Constructor: 0x278f2868, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionSendMessage_278F2868{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionStartGroupCall", Constructor: 0x23209745, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionStartGroupCall_23209745{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionStopPoll", Constructor: 0x8f079643, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionStopPoll_8F079643{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleAntiSpam", Constructor: 0x64f36dfc, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleAntiSpam_64F36DFC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleAutotranslation", Constructor: 0xc517f77e, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleAutotranslation_C517F77E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleForum", Constructor: 0x02cc6383, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleForum_02CC6383{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleGroupCallSetting", Constructor: 0x56d6a247, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "join_muted", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleGroupCallSetting_56D6A247{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleNoForwards", Constructor: 0xcb2ac766, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleNoForwards_CB2AC766{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionTogglePreHistoryHidden", Constructor: 0x5f5c95f1, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionTogglePreHistoryHidden_5F5C95F1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleSignatureProfiles", Constructor: 0x60a79c79, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleSignatureProfiles_60A79C79{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleSlowMode", Constructor: 0x53909779, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "int", Flag: -1, Index: 0}, {Name: "new_value", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleSlowMode_53909779{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventsFilter", Constructor: 0xea107ae4, Result: "ChannelAdminLogEventsFilter", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "join", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "leave", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "invite", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "ban", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "unban", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "kick", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "unkick", Type: "flags.6?true", Flag: 6, Index: 7}, {Name: "promote", Type: "flags.7?true", Flag: 7, Index: 8}, {Name: "demote", Type: "flags.8?true", Flag: 8, Index: 9}, {Name: "info", Type: "flags.9?true", Flag: 9, Index: 10}, {Name: "settings", Type: "flags.10?true", Flag: 10, Index: 11}, {Name: "pinned", Type: "flags.11?true", Flag: 11, Index: 12}, {Name: "edit", Type: "flags.12?true", Flag: 12, Index: 13}, {Name: "delete", Type: "flags.13?true", Flag: 13, Index: 14}, {Name: "group_call", Type: "flags.14?true", Flag: 14, Index: 15}, {Name: "invites", Type: "flags.15?true", Flag: 15, Index: 16}, {Name: "send", Type: "flags.16?true", Flag: 16, Index: 17}, {Name: "forums", Type: "flags.17?true", Flag: 17, Index: 18}, {Name: "sub_extend", Type: "flags.18?true", Flag: 18, Index: 19}, {Name: "edit_rank", Type: "flags.19?true", Flag: 19, Index: 20}}}, func() core.Value { return &ConstructorChannelAdminLogEventsFilter_EA107AE4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelLocation", Constructor: 0x209b82db, Result: "ChannelLocation", Function: false, Fields: []core.Field{{Name: "geo_point", Type: "GeoPoint", Flag: -1, Index: 0}, {Name: "address", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelLocation_209B82DB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelLocationEmpty", Constructor: 0xbfb5ad8b, Result: "ChannelLocation", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelLocationEmpty_BFB5AD8B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatAdminRights", Constructor: 0x5fb224d5, Result: "ChatAdminRights", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "change_info", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "post_messages", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "edit_messages", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "delete_messages", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "ban_users", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "invite_users", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "pin_messages", Type: "flags.7?true", Flag: 7, Index: 7}, {Name: "add_admins", Type: "flags.9?true", Flag: 9, Index: 8}, {Name: "anonymous", Type: "flags.10?true", Flag: 10, Index: 9}, {Name: "manage_call", Type: "flags.11?true", Flag: 11, Index: 10}, {Name: "other", Type: "flags.12?true", Flag: 12, Index: 11}, {Name: "manage_topics", Type: "flags.13?true", Flag: 13, Index: 12}, {Name: "post_stories", Type: "flags.14?true", Flag: 14, Index: 13}, {Name: "edit_stories", Type: "flags.15?true", Flag: 15, Index: 14}, {Name: "delete_stories", Type: "flags.16?true", Flag: 16, Index: 15}, {Name: "manage_direct_messages", Type: "flags.17?true", Flag: 17, Index: 16}, {Name: "manage_ranks", Type: "flags.18?true", Flag: 18, Index: 17}, {Name: "manage_linked_peers", Type: "flags.19?true", Flag: 19, Index: 18}, {Name: "manage_welcome_messages", Type: "flags.20?true", Flag: 20, Index: 19}}}, func() core.Value { return &ConstructorChatAdminRights_5FB224D5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatBannedRights", Constructor: 0x9f120418, Result: "ChatBannedRights", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "view_messages", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "send_messages", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "send_media", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "send_stickers", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "send_gifs", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "send_games", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "send_inline", Type: "flags.6?true", Flag: 6, Index: 7}, {Name: "embed_links", Type: "flags.7?true", Flag: 7, Index: 8}, {Name: "send_polls", Type: "flags.8?true", Flag: 8, Index: 9}, {Name: "change_info", Type: "flags.10?true", Flag: 10, Index: 10}, {Name: "invite_users", Type: "flags.15?true", Flag: 15, Index: 11}, {Name: "pin_messages", Type: "flags.17?true", Flag: 17, Index: 12}, {Name: "manage_topics", Type: "flags.18?true", Flag: 18, Index: 13}, {Name: "send_photos", Type: "flags.19?true", Flag: 19, Index: 14}, {Name: "send_videos", Type: "flags.20?true", Flag: 20, Index: 15}, {Name: "send_roundvideos", Type: "flags.21?true", Flag: 21, Index: 16}, {Name: "send_audios", Type: "flags.22?true", Flag: 22, Index: 17}, {Name: "send_voices", Type: "flags.23?true", Flag: 23, Index: 18}, {Name: "send_docs", Type: "flags.24?true", Flag: 24, Index: 19}, {Name: "send_plain", Type: "flags.25?true", Flag: 25, Index: 20}, {Name: "edit_rank", Type: "flags.26?true", Flag: 26, Index: 21}, {Name: "send_reactions", Type: "flags.27?true", Flag: 27, Index: 22}, {Name: "manage_linked_peers", Type: "flags.28?true", Flag: 28, Index: 23}, {Name: "until_date", Type: "int", Flag: -1, Index: 24}}}, func() core.Value { return &ConstructorChatBannedRights_9F120418{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatOnlines", Constructor: 0xf041e250, Result: "ChatOnlines", Function: false, Fields: []core.Field{{Name: "onlines", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChatOnlines_F041E250{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "codeSettings", Constructor: 0xad253d78, Result: "CodeSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "allow_flashcall", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "current_number", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "allow_app_hash", Type: "flags.4?true", Flag: 4, Index: 3}, {Name: "allow_missed_call", Type: "flags.5?true", Flag: 5, Index: 4}, {Name: "allow_firebase", Type: "flags.7?true", Flag: 7, Index: 5}, {Name: "unknown_number", Type: "flags.9?true", Flag: 9, Index: 6}, {Name: "logout_tokens", Type: "flags.6?Vector<bytes>", Flag: 6, Index: 7}, {Name: "token", Type: "flags.8?string", Flag: 8, Index: 8}, {Name: "app_sandbox", Type: "flags.8?Bool", Flag: 8, Index: 9}}}, func() core.Value { return &ConstructorCodeSettings_AD253D78{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dialogPeer", Constructor: 0xe56dbf05, Result: "DialogPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorDialogPeer_E56DBF05{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dialogPeerCommunity", Constructor: 0x2f65c8e4, Result: "DialogPeer", Function: false, Fields: []core.Field{{Name: "community_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorDialogPeerCommunity_2F65C8E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dialogPeerFolder", Constructor: 0x514519e2, Result: "DialogPeer", Function: false, Fields: []core.Field{{Name: "folder_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorDialogPeerFolder_514519E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "emojiKeyword", Constructor: 0xd5b3b9f9, Result: "EmojiKeyword", Function: false, Fields: []core.Field{{Name: "keyword", Type: "string", Flag: -1, Index: 0}, {Name: "emoticons", Type: "Vector<string>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorEmojiKeyword_D5B3B9F9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "emojiKeywordDeleted", Constructor: 0x236df622, Result: "EmojiKeyword", Function: false, Fields: []core.Field{{Name: "keyword", Type: "string", Flag: -1, Index: 0}, {Name: "emoticons", Type: "Vector<string>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorEmojiKeywordDeleted_236DF622{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "emojiKeywordsDifference", Constructor: 0x5cc761bd, Result: "EmojiKeywordsDifference", Function: false, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}, {Name: "from_version", Type: "int", Flag: -1, Index: 1}, {Name: "version", Type: "int", Flag: -1, Index: 2}, {Name: "keywords", Type: "Vector<EmojiKeyword>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorEmojiKeywordsDifference_5CC761BD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "emojiLanguage", Constructor: 0xb3fb5361, Result: "EmojiLanguage", Function: false, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorEmojiLanguage_B3FB5361{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "emojiURL", Constructor: 0xa575739d, Result: "EmojiURL", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorEmojiURL_A575739D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "fileHash", Constructor: 0xf39b035c, Result: "FileHash", Function: false, Fields: []core.Field{{Name: "offset", Type: "long", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}, {Name: "hash", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorFileHash_F39B035C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "folder", Constructor: 0xff544e65, Result: "Folder", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "autofill_new_broadcasts", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "autofill_public_groups", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "autofill_new_correspondents", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "id", Type: "int", Flag: -1, Index: 4}, {Name: "title", Type: "string", Flag: -1, Index: 5}, {Name: "photo", Type: "flags.3?ChatPhoto", Flag: 3, Index: 6}}}, func() core.Value { return &ConstructorFolder_FF544E65{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "folderPeer", Constructor: 0xe9baa668, Result: "FolderPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "folder_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorFolderPeer_E9BAA668{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputAppEvent", Constructor: 0x1d1b1245, Result: "InputAppEvent", Function: false, Fields: []core.Field{{Name: "time", Type: "double", Flag: -1, Index: 0}, {Name: "type", Type: "string", Flag: -1, Index: 1}, {Name: "peer", Type: "long", Flag: -1, Index: 2}, {Name: "data", Type: "JSONValue", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputAppEvent_1D1B1245{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputCheckPasswordEmpty", Constructor: 0x9880f658, Result: "InputCheckPasswordSRP", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputCheckPasswordEmpty_9880F658{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputCheckPasswordSRP", Constructor: 0xd27ff082, Result: "InputCheckPasswordSRP", Function: false, Fields: []core.Field{{Name: "srp_id", Type: "long", Flag: -1, Index: 0}, {Name: "A", Type: "bytes", Flag: -1, Index: 1}, {Name: "M1", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputCheckPasswordSRP_D27FF082{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputClientProxy", Constructor: 0x75588b3f, Result: "InputClientProxy", Function: false, Fields: []core.Field{{Name: "address", Type: "string", Flag: -1, Index: 0}, {Name: "port", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputClientProxy_75588B3F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputDialogPeer", Constructor: 0xfcaafeb7, Result: "InputDialogPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputDialogPeer_FCAAFEB7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputDialogPeerCommunity", Constructor: 0x69ef72c4, Result: "InputDialogPeer", Function: false, Fields: []core.Field{{Name: "community", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputDialogPeerCommunity_69EF72C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputDialogPeerFolder", Constructor: 0x64600527, Result: "InputDialogPeer", Function: false, Fields: []core.Field{{Name: "folder_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputDialogPeerFolder_64600527{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputFolderPeer", Constructor: 0xfbd2c296, Result: "InputFolderPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "folder_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputFolderPeer_FBD2C296{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessageCallbackQuery", Constructor: 0xacfa1a7e, Result: "InputMessage", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputMessageCallbackQuery_ACFA1A7E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessageID", Constructor: 0xa676a322, Result: "InputMessage", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputMessageID_A676A322{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagePinned", Constructor: 0x86872538, Result: "InputMessage", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagePinned_86872538{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessageReplyTo", Constructor: 0xbad88395, Result: "InputMessage", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputMessageReplyTo_BAD88395{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPollAnswer", Constructor: 0x199fed96, Result: "PollAnswer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "text", Type: "TextWithEntities", Flag: -1, Index: 1}, {Name: "media", Type: "flags.0?InputMedia", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorInputPollAnswer_199FED96{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSecureFile", Constructor: 0x5367e5be, Result: "InputSecureFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputSecureFile_5367E5BE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSecureFileUploaded", Constructor: 0x3334b0f0, Result: "InputSecureFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "parts", Type: "int", Flag: -1, Index: 1}, {Name: "md5_checksum", Type: "string", Flag: -1, Index: 2}, {Name: "file_hash", Type: "bytes", Flag: -1, Index: 3}, {Name: "secret", Type: "bytes", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorInputSecureFileUploaded_3334B0F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSecureValue", Constructor: 0xdb21d0a7, Result: "InputSecureValue", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "type", Type: "SecureValueType", Flag: -1, Index: 1}, {Name: "data", Type: "flags.0?SecureData", Flag: 0, Index: 2}, {Name: "front_side", Type: "flags.1?InputSecureFile", Flag: 1, Index: 3}, {Name: "reverse_side", Type: "flags.2?InputSecureFile", Flag: 2, Index: 4}, {Name: "selfie", Type: "flags.3?InputSecureFile", Flag: 3, Index: 5}, {Name: "translation", Type: "flags.6?Vector<InputSecureFile>", Flag: 6, Index: 6}, {Name: "files", Type: "flags.4?Vector<InputSecureFile>", Flag: 4, Index: 7}, {Name: "plain_data", Type: "flags.5?SecurePlainData", Flag: 5, Index: 8}}}, func() core.Value { return &ConstructorInputSecureValue_DB21D0A7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSingleMedia", Constructor: 0x1cc6e91f, Result: "InputSingleMedia", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "media", Type: "InputMedia", Flag: -1, Index: 1}, {Name: "random_id", Type: "long", Flag: -1, Index: 2}, {Name: "message", Type: "string", Flag: -1, Index: 3}, {Name: "entities", Type: "flags.0?Vector<MessageEntity>", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorInputSingleMedia_1CC6E91F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputTheme", Constructor: 0x3c5693e9, Result: "InputTheme", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputTheme_3C5693E9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputThemeSlug", Constructor: 0xf5890df1, Result: "InputTheme", Function: false, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputThemeSlug_F5890DF1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputWallPaper", Constructor: 0xe630b979, Result: "InputWallPaper", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputWallPaper_E630B979{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputWallPaperNoFile", Constructor: 0x967a462e, Result: "InputWallPaper", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputWallPaperNoFile_967A462E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputWallPaperSlug", Constructor: 0x72091c80, Result: "InputWallPaper", Function: false, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputWallPaperSlug_72091C80{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "jsonArray", Constructor: 0xf7444763, Result: "JSONValue", Function: false, Fields: []core.Field{{Name: "value", Type: "Vector<JSONValue>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorJsonArray_F7444763{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "jsonBool", Constructor: 0xc7345e6a, Result: "JSONValue", Function: false, Fields: []core.Field{{Name: "value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorJsonBool_C7345E6A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "jsonNull", Constructor: 0x3f6d7b68, Result: "JSONValue", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorJsonNull_3F6D7B68{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "jsonNumber", Constructor: 0x2be0dfa4, Result: "JSONValue", Function: false, Fields: []core.Field{{Name: "value", Type: "double", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorJsonNumber_2BE0DFA4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "jsonObject", Constructor: 0x99c1d49d, Result: "JSONValue", Function: false, Fields: []core.Field{{Name: "value", Type: "Vector<JSONObjectValue>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorJsonObject_99C1D49D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "jsonObjectValue", Constructor: 0xc0de1bd9, Result: "JSONObjectValue", Function: false, Fields: []core.Field{{Name: "key", Type: "string", Flag: -1, Index: 0}, {Name: "value", Type: "JSONValue", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorJsonObjectValue_C0DE1BD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "jsonString", Constructor: 0xb71e767a, Result: "JSONValue", Function: false, Fields: []core.Field{{Name: "value", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorJsonString_B71E767A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "page", Constructor: 0x98657f0d, Result: "Page", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "part", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "rtl", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "v2", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "url", Type: "string", Flag: -1, Index: 4}, {Name: "blocks", Type: "Vector<PageBlock>", Flag: -1, Index: 5}, {Name: "photos", Type: "Vector<Photo>", Flag: -1, Index: 6}, {Name: "documents", Type: "Vector<Document>", Flag: -1, Index: 7}, {Name: "views", Type: "flags.3?int", Flag: 3, Index: 8}}}, func() core.Value { return &ConstructorPage_98657F0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageCaption", Constructor: 0x6f747657, Result: "PageCaption", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "credit", Type: "RichText", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageCaption_6F747657{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageListItemBlocks", Constructor: 0x63ca67aa, Result: "PageListItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "checkbox", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "checked", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "blocks", Type: "Vector<PageBlock>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPageListItemBlocks_63CA67AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageListItemText", Constructor: 0x2f58683c, Result: "PageListItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "checkbox", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "checked", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "text", Type: "RichText", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPageListItemText_2F58683C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageListOrderedItemBlocks", Constructor: 0x8ff2d5f0, Result: "PageListOrderedItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "checkbox", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "checked", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "num", Type: "flags.2?string", Flag: 2, Index: 3}, {Name: "blocks", Type: "Vector<PageBlock>", Flag: -1, Index: 4}, {Name: "value", Type: "flags.3?int", Flag: 3, Index: 5}, {Name: "type", Type: "flags.4?string", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorPageListOrderedItemBlocks_8FF2D5F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageListOrderedItemText", Constructor: 0x15031189, Result: "PageListOrderedItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "checkbox", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "checked", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "num", Type: "flags.2?string", Flag: 2, Index: 3}, {Name: "text", Type: "RichText", Flag: -1, Index: 4}, {Name: "value", Type: "flags.3?int", Flag: 3, Index: 5}, {Name: "type", Type: "flags.4?string", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorPageListOrderedItemText_15031189{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageRelatedArticle", Constructor: 0xb390dc08, Result: "PageRelatedArticle", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "url", Type: "string", Flag: -1, Index: 1}, {Name: "webpage_id", Type: "long", Flag: -1, Index: 2}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "description", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "photo_id", Type: "flags.2?long", Flag: 2, Index: 5}, {Name: "author", Type: "flags.3?string", Flag: 3, Index: 6}, {Name: "published_date", Type: "flags.4?int", Flag: 4, Index: 7}}}, func() core.Value { return &ConstructorPageRelatedArticle_B390DC08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageTableCell", Constructor: 0x34566b6a, Result: "PageTableCell", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "header", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "align_center", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "align_right", Type: "flags.4?true", Flag: 4, Index: 3}, {Name: "valign_middle", Type: "flags.5?true", Flag: 5, Index: 4}, {Name: "valign_bottom", Type: "flags.6?true", Flag: 6, Index: 5}, {Name: "text", Type: "flags.7?RichText", Flag: 7, Index: 6}, {Name: "colspan", Type: "flags.1?int", Flag: 1, Index: 7}, {Name: "rowspan", Type: "flags.2?int", Flag: 2, Index: 8}}}, func() core.Value { return &ConstructorPageTableCell_34566B6A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageTableRow", Constructor: 0xe0c0c5e5, Result: "PageTableRow", Function: false, Fields: []core.Field{{Name: "cells", Type: "Vector<PageTableCell>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageTableRow_E0C0C5E5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "passwordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow", Constructor: 0x3a912d4a, Result: "PasswordKdfAlgo", Function: false, Fields: []core.Field{{Name: "salt1", Type: "bytes", Flag: -1, Index: 0}, {Name: "salt2", Type: "bytes", Flag: -1, Index: 1}, {Name: "g", Type: "int", Flag: -1, Index: 2}, {Name: "p", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value {
		return &ConstructorPasswordKdfAlgoSHA256SHA256PBKDF2HMACSHA512iter100000SHA256ModPow_3A912D4A{}
	}); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "passwordKdfAlgoUnknown", Constructor: 0xd45ab096, Result: "PasswordKdfAlgo", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPasswordKdfAlgoUnknown_D45AB096{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerLocated", Constructor: 0xca461b5d, Result: "PeerLocated", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "expires", Type: "int", Flag: -1, Index: 1}, {Name: "distance", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPeerLocated_CA461B5D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerSelfLocated", Constructor: 0xf8ec284b, Result: "PeerLocated", Function: false, Fields: []core.Field{{Name: "expires", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPeerSelfLocated_F8EC284B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "poll", Constructor: 0x966e2dbf, Result: "Poll", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "flags", Type: "#", Flag: -1, Index: 1}, {Name: "closed", Type: "flags.0?true", Flag: 0, Index: 2}, {Name: "public_voters", Type: "flags.1?true", Flag: 1, Index: 3}, {Name: "multiple_choice", Type: "flags.2?true", Flag: 2, Index: 4}, {Name: "quiz", Type: "flags.3?true", Flag: 3, Index: 5}, {Name: "open_answers", Type: "flags.6?true", Flag: 6, Index: 6}, {Name: "revoting_disabled", Type: "flags.7?true", Flag: 7, Index: 7}, {Name: "shuffle_answers", Type: "flags.8?true", Flag: 8, Index: 8}, {Name: "hide_results_until_close", Type: "flags.9?true", Flag: 9, Index: 9}, {Name: "creator", Type: "flags.10?true", Flag: 10, Index: 10}, {Name: "subscribers_only", Type: "flags.11?true", Flag: 11, Index: 11}, {Name: "question", Type: "TextWithEntities", Flag: -1, Index: 12}, {Name: "answers", Type: "Vector<PollAnswer>", Flag: -1, Index: 13}, {Name: "close_period", Type: "flags.4?int", Flag: 4, Index: 14}, {Name: "close_date", Type: "flags.5?int", Flag: 5, Index: 15}, {Name: "countries_iso2", Type: "flags.12?Vector<string>", Flag: 12, Index: 16}, {Name: "hash", Type: "long", Flag: -1, Index: 17}}}, func() core.Value { return &ConstructorPoll_966E2DBF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pollAnswer", Constructor: 0x4b7d786a, Result: "PollAnswer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "text", Type: "TextWithEntities", Flag: -1, Index: 1}, {Name: "option", Type: "bytes", Flag: -1, Index: 2}, {Name: "media", Type: "flags.0?MessageMedia", Flag: 0, Index: 3}, {Name: "added_by", Type: "flags.1?Peer", Flag: 1, Index: 4}, {Name: "date", Type: "flags.1?int", Flag: 1, Index: 5}}}, func() core.Value { return &ConstructorPollAnswer_4B7D786A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pollAnswerVoters", Constructor: 0x3645230a, Result: "PollAnswerVoters", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "chosen", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "correct", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "option", Type: "bytes", Flag: -1, Index: 3}, {Name: "voters", Type: "flags.2?int", Flag: 2, Index: 4}, {Name: "recent_voters", Type: "flags.2?Vector<Peer>", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorPollAnswerVoters_3645230A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pollResults", Constructor: 0xba7bb15e, Result: "PollResults", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "min", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "has_unread_votes", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "can_view_stats", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "results", Type: "flags.1?Vector<PollAnswerVoters>", Flag: 1, Index: 4}, {Name: "total_voters", Type: "flags.2?int", Flag: 2, Index: 5}, {Name: "recent_voters", Type: "flags.3?Vector<Peer>", Flag: 3, Index: 6}, {Name: "solution", Type: "flags.4?string", Flag: 4, Index: 7}, {Name: "solution_entities", Type: "flags.4?Vector<MessageEntity>", Flag: 4, Index: 8}, {Name: "solution_media", Type: "flags.5?MessageMedia", Flag: 5, Index: 9}}}, func() core.Value { return &ConstructorPollResults_BA7BB15E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "popularContact", Constructor: 0x5ce14175, Result: "PopularContact", Function: false, Fields: []core.Field{{Name: "client_id", Type: "long", Flag: -1, Index: 0}, {Name: "importers", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPopularContact_5CE14175{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "recentMeUrlChat", Constructor: 0xb2da71d2, Result: "RecentMeUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "chat_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorRecentMeUrlChat_B2DA71D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "recentMeUrlChatInvite", Constructor: 0xeb49081d, Result: "RecentMeUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "chat_invite", Type: "ChatInvite", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorRecentMeUrlChatInvite_EB49081D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "recentMeUrlStickerSet", Constructor: 0xbc0a57dc, Result: "RecentMeUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "set", Type: "StickerSetCovered", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorRecentMeUrlStickerSet_BC0A57DC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "recentMeUrlUnknown", Constructor: 0x46e1d13d, Result: "RecentMeUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorRecentMeUrlUnknown_46E1D13D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "recentMeUrlUser", Constructor: 0xb92c09e2, Result: "RecentMeUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorRecentMeUrlUser_B92C09E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "restrictionReason", Constructor: 0xd072acb4, Result: "RestrictionReason", Function: false, Fields: []core.Field{{Name: "platform", Type: "string", Flag: -1, Index: 0}, {Name: "reason", Type: "string", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorRestrictionReason_D072ACB4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "savedPhoneContact", Constructor: 0x1142bd56, Result: "SavedContact", Function: false, Fields: []core.Field{{Name: "phone", Type: "string", Flag: -1, Index: 0}, {Name: "first_name", Type: "string", Flag: -1, Index: 1}, {Name: "last_name", Type: "string", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorSavedPhoneContact_1142BD56{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureCredentialsEncrypted", Constructor: 0x33f0ea47, Result: "SecureCredentialsEncrypted", Function: false, Fields: []core.Field{{Name: "data", Type: "bytes", Flag: -1, Index: 0}, {Name: "hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "secret", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureCredentialsEncrypted_33F0EA47{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureData", Constructor: 0x8aeabec3, Result: "SecureData", Function: false, Fields: []core.Field{{Name: "data", Type: "bytes", Flag: -1, Index: 0}, {Name: "data_hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "secret", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureData_8AEABEC3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureFile", Constructor: 0x7d09c27e, Result: "SecureFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "size", Type: "long", Flag: -1, Index: 2}, {Name: "dc_id", Type: "int", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "file_hash", Type: "bytes", Flag: -1, Index: 5}, {Name: "secret", Type: "bytes", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorSecureFile_7D09C27E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureFileEmpty", Constructor: 0x64199744, Result: "SecureFile", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureFileEmpty_64199744{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "securePasswordKdfAlgoPBKDF2HMACSHA512iter100000", Constructor: 0xbbf2dda0, Result: "SecurePasswordKdfAlgo", Function: false, Fields: []core.Field{{Name: "salt", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSecurePasswordKdfAlgoPBKDF2HMACSHA512iter100000_BBF2DDA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "securePasswordKdfAlgoSHA512", Constructor: 0x86471d92, Result: "SecurePasswordKdfAlgo", Function: false, Fields: []core.Field{{Name: "salt", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSecurePasswordKdfAlgoSHA512_86471D92{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "securePasswordKdfAlgoUnknown", Constructor: 0x004a8537, Result: "SecurePasswordKdfAlgo", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecurePasswordKdfAlgoUnknown_004A8537{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "securePlainEmail", Constructor: 0x21ec5a5f, Result: "SecurePlainData", Function: false, Fields: []core.Field{{Name: "email", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSecurePlainEmail_21EC5A5F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "securePlainPhone", Constructor: 0x7d6099dd, Result: "SecurePlainData", Function: false, Fields: []core.Field{{Name: "phone", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSecurePlainPhone_7D6099DD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureRequiredType", Constructor: 0x829d99da, Result: "SecureRequiredType", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "native_names", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "selfie_required", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "translation_required", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "type", Type: "SecureValueType", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorSecureRequiredType_829D99DA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureRequiredTypeOneOf", Constructor: 0x027477b4, Result: "SecureRequiredType", Function: false, Fields: []core.Field{{Name: "types", Type: "Vector<SecureRequiredType>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSecureRequiredTypeOneOf_027477B4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureSecretSettings", Constructor: 0x1527bcac, Result: "SecureSecretSettings", Function: false, Fields: []core.Field{{Name: "secure_algo", Type: "SecurePasswordKdfAlgo", Flag: -1, Index: 0}, {Name: "secure_secret", Type: "bytes", Flag: -1, Index: 1}, {Name: "secure_secret_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureSecretSettings_1527BCAC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValue", Constructor: 0x187fa0ca, Result: "SecureValue", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "type", Type: "SecureValueType", Flag: -1, Index: 1}, {Name: "data", Type: "flags.0?SecureData", Flag: 0, Index: 2}, {Name: "front_side", Type: "flags.1?SecureFile", Flag: 1, Index: 3}, {Name: "reverse_side", Type: "flags.2?SecureFile", Flag: 2, Index: 4}, {Name: "selfie", Type: "flags.3?SecureFile", Flag: 3, Index: 5}, {Name: "translation", Type: "flags.6?Vector<SecureFile>", Flag: 6, Index: 6}, {Name: "files", Type: "flags.4?Vector<SecureFile>", Flag: 4, Index: 7}, {Name: "plain_data", Type: "flags.5?SecurePlainData", Flag: 5, Index: 8}, {Name: "hash", Type: "bytes", Flag: -1, Index: 9}}}, func() core.Value { return &ConstructorSecureValue_187FA0CA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueError", Constructor: 0x869d758f, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueError_869D758F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorData", Constructor: 0xe8a40bd9, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "data_hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "field", Type: "string", Flag: -1, Index: 2}, {Name: "text", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorSecureValueErrorData_E8A40BD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorFile", Constructor: 0x7a700873, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "file_hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueErrorFile_7A700873{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorFiles", Constructor: 0x666220e9, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "file_hash", Type: "Vector<bytes>", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueErrorFiles_666220E9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorFrontSide", Constructor: 0x00be3dfa, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "file_hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueErrorFrontSide_00BE3DFA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorReverseSide", Constructor: 0x868a2aa5, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "file_hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueErrorReverseSide_868A2AA5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorSelfie", Constructor: 0xe537ced6, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "file_hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueErrorSelfie_E537CED6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorTranslationFile", Constructor: 0xa1144770, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "file_hash", Type: "bytes", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueErrorTranslationFile_A1144770{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueErrorTranslationFiles", Constructor: 0x34636dd8, Result: "SecureValueError", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "file_hash", Type: "Vector<bytes>", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSecureValueErrorTranslationFiles_34636DD8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueHash", Constructor: 0xed1ecdb0, Result: "SecureValueHash", Function: false, Fields: []core.Field{{Name: "type", Type: "SecureValueType", Flag: -1, Index: 0}, {Name: "hash", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorSecureValueHash_ED1ECDB0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeAddress", Constructor: 0xcbe31e26, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeAddress_CBE31E26{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeBankStatement", Constructor: 0x89137c0d, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeBankStatement_89137C0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeDriverLicense", Constructor: 0x06e425c4, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeDriverLicense_06E425C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeEmail", Constructor: 0x8e3ca7ee, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeEmail_8E3CA7EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeIdentityCard", Constructor: 0xa0d0744b, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeIdentityCard_A0D0744B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeInternalPassport", Constructor: 0x99a48f23, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeInternalPassport_99A48F23{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypePassport", Constructor: 0x3dac6a00, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypePassport_3DAC6A00{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypePassportRegistration", Constructor: 0x99e3806a, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypePassportRegistration_99E3806A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypePersonalDetails", Constructor: 0x9d2a81e3, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypePersonalDetails_9D2A81E3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypePhone", Constructor: 0xb320aadb, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypePhone_B320AADB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeRentalAgreement", Constructor: 0x8b883488, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeRentalAgreement_8B883488{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeTemporaryRegistration", Constructor: 0xea02ec33, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeTemporaryRegistration_EA02EC33{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "secureValueTypeUtilityBill", Constructor: 0xfc36954e, Result: "SecureValueType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSecureValueTypeUtilityBill_FC36954E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "statsURL", Constructor: 0x47a971e0, Result: "StatsURL", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStatsURL_47A971E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "theme", Constructor: 0xa00e67d6, Result: "Theme", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "creator", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "default", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "for_chat", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "id", Type: "long", Flag: -1, Index: 4}, {Name: "access_hash", Type: "long", Flag: -1, Index: 5}, {Name: "slug", Type: "string", Flag: -1, Index: 6}, {Name: "title", Type: "string", Flag: -1, Index: 7}, {Name: "document", Type: "flags.2?Document", Flag: 2, Index: 8}, {Name: "settings", Type: "flags.3?Vector<ThemeSettings>", Flag: 3, Index: 9}, {Name: "emoticon", Type: "flags.6?string", Flag: 6, Index: 10}, {Name: "installs_count", Type: "flags.4?int", Flag: 4, Index: 11}}}, func() core.Value { return &ConstructorTheme_A00E67D6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "urlAuthResultAccepted", Constructor: 0x623a8fa0, Result: "UrlAuthResult", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "url", Type: "flags.0?string", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorUrlAuthResultAccepted_623A8FA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "urlAuthResultDefault", Constructor: 0xa9d6db1f, Result: "UrlAuthResult", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUrlAuthResultDefault_A9D6DB1F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "urlAuthResultRequest", Constructor: 0xbdca6167, Result: "UrlAuthResult", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "request_write_access", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "request_phone_number", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "match_codes_first", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "is_app", Type: "flags.6?true", Flag: 6, Index: 4}, {Name: "request_wallet", Type: "flags.8?true", Flag: 8, Index: 5}, {Name: "bot", Type: "User", Flag: -1, Index: 6}, {Name: "domain", Type: "string", Flag: -1, Index: 7}, {Name: "browser", Type: "flags.2?string", Flag: 2, Index: 8}, {Name: "platform", Type: "flags.2?string", Flag: 2, Index: 9}, {Name: "ip", Type: "flags.2?string", Flag: 2, Index: 10}, {Name: "region", Type: "flags.2?string", Flag: 2, Index: 11}, {Name: "match_codes", Type: "flags.3?Vector<string>", Flag: 3, Index: 12}, {Name: "user_id_hint", Type: "flags.4?long", Flag: 4, Index: 13}, {Name: "verified_app_name", Type: "flags.7?string", Flag: 7, Index: 14}, {Name: "tc_session_id", Type: "flags.9?long", Flag: 9, Index: 15}, {Name: "tc_client_id", Type: "flags.10?string", Flag: 10, Index: 16}}}, func() core.Value { return &ConstructorUrlAuthResultRequest_BDCA6167{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallPaperSettings", Constructor: 0x372efcd0, Result: "WallPaperSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "blur", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "motion", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "background_color", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "second_background_color", Type: "flags.4?int", Flag: 4, Index: 4}, {Name: "third_background_color", Type: "flags.5?int", Flag: 5, Index: 5}, {Name: "fourth_background_color", Type: "flags.6?int", Flag: 6, Index: 6}, {Name: "intensity", Type: "flags.3?int", Flag: 3, Index: 7}, {Name: "rotation", Type: "flags.4?int", Flag: 4, Index: 8}, {Name: "emoticon", Type: "flags.7?string", Flag: 7, Index: 9}}}, func() core.Value { return &ConstructorWallPaperSettings_372EFCD0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "webAuthorization", Constructor: 0xa6f8f452, Result: "WebAuthorization", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "bot_id", Type: "long", Flag: -1, Index: 1}, {Name: "domain", Type: "string", Flag: -1, Index: 2}, {Name: "browser", Type: "string", Flag: -1, Index: 3}, {Name: "platform", Type: "string", Flag: -1, Index: 4}, {Name: "date_created", Type: "int", Flag: -1, Index: 5}, {Name: "date_active", Type: "int", Flag: -1, Index: 6}, {Name: "ip", Type: "string", Flag: -1, Index: 7}, {Name: "region", Type: "string", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorWebAuthorization_A6F8F452{} }); err != nil {
		return err
	}
	return nil
}
