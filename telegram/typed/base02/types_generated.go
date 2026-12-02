package base02

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedConfig interface {
	core.Value
	isBoxedConfig()
}
type BoxedDcOption interface {
	core.Value
	isBoxedDcOption()
}
type BoxedDocument interface {
	core.Value
	isBoxedDocument()
}
type BoxedEncryptedChat interface {
	core.Value
	isBoxedEncryptedChat()
}
type BoxedEncryptedFile interface {
	core.Value
	isBoxedEncryptedFile()
}
type BoxedEncryptedMessage interface {
	core.Value
	isBoxedEncryptedMessage()
}
type BoxedInputDocument interface {
	core.Value
	isBoxedInputDocument()
}
type BoxedInputEncryptedChat interface {
	core.Value
	isBoxedInputEncryptedChat()
}
type BoxedInputEncryptedFile interface {
	core.Value
	isBoxedInputEncryptedFile()
}
type BoxedInputPrivacyKey interface {
	core.Value
	isBoxedInputPrivacyKey()
}
type BoxedNearestDc interface {
	core.Value
	isBoxedNearestDc()
}
type BoxedNotifyPeer interface {
	core.Value
	isBoxedNotifyPeer()
}
type BoxedSendMessageAction interface {
	core.Value
	isBoxedSendMessageAction()
}
type BoxedUpdate interface {
	core.Value
	isBoxedUpdate()
}
type BoxedUpdates interface {
	core.Value
	isBoxedUpdates()
}

type ConstructorConfig_CC1A241E struct {
	FFlags1                    uint32
	FDefaultP2pContacts2       bool
	FPreloadFeaturedStickers3  bool
	FRevokePmInbox4            bool
	FBlockedMode5              bool
	FForceTryIpv66             bool
	FFpnvAllowed7              bool
	FDate8                     int32
	FExpires9                  int32
	FTestMode10                core.Value
	FThisDc11                  int32
	FDcOptions12               []core.Value
	FDcTxtDomainName13         core.String
	FChatSizeMax14             int32
	FMegagroupSizeMax15        int32
	FForwardedCountMax16       int32
	FOnlineUpdatePeriodMs17    int32
	FOfflineBlurTimeoutMs18    int32
	FOfflineIdleTimeoutMs19    int32
	FOnlineCloudTimeoutMs20    int32
	FNotifyCloudDelayMs21      int32
	FNotifyDefaultDelayMs22    int32
	FPushChatPeriodMs23        int32
	FPushChatLimit24           int32
	FEditTimeLimit25           int32
	FRevokeTimeLimit26         int32
	FRevokePmTimeLimit27       int32
	FRatingEDecay28            int32
	FStickersRecentLimit29     int32
	FChannelsReadMediaPeriod30 int32
	FTmpSessions31             *int32
	FCallReceiveTimeoutMs32    int32
	FCallRingTimeoutMs33       int32
	FCallConnectTimeoutMs34    int32
	FCallPacketTimeoutMs35     int32
	FMeUrlPrefix36             core.String
	FAutoupdateUrlPrefix37     *core.String
	FGifSearchUsername38       *core.String
	FVenueSearchUsername39     *core.String
	FImgSearchUsername40       *core.String
	FStaticMapsProvider41      *core.String
	FCaptionLengthMax42        int32
	FMessageLengthMax43        int32
	FWebfileDcId44             int32
	FSuggestedLangCode45       *core.String
	FLangPackVersion46         *int32
	FBaseLangPackVersion47     *int32
	FReactionsDefault48        core.Value
	FAutologinToken49          *core.String
}

func (*ConstructorConfig_CC1A241E) TLID() uint32   { return 0xcc1a241e }
func (*ConstructorConfig_CC1A241E) TLName() string { return "config" }
func (*ConstructorConfig_CC1A241E) isBoxedConfig() {}
func NewConstructorConfig_CC1A241E() *ConstructorConfig_CC1A241E {
	return &ConstructorConfig_CC1A241E{}
}

type ConstructorDcOption_18B7A10D struct {
	FFlags1        uint32
	FIpv62         bool
	FMediaOnly3    bool
	FTcpoOnly4     bool
	FCdn5          bool
	FStatic6       bool
	FThisPortOnly7 bool
	FId8           int32
	FIpAddress9    core.String
	FPort10        int32
	FSecret11      *core.Bytes
}

func (*ConstructorDcOption_18B7A10D) TLID() uint32     { return 0x18b7a10d }
func (*ConstructorDcOption_18B7A10D) TLName() string   { return "dcOption" }
func (*ConstructorDcOption_18B7A10D) isBoxedDcOption() {}
func NewConstructorDcOption_18B7A10D() *ConstructorDcOption_18B7A10D {
	return &ConstructorDcOption_18B7A10D{}
}

type ConstructorDocument_8FD4C4D8 struct {
	FFlags1         uint32
	FId2            int64
	FAccessHash3    int64
	FFileReference4 core.Bytes
	FDate5          int32
	FMimeType6      core.String
	FSize7          int64
	FThumbs8        *[]core.Value
	FVideoThumbs9   *[]core.Value
	FDcId10         int32
	FAttributes11   []core.Value
}

func (*ConstructorDocument_8FD4C4D8) TLID() uint32     { return 0x8fd4c4d8 }
func (*ConstructorDocument_8FD4C4D8) TLName() string   { return "document" }
func (*ConstructorDocument_8FD4C4D8) isBoxedDocument() {}
func NewConstructorDocument_8FD4C4D8() *ConstructorDocument_8FD4C4D8 {
	return &ConstructorDocument_8FD4C4D8{}
}

type ConstructorDocumentEmpty_36F8C871 struct {
	FId1 int64
}

func (*ConstructorDocumentEmpty_36F8C871) TLID() uint32     { return 0x36f8c871 }
func (*ConstructorDocumentEmpty_36F8C871) TLName() string   { return "documentEmpty" }
func (*ConstructorDocumentEmpty_36F8C871) isBoxedDocument() {}
func NewConstructorDocumentEmpty_36F8C871() *ConstructorDocumentEmpty_36F8C871 {
	return &ConstructorDocumentEmpty_36F8C871{}
}

type ConstructorEncryptedChat_61F0D4C7 struct {
	FId1             int32
	FAccessHash2     int64
	FDate3           int32
	FAdminId4        int64
	FParticipantId5  int64
	FGAOrB6          core.Bytes
	FKeyFingerprint7 int64
}

func (*ConstructorEncryptedChat_61F0D4C7) TLID() uint32          { return 0x61f0d4c7 }
func (*ConstructorEncryptedChat_61F0D4C7) TLName() string        { return "encryptedChat" }
func (*ConstructorEncryptedChat_61F0D4C7) isBoxedEncryptedChat() {}
func NewConstructorEncryptedChat_61F0D4C7() *ConstructorEncryptedChat_61F0D4C7 {
	return &ConstructorEncryptedChat_61F0D4C7{}
}

type ConstructorEncryptedChatDiscarded_1E1C7C45 struct {
	FFlags1          uint32
	FHistoryDeleted2 bool
	FId3             int32
}

func (*ConstructorEncryptedChatDiscarded_1E1C7C45) TLID() uint32          { return 0x1e1c7c45 }
func (*ConstructorEncryptedChatDiscarded_1E1C7C45) TLName() string        { return "encryptedChatDiscarded" }
func (*ConstructorEncryptedChatDiscarded_1E1C7C45) isBoxedEncryptedChat() {}
func NewConstructorEncryptedChatDiscarded_1E1C7C45() *ConstructorEncryptedChatDiscarded_1E1C7C45 {
	return &ConstructorEncryptedChatDiscarded_1E1C7C45{}
}

type ConstructorEncryptedChatEmpty_AB7EC0A0 struct {
	FId1 int32
}

func (*ConstructorEncryptedChatEmpty_AB7EC0A0) TLID() uint32          { return 0xab7ec0a0 }
func (*ConstructorEncryptedChatEmpty_AB7EC0A0) TLName() string        { return "encryptedChatEmpty" }
func (*ConstructorEncryptedChatEmpty_AB7EC0A0) isBoxedEncryptedChat() {}
func NewConstructorEncryptedChatEmpty_AB7EC0A0() *ConstructorEncryptedChatEmpty_AB7EC0A0 {
	return &ConstructorEncryptedChatEmpty_AB7EC0A0{}
}

type ConstructorEncryptedChatRequested_48F1D94C struct {
	FFlags1         uint32
	FFolderId2      *int32
	FId3            int32
	FAccessHash4    int64
	FDate5          int32
	FAdminId6       int64
	FParticipantId7 int64
	FGA8            core.Bytes
}

func (*ConstructorEncryptedChatRequested_48F1D94C) TLID() uint32          { return 0x48f1d94c }
func (*ConstructorEncryptedChatRequested_48F1D94C) TLName() string        { return "encryptedChatRequested" }
func (*ConstructorEncryptedChatRequested_48F1D94C) isBoxedEncryptedChat() {}
func NewConstructorEncryptedChatRequested_48F1D94C() *ConstructorEncryptedChatRequested_48F1D94C {
	return &ConstructorEncryptedChatRequested_48F1D94C{}
}

type ConstructorEncryptedChatWaiting_66B25953 struct {
	FId1            int32
	FAccessHash2    int64
	FDate3          int32
	FAdminId4       int64
	FParticipantId5 int64
}

func (*ConstructorEncryptedChatWaiting_66B25953) TLID() uint32          { return 0x66b25953 }
func (*ConstructorEncryptedChatWaiting_66B25953) TLName() string        { return "encryptedChatWaiting" }
func (*ConstructorEncryptedChatWaiting_66B25953) isBoxedEncryptedChat() {}
func NewConstructorEncryptedChatWaiting_66B25953() *ConstructorEncryptedChatWaiting_66B25953 {
	return &ConstructorEncryptedChatWaiting_66B25953{}
}

type ConstructorEncryptedFile_A8008CD8 struct {
	FId1             int64
	FAccessHash2     int64
	FSize3           int64
	FDcId4           int32
	FKeyFingerprint5 int32
}

func (*ConstructorEncryptedFile_A8008CD8) TLID() uint32          { return 0xa8008cd8 }
func (*ConstructorEncryptedFile_A8008CD8) TLName() string        { return "encryptedFile" }
func (*ConstructorEncryptedFile_A8008CD8) isBoxedEncryptedFile() {}
func NewConstructorEncryptedFile_A8008CD8() *ConstructorEncryptedFile_A8008CD8 {
	return &ConstructorEncryptedFile_A8008CD8{}
}

type ConstructorEncryptedFileEmpty_C21F497E struct {
}

func (*ConstructorEncryptedFileEmpty_C21F497E) TLID() uint32          { return 0xc21f497e }
func (*ConstructorEncryptedFileEmpty_C21F497E) TLName() string        { return "encryptedFileEmpty" }
func (*ConstructorEncryptedFileEmpty_C21F497E) isBoxedEncryptedFile() {}
func NewConstructorEncryptedFileEmpty_C21F497E() *ConstructorEncryptedFileEmpty_C21F497E {
	return &ConstructorEncryptedFileEmpty_C21F497E{}
}

type ConstructorEncryptedMessage_ED18C118 struct {
	FRandomId1 int64
	FChatId2   int32
	FDate3     int32
	FBytes4    core.Bytes
	FFile5     core.Value
}

func (*ConstructorEncryptedMessage_ED18C118) TLID() uint32             { return 0xed18c118 }
func (*ConstructorEncryptedMessage_ED18C118) TLName() string           { return "encryptedMessage" }
func (*ConstructorEncryptedMessage_ED18C118) isBoxedEncryptedMessage() {}
func NewConstructorEncryptedMessage_ED18C118() *ConstructorEncryptedMessage_ED18C118 {
	return &ConstructorEncryptedMessage_ED18C118{}
}

type ConstructorEncryptedMessageService_23734B06 struct {
	FRandomId1 int64
	FChatId2   int32
	FDate3     int32
	FBytes4    core.Bytes
}

func (*ConstructorEncryptedMessageService_23734B06) TLID() uint32             { return 0x23734b06 }
func (*ConstructorEncryptedMessageService_23734B06) TLName() string           { return "encryptedMessageService" }
func (*ConstructorEncryptedMessageService_23734B06) isBoxedEncryptedMessage() {}
func NewConstructorEncryptedMessageService_23734B06() *ConstructorEncryptedMessageService_23734B06 {
	return &ConstructorEncryptedMessageService_23734B06{}
}

type ConstructorInputDocument_1ABFB575 struct {
	FId1            int64
	FAccessHash2    int64
	FFileReference3 core.Bytes
}

func (*ConstructorInputDocument_1ABFB575) TLID() uint32          { return 0x1abfb575 }
func (*ConstructorInputDocument_1ABFB575) TLName() string        { return "inputDocument" }
func (*ConstructorInputDocument_1ABFB575) isBoxedInputDocument() {}
func NewConstructorInputDocument_1ABFB575() *ConstructorInputDocument_1ABFB575 {
	return &ConstructorInputDocument_1ABFB575{}
}

type ConstructorInputDocumentEmpty_72F0EAAE struct {
}

func (*ConstructorInputDocumentEmpty_72F0EAAE) TLID() uint32          { return 0x72f0eaae }
func (*ConstructorInputDocumentEmpty_72F0EAAE) TLName() string        { return "inputDocumentEmpty" }
func (*ConstructorInputDocumentEmpty_72F0EAAE) isBoxedInputDocument() {}
func NewConstructorInputDocumentEmpty_72F0EAAE() *ConstructorInputDocumentEmpty_72F0EAAE {
	return &ConstructorInputDocumentEmpty_72F0EAAE{}
}

type ConstructorInputEncryptedChat_F141B5E1 struct {
	FChatId1     int32
	FAccessHash2 int64
}

func (*ConstructorInputEncryptedChat_F141B5E1) TLID() uint32               { return 0xf141b5e1 }
func (*ConstructorInputEncryptedChat_F141B5E1) TLName() string             { return "inputEncryptedChat" }
func (*ConstructorInputEncryptedChat_F141B5E1) isBoxedInputEncryptedChat() {}
func NewConstructorInputEncryptedChat_F141B5E1() *ConstructorInputEncryptedChat_F141B5E1 {
	return &ConstructorInputEncryptedChat_F141B5E1{}
}

type ConstructorInputEncryptedFile_5A17B5E5 struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputEncryptedFile_5A17B5E5) TLID() uint32               { return 0x5a17b5e5 }
func (*ConstructorInputEncryptedFile_5A17B5E5) TLName() string             { return "inputEncryptedFile" }
func (*ConstructorInputEncryptedFile_5A17B5E5) isBoxedInputEncryptedFile() {}
func NewConstructorInputEncryptedFile_5A17B5E5() *ConstructorInputEncryptedFile_5A17B5E5 {
	return &ConstructorInputEncryptedFile_5A17B5E5{}
}

type ConstructorInputEncryptedFileBigUploaded_2DC173C8 struct {
	FId1             int64
	FParts2          int32
	FKeyFingerprint3 int32
}

func (*ConstructorInputEncryptedFileBigUploaded_2DC173C8) TLID() uint32 { return 0x2dc173c8 }
func (*ConstructorInputEncryptedFileBigUploaded_2DC173C8) TLName() string {
	return "inputEncryptedFileBigUploaded"
}
func (*ConstructorInputEncryptedFileBigUploaded_2DC173C8) isBoxedInputEncryptedFile() {}
func NewConstructorInputEncryptedFileBigUploaded_2DC173C8() *ConstructorInputEncryptedFileBigUploaded_2DC173C8 {
	return &ConstructorInputEncryptedFileBigUploaded_2DC173C8{}
}

type ConstructorInputEncryptedFileEmpty_1837C364 struct {
}

func (*ConstructorInputEncryptedFileEmpty_1837C364) TLID() uint32               { return 0x1837c364 }
func (*ConstructorInputEncryptedFileEmpty_1837C364) TLName() string             { return "inputEncryptedFileEmpty" }
func (*ConstructorInputEncryptedFileEmpty_1837C364) isBoxedInputEncryptedFile() {}
func NewConstructorInputEncryptedFileEmpty_1837C364() *ConstructorInputEncryptedFileEmpty_1837C364 {
	return &ConstructorInputEncryptedFileEmpty_1837C364{}
}

type ConstructorInputEncryptedFileUploaded_64BD0306 struct {
	FId1             int64
	FParts2          int32
	FMd5Checksum3    core.String
	FKeyFingerprint4 int32
}

func (*ConstructorInputEncryptedFileUploaded_64BD0306) TLID() uint32 { return 0x64bd0306 }
func (*ConstructorInputEncryptedFileUploaded_64BD0306) TLName() string {
	return "inputEncryptedFileUploaded"
}
func (*ConstructorInputEncryptedFileUploaded_64BD0306) isBoxedInputEncryptedFile() {}
func NewConstructorInputEncryptedFileUploaded_64BD0306() *ConstructorInputEncryptedFileUploaded_64BD0306 {
	return &ConstructorInputEncryptedFileUploaded_64BD0306{}
}

type ConstructorInputPrivacyKeyChatInvite_BDFB0426 struct {
}

func (*ConstructorInputPrivacyKeyChatInvite_BDFB0426) TLID() uint32 { return 0xbdfb0426 }
func (*ConstructorInputPrivacyKeyChatInvite_BDFB0426) TLName() string {
	return "inputPrivacyKeyChatInvite"
}
func (*ConstructorInputPrivacyKeyChatInvite_BDFB0426) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyChatInvite_BDFB0426() *ConstructorInputPrivacyKeyChatInvite_BDFB0426 {
	return &ConstructorInputPrivacyKeyChatInvite_BDFB0426{}
}

type ConstructorInputPrivacyKeyPhoneCall_FABADC5F struct {
}

func (*ConstructorInputPrivacyKeyPhoneCall_FABADC5F) TLID() uint32 { return 0xfabadc5f }
func (*ConstructorInputPrivacyKeyPhoneCall_FABADC5F) TLName() string {
	return "inputPrivacyKeyPhoneCall"
}
func (*ConstructorInputPrivacyKeyPhoneCall_FABADC5F) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyPhoneCall_FABADC5F() *ConstructorInputPrivacyKeyPhoneCall_FABADC5F {
	return &ConstructorInputPrivacyKeyPhoneCall_FABADC5F{}
}

type ConstructorInputPrivacyKeyPhoneP2P_DB9E70D2 struct {
}

func (*ConstructorInputPrivacyKeyPhoneP2P_DB9E70D2) TLID() uint32            { return 0xdb9e70d2 }
func (*ConstructorInputPrivacyKeyPhoneP2P_DB9E70D2) TLName() string          { return "inputPrivacyKeyPhoneP2P" }
func (*ConstructorInputPrivacyKeyPhoneP2P_DB9E70D2) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyPhoneP2P_DB9E70D2() *ConstructorInputPrivacyKeyPhoneP2P_DB9E70D2 {
	return &ConstructorInputPrivacyKeyPhoneP2P_DB9E70D2{}
}

type ConstructorInputPrivacyKeyStatusTimestamp_4F96CB18 struct {
}

func (*ConstructorInputPrivacyKeyStatusTimestamp_4F96CB18) TLID() uint32 { return 0x4f96cb18 }
func (*ConstructorInputPrivacyKeyStatusTimestamp_4F96CB18) TLName() string {
	return "inputPrivacyKeyStatusTimestamp"
}
func (*ConstructorInputPrivacyKeyStatusTimestamp_4F96CB18) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyStatusTimestamp_4F96CB18() *ConstructorInputPrivacyKeyStatusTimestamp_4F96CB18 {
	return &ConstructorInputPrivacyKeyStatusTimestamp_4F96CB18{}
}

type ConstructorInputSendMessageRichMessageDraftAction_A937C7BE struct {
	FFlags1       uint32
	FCanStop2     bool
	FKeepOnStop3  bool
	FRandomId4    int64
	FRichMessage5 core.Value
}

