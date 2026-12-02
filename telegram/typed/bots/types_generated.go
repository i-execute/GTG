package bots

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedBotsAccessSettings interface {
	core.Value
	isBoxedBotsAccessSettings()
}
type BoxedBotsBotInfo interface {
	core.Value
	isBoxedBotsBotInfo()
}
type BoxedBotsExportedBotToken interface {
	core.Value
	isBoxedBotsExportedBotToken()
}
type BoxedBotsPopularAppBots interface {
	core.Value
	isBoxedBotsPopularAppBots()
}
type BoxedBotsPreviewInfo interface {
	core.Value
	isBoxedBotsPreviewInfo()
}
type BoxedBotsRequestedButton interface {
	core.Value
	isBoxedBotsRequestedButton()
}

type ConstructorBotsAccessSettings_DD1FBF93 struct {
	FFlags1      uint32
	FRestricted2 bool
	FAddUsers3   *[]core.Value
}

func (*ConstructorBotsAccessSettings_DD1FBF93) TLID() uint32               { return 0xdd1fbf93 }
func (*ConstructorBotsAccessSettings_DD1FBF93) TLName() string             { return "bots.accessSettings" }
func (*ConstructorBotsAccessSettings_DD1FBF93) isBoxedBotsAccessSettings() {}
func NewConstructorBotsAccessSettings_DD1FBF93() *ConstructorBotsAccessSettings_DD1FBF93 {
	return &ConstructorBotsAccessSettings_DD1FBF93{}
}

type MethodBotsAddPreviewMedia_17AEB75A struct {
	FBot1      core.Value
	FLangCode2 core.String
	FMedia3    core.Value
}

func (*MethodBotsAddPreviewMedia_17AEB75A) TLID() uint32   { return 0x17aeb75a }
func (*MethodBotsAddPreviewMedia_17AEB75A) TLName() string { return "bots.addPreviewMedia" }
func NewMethodBotsAddPreviewMedia_17AEB75A() *MethodBotsAddPreviewMedia_17AEB75A {
	return &MethodBotsAddPreviewMedia_17AEB75A{}
}

type MethodBotsAddUsername_3501C08A struct {
	FBot1      core.Value
	FUsername2 core.String
}

func (*MethodBotsAddUsername_3501C08A) TLID() uint32   { return 0x3501c08a }
func (*MethodBotsAddUsername_3501C08A) TLName() string { return "bots.addUsername" }
func NewMethodBotsAddUsername_3501C08A() *MethodBotsAddUsername_3501C08A {
	return &MethodBotsAddUsername_3501C08A{}
}

type MethodBotsAllowSendMessage_F132E3EF struct {
	FBot1 core.Value
}

func (*MethodBotsAllowSendMessage_F132E3EF) TLID() uint32   { return 0xf132e3ef }
func (*MethodBotsAllowSendMessage_F132E3EF) TLName() string { return "bots.allowSendMessage" }
func NewMethodBotsAllowSendMessage_F132E3EF() *MethodBotsAllowSendMessage_F132E3EF {
	return &MethodBotsAllowSendMessage_F132E3EF{}
}

type MethodBotsAnswerWebhookJSONQuery_E6213F4D struct {
	FQueryId1 int64
	FData2    core.Value
}

func (*MethodBotsAnswerWebhookJSONQuery_E6213F4D) TLID() uint32 { return 0xe6213f4d }
func (*MethodBotsAnswerWebhookJSONQuery_E6213F4D) TLName() string {
	return "bots.answerWebhookJSONQuery"
}
func NewMethodBotsAnswerWebhookJSONQuery_E6213F4D() *MethodBotsAnswerWebhookJSONQuery_E6213F4D {
	return &MethodBotsAnswerWebhookJSONQuery_E6213F4D{}
}

type ConstructorBotsBotInfo_E8A775B0 struct {
	FName1        core.String
	FAbout2       core.String
	FDescription3 core.String
}

func (*ConstructorBotsBotInfo_E8A775B0) TLID() uint32        { return 0xe8a775b0 }
func (*ConstructorBotsBotInfo_E8A775B0) TLName() string      { return "bots.botInfo" }
func (*ConstructorBotsBotInfo_E8A775B0) isBoxedBotsBotInfo() {}
func NewConstructorBotsBotInfo_E8A775B0() *ConstructorBotsBotInfo_E8A775B0 {
	return &ConstructorBotsBotInfo_E8A775B0{}
}

type MethodBotsCanSendMessage_1359F4E6 struct {
	FBot1 core.Value
}

func (*MethodBotsCanSendMessage_1359F4E6) TLID() uint32   { return 0x1359f4e6 }
func (*MethodBotsCanSendMessage_1359F4E6) TLName() string { return "bots.canSendMessage" }
func NewMethodBotsCanSendMessage_1359F4E6() *MethodBotsCanSendMessage_1359F4E6 {
	return &MethodBotsCanSendMessage_1359F4E6{}
}

