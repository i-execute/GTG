package base04

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedBotInlineResult interface {
	core.Value
	isBoxedBotInlineResult()
}
type BoxedCdnConfig interface {
	core.Value
	isBoxedCdnConfig()
}
type BoxedCdnPublicKey interface {
	core.Value
	isBoxedCdnPublicKey()
}
type BoxedChannelAdminLogEventAction interface {
	core.Value
	isBoxedChannelAdminLogEventAction()
}
type BoxedDataJSON interface {
	core.Value
	isBoxedDataJSON()
}
type BoxedDraftMessage interface {
	core.Value
	isBoxedDraftMessage()
}
type BoxedExportedMessageLink interface {
	core.Value
	isBoxedExportedMessageLink()
}
type BoxedGame interface {
	core.Value
	isBoxedGame()
}
type BoxedHighScore interface {
	core.Value
	isBoxedHighScore()
}
type BoxedInlineBotSwitchPM interface {
	core.Value
	isBoxedInlineBotSwitchPM()
}
type BoxedInputBotInlineMessageID interface {
	core.Value
	isBoxedInputBotInlineMessageID()
}
type BoxedInputGame interface {
	core.Value
	isBoxedInputGame()
}
type BoxedInputPaymentCredentials interface {
	core.Value
	isBoxedInputPaymentCredentials()
}
type BoxedInputPhoneCall interface {
	core.Value
	isBoxedInputPhoneCall()
}
type BoxedInputStickerSetItem interface {
	core.Value
	isBoxedInputStickerSetItem()
}
type BoxedInputStickeredMedia interface {
	core.Value
	isBoxedInputStickeredMedia()
}
type BoxedInputWebDocument interface {
	core.Value
	isBoxedInputWebDocument()
}
type BoxedInputWebFileLocation interface {
	core.Value
	isBoxedInputWebFileLocation()
}
type BoxedInvoice interface {
	core.Value
	isBoxedInvoice()
}
type BoxedLabeledPrice interface {
	core.Value
	isBoxedLabeledPrice()
}
type BoxedLangPackDifference interface {
	core.Value
	isBoxedLangPackDifference()
}
type BoxedLangPackLanguage interface {
	core.Value
	isBoxedLangPackLanguage()
}
type BoxedLangPackString interface {
	core.Value
	isBoxedLangPackString()
}
type BoxedMaskCoords interface {
	core.Value
	isBoxedMaskCoords()
}
type BoxedMessageFwdHeader interface {
	core.Value
	isBoxedMessageFwdHeader()
}
type BoxedPageBlock interface {
	core.Value
	isBoxedPageBlock()
}
type BoxedPaymentCharge interface {
	core.Value
	isBoxedPaymentCharge()
}
type BoxedPaymentRequestedInfo interface {
	core.Value
	isBoxedPaymentRequestedInfo()
}
type BoxedPaymentSavedCredentials interface {
	core.Value
	isBoxedPaymentSavedCredentials()
}
type BoxedPhoneCall interface {
	core.Value
	isBoxedPhoneCall()
}
type BoxedPhoneCallDiscardReason interface {
	core.Value
	isBoxedPhoneCallDiscardReason()
}
type BoxedPhoneCallProtocol interface {
	core.Value
	isBoxedPhoneCallProtocol()
}
type BoxedPhoneConnection interface {
	core.Value
	isBoxedPhoneConnection()
}
type BoxedPostAddress interface {
	core.Value
	isBoxedPostAddress()
}
type BoxedRichText interface {
	core.Value
	isBoxedRichText()
}
type BoxedShippingOption interface {
	core.Value
	isBoxedShippingOption()
}
type BoxedStickerSetCovered interface {
	core.Value
	isBoxedStickerSetCovered()
}
type BoxedTopPeer interface {
	core.Value
	isBoxedTopPeer()
}
type BoxedTopPeerCategory interface {
	core.Value
	isBoxedTopPeerCategory()
}
type BoxedTopPeerCategoryPeers interface {
	core.Value
	isBoxedTopPeerCategoryPeers()
}
type BoxedWebDocument interface {
	core.Value
	isBoxedWebDocument()
}

type ConstructorBotInlineMediaResult_17DB940B struct {
	FFlags1       uint32
	FId2          core.String
	FType3        core.String
	FPhoto4       core.Value
	FDocument5    core.Value
	FTitle6       *core.String
	FDescription7 *core.String
	FSendMessage8 core.Value
}

func (*ConstructorBotInlineMediaResult_17DB940B) TLID() uint32            { return 0x17db940b }
func (*ConstructorBotInlineMediaResult_17DB940B) TLName() string          { return "botInlineMediaResult" }
func (*ConstructorBotInlineMediaResult_17DB940B) isBoxedBotInlineResult() {}
func NewConstructorBotInlineMediaResult_17DB940B() *ConstructorBotInlineMediaResult_17DB940B {
	return &ConstructorBotInlineMediaResult_17DB940B{}
}

type ConstructorBotInlineResult_11965F3A struct {
	FFlags1       uint32
	FId2          core.String
	FType3        core.String
	FTitle4       *core.String
	FDescription5 *core.String
	FUrl6         *core.String
	FThumb7       core.Value
	FContent8     core.Value
	FSendMessage9 core.Value
}

func (*ConstructorBotInlineResult_11965F3A) TLID() uint32            { return 0x11965f3a }
func (*ConstructorBotInlineResult_11965F3A) TLName() string          { return "botInlineResult" }
func (*ConstructorBotInlineResult_11965F3A) isBoxedBotInlineResult() {}
func NewConstructorBotInlineResult_11965F3A() *ConstructorBotInlineResult_11965F3A {
	return &ConstructorBotInlineResult_11965F3A{}
}

type ConstructorCdnConfig_5725E40A struct {
	FPublicKeys1 []core.Value
}

func (*ConstructorCdnConfig_5725E40A) TLID() uint32      { return 0x5725e40a }
func (*ConstructorCdnConfig_5725E40A) TLName() string    { return "cdnConfig" }
func (*ConstructorCdnConfig_5725E40A) isBoxedCdnConfig() {}
func NewConstructorCdnConfig_5725E40A() *ConstructorCdnConfig_5725E40A {
	return &ConstructorCdnConfig_5725E40A{}
}

type ConstructorCdnPublicKey_C982EABA struct {
	FDcId1      int32
	FPublicKey2 core.String
}

func (*ConstructorCdnPublicKey_C982EABA) TLID() uint32         { return 0xc982eaba }
func (*ConstructorCdnPublicKey_C982EABA) TLName() string       { return "cdnPublicKey" }
func (*ConstructorCdnPublicKey_C982EABA) isBoxedCdnPublicKey() {}
func NewConstructorCdnPublicKey_C982EABA() *ConstructorCdnPublicKey_C982EABA {
	return &ConstructorCdnPublicKey_C982EABA{}
}

type ConstructorChannelAdminLogEventActionChangeAbout_55188A2E struct {
	FPrevValue1 core.String
	FNewValue2  core.String
}

func (*ConstructorChannelAdminLogEventActionChangeAbout_55188A2E) TLID() uint32 { return 0x55188a2e }
func (*ConstructorChannelAdminLogEventActionChangeAbout_55188A2E) TLName() string {
	return "channelAdminLogEventActionChangeAbout"
}
func (*ConstructorChannelAdminLogEventActionChangeAbout_55188A2E) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeAbout_55188A2E() *ConstructorChannelAdminLogEventActionChangeAbout_55188A2E {
	return &ConstructorChannelAdminLogEventActionChangeAbout_55188A2E{}
}

type ConstructorChannelAdminLogEventActionChangePhoto_434BD2AF struct {
	FPrevPhoto1 core.Value
	FNewPhoto2  core.Value
}

func (*ConstructorChannelAdminLogEventActionChangePhoto_434BD2AF) TLID() uint32 { return 0x434bd2af }
func (*ConstructorChannelAdminLogEventActionChangePhoto_434BD2AF) TLName() string {
	return "channelAdminLogEventActionChangePhoto"
}
func (*ConstructorChannelAdminLogEventActionChangePhoto_434BD2AF) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangePhoto_434BD2AF() *ConstructorChannelAdminLogEventActionChangePhoto_434BD2AF {
	return &ConstructorChannelAdminLogEventActionChangePhoto_434BD2AF{}
}

type ConstructorChannelAdminLogEventActionChangeTitle_E6DFB825 struct {
	FPrevValue1 core.String
	FNewValue2  core.String
}

func (*ConstructorChannelAdminLogEventActionChangeTitle_E6DFB825) TLID() uint32 { return 0xe6dfb825 }
func (*ConstructorChannelAdminLogEventActionChangeTitle_E6DFB825) TLName() string {
	return "channelAdminLogEventActionChangeTitle"
}
func (*ConstructorChannelAdminLogEventActionChangeTitle_E6DFB825) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeTitle_E6DFB825() *ConstructorChannelAdminLogEventActionChangeTitle_E6DFB825 {
	return &ConstructorChannelAdminLogEventActionChangeTitle_E6DFB825{}
}

type ConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38 struct {
	FPrevValue1 core.String
	FNewValue2  core.String
}