func (*ConstructorInputSendMessageRichMessageDraftAction_A937C7BE) TLID() uint32 { return 0xa937c7be }
func (*ConstructorInputSendMessageRichMessageDraftAction_A937C7BE) TLName() string {
	return "inputSendMessageRichMessageDraftAction"
}
func (*ConstructorInputSendMessageRichMessageDraftAction_A937C7BE) isBoxedSendMessageAction() {}
func NewConstructorInputSendMessageRichMessageDraftAction_A937C7BE() *ConstructorInputSendMessageRichMessageDraftAction_A937C7BE {
	return &ConstructorInputSendMessageRichMessageDraftAction_A937C7BE{}
}

type ConstructorNearestDc_8E1A1775 struct {
	FCountry1   core.String
	FThisDc2    int32
	FNearestDc3 int32
}

func (*ConstructorNearestDc_8E1A1775) TLID() uint32      { return 0x8e1a1775 }
func (*ConstructorNearestDc_8E1A1775) TLName() string    { return "nearestDc" }
func (*ConstructorNearestDc_8E1A1775) isBoxedNearestDc() {}
func NewConstructorNearestDc_8E1A1775() *ConstructorNearestDc_8E1A1775 {
	return &ConstructorNearestDc_8E1A1775{}
}

type ConstructorNotifyBroadcasts_D612E8EF struct {
}

func (*ConstructorNotifyBroadcasts_D612E8EF) TLID() uint32       { return 0xd612e8ef }
func (*ConstructorNotifyBroadcasts_D612E8EF) TLName() string     { return "notifyBroadcasts" }
func (*ConstructorNotifyBroadcasts_D612E8EF) isBoxedNotifyPeer() {}
func NewConstructorNotifyBroadcasts_D612E8EF() *ConstructorNotifyBroadcasts_D612E8EF {
	return &ConstructorNotifyBroadcasts_D612E8EF{}
}

type ConstructorNotifyChats_C007CEC3 struct {
}

func (*ConstructorNotifyChats_C007CEC3) TLID() uint32       { return 0xc007cec3 }
func (*ConstructorNotifyChats_C007CEC3) TLName() string     { return "notifyChats" }
func (*ConstructorNotifyChats_C007CEC3) isBoxedNotifyPeer() {}
func NewConstructorNotifyChats_C007CEC3() *ConstructorNotifyChats_C007CEC3 {
	return &ConstructorNotifyChats_C007CEC3{}
}

type ConstructorNotifyCommunity_BE376999 struct {
	FCommunityId1 int64
}

func (*ConstructorNotifyCommunity_BE376999) TLID() uint32       { return 0xbe376999 }
func (*ConstructorNotifyCommunity_BE376999) TLName() string     { return "notifyCommunity" }
func (*ConstructorNotifyCommunity_BE376999) isBoxedNotifyPeer() {}
func NewConstructorNotifyCommunity_BE376999() *ConstructorNotifyCommunity_BE376999 {
	return &ConstructorNotifyCommunity_BE376999{}
}

type ConstructorNotifyForumTopic_226E6308 struct {
	FPeer1     core.Value
	FTopMsgId2 int32
}

func (*ConstructorNotifyForumTopic_226E6308) TLID() uint32       { return 0x226e6308 }
func (*ConstructorNotifyForumTopic_226E6308) TLName() string     { return "notifyForumTopic" }
func (*ConstructorNotifyForumTopic_226E6308) isBoxedNotifyPeer() {}
func NewConstructorNotifyForumTopic_226E6308() *ConstructorNotifyForumTopic_226E6308 {
	return &ConstructorNotifyForumTopic_226E6308{}
}

type ConstructorNotifyPeer_9FD40BD8 struct {
	FPeer1 core.Value
}

func (*ConstructorNotifyPeer_9FD40BD8) TLID() uint32       { return 0x9fd40bd8 }
func (*ConstructorNotifyPeer_9FD40BD8) TLName() string     { return "notifyPeer" }
func (*ConstructorNotifyPeer_9FD40BD8) isBoxedNotifyPeer() {}
func NewConstructorNotifyPeer_9FD40BD8() *ConstructorNotifyPeer_9FD40BD8 {
	return &ConstructorNotifyPeer_9FD40BD8{}
}

type ConstructorNotifyUsers_B4C83B4C struct {
}

func (*ConstructorNotifyUsers_B4C83B4C) TLID() uint32       { return 0xb4c83b4c }
func (*ConstructorNotifyUsers_B4C83B4C) TLName() string     { return "notifyUsers" }
func (*ConstructorNotifyUsers_B4C83B4C) isBoxedNotifyPeer() {}
func NewConstructorNotifyUsers_B4C83B4C() *ConstructorNotifyUsers_B4C83B4C {
	return &ConstructorNotifyUsers_B4C83B4C{}
}

type ConstructorSendMessageCancelAction_FD5EC8F5 struct {
}

func (*ConstructorSendMessageCancelAction_FD5EC8F5) TLID() uint32              { return 0xfd5ec8f5 }
func (*ConstructorSendMessageCancelAction_FD5EC8F5) TLName() string            { return "sendMessageCancelAction" }
func (*ConstructorSendMessageCancelAction_FD5EC8F5) isBoxedSendMessageAction() {}
func NewConstructorSendMessageCancelAction_FD5EC8F5() *ConstructorSendMessageCancelAction_FD5EC8F5 {
	return &ConstructorSendMessageCancelAction_FD5EC8F5{}
}

type ConstructorSendMessageChooseContactAction_628CBC6F struct {
}

func (*ConstructorSendMessageChooseContactAction_628CBC6F) TLID() uint32 { return 0x628cbc6f }
func (*ConstructorSendMessageChooseContactAction_628CBC6F) TLName() string {
	return "sendMessageChooseContactAction"
}
func (*ConstructorSendMessageChooseContactAction_628CBC6F) isBoxedSendMessageAction() {}
func NewConstructorSendMessageChooseContactAction_628CBC6F() *ConstructorSendMessageChooseContactAction_628CBC6F {
	return &ConstructorSendMessageChooseContactAction_628CBC6F{}
}

type ConstructorSendMessageChooseStickerAction_B05AC6B1 struct {
}

func (*ConstructorSendMessageChooseStickerAction_B05AC6B1) TLID() uint32 { return 0xb05ac6b1 }
func (*ConstructorSendMessageChooseStickerAction_B05AC6B1) TLName() string {
	return "sendMessageChooseStickerAction"
}
func (*ConstructorSendMessageChooseStickerAction_B05AC6B1) isBoxedSendMessageAction() {}
func NewConstructorSendMessageChooseStickerAction_B05AC6B1() *ConstructorSendMessageChooseStickerAction_B05AC6B1 {
	return &ConstructorSendMessageChooseStickerAction_B05AC6B1{}
}

type ConstructorSendMessageEmojiInteraction_25972BCB struct {
	FEmoticon1    core.String
	FMsgId2       int32
	FInteraction3 core.Value
}

func (*ConstructorSendMessageEmojiInteraction_25972BCB) TLID() uint32 { return 0x25972bcb }
func (*ConstructorSendMessageEmojiInteraction_25972BCB) TLName() string {
	return "sendMessageEmojiInteraction"
}
func (*ConstructorSendMessageEmojiInteraction_25972BCB) isBoxedSendMessageAction() {}
func NewConstructorSendMessageEmojiInteraction_25972BCB() *ConstructorSendMessageEmojiInteraction_25972BCB {
	return &ConstructorSendMessageEmojiInteraction_25972BCB{}
}

type ConstructorSendMessageEmojiInteractionSeen_B665902E struct {
	FEmoticon1 core.String
}

func (*ConstructorSendMessageEmojiInteractionSeen_B665902E) TLID() uint32 { return 0xb665902e }
func (*ConstructorSendMessageEmojiInteractionSeen_B665902E) TLName() string {
	return "sendMessageEmojiInteractionSeen"
}
func (*ConstructorSendMessageEmojiInteractionSeen_B665902E) isBoxedSendMessageAction() {}
func NewConstructorSendMessageEmojiInteractionSeen_B665902E() *ConstructorSendMessageEmojiInteractionSeen_B665902E {
	return &ConstructorSendMessageEmojiInteractionSeen_B665902E{}
}

type ConstructorSendMessageGamePlayAction_DD6A8F48 struct {
}

func (*ConstructorSendMessageGamePlayAction_DD6A8F48) TLID() uint32 { return 0xdd6a8f48 }
func (*ConstructorSendMessageGamePlayAction_DD6A8F48) TLName() string {
	return "sendMessageGamePlayAction"
}
func (*ConstructorSendMessageGamePlayAction_DD6A8F48) isBoxedSendMessageAction() {}
func NewConstructorSendMessageGamePlayAction_DD6A8F48() *ConstructorSendMessageGamePlayAction_DD6A8F48 {
	return &ConstructorSendMessageGamePlayAction_DD6A8F48{}
}

type ConstructorSendMessageGeoLocationAction_176F8BA1 struct {
}

func (*ConstructorSendMessageGeoLocationAction_176F8BA1) TLID() uint32 { return 0x176f8ba1 }
func (*ConstructorSendMessageGeoLocationAction_176F8BA1) TLName() string {
	return "sendMessageGeoLocationAction"
}
func (*ConstructorSendMessageGeoLocationAction_176F8BA1) isBoxedSendMessageAction() {}
func NewConstructorSendMessageGeoLocationAction_176F8BA1() *ConstructorSendMessageGeoLocationAction_176F8BA1 {
	return &ConstructorSendMessageGeoLocationAction_176F8BA1{}
}

type ConstructorSendMessageHistoryImportAction_DBDA9246 struct {
	FProgress1 int32
}

func (*ConstructorSendMessageHistoryImportAction_DBDA9246) TLID() uint32 { return 0xdbda9246 }
func (*ConstructorSendMessageHistoryImportAction_DBDA9246) TLName() string {
	return "sendMessageHistoryImportAction"
}
func (*ConstructorSendMessageHistoryImportAction_DBDA9246) isBoxedSendMessageAction() {}
func NewConstructorSendMessageHistoryImportAction_DBDA9246() *ConstructorSendMessageHistoryImportAction_DBDA9246 {
	return &ConstructorSendMessageHistoryImportAction_DBDA9246{}
}

type ConstructorSendMessageRecordAudioAction_D52F73F7 struct {
}

func (*ConstructorSendMessageRecordAudioAction_D52F73F7) TLID() uint32 { return 0xd52f73f7 }
func (*ConstructorSendMessageRecordAudioAction_D52F73F7) TLName() string {
	return "sendMessageRecordAudioAction"
}
func (*ConstructorSendMessageRecordAudioAction_D52F73F7) isBoxedSendMessageAction() {}
func NewConstructorSendMessageRecordAudioAction_D52F73F7() *ConstructorSendMessageRecordAudioAction_D52F73F7 {
	return &ConstructorSendMessageRecordAudioAction_D52F73F7{}
}

type ConstructorSendMessageRecordRoundAction_88F27FBC struct {
}

func (*ConstructorSendMessageRecordRoundAction_88F27FBC) TLID() uint32 { return 0x88f27fbc }
func (*ConstructorSendMessageRecordRoundAction_88F27FBC) TLName() string {
	return "sendMessageRecordRoundAction"
}
func (*ConstructorSendMessageRecordRoundAction_88F27FBC) isBoxedSendMessageAction() {}
func NewConstructorSendMessageRecordRoundAction_88F27FBC() *ConstructorSendMessageRecordRoundAction_88F27FBC {
	return &ConstructorSendMessageRecordRoundAction_88F27FBC{}
}

type ConstructorSendMessageRecordVideoAction_A187D66F struct {
}

func (*ConstructorSendMessageRecordVideoAction_A187D66F) TLID() uint32 { return 0xa187d66f }
func (*ConstructorSendMessageRecordVideoAction_A187D66F) TLName() string {
	return "sendMessageRecordVideoAction"
}
func (*ConstructorSendMessageRecordVideoAction_A187D66F) isBoxedSendMessageAction() {}
func NewConstructorSendMessageRecordVideoAction_A187D66F() *ConstructorSendMessageRecordVideoAction_A187D66F {
	return &ConstructorSendMessageRecordVideoAction_A187D66F{}
}

type ConstructorSendMessageRichMessageDraftAction_52564893 struct {
	FFlags1       uint32
	FCanStop2     bool
	FKeepOnStop3  bool
	FRandomId4    int64
	FRichMessage5 core.Value
}

func (*ConstructorSendMessageRichMessageDraftAction_52564893) TLID() uint32 { return 0x52564893 }
func (*ConstructorSendMessageRichMessageDraftAction_52564893) TLName() string {
	return "sendMessageRichMessageDraftAction"
}
func (*ConstructorSendMessageRichMessageDraftAction_52564893) isBoxedSendMessageAction() {}
func NewConstructorSendMessageRichMessageDraftAction_52564893() *ConstructorSendMessageRichMessageDraftAction_52564893 {
	return &ConstructorSendMessageRichMessageDraftAction_52564893{}
}

type ConstructorSendMessageStopDraftAction_FBF902B0 struct {
	FRandomId1 int64
}

func (*ConstructorSendMessageStopDraftAction_FBF902B0) TLID() uint32 { return 0xfbf902b0 }
func (*ConstructorSendMessageStopDraftAction_FBF902B0) TLName() string {
	return "sendMessageStopDraftAction"
}
func (*ConstructorSendMessageStopDraftAction_FBF902B0) isBoxedSendMessageAction() {}
func NewConstructorSendMessageStopDraftAction_FBF902B0() *ConstructorSendMessageStopDraftAction_FBF902B0 {
	return &ConstructorSendMessageStopDraftAction_FBF902B0{}
}

type ConstructorSendMessageTextDraftAction_3630B85A struct {
	FFlags1      uint32
	FCanStop2    bool
	FKeepOnStop3 bool
	FRandomId4   int64
	FText5       core.Value
}

func (*ConstructorSendMessageTextDraftAction_3630B85A) TLID() uint32 { return 0x3630b85a }
func (*ConstructorSendMessageTextDraftAction_3630B85A) TLName() string {
	return "sendMessageTextDraftAction"
}
func (*ConstructorSendMessageTextDraftAction_3630B85A) isBoxedSendMessageAction() {}
func NewConstructorSendMessageTextDraftAction_3630B85A() *ConstructorSendMessageTextDraftAction_3630B85A {
	return &ConstructorSendMessageTextDraftAction_3630B85A{}
}

type ConstructorSendMessageTypingAction_16BF744E struct {
}

func (*ConstructorSendMessageTypingAction_16BF744E) TLID() uint32              { return 0x16bf744e }
func (*ConstructorSendMessageTypingAction_16BF744E) TLName() string            { return "sendMessageTypingAction" }
func (*ConstructorSendMessageTypingAction_16BF744E) isBoxedSendMessageAction() {}
func NewConstructorSendMessageTypingAction_16BF744E() *ConstructorSendMessageTypingAction_16BF744E {
	return &ConstructorSendMessageTypingAction_16BF744E{}
}

type ConstructorSendMessageUploadAudioAction_F351D7AB struct {
	FProgress1 int32
}

func (*ConstructorSendMessageUploadAudioAction_F351D7AB) TLID() uint32 { return 0xf351d7ab }
func (*ConstructorSendMessageUploadAudioAction_F351D7AB) TLName() string {
	return "sendMessageUploadAudioAction"
}
func (*ConstructorSendMessageUploadAudioAction_F351D7AB) isBoxedSendMessageAction() {}
func NewConstructorSendMessageUploadAudioAction_F351D7AB() *ConstructorSendMessageUploadAudioAction_F351D7AB {
	return &ConstructorSendMessageUploadAudioAction_F351D7AB{}
}

type ConstructorSendMessageUploadDocumentAction_AA0CD9E4 struct {
	FProgress1 int32
}

func (*ConstructorSendMessageUploadDocumentAction_AA0CD9E4) TLID() uint32 { return 0xaa0cd9e4 }
func (*ConstructorSendMessageUploadDocumentAction_AA0CD9E4) TLName() string {
	return "sendMessageUploadDocumentAction"
}
func (*ConstructorSendMessageUploadDocumentAction_AA0CD9E4) isBoxedSendMessageAction() {}
func NewConstructorSendMessageUploadDocumentAction_AA0CD9E4() *ConstructorSendMessageUploadDocumentAction_AA0CD9E4 {
	return &ConstructorSendMessageUploadDocumentAction_AA0CD9E4{}
}

type ConstructorSendMessageUploadPhotoAction_D1D34A26 struct {
	FProgress1 int32
}

func (*ConstructorSendMessageUploadPhotoAction_D1D34A26) TLID() uint32 { return 0xd1d34a26 }
func (*ConstructorSendMessageUploadPhotoAction_D1D34A26) TLName() string {
	return "sendMessageUploadPhotoAction"
}
func (*ConstructorSendMessageUploadPhotoAction_D1D34A26) isBoxedSendMessageAction() {}
func NewConstructorSendMessageUploadPhotoAction_D1D34A26() *ConstructorSendMessageUploadPhotoAction_D1D34A26 {
	return &ConstructorSendMessageUploadPhotoAction_D1D34A26{}
}

type ConstructorSendMessageUploadRoundAction_243E1C66 struct {
	FProgress1 int32
}

func (*ConstructorSendMessageUploadRoundAction_243E1C66) TLID() uint32 { return 0x243e1c66 }
func (*ConstructorSendMessageUploadRoundAction_243E1C66) TLName() string {
	return "sendMessageUploadRoundAction"
}
func (*ConstructorSendMessageUploadRoundAction_243E1C66) isBoxedSendMessageAction() {}
func NewConstructorSendMessageUploadRoundAction_243E1C66() *ConstructorSendMessageUploadRoundAction_243E1C66 {
	return &ConstructorSendMessageUploadRoundAction_243E1C66{}
}

type ConstructorSendMessageUploadVideoAction_E9763AEC struct {
	FProgress1 int32
}

func (*ConstructorSendMessageUploadVideoAction_E9763AEC) TLID() uint32 { return 0xe9763aec }
func (*ConstructorSendMessageUploadVideoAction_E9763AEC) TLName() string {
	return "sendMessageUploadVideoAction"
}
func (*ConstructorSendMessageUploadVideoAction_E9763AEC) isBoxedSendMessageAction() {}
func NewConstructorSendMessageUploadVideoAction_E9763AEC() *ConstructorSendMessageUploadVideoAction_E9763AEC {
	return &ConstructorSendMessageUploadVideoAction_E9763AEC{}
}

type ConstructorSpeakingInGroupCallAction_D92C2285 struct {
}

func (*ConstructorSpeakingInGroupCallAction_D92C2285) TLID() uint32 { return 0xd92c2285 }
func (*ConstructorSpeakingInGroupCallAction_D92C2285) TLName() string {
	return "speakingInGroupCallAction"
}
func (*ConstructorSpeakingInGroupCallAction_D92C2285) isBoxedSendMessageAction() {}
func NewConstructorSpeakingInGroupCallAction_D92C2285() *ConstructorSpeakingInGroupCallAction_D92C2285 {
	return &ConstructorSpeakingInGroupCallAction_D92C2285{}
}

type ConstructorUpdateAiComposeTones_8C0F91FB struct {
}

func (*ConstructorUpdateAiComposeTones_8C0F91FB) TLID() uint32   { return 0x8c0f91fb }
func (*ConstructorUpdateAiComposeTones_8C0F91FB) TLName() string { return "updateAiComposeTones" }
func (*ConstructorUpdateAiComposeTones_8C0F91FB) isBoxedUpdate() {}
func NewConstructorUpdateAiComposeTones_8C0F91FB() *ConstructorUpdateAiComposeTones_8C0F91FB {
	return &ConstructorUpdateAiComposeTones_8C0F91FB{}
}