type MethodBotsCheckDownloadFileParams_50077589 struct {
	FBot1      core.Value
	FFileName2 core.String
	FUrl3      core.String
}

func (*MethodBotsCheckDownloadFileParams_50077589) TLID() uint32 { return 0x50077589 }
func (*MethodBotsCheckDownloadFileParams_50077589) TLName() string {
	return "bots.checkDownloadFileParams"
}
func NewMethodBotsCheckDownloadFileParams_50077589() *MethodBotsCheckDownloadFileParams_50077589 {
	return &MethodBotsCheckDownloadFileParams_50077589{}
}

type MethodBotsCheckUsername_E3AC4C61 struct {
	FFlags1      uint32
	FAdditional2 bool
	FUsername3   core.String
}

func (*MethodBotsCheckUsername_E3AC4C61) TLID() uint32   { return 0xe3ac4c61 }
func (*MethodBotsCheckUsername_E3AC4C61) TLName() string { return "bots.checkUsername" }
func NewMethodBotsCheckUsername_E3AC4C61() *MethodBotsCheckUsername_E3AC4C61 {
	return &MethodBotsCheckUsername_E3AC4C61{}
}

type MethodBotsCreateBot_E5B17F2B struct {
	FFlags1       uint32
	FViaDeeplink2 bool
	FName3        core.String
	FUsername4    core.String
	FManagerId5   core.Value
}

func (*MethodBotsCreateBot_E5B17F2B) TLID() uint32   { return 0xe5b17f2b }
func (*MethodBotsCreateBot_E5B17F2B) TLName() string { return "bots.createBot" }
func NewMethodBotsCreateBot_E5B17F2B() *MethodBotsCreateBot_E5B17F2B {
	return &MethodBotsCreateBot_E5B17F2B{}
}

type MethodBotsDeletePreviewMedia_2D0135B3 struct {
	FBot1      core.Value
	FLangCode2 core.String
	FMedia3    []core.Value
}

func (*MethodBotsDeletePreviewMedia_2D0135B3) TLID() uint32   { return 0x2d0135b3 }
func (*MethodBotsDeletePreviewMedia_2D0135B3) TLName() string { return "bots.deletePreviewMedia" }
func NewMethodBotsDeletePreviewMedia_2D0135B3() *MethodBotsDeletePreviewMedia_2D0135B3 {
	return &MethodBotsDeletePreviewMedia_2D0135B3{}
}

type MethodBotsEditAccessSettings_31813CD8 struct {
	FFlags1      uint32
	FRestricted2 bool
	FBot3        core.Value
	FAddUsers4   *[]core.Value
}

func (*MethodBotsEditAccessSettings_31813CD8) TLID() uint32   { return 0x31813cd8 }
func (*MethodBotsEditAccessSettings_31813CD8) TLName() string { return "bots.editAccessSettings" }
func NewMethodBotsEditAccessSettings_31813CD8() *MethodBotsEditAccessSettings_31813CD8 {
	return &MethodBotsEditAccessSettings_31813CD8{}
}

type MethodBotsEditPreviewMedia_8525606F struct {
	FBot1      core.Value
	FLangCode2 core.String
	FMedia3    core.Value
	FNewMedia4 core.Value
}

func (*MethodBotsEditPreviewMedia_8525606F) TLID() uint32   { return 0x8525606f }
func (*MethodBotsEditPreviewMedia_8525606F) TLName() string { return "bots.editPreviewMedia" }
func NewMethodBotsEditPreviewMedia_8525606F() *MethodBotsEditPreviewMedia_8525606F {
	return &MethodBotsEditPreviewMedia_8525606F{}
}

type MethodBotsExportBotToken_BD0D99EB struct {
	FBot1    core.Value
	FRevoke2 core.Value
}

func (*MethodBotsExportBotToken_BD0D99EB) TLID() uint32   { return 0xbd0d99eb }
func (*MethodBotsExportBotToken_BD0D99EB) TLName() string { return "bots.exportBotToken" }
func NewMethodBotsExportBotToken_BD0D99EB() *MethodBotsExportBotToken_BD0D99EB {
	return &MethodBotsExportBotToken_BD0D99EB{}
}

type ConstructorBotsExportedBotToken_3C60B621 struct {
	FToken1 core.String
}

func (*ConstructorBotsExportedBotToken_3C60B621) TLID() uint32                 { return 0x3c60b621 }
func (*ConstructorBotsExportedBotToken_3C60B621) TLName() string               { return "bots.exportedBotToken" }
func (*ConstructorBotsExportedBotToken_3C60B621) isBoxedBotsExportedBotToken() {}
func NewConstructorBotsExportedBotToken_3C60B621() *ConstructorBotsExportedBotToken_3C60B621 {
	return &ConstructorBotsExportedBotToken_3C60B621{}
}