func (*ConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38) TLID() uint32 { return 0x6a4afc38 }
func (*ConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38) TLName() string {
	return "channelAdminLogEventActionChangeUsername"
}
func (*ConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38() *ConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38 {
	return &ConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38{}
}

type ConstructorChannelAdminLogEventActionDeleteMessage_42E047BB struct {
	FMessage1 core.Value
}

func (*ConstructorChannelAdminLogEventActionDeleteMessage_42E047BB) TLID() uint32 { return 0x42e047bb }
func (*ConstructorChannelAdminLogEventActionDeleteMessage_42E047BB) TLName() string {
	return "channelAdminLogEventActionDeleteMessage"
}
func (*ConstructorChannelAdminLogEventActionDeleteMessage_42E047BB) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionDeleteMessage_42E047BB() *ConstructorChannelAdminLogEventActionDeleteMessage_42E047BB {
	return &ConstructorChannelAdminLogEventActionDeleteMessage_42E047BB{}
}

type ConstructorChannelAdminLogEventActionEditMessage_709B2405 struct {
	FPrevMessage1 core.Value
	FNewMessage2  core.Value
}

func (*ConstructorChannelAdminLogEventActionEditMessage_709B2405) TLID() uint32 { return 0x709b2405 }
func (*ConstructorChannelAdminLogEventActionEditMessage_709B2405) TLName() string {
	return "channelAdminLogEventActionEditMessage"
}
func (*ConstructorChannelAdminLogEventActionEditMessage_709B2405) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionEditMessage_709B2405() *ConstructorChannelAdminLogEventActionEditMessage_709B2405 {
	return &ConstructorChannelAdminLogEventActionEditMessage_709B2405{}
}

type ConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8 struct {
	FParticipant1 core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8) TLID() uint32 {
	return 0xe31c34d8
}
func (*ConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8) TLName() string {
	return "channelAdminLogEventActionParticipantInvite"
}
func (*ConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8() *ConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8 {
	return &ConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8{}
}

type ConstructorChannelAdminLogEventActionParticipantJoin_183040D3 struct {
}

func (*ConstructorChannelAdminLogEventActionParticipantJoin_183040D3) TLID() uint32 {
	return 0x183040d3
}
func (*ConstructorChannelAdminLogEventActionParticipantJoin_183040D3) TLName() string {
	return "channelAdminLogEventActionParticipantJoin"
}
func (*ConstructorChannelAdminLogEventActionParticipantJoin_183040D3) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantJoin_183040D3() *ConstructorChannelAdminLogEventActionParticipantJoin_183040D3 {
	return &ConstructorChannelAdminLogEventActionParticipantJoin_183040D3{}
}

type ConstructorChannelAdminLogEventActionParticipantLeave_F89777F2 struct {
}

func (*ConstructorChannelAdminLogEventActionParticipantLeave_F89777F2) TLID() uint32 {
	return 0xf89777f2
}
func (*ConstructorChannelAdminLogEventActionParticipantLeave_F89777F2) TLName() string {
	return "channelAdminLogEventActionParticipantLeave"
}
func (*ConstructorChannelAdminLogEventActionParticipantLeave_F89777F2) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantLeave_F89777F2() *ConstructorChannelAdminLogEventActionParticipantLeave_F89777F2 {
	return &ConstructorChannelAdminLogEventActionParticipantLeave_F89777F2{}
}

type ConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710 struct {
	FPrevParticipant1 core.Value
	FNewParticipant2  core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710) TLID() uint32 {
	return 0xd5676710
}
func (*ConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710) TLName() string {
	return "channelAdminLogEventActionParticipantToggleAdmin"
}
func (*ConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710() *ConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710 {
	return &ConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710{}
}

type ConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E struct {
	FPrevParticipant1 core.Value
	FNewParticipant2  core.Value
}

func (*ConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E) TLID() uint32 {
	return 0xe6d83d7e
}
func (*ConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E) TLName() string {
	return "channelAdminLogEventActionParticipantToggleBan"
}
func (*ConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E() *ConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E {
	return &ConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E{}
}

type ConstructorChannelAdminLogEventActionToggleInvites_1B7907AE struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleInvites_1B7907AE) TLID() uint32 { return 0x1b7907ae }
func (*ConstructorChannelAdminLogEventActionToggleInvites_1B7907AE) TLName() string {
	return "channelAdminLogEventActionToggleInvites"
}
func (*ConstructorChannelAdminLogEventActionToggleInvites_1B7907AE) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleInvites_1B7907AE() *ConstructorChannelAdminLogEventActionToggleInvites_1B7907AE {
	return &ConstructorChannelAdminLogEventActionToggleInvites_1B7907AE{}
}

type ConstructorChannelAdminLogEventActionToggleSignatures_26AE0971 struct {
	FNewValue1 core.Value
}

func (*ConstructorChannelAdminLogEventActionToggleSignatures_26AE0971) TLID() uint32 {
	return 0x26ae0971
}
func (*ConstructorChannelAdminLogEventActionToggleSignatures_26AE0971) TLName() string {
	return "channelAdminLogEventActionToggleSignatures"
}
func (*ConstructorChannelAdminLogEventActionToggleSignatures_26AE0971) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionToggleSignatures_26AE0971() *ConstructorChannelAdminLogEventActionToggleSignatures_26AE0971 {
	return &ConstructorChannelAdminLogEventActionToggleSignatures_26AE0971{}
}

type ConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18 struct {
	FMessage1 core.Value
}

func (*ConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18) TLID() uint32 { return 0xe9e82c18 }
func (*ConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18) TLName() string {
	return "channelAdminLogEventActionUpdatePinned"
}
func (*ConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18) isBoxedChannelAdminLogEventAction() {
}
func NewConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18() *ConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18 {
	return &ConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18{}
}

type ConstructorDataJSON_7D748D04 struct {
	FData1 core.String
}

func (*ConstructorDataJSON_7D748D04) TLID() uint32     { return 0x7d748d04 }
func (*ConstructorDataJSON_7D748D04) TLName() string   { return "dataJSON" }
func (*ConstructorDataJSON_7D748D04) isBoxedDataJSON() {}
func NewConstructorDataJSON_7D748D04() *ConstructorDataJSON_7D748D04 {
	return &ConstructorDataJSON_7D748D04{}
}

type ConstructorDraftMessage_60FE3294 struct {
	FFlags1          uint32
	FNoWebpage2      bool
	FInvertMedia3    bool
	FReplyTo4        core.Value
	FMessage5        core.String
	FEntities6       *[]core.Value
	FMedia7          core.Value
	FDate8           int32
	FEffect9         *int64
	FSuggestedPost10 core.Value
	FRichMessage11   core.Value
}

func (*ConstructorDraftMessage_60FE3294) TLID() uint32         { return 0x60fe3294 }
func (*ConstructorDraftMessage_60FE3294) TLName() string       { return "draftMessage" }
func (*ConstructorDraftMessage_60FE3294) isBoxedDraftMessage() {}
func NewConstructorDraftMessage_60FE3294() *ConstructorDraftMessage_60FE3294 {
	return &ConstructorDraftMessage_60FE3294{}
}

type ConstructorDraftMessageEmpty_1B0C841A struct {
	FFlags1 uint32
	FDate2  *int32
}

func (*ConstructorDraftMessageEmpty_1B0C841A) TLID() uint32         { return 0x1b0c841a }
func (*ConstructorDraftMessageEmpty_1B0C841A) TLName() string       { return "draftMessageEmpty" }
func (*ConstructorDraftMessageEmpty_1B0C841A) isBoxedDraftMessage() {}
func NewConstructorDraftMessageEmpty_1B0C841A() *ConstructorDraftMessageEmpty_1B0C841A {
	return &ConstructorDraftMessageEmpty_1B0C841A{}
}

type ConstructorExportedMessageLink_5DAB1AF4 struct {
	FLink1 core.String
	FHtml2 core.String
}

func (*ConstructorExportedMessageLink_5DAB1AF4) TLID() uint32                { return 0x5dab1af4 }
func (*ConstructorExportedMessageLink_5DAB1AF4) TLName() string              { return "exportedMessageLink" }
func (*ConstructorExportedMessageLink_5DAB1AF4) isBoxedExportedMessageLink() {}
func NewConstructorExportedMessageLink_5DAB1AF4() *ConstructorExportedMessageLink_5DAB1AF4 {
	return &ConstructorExportedMessageLink_5DAB1AF4{}
}

type ConstructorGame_BDF9653B struct {
	FFlags1       uint32
	FId2          int64
	FAccessHash3  int64
	FShortName4   core.String
	FTitle5       core.String
	FDescription6 core.String
	FPhoto7       core.Value
	FDocument8    core.Value
}

func (*ConstructorGame_BDF9653B) TLID() uint32               { return 0xbdf9653b }
func (*ConstructorGame_BDF9653B) TLName() string             { return "game" }
func (*ConstructorGame_BDF9653B) isBoxedGame()               {}
func NewConstructorGame_BDF9653B() *ConstructorGame_BDF9653B { return &ConstructorGame_BDF9653B{} }

type ConstructorHighScore_73A379EB struct {
	FPos1    int32
	FUserId2 int64
	FScore3  int32
}

func (*ConstructorHighScore_73A379EB) TLID() uint32      { return 0x73a379eb }
func (*ConstructorHighScore_73A379EB) TLName() string    { return "highScore" }
func (*ConstructorHighScore_73A379EB) isBoxedHighScore() {}
func NewConstructorHighScore_73A379EB() *ConstructorHighScore_73A379EB {
	return &ConstructorHighScore_73A379EB{}
}

type ConstructorInlineBotSwitchPM_3C20629F struct {
	FText1       core.String
	FStartParam2 core.String
}

func (*ConstructorInlineBotSwitchPM_3C20629F) TLID() uint32              { return 0x3c20629f }
func (*ConstructorInlineBotSwitchPM_3C20629F) TLName() string            { return "inlineBotSwitchPM" }
func (*ConstructorInlineBotSwitchPM_3C20629F) isBoxedInlineBotSwitchPM() {}
func NewConstructorInlineBotSwitchPM_3C20629F() *ConstructorInlineBotSwitchPM_3C20629F {
	return &ConstructorInlineBotSwitchPM_3C20629F{}
}

type ConstructorInputBotInlineMessageID_890C3D89 struct {
	FDcId1       int32
	FId2         int64
	FAccessHash3 int64
}

func (*ConstructorInputBotInlineMessageID_890C3D89) TLID() uint32                    { return 0x890c3d89 }
func (*ConstructorInputBotInlineMessageID_890C3D89) TLName() string                  { return "inputBotInlineMessageID" }
func (*ConstructorInputBotInlineMessageID_890C3D89) isBoxedInputBotInlineMessageID() {}
func NewConstructorInputBotInlineMessageID_890C3D89() *ConstructorInputBotInlineMessageID_890C3D89 {
	return &ConstructorInputBotInlineMessageID_890C3D89{}
}

type ConstructorInputBotInlineMessageID64_B6D915D7 struct {
	FDcId1       int32
	FOwnerId2    int64
	FId3         int32
	FAccessHash4 int64
}

func (*ConstructorInputBotInlineMessageID64_B6D915D7) TLID() uint32 { return 0xb6d915d7 }
func (*ConstructorInputBotInlineMessageID64_B6D915D7) TLName() string {
	return "inputBotInlineMessageID64"
}
func (*ConstructorInputBotInlineMessageID64_B6D915D7) isBoxedInputBotInlineMessageID() {}
func NewConstructorInputBotInlineMessageID64_B6D915D7() *ConstructorInputBotInlineMessageID64_B6D915D7 {
	return &ConstructorInputBotInlineMessageID64_B6D915D7{}
}

type ConstructorInputGameID_032C3E77 struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputGameID_032C3E77) TLID() uint32      { return 0x032c3e77 }
func (*ConstructorInputGameID_032C3E77) TLName() string    { return "inputGameID" }
func (*ConstructorInputGameID_032C3E77) isBoxedInputGame() {}
func NewConstructorInputGameID_032C3E77() *ConstructorInputGameID_032C3E77 {
	return &ConstructorInputGameID_032C3E77{}
}

type ConstructorInputGameShortName_C331E80A struct {
	FBotId1     core.Value
	FShortName2 core.String
}

func (*ConstructorInputGameShortName_C331E80A) TLID() uint32      { return 0xc331e80a }
func (*ConstructorInputGameShortName_C331E80A) TLName() string    { return "inputGameShortName" }
func (*ConstructorInputGameShortName_C331E80A) isBoxedInputGame() {}
func NewConstructorInputGameShortName_C331E80A() *ConstructorInputGameShortName_C331E80A {
	return &ConstructorInputGameShortName_C331E80A{}
}

type ConstructorInputPageBlockMap_574B617F struct {
	FGeo1     core.Value
	FZoom2    int32
	FW3       int32
	FH4       int32
	FCaption5 core.Value
}

func (*ConstructorInputPageBlockMap_574B617F) TLID() uint32      { return 0x574b617f }
func (*ConstructorInputPageBlockMap_574B617F) TLName() string    { return "inputPageBlockMap" }
func (*ConstructorInputPageBlockMap_574B617F) isBoxedPageBlock() {}
func NewConstructorInputPageBlockMap_574B617F() *ConstructorInputPageBlockMap_574B617F {
	return &ConstructorInputPageBlockMap_574B617F{}
}

type ConstructorInputPaymentCredentials_3417D728 struct {
	FFlags1 uint32
	FSave2  bool
	FData3  core.Value
}

func (*ConstructorInputPaymentCredentials_3417D728) TLID() uint32                    { return 0x3417d728 }
func (*ConstructorInputPaymentCredentials_3417D728) TLName() string                  { return "inputPaymentCredentials" }
func (*ConstructorInputPaymentCredentials_3417D728) isBoxedInputPaymentCredentials() {}
func NewConstructorInputPaymentCredentials_3417D728() *ConstructorInputPaymentCredentials_3417D728 {
	return &ConstructorInputPaymentCredentials_3417D728{}
}

type ConstructorInputPaymentCredentialsApplePay_0AA1C39F struct {
	FPaymentData1 core.Value
}

func (*ConstructorInputPaymentCredentialsApplePay_0AA1C39F) TLID() uint32 { return 0x0aa1c39f }
func (*ConstructorInputPaymentCredentialsApplePay_0AA1C39F) TLName() string {
	return "inputPaymentCredentialsApplePay"
}
func (*ConstructorInputPaymentCredentialsApplePay_0AA1C39F) isBoxedInputPaymentCredentials() {}
func NewConstructorInputPaymentCredentialsApplePay_0AA1C39F() *ConstructorInputPaymentCredentialsApplePay_0AA1C39F {
	return &ConstructorInputPaymentCredentialsApplePay_0AA1C39F{}
}

type ConstructorInputPaymentCredentialsGooglePay_8AC32801 struct {
	FPaymentToken1 core.Value
}

func (*ConstructorInputPaymentCredentialsGooglePay_8AC32801) TLID() uint32 { return 0x8ac32801 }
func (*ConstructorInputPaymentCredentialsGooglePay_8AC32801) TLName() string {
	return "inputPaymentCredentialsGooglePay"
}
func (*ConstructorInputPaymentCredentialsGooglePay_8AC32801) isBoxedInputPaymentCredentials() {}
func NewConstructorInputPaymentCredentialsGooglePay_8AC32801() *ConstructorInputPaymentCredentialsGooglePay_8AC32801 {
	return &ConstructorInputPaymentCredentialsGooglePay_8AC32801{}
}

type ConstructorInputPaymentCredentialsSaved_C10EB2CF struct {
	FId1          core.String
	FTmpPassword2 core.Bytes
}

func (*ConstructorInputPaymentCredentialsSaved_C10EB2CF) TLID() uint32 { return 0xc10eb2cf }
func (*ConstructorInputPaymentCredentialsSaved_C10EB2CF) TLName() string {
	return "inputPaymentCredentialsSaved"
}
func (*ConstructorInputPaymentCredentialsSaved_C10EB2CF) isBoxedInputPaymentCredentials() {}
func NewConstructorInputPaymentCredentialsSaved_C10EB2CF() *ConstructorInputPaymentCredentialsSaved_C10EB2CF {
	return &ConstructorInputPaymentCredentialsSaved_C10EB2CF{}
}

type ConstructorInputPhoneCall_1E36FDED struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputPhoneCall_1E36FDED) TLID() uint32           { return 0x1e36fded }
func (*ConstructorInputPhoneCall_1E36FDED) TLName() string         { return "inputPhoneCall" }
func (*ConstructorInputPhoneCall_1E36FDED) isBoxedInputPhoneCall() {}
func NewConstructorInputPhoneCall_1E36FDED() *ConstructorInputPhoneCall_1E36FDED {
	return &ConstructorInputPhoneCall_1E36FDED{}
}

type ConstructorInputStickerSetItem_32DA9E9C struct {
	FFlags1      uint32
	FDocument2   core.Value
	FEmoji3      core.String
	FMaskCoords4 core.Value
	FKeywords5   *core.String
}

func (*ConstructorInputStickerSetItem_32DA9E9C) TLID() uint32                { return 0x32da9e9c }
func (*ConstructorInputStickerSetItem_32DA9E9C) TLName() string              { return "inputStickerSetItem" }
func (*ConstructorInputStickerSetItem_32DA9E9C) isBoxedInputStickerSetItem() {}
func NewConstructorInputStickerSetItem_32DA9E9C() *ConstructorInputStickerSetItem_32DA9E9C {
	return &ConstructorInputStickerSetItem_32DA9E9C{}
}

type ConstructorInputStickeredMediaDocument_0438865B struct {
	FId1 core.Value
}

func (*ConstructorInputStickeredMediaDocument_0438865B) TLID() uint32 { return 0x0438865b }
func (*ConstructorInputStickeredMediaDocument_0438865B) TLName() string {
	return "inputStickeredMediaDocument"
}
func (*ConstructorInputStickeredMediaDocument_0438865B) isBoxedInputStickeredMedia() {}
func NewConstructorInputStickeredMediaDocument_0438865B() *ConstructorInputStickeredMediaDocument_0438865B {
	return &ConstructorInputStickeredMediaDocument_0438865B{}
}

type ConstructorInputStickeredMediaPhoto_4A992157 struct {
	FId1 core.Value
}

func (*ConstructorInputStickeredMediaPhoto_4A992157) TLID() uint32 { return 0x4a992157 }
func (*ConstructorInputStickeredMediaPhoto_4A992157) TLName() string {
	return "inputStickeredMediaPhoto"
}
func (*ConstructorInputStickeredMediaPhoto_4A992157) isBoxedInputStickeredMedia() {}
func NewConstructorInputStickeredMediaPhoto_4A992157() *ConstructorInputStickeredMediaPhoto_4A992157 {
	return &ConstructorInputStickeredMediaPhoto_4A992157{}
}

type ConstructorInputWebDocument_9BED434D struct {
	FUrl1        core.String
	FSize2       int32
	FMimeType3   core.String
	FAttributes4 []core.Value
}

func (*ConstructorInputWebDocument_9BED434D) TLID() uint32             { return 0x9bed434d }
func (*ConstructorInputWebDocument_9BED434D) TLName() string           { return "inputWebDocument" }
func (*ConstructorInputWebDocument_9BED434D) isBoxedInputWebDocument() {}
func NewConstructorInputWebDocument_9BED434D() *ConstructorInputWebDocument_9BED434D {
	return &ConstructorInputWebDocument_9BED434D{}
}

type ConstructorInputWebFileAudioAlbumThumbLocation_F46FE924 struct {
	FFlags1     uint32
	FSmall2     bool
	FDocument3  core.Value
	FTitle4     *core.String
	FPerformer5 *core.String
}

func (*ConstructorInputWebFileAudioAlbumThumbLocation_F46FE924) TLID() uint32 { return 0xf46fe924 }
func (*ConstructorInputWebFileAudioAlbumThumbLocation_F46FE924) TLName() string {
	return "inputWebFileAudioAlbumThumbLocation"
}
func (*ConstructorInputWebFileAudioAlbumThumbLocation_F46FE924) isBoxedInputWebFileLocation() {}
func NewConstructorInputWebFileAudioAlbumThumbLocation_F46FE924() *ConstructorInputWebFileAudioAlbumThumbLocation_F46FE924 {
	return &ConstructorInputWebFileAudioAlbumThumbLocation_F46FE924{}
}

type ConstructorInputWebFileGeoPointLocation_9F2221C9 struct {
	FGeoPoint1   core.Value
	FAccessHash2 int64
	FW3          int32
	FH4          int32
	FZoom5       int32
	FScale6      int32
}

func (*ConstructorInputWebFileGeoPointLocation_9F2221C9) TLID() uint32 { return 0x9f2221c9 }
func (*ConstructorInputWebFileGeoPointLocation_9F2221C9) TLName() string {
	return "inputWebFileGeoPointLocation"
}
func (*ConstructorInputWebFileGeoPointLocation_9F2221C9) isBoxedInputWebFileLocation() {}
func NewConstructorInputWebFileGeoPointLocation_9F2221C9() *ConstructorInputWebFileGeoPointLocation_9F2221C9 {
	return &ConstructorInputWebFileGeoPointLocation_9F2221C9{}
}

type ConstructorInputWebFileLocation_C239D686 struct {
	FUrl1        core.String
	FAccessHash2 int64
}

func (*ConstructorInputWebFileLocation_C239D686) TLID() uint32                 { return 0xc239d686 }
func (*ConstructorInputWebFileLocation_C239D686) TLName() string               { return "inputWebFileLocation" }
func (*ConstructorInputWebFileLocation_C239D686) isBoxedInputWebFileLocation() {}
func NewConstructorInputWebFileLocation_C239D686() *ConstructorInputWebFileLocation_C239D686 {
	return &ConstructorInputWebFileLocation_C239D686{}
}

type ConstructorInvoice_049EE584 struct {
	FFlags1                    uint32
	FTest2                     bool
	FNameRequested3            bool
	FPhoneRequested4           bool
	FEmailRequested5           bool
	FShippingAddressRequested6 bool
	FFlexible7                 bool
	FPhoneToProvider8          bool
	FEmailToProvider9          bool
	FRecurring10               bool
	FCurrency11                core.String
	FPrices12                  []core.Value
	FMaxTipAmount13            *int64
	FSuggestedTipAmounts14     *[]int64
	FTermsUrl15                *core.String
	FSubscriptionPeriod16      *int32
}

func (*ConstructorInvoice_049EE584) TLID() uint32    { return 0x049ee584 }
func (*ConstructorInvoice_049EE584) TLName() string  { return "invoice" }
func (*ConstructorInvoice_049EE584) isBoxedInvoice() {}
func NewConstructorInvoice_049EE584() *ConstructorInvoice_049EE584 {
	return &ConstructorInvoice_049EE584{}
}

type ConstructorLabeledPrice_CB296BF8 struct {
	FLabel1  core.String
	FAmount2 int64
}

func (*ConstructorLabeledPrice_CB296BF8) TLID() uint32         { return 0xcb296bf8 }
func (*ConstructorLabeledPrice_CB296BF8) TLName() string       { return "labeledPrice" }
func (*ConstructorLabeledPrice_CB296BF8) isBoxedLabeledPrice() {}
func NewConstructorLabeledPrice_CB296BF8() *ConstructorLabeledPrice_CB296BF8 {
	return &ConstructorLabeledPrice_CB296BF8{}
}

type ConstructorLangPackDifference_F385C1F6 struct {
	FLangCode1    core.String
	FFromVersion2 int32
	FVersion3     int32
	FStrings4     []core.Value
}

func (*ConstructorLangPackDifference_F385C1F6) TLID() uint32               { return 0xf385c1f6 }
func (*ConstructorLangPackDifference_F385C1F6) TLName() string             { return "langPackDifference" }
func (*ConstructorLangPackDifference_F385C1F6) isBoxedLangPackDifference() {}
func NewConstructorLangPackDifference_F385C1F6() *ConstructorLangPackDifference_F385C1F6 {
	return &ConstructorLangPackDifference_F385C1F6{}
}

type ConstructorLangPackLanguage_EECA5CE3 struct {
	FFlags1            uint32
	FOfficial2         bool
	FRtl3              bool
	FBeta4             bool
	FName5             core.String
	FNativeName6       core.String
	FLangCode7         core.String
	FBaseLangCode8     *core.String
	FPluralCode9       core.String
	FStringsCount10    int32
	FTranslatedCount11 int32
	FTranslationsUrl12 core.String
}

func (*ConstructorLangPackLanguage_EECA5CE3) TLID() uint32             { return 0xeeca5ce3 }
func (*ConstructorLangPackLanguage_EECA5CE3) TLName() string           { return "langPackLanguage" }
func (*ConstructorLangPackLanguage_EECA5CE3) isBoxedLangPackLanguage() {}
func NewConstructorLangPackLanguage_EECA5CE3() *ConstructorLangPackLanguage_EECA5CE3 {
	return &ConstructorLangPackLanguage_EECA5CE3{}
}

type ConstructorLangPackString_CAD181F6 struct {
	FKey1   core.String
	FValue2 core.String
}

func (*ConstructorLangPackString_CAD181F6) TLID() uint32           { return 0xcad181f6 }
func (*ConstructorLangPackString_CAD181F6) TLName() string         { return "langPackString" }
func (*ConstructorLangPackString_CAD181F6) isBoxedLangPackString() {}
func NewConstructorLangPackString_CAD181F6() *ConstructorLangPackString_CAD181F6 {
	return &ConstructorLangPackString_CAD181F6{}
}

type ConstructorLangPackStringDeleted_2979EEB2 struct {
	FKey1 core.String
}

func (*ConstructorLangPackStringDeleted_2979EEB2) TLID() uint32           { return 0x2979eeb2 }
func (*ConstructorLangPackStringDeleted_2979EEB2) TLName() string         { return "langPackStringDeleted" }
func (*ConstructorLangPackStringDeleted_2979EEB2) isBoxedLangPackString() {}
func NewConstructorLangPackStringDeleted_2979EEB2() *ConstructorLangPackStringDeleted_2979EEB2 {
	return &ConstructorLangPackStringDeleted_2979EEB2{}
}

type ConstructorLangPackStringPluralized_6C47AC9F struct {
	FFlags1      uint32
	FKey2        core.String
	FZeroValue3  *core.String
	FOneValue4   *core.String
	FTwoValue5   *core.String
	FFewValue6   *core.String
	FManyValue7  *core.String
	FOtherValue8 core.String
}

func (*ConstructorLangPackStringPluralized_6C47AC9F) TLID() uint32 { return 0x6c47ac9f }
func (*ConstructorLangPackStringPluralized_6C47AC9F) TLName() string {
	return "langPackStringPluralized"
}
func (*ConstructorLangPackStringPluralized_6C47AC9F) isBoxedLangPackString() {}
func NewConstructorLangPackStringPluralized_6C47AC9F() *ConstructorLangPackStringPluralized_6C47AC9F {
	return &ConstructorLangPackStringPluralized_6C47AC9F{}
}

type ConstructorMaskCoords_AED6DBB2 struct {
	FN1    int32
	FX2    float64
	FY3    float64
	FZoom4 float64
}

func (*ConstructorMaskCoords_AED6DBB2) TLID() uint32       { return 0xaed6dbb2 }
func (*ConstructorMaskCoords_AED6DBB2) TLName() string     { return "maskCoords" }
func (*ConstructorMaskCoords_AED6DBB2) isBoxedMaskCoords() {}
func NewConstructorMaskCoords_AED6DBB2() *ConstructorMaskCoords_AED6DBB2 {
	return &ConstructorMaskCoords_AED6DBB2{}
}

type ConstructorMessageFwdHeader_4E4DF4BB struct {
	FFlags1           uint32
	FImported2        bool
	FSavedOut3        bool
	FFromId4          core.Value
	FFromName5        *core.String
	FDate6            int32
	FChannelPost7     *int32
	FPostAuthor8      *core.String
	FSavedFromPeer9   core.Value
	FSavedFromMsgId10 *int32
	FSavedFromId11    core.Value
	FSavedFromName12  *core.String
	FSavedDate13      *int32
	FPsaType14        *core.String
}

func (*ConstructorMessageFwdHeader_4E4DF4BB) TLID() uint32             { return 0x4e4df4bb }
func (*ConstructorMessageFwdHeader_4E4DF4BB) TLName() string           { return "messageFwdHeader" }
func (*ConstructorMessageFwdHeader_4E4DF4BB) isBoxedMessageFwdHeader() {}
func NewConstructorMessageFwdHeader_4E4DF4BB() *ConstructorMessageFwdHeader_4E4DF4BB {
	return &ConstructorMessageFwdHeader_4E4DF4BB{}
}

type ConstructorPageBlockAnchor_CE0D37B0 struct {
	FName1 core.String
}

func (*ConstructorPageBlockAnchor_CE0D37B0) TLID() uint32      { return 0xce0d37b0 }
func (*ConstructorPageBlockAnchor_CE0D37B0) TLName() string    { return "pageBlockAnchor" }
func (*ConstructorPageBlockAnchor_CE0D37B0) isBoxedPageBlock() {}
func NewConstructorPageBlockAnchor_CE0D37B0() *ConstructorPageBlockAnchor_CE0D37B0 {
	return &ConstructorPageBlockAnchor_CE0D37B0{}
}

type ConstructorPageBlockAudio_804361EA struct {
	FAudioId1 int64
	FCaption2 core.Value
}

func (*ConstructorPageBlockAudio_804361EA) TLID() uint32      { return 0x804361ea }
func (*ConstructorPageBlockAudio_804361EA) TLName() string    { return "pageBlockAudio" }
func (*ConstructorPageBlockAudio_804361EA) isBoxedPageBlock() {}
func NewConstructorPageBlockAudio_804361EA() *ConstructorPageBlockAudio_804361EA {
	return &ConstructorPageBlockAudio_804361EA{}
}

type ConstructorPageBlockAuthorDate_BAAFE5E0 struct {
	FAuthor1        core.Value
	FPublishedDate2 int32
}

func (*ConstructorPageBlockAuthorDate_BAAFE5E0) TLID() uint32      { return 0xbaafe5e0 }
func (*ConstructorPageBlockAuthorDate_BAAFE5E0) TLName() string    { return "pageBlockAuthorDate" }
func (*ConstructorPageBlockAuthorDate_BAAFE5E0) isBoxedPageBlock() {}
func NewConstructorPageBlockAuthorDate_BAAFE5E0() *ConstructorPageBlockAuthorDate_BAAFE5E0 {
	return &ConstructorPageBlockAuthorDate_BAAFE5E0{}
}

type ConstructorPageBlockBlockquote_66D1670B struct {
	FFlags1     uint32
	FCollapsed2 bool
	FText3      core.Value
	FCaption4   core.Value
}

func (*ConstructorPageBlockBlockquote_66D1670B) TLID() uint32      { return 0x66d1670b }
func (*ConstructorPageBlockBlockquote_66D1670B) TLName() string    { return "pageBlockBlockquote" }
func (*ConstructorPageBlockBlockquote_66D1670B) isBoxedPageBlock() {}
func NewConstructorPageBlockBlockquote_66D1670B() *ConstructorPageBlockBlockquote_66D1670B {
	return &ConstructorPageBlockBlockquote_66D1670B{}
}

type ConstructorPageBlockBlockquoteBlocks_0E6E47C4 struct {
	FBlocks1  []core.Value
	FCaption2 core.Value
}

func (*ConstructorPageBlockBlockquoteBlocks_0E6E47C4) TLID() uint32 { return 0x0e6e47c4 }
func (*ConstructorPageBlockBlockquoteBlocks_0E6E47C4) TLName() string {
	return "pageBlockBlockquoteBlocks"
}
func (*ConstructorPageBlockBlockquoteBlocks_0E6E47C4) isBoxedPageBlock() {}
func NewConstructorPageBlockBlockquoteBlocks_0E6E47C4() *ConstructorPageBlockBlockquoteBlocks_0E6E47C4 {
	return &ConstructorPageBlockBlockquoteBlocks_0E6E47C4{}
}

type ConstructorPageBlockButtonRow_6D640318 struct {
	FFlags1       uint32
	FAlignLeft2   bool
	FAlignCenter3 bool
	FAlignRight4  bool
	FButtons5     []core.Value
}

func (*ConstructorPageBlockButtonRow_6D640318) TLID() uint32      { return 0x6d640318 }
func (*ConstructorPageBlockButtonRow_6D640318) TLName() string    { return "pageBlockButtonRow" }
func (*ConstructorPageBlockButtonRow_6D640318) isBoxedPageBlock() {}
func NewConstructorPageBlockButtonRow_6D640318() *ConstructorPageBlockButtonRow_6D640318 {
	return &ConstructorPageBlockButtonRow_6D640318{}
}

type ConstructorPageBlockChannel_EF1751B5 struct {
	FChannel1 core.Value
}

func (*ConstructorPageBlockChannel_EF1751B5) TLID() uint32      { return 0xef1751b5 }
func (*ConstructorPageBlockChannel_EF1751B5) TLName() string    { return "pageBlockChannel" }
func (*ConstructorPageBlockChannel_EF1751B5) isBoxedPageBlock() {}
func NewConstructorPageBlockChannel_EF1751B5() *ConstructorPageBlockChannel_EF1751B5 {
	return &ConstructorPageBlockChannel_EF1751B5{}
}

type ConstructorPageBlockCollage_65A0FA4D struct {
	FItems1   []core.Value
	FCaption2 core.Value
}

func (*ConstructorPageBlockCollage_65A0FA4D) TLID() uint32      { return 0x65a0fa4d }
func (*ConstructorPageBlockCollage_65A0FA4D) TLName() string    { return "pageBlockCollage" }
func (*ConstructorPageBlockCollage_65A0FA4D) isBoxedPageBlock() {}
func NewConstructorPageBlockCollage_65A0FA4D() *ConstructorPageBlockCollage_65A0FA4D {
	return &ConstructorPageBlockCollage_65A0FA4D{}
}

type ConstructorPageBlockCover_39F23300 struct {
	FCover1 core.Value
}

func (*ConstructorPageBlockCover_39F23300) TLID() uint32      { return 0x39f23300 }
func (*ConstructorPageBlockCover_39F23300) TLName() string    { return "pageBlockCover" }
func (*ConstructorPageBlockCover_39F23300) isBoxedPageBlock() {}
func NewConstructorPageBlockCover_39F23300() *ConstructorPageBlockCover_39F23300 {
	return &ConstructorPageBlockCover_39F23300{}
}

type ConstructorPageBlockDetails_76768BED struct {
	FFlags1  uint32
	FOpen2   bool
	FBlocks3 []core.Value
	FTitle4  core.Value
}

func (*ConstructorPageBlockDetails_76768BED) TLID() uint32      { return 0x76768bed }
func (*ConstructorPageBlockDetails_76768BED) TLName() string    { return "pageBlockDetails" }
func (*ConstructorPageBlockDetails_76768BED) isBoxedPageBlock() {}
func NewConstructorPageBlockDetails_76768BED() *ConstructorPageBlockDetails_76768BED {
	return &ConstructorPageBlockDetails_76768BED{}
}

type ConstructorPageBlockDivider_DB20B188 struct {
}

func (*ConstructorPageBlockDivider_DB20B188) TLID() uint32      { return 0xdb20b188 }
func (*ConstructorPageBlockDivider_DB20B188) TLName() string    { return "pageBlockDivider" }
func (*ConstructorPageBlockDivider_DB20B188) isBoxedPageBlock() {}
func NewConstructorPageBlockDivider_DB20B188() *ConstructorPageBlockDivider_DB20B188 {
	return &ConstructorPageBlockDivider_DB20B188{}
}

type ConstructorPageBlockDocument_38FA3BA3 struct {
	FDocumentId1 int64
	FCaption2    core.Value
}

func (*ConstructorPageBlockDocument_38FA3BA3) TLID() uint32      { return 0x38fa3ba3 }
func (*ConstructorPageBlockDocument_38FA3BA3) TLName() string    { return "pageBlockDocument" }
func (*ConstructorPageBlockDocument_38FA3BA3) isBoxedPageBlock() {}
func NewConstructorPageBlockDocument_38FA3BA3() *ConstructorPageBlockDocument_38FA3BA3 {
	return &ConstructorPageBlockDocument_38FA3BA3{}
}

type ConstructorPageBlockEmbed_A8718DC5 struct {
	FFlags1          uint32
	FFullWidth2      bool
	FAllowScrolling3 bool
	FUrl4            *core.String
	FHtml5           *core.String
	FPosterPhotoId6  *int64
	FW7              *int32
	FH8              *int32
	FCaption9        core.Value
}

func (*ConstructorPageBlockEmbed_A8718DC5) TLID() uint32      { return 0xa8718dc5 }
func (*ConstructorPageBlockEmbed_A8718DC5) TLName() string    { return "pageBlockEmbed" }
func (*ConstructorPageBlockEmbed_A8718DC5) isBoxedPageBlock() {}
func NewConstructorPageBlockEmbed_A8718DC5() *ConstructorPageBlockEmbed_A8718DC5 {
	return &ConstructorPageBlockEmbed_A8718DC5{}
}

type ConstructorPageBlockEmbedPost_F259A80B struct {
	FUrl1           core.String
	FWebpageId2     int64
	FAuthorPhotoId3 int64
	FAuthor4        core.String
	FDate5          int32
	FBlocks6        []core.Value
	FCaption7       core.Value
}

func (*ConstructorPageBlockEmbedPost_F259A80B) TLID() uint32      { return 0xf259a80b }
func (*ConstructorPageBlockEmbedPost_F259A80B) TLName() string    { return "pageBlockEmbedPost" }
func (*ConstructorPageBlockEmbedPost_F259A80B) isBoxedPageBlock() {}
func NewConstructorPageBlockEmbedPost_F259A80B() *ConstructorPageBlockEmbedPost_F259A80B {
	return &ConstructorPageBlockEmbedPost_F259A80B{}
}

type ConstructorPageBlockFooter_48870999 struct {
	FText1 core.Value
}

func (*ConstructorPageBlockFooter_48870999) TLID() uint32      { return 0x48870999 }
func (*ConstructorPageBlockFooter_48870999) TLName() string    { return "pageBlockFooter" }
func (*ConstructorPageBlockFooter_48870999) isBoxedPageBlock() {}
func NewConstructorPageBlockFooter_48870999() *ConstructorPageBlockFooter_48870999 {
	return &ConstructorPageBlockFooter_48870999{}
}

type ConstructorPageBlockHeader_BFD064EC struct {
	FText1 core.Value
}

func (*ConstructorPageBlockHeader_BFD064EC) TLID() uint32      { return 0xbfd064ec }
func (*ConstructorPageBlockHeader_BFD064EC) TLName() string    { return "pageBlockHeader" }
func (*ConstructorPageBlockHeader_BFD064EC) isBoxedPageBlock() {}
func NewConstructorPageBlockHeader_BFD064EC() *ConstructorPageBlockHeader_BFD064EC {
	return &ConstructorPageBlockHeader_BFD064EC{}
}

type ConstructorPageBlockHeading1_BAFF072F struct {
	FText1 core.Value
}

func (*ConstructorPageBlockHeading1_BAFF072F) TLID() uint32      { return 0xbaff072f }
func (*ConstructorPageBlockHeading1_BAFF072F) TLName() string    { return "pageBlockHeading1" }
func (*ConstructorPageBlockHeading1_BAFF072F) isBoxedPageBlock() {}
func NewConstructorPageBlockHeading1_BAFF072F() *ConstructorPageBlockHeading1_BAFF072F {
	return &ConstructorPageBlockHeading1_BAFF072F{}
}

type ConstructorPageBlockHeading2_096B2AEC struct {
	FText1 core.Value
}

func (*ConstructorPageBlockHeading2_096B2AEC) TLID() uint32      { return 0x096b2aec }
func (*ConstructorPageBlockHeading2_096B2AEC) TLName() string    { return "pageBlockHeading2" }
func (*ConstructorPageBlockHeading2_096B2AEC) isBoxedPageBlock() {}
func NewConstructorPageBlockHeading2_096B2AEC() *ConstructorPageBlockHeading2_096B2AEC {
	return &ConstructorPageBlockHeading2_096B2AEC{}
}

type ConstructorPageBlockHeading3_67E731AD struct {
	FText1 core.Value
}

func (*ConstructorPageBlockHeading3_67E731AD) TLID() uint32      { return 0x67e731ad }
func (*ConstructorPageBlockHeading3_67E731AD) TLName() string    { return "pageBlockHeading3" }
func (*ConstructorPageBlockHeading3_67E731AD) isBoxedPageBlock() {}
func NewConstructorPageBlockHeading3_67E731AD() *ConstructorPageBlockHeading3_67E731AD {
	return &ConstructorPageBlockHeading3_67E731AD{}
}

type ConstructorPageBlockHeading4_B532772B struct {
	FText1 core.Value
}

func (*ConstructorPageBlockHeading4_B532772B) TLID() uint32      { return 0xb532772b }
func (*ConstructorPageBlockHeading4_B532772B) TLName() string    { return "pageBlockHeading4" }
func (*ConstructorPageBlockHeading4_B532772B) isBoxedPageBlock() {}
func NewConstructorPageBlockHeading4_B532772B() *ConstructorPageBlockHeading4_B532772B {
	return &ConstructorPageBlockHeading4_B532772B{}
}

type ConstructorPageBlockHeading5_DBBE6C6A struct {
	FText1 core.Value
}

func (*ConstructorPageBlockHeading5_DBBE6C6A) TLID() uint32      { return 0xdbbe6c6a }
func (*ConstructorPageBlockHeading5_DBBE6C6A) TLName() string    { return "pageBlockHeading5" }
func (*ConstructorPageBlockHeading5_DBBE6C6A) isBoxedPageBlock() {}
func NewConstructorPageBlockHeading5_DBBE6C6A() *ConstructorPageBlockHeading5_DBBE6C6A {
	return &ConstructorPageBlockHeading5_DBBE6C6A{}
}

type ConstructorPageBlockHeading6_682A41A9 struct {
	FText1 core.Value
}

func (*ConstructorPageBlockHeading6_682A41A9) TLID() uint32      { return 0x682a41a9 }
func (*ConstructorPageBlockHeading6_682A41A9) TLName() string    { return "pageBlockHeading6" }
func (*ConstructorPageBlockHeading6_682A41A9) isBoxedPageBlock() {}
func NewConstructorPageBlockHeading6_682A41A9() *ConstructorPageBlockHeading6_682A41A9 {
	return &ConstructorPageBlockHeading6_682A41A9{}
}

type ConstructorPageBlockKicker_1E148390 struct {
	FText1 core.Value
}

func (*ConstructorPageBlockKicker_1E148390) TLID() uint32      { return 0x1e148390 }
func (*ConstructorPageBlockKicker_1E148390) TLName() string    { return "pageBlockKicker" }
func (*ConstructorPageBlockKicker_1E148390) isBoxedPageBlock() {}
func NewConstructorPageBlockKicker_1E148390() *ConstructorPageBlockKicker_1E148390 {
	return &ConstructorPageBlockKicker_1E148390{}
}

type ConstructorPageBlockList_E4E88011 struct {
	FItems1 []core.Value
}

func (*ConstructorPageBlockList_E4E88011) TLID() uint32      { return 0xe4e88011 }
func (*ConstructorPageBlockList_E4E88011) TLName() string    { return "pageBlockList" }
func (*ConstructorPageBlockList_E4E88011) isBoxedPageBlock() {}
func NewConstructorPageBlockList_E4E88011() *ConstructorPageBlockList_E4E88011 {
	return &ConstructorPageBlockList_E4E88011{}
}

type ConstructorPageBlockMap_A44F3EF6 struct {
	FGeo1     core.Value
	FZoom2    int32
	FW3       int32
	FH4       int32
	FCaption5 core.Value
}

func (*ConstructorPageBlockMap_A44F3EF6) TLID() uint32      { return 0xa44f3ef6 }
func (*ConstructorPageBlockMap_A44F3EF6) TLName() string    { return "pageBlockMap" }
func (*ConstructorPageBlockMap_A44F3EF6) isBoxedPageBlock() {}
func NewConstructorPageBlockMap_A44F3EF6() *ConstructorPageBlockMap_A44F3EF6 {
	return &ConstructorPageBlockMap_A44F3EF6{}
}

type ConstructorPageBlockMath_59080C20 struct {
	FSource1 core.String
}

func (*ConstructorPageBlockMath_59080C20) TLID() uint32      { return 0x59080c20 }
func (*ConstructorPageBlockMath_59080C20) TLName() string    { return "pageBlockMath" }
func (*ConstructorPageBlockMath_59080C20) isBoxedPageBlock() {}
func NewConstructorPageBlockMath_59080C20() *ConstructorPageBlockMath_59080C20 {
	return &ConstructorPageBlockMath_59080C20{}
}

type ConstructorPageBlockOrderedList_1FD6F6C1 struct {
	FFlags1    uint32
	FReversed2 bool
	FItems3    []core.Value
	FStart4    *int32
	FType5     *core.String
}

func (*ConstructorPageBlockOrderedList_1FD6F6C1) TLID() uint32      { return 0x1fd6f6c1 }
func (*ConstructorPageBlockOrderedList_1FD6F6C1) TLName() string    { return "pageBlockOrderedList" }
func (*ConstructorPageBlockOrderedList_1FD6F6C1) isBoxedPageBlock() {}
func NewConstructorPageBlockOrderedList_1FD6F6C1() *ConstructorPageBlockOrderedList_1FD6F6C1 {
	return &ConstructorPageBlockOrderedList_1FD6F6C1{}
}

type ConstructorPageBlockParagraph_467A0766 struct {
	FText1 core.Value
}

func (*ConstructorPageBlockParagraph_467A0766) TLID() uint32      { return 0x467a0766 }
func (*ConstructorPageBlockParagraph_467A0766) TLName() string    { return "pageBlockParagraph" }
func (*ConstructorPageBlockParagraph_467A0766) isBoxedPageBlock() {}
func NewConstructorPageBlockParagraph_467A0766() *ConstructorPageBlockParagraph_467A0766 {
	return &ConstructorPageBlockParagraph_467A0766{}
}

type ConstructorPageBlockPhoto_1759C560 struct {
	FFlags1     uint32
	FSpoiler2   bool
	FPhotoId3   int64
	FCaption4   core.Value
	FUrl5       *core.String
	FWebpageId6 *int64
}

func (*ConstructorPageBlockPhoto_1759C560) TLID() uint32      { return 0x1759c560 }
func (*ConstructorPageBlockPhoto_1759C560) TLName() string    { return "pageBlockPhoto" }
func (*ConstructorPageBlockPhoto_1759C560) isBoxedPageBlock() {}
func NewConstructorPageBlockPhoto_1759C560() *ConstructorPageBlockPhoto_1759C560 {
	return &ConstructorPageBlockPhoto_1759C560{}
}

type ConstructorPageBlockPreformatted_C070D93E struct {
	FText1     core.Value
	FLanguage2 core.String
}

func (*ConstructorPageBlockPreformatted_C070D93E) TLID() uint32      { return 0xc070d93e }
func (*ConstructorPageBlockPreformatted_C070D93E) TLName() string    { return "pageBlockPreformatted" }
func (*ConstructorPageBlockPreformatted_C070D93E) isBoxedPageBlock() {}
func NewConstructorPageBlockPreformatted_C070D93E() *ConstructorPageBlockPreformatted_C070D93E {
	return &ConstructorPageBlockPreformatted_C070D93E{}
}

type ConstructorPageBlockPullquote_4F4456D3 struct {
	FText1    core.Value
	FCaption2 core.Value
}

func (*ConstructorPageBlockPullquote_4F4456D3) TLID() uint32      { return 0x4f4456d3 }
func (*ConstructorPageBlockPullquote_4F4456D3) TLName() string    { return "pageBlockPullquote" }
func (*ConstructorPageBlockPullquote_4F4456D3) isBoxedPageBlock() {}
func NewConstructorPageBlockPullquote_4F4456D3() *ConstructorPageBlockPullquote_4F4456D3 {
	return &ConstructorPageBlockPullquote_4F4456D3{}
}

type ConstructorPageBlockRelatedArticles_16115A96 struct {
	FTitle1    core.Value
	FArticles2 []core.Value
}

func (*ConstructorPageBlockRelatedArticles_16115A96) TLID() uint32 { return 0x16115a96 }
func (*ConstructorPageBlockRelatedArticles_16115A96) TLName() string {
	return "pageBlockRelatedArticles"
}
func (*ConstructorPageBlockRelatedArticles_16115A96) isBoxedPageBlock() {}
func NewConstructorPageBlockRelatedArticles_16115A96() *ConstructorPageBlockRelatedArticles_16115A96 {
	return &ConstructorPageBlockRelatedArticles_16115A96{}
}

type ConstructorPageBlockSlideshow_031F9590 struct {
	FItems1   []core.Value
	FCaption2 core.Value
}

func (*ConstructorPageBlockSlideshow_031F9590) TLID() uint32      { return 0x031f9590 }
func (*ConstructorPageBlockSlideshow_031F9590) TLName() string    { return "pageBlockSlideshow" }
func (*ConstructorPageBlockSlideshow_031F9590) isBoxedPageBlock() {}
func NewConstructorPageBlockSlideshow_031F9590() *ConstructorPageBlockSlideshow_031F9590 {
	return &ConstructorPageBlockSlideshow_031F9590{}
}

type ConstructorPageBlockSubheader_F12BB6E1 struct {
	FText1 core.Value
}

func (*ConstructorPageBlockSubheader_F12BB6E1) TLID() uint32      { return 0xf12bb6e1 }
func (*ConstructorPageBlockSubheader_F12BB6E1) TLName() string    { return "pageBlockSubheader" }
func (*ConstructorPageBlockSubheader_F12BB6E1) isBoxedPageBlock() {}
func NewConstructorPageBlockSubheader_F12BB6E1() *ConstructorPageBlockSubheader_F12BB6E1 {
	return &ConstructorPageBlockSubheader_F12BB6E1{}
}

type ConstructorPageBlockSubtitle_8FFA9A1F struct {
	FText1 core.Value
}

func (*ConstructorPageBlockSubtitle_8FFA9A1F) TLID() uint32      { return 0x8ffa9a1f }
func (*ConstructorPageBlockSubtitle_8FFA9A1F) TLName() string    { return "pageBlockSubtitle" }
func (*ConstructorPageBlockSubtitle_8FFA9A1F) isBoxedPageBlock() {}
func NewConstructorPageBlockSubtitle_8FFA9A1F() *ConstructorPageBlockSubtitle_8FFA9A1F {
	return &ConstructorPageBlockSubtitle_8FFA9A1F{}
}

type ConstructorPageBlockTable_BF4DEA82 struct {
	FFlags1    uint32
	FBordered2 bool
	FStriped3  bool
	FCompact4  bool
	FTitle5    core.Value
	FRows6     []core.Value
}

func (*ConstructorPageBlockTable_BF4DEA82) TLID() uint32      { return 0xbf4dea82 }
func (*ConstructorPageBlockTable_BF4DEA82) TLName() string    { return "pageBlockTable" }
func (*ConstructorPageBlockTable_BF4DEA82) isBoxedPageBlock() {}
func NewConstructorPageBlockTable_BF4DEA82() *ConstructorPageBlockTable_BF4DEA82 {
	return &ConstructorPageBlockTable_BF4DEA82{}
}

type ConstructorPageBlockThinking_3C29A3E2 struct {
	FText1 core.Value
}

func (*ConstructorPageBlockThinking_3C29A3E2) TLID() uint32      { return 0x3c29a3e2 }
func (*ConstructorPageBlockThinking_3C29A3E2) TLName() string    { return "pageBlockThinking" }
func (*ConstructorPageBlockThinking_3C29A3E2) isBoxedPageBlock() {}
func NewConstructorPageBlockThinking_3C29A3E2() *ConstructorPageBlockThinking_3C29A3E2 {
	return &ConstructorPageBlockThinking_3C29A3E2{}
}

type ConstructorPageBlockTitle_70ABC3FD struct {
	FText1 core.Value
}

func (*ConstructorPageBlockTitle_70ABC3FD) TLID() uint32      { return 0x70abc3fd }
func (*ConstructorPageBlockTitle_70ABC3FD) TLName() string    { return "pageBlockTitle" }
func (*ConstructorPageBlockTitle_70ABC3FD) isBoxedPageBlock() {}
func NewConstructorPageBlockTitle_70ABC3FD() *ConstructorPageBlockTitle_70ABC3FD {
	return &ConstructorPageBlockTitle_70ABC3FD{}
}

type ConstructorPageBlockUnsupported_13567E8A struct {
}

func (*ConstructorPageBlockUnsupported_13567E8A) TLID() uint32      { return 0x13567e8a }
func (*ConstructorPageBlockUnsupported_13567E8A) TLName() string    { return "pageBlockUnsupported" }
func (*ConstructorPageBlockUnsupported_13567E8A) isBoxedPageBlock() {}
func NewConstructorPageBlockUnsupported_13567E8A() *ConstructorPageBlockUnsupported_13567E8A {
	return &ConstructorPageBlockUnsupported_13567E8A{}
}

type ConstructorPageBlockVideo_7C8FE7B6 struct {
	FFlags1    uint32
	FAutoplay2 bool
	FLoop3     bool
	FSpoiler4  bool
	FVideoId5  int64
	FCaption6  core.Value
}

func (*ConstructorPageBlockVideo_7C8FE7B6) TLID() uint32      { return 0x7c8fe7b6 }
func (*ConstructorPageBlockVideo_7C8FE7B6) TLName() string    { return "pageBlockVideo" }
func (*ConstructorPageBlockVideo_7C8FE7B6) isBoxedPageBlock() {}
func NewConstructorPageBlockVideo_7C8FE7B6() *ConstructorPageBlockVideo_7C8FE7B6 {
	return &ConstructorPageBlockVideo_7C8FE7B6{}
}

type ConstructorPaymentCharge_EA02C27E struct {
	FId1               core.String
	FProviderChargeId2 core.String
}

func (*ConstructorPaymentCharge_EA02C27E) TLID() uint32          { return 0xea02c27e }
func (*ConstructorPaymentCharge_EA02C27E) TLName() string        { return "paymentCharge" }
func (*ConstructorPaymentCharge_EA02C27E) isBoxedPaymentCharge() {}
func NewConstructorPaymentCharge_EA02C27E() *ConstructorPaymentCharge_EA02C27E {
	return &ConstructorPaymentCharge_EA02C27E{}
}

type ConstructorPaymentRequestedInfo_909C3F94 struct {
	FFlags1           uint32
	FName2            *core.String
	FPhone3           *core.String
	FEmail4           *core.String
	FShippingAddress5 core.Value
}

func (*ConstructorPaymentRequestedInfo_909C3F94) TLID() uint32                 { return 0x909c3f94 }
func (*ConstructorPaymentRequestedInfo_909C3F94) TLName() string               { return "paymentRequestedInfo" }
func (*ConstructorPaymentRequestedInfo_909C3F94) isBoxedPaymentRequestedInfo() {}
func NewConstructorPaymentRequestedInfo_909C3F94() *ConstructorPaymentRequestedInfo_909C3F94 {
	return &ConstructorPaymentRequestedInfo_909C3F94{}
}

type ConstructorPaymentSavedCredentialsCard_CDC27A1F struct {
	FId1    core.String
	FTitle2 core.String
}

func (*ConstructorPaymentSavedCredentialsCard_CDC27A1F) TLID() uint32 { return 0xcdc27a1f }
func (*ConstructorPaymentSavedCredentialsCard_CDC27A1F) TLName() string {
	return "paymentSavedCredentialsCard"
}
func (*ConstructorPaymentSavedCredentialsCard_CDC27A1F) isBoxedPaymentSavedCredentials() {}
func NewConstructorPaymentSavedCredentialsCard_CDC27A1F() *ConstructorPaymentSavedCredentialsCard_CDC27A1F {
	return &ConstructorPaymentSavedCredentialsCard_CDC27A1F{}
}

type ConstructorPhoneCall_30535AF5 struct {
	FFlags1               uint32
	FP2pAllowed2          bool
	FVideo3               bool
	FConferenceSupported4 bool
	FId5                  int64
	FAccessHash6          int64
	FDate7                int32
	FAdminId8             int64
	FParticipantId9       int64
	FGAOrB10              core.Bytes
	FKeyFingerprint11     int64
	FProtocol12           core.Value
	FConnections13        []core.Value
	FStartDate14          int32
	FCustomParameters15   core.Value
}

func (*ConstructorPhoneCall_30535AF5) TLID() uint32      { return 0x30535af5 }
func (*ConstructorPhoneCall_30535AF5) TLName() string    { return "phoneCall" }
func (*ConstructorPhoneCall_30535AF5) isBoxedPhoneCall() {}
func NewConstructorPhoneCall_30535AF5() *ConstructorPhoneCall_30535AF5 {
	return &ConstructorPhoneCall_30535AF5{}
}

type ConstructorPhoneCallAccepted_3660C311 struct {
	FFlags1         uint32
	FVideo2         bool
	FId3            int64
	FAccessHash4    int64
	FDate5          int32
	FAdminId6       int64
	FParticipantId7 int64
	FGB8            core.Bytes
	FProtocol9      core.Value
}

func (*ConstructorPhoneCallAccepted_3660C311) TLID() uint32      { return 0x3660c311 }
func (*ConstructorPhoneCallAccepted_3660C311) TLName() string    { return "phoneCallAccepted" }
func (*ConstructorPhoneCallAccepted_3660C311) isBoxedPhoneCall() {}
func NewConstructorPhoneCallAccepted_3660C311() *ConstructorPhoneCallAccepted_3660C311 {
	return &ConstructorPhoneCallAccepted_3660C311{}
}

type ConstructorPhoneCallDiscardReasonBusy_FAF7E8C9 struct {
}

func (*ConstructorPhoneCallDiscardReasonBusy_FAF7E8C9) TLID() uint32 { return 0xfaf7e8c9 }
func (*ConstructorPhoneCallDiscardReasonBusy_FAF7E8C9) TLName() string {
	return "phoneCallDiscardReasonBusy"
}
func (*ConstructorPhoneCallDiscardReasonBusy_FAF7E8C9) isBoxedPhoneCallDiscardReason() {}
func NewConstructorPhoneCallDiscardReasonBusy_FAF7E8C9() *ConstructorPhoneCallDiscardReasonBusy_FAF7E8C9 {
	return &ConstructorPhoneCallDiscardReasonBusy_FAF7E8C9{}
}

type ConstructorPhoneCallDiscardReasonDisconnect_E095C1A0 struct {
}

func (*ConstructorPhoneCallDiscardReasonDisconnect_E095C1A0) TLID() uint32 { return 0xe095c1a0 }
func (*ConstructorPhoneCallDiscardReasonDisconnect_E095C1A0) TLName() string {
	return "phoneCallDiscardReasonDisconnect"
}
func (*ConstructorPhoneCallDiscardReasonDisconnect_E095C1A0) isBoxedPhoneCallDiscardReason() {}
func NewConstructorPhoneCallDiscardReasonDisconnect_E095C1A0() *ConstructorPhoneCallDiscardReasonDisconnect_E095C1A0 {
	return &ConstructorPhoneCallDiscardReasonDisconnect_E095C1A0{}
}

type ConstructorPhoneCallDiscardReasonHangup_57ADC690 struct {
}

func (*ConstructorPhoneCallDiscardReasonHangup_57ADC690) TLID() uint32 { return 0x57adc690 }
func (*ConstructorPhoneCallDiscardReasonHangup_57ADC690) TLName() string {
	return "phoneCallDiscardReasonHangup"
}
func (*ConstructorPhoneCallDiscardReasonHangup_57ADC690) isBoxedPhoneCallDiscardReason() {}
func NewConstructorPhoneCallDiscardReasonHangup_57ADC690() *ConstructorPhoneCallDiscardReasonHangup_57ADC690 {
	return &ConstructorPhoneCallDiscardReasonHangup_57ADC690{}
}

type ConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7 struct {
	FSlug1 core.String
}

func (*ConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7) TLID() uint32 {
	return 0x9fbbf1f7
}
func (*ConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7) TLName() string {
	return "phoneCallDiscardReasonMigrateConferenceCall"
}
func (*ConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7) isBoxedPhoneCallDiscardReason() {
}
func NewConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7() *ConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7 {
	return &ConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7{}
}

type ConstructorPhoneCallDiscardReasonMissed_85E42301 struct {
}

func (*ConstructorPhoneCallDiscardReasonMissed_85E42301) TLID() uint32 { return 0x85e42301 }
func (*ConstructorPhoneCallDiscardReasonMissed_85E42301) TLName() string {
	return "phoneCallDiscardReasonMissed"
}
func (*ConstructorPhoneCallDiscardReasonMissed_85E42301) isBoxedPhoneCallDiscardReason() {}
func NewConstructorPhoneCallDiscardReasonMissed_85E42301() *ConstructorPhoneCallDiscardReasonMissed_85E42301 {
	return &ConstructorPhoneCallDiscardReasonMissed_85E42301{}
}

type ConstructorPhoneCallDiscarded_50CA4DE1 struct {
	FFlags1      uint32
	FNeedRating2 bool
	FNeedDebug3  bool
	FVideo4      bool
	FId5         int64
	FReason6     core.Value
	FDuration7   *int32
}

func (*ConstructorPhoneCallDiscarded_50CA4DE1) TLID() uint32      { return 0x50ca4de1 }
func (*ConstructorPhoneCallDiscarded_50CA4DE1) TLName() string    { return "phoneCallDiscarded" }
func (*ConstructorPhoneCallDiscarded_50CA4DE1) isBoxedPhoneCall() {}
func NewConstructorPhoneCallDiscarded_50CA4DE1() *ConstructorPhoneCallDiscarded_50CA4DE1 {
	return &ConstructorPhoneCallDiscarded_50CA4DE1{}
}

type ConstructorPhoneCallEmpty_5366C915 struct {
	FId1 int64
}

func (*ConstructorPhoneCallEmpty_5366C915) TLID() uint32      { return 0x5366c915 }
func (*ConstructorPhoneCallEmpty_5366C915) TLName() string    { return "phoneCallEmpty" }
func (*ConstructorPhoneCallEmpty_5366C915) isBoxedPhoneCall() {}
func NewConstructorPhoneCallEmpty_5366C915() *ConstructorPhoneCallEmpty_5366C915 {
	return &ConstructorPhoneCallEmpty_5366C915{}
}

type ConstructorPhoneCallProtocol_FC878FC8 struct {
	FFlags1           uint32
	FUdpP2p2          bool
	FUdpReflector3    bool
	FMinLayer4        int32
	FMaxLayer5        int32
	FLibraryVersions6 []core.String
}

func (*ConstructorPhoneCallProtocol_FC878FC8) TLID() uint32              { return 0xfc878fc8 }
func (*ConstructorPhoneCallProtocol_FC878FC8) TLName() string            { return "phoneCallProtocol" }
func (*ConstructorPhoneCallProtocol_FC878FC8) isBoxedPhoneCallProtocol() {}
func NewConstructorPhoneCallProtocol_FC878FC8() *ConstructorPhoneCallProtocol_FC878FC8 {
	return &ConstructorPhoneCallProtocol_FC878FC8{}
}

type ConstructorPhoneCallRequested_14B0ED0C struct {
	FFlags1         uint32
	FVideo2         bool
	FId3            int64
	FAccessHash4    int64
	FDate5          int32
	FAdminId6       int64
	FParticipantId7 int64
	FGAHash8        core.Bytes
	FProtocol9      core.Value
}

func (*ConstructorPhoneCallRequested_14B0ED0C) TLID() uint32      { return 0x14b0ed0c }
func (*ConstructorPhoneCallRequested_14B0ED0C) TLName() string    { return "phoneCallRequested" }
func (*ConstructorPhoneCallRequested_14B0ED0C) isBoxedPhoneCall() {}
func NewConstructorPhoneCallRequested_14B0ED0C() *ConstructorPhoneCallRequested_14B0ED0C {
	return &ConstructorPhoneCallRequested_14B0ED0C{}
}

type ConstructorPhoneCallWaiting_C5226F17 struct {
	FFlags1         uint32
	FVideo2         bool
	FId3            int64
	FAccessHash4    int64
	FDate5          int32
	FAdminId6       int64
	FParticipantId7 int64
	FProtocol8      core.Value
	FReceiveDate9   *int32
}

func (*ConstructorPhoneCallWaiting_C5226F17) TLID() uint32      { return 0xc5226f17 }
func (*ConstructorPhoneCallWaiting_C5226F17) TLName() string    { return "phoneCallWaiting" }
func (*ConstructorPhoneCallWaiting_C5226F17) isBoxedPhoneCall() {}
func NewConstructorPhoneCallWaiting_C5226F17() *ConstructorPhoneCallWaiting_C5226F17 {
	return &ConstructorPhoneCallWaiting_C5226F17{}
}

type ConstructorPhoneConnection_9CC123C7 struct {
	FFlags1   uint32
	FTcp2     bool
	FId3      int64
	FIp4      core.String
	FIpv65    core.String
	FPort6    int32
	FPeerTag7 core.Bytes
}

func (*ConstructorPhoneConnection_9CC123C7) TLID() uint32            { return 0x9cc123c7 }
func (*ConstructorPhoneConnection_9CC123C7) TLName() string          { return "phoneConnection" }
func (*ConstructorPhoneConnection_9CC123C7) isBoxedPhoneConnection() {}
func NewConstructorPhoneConnection_9CC123C7() *ConstructorPhoneConnection_9CC123C7 {
	return &ConstructorPhoneConnection_9CC123C7{}
}

type ConstructorPhoneConnectionWebrtc_635FE375 struct {
	FFlags1    uint32
	FTurn2     bool
	FStun3     bool
	FId4       int64
	FIp5       core.String
	FIpv66     core.String
	FPort7     int32
	FUsername8 core.String
	FPassword9 core.String
}

func (*ConstructorPhoneConnectionWebrtc_635FE375) TLID() uint32            { return 0x635fe375 }
func (*ConstructorPhoneConnectionWebrtc_635FE375) TLName() string          { return "phoneConnectionWebrtc" }
func (*ConstructorPhoneConnectionWebrtc_635FE375) isBoxedPhoneConnection() {}
func NewConstructorPhoneConnectionWebrtc_635FE375() *ConstructorPhoneConnectionWebrtc_635FE375 {
	return &ConstructorPhoneConnectionWebrtc_635FE375{}
}

type ConstructorPostAddress_1E8CAAEB struct {
	FStreetLine11 core.String
	FStreetLine22 core.String
	FCity3        core.String
	FState4       core.String
	FCountryIso25 core.String
	FPostCode6    core.String
}

func (*ConstructorPostAddress_1E8CAAEB) TLID() uint32        { return 0x1e8caaeb }
func (*ConstructorPostAddress_1E8CAAEB) TLName() string      { return "postAddress" }
func (*ConstructorPostAddress_1E8CAAEB) isBoxedPostAddress() {}
func NewConstructorPostAddress_1E8CAAEB() *ConstructorPostAddress_1E8CAAEB {
	return &ConstructorPostAddress_1E8CAAEB{}
}

type ConstructorShippingOption_B6213CDF struct {
	FId1     core.String
	FTitle2  core.String
	FPrices3 []core.Value
}

func (*ConstructorShippingOption_B6213CDF) TLID() uint32           { return 0xb6213cdf }
func (*ConstructorShippingOption_B6213CDF) TLName() string         { return "shippingOption" }
func (*ConstructorShippingOption_B6213CDF) isBoxedShippingOption() {}
func NewConstructorShippingOption_B6213CDF() *ConstructorShippingOption_B6213CDF {
	return &ConstructorShippingOption_B6213CDF{}
}

type ConstructorStickerSetCovered_6410A5D2 struct {
	FSet1   core.Value
	FCover2 core.Value
}

func (*ConstructorStickerSetCovered_6410A5D2) TLID() uint32              { return 0x6410a5d2 }
func (*ConstructorStickerSetCovered_6410A5D2) TLName() string            { return "stickerSetCovered" }
func (*ConstructorStickerSetCovered_6410A5D2) isBoxedStickerSetCovered() {}
func NewConstructorStickerSetCovered_6410A5D2() *ConstructorStickerSetCovered_6410A5D2 {
	return &ConstructorStickerSetCovered_6410A5D2{}
}

type ConstructorStickerSetFullCovered_40D13C0E struct {
	FSet1       core.Value
	FPacks2     []core.Value
	FKeywords3  []core.Value
	FDocuments4 []core.Value
}

func (*ConstructorStickerSetFullCovered_40D13C0E) TLID() uint32              { return 0x40d13c0e }
func (*ConstructorStickerSetFullCovered_40D13C0E) TLName() string            { return "stickerSetFullCovered" }
func (*ConstructorStickerSetFullCovered_40D13C0E) isBoxedStickerSetCovered() {}
func NewConstructorStickerSetFullCovered_40D13C0E() *ConstructorStickerSetFullCovered_40D13C0E {
	return &ConstructorStickerSetFullCovered_40D13C0E{}
}

type ConstructorStickerSetMultiCovered_3407E51B struct {
	FSet1    core.Value
	FCovers2 []core.Value
}

func (*ConstructorStickerSetMultiCovered_3407E51B) TLID() uint32              { return 0x3407e51b }
func (*ConstructorStickerSetMultiCovered_3407E51B) TLName() string            { return "stickerSetMultiCovered" }
func (*ConstructorStickerSetMultiCovered_3407E51B) isBoxedStickerSetCovered() {}
func NewConstructorStickerSetMultiCovered_3407E51B() *ConstructorStickerSetMultiCovered_3407E51B {
	return &ConstructorStickerSetMultiCovered_3407E51B{}
}

type ConstructorStickerSetNoCovered_77B15D1C struct {
	FSet1 core.Value
}

func (*ConstructorStickerSetNoCovered_77B15D1C) TLID() uint32              { return 0x77b15d1c }
func (*ConstructorStickerSetNoCovered_77B15D1C) TLName() string            { return "stickerSetNoCovered" }
func (*ConstructorStickerSetNoCovered_77B15D1C) isBoxedStickerSetCovered() {}
func NewConstructorStickerSetNoCovered_77B15D1C() *ConstructorStickerSetNoCovered_77B15D1C {
	return &ConstructorStickerSetNoCovered_77B15D1C{}
}

type ConstructorTextAnchor_35553762 struct {
	FText1 core.Value
	FName2 core.String
}

func (*ConstructorTextAnchor_35553762) TLID() uint32     { return 0x35553762 }
func (*ConstructorTextAnchor_35553762) TLName() string   { return "textAnchor" }
func (*ConstructorTextAnchor_35553762) isBoxedRichText() {}
func NewConstructorTextAnchor_35553762() *ConstructorTextAnchor_35553762 {
	return &ConstructorTextAnchor_35553762{}
}

type ConstructorTextAutoEmail_C556A45D struct {
	FText1 core.Value
}

func (*ConstructorTextAutoEmail_C556A45D) TLID() uint32     { return 0xc556a45d }
func (*ConstructorTextAutoEmail_C556A45D) TLName() string   { return "textAutoEmail" }
func (*ConstructorTextAutoEmail_C556A45D) isBoxedRichText() {}
func NewConstructorTextAutoEmail_C556A45D() *ConstructorTextAutoEmail_C556A45D {
	return &ConstructorTextAutoEmail_C556A45D{}
}

type ConstructorTextAutoPhone_24C26789 struct {
	FText1 core.Value
}

func (*ConstructorTextAutoPhone_24C26789) TLID() uint32     { return 0x24c26789 }
func (*ConstructorTextAutoPhone_24C26789) TLName() string   { return "textAutoPhone" }
func (*ConstructorTextAutoPhone_24C26789) isBoxedRichText() {}
func NewConstructorTextAutoPhone_24C26789() *ConstructorTextAutoPhone_24C26789 {
	return &ConstructorTextAutoPhone_24C26789{}
}

type ConstructorTextAutoUrl_AC6A83AA struct {
	FText1 core.Value
}

func (*ConstructorTextAutoUrl_AC6A83AA) TLID() uint32     { return 0xac6a83aa }
func (*ConstructorTextAutoUrl_AC6A83AA) TLName() string   { return "textAutoUrl" }
func (*ConstructorTextAutoUrl_AC6A83AA) isBoxedRichText() {}
func NewConstructorTextAutoUrl_AC6A83AA() *ConstructorTextAutoUrl_AC6A83AA {
	return &ConstructorTextAutoUrl_AC6A83AA{}
}

type ConstructorTextBankCard_B956812D struct {
	FText1 core.Value
}

func (*ConstructorTextBankCard_B956812D) TLID() uint32     { return 0xb956812d }
func (*ConstructorTextBankCard_B956812D) TLName() string   { return "textBankCard" }
func (*ConstructorTextBankCard_B956812D) isBoxedRichText() {}
func NewConstructorTextBankCard_B956812D() *ConstructorTextBankCard_B956812D {
	return &ConstructorTextBankCard_B956812D{}
}

type ConstructorTextBold_6724ABC4 struct {
	FText1 core.Value
}

func (*ConstructorTextBold_6724ABC4) TLID() uint32     { return 0x6724abc4 }
func (*ConstructorTextBold_6724ABC4) TLName() string   { return "textBold" }
func (*ConstructorTextBold_6724ABC4) isBoxedRichText() {}
func NewConstructorTextBold_6724ABC4() *ConstructorTextBold_6724ABC4 {
	return &ConstructorTextBold_6724ABC4{}
}

type ConstructorTextBotCommand_02FF29D3 struct {
	FText1 core.Value
}

func (*ConstructorTextBotCommand_02FF29D3) TLID() uint32     { return 0x02ff29d3 }
func (*ConstructorTextBotCommand_02FF29D3) TLName() string   { return "textBotCommand" }
func (*ConstructorTextBotCommand_02FF29D3) isBoxedRichText() {}
func NewConstructorTextBotCommand_02FF29D3() *ConstructorTextBotCommand_02FF29D3 {
	return &ConstructorTextBotCommand_02FF29D3{}
}

type ConstructorTextButton_AFC79CD6 struct {
	FFlags1 uint32
	FText2  core.Value
	FType3  core.Value
	FStyle4 core.Value
}

func (*ConstructorTextButton_AFC79CD6) TLID() uint32     { return 0xafc79cd6 }
func (*ConstructorTextButton_AFC79CD6) TLName() string   { return "textButton" }
func (*ConstructorTextButton_AFC79CD6) isBoxedRichText() {}
func NewConstructorTextButton_AFC79CD6() *ConstructorTextButton_AFC79CD6 {
	return &ConstructorTextButton_AFC79CD6{}
}

type ConstructorTextCashtag_7B9E1801 struct {
	FText1 core.Value
}

func (*ConstructorTextCashtag_7B9E1801) TLID() uint32     { return 0x7b9e1801 }
func (*ConstructorTextCashtag_7B9E1801) TLName() string   { return "textCashtag" }
func (*ConstructorTextCashtag_7B9E1801) isBoxedRichText() {}
func NewConstructorTextCashtag_7B9E1801() *ConstructorTextCashtag_7B9E1801 {
	return &ConstructorTextCashtag_7B9E1801{}
}

type ConstructorTextConcat_7E6260D7 struct {
	FTexts1 []core.Value
}

func (*ConstructorTextConcat_7E6260D7) TLID() uint32     { return 0x7e6260d7 }
func (*ConstructorTextConcat_7E6260D7) TLName() string   { return "textConcat" }
func (*ConstructorTextConcat_7E6260D7) isBoxedRichText() {}
func NewConstructorTextConcat_7E6260D7() *ConstructorTextConcat_7E6260D7 {
	return &ConstructorTextConcat_7E6260D7{}
}

type ConstructorTextCustomEmoji_A26156C0 struct {
	FDocumentId1 int64
	FAlt2        core.String
}

func (*ConstructorTextCustomEmoji_A26156C0) TLID() uint32     { return 0xa26156c0 }
func (*ConstructorTextCustomEmoji_A26156C0) TLName() string   { return "textCustomEmoji" }
func (*ConstructorTextCustomEmoji_A26156C0) isBoxedRichText() {}
func NewConstructorTextCustomEmoji_A26156C0() *ConstructorTextCustomEmoji_A26156C0 {
	return &ConstructorTextCustomEmoji_A26156C0{}
}

type ConstructorTextDate_A5B45E2B struct {
	FFlags1     uint32
	FRelative2  bool
	FShortTime3 bool
	FLongTime4  bool
	FShortDate5 bool
	FLongDate6  bool
	FDayOfWeek7 bool
	FText8      core.Value
	FDate9      int32
}

func (*ConstructorTextDate_A5B45E2B) TLID() uint32     { return 0xa5b45e2b }
func (*ConstructorTextDate_A5B45E2B) TLName() string   { return "textDate" }
func (*ConstructorTextDate_A5B45E2B) isBoxedRichText() {}
func NewConstructorTextDate_A5B45E2B() *ConstructorTextDate_A5B45E2B {
	return &ConstructorTextDate_A5B45E2B{}
}

type ConstructorTextDiff_9686CB50 struct {
	FText1    core.Value
	FOldText2 core.Value
}

func (*ConstructorTextDiff_9686CB50) TLID() uint32     { return 0x9686cb50 }
func (*ConstructorTextDiff_9686CB50) TLName() string   { return "textDiff" }
func (*ConstructorTextDiff_9686CB50) isBoxedRichText() {}
func NewConstructorTextDiff_9686CB50() *ConstructorTextDiff_9686CB50 {
	return &ConstructorTextDiff_9686CB50{}
}

type ConstructorTextEmail_DE5A0DD6 struct {
	FText1  core.Value
	FEmail2 core.String
}

func (*ConstructorTextEmail_DE5A0DD6) TLID() uint32     { return 0xde5a0dd6 }
func (*ConstructorTextEmail_DE5A0DD6) TLName() string   { return "textEmail" }
func (*ConstructorTextEmail_DE5A0DD6) isBoxedRichText() {}
func NewConstructorTextEmail_DE5A0DD6() *ConstructorTextEmail_DE5A0DD6 {
	return &ConstructorTextEmail_DE5A0DD6{}
}

type ConstructorTextEmpty_DC3D824F struct {
}

func (*ConstructorTextEmpty_DC3D824F) TLID() uint32     { return 0xdc3d824f }
func (*ConstructorTextEmpty_DC3D824F) TLName() string   { return "textEmpty" }
func (*ConstructorTextEmpty_DC3D824F) isBoxedRichText() {}
func NewConstructorTextEmpty_DC3D824F() *ConstructorTextEmpty_DC3D824F {
	return &ConstructorTextEmpty_DC3D824F{}
}

type ConstructorTextFixed_6C3F19B9 struct {
	FText1 core.Value
}

func (*ConstructorTextFixed_6C3F19B9) TLID() uint32     { return 0x6c3f19b9 }
func (*ConstructorTextFixed_6C3F19B9) TLName() string   { return "textFixed" }
func (*ConstructorTextFixed_6C3F19B9) isBoxedRichText() {}
func NewConstructorTextFixed_6C3F19B9() *ConstructorTextFixed_6C3F19B9 {
	return &ConstructorTextFixed_6C3F19B9{}
}

type ConstructorTextHashtag_519524EA struct {
	FText1 core.Value
}

func (*ConstructorTextHashtag_519524EA) TLID() uint32     { return 0x519524ea }
func (*ConstructorTextHashtag_519524EA) TLName() string   { return "textHashtag" }
func (*ConstructorTextHashtag_519524EA) isBoxedRichText() {}
func NewConstructorTextHashtag_519524EA() *ConstructorTextHashtag_519524EA {
	return &ConstructorTextHashtag_519524EA{}
}

type ConstructorTextImage_081CCF4F struct {
	FDocumentId1 int64
	FW2          int32
	FH3          int32
}

func (*ConstructorTextImage_081CCF4F) TLID() uint32     { return 0x081ccf4f }
func (*ConstructorTextImage_081CCF4F) TLName() string   { return "textImage" }
func (*ConstructorTextImage_081CCF4F) isBoxedRichText() {}
func NewConstructorTextImage_081CCF4F() *ConstructorTextImage_081CCF4F {
	return &ConstructorTextImage_081CCF4F{}
}

type ConstructorTextItalic_D912A59C struct {
	FText1 core.Value
}

func (*ConstructorTextItalic_D912A59C) TLID() uint32     { return 0xd912a59c }
func (*ConstructorTextItalic_D912A59C) TLName() string   { return "textItalic" }
func (*ConstructorTextItalic_D912A59C) isBoxedRichText() {}
func NewConstructorTextItalic_D912A59C() *ConstructorTextItalic_D912A59C {
	return &ConstructorTextItalic_D912A59C{}
}

type ConstructorTextMarked_034B8621 struct {
	FText1 core.Value
}

func (*ConstructorTextMarked_034B8621) TLID() uint32     { return 0x034b8621 }
func (*ConstructorTextMarked_034B8621) TLName() string   { return "textMarked" }
func (*ConstructorTextMarked_034B8621) isBoxedRichText() {}
func NewConstructorTextMarked_034B8621() *ConstructorTextMarked_034B8621 {
	return &ConstructorTextMarked_034B8621{}
}

type ConstructorTextMath_9D2EAC97 struct {
	FSource1 core.String
}

func (*ConstructorTextMath_9D2EAC97) TLID() uint32     { return 0x9d2eac97 }
func (*ConstructorTextMath_9D2EAC97) TLName() string   { return "textMath" }
func (*ConstructorTextMath_9D2EAC97) isBoxedRichText() {}
func NewConstructorTextMath_9D2EAC97() *ConstructorTextMath_9D2EAC97 {
	return &ConstructorTextMath_9D2EAC97{}
}

type ConstructorTextMention_CD24CF44 struct {
	FText1 core.Value
}

func (*ConstructorTextMention_CD24CF44) TLID() uint32     { return 0xcd24cf44 }
func (*ConstructorTextMention_CD24CF44) TLName() string   { return "textMention" }
func (*ConstructorTextMention_CD24CF44) isBoxedRichText() {}
func NewConstructorTextMention_CD24CF44() *ConstructorTextMention_CD24CF44 {
	return &ConstructorTextMention_CD24CF44{}
}

type ConstructorTextMentionName_01A9FBFC struct {
	FText1   core.Value
	FUserId2 int64
}

func (*ConstructorTextMentionName_01A9FBFC) TLID() uint32     { return 0x01a9fbfc }
func (*ConstructorTextMentionName_01A9FBFC) TLName() string   { return "textMentionName" }
func (*ConstructorTextMentionName_01A9FBFC) isBoxedRichText() {}
func NewConstructorTextMentionName_01A9FBFC() *ConstructorTextMentionName_01A9FBFC {
	return &ConstructorTextMentionName_01A9FBFC{}
}

type ConstructorTextPhone_1CCB966A struct {
	FText1  core.Value
	FPhone2 core.String
}

func (*ConstructorTextPhone_1CCB966A) TLID() uint32     { return 0x1ccb966a }
func (*ConstructorTextPhone_1CCB966A) TLName() string   { return "textPhone" }
func (*ConstructorTextPhone_1CCB966A) isBoxedRichText() {}
func NewConstructorTextPhone_1CCB966A() *ConstructorTextPhone_1CCB966A {
	return &ConstructorTextPhone_1CCB966A{}
}

type ConstructorTextPlain_744694E0 struct {
	FText1 core.String
}

func (*ConstructorTextPlain_744694E0) TLID() uint32     { return 0x744694e0 }
func (*ConstructorTextPlain_744694E0) TLName() string   { return "textPlain" }
func (*ConstructorTextPlain_744694E0) isBoxedRichText() {}
func NewConstructorTextPlain_744694E0() *ConstructorTextPlain_744694E0 {
	return &ConstructorTextPlain_744694E0{}
}

type ConstructorTextSpoiler_4C2A5D62 struct {
	FText1 core.Value
}

func (*ConstructorTextSpoiler_4C2A5D62) TLID() uint32     { return 0x4c2a5d62 }
func (*ConstructorTextSpoiler_4C2A5D62) TLName() string   { return "textSpoiler" }
func (*ConstructorTextSpoiler_4C2A5D62) isBoxedRichText() {}
func NewConstructorTextSpoiler_4C2A5D62() *ConstructorTextSpoiler_4C2A5D62 {
	return &ConstructorTextSpoiler_4C2A5D62{}
}

type ConstructorTextStrike_9BF8BB95 struct {
	FText1 core.Value
}

func (*ConstructorTextStrike_9BF8BB95) TLID() uint32     { return 0x9bf8bb95 }
func (*ConstructorTextStrike_9BF8BB95) TLName() string   { return "textStrike" }
func (*ConstructorTextStrike_9BF8BB95) isBoxedRichText() {}
func NewConstructorTextStrike_9BF8BB95() *ConstructorTextStrike_9BF8BB95 {
	return &ConstructorTextStrike_9BF8BB95{}
}

type ConstructorTextSubscript_ED6A8504 struct {
	FText1 core.Value
}

func (*ConstructorTextSubscript_ED6A8504) TLID() uint32     { return 0xed6a8504 }
func (*ConstructorTextSubscript_ED6A8504) TLName() string   { return "textSubscript" }
func (*ConstructorTextSubscript_ED6A8504) isBoxedRichText() {}
func NewConstructorTextSubscript_ED6A8504() *ConstructorTextSubscript_ED6A8504 {
	return &ConstructorTextSubscript_ED6A8504{}
}

type ConstructorTextSuperscript_C7FB5E01 struct {
	FText1 core.Value
}

func (*ConstructorTextSuperscript_C7FB5E01) TLID() uint32     { return 0xc7fb5e01 }
func (*ConstructorTextSuperscript_C7FB5E01) TLName() string   { return "textSuperscript" }
func (*ConstructorTextSuperscript_C7FB5E01) isBoxedRichText() {}
func NewConstructorTextSuperscript_C7FB5E01() *ConstructorTextSuperscript_C7FB5E01 {
	return &ConstructorTextSuperscript_C7FB5E01{}
}

type ConstructorTextTonAddress_3CD2A36A struct {
	FText1 core.Value
}

func (*ConstructorTextTonAddress_3CD2A36A) TLID() uint32     { return 0x3cd2a36a }
func (*ConstructorTextTonAddress_3CD2A36A) TLName() string   { return "textTonAddress" }
func (*ConstructorTextTonAddress_3CD2A36A) isBoxedRichText() {}
func NewConstructorTextTonAddress_3CD2A36A() *ConstructorTextTonAddress_3CD2A36A {
	return &ConstructorTextTonAddress_3CD2A36A{}
}

type ConstructorTextUnderline_C12622C4 struct {
	FText1 core.Value
}

func (*ConstructorTextUnderline_C12622C4) TLID() uint32     { return 0xc12622c4 }
func (*ConstructorTextUnderline_C12622C4) TLName() string   { return "textUnderline" }
func (*ConstructorTextUnderline_C12622C4) isBoxedRichText() {}
func NewConstructorTextUnderline_C12622C4() *ConstructorTextUnderline_C12622C4 {
	return &ConstructorTextUnderline_C12622C4{}
}

type ConstructorTextUrl_3C2884C1 struct {
	FText1      core.Value
	FUrl2       core.String
	FWebpageId3 int64
}

func (*ConstructorTextUrl_3C2884C1) TLID() uint32     { return 0x3c2884c1 }
func (*ConstructorTextUrl_3C2884C1) TLName() string   { return "textUrl" }
func (*ConstructorTextUrl_3C2884C1) isBoxedRichText() {}
func NewConstructorTextUrl_3C2884C1() *ConstructorTextUrl_3C2884C1 {
	return &ConstructorTextUrl_3C2884C1{}
}

type ConstructorTopPeer_EDCDC05B struct {
	FPeer1   core.Value
	FRating2 float64
}

func (*ConstructorTopPeer_EDCDC05B) TLID() uint32    { return 0xedcdc05b }
func (*ConstructorTopPeer_EDCDC05B) TLName() string  { return "topPeer" }
func (*ConstructorTopPeer_EDCDC05B) isBoxedTopPeer() {}
func NewConstructorTopPeer_EDCDC05B() *ConstructorTopPeer_EDCDC05B {
	return &ConstructorTopPeer_EDCDC05B{}
}

type ConstructorTopPeerCategoryBotsApp_FD9E7BEC struct {
}

func (*ConstructorTopPeerCategoryBotsApp_FD9E7BEC) TLID() uint32            { return 0xfd9e7bec }
func (*ConstructorTopPeerCategoryBotsApp_FD9E7BEC) TLName() string          { return "topPeerCategoryBotsApp" }
func (*ConstructorTopPeerCategoryBotsApp_FD9E7BEC) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryBotsApp_FD9E7BEC() *ConstructorTopPeerCategoryBotsApp_FD9E7BEC {
	return &ConstructorTopPeerCategoryBotsApp_FD9E7BEC{}
}

type ConstructorTopPeerCategoryBotsGuestChat_6C24F3DD struct {
}

func (*ConstructorTopPeerCategoryBotsGuestChat_6C24F3DD) TLID() uint32 { return 0x6c24f3dd }
func (*ConstructorTopPeerCategoryBotsGuestChat_6C24F3DD) TLName() string {
	return "topPeerCategoryBotsGuestChat"
}
func (*ConstructorTopPeerCategoryBotsGuestChat_6C24F3DD) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryBotsGuestChat_6C24F3DD() *ConstructorTopPeerCategoryBotsGuestChat_6C24F3DD {
	return &ConstructorTopPeerCategoryBotsGuestChat_6C24F3DD{}
}

type ConstructorTopPeerCategoryBotsInline_148677E2 struct {
}

func (*ConstructorTopPeerCategoryBotsInline_148677E2) TLID() uint32 { return 0x148677e2 }
func (*ConstructorTopPeerCategoryBotsInline_148677E2) TLName() string {
	return "topPeerCategoryBotsInline"
}
func (*ConstructorTopPeerCategoryBotsInline_148677E2) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryBotsInline_148677E2() *ConstructorTopPeerCategoryBotsInline_148677E2 {
	return &ConstructorTopPeerCategoryBotsInline_148677E2{}
}

type ConstructorTopPeerCategoryBotsPM_AB661B5B struct {
}

func (*ConstructorTopPeerCategoryBotsPM_AB661B5B) TLID() uint32            { return 0xab661b5b }
func (*ConstructorTopPeerCategoryBotsPM_AB661B5B) TLName() string          { return "topPeerCategoryBotsPM" }
func (*ConstructorTopPeerCategoryBotsPM_AB661B5B) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryBotsPM_AB661B5B() *ConstructorTopPeerCategoryBotsPM_AB661B5B {
	return &ConstructorTopPeerCategoryBotsPM_AB661B5B{}
}

type ConstructorTopPeerCategoryChannels_161D9628 struct {
}

func (*ConstructorTopPeerCategoryChannels_161D9628) TLID() uint32            { return 0x161d9628 }
func (*ConstructorTopPeerCategoryChannels_161D9628) TLName() string          { return "topPeerCategoryChannels" }
func (*ConstructorTopPeerCategoryChannels_161D9628) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryChannels_161D9628() *ConstructorTopPeerCategoryChannels_161D9628 {
	return &ConstructorTopPeerCategoryChannels_161D9628{}
}

type ConstructorTopPeerCategoryCorrespondents_0637B7ED struct {
}

func (*ConstructorTopPeerCategoryCorrespondents_0637B7ED) TLID() uint32 { return 0x0637b7ed }
func (*ConstructorTopPeerCategoryCorrespondents_0637B7ED) TLName() string {
	return "topPeerCategoryCorrespondents"
}
func (*ConstructorTopPeerCategoryCorrespondents_0637B7ED) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryCorrespondents_0637B7ED() *ConstructorTopPeerCategoryCorrespondents_0637B7ED {
	return &ConstructorTopPeerCategoryCorrespondents_0637B7ED{}
}

type ConstructorTopPeerCategoryForwardChats_FBEEC0F0 struct {
}

func (*ConstructorTopPeerCategoryForwardChats_FBEEC0F0) TLID() uint32 { return 0xfbeec0f0 }
func (*ConstructorTopPeerCategoryForwardChats_FBEEC0F0) TLName() string {
	return "topPeerCategoryForwardChats"
}
func (*ConstructorTopPeerCategoryForwardChats_FBEEC0F0) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryForwardChats_FBEEC0F0() *ConstructorTopPeerCategoryForwardChats_FBEEC0F0 {
	return &ConstructorTopPeerCategoryForwardChats_FBEEC0F0{}
}

type ConstructorTopPeerCategoryForwardUsers_A8406CA9 struct {
}

func (*ConstructorTopPeerCategoryForwardUsers_A8406CA9) TLID() uint32 { return 0xa8406ca9 }
func (*ConstructorTopPeerCategoryForwardUsers_A8406CA9) TLName() string {
	return "topPeerCategoryForwardUsers"
}
func (*ConstructorTopPeerCategoryForwardUsers_A8406CA9) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryForwardUsers_A8406CA9() *ConstructorTopPeerCategoryForwardUsers_A8406CA9 {
	return &ConstructorTopPeerCategoryForwardUsers_A8406CA9{}
}

type ConstructorTopPeerCategoryGroups_BD17A14A struct {
}

func (*ConstructorTopPeerCategoryGroups_BD17A14A) TLID() uint32            { return 0xbd17a14a }
func (*ConstructorTopPeerCategoryGroups_BD17A14A) TLName() string          { return "topPeerCategoryGroups" }
func (*ConstructorTopPeerCategoryGroups_BD17A14A) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryGroups_BD17A14A() *ConstructorTopPeerCategoryGroups_BD17A14A {
	return &ConstructorTopPeerCategoryGroups_BD17A14A{}
}

type ConstructorTopPeerCategoryPeers_FB834291 struct {
	FCategory1 core.Value
	FCount2    int32
	FPeers3    []core.Value
}

func (*ConstructorTopPeerCategoryPeers_FB834291) TLID() uint32                 { return 0xfb834291 }
func (*ConstructorTopPeerCategoryPeers_FB834291) TLName() string               { return "topPeerCategoryPeers" }
func (*ConstructorTopPeerCategoryPeers_FB834291) isBoxedTopPeerCategoryPeers() {}
func NewConstructorTopPeerCategoryPeers_FB834291() *ConstructorTopPeerCategoryPeers_FB834291 {
	return &ConstructorTopPeerCategoryPeers_FB834291{}
}

type ConstructorTopPeerCategoryPhoneCalls_1E76A78C struct {
}

func (*ConstructorTopPeerCategoryPhoneCalls_1E76A78C) TLID() uint32 { return 0x1e76a78c }
func (*ConstructorTopPeerCategoryPhoneCalls_1E76A78C) TLName() string {
	return "topPeerCategoryPhoneCalls"
}
func (*ConstructorTopPeerCategoryPhoneCalls_1E76A78C) isBoxedTopPeerCategory() {}
func NewConstructorTopPeerCategoryPhoneCalls_1E76A78C() *ConstructorTopPeerCategoryPhoneCalls_1E76A78C {
	return &ConstructorTopPeerCategoryPhoneCalls_1E76A78C{}
}

type ConstructorWebDocument_1C570ED1 struct {
	FUrl1        core.String
	FAccessHash2 int64
	FSize3       int32
	FMimeType4   core.String
	FAttributes5 []core.Value
}

func (*ConstructorWebDocument_1C570ED1) TLID() uint32        { return 0x1c570ed1 }
func (*ConstructorWebDocument_1C570ED1) TLName() string      { return "webDocument" }
func (*ConstructorWebDocument_1C570ED1) isBoxedWebDocument() {}
func NewConstructorWebDocument_1C570ED1() *ConstructorWebDocument_1C570ED1 {
	return &ConstructorWebDocument_1C570ED1{}
}

type ConstructorWebDocumentNoProxy_F9C8BCC6 struct {
	FUrl1        core.String
	FSize2       int32
	FMimeType3   core.String
	FAttributes4 []core.Value
}

func (*ConstructorWebDocumentNoProxy_F9C8BCC6) TLID() uint32        { return 0xf9c8bcc6 }
func (*ConstructorWebDocumentNoProxy_F9C8BCC6) TLName() string      { return "webDocumentNoProxy" }
func (*ConstructorWebDocumentNoProxy_F9C8BCC6) isBoxedWebDocument() {}
func NewConstructorWebDocumentNoProxy_F9C8BCC6() *ConstructorWebDocumentNoProxy_F9C8BCC6 {
	return &ConstructorWebDocumentNoProxy_F9C8BCC6{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "botInlineMediaResult", Constructor: 0x17db940b, Result: "BotInlineResult", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "string", Flag: -1, Index: 1}, {Name: "type", Type: "string", Flag: -1, Index: 2}, {Name: "photo", Type: "flags.0?Photo", Flag: 0, Index: 3}, {Name: "document", Type: "flags.1?Document", Flag: 1, Index: 4}, {Name: "title", Type: "flags.2?string", Flag: 2, Index: 5}, {Name: "description", Type: "flags.3?string", Flag: 3, Index: 6}, {Name: "send_message", Type: "BotInlineMessage", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorBotInlineMediaResult_17DB940B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineResult", Constructor: 0x11965f3a, Result: "BotInlineResult", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "string", Flag: -1, Index: 1}, {Name: "type", Type: "string", Flag: -1, Index: 2}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "description", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "url", Type: "flags.3?string", Flag: 3, Index: 5}, {Name: "thumb", Type: "flags.4?WebDocument", Flag: 4, Index: 6}, {Name: "content", Type: "flags.5?WebDocument", Flag: 5, Index: 7}, {Name: "send_message", Type: "BotInlineMessage", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorBotInlineResult_11965F3A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "cdnConfig", Constructor: 0x5725e40a, Result: "CdnConfig", Function: false, Fields: []core.Field{{Name: "public_keys", Type: "Vector<CdnPublicKey>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorCdnConfig_5725E40A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "cdnPublicKey", Constructor: 0xc982eaba, Result: "CdnPublicKey", Function: false, Fields: []core.Field{{Name: "dc_id", Type: "int", Flag: -1, Index: 0}, {Name: "public_key", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorCdnPublicKey_C982EABA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeAbout", Constructor: 0x55188a2e, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "string", Flag: -1, Index: 0}, {Name: "new_value", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeAbout_55188A2E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangePhoto", Constructor: 0x434bd2af, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_photo", Type: "Photo", Flag: -1, Index: 0}, {Name: "new_photo", Type: "Photo", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangePhoto_434BD2AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeTitle", Constructor: 0xe6dfb825, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "string", Flag: -1, Index: 0}, {Name: "new_value", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeTitle_E6DFB825{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionChangeUsername", Constructor: 0x6a4afc38, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "string", Flag: -1, Index: 0}, {Name: "new_value", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionChangeUsername_6A4AFC38{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionDeleteMessage", Constructor: 0x42e047bb, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionDeleteMessage_42E047BB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionEditMessage", Constructor: 0x709b2405, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_message", Type: "Message", Flag: -1, Index: 0}, {Name: "new_message", Type: "Message", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionEditMessage_709B2405{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantInvite", Constructor: 0xe31c34d8, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "participant", Type: "ChannelParticipant", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantInvite_E31C34D8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantJoin", Constructor: 0x183040d3, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantJoin_183040D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantLeave", Constructor: 0xf89777f2, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantLeave_F89777F2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantToggleAdmin", Constructor: 0xd5676710, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_participant", Type: "ChannelParticipant", Flag: -1, Index: 0}, {Name: "new_participant", Type: "ChannelParticipant", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantToggleAdmin_D5676710{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionParticipantToggleBan", Constructor: 0xe6d83d7e, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "prev_participant", Type: "ChannelParticipant", Flag: -1, Index: 0}, {Name: "new_participant", Type: "ChannelParticipant", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionParticipantToggleBan_E6D83D7E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleInvites", Constructor: 0x1b7907ae, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleInvites_1B7907AE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionToggleSignatures", Constructor: 0x26ae0971, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "new_value", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionToggleSignatures_26AE0971{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelAdminLogEventActionUpdatePinned", Constructor: 0xe9e82c18, Result: "ChannelAdminLogEventAction", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelAdminLogEventActionUpdatePinned_E9E82C18{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dataJSON", Constructor: 0x7d748d04, Result: "DataJSON", Function: false, Fields: []core.Field{{Name: "data", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorDataJSON_7D748D04{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "draftMessage", Constructor: 0x60fe3294, Result: "DraftMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_webpage", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "invert_media", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "reply_to", Type: "flags.4?InputReplyTo", Flag: 4, Index: 3}, {Name: "message", Type: "string", Flag: -1, Index: 4}, {Name: "entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 5}, {Name: "media", Type: "flags.5?InputMedia", Flag: 5, Index: 6}, {Name: "date", Type: "int", Flag: -1, Index: 7}, {Name: "effect", Type: "flags.7?long", Flag: 7, Index: 8}, {Name: "suggested_post", Type: "flags.8?SuggestedPost", Flag: 8, Index: 9}, {Name: "rich_message", Type: "flags.9?RichMessage", Flag: 9, Index: 10}}}, func() core.Value { return &ConstructorDraftMessage_60FE3294{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "draftMessageEmpty", Constructor: 0x1b0c841a, Result: "DraftMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "date", Type: "flags.0?int", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorDraftMessageEmpty_1B0C841A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "exportedMessageLink", Constructor: 0x5dab1af4, Result: "ExportedMessageLink", Function: false, Fields: []core.Field{{Name: "link", Type: "string", Flag: -1, Index: 0}, {Name: "html", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorExportedMessageLink_5DAB1AF4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "game", Constructor: 0xbdf9653b, Result: "Game", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "long", Flag: -1, Index: 1}, {Name: "access_hash", Type: "long", Flag: -1, Index: 2}, {Name: "short_name", Type: "string", Flag: -1, Index: 3}, {Name: "title", Type: "string", Flag: -1, Index: 4}, {Name: "description", Type: "string", Flag: -1, Index: 5}, {Name: "photo", Type: "Photo", Flag: -1, Index: 6}, {Name: "document", Type: "flags.0?Document", Flag: 0, Index: 7}}}, func() core.Value { return &ConstructorGame_BDF9653B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "highScore", Constructor: 0x73a379eb, Result: "HighScore", Function: false, Fields: []core.Field{{Name: "pos", Type: "int", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "score", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorHighScore_73A379EB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inlineBotSwitchPM", Constructor: 0x3c20629f, Result: "InlineBotSwitchPM", Function: false, Fields: []core.Field{{Name: "text", Type: "string", Flag: -1, Index: 0}, {Name: "start_param", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInlineBotSwitchPM_3C20629F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageID", Constructor: 0x890c3d89, Result: "InputBotInlineMessageID", Function: false, Fields: []core.Field{{Name: "dc_id", Type: "int", Flag: -1, Index: 0}, {Name: "id", Type: "long", Flag: -1, Index: 1}, {Name: "access_hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputBotInlineMessageID_890C3D89{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageID64", Constructor: 0xb6d915d7, Result: "InputBotInlineMessageID", Function: false, Fields: []core.Field{{Name: "dc_id", Type: "int", Flag: -1, Index: 0}, {Name: "owner_id", Type: "long", Flag: -1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "access_hash", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputBotInlineMessageID64_B6D915D7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputGameID", Constructor: 0x032c3e77, Result: "InputGame", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputGameID_032C3E77{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputGameShortName", Constructor: 0xc331e80a, Result: "InputGame", Function: false, Fields: []core.Field{{Name: "bot_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "short_name", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputGameShortName_C331E80A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPageBlockMap", Constructor: 0x574b617f, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "geo", Type: "InputGeoPoint", Flag: -1, Index: 0}, {Name: "zoom", Type: "int", Flag: -1, Index: 1}, {Name: "w", Type: "int", Flag: -1, Index: 2}, {Name: "h", Type: "int", Flag: -1, Index: 3}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorInputPageBlockMap_574B617F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPaymentCredentials", Constructor: 0x3417d728, Result: "InputPaymentCredentials", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "save", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "data", Type: "DataJSON", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputPaymentCredentials_3417D728{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPaymentCredentialsApplePay", Constructor: 0x0aa1c39f, Result: "InputPaymentCredentials", Function: false, Fields: []core.Field{{Name: "payment_data", Type: "DataJSON", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPaymentCredentialsApplePay_0AA1C39F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPaymentCredentialsGooglePay", Constructor: 0x8ac32801, Result: "InputPaymentCredentials", Function: false, Fields: []core.Field{{Name: "payment_token", Type: "DataJSON", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPaymentCredentialsGooglePay_8AC32801{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPaymentCredentialsSaved", Constructor: 0xc10eb2cf, Result: "InputPaymentCredentials", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "tmp_password", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputPaymentCredentialsSaved_C10EB2CF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPhoneCall", Constructor: 0x1e36fded, Result: "InputPhoneCall", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputPhoneCall_1E36FDED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetItem", Constructor: 0x32da9e9c, Result: "InputStickerSetItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "document", Type: "InputDocument", Flag: -1, Index: 1}, {Name: "emoji", Type: "string", Flag: -1, Index: 2}, {Name: "mask_coords", Type: "flags.0?MaskCoords", Flag: 0, Index: 3}, {Name: "keywords", Type: "flags.1?string", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorInputStickerSetItem_32DA9E9C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickeredMediaDocument", Constructor: 0x0438865b, Result: "InputStickeredMedia", Function: false, Fields: []core.Field{{Name: "id", Type: "InputDocument", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputStickeredMediaDocument_0438865B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickeredMediaPhoto", Constructor: 0x4a992157, Result: "InputStickeredMedia", Function: false, Fields: []core.Field{{Name: "id", Type: "InputPhoto", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputStickeredMediaPhoto_4A992157{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputWebDocument", Constructor: 0x9bed434d, Result: "InputWebDocument", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "size", Type: "int", Flag: -1, Index: 1}, {Name: "mime_type", Type: "string", Flag: -1, Index: 2}, {Name: "attributes", Type: "Vector<DocumentAttribute>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputWebDocument_9BED434D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputWebFileAudioAlbumThumbLocation", Constructor: 0xf46fe924, Result: "InputWebFileLocation", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "small", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "document", Type: "flags.0?InputDocument", Flag: 0, Index: 2}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "performer", Type: "flags.1?string", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorInputWebFileAudioAlbumThumbLocation_F46FE924{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputWebFileGeoPointLocation", Constructor: 0x9f2221c9, Result: "InputWebFileLocation", Function: false, Fields: []core.Field{{Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "w", Type: "int", Flag: -1, Index: 2}, {Name: "h", Type: "int", Flag: -1, Index: 3}, {Name: "zoom", Type: "int", Flag: -1, Index: 4}, {Name: "scale", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorInputWebFileGeoPointLocation_9F2221C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputWebFileLocation", Constructor: 0xc239d686, Result: "InputWebFileLocation", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputWebFileLocation_C239D686{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "invoice", Constructor: 0x049ee584, Result: "Invoice", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "test", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "name_requested", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "phone_requested", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "email_requested", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "shipping_address_requested", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "flexible", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "phone_to_provider", Type: "flags.6?true", Flag: 6, Index: 7}, {Name: "email_to_provider", Type: "flags.7?true", Flag: 7, Index: 8}, {Name: "recurring", Type: "flags.9?true", Flag: 9, Index: 9}, {Name: "currency", Type: "string", Flag: -1, Index: 10}, {Name: "prices", Type: "Vector<LabeledPrice>", Flag: -1, Index: 11}, {Name: "max_tip_amount", Type: "flags.8?long", Flag: 8, Index: 12}, {Name: "suggested_tip_amounts", Type: "flags.8?Vector<long>", Flag: 8, Index: 13}, {Name: "terms_url", Type: "flags.10?string", Flag: 10, Index: 14}, {Name: "subscription_period", Type: "flags.11?int", Flag: 11, Index: 15}}}, func() core.Value { return &ConstructorInvoice_049EE584{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "labeledPrice", Constructor: 0xcb296bf8, Result: "LabeledPrice", Function: false, Fields: []core.Field{{Name: "label", Type: "string", Flag: -1, Index: 0}, {Name: "amount", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorLabeledPrice_CB296BF8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langPackDifference", Constructor: 0xf385c1f6, Result: "LangPackDifference", Function: false, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}, {Name: "from_version", Type: "int", Flag: -1, Index: 1}, {Name: "version", Type: "int", Flag: -1, Index: 2}, {Name: "strings", Type: "Vector<LangPackString>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorLangPackDifference_F385C1F6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langPackLanguage", Constructor: 0xeeca5ce3, Result: "LangPackLanguage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "official", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "rtl", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "beta", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "name", Type: "string", Flag: -1, Index: 4}, {Name: "native_name", Type: "string", Flag: -1, Index: 5}, {Name: "lang_code", Type: "string", Flag: -1, Index: 6}, {Name: "base_lang_code", Type: "flags.1?string", Flag: 1, Index: 7}, {Name: "plural_code", Type: "string", Flag: -1, Index: 8}, {Name: "strings_count", Type: "int", Flag: -1, Index: 9}, {Name: "translated_count", Type: "int", Flag: -1, Index: 10}, {Name: "translations_url", Type: "string", Flag: -1, Index: 11}}}, func() core.Value { return &ConstructorLangPackLanguage_EECA5CE3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langPackString", Constructor: 0xcad181f6, Result: "LangPackString", Function: false, Fields: []core.Field{{Name: "key", Type: "string", Flag: -1, Index: 0}, {Name: "value", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorLangPackString_CAD181F6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langPackStringDeleted", Constructor: 0x2979eeb2, Result: "LangPackString", Function: false, Fields: []core.Field{{Name: "key", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorLangPackStringDeleted_2979EEB2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langPackStringPluralized", Constructor: 0x6c47ac9f, Result: "LangPackString", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "key", Type: "string", Flag: -1, Index: 1}, {Name: "zero_value", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "one_value", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "two_value", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "few_value", Type: "flags.3?string", Flag: 3, Index: 5}, {Name: "many_value", Type: "flags.4?string", Flag: 4, Index: 6}, {Name: "other_value", Type: "string", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorLangPackStringPluralized_6C47AC9F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "maskCoords", Constructor: 0xaed6dbb2, Result: "MaskCoords", Function: false, Fields: []core.Field{{Name: "n", Type: "int", Flag: -1, Index: 0}, {Name: "x", Type: "double", Flag: -1, Index: 1}, {Name: "y", Type: "double", Flag: -1, Index: 2}, {Name: "zoom", Type: "double", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMaskCoords_AED6DBB2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageFwdHeader", Constructor: 0x4e4df4bb, Result: "MessageFwdHeader", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "imported", Type: "flags.7?true", Flag: 7, Index: 1}, {Name: "saved_out", Type: "flags.11?true", Flag: 11, Index: 2}, {Name: "from_id", Type: "flags.0?Peer", Flag: 0, Index: 3}, {Name: "from_name", Type: "flags.5?string", Flag: 5, Index: 4}, {Name: "date", Type: "int", Flag: -1, Index: 5}, {Name: "channel_post", Type: "flags.2?int", Flag: 2, Index: 6}, {Name: "post_author", Type: "flags.3?string", Flag: 3, Index: 7}, {Name: "saved_from_peer", Type: "flags.4?Peer", Flag: 4, Index: 8}, {Name: "saved_from_msg_id", Type: "flags.4?int", Flag: 4, Index: 9}, {Name: "saved_from_id", Type: "flags.8?Peer", Flag: 8, Index: 10}, {Name: "saved_from_name", Type: "flags.9?string", Flag: 9, Index: 11}, {Name: "saved_date", Type: "flags.10?int", Flag: 10, Index: 12}, {Name: "psa_type", Type: "flags.6?string", Flag: 6, Index: 13}}}, func() core.Value { return &ConstructorMessageFwdHeader_4E4DF4BB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockAnchor", Constructor: 0xce0d37b0, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "name", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockAnchor_CE0D37B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockAudio", Constructor: 0x804361ea, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "audio_id", Type: "long", Flag: -1, Index: 0}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockAudio_804361EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockAuthorDate", Constructor: 0xbaafe5e0, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "author", Type: "RichText", Flag: -1, Index: 0}, {Name: "published_date", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockAuthorDate_BAAFE5E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockBlockquote", Constructor: 0x66d1670b, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "collapsed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "text", Type: "RichText", Flag: -1, Index: 2}, {Name: "caption", Type: "RichText", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPageBlockBlockquote_66D1670B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockBlockquoteBlocks", Constructor: 0x0e6e47c4, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "blocks", Type: "Vector<PageBlock>", Flag: -1, Index: 0}, {Name: "caption", Type: "RichText", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockBlockquoteBlocks_0E6E47C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockButtonRow", Constructor: 0x6d640318, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "align_left", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "align_center", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "align_right", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "buttons", Type: "Vector<PageButton>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorPageBlockButtonRow_6D640318{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockChannel", Constructor: 0xef1751b5, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "channel", Type: "Chat", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockChannel_EF1751B5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockCollage", Constructor: 0x65a0fa4d, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "items", Type: "Vector<PageBlock>", Flag: -1, Index: 0}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockCollage_65A0FA4D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockCover", Constructor: 0x39f23300, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "cover", Type: "PageBlock", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockCover_39F23300{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockDetails", Constructor: 0x76768bed, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "open", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "blocks", Type: "Vector<PageBlock>", Flag: -1, Index: 2}, {Name: "title", Type: "RichText", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPageBlockDetails_76768BED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockDivider", Constructor: 0xdb20b188, Result: "PageBlock", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPageBlockDivider_DB20B188{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockDocument", Constructor: 0x38fa3ba3, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "document_id", Type: "long", Flag: -1, Index: 0}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockDocument_38FA3BA3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockEmbed", Constructor: 0xa8718dc5, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "full_width", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "allow_scrolling", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "url", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "html", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "poster_photo_id", Type: "flags.4?long", Flag: 4, Index: 5}, {Name: "w", Type: "flags.5?int", Flag: 5, Index: 6}, {Name: "h", Type: "flags.5?int", Flag: 5, Index: 7}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorPageBlockEmbed_A8718DC5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockEmbedPost", Constructor: 0xf259a80b, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "webpage_id", Type: "long", Flag: -1, Index: 1}, {Name: "author_photo_id", Type: "long", Flag: -1, Index: 2}, {Name: "author", Type: "string", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "blocks", Type: "Vector<PageBlock>", Flag: -1, Index: 5}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorPageBlockEmbedPost_F259A80B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockFooter", Constructor: 0x48870999, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockFooter_48870999{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockHeader", Constructor: 0xbfd064ec, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockHeader_BFD064EC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockHeading1", Constructor: 0xbaff072f, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockHeading1_BAFF072F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockHeading2", Constructor: 0x096b2aec, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockHeading2_096B2AEC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockHeading3", Constructor: 0x67e731ad, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockHeading3_67E731AD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockHeading4", Constructor: 0xb532772b, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockHeading4_B532772B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockHeading5", Constructor: 0xdbbe6c6a, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockHeading5_DBBE6C6A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockHeading6", Constructor: 0x682a41a9, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockHeading6_682A41A9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockKicker", Constructor: 0x1e148390, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockKicker_1E148390{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockList", Constructor: 0xe4e88011, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "items", Type: "Vector<PageListItem>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockList_E4E88011{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockMap", Constructor: 0xa44f3ef6, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "geo", Type: "GeoPoint", Flag: -1, Index: 0}, {Name: "zoom", Type: "int", Flag: -1, Index: 1}, {Name: "w", Type: "int", Flag: -1, Index: 2}, {Name: "h", Type: "int", Flag: -1, Index: 3}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorPageBlockMap_A44F3EF6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockMath", Constructor: 0x59080c20, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "source", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockMath_59080C20{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockOrderedList", Constructor: 0x1fd6f6c1, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reversed", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "items", Type: "Vector<PageListOrderedItem>", Flag: -1, Index: 2}, {Name: "start", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "type", Type: "flags.1?string", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorPageBlockOrderedList_1FD6F6C1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockParagraph", Constructor: 0x467a0766, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockParagraph_467A0766{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockPhoto", Constructor: 0x1759c560, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "spoiler", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "photo_id", Type: "long", Flag: -1, Index: 2}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 3}, {Name: "url", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "webpage_id", Type: "flags.0?long", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorPageBlockPhoto_1759C560{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockPreformatted", Constructor: 0xc070d93e, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "language", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockPreformatted_C070D93E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockPullquote", Constructor: 0x4f4456d3, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "caption", Type: "RichText", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockPullquote_4F4456D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockRelatedArticles", Constructor: 0x16115a96, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "title", Type: "RichText", Flag: -1, Index: 0}, {Name: "articles", Type: "Vector<PageRelatedArticle>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockRelatedArticles_16115A96{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockSlideshow", Constructor: 0x031f9590, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "items", Type: "Vector<PageBlock>", Flag: -1, Index: 0}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPageBlockSlideshow_031F9590{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockSubheader", Constructor: 0xf12bb6e1, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockSubheader_F12BB6E1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockSubtitle", Constructor: 0x8ffa9a1f, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockSubtitle_8FFA9A1F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockTable", Constructor: 0xbf4dea82, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "bordered", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "striped", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "compact", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "title", Type: "RichText", Flag: -1, Index: 4}, {Name: "rows", Type: "Vector<PageTableRow>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorPageBlockTable_BF4DEA82{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockThinking", Constructor: 0x3c29a3e2, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockThinking_3C29A3E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockTitle", Constructor: 0x70abc3fd, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPageBlockTitle_70ABC3FD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockUnsupported", Constructor: 0x13567e8a, Result: "PageBlock", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPageBlockUnsupported_13567E8A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pageBlockVideo", Constructor: 0x7c8fe7b6, Result: "PageBlock", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "autoplay", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "loop", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "spoiler", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "video_id", Type: "long", Flag: -1, Index: 4}, {Name: "caption", Type: "PageCaption", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorPageBlockVideo_7C8FE7B6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "paymentCharge", Constructor: 0xea02c27e, Result: "PaymentCharge", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "provider_charge_id", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPaymentCharge_EA02C27E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "paymentRequestedInfo", Constructor: 0x909c3f94, Result: "PaymentRequestedInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "name", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "phone", Type: "flags.1?string", Flag: 1, Index: 2}, {Name: "email", Type: "flags.2?string", Flag: 2, Index: 3}, {Name: "shipping_address", Type: "flags.3?PostAddress", Flag: 3, Index: 4}}}, func() core.Value { return &ConstructorPaymentRequestedInfo_909C3F94{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "paymentSavedCredentialsCard", Constructor: 0xcdc27a1f, Result: "PaymentSavedCredentials", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPaymentSavedCredentialsCard_CDC27A1F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCall", Constructor: 0x30535af5, Result: "PhoneCall", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "p2p_allowed", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "video", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "conference_supported", Type: "flags.8?true", Flag: 8, Index: 3}, {Name: "id", Type: "long", Flag: -1, Index: 4}, {Name: "access_hash", Type: "long", Flag: -1, Index: 5}, {Name: "date", Type: "int", Flag: -1, Index: 6}, {Name: "admin_id", Type: "long", Flag: -1, Index: 7}, {Name: "participant_id", Type: "long", Flag: -1, Index: 8}, {Name: "g_a_or_b", Type: "bytes", Flag: -1, Index: 9}, {Name: "key_fingerprint", Type: "long", Flag: -1, Index: 10}, {Name: "protocol", Type: "PhoneCallProtocol", Flag: -1, Index: 11}, {Name: "connections", Type: "Vector<PhoneConnection>", Flag: -1, Index: 12}, {Name: "start_date", Type: "int", Flag: -1, Index: 13}, {Name: "custom_parameters", Type: "flags.7?DataJSON", Flag: 7, Index: 14}}}, func() core.Value { return &ConstructorPhoneCall_30535AF5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallAccepted", Constructor: 0x3660c311, Result: "PhoneCall", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "video", Type: "flags.6?true", Flag: 6, Index: 1}, {Name: "id", Type: "long", Flag: -1, Index: 2}, {Name: "access_hash", Type: "long", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "admin_id", Type: "long", Flag: -1, Index: 5}, {Name: "participant_id", Type: "long", Flag: -1, Index: 6}, {Name: "g_b", Type: "bytes", Flag: -1, Index: 7}, {Name: "protocol", Type: "PhoneCallProtocol", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorPhoneCallAccepted_3660C311{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallDiscardReasonBusy", Constructor: 0xfaf7e8c9, Result: "PhoneCallDiscardReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPhoneCallDiscardReasonBusy_FAF7E8C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallDiscardReasonDisconnect", Constructor: 0xe095c1a0, Result: "PhoneCallDiscardReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPhoneCallDiscardReasonDisconnect_E095C1A0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallDiscardReasonHangup", Constructor: 0x57adc690, Result: "PhoneCallDiscardReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPhoneCallDiscardReasonHangup_57ADC690{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallDiscardReasonMigrateConferenceCall", Constructor: 0x9fbbf1f7, Result: "PhoneCallDiscardReason", Function: false, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPhoneCallDiscardReasonMigrateConferenceCall_9FBBF1F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallDiscardReasonMissed", Constructor: 0x85e42301, Result: "PhoneCallDiscardReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPhoneCallDiscardReasonMissed_85E42301{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallDiscarded", Constructor: 0x50ca4de1, Result: "PhoneCall", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "need_rating", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "need_debug", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "video", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "id", Type: "long", Flag: -1, Index: 4}, {Name: "reason", Type: "flags.0?PhoneCallDiscardReason", Flag: 0, Index: 5}, {Name: "duration", Type: "flags.1?int", Flag: 1, Index: 6}}}, func() core.Value { return &ConstructorPhoneCallDiscarded_50CA4DE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallEmpty", Constructor: 0x5366c915, Result: "PhoneCall", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPhoneCallEmpty_5366C915{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallProtocol", Constructor: 0xfc878fc8, Result: "PhoneCallProtocol", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "udp_p2p", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "udp_reflector", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "min_layer", Type: "int", Flag: -1, Index: 3}, {Name: "max_layer", Type: "int", Flag: -1, Index: 4}, {Name: "library_versions", Type: "Vector<string>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorPhoneCallProtocol_FC878FC8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallRequested", Constructor: 0x14b0ed0c, Result: "PhoneCall", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "video", Type: "flags.6?true", Flag: 6, Index: 1}, {Name: "id", Type: "long", Flag: -1, Index: 2}, {Name: "access_hash", Type: "long", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "admin_id", Type: "long", Flag: -1, Index: 5}, {Name: "participant_id", Type: "long", Flag: -1, Index: 6}, {Name: "g_a_hash", Type: "bytes", Flag: -1, Index: 7}, {Name: "protocol", Type: "PhoneCallProtocol", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorPhoneCallRequested_14B0ED0C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneCallWaiting", Constructor: 0xc5226f17, Result: "PhoneCall", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "video", Type: "flags.6?true", Flag: 6, Index: 1}, {Name: "id", Type: "long", Flag: -1, Index: 2}, {Name: "access_hash", Type: "long", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "admin_id", Type: "long", Flag: -1, Index: 5}, {Name: "participant_id", Type: "long", Flag: -1, Index: 6}, {Name: "protocol", Type: "PhoneCallProtocol", Flag: -1, Index: 7}, {Name: "receive_date", Type: "flags.0?int", Flag: 0, Index: 8}}}, func() core.Value { return &ConstructorPhoneCallWaiting_C5226F17{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneConnection", Constructor: 0x9cc123c7, Result: "PhoneConnection", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "tcp", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "long", Flag: -1, Index: 2}, {Name: "ip", Type: "string", Flag: -1, Index: 3}, {Name: "ipv6", Type: "string", Flag: -1, Index: 4}, {Name: "port", Type: "int", Flag: -1, Index: 5}, {Name: "peer_tag", Type: "bytes", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorPhoneConnection_9CC123C7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "phoneConnectionWebrtc", Constructor: 0x635fe375, Result: "PhoneConnection", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "turn", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "stun", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "id", Type: "long", Flag: -1, Index: 3}, {Name: "ip", Type: "string", Flag: -1, Index: 4}, {Name: "ipv6", Type: "string", Flag: -1, Index: 5}, {Name: "port", Type: "int", Flag: -1, Index: 6}, {Name: "username", Type: "string", Flag: -1, Index: 7}, {Name: "password", Type: "string", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorPhoneConnectionWebrtc_635FE375{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "postAddress", Constructor: 0x1e8caaeb, Result: "PostAddress", Function: false, Fields: []core.Field{{Name: "street_line1", Type: "string", Flag: -1, Index: 0}, {Name: "street_line2", Type: "string", Flag: -1, Index: 1}, {Name: "city", Type: "string", Flag: -1, Index: 2}, {Name: "state", Type: "string", Flag: -1, Index: 3}, {Name: "country_iso2", Type: "string", Flag: -1, Index: 4}, {Name: "post_code", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorPostAddress_1E8CAAEB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "shippingOption", Constructor: 0xb6213cdf, Result: "ShippingOption", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "prices", Type: "Vector<LabeledPrice>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorShippingOption_B6213CDF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickerSetCovered", Constructor: 0x6410a5d2, Result: "StickerSetCovered", Function: false, Fields: []core.Field{{Name: "set", Type: "StickerSet", Flag: -1, Index: 0}, {Name: "cover", Type: "Document", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStickerSetCovered_6410A5D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickerSetFullCovered", Constructor: 0x40d13c0e, Result: "StickerSetCovered", Function: false, Fields: []core.Field{{Name: "set", Type: "StickerSet", Flag: -1, Index: 0}, {Name: "packs", Type: "Vector<StickerPack>", Flag: -1, Index: 1}, {Name: "keywords", Type: "Vector<StickerKeyword>", Flag: -1, Index: 2}, {Name: "documents", Type: "Vector<Document>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorStickerSetFullCovered_40D13C0E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickerSetMultiCovered", Constructor: 0x3407e51b, Result: "StickerSetCovered", Function: false, Fields: []core.Field{{Name: "set", Type: "StickerSet", Flag: -1, Index: 0}, {Name: "covers", Type: "Vector<Document>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStickerSetMultiCovered_3407E51B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickerSetNoCovered", Constructor: 0x77b15d1c, Result: "StickerSetCovered", Function: false, Fields: []core.Field{{Name: "set", Type: "StickerSet", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStickerSetNoCovered_77B15D1C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textAnchor", Constructor: 0x35553762, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "name", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTextAnchor_35553762{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textAutoEmail", Constructor: 0xc556a45d, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextAutoEmail_C556A45D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textAutoPhone", Constructor: 0x24c26789, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextAutoPhone_24C26789{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textAutoUrl", Constructor: 0xac6a83aa, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextAutoUrl_AC6A83AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textBankCard", Constructor: 0xb956812d, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextBankCard_B956812D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textBold", Constructor: 0x6724abc4, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextBold_6724ABC4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textBotCommand", Constructor: 0x02ff29d3, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextBotCommand_02FF29D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textButton", Constructor: 0xafc79cd6, Result: "RichText", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "text", Type: "RichText", Flag: -1, Index: 1}, {Name: "type", Type: "InlineButtonType", Flag: -1, Index: 2}, {Name: "style", Type: "flags.0?RichButtonStyle", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorTextButton_AFC79CD6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textCashtag", Constructor: 0x7b9e1801, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextCashtag_7B9E1801{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textConcat", Constructor: 0x7e6260d7, Result: "RichText", Function: false, Fields: []core.Field{{Name: "texts", Type: "Vector<RichText>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextConcat_7E6260D7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textCustomEmoji", Constructor: 0xa26156c0, Result: "RichText", Function: false, Fields: []core.Field{{Name: "document_id", Type: "long", Flag: -1, Index: 0}, {Name: "alt", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTextCustomEmoji_A26156C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textDate", Constructor: 0xa5b45e2b, Result: "RichText", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "relative", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "short_time", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "long_time", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "short_date", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "long_date", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "day_of_week", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "text", Type: "RichText", Flag: -1, Index: 7}, {Name: "date", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorTextDate_A5B45E2B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textDiff", Constructor: 0x9686cb50, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "old_text", Type: "RichText", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTextDiff_9686CB50{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textEmail", Constructor: 0xde5a0dd6, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "email", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTextEmail_DE5A0DD6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textEmpty", Constructor: 0xdc3d824f, Result: "RichText", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTextEmpty_DC3D824F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textFixed", Constructor: 0x6c3f19b9, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextFixed_6C3F19B9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textHashtag", Constructor: 0x519524ea, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextHashtag_519524EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textImage", Constructor: 0x081ccf4f, Result: "RichText", Function: false, Fields: []core.Field{{Name: "document_id", Type: "long", Flag: -1, Index: 0}, {Name: "w", Type: "int", Flag: -1, Index: 1}, {Name: "h", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorTextImage_081CCF4F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textItalic", Constructor: 0xd912a59c, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextItalic_D912A59C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textMarked", Constructor: 0x034b8621, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextMarked_034B8621{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textMath", Constructor: 0x9d2eac97, Result: "RichText", Function: false, Fields: []core.Field{{Name: "source", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextMath_9D2EAC97{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textMention", Constructor: 0xcd24cf44, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextMention_CD24CF44{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textMentionName", Constructor: 0x01a9fbfc, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTextMentionName_01A9FBFC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textPhone", Constructor: 0x1ccb966a, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "phone", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTextPhone_1CCB966A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textPlain", Constructor: 0x744694e0, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextPlain_744694E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textSpoiler", Constructor: 0x4c2a5d62, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextSpoiler_4C2A5D62{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textStrike", Constructor: 0x9bf8bb95, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextStrike_9BF8BB95{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textSubscript", Constructor: 0xed6a8504, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextSubscript_ED6A8504{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textSuperscript", Constructor: 0xc7fb5e01, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextSuperscript_C7FB5E01{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textTonAddress", Constructor: 0x3cd2a36a, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextTonAddress_3CD2A36A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textUnderline", Constructor: 0xc12622c4, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorTextUnderline_C12622C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "textUrl", Constructor: 0x3c2884c1, Result: "RichText", Function: false, Fields: []core.Field{{Name: "text", Type: "RichText", Flag: -1, Index: 0}, {Name: "url", Type: "string", Flag: -1, Index: 1}, {Name: "webpage_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorTextUrl_3C2884C1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeer", Constructor: 0xedcdc05b, Result: "TopPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "rating", Type: "double", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTopPeer_EDCDC05B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryBotsApp", Constructor: 0xfd9e7bec, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryBotsApp_FD9E7BEC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryBotsGuestChat", Constructor: 0x6c24f3dd, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryBotsGuestChat_6C24F3DD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryBotsInline", Constructor: 0x148677e2, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryBotsInline_148677E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryBotsPM", Constructor: 0xab661b5b, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryBotsPM_AB661B5B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryChannels", Constructor: 0x161d9628, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryChannels_161D9628{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryCorrespondents", Constructor: 0x0637b7ed, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryCorrespondents_0637B7ED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryForwardChats", Constructor: 0xfbeec0f0, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryForwardChats_FBEEC0F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryForwardUsers", Constructor: 0xa8406ca9, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryForwardUsers_A8406CA9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryGroups", Constructor: 0xbd17a14a, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryGroups_BD17A14A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryPeers", Constructor: 0xfb834291, Result: "TopPeerCategoryPeers", Function: false, Fields: []core.Field{{Name: "category", Type: "TopPeerCategory", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "peers", Type: "Vector<TopPeer>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorTopPeerCategoryPeers_FB834291{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "topPeerCategoryPhoneCalls", Constructor: 0x1e76a78c, Result: "TopPeerCategory", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorTopPeerCategoryPhoneCalls_1E76A78C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "webDocument", Constructor: 0x1c570ed1, Result: "WebDocument", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "size", Type: "int", Flag: -1, Index: 2}, {Name: "mime_type", Type: "string", Flag: -1, Index: 3}, {Name: "attributes", Type: "Vector<DocumentAttribute>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorWebDocument_1C570ED1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "webDocumentNoProxy", Constructor: 0xf9c8bcc6, Result: "WebDocument", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "size", Type: "int", Flag: -1, Index: 1}, {Name: "mime_type", Type: "string", Flag: -1, Index: 2}, {Name: "attributes", Type: "Vector<DocumentAttribute>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorWebDocumentNoProxy_F9C8BCC6{} }); err != nil {
		return err
	}
	return nil
}