type ConstructorUpdateAttachMenuBots_17B7A20B struct {
}

func (*ConstructorUpdateAttachMenuBots_17B7A20B) TLID() uint32   { return 0x17b7a20b }
func (*ConstructorUpdateAttachMenuBots_17B7A20B) TLName() string { return "updateAttachMenuBots" }
func (*ConstructorUpdateAttachMenuBots_17B7A20B) isBoxedUpdate() {}
func NewConstructorUpdateAttachMenuBots_17B7A20B() *ConstructorUpdateAttachMenuBots_17B7A20B {
	return &ConstructorUpdateAttachMenuBots_17B7A20B{}
}

type ConstructorUpdateAutoSaveSettings_EC05B097 struct {
}

func (*ConstructorUpdateAutoSaveSettings_EC05B097) TLID() uint32   { return 0xec05b097 }
func (*ConstructorUpdateAutoSaveSettings_EC05B097) TLName() string { return "updateAutoSaveSettings" }
func (*ConstructorUpdateAutoSaveSettings_EC05B097) isBoxedUpdate() {}
func NewConstructorUpdateAutoSaveSettings_EC05B097() *ConstructorUpdateAutoSaveSettings_EC05B097 {
	return &ConstructorUpdateAutoSaveSettings_EC05B097{}
}

type ConstructorUpdateBotBusinessConnect_8AE5C97A struct {
	FConnection1 core.Value
	FQts2        int32
}

func (*ConstructorUpdateBotBusinessConnect_8AE5C97A) TLID() uint32 { return 0x8ae5c97a }
func (*ConstructorUpdateBotBusinessConnect_8AE5C97A) TLName() string {
	return "updateBotBusinessConnect"
}
func (*ConstructorUpdateBotBusinessConnect_8AE5C97A) isBoxedUpdate() {}
func NewConstructorUpdateBotBusinessConnect_8AE5C97A() *ConstructorUpdateBotBusinessConnect_8AE5C97A {
	return &ConstructorUpdateBotBusinessConnect_8AE5C97A{}
}

type ConstructorUpdateBotChatBoost_904DD49C struct {
	FPeer1  core.Value
	FBoost2 core.Value
	FQts3   int32
}

func (*ConstructorUpdateBotChatBoost_904DD49C) TLID() uint32   { return 0x904dd49c }
func (*ConstructorUpdateBotChatBoost_904DD49C) TLName() string { return "updateBotChatBoost" }
func (*ConstructorUpdateBotChatBoost_904DD49C) isBoxedUpdate() {}
func NewConstructorUpdateBotChatBoost_904DD49C() *ConstructorUpdateBotChatBoost_904DD49C {
	return &ConstructorUpdateBotChatBoost_904DD49C{}
}

type ConstructorUpdateBotChatInviteRequester_7CB34D79 struct {
	FFlags1   uint32
	FPeer2    core.Value
	FDate3    int32
	FUserId4  int64
	FAbout5   core.String
	FInvite6  core.Value
	FQts7     int32
	FQueryId8 *int64
}

func (*ConstructorUpdateBotChatInviteRequester_7CB34D79) TLID() uint32 { return 0x7cb34d79 }
func (*ConstructorUpdateBotChatInviteRequester_7CB34D79) TLName() string {
	return "updateBotChatInviteRequester"
}
func (*ConstructorUpdateBotChatInviteRequester_7CB34D79) isBoxedUpdate() {}
func NewConstructorUpdateBotChatInviteRequester_7CB34D79() *ConstructorUpdateBotChatInviteRequester_7CB34D79 {
	return &ConstructorUpdateBotChatInviteRequester_7CB34D79{}
}

type ConstructorUpdateBotCommands_4D712F2E struct {
	FPeer1     core.Value
	FBotId2    int64
	FCommands3 []core.Value
}

func (*ConstructorUpdateBotCommands_4D712F2E) TLID() uint32   { return 0x4d712f2e }
func (*ConstructorUpdateBotCommands_4D712F2E) TLName() string { return "updateBotCommands" }
func (*ConstructorUpdateBotCommands_4D712F2E) isBoxedUpdate() {}
func NewConstructorUpdateBotCommands_4D712F2E() *ConstructorUpdateBotCommands_4D712F2E {
	return &ConstructorUpdateBotCommands_4D712F2E{}
}

type ConstructorUpdateBotDeleteBusinessMessage_A02A982E struct {
	FConnectionId1 core.String
	FPeer2         core.Value
	FMessages3     []int32
	FQts4          int32
}

func (*ConstructorUpdateBotDeleteBusinessMessage_A02A982E) TLID() uint32 { return 0xa02a982e }
func (*ConstructorUpdateBotDeleteBusinessMessage_A02A982E) TLName() string {
	return "updateBotDeleteBusinessMessage"
}
func (*ConstructorUpdateBotDeleteBusinessMessage_A02A982E) isBoxedUpdate() {}
func NewConstructorUpdateBotDeleteBusinessMessage_A02A982E() *ConstructorUpdateBotDeleteBusinessMessage_A02A982E {
	return &ConstructorUpdateBotDeleteBusinessMessage_A02A982E{}
}

type ConstructorUpdateBotEditBusinessMessage_07DF587C struct {
	FFlags1          uint32
	FConnectionId2   core.String
	FMessage3        core.Value
	FReplyToMessage4 core.Value
	FQts5            int32
}

func (*ConstructorUpdateBotEditBusinessMessage_07DF587C) TLID() uint32 { return 0x07df587c }
func (*ConstructorUpdateBotEditBusinessMessage_07DF587C) TLName() string {
	return "updateBotEditBusinessMessage"
}
func (*ConstructorUpdateBotEditBusinessMessage_07DF587C) isBoxedUpdate() {}
func NewConstructorUpdateBotEditBusinessMessage_07DF587C() *ConstructorUpdateBotEditBusinessMessage_07DF587C {
	return &ConstructorUpdateBotEditBusinessMessage_07DF587C{}
}

type ConstructorUpdateBotGuestChatQuery_CDD4093D struct {
	FFlags1             uint32
	FQueryId2           int64
	FMessage3           core.Value
	FReferenceMessages4 *[]core.Value
	FQts5               int32
}

func (*ConstructorUpdateBotGuestChatQuery_CDD4093D) TLID() uint32   { return 0xcdd4093d }
func (*ConstructorUpdateBotGuestChatQuery_CDD4093D) TLName() string { return "updateBotGuestChatQuery" }
func (*ConstructorUpdateBotGuestChatQuery_CDD4093D) isBoxedUpdate() {}
func NewConstructorUpdateBotGuestChatQuery_CDD4093D() *ConstructorUpdateBotGuestChatQuery_CDD4093D {
	return &ConstructorUpdateBotGuestChatQuery_CDD4093D{}
}

type ConstructorUpdateBotMenuButton_14B85813 struct {
	FBotId1  int64
	FButton2 core.Value
}

func (*ConstructorUpdateBotMenuButton_14B85813) TLID() uint32   { return 0x14b85813 }
func (*ConstructorUpdateBotMenuButton_14B85813) TLName() string { return "updateBotMenuButton" }
func (*ConstructorUpdateBotMenuButton_14B85813) isBoxedUpdate() {}
func NewConstructorUpdateBotMenuButton_14B85813() *ConstructorUpdateBotMenuButton_14B85813 {
	return &ConstructorUpdateBotMenuButton_14B85813{}
}

type ConstructorUpdateBotMessageReaction_AC21D3CE struct {
	FPeer1         core.Value
	FMsgId2        int32
	FDate3         int32
	FActor4        core.Value
	FOldReactions5 []core.Value
	FNewReactions6 []core.Value
	FQts7          int32
}

func (*ConstructorUpdateBotMessageReaction_AC21D3CE) TLID() uint32 { return 0xac21d3ce }
func (*ConstructorUpdateBotMessageReaction_AC21D3CE) TLName() string {
	return "updateBotMessageReaction"
}
func (*ConstructorUpdateBotMessageReaction_AC21D3CE) isBoxedUpdate() {}
func NewConstructorUpdateBotMessageReaction_AC21D3CE() *ConstructorUpdateBotMessageReaction_AC21D3CE {
	return &ConstructorUpdateBotMessageReaction_AC21D3CE{}
}

type ConstructorUpdateBotMessageReactions_09CB7759 struct {
	FPeer1      core.Value
	FMsgId2     int32
	FDate3      int32
	FReactions4 []core.Value
	FQts5       int32
}

func (*ConstructorUpdateBotMessageReactions_09CB7759) TLID() uint32 { return 0x09cb7759 }
func (*ConstructorUpdateBotMessageReactions_09CB7759) TLName() string {
	return "updateBotMessageReactions"
}
func (*ConstructorUpdateBotMessageReactions_09CB7759) isBoxedUpdate() {}
func NewConstructorUpdateBotMessageReactions_09CB7759() *ConstructorUpdateBotMessageReactions_09CB7759 {
	return &ConstructorUpdateBotMessageReactions_09CB7759{}
}

type ConstructorUpdateBotNewBusinessMessage_9DDB347C struct {
	FFlags1          uint32
	FConnectionId2   core.String
	FMessage3        core.Value
	FReplyToMessage4 core.Value
	FQts5            int32
}

func (*ConstructorUpdateBotNewBusinessMessage_9DDB347C) TLID() uint32 { return 0x9ddb347c }
func (*ConstructorUpdateBotNewBusinessMessage_9DDB347C) TLName() string {
	return "updateBotNewBusinessMessage"
}
func (*ConstructorUpdateBotNewBusinessMessage_9DDB347C) isBoxedUpdate() {}
func NewConstructorUpdateBotNewBusinessMessage_9DDB347C() *ConstructorUpdateBotNewBusinessMessage_9DDB347C {
	return &ConstructorUpdateBotNewBusinessMessage_9DDB347C{}
}

type ConstructorUpdateBotPurchasedPaidMedia_283BD312 struct {
	FUserId1  int64
	FPayload2 core.String
	FQts3     int32
}

func (*ConstructorUpdateBotPurchasedPaidMedia_283BD312) TLID() uint32 { return 0x283bd312 }
func (*ConstructorUpdateBotPurchasedPaidMedia_283BD312) TLName() string {
	return "updateBotPurchasedPaidMedia"
}
func (*ConstructorUpdateBotPurchasedPaidMedia_283BD312) isBoxedUpdate() {}
func NewConstructorUpdateBotPurchasedPaidMedia_283BD312() *ConstructorUpdateBotPurchasedPaidMedia_283BD312 {
	return &ConstructorUpdateBotPurchasedPaidMedia_283BD312{}
}

type ConstructorUpdateBotStarsSubscription_6C0D8E23 struct {
	FFlags1         uint32
	FCanceled2      bool
	FPaymentFailed3 bool
	FRestored4      bool
	FUserId5        int64
	FPayload6       core.Bytes
	FQts7           int32
}

func (*ConstructorUpdateBotStarsSubscription_6C0D8E23) TLID() uint32 { return 0x6c0d8e23 }
func (*ConstructorUpdateBotStarsSubscription_6C0D8E23) TLName() string {
	return "updateBotStarsSubscription"
}
func (*ConstructorUpdateBotStarsSubscription_6C0D8E23) isBoxedUpdate() {}
func NewConstructorUpdateBotStarsSubscription_6C0D8E23() *ConstructorUpdateBotStarsSubscription_6C0D8E23 {
	return &ConstructorUpdateBotStarsSubscription_6C0D8E23{}
}

type ConstructorUpdateBotStopped_C4870A49 struct {
	FUserId1  int64
	FDate2    int32
	FStopped3 core.Value
	FQts4     int32
}

func (*ConstructorUpdateBotStopped_C4870A49) TLID() uint32   { return 0xc4870a49 }
func (*ConstructorUpdateBotStopped_C4870A49) TLName() string { return "updateBotStopped" }
func (*ConstructorUpdateBotStopped_C4870A49) isBoxedUpdate() {}
func NewConstructorUpdateBotStopped_C4870A49() *ConstructorUpdateBotStopped_C4870A49 {
	return &ConstructorUpdateBotStopped_C4870A49{}
}

type ConstructorUpdateBotWidgetCopyQuery_FA89BEF7 struct {
	FFlags1      uint32
	FQueryId2    int64
	FQueryType3  core.Value
	FUserId4     int64
	FData5       core.Bytes
	FWidgetId6   int64
	FWalletCard7 core.Value
}

func (*ConstructorUpdateBotWidgetCopyQuery_FA89BEF7) TLID() uint32 { return 0xfa89bef7 }
func (*ConstructorUpdateBotWidgetCopyQuery_FA89BEF7) TLName() string {
	return "updateBotWidgetCopyQuery"
}
func (*ConstructorUpdateBotWidgetCopyQuery_FA89BEF7) isBoxedUpdate() {}
func NewConstructorUpdateBotWidgetCopyQuery_FA89BEF7() *ConstructorUpdateBotWidgetCopyQuery_FA89BEF7 {
	return &ConstructorUpdateBotWidgetCopyQuery_FA89BEF7{}
}

type ConstructorUpdateBotWidgetQuery_B373FE68 struct {
	FFlags1        uint32
	FQueryId2      int64
	FQueryType3    core.Value
	FUserId4       int64
	FPeer5         core.Value
	FMsgId6        int32
	FChatInstance7 int64
	FChatType8     core.String
	FData9         core.Bytes
	FWidgetId10    *int64
	FWalletCard11  core.Value
}

func (*ConstructorUpdateBotWidgetQuery_B373FE68) TLID() uint32   { return 0xb373fe68 }
func (*ConstructorUpdateBotWidgetQuery_B373FE68) TLName() string { return "updateBotWidgetQuery" }
func (*ConstructorUpdateBotWidgetQuery_B373FE68) isBoxedUpdate() {}
func NewConstructorUpdateBotWidgetQuery_B373FE68() *ConstructorUpdateBotWidgetQuery_B373FE68 {
	return &ConstructorUpdateBotWidgetQuery_B373FE68{}
}

type ConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7 struct {
	FFlags1          uint32
	FQueryId2        int64
	FUserId3         int64
	FConnectionId4   core.String
	FMessage5        core.Value
	FReplyToMessage6 core.Value
	FChatInstance7   int64
	FData8           *core.Bytes
}

func (*ConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7) TLID() uint32 { return 0x1ea2fda7 }
func (*ConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7) TLName() string {
	return "updateBusinessBotCallbackQuery"
}
func (*ConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7) isBoxedUpdate() {}
func NewConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7() *ConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7 {
	return &ConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7{}
}

type ConstructorUpdateChannelMessageForwards_D29A27F4 struct {
	FChannelId1 int64
	FId2        int32
	FForwards3  int32
}

func (*ConstructorUpdateChannelMessageForwards_D29A27F4) TLID() uint32 { return 0xd29a27f4 }
func (*ConstructorUpdateChannelMessageForwards_D29A27F4) TLName() string {
	return "updateChannelMessageForwards"
}
func (*ConstructorUpdateChannelMessageForwards_D29A27F4) isBoxedUpdate() {}
func NewConstructorUpdateChannelMessageForwards_D29A27F4() *ConstructorUpdateChannelMessageForwards_D29A27F4 {
	return &ConstructorUpdateChannelMessageForwards_D29A27F4{}
}

type ConstructorUpdateChannelParticipant_985D3ABB struct {
	FFlags1           uint32
	FViaChatlist2     bool
	FChannelId3       int64
	FDate4            int32
	FActorId5         int64
	FUserId6          int64
	FPrevParticipant7 core.Value
	FNewParticipant8  core.Value
	FInvite9          core.Value
	FQts10            int32
}

func (*ConstructorUpdateChannelParticipant_985D3ABB) TLID() uint32 { return 0x985d3abb }
func (*ConstructorUpdateChannelParticipant_985D3ABB) TLName() string {
	return "updateChannelParticipant"
}
func (*ConstructorUpdateChannelParticipant_985D3ABB) isBoxedUpdate() {}
func NewConstructorUpdateChannelParticipant_985D3ABB() *ConstructorUpdateChannelParticipant_985D3ABB {
	return &ConstructorUpdateChannelParticipant_985D3ABB{}
}

type ConstructorUpdateChannelUserTyping_8C88C923 struct {
	FFlags1     uint32
	FChannelId2 int64
	FTopMsgId3  *int32
	FFromId4    core.Value
	FAction5    core.Value
}

func (*ConstructorUpdateChannelUserTyping_8C88C923) TLID() uint32   { return 0x8c88c923 }
func (*ConstructorUpdateChannelUserTyping_8C88C923) TLName() string { return "updateChannelUserTyping" }
func (*ConstructorUpdateChannelUserTyping_8C88C923) isBoxedUpdate() {}
func NewConstructorUpdateChannelUserTyping_8C88C923() *ConstructorUpdateChannelUserTyping_8C88C923 {
	return &ConstructorUpdateChannelUserTyping_8C88C923{}
}

type ConstructorUpdateChannelViewForumAsMessages_07B68920 struct {
	FChannelId1 int64
	FEnabled2   core.Value
}

func (*ConstructorUpdateChannelViewForumAsMessages_07B68920) TLID() uint32 { return 0x07b68920 }
func (*ConstructorUpdateChannelViewForumAsMessages_07B68920) TLName() string {
	return "updateChannelViewForumAsMessages"
}
func (*ConstructorUpdateChannelViewForumAsMessages_07B68920) isBoxedUpdate() {}
func NewConstructorUpdateChannelViewForumAsMessages_07B68920() *ConstructorUpdateChannelViewForumAsMessages_07B68920 {
	return &ConstructorUpdateChannelViewForumAsMessages_07B68920{}
}

type ConstructorUpdateChat_F89A6A4E struct {
	FChatId1 int64
}

func (*ConstructorUpdateChat_F89A6A4E) TLID() uint32   { return 0xf89a6a4e }
func (*ConstructorUpdateChat_F89A6A4E) TLName() string { return "updateChat" }
func (*ConstructorUpdateChat_F89A6A4E) isBoxedUpdate() {}
func NewConstructorUpdateChat_F89A6A4E() *ConstructorUpdateChat_F89A6A4E {
	return &ConstructorUpdateChat_F89A6A4E{}
}

type ConstructorUpdateChatParticipant_D087663A struct {
	FFlags1           uint32
	FChatId2          int64
	FDate3            int32
	FActorId4         int64
	FUserId5          int64
	FPrevParticipant6 core.Value
	FNewParticipant7  core.Value
	FInvite8          core.Value
	FQts9             int32
}

func (*ConstructorUpdateChatParticipant_D087663A) TLID() uint32   { return 0xd087663a }
func (*ConstructorUpdateChatParticipant_D087663A) TLName() string { return "updateChatParticipant" }
func (*ConstructorUpdateChatParticipant_D087663A) isBoxedUpdate() {}
func NewConstructorUpdateChatParticipant_D087663A() *ConstructorUpdateChatParticipant_D087663A {
	return &ConstructorUpdateChatParticipant_D087663A{}
}

type ConstructorUpdateChatParticipantRank_BD8367B9 struct {
	FChatId1  int64
	FUserId2  int64
	FRank3    core.String
	FVersion4 int32
}

func (*ConstructorUpdateChatParticipantRank_BD8367B9) TLID() uint32 { return 0xbd8367b9 }
func (*ConstructorUpdateChatParticipantRank_BD8367B9) TLName() string {
	return "updateChatParticipantRank"
}
func (*ConstructorUpdateChatParticipantRank_BD8367B9) isBoxedUpdate() {}
func NewConstructorUpdateChatParticipantRank_BD8367B9() *ConstructorUpdateChatParticipantRank_BD8367B9 {
	return &ConstructorUpdateChatParticipantRank_BD8367B9{}
}

type ConstructorUpdateDeleteEphemeralMessages_56DBFCF8 struct {
	FPeer1 core.Value
	FIds2  []int32
}