type MethodBotsGetAccessSettings_213853A3 struct {
	FBot1 core.Value
}

func (*MethodBotsGetAccessSettings_213853A3) TLID() uint32   { return 0x213853a3 }
func (*MethodBotsGetAccessSettings_213853A3) TLName() string { return "bots.getAccessSettings" }
func NewMethodBotsGetAccessSettings_213853A3() *MethodBotsGetAccessSettings_213853A3 {
	return &MethodBotsGetAccessSettings_213853A3{}
}

type MethodBotsGetAdminedBots_B0711D83 struct {
}

func (*MethodBotsGetAdminedBots_B0711D83) TLID() uint32   { return 0xb0711d83 }
func (*MethodBotsGetAdminedBots_B0711D83) TLName() string { return "bots.getAdminedBots" }
func NewMethodBotsGetAdminedBots_B0711D83() *MethodBotsGetAdminedBots_B0711D83 {
	return &MethodBotsGetAdminedBots_B0711D83{}
}

type MethodBotsGetBotCommands_E34C0DD6 struct {
	FScope1    core.Value
	FLangCode2 core.String
}

func (*MethodBotsGetBotCommands_E34C0DD6) TLID() uint32   { return 0xe34c0dd6 }
func (*MethodBotsGetBotCommands_E34C0DD6) TLName() string { return "bots.getBotCommands" }
func NewMethodBotsGetBotCommands_E34C0DD6() *MethodBotsGetBotCommands_E34C0DD6 {
	return &MethodBotsGetBotCommands_E34C0DD6{}
}

type MethodBotsGetBotInfo_DCD914FD struct {
	FFlags1    uint32
	FBot2      core.Value
	FLangCode3 core.String
}

func (*MethodBotsGetBotInfo_DCD914FD) TLID() uint32   { return 0xdcd914fd }
func (*MethodBotsGetBotInfo_DCD914FD) TLName() string { return "bots.getBotInfo" }
func NewMethodBotsGetBotInfo_DCD914FD() *MethodBotsGetBotInfo_DCD914FD {
	return &MethodBotsGetBotInfo_DCD914FD{}
}

type MethodBotsGetBotMenuButton_9C60EB28 struct {
	FUserId1 core.Value
}

func (*MethodBotsGetBotMenuButton_9C60EB28) TLID() uint32   { return 0x9c60eb28 }
func (*MethodBotsGetBotMenuButton_9C60EB28) TLName() string { return "bots.getBotMenuButton" }
func NewMethodBotsGetBotMenuButton_9C60EB28() *MethodBotsGetBotMenuButton_9C60EB28 {
	return &MethodBotsGetBotMenuButton_9C60EB28{}
}

type MethodBotsGetBotRecommendations_A1B70815 struct {
	FBot1 core.Value
}

func (*MethodBotsGetBotRecommendations_A1B70815) TLID() uint32   { return 0xa1b70815 }
func (*MethodBotsGetBotRecommendations_A1B70815) TLName() string { return "bots.getBotRecommendations" }
func NewMethodBotsGetBotRecommendations_A1B70815() *MethodBotsGetBotRecommendations_A1B70815 {
	return &MethodBotsGetBotRecommendations_A1B70815{}
}

type MethodBotsGetPopularAppBots_C2510192 struct {
	FOffset1 core.String
	FLimit2  int32
}

func (*MethodBotsGetPopularAppBots_C2510192) TLID() uint32   { return 0xc2510192 }
func (*MethodBotsGetPopularAppBots_C2510192) TLName() string { return "bots.getPopularAppBots" }
func NewMethodBotsGetPopularAppBots_C2510192() *MethodBotsGetPopularAppBots_C2510192 {
	return &MethodBotsGetPopularAppBots_C2510192{}
}

type MethodBotsGetPreviewInfo_423AB3AD struct {
	FBot1      core.Value
	FLangCode2 core.String
}

func (*MethodBotsGetPreviewInfo_423AB3AD) TLID() uint32   { return 0x423ab3ad }
func (*MethodBotsGetPreviewInfo_423AB3AD) TLName() string { return "bots.getPreviewInfo" }
func NewMethodBotsGetPreviewInfo_423AB3AD() *MethodBotsGetPreviewInfo_423AB3AD {
	return &MethodBotsGetPreviewInfo_423AB3AD{}
}

type MethodBotsGetPreviewMedias_A2A5594D struct {
	FBot1 core.Value
}