func (*ConstructorUpdateDeleteEphemeralMessages_56DBFCF8) TLID() uint32 { return 0x56dbfcf8 }
func (*ConstructorUpdateDeleteEphemeralMessages_56DBFCF8) TLName() string {
	return "updateDeleteEphemeralMessages"
}
func (*ConstructorUpdateDeleteEphemeralMessages_56DBFCF8) isBoxedUpdate() {}
func NewConstructorUpdateDeleteEphemeralMessages_56DBFCF8() *ConstructorUpdateDeleteEphemeralMessages_56DBFCF8 {
	return &ConstructorUpdateDeleteEphemeralMessages_56DBFCF8{}
}

type ConstructorUpdateDeleteGroupCallMessages_3E85E92C struct {
	FCall1     core.Value
	FMessages2 []int32
}

func (*ConstructorUpdateDeleteGroupCallMessages_3E85E92C) TLID() uint32 { return 0x3e85e92c }
func (*ConstructorUpdateDeleteGroupCallMessages_3E85E92C) TLName() string {
	return "updateDeleteGroupCallMessages"
}
func (*ConstructorUpdateDeleteGroupCallMessages_3E85E92C) isBoxedUpdate() {}
func NewConstructorUpdateDeleteGroupCallMessages_3E85E92C() *ConstructorUpdateDeleteGroupCallMessages_3E85E92C {
	return &ConstructorUpdateDeleteGroupCallMessages_3E85E92C{}
}

type ConstructorUpdateDeleteQuickReply_53E6F1EC struct {
	FShortcutId1 int32
}

func (*ConstructorUpdateDeleteQuickReply_53E6F1EC) TLID() uint32   { return 0x53e6f1ec }
func (*ConstructorUpdateDeleteQuickReply_53E6F1EC) TLName() string { return "updateDeleteQuickReply" }
func (*ConstructorUpdateDeleteQuickReply_53E6F1EC) isBoxedUpdate() {}
func NewConstructorUpdateDeleteQuickReply_53E6F1EC() *ConstructorUpdateDeleteQuickReply_53E6F1EC {
	return &ConstructorUpdateDeleteQuickReply_53E6F1EC{}
}

type ConstructorUpdateDeleteQuickReplyMessages_566FE7CD struct {
	FShortcutId1 int32
	FMessages2   []int32
}

func (*ConstructorUpdateDeleteQuickReplyMessages_566FE7CD) TLID() uint32 { return 0x566fe7cd }
func (*ConstructorUpdateDeleteQuickReplyMessages_566FE7CD) TLName() string {
	return "updateDeleteQuickReplyMessages"
}
func (*ConstructorUpdateDeleteQuickReplyMessages_566FE7CD) isBoxedUpdate() {}
func NewConstructorUpdateDeleteQuickReplyMessages_566FE7CD() *ConstructorUpdateDeleteQuickReplyMessages_566FE7CD {
	return &ConstructorUpdateDeleteQuickReplyMessages_566FE7CD{}
}

type ConstructorUpdateDialogFilter_26FFDE7D struct {
	FFlags1  uint32
	FId2     int32
	FFilter3 core.Value
}

func (*ConstructorUpdateDialogFilter_26FFDE7D) TLID() uint32   { return 0x26ffde7d }
func (*ConstructorUpdateDialogFilter_26FFDE7D) TLName() string { return "updateDialogFilter" }
func (*ConstructorUpdateDialogFilter_26FFDE7D) isBoxedUpdate() {}
func NewConstructorUpdateDialogFilter_26FFDE7D() *ConstructorUpdateDialogFilter_26FFDE7D {
	return &ConstructorUpdateDialogFilter_26FFDE7D{}
}

type ConstructorUpdateDialogFilterOrder_A5D72105 struct {
	FOrder1 []int32
}

func (*ConstructorUpdateDialogFilterOrder_A5D72105) TLID() uint32   { return 0xa5d72105 }
func (*ConstructorUpdateDialogFilterOrder_A5D72105) TLName() string { return "updateDialogFilterOrder" }
func (*ConstructorUpdateDialogFilterOrder_A5D72105) isBoxedUpdate() {}
func NewConstructorUpdateDialogFilterOrder_A5D72105() *ConstructorUpdateDialogFilterOrder_A5D72105 {
	return &ConstructorUpdateDialogFilterOrder_A5D72105{}
}

type ConstructorUpdateDialogFilters_3504914F struct {
}

func (*ConstructorUpdateDialogFilters_3504914F) TLID() uint32   { return 0x3504914f }
func (*ConstructorUpdateDialogFilters_3504914F) TLName() string { return "updateDialogFilters" }
func (*ConstructorUpdateDialogFilters_3504914F) isBoxedUpdate() {}
func NewConstructorUpdateDialogFilters_3504914F() *ConstructorUpdateDialogFilters_3504914F {
	return &ConstructorUpdateDialogFilters_3504914F{}
}

type ConstructorUpdateEditEphemeralMessage_4BBB8F01 struct {
	FMessage1 core.Value
}

func (*ConstructorUpdateEditEphemeralMessage_4BBB8F01) TLID() uint32 { return 0x4bbb8f01 }
func (*ConstructorUpdateEditEphemeralMessage_4BBB8F01) TLName() string {
	return "updateEditEphemeralMessage"
}
func (*ConstructorUpdateEditEphemeralMessage_4BBB8F01) isBoxedUpdate() {}
func NewConstructorUpdateEditEphemeralMessage_4BBB8F01() *ConstructorUpdateEditEphemeralMessage_4BBB8F01 {
	return &ConstructorUpdateEditEphemeralMessage_4BBB8F01{}
}

type ConstructorUpdateEditForumTopic_2366665C struct {
	FFlags1       uint32
	FPeer2        core.Value
	FTopicId3     int32
	FTitle4       *core.String
	FIconEmojiId5 *int64
	FClosed6      core.Value
	FHidden7      core.Value
}

func (*ConstructorUpdateEditForumTopic_2366665C) TLID() uint32   { return 0x2366665c }
func (*ConstructorUpdateEditForumTopic_2366665C) TLName() string { return "updateEditForumTopic" }
func (*ConstructorUpdateEditForumTopic_2366665C) isBoxedUpdate() {}
func NewConstructorUpdateEditForumTopic_2366665C() *ConstructorUpdateEditForumTopic_2366665C {
	return &ConstructorUpdateEditForumTopic_2366665C{}
}

type ConstructorUpdateEmojiGameInfo_FB9C547A struct {
	FInfo1 core.Value
}

func (*ConstructorUpdateEmojiGameInfo_FB9C547A) TLID() uint32   { return 0xfb9c547a }
func (*ConstructorUpdateEmojiGameInfo_FB9C547A) TLName() string { return "updateEmojiGameInfo" }
func (*ConstructorUpdateEmojiGameInfo_FB9C547A) isBoxedUpdate() {}
func NewConstructorUpdateEmojiGameInfo_FB9C547A() *ConstructorUpdateEmojiGameInfo_FB9C547A {
	return &ConstructorUpdateEmojiGameInfo_FB9C547A{}
}

type ConstructorUpdateEphemeralBotCallbackQuery_7C1079D6 struct {
	FFlags1        uint32
	FQueryId2      int64
	FUserId3       int64
	FPeer4         core.Value
	FMsgId5        int32
	FData6         core.Bytes
	FChatInstance7 *int64
	FMessage8      core.Value
}

func (*ConstructorUpdateEphemeralBotCallbackQuery_7C1079D6) TLID() uint32 { return 0x7c1079d6 }
func (*ConstructorUpdateEphemeralBotCallbackQuery_7C1079D6) TLName() string {
	return "updateEphemeralBotCallbackQuery"
}
func (*ConstructorUpdateEphemeralBotCallbackQuery_7C1079D6) isBoxedUpdate() {}
func NewConstructorUpdateEphemeralBotCallbackQuery_7C1079D6() *ConstructorUpdateEphemeralBotCallbackQuery_7C1079D6 {
	return &ConstructorUpdateEphemeralBotCallbackQuery_7C1079D6{}
}

type ConstructorUpdateGroupCall_9D2216E0 struct {
	FFlags1     uint32
	FLiveStory2 bool
	FPeer3      core.Value
	FCall4      core.Value
}

func (*ConstructorUpdateGroupCall_9D2216E0) TLID() uint32   { return 0x9d2216e0 }
func (*ConstructorUpdateGroupCall_9D2216E0) TLName() string { return "updateGroupCall" }
func (*ConstructorUpdateGroupCall_9D2216E0) isBoxedUpdate() {}
func NewConstructorUpdateGroupCall_9D2216E0() *ConstructorUpdateGroupCall_9D2216E0 {
	return &ConstructorUpdateGroupCall_9D2216E0{}
}

type ConstructorUpdateGroupCallChainBlocks_A477288F struct {
	FCall1       core.Value
	FSubChainId2 int32
	FBlocks3     []core.Bytes
	FNextOffset4 int32
}

func (*ConstructorUpdateGroupCallChainBlocks_A477288F) TLID() uint32 { return 0xa477288f }
func (*ConstructorUpdateGroupCallChainBlocks_A477288F) TLName() string {
	return "updateGroupCallChainBlocks"
}
func (*ConstructorUpdateGroupCallChainBlocks_A477288F) isBoxedUpdate() {}
func NewConstructorUpdateGroupCallChainBlocks_A477288F() *ConstructorUpdateGroupCallChainBlocks_A477288F {
	return &ConstructorUpdateGroupCallChainBlocks_A477288F{}
}

type ConstructorUpdateGroupCallConnection_0B783982 struct {
	FFlags1        uint32
	FPresentation2 bool
	FParams3       core.Value
}

func (*ConstructorUpdateGroupCallConnection_0B783982) TLID() uint32 { return 0x0b783982 }
func (*ConstructorUpdateGroupCallConnection_0B783982) TLName() string {
	return "updateGroupCallConnection"
}
func (*ConstructorUpdateGroupCallConnection_0B783982) isBoxedUpdate() {}
func NewConstructorUpdateGroupCallConnection_0B783982() *ConstructorUpdateGroupCallConnection_0B783982 {
	return &ConstructorUpdateGroupCallConnection_0B783982{}
}

type ConstructorUpdateGroupCallEncryptedMessage_C957A766 struct {
	FCall1             core.Value
	FFromId2           core.Value
	FEncryptedMessage3 core.Bytes
}

func (*ConstructorUpdateGroupCallEncryptedMessage_C957A766) TLID() uint32 { return 0xc957a766 }
func (*ConstructorUpdateGroupCallEncryptedMessage_C957A766) TLName() string {
	return "updateGroupCallEncryptedMessage"
}
func (*ConstructorUpdateGroupCallEncryptedMessage_C957A766) isBoxedUpdate() {}
func NewConstructorUpdateGroupCallEncryptedMessage_C957A766() *ConstructorUpdateGroupCallEncryptedMessage_C957A766 {
	return &ConstructorUpdateGroupCallEncryptedMessage_C957A766{}
}

type ConstructorUpdateGroupCallMessage_D8326F0D struct {
	FCall1    core.Value
	FMessage2 core.Value
}

func (*ConstructorUpdateGroupCallMessage_D8326F0D) TLID() uint32   { return 0xd8326f0d }
func (*ConstructorUpdateGroupCallMessage_D8326F0D) TLName() string { return "updateGroupCallMessage" }
func (*ConstructorUpdateGroupCallMessage_D8326F0D) isBoxedUpdate() {}
func NewConstructorUpdateGroupCallMessage_D8326F0D() *ConstructorUpdateGroupCallMessage_D8326F0D {
	return &ConstructorUpdateGroupCallMessage_D8326F0D{}
}

type ConstructorUpdateGroupCallParticipants_F2EBDB4E struct {
	FCall1         core.Value
	FParticipants2 []core.Value
	FVersion3      int32
}

func (*ConstructorUpdateGroupCallParticipants_F2EBDB4E) TLID() uint32 { return 0xf2ebdb4e }
func (*ConstructorUpdateGroupCallParticipants_F2EBDB4E) TLName() string {
	return "updateGroupCallParticipants"
}
func (*ConstructorUpdateGroupCallParticipants_F2EBDB4E) isBoxedUpdate() {}
func NewConstructorUpdateGroupCallParticipants_F2EBDB4E() *ConstructorUpdateGroupCallParticipants_F2EBDB4E {
	return &ConstructorUpdateGroupCallParticipants_F2EBDB4E{}
}

type ConstructorUpdateInlineBotWidgetQuery_A5F07E08 struct {
	FFlags1           uint32
	FQueryId2         int64
	FQueryType3       core.Value
	FUserId4          int64
	FInlineMessageId5 core.Value
	FChatInstance6    int64
	FChatType7        core.String
	FData8            core.Bytes
	FWidgetId9        *int64
	FWalletCard10     core.Value
}

func (*ConstructorUpdateInlineBotWidgetQuery_A5F07E08) TLID() uint32 { return 0xa5f07e08 }
func (*ConstructorUpdateInlineBotWidgetQuery_A5F07E08) TLName() string {
	return "updateInlineBotWidgetQuery"
}
func (*ConstructorUpdateInlineBotWidgetQuery_A5F07E08) isBoxedUpdate() {}
func NewConstructorUpdateInlineBotWidgetQuery_A5F07E08() *ConstructorUpdateInlineBotWidgetQuery_A5F07E08 {
	return &ConstructorUpdateInlineBotWidgetQuery_A5F07E08{}
}

type ConstructorUpdateJoinChatWebViewDecision_BDAC7E70 struct {
	FPeer1    core.Value
	FQueryId2 int64
	FResult3  core.Value
}

func (*ConstructorUpdateJoinChatWebViewDecision_BDAC7E70) TLID() uint32 { return 0xbdac7e70 }
func (*ConstructorUpdateJoinChatWebViewDecision_BDAC7E70) TLName() string {
	return "updateJoinChatWebViewDecision"
}
func (*ConstructorUpdateJoinChatWebViewDecision_BDAC7E70) isBoxedUpdate() {}
func NewConstructorUpdateJoinChatWebViewDecision_BDAC7E70() *ConstructorUpdateJoinChatWebViewDecision_BDAC7E70 {
	return &ConstructorUpdateJoinChatWebViewDecision_BDAC7E70{}
}

type ConstructorUpdateManagedBot_4880ED9A struct {
	FUserId1 int64
	FBotId2  int64
	FQts3    int32
}

func (*ConstructorUpdateManagedBot_4880ED9A) TLID() uint32   { return 0x4880ed9a }
func (*ConstructorUpdateManagedBot_4880ED9A) TLName() string { return "updateManagedBot" }
func (*ConstructorUpdateManagedBot_4880ED9A) isBoxedUpdate() {}
func NewConstructorUpdateManagedBot_4880ED9A() *ConstructorUpdateManagedBot_4880ED9A {
	return &ConstructorUpdateManagedBot_4880ED9A{}
}

type ConstructorUpdateMessageExtendedMedia_D5A41724 struct {
	FPeer1          core.Value
	FMsgId2         int32
	FExtendedMedia3 []core.Value
}

func (*ConstructorUpdateMessageExtendedMedia_D5A41724) TLID() uint32 { return 0xd5a41724 }
func (*ConstructorUpdateMessageExtendedMedia_D5A41724) TLName() string {
	return "updateMessageExtendedMedia"
}
func (*ConstructorUpdateMessageExtendedMedia_D5A41724) isBoxedUpdate() {}
func NewConstructorUpdateMessageExtendedMedia_D5A41724() *ConstructorUpdateMessageExtendedMedia_D5A41724 {
	return &ConstructorUpdateMessageExtendedMedia_D5A41724{}
}

type ConstructorUpdateMessageReactions_1E297BFA struct {
	FFlags1       uint32
	FPeer2        core.Value
	FMsgId3       int32
	FTopMsgId4    *int32
	FSavedPeerId5 core.Value
	FReactions6   core.Value
}

func (*ConstructorUpdateMessageReactions_1E297BFA) TLID() uint32   { return 0x1e297bfa }
func (*ConstructorUpdateMessageReactions_1E297BFA) TLName() string { return "updateMessageReactions" }
func (*ConstructorUpdateMessageReactions_1E297BFA) isBoxedUpdate() {}
func NewConstructorUpdateMessageReactions_1E297BFA() *ConstructorUpdateMessageReactions_1E297BFA {
	return &ConstructorUpdateMessageReactions_1E297BFA{}
}

type ConstructorUpdateMessageWidgetData_BBB078DD struct {
	FFlags1          uint32
	FPeer2           core.Value
	FMsgId3          int32
	FPublicData4     *core.String
	FPublicDataHash5 *int64
	FChatData6       *core.String
	FPts7            int32
	FPtsCount8       int32
}

func (*ConstructorUpdateMessageWidgetData_BBB078DD) TLID() uint32   { return 0xbbb078dd }
func (*ConstructorUpdateMessageWidgetData_BBB078DD) TLName() string { return "updateMessageWidgetData" }
func (*ConstructorUpdateMessageWidgetData_BBB078DD) isBoxedUpdate() {}
func NewConstructorUpdateMessageWidgetData_BBB078DD() *ConstructorUpdateMessageWidgetData_BBB078DD {
	return &ConstructorUpdateMessageWidgetData_BBB078DD{}
}

type ConstructorUpdateMonoForumNoPaidException_9F812B08 struct {
	FFlags1       uint32
	FException2   bool
	FChannelId3   int64
	FSavedPeerId4 core.Value
}

func (*ConstructorUpdateMonoForumNoPaidException_9F812B08) TLID() uint32 { return 0x9f812b08 }
func (*ConstructorUpdateMonoForumNoPaidException_9F812B08) TLName() string {
	return "updateMonoForumNoPaidException"
}
func (*ConstructorUpdateMonoForumNoPaidException_9F812B08) isBoxedUpdate() {}
func NewConstructorUpdateMonoForumNoPaidException_9F812B08() *ConstructorUpdateMonoForumNoPaidException_9F812B08 {
	return &ConstructorUpdateMonoForumNoPaidException_9F812B08{}
}

type ConstructorUpdateMoveStickerSetToTop_86FCCF85 struct {
	FFlags1      uint32
	FMasks2      bool
	FEmojis3     bool
	FStickerset4 int64
}

func (*ConstructorUpdateMoveStickerSetToTop_86FCCF85) TLID() uint32 { return 0x86fccf85 }
func (*ConstructorUpdateMoveStickerSetToTop_86FCCF85) TLName() string {
	return "updateMoveStickerSetToTop"
}
func (*ConstructorUpdateMoveStickerSetToTop_86FCCF85) isBoxedUpdate() {}
func NewConstructorUpdateMoveStickerSetToTop_86FCCF85() *ConstructorUpdateMoveStickerSetToTop_86FCCF85 {
	return &ConstructorUpdateMoveStickerSetToTop_86FCCF85{}
}

type ConstructorUpdateNewBotConnection_B22083A6 struct {
	FFlags1     uint32
	FConfirmed2 bool
	FBotId3     int64
	FDate4      *int32
	FDevice5    *core.String
	FLocation6  *core.String
}

func (*ConstructorUpdateNewBotConnection_B22083A6) TLID() uint32   { return 0xb22083a6 }
func (*ConstructorUpdateNewBotConnection_B22083A6) TLName() string { return "updateNewBotConnection" }
func (*ConstructorUpdateNewBotConnection_B22083A6) isBoxedUpdate() {}
func NewConstructorUpdateNewBotConnection_B22083A6() *ConstructorUpdateNewBotConnection_B22083A6 {
	return &ConstructorUpdateNewBotConnection_B22083A6{}
}

type ConstructorUpdateNewEphemeralMessage_20BCBBA1 struct {
	FMessage1 core.Value
}

func (*ConstructorUpdateNewEphemeralMessage_20BCBBA1) TLID() uint32 { return 0x20bcbba1 }
func (*ConstructorUpdateNewEphemeralMessage_20BCBBA1) TLName() string {
	return "updateNewEphemeralMessage"
}
func (*ConstructorUpdateNewEphemeralMessage_20BCBBA1) isBoxedUpdate() {}
func NewConstructorUpdateNewEphemeralMessage_20BCBBA1() *ConstructorUpdateNewEphemeralMessage_20BCBBA1 {
	return &ConstructorUpdateNewEphemeralMessage_20BCBBA1{}
}

type ConstructorUpdateNewQuickReply_F53DA717 struct {
	FQuickReply1 core.Value
}

func (*ConstructorUpdateNewQuickReply_F53DA717) TLID() uint32   { return 0xf53da717 }
func (*ConstructorUpdateNewQuickReply_F53DA717) TLName() string { return "updateNewQuickReply" }
func (*ConstructorUpdateNewQuickReply_F53DA717) isBoxedUpdate() {}
func NewConstructorUpdateNewQuickReply_F53DA717() *ConstructorUpdateNewQuickReply_F53DA717 {
	return &ConstructorUpdateNewQuickReply_F53DA717{}
}

type ConstructorUpdateNewStoryReaction_1824E40B struct {
	FStoryId1  int32
	FPeer2     core.Value
	FReaction3 core.Value
}

func (*ConstructorUpdateNewStoryReaction_1824E40B) TLID() uint32   { return 0x1824e40b }
func (*ConstructorUpdateNewStoryReaction_1824E40B) TLName() string { return "updateNewStoryReaction" }
func (*ConstructorUpdateNewStoryReaction_1824E40B) isBoxedUpdate() {}
func NewConstructorUpdateNewStoryReaction_1824E40B() *ConstructorUpdateNewStoryReaction_1824E40B {
	return &ConstructorUpdateNewStoryReaction_1824E40B{}
}

type ConstructorUpdatePaidReactionPrivacy_8B725FCE struct {
	FPrivate1 core.Value
}

func (*ConstructorUpdatePaidReactionPrivacy_8B725FCE) TLID() uint32 { return 0x8b725fce }
func (*ConstructorUpdatePaidReactionPrivacy_8B725FCE) TLName() string {
	return "updatePaidReactionPrivacy"
}
func (*ConstructorUpdatePaidReactionPrivacy_8B725FCE) isBoxedUpdate() {}
func NewConstructorUpdatePaidReactionPrivacy_8B725FCE() *ConstructorUpdatePaidReactionPrivacy_8B725FCE {
	return &ConstructorUpdatePaidReactionPrivacy_8B725FCE{}
}

type ConstructorUpdatePeerBlocked_EBE07752 struct {
	FFlags1                uint32
	FBlocked2              bool
	FBlockedMyStoriesFrom3 bool
	FPeerId4               core.Value
}

func (*ConstructorUpdatePeerBlocked_EBE07752) TLID() uint32   { return 0xebe07752 }
func (*ConstructorUpdatePeerBlocked_EBE07752) TLName() string { return "updatePeerBlocked" }
func (*ConstructorUpdatePeerBlocked_EBE07752) isBoxedUpdate() {}
func NewConstructorUpdatePeerBlocked_EBE07752() *ConstructorUpdatePeerBlocked_EBE07752 {
	return &ConstructorUpdatePeerBlocked_EBE07752{}
}

type ConstructorUpdatePeerHistoryTTL_BB9BB9A5 struct {
	FFlags1     uint32
	FPeer2      core.Value
	FTtlPeriod3 *int32
}

func (*ConstructorUpdatePeerHistoryTTL_BB9BB9A5) TLID() uint32   { return 0xbb9bb9a5 }
func (*ConstructorUpdatePeerHistoryTTL_BB9BB9A5) TLName() string { return "updatePeerHistoryTTL" }
func (*ConstructorUpdatePeerHistoryTTL_BB9BB9A5) isBoxedUpdate() {}
func NewConstructorUpdatePeerHistoryTTL_BB9BB9A5() *ConstructorUpdatePeerHistoryTTL_BB9BB9A5 {
	return &ConstructorUpdatePeerHistoryTTL_BB9BB9A5{}
}

type ConstructorUpdatePeerWallpaper_AE3F101D struct {
	FFlags1               uint32
	FWallpaperOverridden2 bool
	FPeer3                core.Value
	FWallpaper4           core.Value
}

func (*ConstructorUpdatePeerWallpaper_AE3F101D) TLID() uint32   { return 0xae3f101d }
func (*ConstructorUpdatePeerWallpaper_AE3F101D) TLName() string { return "updatePeerWallpaper" }
func (*ConstructorUpdatePeerWallpaper_AE3F101D) isBoxedUpdate() {}
func NewConstructorUpdatePeerWallpaper_AE3F101D() *ConstructorUpdatePeerWallpaper_AE3F101D {
	return &ConstructorUpdatePeerWallpaper_AE3F101D{}
}

type ConstructorUpdatePendingJoinRequests_7063C3DB struct {
	FPeer1             core.Value
	FRequestsPending2  int32
	FRecentRequesters3 []int64
}

func (*ConstructorUpdatePendingJoinRequests_7063C3DB) TLID() uint32 { return 0x7063c3db }
func (*ConstructorUpdatePendingJoinRequests_7063C3DB) TLName() string {
	return "updatePendingJoinRequests"
}
func (*ConstructorUpdatePendingJoinRequests_7063C3DB) isBoxedUpdate() {}
func NewConstructorUpdatePendingJoinRequests_7063C3DB() *ConstructorUpdatePendingJoinRequests_7063C3DB {
	return &ConstructorUpdatePendingJoinRequests_7063C3DB{}
}

type ConstructorUpdatePhoneCallSignalingData_2661BF09 struct {
	FPhoneCallId1 int64
	FData2        core.Bytes
}

func (*ConstructorUpdatePhoneCallSignalingData_2661BF09) TLID() uint32 { return 0x2661bf09 }
func (*ConstructorUpdatePhoneCallSignalingData_2661BF09) TLName() string {
	return "updatePhoneCallSignalingData"
}
func (*ConstructorUpdatePhoneCallSignalingData_2661BF09) isBoxedUpdate() {}
func NewConstructorUpdatePhoneCallSignalingData_2661BF09() *ConstructorUpdatePhoneCallSignalingData_2661BF09 {
	return &ConstructorUpdatePhoneCallSignalingData_2661BF09{}
}

type ConstructorUpdatePinnedChannelMessages_5BB98608 struct {
	FFlags1     uint32
	FPinned2    bool
	FChannelId3 int64
	FMessages4  []int32
	FPts5       int32
	FPtsCount6  int32
}

func (*ConstructorUpdatePinnedChannelMessages_5BB98608) TLID() uint32 { return 0x5bb98608 }
func (*ConstructorUpdatePinnedChannelMessages_5BB98608) TLName() string {
	return "updatePinnedChannelMessages"
}
func (*ConstructorUpdatePinnedChannelMessages_5BB98608) isBoxedUpdate() {}
func NewConstructorUpdatePinnedChannelMessages_5BB98608() *ConstructorUpdatePinnedChannelMessages_5BB98608 {
	return &ConstructorUpdatePinnedChannelMessages_5BB98608{}
}

type ConstructorUpdatePinnedForumTopic_683B2C52 struct {
	FFlags1   uint32
	FPinned2  bool
	FPeer3    core.Value
	FTopicId4 int32
}

func (*ConstructorUpdatePinnedForumTopic_683B2C52) TLID() uint32   { return 0x683b2c52 }
func (*ConstructorUpdatePinnedForumTopic_683B2C52) TLName() string { return "updatePinnedForumTopic" }
func (*ConstructorUpdatePinnedForumTopic_683B2C52) isBoxedUpdate() {}
func NewConstructorUpdatePinnedForumTopic_683B2C52() *ConstructorUpdatePinnedForumTopic_683B2C52 {
	return &ConstructorUpdatePinnedForumTopic_683B2C52{}
}

type ConstructorUpdatePinnedForumTopics_DEF143D0 struct {
	FFlags1 uint32
	FPeer2  core.Value
	FOrder3 *[]int32
}

func (*ConstructorUpdatePinnedForumTopics_DEF143D0) TLID() uint32   { return 0xdef143d0 }
func (*ConstructorUpdatePinnedForumTopics_DEF143D0) TLName() string { return "updatePinnedForumTopics" }
func (*ConstructorUpdatePinnedForumTopics_DEF143D0) isBoxedUpdate() {}
func NewConstructorUpdatePinnedForumTopics_DEF143D0() *ConstructorUpdatePinnedForumTopics_DEF143D0 {
	return &ConstructorUpdatePinnedForumTopics_DEF143D0{}
}

type ConstructorUpdatePinnedMessages_ED85EAB5 struct {
	FFlags1    uint32
	FPinned2   bool
	FPeer3     core.Value
	FMessages4 []int32
	FPts5      int32
	FPtsCount6 int32
}

func (*ConstructorUpdatePinnedMessages_ED85EAB5) TLID() uint32   { return 0xed85eab5 }
func (*ConstructorUpdatePinnedMessages_ED85EAB5) TLName() string { return "updatePinnedMessages" }
func (*ConstructorUpdatePinnedMessages_ED85EAB5) isBoxedUpdate() {}
func NewConstructorUpdatePinnedMessages_ED85EAB5() *ConstructorUpdatePinnedMessages_ED85EAB5 {
	return &ConstructorUpdatePinnedMessages_ED85EAB5{}
}

type ConstructorUpdatePinnedSavedDialogs_686C85A6 struct {
	FFlags1 uint32
	FOrder2 *[]core.Value
}

func (*ConstructorUpdatePinnedSavedDialogs_686C85A6) TLID() uint32 { return 0x686c85a6 }
func (*ConstructorUpdatePinnedSavedDialogs_686C85A6) TLName() string {
	return "updatePinnedSavedDialogs"
}
func (*ConstructorUpdatePinnedSavedDialogs_686C85A6) isBoxedUpdate() {}
func NewConstructorUpdatePinnedSavedDialogs_686C85A6() *ConstructorUpdatePinnedSavedDialogs_686C85A6 {
	return &ConstructorUpdatePinnedSavedDialogs_686C85A6{}
}

type ConstructorUpdateQuickReplies_F9470AB2 struct {
	FQuickReplies1 []core.Value
}

func (*ConstructorUpdateQuickReplies_F9470AB2) TLID() uint32   { return 0xf9470ab2 }
func (*ConstructorUpdateQuickReplies_F9470AB2) TLName() string { return "updateQuickReplies" }
func (*ConstructorUpdateQuickReplies_F9470AB2) isBoxedUpdate() {}
func NewConstructorUpdateQuickReplies_F9470AB2() *ConstructorUpdateQuickReplies_F9470AB2 {
	return &ConstructorUpdateQuickReplies_F9470AB2{}
}

type ConstructorUpdateQuickReplyMessage_3E050D0F struct {
	FMessage1 core.Value
}

func (*ConstructorUpdateQuickReplyMessage_3E050D0F) TLID() uint32   { return 0x3e050d0f }
func (*ConstructorUpdateQuickReplyMessage_3E050D0F) TLName() string { return "updateQuickReplyMessage" }
func (*ConstructorUpdateQuickReplyMessage_3E050D0F) isBoxedUpdate() {}
func NewConstructorUpdateQuickReplyMessage_3E050D0F() *ConstructorUpdateQuickReplyMessage_3E050D0F {
	return &ConstructorUpdateQuickReplyMessage_3E050D0F{}
}

type ConstructorUpdateReadChannelDiscussionInbox_D6B19546 struct {
	FFlags1         uint32
	FChannelId2     int64
	FTopMsgId3      int32
	FReadMaxId4     int32
	FBroadcastId5   *int64
	FBroadcastPost6 *int32
}

func (*ConstructorUpdateReadChannelDiscussionInbox_D6B19546) TLID() uint32 { return 0xd6b19546 }
func (*ConstructorUpdateReadChannelDiscussionInbox_D6B19546) TLName() string {
	return "updateReadChannelDiscussionInbox"
}
func (*ConstructorUpdateReadChannelDiscussionInbox_D6B19546) isBoxedUpdate() {}
func NewConstructorUpdateReadChannelDiscussionInbox_D6B19546() *ConstructorUpdateReadChannelDiscussionInbox_D6B19546 {
	return &ConstructorUpdateReadChannelDiscussionInbox_D6B19546{}
}

type ConstructorUpdateReadChannelDiscussionOutbox_695C9E7C struct {
	FChannelId1 int64
	FTopMsgId2  int32
	FReadMaxId3 int32
}

func (*ConstructorUpdateReadChannelDiscussionOutbox_695C9E7C) TLID() uint32 { return 0x695c9e7c }
func (*ConstructorUpdateReadChannelDiscussionOutbox_695C9E7C) TLName() string {
	return "updateReadChannelDiscussionOutbox"
}
func (*ConstructorUpdateReadChannelDiscussionOutbox_695C9E7C) isBoxedUpdate() {}
func NewConstructorUpdateReadChannelDiscussionOutbox_695C9E7C() *ConstructorUpdateReadChannelDiscussionOutbox_695C9E7C {
	return &ConstructorUpdateReadChannelDiscussionOutbox_695C9E7C{}
}

type ConstructorUpdateReadFeaturedEmojiStickers_FB4C496C struct {
}

func (*ConstructorUpdateReadFeaturedEmojiStickers_FB4C496C) TLID() uint32 { return 0xfb4c496c }
func (*ConstructorUpdateReadFeaturedEmojiStickers_FB4C496C) TLName() string {
	return "updateReadFeaturedEmojiStickers"
}
func (*ConstructorUpdateReadFeaturedEmojiStickers_FB4C496C) isBoxedUpdate() {}
func NewConstructorUpdateReadFeaturedEmojiStickers_FB4C496C() *ConstructorUpdateReadFeaturedEmojiStickers_FB4C496C {
	return &ConstructorUpdateReadFeaturedEmojiStickers_FB4C496C{}
}

type ConstructorUpdateReadMonoForumInbox_77B0E372 struct {
	FChannelId1   int64
	FSavedPeerId2 core.Value
	FReadMaxId3   int32
}

func (*ConstructorUpdateReadMonoForumInbox_77B0E372) TLID() uint32 { return 0x77b0e372 }
func (*ConstructorUpdateReadMonoForumInbox_77B0E372) TLName() string {
	return "updateReadMonoForumInbox"
}
func (*ConstructorUpdateReadMonoForumInbox_77B0E372) isBoxedUpdate() {}
func NewConstructorUpdateReadMonoForumInbox_77B0E372() *ConstructorUpdateReadMonoForumInbox_77B0E372 {
	return &ConstructorUpdateReadMonoForumInbox_77B0E372{}
}

type ConstructorUpdateReadMonoForumOutbox_A4A79376 struct {
	FChannelId1   int64
	FSavedPeerId2 core.Value
	FReadMaxId3   int32
}

func (*ConstructorUpdateReadMonoForumOutbox_A4A79376) TLID() uint32 { return 0xa4a79376 }
func (*ConstructorUpdateReadMonoForumOutbox_A4A79376) TLName() string {
	return "updateReadMonoForumOutbox"
}
func (*ConstructorUpdateReadMonoForumOutbox_A4A79376) isBoxedUpdate() {}
func NewConstructorUpdateReadMonoForumOutbox_A4A79376() *ConstructorUpdateReadMonoForumOutbox_A4A79376 {
	return &ConstructorUpdateReadMonoForumOutbox_A4A79376{}
}

type ConstructorUpdateReadStories_F74E932B struct {
	FPeer1  core.Value
	FMaxId2 int32
}

func (*ConstructorUpdateReadStories_F74E932B) TLID() uint32   { return 0xf74e932b }
func (*ConstructorUpdateReadStories_F74E932B) TLName() string { return "updateReadStories" }
func (*ConstructorUpdateReadStories_F74E932B) isBoxedUpdate() {}
func NewConstructorUpdateReadStories_F74E932B() *ConstructorUpdateReadStories_F74E932B {
	return &ConstructorUpdateReadStories_F74E932B{}
}

type ConstructorUpdateRecentEmojiStatuses_30F443DB struct {
}

func (*ConstructorUpdateRecentEmojiStatuses_30F443DB) TLID() uint32 { return 0x30f443db }
func (*ConstructorUpdateRecentEmojiStatuses_30F443DB) TLName() string {
	return "updateRecentEmojiStatuses"
}
func (*ConstructorUpdateRecentEmojiStatuses_30F443DB) isBoxedUpdate() {}
func NewConstructorUpdateRecentEmojiStatuses_30F443DB() *ConstructorUpdateRecentEmojiStatuses_30F443DB {
	return &ConstructorUpdateRecentEmojiStatuses_30F443DB{}
}

type ConstructorUpdateRecentReactions_6F7863F4 struct {
}

func (*ConstructorUpdateRecentReactions_6F7863F4) TLID() uint32   { return 0x6f7863f4 }
func (*ConstructorUpdateRecentReactions_6F7863F4) TLName() string { return "updateRecentReactions" }
func (*ConstructorUpdateRecentReactions_6F7863F4) isBoxedUpdate() {}
func NewConstructorUpdateRecentReactions_6F7863F4() *ConstructorUpdateRecentReactions_6F7863F4 {
	return &ConstructorUpdateRecentReactions_6F7863F4{}
}

type ConstructorUpdateSavedDialogPinned_AEAF9E74 struct {
	FFlags1  uint32
	FPinned2 bool
	FPeer3   core.Value
}

func (*ConstructorUpdateSavedDialogPinned_AEAF9E74) TLID() uint32   { return 0xaeaf9e74 }
func (*ConstructorUpdateSavedDialogPinned_AEAF9E74) TLName() string { return "updateSavedDialogPinned" }
func (*ConstructorUpdateSavedDialogPinned_AEAF9E74) isBoxedUpdate() {}
func NewConstructorUpdateSavedDialogPinned_AEAF9E74() *ConstructorUpdateSavedDialogPinned_AEAF9E74 {
	return &ConstructorUpdateSavedDialogPinned_AEAF9E74{}
}

type ConstructorUpdateSavedReactionTags_39C67432 struct {
}

func (*ConstructorUpdateSavedReactionTags_39C67432) TLID() uint32   { return 0x39c67432 }
func (*ConstructorUpdateSavedReactionTags_39C67432) TLName() string { return "updateSavedReactionTags" }
func (*ConstructorUpdateSavedReactionTags_39C67432) isBoxedUpdate() {}
func NewConstructorUpdateSavedReactionTags_39C67432() *ConstructorUpdateSavedReactionTags_39C67432 {
	return &ConstructorUpdateSavedReactionTags_39C67432{}
}

type ConstructorUpdateSavedRingtones_74D8BE99 struct {
}

func (*ConstructorUpdateSavedRingtones_74D8BE99) TLID() uint32   { return 0x74d8be99 }
func (*ConstructorUpdateSavedRingtones_74D8BE99) TLName() string { return "updateSavedRingtones" }
func (*ConstructorUpdateSavedRingtones_74D8BE99) isBoxedUpdate() {}
func NewConstructorUpdateSavedRingtones_74D8BE99() *ConstructorUpdateSavedRingtones_74D8BE99 {
	return &ConstructorUpdateSavedRingtones_74D8BE99{}
}

type ConstructorUpdateSentPhoneCode_504AA18F struct {
	FSentCode1 core.Value
}

func (*ConstructorUpdateSentPhoneCode_504AA18F) TLID() uint32   { return 0x504aa18f }
func (*ConstructorUpdateSentPhoneCode_504AA18F) TLName() string { return "updateSentPhoneCode" }
func (*ConstructorUpdateSentPhoneCode_504AA18F) isBoxedUpdate() {}
func NewConstructorUpdateSentPhoneCode_504AA18F() *ConstructorUpdateSentPhoneCode_504AA18F {
	return &ConstructorUpdateSentPhoneCode_504AA18F{}
}