func (*MethodBotsGetPreviewMedias_A2A5594D) TLID() uint32   { return 0xa2a5594d }
func (*MethodBotsGetPreviewMedias_A2A5594D) TLName() string { return "bots.getPreviewMedias" }
func NewMethodBotsGetPreviewMedias_A2A5594D() *MethodBotsGetPreviewMedias_A2A5594D {
	return &MethodBotsGetPreviewMedias_A2A5594D{}
}

type MethodBotsGetRequestedWebViewButton_BF25B7F3 struct {
	FBot1         core.Value
	FWebappReqId2 core.String
}

func (*MethodBotsGetRequestedWebViewButton_BF25B7F3) TLID() uint32 { return 0xbf25b7f3 }
func (*MethodBotsGetRequestedWebViewButton_BF25B7F3) TLName() string {
	return "bots.getRequestedWebViewButton"
}
func NewMethodBotsGetRequestedWebViewButton_BF25B7F3() *MethodBotsGetRequestedWebViewButton_BF25B7F3 {
	return &MethodBotsGetRequestedWebViewButton_BF25B7F3{}
}

type MethodBotsInvokeWebViewCustomMethod_087FC5E7 struct {
	FBot1          core.Value
	FCustomMethod2 core.String
	FParams3       core.Value
}

func (*MethodBotsInvokeWebViewCustomMethod_087FC5E7) TLID() uint32 { return 0x087fc5e7 }
func (*MethodBotsInvokeWebViewCustomMethod_087FC5E7) TLName() string {
	return "bots.invokeWebViewCustomMethod"
}
func NewMethodBotsInvokeWebViewCustomMethod_087FC5E7() *MethodBotsInvokeWebViewCustomMethod_087FC5E7 {
	return &MethodBotsInvokeWebViewCustomMethod_087FC5E7{}
}

type ConstructorBotsPopularAppBots_1991B13B struct {
	FFlags1      uint32
	FNextOffset2 *core.String
	FUsers3      []core.Value
}

func (*ConstructorBotsPopularAppBots_1991B13B) TLID() uint32               { return 0x1991b13b }
func (*ConstructorBotsPopularAppBots_1991B13B) TLName() string             { return "bots.popularAppBots" }
func (*ConstructorBotsPopularAppBots_1991B13B) isBoxedBotsPopularAppBots() {}
func NewConstructorBotsPopularAppBots_1991B13B() *ConstructorBotsPopularAppBots_1991B13B {
	return &ConstructorBotsPopularAppBots_1991B13B{}
}

type ConstructorBotsPreviewInfo_0CA71D64 struct {
	FMedia1     []core.Value
	FLangCodes2 []core.String
}

func (*ConstructorBotsPreviewInfo_0CA71D64) TLID() uint32            { return 0x0ca71d64 }
func (*ConstructorBotsPreviewInfo_0CA71D64) TLName() string          { return "bots.previewInfo" }
func (*ConstructorBotsPreviewInfo_0CA71D64) isBoxedBotsPreviewInfo() {}
func NewConstructorBotsPreviewInfo_0CA71D64() *ConstructorBotsPreviewInfo_0CA71D64 {
	return &ConstructorBotsPreviewInfo_0CA71D64{}
}

type MethodBotsRemoveUsername_C704147D struct {
	FBot1      core.Value
	FUsername2 core.String
}

func (*MethodBotsRemoveUsername_C704147D) TLID() uint32   { return 0xc704147d }
func (*MethodBotsRemoveUsername_C704147D) TLName() string { return "bots.removeUsername" }
func NewMethodBotsRemoveUsername_C704147D() *MethodBotsRemoveUsername_C704147D {
	return &MethodBotsRemoveUsername_C704147D{}
}

type MethodBotsReorderPreviewMedias_B627F3AA struct {
	FBot1      core.Value
	FLangCode2 core.String
	FOrder3    []core.Value
}

func (*MethodBotsReorderPreviewMedias_B627F3AA) TLID() uint32   { return 0xb627f3aa }
func (*MethodBotsReorderPreviewMedias_B627F3AA) TLName() string { return "bots.reorderPreviewMedias" }
func NewMethodBotsReorderPreviewMedias_B627F3AA() *MethodBotsReorderPreviewMedias_B627F3AA {
	return &MethodBotsReorderPreviewMedias_B627F3AA{}
}

type MethodBotsReorderUsernames_9709B1C2 struct {
	FBot1   core.Value
	FOrder2 []core.String
}

func (*MethodBotsReorderUsernames_9709B1C2) TLID() uint32   { return 0x9709b1c2 }
func (*MethodBotsReorderUsernames_9709B1C2) TLName() string { return "bots.reorderUsernames" }
func NewMethodBotsReorderUsernames_9709B1C2() *MethodBotsReorderUsernames_9709B1C2 {
	return &MethodBotsReorderUsernames_9709B1C2{}
}