type ConstructorUpdateSentStoryReaction_7D627683 struct {
	FPeer1     core.Value
	FStoryId2  int32
	FReaction3 core.Value
}

func (*ConstructorUpdateSentStoryReaction_7D627683) TLID() uint32   { return 0x7d627683 }
func (*ConstructorUpdateSentStoryReaction_7D627683) TLName() string { return "updateSentStoryReaction" }
func (*ConstructorUpdateSentStoryReaction_7D627683) isBoxedUpdate() {}
func NewConstructorUpdateSentStoryReaction_7D627683() *ConstructorUpdateSentStoryReaction_7D627683 {
	return &ConstructorUpdateSentStoryReaction_7D627683{}
}

type ConstructorUpdateSentWalletTransaction_B1434D4A struct {
	FFlags1       uint32
	FGasless2     bool
	FMsgHash3     core.String
	FTransaction4 core.Value
}

func (*ConstructorUpdateSentWalletTransaction_B1434D4A) TLID() uint32 { return 0xb1434d4a }
func (*ConstructorUpdateSentWalletTransaction_B1434D4A) TLName() string {
	return "updateSentWalletTransaction"
}
func (*ConstructorUpdateSentWalletTransaction_B1434D4A) isBoxedUpdate() {}
func NewConstructorUpdateSentWalletTransaction_B1434D4A() *ConstructorUpdateSentWalletTransaction_B1434D4A {
	return &ConstructorUpdateSentWalletTransaction_B1434D4A{}
}

type ConstructorUpdateShort_78D4DEC1 struct {
	FUpdate1 core.Value
	FDate2   int32
}

func (*ConstructorUpdateShort_78D4DEC1) TLID() uint32    { return 0x78d4dec1 }
func (*ConstructorUpdateShort_78D4DEC1) TLName() string  { return "updateShort" }
func (*ConstructorUpdateShort_78D4DEC1) isBoxedUpdates() {}
func NewConstructorUpdateShort_78D4DEC1() *ConstructorUpdateShort_78D4DEC1 {
	return &ConstructorUpdateShort_78D4DEC1{}
}

type ConstructorUpdateShortChatMessage_4D6DEEA5 struct {
	FFlags1       uint32
	FOut2         bool
	FMentioned3   bool
	FMediaUnread4 bool
	FSilent5      bool
	FId6          int32
	FFromId7      int64
	FChatId8      int64
	FMessage9     core.String
	FPts10        int32
	FPtsCount11   int32
	FDate12       int32
	FFwdFrom13    core.Value
	FViaBotId14   *int64
	FReplyTo15    core.Value
	FEntities16   *[]core.Value
	FTtlPeriod17  *int32
}

func (*ConstructorUpdateShortChatMessage_4D6DEEA5) TLID() uint32    { return 0x4d6deea5 }
func (*ConstructorUpdateShortChatMessage_4D6DEEA5) TLName() string  { return "updateShortChatMessage" }
func (*ConstructorUpdateShortChatMessage_4D6DEEA5) isBoxedUpdates() {}
func NewConstructorUpdateShortChatMessage_4D6DEEA5() *ConstructorUpdateShortChatMessage_4D6DEEA5 {
	return &ConstructorUpdateShortChatMessage_4D6DEEA5{}
}

type ConstructorUpdateShortMessage_313BC7F8 struct {
	FFlags1       uint32
	FOut2         bool
	FMentioned3   bool
	FMediaUnread4 bool
	FSilent5      bool
	FId6          int32
	FUserId7      int64
	FMessage8     core.String
	FPts9         int32
	FPtsCount10   int32
	FDate11       int32
	FFwdFrom12    core.Value
	FViaBotId13   *int64
	FReplyTo14    core.Value
	FEntities15   *[]core.Value
	FTtlPeriod16  *int32
}

func (*ConstructorUpdateShortMessage_313BC7F8) TLID() uint32    { return 0x313bc7f8 }
func (*ConstructorUpdateShortMessage_313BC7F8) TLName() string  { return "updateShortMessage" }
func (*ConstructorUpdateShortMessage_313BC7F8) isBoxedUpdates() {}
func NewConstructorUpdateShortMessage_313BC7F8() *ConstructorUpdateShortMessage_313BC7F8 {
	return &ConstructorUpdateShortMessage_313BC7F8{}
}

type ConstructorUpdateShortSentMessage_9015E101 struct {
	FFlags1     uint32
	FOut2       bool
	FId3        int32
	FPts4       int32
	FPtsCount5  int32
	FDate6      int32
	FMedia7     core.Value
	FEntities8  *[]core.Value
	FTtlPeriod9 *int32
}

func (*ConstructorUpdateShortSentMessage_9015E101) TLID() uint32    { return 0x9015e101 }
func (*ConstructorUpdateShortSentMessage_9015E101) TLName() string  { return "updateShortSentMessage" }
func (*ConstructorUpdateShortSentMessage_9015E101) isBoxedUpdates() {}
func NewConstructorUpdateShortSentMessage_9015E101() *ConstructorUpdateShortSentMessage_9015E101 {
	return &ConstructorUpdateShortSentMessage_9015E101{}
}

type ConstructorUpdateSmsJob_F16269D4 struct {
	FJobId1 core.String
}

func (*ConstructorUpdateSmsJob_F16269D4) TLID() uint32   { return 0xf16269d4 }
func (*ConstructorUpdateSmsJob_F16269D4) TLName() string { return "updateSmsJob" }
func (*ConstructorUpdateSmsJob_F16269D4) isBoxedUpdate() {}
func NewConstructorUpdateSmsJob_F16269D4() *ConstructorUpdateSmsJob_F16269D4 {
	return &ConstructorUpdateSmsJob_F16269D4{}
}

type ConstructorUpdateStarGiftAuctionState_48E246C2 struct {
	FGiftId1 int64
	FState2  core.Value
}

func (*ConstructorUpdateStarGiftAuctionState_48E246C2) TLID() uint32 { return 0x48e246c2 }
func (*ConstructorUpdateStarGiftAuctionState_48E246C2) TLName() string {
	return "updateStarGiftAuctionState"
}
func (*ConstructorUpdateStarGiftAuctionState_48E246C2) isBoxedUpdate() {}
func NewConstructorUpdateStarGiftAuctionState_48E246C2() *ConstructorUpdateStarGiftAuctionState_48E246C2 {
	return &ConstructorUpdateStarGiftAuctionState_48E246C2{}
}

type ConstructorUpdateStarGiftAuctionUserState_DC58F31E struct {
	FGiftId1    int64
	FUserState2 core.Value
}

func (*ConstructorUpdateStarGiftAuctionUserState_DC58F31E) TLID() uint32 { return 0xdc58f31e }
func (*ConstructorUpdateStarGiftAuctionUserState_DC58F31E) TLName() string {
	return "updateStarGiftAuctionUserState"
}
func (*ConstructorUpdateStarGiftAuctionUserState_DC58F31E) isBoxedUpdate() {}
func NewConstructorUpdateStarGiftAuctionUserState_DC58F31E() *ConstructorUpdateStarGiftAuctionUserState_DC58F31E {
	return &ConstructorUpdateStarGiftAuctionUserState_DC58F31E{}
}

type ConstructorUpdateStarGiftCraftFail_AC072444 struct {
}

func (*ConstructorUpdateStarGiftCraftFail_AC072444) TLID() uint32   { return 0xac072444 }
func (*ConstructorUpdateStarGiftCraftFail_AC072444) TLName() string { return "updateStarGiftCraftFail" }
func (*ConstructorUpdateStarGiftCraftFail_AC072444) isBoxedUpdate() {}
func NewConstructorUpdateStarGiftCraftFail_AC072444() *ConstructorUpdateStarGiftCraftFail_AC072444 {
	return &ConstructorUpdateStarGiftCraftFail_AC072444{}
}

type ConstructorUpdateStarsBalance_4E80A379 struct {
	FBalance1 core.Value
}

func (*ConstructorUpdateStarsBalance_4E80A379) TLID() uint32   { return 0x4e80a379 }
func (*ConstructorUpdateStarsBalance_4E80A379) TLName() string { return "updateStarsBalance" }
func (*ConstructorUpdateStarsBalance_4E80A379) isBoxedUpdate() {}
func NewConstructorUpdateStarsBalance_4E80A379() *ConstructorUpdateStarsBalance_4E80A379 {
	return &ConstructorUpdateStarsBalance_4E80A379{}
}

type ConstructorUpdateStarsRevenueStatus_A584B019 struct {
	FPeer1   core.Value
	FStatus2 core.Value
}

func (*ConstructorUpdateStarsRevenueStatus_A584B019) TLID() uint32 { return 0xa584b019 }
func (*ConstructorUpdateStarsRevenueStatus_A584B019) TLName() string {
	return "updateStarsRevenueStatus"
}
func (*ConstructorUpdateStarsRevenueStatus_A584B019) isBoxedUpdate() {}
func NewConstructorUpdateStarsRevenueStatus_A584B019() *ConstructorUpdateStarsRevenueStatus_A584B019 {
	return &ConstructorUpdateStarsRevenueStatus_A584B019{}
}

type ConstructorUpdateStoriesStealthMode_2C084DC1 struct {
	FStealthMode1 core.Value
}

func (*ConstructorUpdateStoriesStealthMode_2C084DC1) TLID() uint32 { return 0x2c084dc1 }
func (*ConstructorUpdateStoriesStealthMode_2C084DC1) TLName() string {
	return "updateStoriesStealthMode"
}
func (*ConstructorUpdateStoriesStealthMode_2C084DC1) isBoxedUpdate() {}
func NewConstructorUpdateStoriesStealthMode_2C084DC1() *ConstructorUpdateStoriesStealthMode_2C084DC1 {
	return &ConstructorUpdateStoriesStealthMode_2C084DC1{}
}

type ConstructorUpdateStory_75B3B798 struct {
	FPeer1  core.Value
	FStory2 core.Value
}

func (*ConstructorUpdateStory_75B3B798) TLID() uint32   { return 0x75b3b798 }
func (*ConstructorUpdateStory_75B3B798) TLName() string { return "updateStory" }
func (*ConstructorUpdateStory_75B3B798) isBoxedUpdate() {}
func NewConstructorUpdateStory_75B3B798() *ConstructorUpdateStory_75B3B798 {
	return &ConstructorUpdateStory_75B3B798{}
}

type ConstructorUpdateStoryID_1BF335B9 struct {
	FId1       int32
	FRandomId2 int64
}

func (*ConstructorUpdateStoryID_1BF335B9) TLID() uint32   { return 0x1bf335b9 }
func (*ConstructorUpdateStoryID_1BF335B9) TLName() string { return "updateStoryID" }
func (*ConstructorUpdateStoryID_1BF335B9) isBoxedUpdate() {}
func NewConstructorUpdateStoryID_1BF335B9() *ConstructorUpdateStoryID_1BF335B9 {
	return &ConstructorUpdateStoryID_1BF335B9{}
}

type ConstructorUpdateTranscribedAudio_0084CD5A struct {
	FFlags1           uint32
	FPending2         bool
	FPeer3            core.Value
	FMsgId4           int32
	FTranscriptionId5 int64
	FText6            core.String
}

func (*ConstructorUpdateTranscribedAudio_0084CD5A) TLID() uint32   { return 0x0084cd5a }
func (*ConstructorUpdateTranscribedAudio_0084CD5A) TLName() string { return "updateTranscribedAudio" }
func (*ConstructorUpdateTranscribedAudio_0084CD5A) isBoxedUpdate() {}
func NewConstructorUpdateTranscribedAudio_0084CD5A() *ConstructorUpdateTranscribedAudio_0084CD5A {
	return &ConstructorUpdateTranscribedAudio_0084CD5A{}
}

type ConstructorUpdateTranscribedAudioFile_734C2E7B struct {
	FFlags1           uint32
	FPending2         bool
	FTranscriptionId3 int64
	FText4            core.String
}

func (*ConstructorUpdateTranscribedAudioFile_734C2E7B) TLID() uint32 { return 0x734c2e7b }
func (*ConstructorUpdateTranscribedAudioFile_734C2E7B) TLName() string {
	return "updateTranscribedAudioFile"
}
func (*ConstructorUpdateTranscribedAudioFile_734C2E7B) isBoxedUpdate() {}
func NewConstructorUpdateTranscribedAudioFile_734C2E7B() *ConstructorUpdateTranscribedAudioFile_734C2E7B {
	return &ConstructorUpdateTranscribedAudioFile_734C2E7B{}
}

type ConstructorUpdateUser_20529438 struct {
	FUserId1 int64
}

func (*ConstructorUpdateUser_20529438) TLID() uint32   { return 0x20529438 }
func (*ConstructorUpdateUser_20529438) TLName() string { return "updateUser" }
func (*ConstructorUpdateUser_20529438) isBoxedUpdate() {}
func NewConstructorUpdateUser_20529438() *ConstructorUpdateUser_20529438 {
	return &ConstructorUpdateUser_20529438{}
}

type ConstructorUpdateUserEmojiStatus_28373599 struct {
	FUserId1      int64
	FEmojiStatus2 core.Value
}

func (*ConstructorUpdateUserEmojiStatus_28373599) TLID() uint32   { return 0x28373599 }
func (*ConstructorUpdateUserEmojiStatus_28373599) TLName() string { return "updateUserEmojiStatus" }
func (*ConstructorUpdateUserEmojiStatus_28373599) isBoxedUpdate() {}
func NewConstructorUpdateUserEmojiStatus_28373599() *ConstructorUpdateUserEmojiStatus_28373599 {
	return &ConstructorUpdateUserEmojiStatus_28373599{}
}

type ConstructorUpdateWalletGaslessInfo_A8AE1CAC struct {
	FFlags1          uint32
	FAvailable2      bool
	FLeft3           int32
	FResetAt4        int32
	FMinAmount5      int64
	FRelayerAddress6 core.String
}

func (*ConstructorUpdateWalletGaslessInfo_A8AE1CAC) TLID() uint32   { return 0xa8ae1cac }
func (*ConstructorUpdateWalletGaslessInfo_A8AE1CAC) TLName() string { return "updateWalletGaslessInfo" }
func (*ConstructorUpdateWalletGaslessInfo_A8AE1CAC) isBoxedUpdate() {}
func NewConstructorUpdateWalletGaslessInfo_A8AE1CAC() *ConstructorUpdateWalletGaslessInfo_A8AE1CAC {
	return &ConstructorUpdateWalletGaslessInfo_A8AE1CAC{}
}

type ConstructorUpdateWalletState_6AC3F2AA struct {
	FState1 core.Value
}

func (*ConstructorUpdateWalletState_6AC3F2AA) TLID() uint32   { return 0x6ac3f2aa }
func (*ConstructorUpdateWalletState_6AC3F2AA) TLName() string { return "updateWalletState" }
func (*ConstructorUpdateWalletState_6AC3F2AA) isBoxedUpdate() {}
func NewConstructorUpdateWalletState_6AC3F2AA() *ConstructorUpdateWalletState_6AC3F2AA {
	return &ConstructorUpdateWalletState_6AC3F2AA{}
}

type ConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199 struct {
	FSessionIds1 []int64
}

func (*ConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199) TLID() uint32 { return 0xd1ee8199 }
func (*ConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199) TLName() string {
	return "updateWalletTonConnectPendingDisconnect"
}
func (*ConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199) isBoxedUpdate() {}
func NewConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199() *ConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199 {
	return &ConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199{}
}

type ConstructorUpdateWalletTonConnectSession_50A38E0E struct {
	FSession1 core.Value
}

func (*ConstructorUpdateWalletTonConnectSession_50A38E0E) TLID() uint32 { return 0x50a38e0e }
func (*ConstructorUpdateWalletTonConnectSession_50A38E0E) TLName() string {
	return "updateWalletTonConnectSession"
}
func (*ConstructorUpdateWalletTonConnectSession_50A38E0E) isBoxedUpdate() {}
func NewConstructorUpdateWalletTonConnectSession_50A38E0E() *ConstructorUpdateWalletTonConnectSession_50A38E0E {
	return &ConstructorUpdateWalletTonConnectSession_50A38E0E{}
}

type ConstructorUpdateWebBrowserException_140502D1 struct {
	FFlags1               uint32
	FDelete2              bool
	FOpenExternalBrowser3 core.Value
	FException4           core.Value
}

func (*ConstructorUpdateWebBrowserException_140502D1) TLID() uint32 { return 0x140502d1 }
func (*ConstructorUpdateWebBrowserException_140502D1) TLName() string {
	return "updateWebBrowserException"
}
func (*ConstructorUpdateWebBrowserException_140502D1) isBoxedUpdate() {}
func NewConstructorUpdateWebBrowserException_140502D1() *ConstructorUpdateWebBrowserException_140502D1 {
	return &ConstructorUpdateWebBrowserException_140502D1{}
}

type ConstructorUpdateWebBrowserSettings_C39A2ADE struct {
	FFlags1               uint32
	FOpenExternalBrowser2 bool
	FDisplayCloseButton3  bool
}

func (*ConstructorUpdateWebBrowserSettings_C39A2ADE) TLID() uint32 { return 0xc39a2ade }
func (*ConstructorUpdateWebBrowserSettings_C39A2ADE) TLName() string {
	return "updateWebBrowserSettings"
}
func (*ConstructorUpdateWebBrowserSettings_C39A2ADE) isBoxedUpdate() {}
func NewConstructorUpdateWebBrowserSettings_C39A2ADE() *ConstructorUpdateWebBrowserSettings_C39A2ADE {
	return &ConstructorUpdateWebBrowserSettings_C39A2ADE{}
}

type ConstructorUpdateWebViewResultSent_1592B79D struct {
	FQueryId1 int64
}

func (*ConstructorUpdateWebViewResultSent_1592B79D) TLID() uint32   { return 0x1592b79d }
func (*ConstructorUpdateWebViewResultSent_1592B79D) TLName() string { return "updateWebViewResultSent" }
func (*ConstructorUpdateWebViewResultSent_1592B79D) isBoxedUpdate() {}
func NewConstructorUpdateWebViewResultSent_1592B79D() *ConstructorUpdateWebViewResultSent_1592B79D {
	return &ConstructorUpdateWebViewResultSent_1592B79D{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "config", Constructor: 0xcc1a241e, Result: "Config", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "default_p2p_contacts", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "preload_featured_stickers", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "revoke_pm_inbox", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "blocked_mode", Type: "flags.8?true", Flag: 8, Index: 4}, {Name: "force_try_ipv6", Type: "flags.14?true", Flag: 14, Index: 5}, {Name: "fpnv_allowed", Type: "flags.17?true", Flag: 17, Index: 6}, {Name: "date", Type: "int", Flag: -1, Index: 7}, {Name: "expires", Type: "int", Flag: -1, Index: 8}, {Name: "test_mode", Type: "Bool", Flag: -1, Index: 9}, {Name: "this_dc", Type: "int", Flag: -1, Index: 10}, {Name: "dc_options", Type: "Vector<DcOption>", Flag: -1, Index: 11}, {Name: "dc_txt_domain_name", Type: "string", Flag: -1, Index: 12}, {Name: "chat_size_max", Type: "int", Flag: -1, Index: 13}, {Name: "megagroup_size_max", Type: "int", Flag: -1, Index: 14}, {Name: "forwarded_count_max", Type: "int", Flag: -1, Index: 15}, {Name: "online_update_period_ms", Type: "int", Flag: -1, Index: 16}, {Name: "offline_blur_timeout_ms", Type: "int", Flag: -1, Index: 17}, {Name: "offline_idle_timeout_ms", Type: "int", Flag: -1, Index: 18}, {Name: "online_cloud_timeout_ms", Type: "int", Flag: -1, Index: 19}, {Name: "notify_cloud_delay_ms", Type: "int", Flag: -1, Index: 20}, {Name: "notify_default_delay_ms", Type: "int", Flag: -1, Index: 21}, {Name: "push_chat_period_ms", Type: "int", Flag: -1, Index: 22}, {Name: "push_chat_limit", Type: "int", Flag: -1, Index: 23}, {Name: "edit_time_limit", Type: "int", Flag: -1, Index: 24}, {Name: "revoke_time_limit", Type: "int", Flag: -1, Index: 25}, {Name: "revoke_pm_time_limit", Type: "int", Flag: -1, Index: 26}, {Name: "rating_e_decay", Type: "int", Flag: -1, Index: 27}, {Name: "stickers_recent_limit", Type: "int", Flag: -1, Index: 28}, {Name: "channels_read_media_period", Type: "int", Flag: -1, Index: 29}, {Name: "tmp_sessions", Type: "flags.0?int", Flag: 0, Index: 30}, {Name: "call_receive_timeout_ms", Type: "int", Flag: -1, Index: 31}, {Name: "call_ring_timeout_ms", Type: "int", Flag: -1, Index: 32}, {Name: "call_connect_timeout_ms", Type: "int", Flag: -1, Index: 33}, {Name: "call_packet_timeout_ms", Type: "int", Flag: -1, Index: 34}, {Name: "me_url_prefix", Type: "string", Flag: -1, Index: 35}, {Name: "autoupdate_url_prefix", Type: "flags.7?string", Flag: 7, Index: 36}, {Name: "gif_search_username", Type: "flags.9?string", Flag: 9, Index: 37}, {Name: "venue_search_username", Type: "flags.10?string", Flag: 10, Index: 38}, {Name: "img_search_username", Type: "flags.11?string", Flag: 11, Index: 39}, {Name: "static_maps_provider", Type: "flags.12?string", Flag: 12, Index: 40}, {Name: "caption_length_max", Type: "int", Flag: -1, Index: 41}, {Name: "message_length_max", Type: "int", Flag: -1, Index: 42}, {Name: "webfile_dc_id", Type: "int", Flag: -1, Index: 43}, {Name: "suggested_lang_code", Type: "flags.2?string", Flag: 2, Index: 44}, {Name: "lang_pack_version", Type: "flags.2?int", Flag: 2, Index: 45}, {Name: "base_lang_pack_version", Type: "flags.2?int", Flag: 2, Index: 46}, {Name: "reactions_default", Type: "flags.15?Reaction", Flag: 15, Index: 47}, {Name: "autologin_token", Type: "flags.16?string", Flag: 16, Index: 48}}}, func() core.Value { return &ConstructorConfig_CC1A241E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dcOption", Constructor: 0x18b7a10d, Result: "DcOption", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "ipv6", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "media_only", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "tcpo_only", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "cdn", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "static", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "this_port_only", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "id", Type: "int", Flag: -1, Index: 7}, {Name: "ip_address", Type: "string", Flag: -1, Index: 8}, {Name: "port", Type: "int", Flag: -1, Index: 9}, {Name: "secret", Type: "flags.10?bytes", Flag: 10, Index: 10}}}, func() core.Value { return &ConstructorDcOption_18B7A10D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "document", Constructor: 0x8fd4c4d8, Result: "Document", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "long", Flag: -1, Index: 1}, {Name: "access_hash", Type: "long", Flag: -1, Index: 2}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "mime_type", Type: "string", Flag: -1, Index: 5}, {Name: "size", Type: "long", Flag: -1, Index: 6}, {Name: "thumbs", Type: "flags.0?Vector<PhotoSize>", Flag: 0, Index: 7}, {Name: "video_thumbs", Type: "flags.1?Vector<VideoSize>", Flag: 1, Index: 8}, {Name: "dc_id", Type: "int", Flag: -1, Index: 9}, {Name: "attributes", Type: "Vector<DocumentAttribute>", Flag: -1, Index: 10}}}, func() core.Value { return &ConstructorDocument_8FD4C4D8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentEmpty", Constructor: 0x36f8c871, Result: "Document", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorDocumentEmpty_36F8C871{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedChat", Constructor: 0x61f0d4c7, Result: "EncryptedChat", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "admin_id", Type: "long", Flag: -1, Index: 3}, {Name: "participant_id", Type: "long", Flag: -1, Index: 4}, {Name: "g_a_or_b", Type: "bytes", Flag: -1, Index: 5}, {Name: "key_fingerprint", Type: "long", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorEncryptedChat_61F0D4C7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedChatDiscarded", Constructor: 0x1e1c7c45, Result: "EncryptedChat", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "history_deleted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorEncryptedChatDiscarded_1E1C7C45{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedChatEmpty", Constructor: 0xab7ec0a0, Result: "EncryptedChat", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorEncryptedChatEmpty_AB7EC0A0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedChatRequested", Constructor: 0x48f1d94c, Result: "EncryptedChat", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "folder_id", Type: "flags.0?int", Flag: 0, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "access_hash", Type: "long", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "admin_id", Type: "long", Flag: -1, Index: 5}, {Name: "participant_id", Type: "long", Flag: -1, Index: 6}, {Name: "g_a", Type: "bytes", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorEncryptedChatRequested_48F1D94C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedChatWaiting", Constructor: 0x66b25953, Result: "EncryptedChat", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "admin_id", Type: "long", Flag: -1, Index: 3}, {Name: "participant_id", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorEncryptedChatWaiting_66B25953{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedFile", Constructor: 0xa8008cd8, Result: "EncryptedFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "size", Type: "long", Flag: -1, Index: 2}, {Name: "dc_id", Type: "int", Flag: -1, Index: 3}, {Name: "key_fingerprint", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorEncryptedFile_A8008CD8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedFileEmpty", Constructor: 0xc21f497e, Result: "EncryptedFile", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorEncryptedFileEmpty_C21F497E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedMessage", Constructor: 0xed18c118, Result: "EncryptedMessage", Function: false, Fields: []core.Field{{Name: "random_id", Type: "long", Flag: -1, Index: 0}, {Name: "chat_id", Type: "int", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 3}, {Name: "file", Type: "EncryptedFile", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorEncryptedMessage_ED18C118{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "encryptedMessageService", Constructor: 0x23734b06, Result: "EncryptedMessage", Function: false, Fields: []core.Field{{Name: "random_id", Type: "long", Flag: -1, Index: 0}, {Name: "chat_id", Type: "int", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorEncryptedMessageService_23734B06{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputDocument", Constructor: 0x1abfb575, Result: "InputDocument", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputDocument_1ABFB575{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputDocumentEmpty", Constructor: 0x72f0eaae, Result: "InputDocument", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputDocumentEmpty_72F0EAAE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputEncryptedChat", Constructor: 0xf141b5e1, Result: "InputEncryptedChat", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "int", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputEncryptedChat_F141B5E1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputEncryptedFile", Constructor: 0x5a17b5e5, Result: "InputEncryptedFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputEncryptedFile_5A17B5E5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputEncryptedFileBigUploaded", Constructor: 0x2dc173c8, Result: "InputEncryptedFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "parts", Type: "int", Flag: -1, Index: 1}, {Name: "key_fingerprint", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputEncryptedFileBigUploaded_2DC173C8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputEncryptedFileEmpty", Constructor: 0x1837c364, Result: "InputEncryptedFile", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputEncryptedFileEmpty_1837C364{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputEncryptedFileUploaded", Constructor: 0x64bd0306, Result: "InputEncryptedFile", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "parts", Type: "int", Flag: -1, Index: 1}, {Name: "md5_checksum", Type: "string", Flag: -1, Index: 2}, {Name: "key_fingerprint", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputEncryptedFileUploaded_64BD0306{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyChatInvite", Constructor: 0xbdfb0426, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyChatInvite_BDFB0426{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyPhoneCall", Constructor: 0xfabadc5f, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyPhoneCall_FABADC5F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyPhoneP2P", Constructor: 0xdb9e70d2, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyPhoneP2P_DB9E70D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyStatusTimestamp", Constructor: 0x4f96cb18, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyStatusTimestamp_4F96CB18{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSendMessageRichMessageDraftAction", Constructor: 0xa937c7be, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_stop", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "keep_on_stop", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "random_id", Type: "long", Flag: -1, Index: 3}, {Name: "rich_message", Type: "InputRichMessage", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorInputSendMessageRichMessageDraftAction_A937C7BE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "nearestDc", Constructor: 0x8e1a1775, Result: "NearestDc", Function: false, Fields: []core.Field{{Name: "country", Type: "string", Flag: -1, Index: 0}, {Name: "this_dc", Type: "int", Flag: -1, Index: 1}, {Name: "nearest_dc", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorNearestDc_8E1A1775{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "notifyBroadcasts", Constructor: 0xd612e8ef, Result: "NotifyPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorNotifyBroadcasts_D612E8EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "notifyChats", Constructor: 0xc007cec3, Result: "NotifyPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorNotifyChats_C007CEC3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "notifyCommunity", Constructor: 0xbe376999, Result: "NotifyPeer", Function: false, Fields: []core.Field{{Name: "community_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorNotifyCommunity_BE376999{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "notifyForumTopic", Constructor: 0x226e6308, Result: "NotifyPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "top_msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorNotifyForumTopic_226E6308{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "notifyPeer", Constructor: 0x9fd40bd8, Result: "NotifyPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorNotifyPeer_9FD40BD8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "notifyUsers", Constructor: 0xb4c83b4c, Result: "NotifyPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorNotifyUsers_B4C83B4C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageCancelAction", Constructor: 0xfd5ec8f5, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageCancelAction_FD5EC8F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageChooseContactAction", Constructor: 0x628cbc6f, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageChooseContactAction_628CBC6F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageChooseStickerAction", Constructor: 0xb05ac6b1, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageChooseStickerAction_B05AC6B1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageEmojiInteraction", Constructor: 0x25972bcb, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "interaction", Type: "DataJSON", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSendMessageEmojiInteraction_25972BCB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageEmojiInteractionSeen", Constructor: 0xb665902e, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageEmojiInteractionSeen_B665902E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageGamePlayAction", Constructor: 0xdd6a8f48, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageGamePlayAction_DD6A8F48{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageGeoLocationAction", Constructor: 0x176f8ba1, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageGeoLocationAction_176F8BA1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageHistoryImportAction", Constructor: 0xdbda9246, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "progress", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageHistoryImportAction_DBDA9246{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageRecordAudioAction", Constructor: 0xd52f73f7, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageRecordAudioAction_D52F73F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageRecordRoundAction", Constructor: 0x88f27fbc, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageRecordRoundAction_88F27FBC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageRecordVideoAction", Constructor: 0xa187d66f, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageRecordVideoAction_A187D66F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageRichMessageDraftAction", Constructor: 0x52564893, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_stop", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "keep_on_stop", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "random_id", Type: "long", Flag: -1, Index: 3}, {Name: "rich_message", Type: "RichMessage", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorSendMessageRichMessageDraftAction_52564893{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageStopDraftAction", Constructor: 0xfbf902b0, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "random_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageStopDraftAction_FBF902B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageTextDraftAction", Constructor: 0x3630b85a, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_stop", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "keep_on_stop", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "random_id", Type: "long", Flag: -1, Index: 3}, {Name: "text", Type: "TextWithEntities", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorSendMessageTextDraftAction_3630B85A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageTypingAction", Constructor: 0x16bf744e, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSendMessageTypingAction_16BF744E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageUploadAudioAction", Constructor: 0xf351d7ab, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "progress", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageUploadAudioAction_F351D7AB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageUploadDocumentAction", Constructor: 0xaa0cd9e4, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "progress", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageUploadDocumentAction_AA0CD9E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageUploadPhotoAction", Constructor: 0xd1d34a26, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "progress", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageUploadPhotoAction_D1D34A26{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageUploadRoundAction", Constructor: 0x243e1c66, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "progress", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageUploadRoundAction_243E1C66{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sendMessageUploadVideoAction", Constructor: 0xe9763aec, Result: "SendMessageAction", Function: false, Fields: []core.Field{{Name: "progress", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorSendMessageUploadVideoAction_E9763AEC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "speakingInGroupCallAction", Constructor: 0xd92c2285, Result: "SendMessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorSpeakingInGroupCallAction_D92C2285{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateAiComposeTones", Constructor: 0x8c0f91fb, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateAiComposeTones_8C0F91FB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateAttachMenuBots", Constructor: 0x17b7a20b, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateAttachMenuBots_17B7A20B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateAutoSaveSettings", Constructor: 0xec05b097, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateAutoSaveSettings_EC05B097{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotBusinessConnect", Constructor: 0x8ae5c97a, Result: "Update", Function: false, Fields: []core.Field{{Name: "connection", Type: "BotBusinessConnection", Flag: -1, Index: 0}, {Name: "qts", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateBotBusinessConnect_8AE5C97A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotChatBoost", Constructor: 0x904dd49c, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "boost", Type: "Boost", Flag: -1, Index: 1}, {Name: "qts", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateBotChatBoost_904DD49C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotChatInviteRequester", Constructor: 0x7cb34d79, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}, {Name: "about", Type: "string", Flag: -1, Index: 4}, {Name: "invite", Type: "ExportedChatInvite", Flag: -1, Index: 5}, {Name: "qts", Type: "int", Flag: -1, Index: 6}, {Name: "query_id", Type: "flags.0?long", Flag: 0, Index: 7}}}, func() core.Value { return &ConstructorUpdateBotChatInviteRequester_7CB34D79{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotCommands", Constructor: 0x4d712f2e, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "bot_id", Type: "long", Flag: -1, Index: 1}, {Name: "commands", Type: "Vector<BotCommand>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateBotCommands_4D712F2E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotDeleteBusinessMessage", Constructor: 0xa02a982e, Result: "Update", Function: false, Fields: []core.Field{{Name: "connection_id", Type: "string", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 2}, {Name: "qts", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateBotDeleteBusinessMessage_A02A982E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotEditBusinessMessage", Constructor: 0x07df587c, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "connection_id", Type: "string", Flag: -1, Index: 1}, {Name: "message", Type: "Message", Flag: -1, Index: 2}, {Name: "reply_to_message", Type: "flags.0?Message", Flag: 0, Index: 3}, {Name: "qts", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateBotEditBusinessMessage_07DF587C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotGuestChatQuery", Constructor: 0xcdd4093d, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "message", Type: "Message", Flag: -1, Index: 2}, {Name: "reference_messages", Type: "flags.0?Vector<Message>", Flag: 0, Index: 3}, {Name: "qts", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateBotGuestChatQuery_CDD4093D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotMenuButton", Constructor: 0x14b85813, Result: "Update", Function: false, Fields: []core.Field{{Name: "bot_id", Type: "long", Flag: -1, Index: 0}, {Name: "button", Type: "BotMenuButton", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateBotMenuButton_14B85813{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotMessageReaction", Constructor: 0xac21d3ce, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "actor", Type: "Peer", Flag: -1, Index: 3}, {Name: "old_reactions", Type: "Vector<Reaction>", Flag: -1, Index: 4}, {Name: "new_reactions", Type: "Vector<Reaction>", Flag: -1, Index: 5}, {Name: "qts", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorUpdateBotMessageReaction_AC21D3CE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotMessageReactions", Constructor: 0x09cb7759, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "reactions", Type: "Vector<ReactionCount>", Flag: -1, Index: 3}, {Name: "qts", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateBotMessageReactions_09CB7759{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotNewBusinessMessage", Constructor: 0x9ddb347c, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "connection_id", Type: "string", Flag: -1, Index: 1}, {Name: "message", Type: "Message", Flag: -1, Index: 2}, {Name: "reply_to_message", Type: "flags.0?Message", Flag: 0, Index: 3}, {Name: "qts", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateBotNewBusinessMessage_9DDB347C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotPurchasedPaidMedia", Constructor: 0x283bd312, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "payload", Type: "string", Flag: -1, Index: 1}, {Name: "qts", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateBotPurchasedPaidMedia_283BD312{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotStarsSubscription", Constructor: 0x6c0d8e23, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "canceled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "payment_failed", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "restored", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "user_id", Type: "long", Flag: -1, Index: 4}, {Name: "payload", Type: "bytes", Flag: -1, Index: 5}, {Name: "qts", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorUpdateBotStarsSubscription_6C0D8E23{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotStopped", Constructor: 0xc4870a49, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "date", Type: "int", Flag: -1, Index: 1}, {Name: "stopped", Type: "Bool", Flag: -1, Index: 2}, {Name: "qts", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateBotStopped_C4870A49{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotWidgetCopyQuery", Constructor: 0xfa89bef7, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "query_type", Type: "WidgetQueryType", Flag: -1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}, {Name: "data", Type: "bytes", Flag: -1, Index: 4}, {Name: "widget_id", Type: "long", Flag: -1, Index: 5}, {Name: "wallet_card", Type: "flags.1?wallet.Card", Flag: 1, Index: 6}}}, func() core.Value { return &ConstructorUpdateBotWidgetCopyQuery_FA89BEF7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotWidgetQuery", Constructor: 0xb373fe68, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "query_type", Type: "WidgetQueryType", Flag: -1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}, {Name: "peer", Type: "Peer", Flag: -1, Index: 4}, {Name: "msg_id", Type: "int", Flag: -1, Index: 5}, {Name: "chat_instance", Type: "long", Flag: -1, Index: 6}, {Name: "chat_type", Type: "string", Flag: -1, Index: 7}, {Name: "data", Type: "bytes", Flag: -1, Index: 8}, {Name: "widget_id", Type: "flags.0?long", Flag: 0, Index: 9}, {Name: "wallet_card", Type: "flags.1?wallet.Card", Flag: 1, Index: 10}}}, func() core.Value { return &ConstructorUpdateBotWidgetQuery_B373FE68{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBusinessBotCallbackQuery", Constructor: 0x1ea2fda7, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "connection_id", Type: "string", Flag: -1, Index: 3}, {Name: "message", Type: "Message", Flag: -1, Index: 4}, {Name: "reply_to_message", Type: "flags.2?Message", Flag: 2, Index: 5}, {Name: "chat_instance", Type: "long", Flag: -1, Index: 6}, {Name: "data", Type: "flags.0?bytes", Flag: 0, Index: 7}}}, func() core.Value { return &ConstructorUpdateBusinessBotCallbackQuery_1EA2FDA7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelMessageForwards", Constructor: 0xd29a27f4, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "forwards", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateChannelMessageForwards_D29A27F4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelParticipant", Constructor: 0x985d3abb, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "via_chatlist", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "channel_id", Type: "long", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "actor_id", Type: "long", Flag: -1, Index: 4}, {Name: "user_id", Type: "long", Flag: -1, Index: 5}, {Name: "prev_participant", Type: "flags.0?ChannelParticipant", Flag: 0, Index: 6}, {Name: "new_participant", Type: "flags.1?ChannelParticipant", Flag: 1, Index: 7}, {Name: "invite", Type: "flags.2?ExportedChatInvite", Flag: 2, Index: 8}, {Name: "qts", Type: "int", Flag: -1, Index: 9}}}, func() core.Value { return &ConstructorUpdateChannelParticipant_985D3ABB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelUserTyping", Constructor: 0x8c88c923, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel_id", Type: "long", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "from_id", Type: "Peer", Flag: -1, Index: 3}, {Name: "action", Type: "SendMessageAction", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateChannelUserTyping_8C88C923{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelViewForumAsMessages", Constructor: 0x07b68920, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateChannelViewForumAsMessages_07B68920{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChat", Constructor: 0xf89a6a4e, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateChat_F89A6A4E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatParticipant", Constructor: 0xd087663a, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "chat_id", Type: "long", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "actor_id", Type: "long", Flag: -1, Index: 3}, {Name: "user_id", Type: "long", Flag: -1, Index: 4}, {Name: "prev_participant", Type: "flags.0?ChatParticipant", Flag: 0, Index: 5}, {Name: "new_participant", Type: "flags.1?ChatParticipant", Flag: 1, Index: 6}, {Name: "invite", Type: "flags.2?ExportedChatInvite", Flag: 2, Index: 7}, {Name: "qts", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorUpdateChatParticipant_D087663A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatParticipantRank", Constructor: 0xbd8367b9, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "rank", Type: "string", Flag: -1, Index: 2}, {Name: "version", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateChatParticipantRank_BD8367B9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDeleteEphemeralMessages", Constructor: 0x56dbfcf8, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "ids", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateDeleteEphemeralMessages_56DBFCF8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDeleteGroupCallMessages", Constructor: 0x3e85e92c, Result: "Update", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateDeleteGroupCallMessages_3E85E92C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDeleteQuickReply", Constructor: 0x53e6f1ec, Result: "Update", Function: false, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateDeleteQuickReply_53E6F1EC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDeleteQuickReplyMessages", Constructor: 0x566fe7cd, Result: "Update", Function: false, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateDeleteQuickReplyMessages_566FE7CD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDialogFilter", Constructor: 0x26ffde7d, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "filter", Type: "flags.0?DialogFilter", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorUpdateDialogFilter_26FFDE7D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDialogFilterOrder", Constructor: 0xa5d72105, Result: "Update", Function: false, Fields: []core.Field{{Name: "order", Type: "Vector<int>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateDialogFilterOrder_A5D72105{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDialogFilters", Constructor: 0x3504914f, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateDialogFilters_3504914F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEditEphemeralMessage", Constructor: 0x4bbb8f01, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "EphemeralMessage", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateEditEphemeralMessage_4BBB8F01{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEditForumTopic", Constructor: 0x2366665c, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "topic_id", Type: "int", Flag: -1, Index: 2}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "icon_emoji_id", Type: "flags.1?long", Flag: 1, Index: 4}, {Name: "closed", Type: "flags.2?Bool", Flag: 2, Index: 5}, {Name: "hidden", Type: "flags.3?Bool", Flag: 3, Index: 6}}}, func() core.Value { return &ConstructorUpdateEditForumTopic_2366665C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEmojiGameInfo", Constructor: 0xfb9c547a, Result: "Update", Function: false, Fields: []core.Field{{Name: "info", Type: "messages.EmojiGameInfo", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateEmojiGameInfo_FB9C547A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEphemeralBotCallbackQuery", Constructor: 0x7c1079d6, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "peer", Type: "flags.0?Peer", Flag: 0, Index: 3}, {Name: "msg_id", Type: "int", Flag: -1, Index: 4}, {Name: "data", Type: "bytes", Flag: -1, Index: 5}, {Name: "chat_instance", Type: "flags.1?long", Flag: 1, Index: 6}, {Name: "message", Type: "EphemeralMessage", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorUpdateEphemeralBotCallbackQuery_7C1079D6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateGroupCall", Constructor: 0x9d2216e0, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "live_story", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "peer", Type: "flags.1?Peer", Flag: 1, Index: 2}, {Name: "call", Type: "GroupCall", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateGroupCall_9D2216E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateGroupCallChainBlocks", Constructor: 0xa477288f, Result: "Update", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "sub_chain_id", Type: "int", Flag: -1, Index: 1}, {Name: "blocks", Type: "Vector<bytes>", Flag: -1, Index: 2}, {Name: "next_offset", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateGroupCallChainBlocks_A477288F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateGroupCallConnection", Constructor: 0x0b783982, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "presentation", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "params", Type: "DataJSON", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateGroupCallConnection_0B783982{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateGroupCallEncryptedMessage", Constructor: 0xc957a766, Result: "Update", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "from_id", Type: "Peer", Flag: -1, Index: 1}, {Name: "encrypted_message", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateGroupCallEncryptedMessage_C957A766{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateGroupCallMessage", Constructor: 0xd8326f0d, Result: "Update", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "message", Type: "GroupCallMessage", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateGroupCallMessage_D8326F0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateGroupCallParticipants", Constructor: 0xf2ebdb4e, Result: "Update", Function: false, Fields: []core.Field{{Name: "call", Type: "InputGroupCall", Flag: -1, Index: 0}, {Name: "participants", Type: "Vector<GroupCallParticipant>", Flag: -1, Index: 1}, {Name: "version", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateGroupCallParticipants_F2EBDB4E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateInlineBotWidgetQuery", Constructor: 0xa5f07e08, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "query_type", Type: "WidgetQueryType", Flag: -1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}, {Name: "inline_message_id", Type: "InputBotInlineMessageID", Flag: -1, Index: 4}, {Name: "chat_instance", Type: "long", Flag: -1, Index: 5}, {Name: "chat_type", Type: "string", Flag: -1, Index: 6}, {Name: "data", Type: "bytes", Flag: -1, Index: 7}, {Name: "widget_id", Type: "flags.0?long", Flag: 0, Index: 8}, {Name: "wallet_card", Type: "flags.1?wallet.Card", Flag: 1, Index: 9}}}, func() core.Value { return &ConstructorUpdateInlineBotWidgetQuery_A5F07E08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateJoinChatWebViewDecision", Constructor: 0xbdac7e70, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "result", Type: "JoinChatBotResult", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateJoinChatWebViewDecision_BDAC7E70{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateManagedBot", Constructor: 0x4880ed9a, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "bot_id", Type: "long", Flag: -1, Index: 1}, {Name: "qts", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateManagedBot_4880ED9A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMessageExtendedMedia", Constructor: 0xd5a41724, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "extended_media", Type: "Vector<MessageExtendedMedia>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateMessageExtendedMedia_D5A41724{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMessageReactions", Constructor: 0x1e297bfa, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "msg_id", Type: "int", Flag: -1, Index: 2}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "saved_peer_id", Type: "flags.1?Peer", Flag: 1, Index: 4}, {Name: "reactions", Type: "MessageReactions", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdateMessageReactions_1E297BFA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMessageWidgetData", Constructor: 0xbbb078dd, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "msg_id", Type: "int", Flag: -1, Index: 2}, {Name: "public_data", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "public_data_hash", Type: "flags.0?long", Flag: 0, Index: 4}, {Name: "chat_data", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "pts", Type: "int", Flag: -1, Index: 6}, {Name: "pts_count", Type: "int", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorUpdateMessageWidgetData_BBB078DD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMonoForumNoPaidException", Constructor: 0x9f812b08, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "exception", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel_id", Type: "long", Flag: -1, Index: 2}, {Name: "saved_peer_id", Type: "Peer", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateMonoForumNoPaidException_9F812B08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMoveStickerSetToTop", Constructor: 0x86fccf85, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "masks", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojis", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "stickerset", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateMoveStickerSetToTop_86FCCF85{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewBotConnection", Constructor: 0xb22083a6, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "confirmed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "bot_id", Type: "long", Flag: -1, Index: 2}, {Name: "date", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "device", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "location", Type: "flags.1?string", Flag: 1, Index: 5}}}, func() core.Value { return &ConstructorUpdateNewBotConnection_B22083A6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewEphemeralMessage", Constructor: 0x20bcbba1, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "EphemeralMessage", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateNewEphemeralMessage_20BCBBA1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewQuickReply", Constructor: 0xf53da717, Result: "Update", Function: false, Fields: []core.Field{{Name: "quick_reply", Type: "QuickReply", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateNewQuickReply_F53DA717{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewStoryReaction", Constructor: 0x1824e40b, Result: "Update", Function: false, Fields: []core.Field{{Name: "story_id", Type: "int", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "reaction", Type: "Reaction", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateNewStoryReaction_1824E40B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePaidReactionPrivacy", Constructor: 0x8b725fce, Result: "Update", Function: false, Fields: []core.Field{{Name: "private", Type: "PaidReactionPrivacy", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdatePaidReactionPrivacy_8B725FCE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePeerBlocked", Constructor: 0xebe07752, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "blocked", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "blocked_my_stories_from", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer_id", Type: "Peer", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdatePeerBlocked_EBE07752{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePeerHistoryTTL", Constructor: 0xbb9bb9a5, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "ttl_period", Type: "flags.0?int", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorUpdatePeerHistoryTTL_BB9BB9A5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePeerWallpaper", Constructor: 0xae3f101d, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "wallpaper_overridden", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "wallpaper", Type: "flags.0?WallPaper", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorUpdatePeerWallpaper_AE3F101D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePendingJoinRequests", Constructor: 0x7063c3db, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "requests_pending", Type: "int", Flag: -1, Index: 1}, {Name: "recent_requesters", Type: "Vector<long>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdatePendingJoinRequests_7063C3DB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePhoneCallSignalingData", Constructor: 0x2661bf09, Result: "Update", Function: false, Fields: []core.Field{{Name: "phone_call_id", Type: "long", Flag: -1, Index: 0}, {Name: "data", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdatePhoneCallSignalingData_2661BF09{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePinnedChannelMessages", Constructor: 0x5bb98608, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "channel_id", Type: "long", Flag: -1, Index: 2}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 3}, {Name: "pts", Type: "int", Flag: -1, Index: 4}, {Name: "pts_count", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdatePinnedChannelMessages_5BB98608{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePinnedForumTopic", Constructor: 0x683b2c52, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "topic_id", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdatePinnedForumTopic_683B2C52{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePinnedForumTopics", Constructor: 0xdef143d0, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "order", Type: "flags.0?Vector<int>", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorUpdatePinnedForumTopics_DEF143D0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePinnedMessages", Constructor: 0xed85eab5, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 3}, {Name: "pts", Type: "int", Flag: -1, Index: 4}, {Name: "pts_count", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdatePinnedMessages_ED85EAB5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePinnedSavedDialogs", Constructor: 0x686c85a6, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "order", Type: "flags.0?Vector<DialogPeer>", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorUpdatePinnedSavedDialogs_686C85A6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateQuickReplies", Constructor: 0xf9470ab2, Result: "Update", Function: false, Fields: []core.Field{{Name: "quick_replies", Type: "Vector<QuickReply>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateQuickReplies_F9470AB2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateQuickReplyMessage", Constructor: 0x3e050d0f, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateQuickReplyMessage_3E050D0F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadChannelDiscussionInbox", Constructor: 0xd6b19546, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel_id", Type: "long", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "int", Flag: -1, Index: 2}, {Name: "read_max_id", Type: "int", Flag: -1, Index: 3}, {Name: "broadcast_id", Type: "flags.0?long", Flag: 0, Index: 4}, {Name: "broadcast_post", Type: "flags.0?int", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorUpdateReadChannelDiscussionInbox_D6B19546{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadChannelDiscussionOutbox", Constructor: 0x695c9e7c, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "top_msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "read_max_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateReadChannelDiscussionOutbox_695C9E7C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadFeaturedEmojiStickers", Constructor: 0xfb4c496c, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateReadFeaturedEmojiStickers_FB4C496C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadMonoForumInbox", Constructor: 0x77b0e372, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "saved_peer_id", Type: "Peer", Flag: -1, Index: 1}, {Name: "read_max_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateReadMonoForumInbox_77B0E372{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadMonoForumOutbox", Constructor: 0xa4a79376, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "saved_peer_id", Type: "Peer", Flag: -1, Index: 1}, {Name: "read_max_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateReadMonoForumOutbox_A4A79376{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadStories", Constructor: 0xf74e932b, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "max_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateReadStories_F74E932B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateRecentEmojiStatuses", Constructor: 0x30f443db, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateRecentEmojiStatuses_30F443DB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateRecentReactions", Constructor: 0x6f7863f4, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateRecentReactions_6F7863F4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSavedDialogPinned", Constructor: 0xaeaf9e74, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "DialogPeer", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateSavedDialogPinned_AEAF9E74{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSavedReactionTags", Constructor: 0x39c67432, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateSavedReactionTags_39C67432{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSavedRingtones", Constructor: 0x74d8be99, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateSavedRingtones_74D8BE99{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSentPhoneCode", Constructor: 0x504aa18f, Result: "Update", Function: false, Fields: []core.Field{{Name: "sent_code", Type: "auth.SentCode", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateSentPhoneCode_504AA18F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSentStoryReaction", Constructor: 0x7d627683, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "story_id", Type: "int", Flag: -1, Index: 1}, {Name: "reaction", Type: "Reaction", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateSentStoryReaction_7D627683{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSentWalletTransaction", Constructor: 0xb1434d4a, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "gasless", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "msg_hash", Type: "string", Flag: -1, Index: 2}, {Name: "transaction", Type: "flags.1?WalletTransaction", Flag: 1, Index: 3}}}, func() core.Value { return &ConstructorUpdateSentWalletTransaction_B1434D4A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateShort", Constructor: 0x78d4dec1, Result: "Updates", Function: false, Fields: []core.Field{{Name: "update", Type: "Update", Flag: -1, Index: 0}, {Name: "date", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateShort_78D4DEC1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateShortChatMessage", Constructor: 0x4d6deea5, Result: "Updates", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "out", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "mentioned", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "media_unread", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "silent", Type: "flags.13?true", Flag: 13, Index: 4}, {Name: "id", Type: "int", Flag: -1, Index: 5}, {Name: "from_id", Type: "long", Flag: -1, Index: 6}, {Name: "chat_id", Type: "long", Flag: -1, Index: 7}, {Name: "message", Type: "string", Flag: -1, Index: 8}, {Name: "pts", Type: "int", Flag: -1, Index: 9}, {Name: "pts_count", Type: "int", Flag: -1, Index: 10}, {Name: "date", Type: "int", Flag: -1, Index: 11}, {Name: "fwd_from", Type: "flags.2?MessageFwdHeader", Flag: 2, Index: 12}, {Name: "via_bot_id", Type: "flags.11?long", Flag: 11, Index: 13}, {Name: "reply_to", Type: "flags.3?MessageReplyHeader", Flag: 3, Index: 14}, {Name: "entities", Type: "flags.7?Vector<MessageEntity>", Flag: 7, Index: 15}, {Name: "ttl_period", Type: "flags.25?int", Flag: 25, Index: 16}}}, func() core.Value { return &ConstructorUpdateShortChatMessage_4D6DEEA5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateShortMessage", Constructor: 0x313bc7f8, Result: "Updates", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "out", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "mentioned", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "media_unread", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "silent", Type: "flags.13?true", Flag: 13, Index: 4}, {Name: "id", Type: "int", Flag: -1, Index: 5}, {Name: "user_id", Type: "long", Flag: -1, Index: 6}, {Name: "message", Type: "string", Flag: -1, Index: 7}, {Name: "pts", Type: "int", Flag: -1, Index: 8}, {Name: "pts_count", Type: "int", Flag: -1, Index: 9}, {Name: "date", Type: "int", Flag: -1, Index: 10}, {Name: "fwd_from", Type: "flags.2?MessageFwdHeader", Flag: 2, Index: 11}, {Name: "via_bot_id", Type: "flags.11?long", Flag: 11, Index: 12}, {Name: "reply_to", Type: "flags.3?MessageReplyHeader", Flag: 3, Index: 13}, {Name: "entities", Type: "flags.7?Vector<MessageEntity>", Flag: 7, Index: 14}, {Name: "ttl_period", Type: "flags.25?int", Flag: 25, Index: 15}}}, func() core.Value { return &ConstructorUpdateShortMessage_313BC7F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateShortSentMessage", Constructor: 0x9015e101, Result: "Updates", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "out", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "pts", Type: "int", Flag: -1, Index: 3}, {Name: "pts_count", Type: "int", Flag: -1, Index: 4}, {Name: "date", Type: "int", Flag: -1, Index: 5}, {Name: "media", Type: "flags.9?MessageMedia", Flag: 9, Index: 6}, {Name: "entities", Type: "flags.7?Vector<MessageEntity>", Flag: 7, Index: 7}, {Name: "ttl_period", Type: "flags.25?int", Flag: 25, Index: 8}}}, func() core.Value { return &ConstructorUpdateShortSentMessage_9015E101{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSmsJob", Constructor: 0xf16269d4, Result: "Update", Function: false, Fields: []core.Field{{Name: "job_id", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateSmsJob_F16269D4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStarGiftAuctionState", Constructor: 0x48e246c2, Result: "Update", Function: false, Fields: []core.Field{{Name: "gift_id", Type: "long", Flag: -1, Index: 0}, {Name: "state", Type: "StarGiftAuctionState", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateStarGiftAuctionState_48E246C2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStarGiftAuctionUserState", Constructor: 0xdc58f31e, Result: "Update", Function: false, Fields: []core.Field{{Name: "gift_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_state", Type: "StarGiftAuctionUserState", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateStarGiftAuctionUserState_DC58F31E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStarGiftCraftFail", Constructor: 0xac072444, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateStarGiftCraftFail_AC072444{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStarsBalance", Constructor: 0x4e80a379, Result: "Update", Function: false, Fields: []core.Field{{Name: "balance", Type: "StarsAmount", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateStarsBalance_4E80A379{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStarsRevenueStatus", Constructor: 0xa584b019, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "status", Type: "StarsRevenueStatus", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateStarsRevenueStatus_A584B019{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStoriesStealthMode", Constructor: 0x2c084dc1, Result: "Update", Function: false, Fields: []core.Field{{Name: "stealth_mode", Type: "StoriesStealthMode", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateStoriesStealthMode_2C084DC1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStory", Constructor: 0x75b3b798, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "story", Type: "StoryItem", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateStory_75B3B798{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStoryID", Constructor: 0x1bf335b9, Result: "Update", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "random_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateStoryID_1BF335B9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateTranscribedAudio", Constructor: 0x0084cd5a, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pending", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "msg_id", Type: "int", Flag: -1, Index: 3}, {Name: "transcription_id", Type: "long", Flag: -1, Index: 4}, {Name: "text", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdateTranscribedAudio_0084CD5A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateTranscribedAudioFile", Constructor: 0x734c2e7b, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pending", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "transcription_id", Type: "long", Flag: -1, Index: 2}, {Name: "text", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateTranscribedAudioFile_734C2E7B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateUser", Constructor: 0x20529438, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateUser_20529438{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateUserEmojiStatus", Constructor: 0x28373599, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "emoji_status", Type: "EmojiStatus", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateUserEmojiStatus_28373599{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWalletGaslessInfo", Constructor: 0xa8ae1cac, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "available", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "left", Type: "int", Flag: -1, Index: 2}, {Name: "reset_at", Type: "int", Flag: -1, Index: 3}, {Name: "min_amount", Type: "long", Flag: -1, Index: 4}, {Name: "relayer_address", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdateWalletGaslessInfo_A8AE1CAC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWalletState", Constructor: 0x6ac3f2aa, Result: "Update", Function: false, Fields: []core.Field{{Name: "state", Type: "WalletState", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateWalletState_6AC3F2AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWalletTonConnectPendingDisconnect", Constructor: 0xd1ee8199, Result: "Update", Function: false, Fields: []core.Field{{Name: "session_ids", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateWalletTonConnectPendingDisconnect_D1EE8199{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWalletTonConnectSession", Constructor: 0x50a38e0e, Result: "Update", Function: false, Fields: []core.Field{{Name: "session", Type: "TonConnectSession", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateWalletTonConnectSession_50A38E0E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWebBrowserException", Constructor: 0x140502d1, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "delete", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "open_external_browser", Type: "flags.0?Bool", Flag: 0, Index: 2}, {Name: "exception", Type: "WebDomainException", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateWebBrowserException_140502D1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWebBrowserSettings", Constructor: 0xc39a2ade, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "open_external_browser", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "display_close_button", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorUpdateWebBrowserSettings_C39A2ADE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWebViewResultSent", Constructor: 0x1592b79d, Result: "Update", Function: false, Fields: []core.Field{{Name: "query_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateWebViewResultSent_1592B79D{} }); err != nil {
		return err
	}
	return nil
}