type MethodBotsRequestWebViewButton_31A2A35E struct {
	FUserId1 core.Value
	FButton2 core.Value
}

func (*MethodBotsRequestWebViewButton_31A2A35E) TLID() uint32   { return 0x31a2a35e }
func (*MethodBotsRequestWebViewButton_31A2A35E) TLName() string { return "bots.requestWebViewButton" }
func NewMethodBotsRequestWebViewButton_31A2A35E() *MethodBotsRequestWebViewButton_31A2A35E {
	return &MethodBotsRequestWebViewButton_31A2A35E{}
}

type ConstructorBotsRequestedButton_F13BBCD7 struct {
	FWebappReqId1 core.String
}

func (*ConstructorBotsRequestedButton_F13BBCD7) TLID() uint32                { return 0xf13bbcd7 }
func (*ConstructorBotsRequestedButton_F13BBCD7) TLName() string              { return "bots.requestedButton" }
func (*ConstructorBotsRequestedButton_F13BBCD7) isBoxedBotsRequestedButton() {}
func NewConstructorBotsRequestedButton_F13BBCD7() *ConstructorBotsRequestedButton_F13BBCD7 {
	return &ConstructorBotsRequestedButton_F13BBCD7{}
}

type MethodBotsResetBotCommands_3D8DE0F9 struct {
	FScope1    core.Value
	FLangCode2 core.String
}

func (*MethodBotsResetBotCommands_3D8DE0F9) TLID() uint32   { return 0x3d8de0f9 }
func (*MethodBotsResetBotCommands_3D8DE0F9) TLName() string { return "bots.resetBotCommands" }
func NewMethodBotsResetBotCommands_3D8DE0F9() *MethodBotsResetBotCommands_3D8DE0F9 {
	return &MethodBotsResetBotCommands_3D8DE0F9{}
}

type MethodBotsSendCustomRequest_AA2769ED struct {
	FCustomMethod1 core.String
	FParams2       core.Value
}

func (*MethodBotsSendCustomRequest_AA2769ED) TLID() uint32   { return 0xaa2769ed }
func (*MethodBotsSendCustomRequest_AA2769ED) TLName() string { return "bots.sendCustomRequest" }
func NewMethodBotsSendCustomRequest_AA2769ED() *MethodBotsSendCustomRequest_AA2769ED {
	return &MethodBotsSendCustomRequest_AA2769ED{}
}

type MethodBotsSetBotBroadcastDefaultAdminRights_788464E1 struct {
	FAdminRights1 core.Value
}

func (*MethodBotsSetBotBroadcastDefaultAdminRights_788464E1) TLID() uint32 { return 0x788464e1 }
func (*MethodBotsSetBotBroadcastDefaultAdminRights_788464E1) TLName() string {
	return "bots.setBotBroadcastDefaultAdminRights"
}
func NewMethodBotsSetBotBroadcastDefaultAdminRights_788464E1() *MethodBotsSetBotBroadcastDefaultAdminRights_788464E1 {
	return &MethodBotsSetBotBroadcastDefaultAdminRights_788464E1{}
}

type MethodBotsSetBotCommands_0517165A struct {
	FScope1    core.Value
	FLangCode2 core.String
	FCommands3 []core.Value
}

func (*MethodBotsSetBotCommands_0517165A) TLID() uint32   { return 0x0517165a }
func (*MethodBotsSetBotCommands_0517165A) TLName() string { return "bots.setBotCommands" }
func NewMethodBotsSetBotCommands_0517165A() *MethodBotsSetBotCommands_0517165A {
	return &MethodBotsSetBotCommands_0517165A{}
}

type MethodBotsSetBotGroupDefaultAdminRights_925EC9EA struct {
	FAdminRights1 core.Value
}

func (*MethodBotsSetBotGroupDefaultAdminRights_925EC9EA) TLID() uint32 { return 0x925ec9ea }
func (*MethodBotsSetBotGroupDefaultAdminRights_925EC9EA) TLName() string {
	return "bots.setBotGroupDefaultAdminRights"
}
func NewMethodBotsSetBotGroupDefaultAdminRights_925EC9EA() *MethodBotsSetBotGroupDefaultAdminRights_925EC9EA {
	return &MethodBotsSetBotGroupDefaultAdminRights_925EC9EA{}
}

type MethodBotsSetBotInfo_10CF3123 struct {
	FFlags1       uint32
	FBot2         core.Value
	FLangCode3    core.String
	FName4        *core.String
	FAbout5       *core.String
	FDescription6 *core.String
}

func (*MethodBotsSetBotInfo_10CF3123) TLID() uint32   { return 0x10cf3123 }
func (*MethodBotsSetBotInfo_10CF3123) TLName() string { return "bots.setBotInfo" }
func NewMethodBotsSetBotInfo_10CF3123() *MethodBotsSetBotInfo_10CF3123 {
	return &MethodBotsSetBotInfo_10CF3123{}
}

type MethodBotsSetBotMenuButton_4504D54F struct {
	FUserId1 core.Value
	FButton2 core.Value
}

func (*MethodBotsSetBotMenuButton_4504D54F) TLID() uint32   { return 0x4504d54f }
func (*MethodBotsSetBotMenuButton_4504D54F) TLName() string { return "bots.setBotMenuButton" }
func NewMethodBotsSetBotMenuButton_4504D54F() *MethodBotsSetBotMenuButton_4504D54F {
	return &MethodBotsSetBotMenuButton_4504D54F{}
}

type MethodBotsSetCustomVerification_F4946757 struct {
	FFlags1             uint32
	FEnabled2           bool
	FBot3               core.Value
	FPeer4              core.Value
	FCustomDescription5 core.Value
}

func (*MethodBotsSetCustomVerification_F4946757) TLID() uint32   { return 0xf4946757 }
func (*MethodBotsSetCustomVerification_F4946757) TLName() string { return "bots.setCustomVerification" }
func NewMethodBotsSetCustomVerification_F4946757() *MethodBotsSetCustomVerification_F4946757 {
	return &MethodBotsSetCustomVerification_F4946757{}
}

type MethodBotsSetJoinChatResults_E71A4810 struct {
	FQueryId1 int64
	FResult2  core.Value
}

func (*MethodBotsSetJoinChatResults_E71A4810) TLID() uint32   { return 0xe71a4810 }
func (*MethodBotsSetJoinChatResults_E71A4810) TLName() string { return "bots.setJoinChatResults" }
func NewMethodBotsSetJoinChatResults_E71A4810() *MethodBotsSetJoinChatResults_E71A4810 {
	return &MethodBotsSetJoinChatResults_E71A4810{}
}

type MethodBotsToggleUserEmojiStatusPermission_06DE6392 struct {
	FBot1     core.Value
	FEnabled2 core.Value
}

func (*MethodBotsToggleUserEmojiStatusPermission_06DE6392) TLID() uint32 { return 0x06de6392 }
func (*MethodBotsToggleUserEmojiStatusPermission_06DE6392) TLName() string {
	return "bots.toggleUserEmojiStatusPermission"
}
func NewMethodBotsToggleUserEmojiStatusPermission_06DE6392() *MethodBotsToggleUserEmojiStatusPermission_06DE6392 {
	return &MethodBotsToggleUserEmojiStatusPermission_06DE6392{}
}

type MethodBotsToggleUsername_053CA973 struct {
	FBot1      core.Value
	FUsername2 core.String
	FActive3   core.Value
}

func (*MethodBotsToggleUsername_053CA973) TLID() uint32   { return 0x053ca973 }
func (*MethodBotsToggleUsername_053CA973) TLName() string { return "bots.toggleUsername" }
func NewMethodBotsToggleUsername_053CA973() *MethodBotsToggleUsername_053CA973 {
	return &MethodBotsToggleUsername_053CA973{}
}

type MethodBotsUpdateStarRefProgram_778B5AB3 struct {
	FFlags1              uint32
	FBot2                core.Value
	FCommissionPermille3 int32
	FDurationMonths4     *int32
}

func (*MethodBotsUpdateStarRefProgram_778B5AB3) TLID() uint32   { return 0x778b5ab3 }
func (*MethodBotsUpdateStarRefProgram_778B5AB3) TLName() string { return "bots.updateStarRefProgram" }
func NewMethodBotsUpdateStarRefProgram_778B5AB3() *MethodBotsUpdateStarRefProgram_778B5AB3 {
	return &MethodBotsUpdateStarRefProgram_778B5AB3{}
}

type MethodBotsUpdateUserEmojiStatus_ED9F30C5 struct {
	FUserId1      core.Value
	FEmojiStatus2 core.Value
}

func (*MethodBotsUpdateUserEmojiStatus_ED9F30C5) TLID() uint32   { return 0xed9f30c5 }
func (*MethodBotsUpdateUserEmojiStatus_ED9F30C5) TLName() string { return "bots.updateUserEmojiStatus" }
func NewMethodBotsUpdateUserEmojiStatus_ED9F30C5() *MethodBotsUpdateUserEmojiStatus_ED9F30C5 {
	return &MethodBotsUpdateUserEmojiStatus_ED9F30C5{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "bots.accessSettings", Constructor: 0xdd1fbf93, Result: "bots.AccessSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "restricted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "add_users", Type: "flags.1?Vector<User>", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorBotsAccessSettings_DD1FBF93{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.addPreviewMedia", Constructor: 0x17aeb75a, Result: "BotPreviewMedia", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}, {Name: "media", Type: "InputMedia", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsAddPreviewMedia_17AEB75A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.addUsername", Constructor: 0x3501c08a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "username", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsAddUsername_3501C08A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.allowSendMessage", Constructor: 0xf132e3ef, Result: "Updates", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsAllowSendMessage_F132E3EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.answerWebhookJSONQuery", Constructor: 0xe6213f4d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "query_id", Type: "long", Flag: -1, Index: 0}, {Name: "data", Type: "DataJSON", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsAnswerWebhookJSONQuery_E6213F4D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.botInfo", Constructor: 0xe8a775b0, Result: "bots.BotInfo", Function: false, Fields: []core.Field{{Name: "name", Type: "string", Flag: -1, Index: 0}, {Name: "about", Type: "string", Flag: -1, Index: 1}, {Name: "description", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorBotsBotInfo_E8A775B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.canSendMessage", Constructor: 0x1359f4e6, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsCanSendMessage_1359F4E6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.checkDownloadFileParams", Constructor: 0x50077589, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "file_name", Type: "string", Flag: -1, Index: 1}, {Name: "url", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsCheckDownloadFileParams_50077589{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.checkUsername", Constructor: 0xe3ac4c61, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "additional", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "username", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsCheckUsername_E3AC4C61{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.createBot", Constructor: 0xe5b17f2b, Result: "User", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "via_deeplink", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "name", Type: "string", Flag: -1, Index: 2}, {Name: "username", Type: "string", Flag: -1, Index: 3}, {Name: "manager_id", Type: "InputUser", Flag: -1, Index: 4}}}, func() core.Value { return &MethodBotsCreateBot_E5B17F2B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.deletePreviewMedia", Constructor: 0x2d0135b3, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}, {Name: "media", Type: "Vector<InputMedia>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsDeletePreviewMedia_2D0135B3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.editAccessSettings", Constructor: 0x31813cd8, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "restricted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 2}, {Name: "add_users", Type: "flags.1?Vector<InputUser>", Flag: 1, Index: 3}}}, func() core.Value { return &MethodBotsEditAccessSettings_31813CD8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.editPreviewMedia", Constructor: 0x8525606f, Result: "BotPreviewMedia", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}, {Name: "media", Type: "InputMedia", Flag: -1, Index: 2}, {Name: "new_media", Type: "InputMedia", Flag: -1, Index: 3}}}, func() core.Value { return &MethodBotsEditPreviewMedia_8525606F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.exportBotToken", Constructor: 0xbd0d99eb, Result: "bots.ExportedBotToken", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "revoke", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsExportBotToken_BD0D99EB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.exportedBotToken", Constructor: 0x3c60b621, Result: "bots.ExportedBotToken", Function: false, Fields: []core.Field{{Name: "token", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorBotsExportedBotToken_3C60B621{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getAccessSettings", Constructor: 0x213853a3, Result: "bots.AccessSettings", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsGetAccessSettings_213853A3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getAdminedBots", Constructor: 0xb0711d83, Result: "Vector<User>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodBotsGetAdminedBots_B0711D83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getBotCommands", Constructor: 0xe34c0dd6, Result: "Vector<BotCommand>", Function: true, Fields: []core.Field{{Name: "scope", Type: "BotCommandScope", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsGetBotCommands_E34C0DD6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getBotInfo", Constructor: 0xdcd914fd, Result: "bots.BotInfo", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "bot", Type: "flags.0?InputUser", Flag: 0, Index: 1}, {Name: "lang_code", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsGetBotInfo_DCD914FD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getBotMenuButton", Constructor: 0x9c60eb28, Result: "BotMenuButton", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsGetBotMenuButton_9C60EB28{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getBotRecommendations", Constructor: 0xa1b70815, Result: "users.Users", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsGetBotRecommendations_A1B70815{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getPopularAppBots", Constructor: 0xc2510192, Result: "bots.PopularAppBots", Function: true, Fields: []core.Field{{Name: "offset", Type: "string", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsGetPopularAppBots_C2510192{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getPreviewInfo", Constructor: 0x423ab3ad, Result: "bots.PreviewInfo", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsGetPreviewInfo_423AB3AD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getPreviewMedias", Constructor: 0xa2a5594d, Result: "Vector<BotPreviewMedia>", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsGetPreviewMedias_A2A5594D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.getRequestedWebViewButton", Constructor: 0xbf25b7f3, Result: "KeyboardButton", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "webapp_req_id", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsGetRequestedWebViewButton_BF25B7F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.invokeWebViewCustomMethod", Constructor: 0x087fc5e7, Result: "DataJSON", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "custom_method", Type: "string", Flag: -1, Index: 1}, {Name: "params", Type: "DataJSON", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsInvokeWebViewCustomMethod_087FC5E7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.popularAppBots", Constructor: 0x1991b13b, Result: "bots.PopularAppBots", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorBotsPopularAppBots_1991B13B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.previewInfo", Constructor: 0x0ca71d64, Result: "bots.PreviewInfo", Function: false, Fields: []core.Field{{Name: "media", Type: "Vector<BotPreviewMedia>", Flag: -1, Index: 0}, {Name: "lang_codes", Type: "Vector<string>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorBotsPreviewInfo_0CA71D64{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.removeUsername", Constructor: 0xc704147d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "username", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsRemoveUsername_C704147D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.reorderPreviewMedias", Constructor: 0xb627f3aa, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}, {Name: "order", Type: "Vector<InputMedia>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsReorderPreviewMedias_B627F3AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.reorderUsernames", Constructor: 0x9709b1c2, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "order", Type: "Vector<string>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsReorderUsernames_9709B1C2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.requestWebViewButton", Constructor: 0x31a2a35e, Result: "bots.RequestedButton", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "button", Type: "KeyboardButton", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsRequestWebViewButton_31A2A35E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.requestedButton", Constructor: 0xf13bbcd7, Result: "bots.RequestedButton", Function: false, Fields: []core.Field{{Name: "webapp_req_id", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorBotsRequestedButton_F13BBCD7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.resetBotCommands", Constructor: 0x3d8de0f9, Result: "Bool", Function: true, Fields: []core.Field{{Name: "scope", Type: "BotCommandScope", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsResetBotCommands_3D8DE0F9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.sendCustomRequest", Constructor: 0xaa2769ed, Result: "DataJSON", Function: true, Fields: []core.Field{{Name: "custom_method", Type: "string", Flag: -1, Index: 0}, {Name: "params", Type: "DataJSON", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsSendCustomRequest_AA2769ED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.setBotBroadcastDefaultAdminRights", Constructor: 0x788464e1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "admin_rights", Type: "ChatAdminRights", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsSetBotBroadcastDefaultAdminRights_788464E1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.setBotCommands", Constructor: 0x0517165a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "scope", Type: "BotCommandScope", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}, {Name: "commands", Type: "Vector<BotCommand>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsSetBotCommands_0517165A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.setBotGroupDefaultAdminRights", Constructor: 0x925ec9ea, Result: "Bool", Function: true, Fields: []core.Field{{Name: "admin_rights", Type: "ChatAdminRights", Flag: -1, Index: 0}}}, func() core.Value { return &MethodBotsSetBotGroupDefaultAdminRights_925EC9EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.setBotInfo", Constructor: 0x10cf3123, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "bot", Type: "flags.2?InputUser", Flag: 2, Index: 1}, {Name: "lang_code", Type: "string", Flag: -1, Index: 2}, {Name: "name", Type: "flags.3?string", Flag: 3, Index: 3}, {Name: "about", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "description", Type: "flags.1?string", Flag: 1, Index: 5}}}, func() core.Value { return &MethodBotsSetBotInfo_10CF3123{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.setBotMenuButton", Constructor: 0x4504d54f, Result: "Bool", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "button", Type: "BotMenuButton", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsSetBotMenuButton_4504D54F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.setCustomVerification", Constructor: 0xf4946757, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "enabled", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "bot", Type: "flags.0?InputUser", Flag: 0, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "custom_description", Type: "flags.2?TextWithEntities", Flag: 2, Index: 4}}}, func() core.Value { return &MethodBotsSetCustomVerification_F4946757{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.setJoinChatResults", Constructor: 0xe71a4810, Result: "Bool", Function: true, Fields: []core.Field{{Name: "query_id", Type: "long", Flag: -1, Index: 0}, {Name: "result", Type: "JoinChatBotResult", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsSetJoinChatResults_E71A4810{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.toggleUserEmojiStatusPermission", Constructor: 0x06de6392, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsToggleUserEmojiStatusPermission_06DE6392{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.toggleUsername", Constructor: 0x053ca973, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "username", Type: "string", Flag: -1, Index: 1}, {Name: "active", Type: "Bool", Flag: -1, Index: 2}}}, func() core.Value { return &MethodBotsToggleUsername_053CA973{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.updateStarRefProgram", Constructor: 0x778b5ab3, Result: "StarRefProgram", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 1}, {Name: "commission_permille", Type: "int", Flag: -1, Index: 2}, {Name: "duration_months", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &MethodBotsUpdateStarRefProgram_778B5AB3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "bots.updateUserEmojiStatus", Constructor: 0xed9f30c5, Result: "Bool", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "emoji_status", Type: "EmojiStatus", Flag: -1, Index: 1}}}, func() core.Value { return &MethodBotsUpdateUserEmojiStatus_ED9F30C5{} }); err != nil {
		return err
	}
	return nil
}
