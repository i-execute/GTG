package base03

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedAccountDaysTTL interface {
	core.Value
	isBoxedAccountDaysTTL()
}
type BoxedAuthorization interface {
	core.Value
	isBoxedAuthorization()
}
type BoxedBotCommand interface {
	core.Value
	isBoxedBotCommand()
}
type BoxedBotInfo interface {
	core.Value
	isBoxedBotInfo()
}
type BoxedBotInlineMessage interface {
	core.Value
	isBoxedBotInlineMessage()
}
type BoxedChannelMessagesFilter interface {
	core.Value
	isBoxedChannelMessagesFilter()
}
type BoxedChannelParticipant interface {
	core.Value
	isBoxedChannelParticipant()
}
type BoxedChannelParticipantsFilter interface {
	core.Value
	isBoxedChannelParticipantsFilter()
}
type BoxedChatInvite interface {
	core.Value
	isBoxedChatInvite()
}
type BoxedDocumentAttribute interface {
	core.Value
	isBoxedDocumentAttribute()
}
type BoxedExportedChatInvite interface {
	core.Value
	isBoxedExportedChatInvite()
}
type BoxedInputBotInlineMessage interface {
	core.Value
	isBoxedInputBotInlineMessage()
}
type BoxedInputBotInlineResult interface {
	core.Value
	isBoxedInputBotInlineResult()
}
type BoxedInputChannel interface {
	core.Value
	isBoxedInputChannel()
}
type BoxedInputPrivacyKey interface {
	core.Value
	isBoxedInputPrivacyKey()
}
type BoxedInputPrivacyRule interface {
	core.Value
	isBoxedInputPrivacyRule()
}
type BoxedInputStickerSet interface {
	core.Value
	isBoxedInputStickerSet()
}
type BoxedKeyboardButton interface {
	core.Value
	isBoxedKeyboardButton()
}
type BoxedKeyboardButtonRow interface {
	core.Value
	isBoxedKeyboardButtonRow()
}
type BoxedMessageEntity interface {
	core.Value
	isBoxedMessageEntity()
}
type BoxedMessageRange interface {
	core.Value
	isBoxedMessageRange()
}
type BoxedPrivacyKey interface {
	core.Value
	isBoxedPrivacyKey()
}
type BoxedPrivacyRule interface {
	core.Value
	isBoxedPrivacyRule()
}
type BoxedReceivedNotifyMessage interface {
	core.Value
	isBoxedReceivedNotifyMessage()
}
type BoxedReplyMarkup interface {
	core.Value
	isBoxedReplyMarkup()
}
type BoxedStickerPack interface {
	core.Value
	isBoxedStickerPack()
}
type BoxedStickerSet interface {
	core.Value
	isBoxedStickerSet()
}
type BoxedWebPage interface {
	core.Value
	isBoxedWebPage()
}

type ConstructorAccountDaysTTL_B8D0AFDF struct {
	FDays1 int32
}

func (*ConstructorAccountDaysTTL_B8D0AFDF) TLID() uint32           { return 0xb8d0afdf }
func (*ConstructorAccountDaysTTL_B8D0AFDF) TLName() string         { return "accountDaysTTL" }
func (*ConstructorAccountDaysTTL_B8D0AFDF) isBoxedAccountDaysTTL() {}
func NewConstructorAccountDaysTTL_B8D0AFDF() *ConstructorAccountDaysTTL_B8D0AFDF {
	return &ConstructorAccountDaysTTL_B8D0AFDF{}
}

type ConstructorAuthorization_AD01D61D struct {
	FFlags1                     uint32
	FCurrent2                   bool
	FOfficialApp3               bool
	FPasswordPending4           bool
	FEncryptedRequestsDisabled5 bool
	FCallRequestsDisabled6      bool
	FUnconfirmed7               bool
	FHash8                      int64
	FDeviceModel9               core.String
	FPlatform10                 core.String
	FSystemVersion11            core.String
	FApiId12                    int32
	FAppName13                  core.String
	FAppVersion14               core.String
	FDateCreated15              int32
	FDateActive16               int32
	FIp17                       core.String
	FCountry18                  core.String
	FRegion19                   core.String
}

func (*ConstructorAuthorization_AD01D61D) TLID() uint32          { return 0xad01d61d }
func (*ConstructorAuthorization_AD01D61D) TLName() string        { return "authorization" }
func (*ConstructorAuthorization_AD01D61D) isBoxedAuthorization() {}
func NewConstructorAuthorization_AD01D61D() *ConstructorAuthorization_AD01D61D {
	return &ConstructorAuthorization_AD01D61D{}
}

type ConstructorBotCommand_9852D6D2 struct {
	FFlags1       uint32
	FEphemeral2   bool
	FCommand3     core.String
	FDescription4 core.String
}

func (*ConstructorBotCommand_9852D6D2) TLID() uint32       { return 0x9852d6d2 }
func (*ConstructorBotCommand_9852D6D2) TLName() string     { return "botCommand" }
func (*ConstructorBotCommand_9852D6D2) isBoxedBotCommand() {}
func NewConstructorBotCommand_9852D6D2() *ConstructorBotCommand_9852D6D2 {
	return &ConstructorBotCommand_9852D6D2{}
}

type ConstructorBotInfo_4D8A0299 struct {
	FFlags1               uint32
	FHasPreviewMedias2    bool
	FUserId3              *int64
	FDescription4         *core.String
	FDescriptionPhoto5    core.Value
	FDescriptionDocument6 core.Value
	FCommands7            *[]core.Value
	FMenuButton8          core.Value
	FPrivacyPolicyUrl9    *core.String
	FAppSettings10        core.Value
	FVerifierSettings11   core.Value
}

func (*ConstructorBotInfo_4D8A0299) TLID() uint32    { return 0x4d8a0299 }
func (*ConstructorBotInfo_4D8A0299) TLName() string  { return "botInfo" }
func (*ConstructorBotInfo_4D8A0299) isBoxedBotInfo() {}
func NewConstructorBotInfo_4D8A0299() *ConstructorBotInfo_4D8A0299 {
	return &ConstructorBotInfo_4D8A0299{}
}

type ConstructorBotInlineMessageMediaAuto_764CF810 struct {
	FFlags1       uint32
	FInvertMedia2 bool
	FMessage3     core.String
	FEntities4    *[]core.Value
	FReplyMarkup5 core.Value
}

func (*ConstructorBotInlineMessageMediaAuto_764CF810) TLID() uint32 { return 0x764cf810 }
func (*ConstructorBotInlineMessageMediaAuto_764CF810) TLName() string {
	return "botInlineMessageMediaAuto"
}
func (*ConstructorBotInlineMessageMediaAuto_764CF810) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageMediaAuto_764CF810() *ConstructorBotInlineMessageMediaAuto_764CF810 {
	return &ConstructorBotInlineMessageMediaAuto_764CF810{}
}

type ConstructorBotInlineMessageMediaContact_18D1CDC2 struct {
	FFlags1       uint32
	FPhoneNumber2 core.String
	FFirstName3   core.String
	FLastName4    core.String
	FVcard5       core.String
	FReplyMarkup6 core.Value
}

func (*ConstructorBotInlineMessageMediaContact_18D1CDC2) TLID() uint32 { return 0x18d1cdc2 }
func (*ConstructorBotInlineMessageMediaContact_18D1CDC2) TLName() string {
	return "botInlineMessageMediaContact"
}
func (*ConstructorBotInlineMessageMediaContact_18D1CDC2) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageMediaContact_18D1CDC2() *ConstructorBotInlineMessageMediaContact_18D1CDC2 {
	return &ConstructorBotInlineMessageMediaContact_18D1CDC2{}
}

type ConstructorBotInlineMessageMediaGeo_051846FD struct {
	FFlags1                       uint32
	FGeo2                         core.Value
	FHeading3                     *int32
	FPeriod4                      *int32
	FProximityNotificationRadius5 *int32
	FReplyMarkup6                 core.Value
}

func (*ConstructorBotInlineMessageMediaGeo_051846FD) TLID() uint32 { return 0x051846fd }
func (*ConstructorBotInlineMessageMediaGeo_051846FD) TLName() string {
	return "botInlineMessageMediaGeo"
}
func (*ConstructorBotInlineMessageMediaGeo_051846FD) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageMediaGeo_051846FD() *ConstructorBotInlineMessageMediaGeo_051846FD {
	return &ConstructorBotInlineMessageMediaGeo_051846FD{}
}

type ConstructorBotInlineMessageMediaInvoice_354A9B09 struct {
	FFlags1                    uint32
	FShippingAddressRequested2 bool
	FTest3                     bool
	FTitle4                    core.String
	FDescription5              core.String
	FPhoto6                    core.Value
	FCurrency7                 core.String
	FTotalAmount8              int64
	FReplyMarkup9              core.Value
}

func (*ConstructorBotInlineMessageMediaInvoice_354A9B09) TLID() uint32 { return 0x354a9b09 }
func (*ConstructorBotInlineMessageMediaInvoice_354A9B09) TLName() string {
	return "botInlineMessageMediaInvoice"
}
func (*ConstructorBotInlineMessageMediaInvoice_354A9B09) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageMediaInvoice_354A9B09() *ConstructorBotInlineMessageMediaInvoice_354A9B09 {
	return &ConstructorBotInlineMessageMediaInvoice_354A9B09{}
}

type ConstructorBotInlineMessageMediaVenue_8A86659C struct {
	FFlags1       uint32
	FGeo2         core.Value
	FTitle3       core.String
	FAddress4     core.String
	FProvider5    core.String
	FVenueId6     core.String
	FVenueType7   core.String
	FReplyMarkup8 core.Value
}

func (*ConstructorBotInlineMessageMediaVenue_8A86659C) TLID() uint32 { return 0x8a86659c }
func (*ConstructorBotInlineMessageMediaVenue_8A86659C) TLName() string {
	return "botInlineMessageMediaVenue"
}
func (*ConstructorBotInlineMessageMediaVenue_8A86659C) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageMediaVenue_8A86659C() *ConstructorBotInlineMessageMediaVenue_8A86659C {
	return &ConstructorBotInlineMessageMediaVenue_8A86659C{}
}

type ConstructorBotInlineMessageMediaWebPage_809AD9A6 struct {
	FFlags1           uint32
	FInvertMedia2     bool
	FForceLargeMedia3 bool
	FForceSmallMedia4 bool
	FManual5          bool
	FSafe6            bool
	FMessage7         core.String
	FEntities8        *[]core.Value
	FUrl9             core.String
	FReplyMarkup10    core.Value
}

func (*ConstructorBotInlineMessageMediaWebPage_809AD9A6) TLID() uint32 { return 0x809ad9a6 }
func (*ConstructorBotInlineMessageMediaWebPage_809AD9A6) TLName() string {
	return "botInlineMessageMediaWebPage"
}
func (*ConstructorBotInlineMessageMediaWebPage_809AD9A6) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageMediaWebPage_809AD9A6() *ConstructorBotInlineMessageMediaWebPage_809AD9A6 {
	return &ConstructorBotInlineMessageMediaWebPage_809AD9A6{}
}

type ConstructorBotInlineMessageRichMessage_0A617E7B struct {
	FFlags1       uint32
	FReplyMarkup2 core.Value
	FRichMessage3 core.Value
}

func (*ConstructorBotInlineMessageRichMessage_0A617E7B) TLID() uint32 { return 0x0a617e7b }
func (*ConstructorBotInlineMessageRichMessage_0A617E7B) TLName() string {
	return "botInlineMessageRichMessage"
}
func (*ConstructorBotInlineMessageRichMessage_0A617E7B) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageRichMessage_0A617E7B() *ConstructorBotInlineMessageRichMessage_0A617E7B {
	return &ConstructorBotInlineMessageRichMessage_0A617E7B{}
}

type ConstructorBotInlineMessageText_8C7F65E2 struct {
	FFlags1       uint32
	FNoWebpage2   bool
	FInvertMedia3 bool
	FMessage4     core.String
	FEntities5    *[]core.Value
	FReplyMarkup6 core.Value
}

func (*ConstructorBotInlineMessageText_8C7F65E2) TLID() uint32             { return 0x8c7f65e2 }
func (*ConstructorBotInlineMessageText_8C7F65E2) TLName() string           { return "botInlineMessageText" }
func (*ConstructorBotInlineMessageText_8C7F65E2) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageText_8C7F65E2() *ConstructorBotInlineMessageText_8C7F65E2 {
	return &ConstructorBotInlineMessageText_8C7F65E2{}
}

type ConstructorBotInlineMessageWidget_BAA17834 struct {
	FFlags1          uint32
	FInvertMedia2    bool
	FWidth3          int32
	FHeight4         int32
	FPayload5        core.Bytes
	FPublicData6     *core.String
	FPublicDataHash7 *int64
	FChatData8       *core.String
	FReplyMarkup9    core.Value
	FWidgetId10      *int64
	FMessage11       core.String
	FEntities12      *[]core.Value
}

func (*ConstructorBotInlineMessageWidget_BAA17834) TLID() uint32             { return 0xbaa17834 }
func (*ConstructorBotInlineMessageWidget_BAA17834) TLName() string           { return "botInlineMessageWidget" }
func (*ConstructorBotInlineMessageWidget_BAA17834) isBoxedBotInlineMessage() {}
func NewConstructorBotInlineMessageWidget_BAA17834() *ConstructorBotInlineMessageWidget_BAA17834 {
	return &ConstructorBotInlineMessageWidget_BAA17834{}
}

type ConstructorChannelMessagesFilter_CD77D957 struct {
	FFlags1              uint32
	FExcludeNewMessages2 bool
	FRanges3             []core.Value
}

func (*ConstructorChannelMessagesFilter_CD77D957) TLID() uint32                  { return 0xcd77d957 }
func (*ConstructorChannelMessagesFilter_CD77D957) TLName() string                { return "channelMessagesFilter" }
func (*ConstructorChannelMessagesFilter_CD77D957) isBoxedChannelMessagesFilter() {}
func NewConstructorChannelMessagesFilter_CD77D957() *ConstructorChannelMessagesFilter_CD77D957 {
	return &ConstructorChannelMessagesFilter_CD77D957{}
}

type ConstructorChannelMessagesFilterEmpty_94D42EE7 struct {
}

func (*ConstructorChannelMessagesFilterEmpty_94D42EE7) TLID() uint32 { return 0x94d42ee7 }
func (*ConstructorChannelMessagesFilterEmpty_94D42EE7) TLName() string {
	return "channelMessagesFilterEmpty"
}
func (*ConstructorChannelMessagesFilterEmpty_94D42EE7) isBoxedChannelMessagesFilter() {}
func NewConstructorChannelMessagesFilterEmpty_94D42EE7() *ConstructorChannelMessagesFilterEmpty_94D42EE7 {
	return &ConstructorChannelMessagesFilterEmpty_94D42EE7{}
}

type ConstructorChannelParticipant_1BD54456 struct {
	FFlags1                 uint32
	FUserId2                int64
	FDate3                  int32
	FSubscriptionUntilDate4 *int32
	FRank5                  *core.String
}

func (*ConstructorChannelParticipant_1BD54456) TLID() uint32               { return 0x1bd54456 }
func (*ConstructorChannelParticipant_1BD54456) TLName() string             { return "channelParticipant" }
func (*ConstructorChannelParticipant_1BD54456) isBoxedChannelParticipant() {}
func NewConstructorChannelParticipant_1BD54456() *ConstructorChannelParticipant_1BD54456 {
	return &ConstructorChannelParticipant_1BD54456{}
}

type ConstructorChannelParticipantAdmin_34C3BB53 struct {
	FFlags1       uint32
	FCanEdit2     bool
	FSelf3        bool
	FUserId4      int64
	FInviterId5   *int64
	FPromotedBy6  int64
	FDate7        int32
	FAdminRights8 core.Value
	FRank9        *core.String
}

func (*ConstructorChannelParticipantAdmin_34C3BB53) TLID() uint32               { return 0x34c3bb53 }
func (*ConstructorChannelParticipantAdmin_34C3BB53) TLName() string             { return "channelParticipantAdmin" }
func (*ConstructorChannelParticipantAdmin_34C3BB53) isBoxedChannelParticipant() {}
func NewConstructorChannelParticipantAdmin_34C3BB53() *ConstructorChannelParticipantAdmin_34C3BB53 {
	return &ConstructorChannelParticipantAdmin_34C3BB53{}
}

type ConstructorChannelParticipantBanned_D5F0AD91 struct {
	FFlags1        uint32
	FLeft2         bool
	FPeer3         core.Value
	FKickedBy4     int64
	FDate5         int32
	FBannedRights6 core.Value
	FRank7         *core.String
}

func (*ConstructorChannelParticipantBanned_D5F0AD91) TLID() uint32 { return 0xd5f0ad91 }
func (*ConstructorChannelParticipantBanned_D5F0AD91) TLName() string {
	return "channelParticipantBanned"
}
func (*ConstructorChannelParticipantBanned_D5F0AD91) isBoxedChannelParticipant() {}
func NewConstructorChannelParticipantBanned_D5F0AD91() *ConstructorChannelParticipantBanned_D5F0AD91 {
	return &ConstructorChannelParticipantBanned_D5F0AD91{}
}

type ConstructorChannelParticipantCreator_2FE601D3 struct {
	FFlags1       uint32
	FUserId2      int64
	FAdminRights3 core.Value
	FRank4        *core.String
}

func (*ConstructorChannelParticipantCreator_2FE601D3) TLID() uint32 { return 0x2fe601d3 }
func (*ConstructorChannelParticipantCreator_2FE601D3) TLName() string {
	return "channelParticipantCreator"
}
func (*ConstructorChannelParticipantCreator_2FE601D3) isBoxedChannelParticipant() {}
func NewConstructorChannelParticipantCreator_2FE601D3() *ConstructorChannelParticipantCreator_2FE601D3 {
	return &ConstructorChannelParticipantCreator_2FE601D3{}
}

type ConstructorChannelParticipantLeft_1B03F006 struct {
	FPeer1 core.Value
}

func (*ConstructorChannelParticipantLeft_1B03F006) TLID() uint32               { return 0x1b03f006 }
func (*ConstructorChannelParticipantLeft_1B03F006) TLName() string             { return "channelParticipantLeft" }
func (*ConstructorChannelParticipantLeft_1B03F006) isBoxedChannelParticipant() {}
func NewConstructorChannelParticipantLeft_1B03F006() *ConstructorChannelParticipantLeft_1B03F006 {
	return &ConstructorChannelParticipantLeft_1B03F006{}
}

type ConstructorChannelParticipantSelf_A9478A1A struct {
	FFlags1                 uint32
	FViaRequest2            bool
	FUserId3                int64
	FInviterId4             int64
	FDate5                  int32
	FSubscriptionUntilDate6 *int32
	FRank7                  *core.String
}

func (*ConstructorChannelParticipantSelf_A9478A1A) TLID() uint32               { return 0xa9478a1a }
func (*ConstructorChannelParticipantSelf_A9478A1A) TLName() string             { return "channelParticipantSelf" }
func (*ConstructorChannelParticipantSelf_A9478A1A) isBoxedChannelParticipant() {}
func NewConstructorChannelParticipantSelf_A9478A1A() *ConstructorChannelParticipantSelf_A9478A1A {
	return &ConstructorChannelParticipantSelf_A9478A1A{}
}

type ConstructorChannelParticipantsAdmins_B4608969 struct {
}

func (*ConstructorChannelParticipantsAdmins_B4608969) TLID() uint32 { return 0xb4608969 }
func (*ConstructorChannelParticipantsAdmins_B4608969) TLName() string {
	return "channelParticipantsAdmins"
}
func (*ConstructorChannelParticipantsAdmins_B4608969) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsAdmins_B4608969() *ConstructorChannelParticipantsAdmins_B4608969 {
	return &ConstructorChannelParticipantsAdmins_B4608969{}
}

type ConstructorChannelParticipantsBanned_1427A5E1 struct {
	FQ1 core.String
}

func (*ConstructorChannelParticipantsBanned_1427A5E1) TLID() uint32 { return 0x1427a5e1 }
func (*ConstructorChannelParticipantsBanned_1427A5E1) TLName() string {
	return "channelParticipantsBanned"
}
func (*ConstructorChannelParticipantsBanned_1427A5E1) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsBanned_1427A5E1() *ConstructorChannelParticipantsBanned_1427A5E1 {
	return &ConstructorChannelParticipantsBanned_1427A5E1{}
}

type ConstructorChannelParticipantsBots_B0D1865B struct {
}

func (*ConstructorChannelParticipantsBots_B0D1865B) TLID() uint32                      { return 0xb0d1865b }
func (*ConstructorChannelParticipantsBots_B0D1865B) TLName() string                    { return "channelParticipantsBots" }
func (*ConstructorChannelParticipantsBots_B0D1865B) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsBots_B0D1865B() *ConstructorChannelParticipantsBots_B0D1865B {
	return &ConstructorChannelParticipantsBots_B0D1865B{}
}

type ConstructorChannelParticipantsContacts_BB6AE88D struct {
	FQ1 core.String
}

func (*ConstructorChannelParticipantsContacts_BB6AE88D) TLID() uint32 { return 0xbb6ae88d }
func (*ConstructorChannelParticipantsContacts_BB6AE88D) TLName() string {
	return "channelParticipantsContacts"
}
func (*ConstructorChannelParticipantsContacts_BB6AE88D) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsContacts_BB6AE88D() *ConstructorChannelParticipantsContacts_BB6AE88D {
	return &ConstructorChannelParticipantsContacts_BB6AE88D{}
}

type ConstructorChannelParticipantsKicked_A3B54985 struct {
	FQ1 core.String
}

func (*ConstructorChannelParticipantsKicked_A3B54985) TLID() uint32 { return 0xa3b54985 }
func (*ConstructorChannelParticipantsKicked_A3B54985) TLName() string {
	return "channelParticipantsKicked"
}
func (*ConstructorChannelParticipantsKicked_A3B54985) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsKicked_A3B54985() *ConstructorChannelParticipantsKicked_A3B54985 {
	return &ConstructorChannelParticipantsKicked_A3B54985{}
}

type ConstructorChannelParticipantsMentions_E04B5CEB struct {
	FFlags1    uint32
	FQ2        *core.String
	FTopMsgId3 *int32
}

func (*ConstructorChannelParticipantsMentions_E04B5CEB) TLID() uint32 { return 0xe04b5ceb }
func (*ConstructorChannelParticipantsMentions_E04B5CEB) TLName() string {
	return "channelParticipantsMentions"
}
func (*ConstructorChannelParticipantsMentions_E04B5CEB) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsMentions_E04B5CEB() *ConstructorChannelParticipantsMentions_E04B5CEB {
	return &ConstructorChannelParticipantsMentions_E04B5CEB{}
}

type ConstructorChannelParticipantsRecent_DE3F3C79 struct {
}

func (*ConstructorChannelParticipantsRecent_DE3F3C79) TLID() uint32 { return 0xde3f3c79 }
func (*ConstructorChannelParticipantsRecent_DE3F3C79) TLName() string {
	return "channelParticipantsRecent"
}
func (*ConstructorChannelParticipantsRecent_DE3F3C79) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsRecent_DE3F3C79() *ConstructorChannelParticipantsRecent_DE3F3C79 {
	return &ConstructorChannelParticipantsRecent_DE3F3C79{}
}

type ConstructorChannelParticipantsSearch_0656AC4B struct {
	FQ1 core.String
}

func (*ConstructorChannelParticipantsSearch_0656AC4B) TLID() uint32 { return 0x0656ac4b }
func (*ConstructorChannelParticipantsSearch_0656AC4B) TLName() string {
	return "channelParticipantsSearch"
}
func (*ConstructorChannelParticipantsSearch_0656AC4B) isBoxedChannelParticipantsFilter() {}
func NewConstructorChannelParticipantsSearch_0656AC4B() *ConstructorChannelParticipantsSearch_0656AC4B {
	return &ConstructorChannelParticipantsSearch_0656AC4B{}
}

type ConstructorChatInvite_5C9D3702 struct {
	FFlags1                     uint32
	FChannel2                   bool
	FBroadcast3                 bool
	FPublic4                    bool
	FMegagroup5                 bool
	FRequestNeeded6             bool
	FVerified7                  bool
	FScam8                      bool
	FFake9                      bool
	FCanRefulfillSubscription10 bool
	FTitle11                    core.String
	FAbout12                    *core.String
	FPhoto13                    core.Value
	FParticipantsCount14        int32
	FParticipants15             *[]core.Value
	FColor16                    int32
	FSubscriptionPricing17      core.Value
	FSubscriptionFormId18       *int64
	FBotVerification19          core.Value
}

func (*ConstructorChatInvite_5C9D3702) TLID() uint32       { return 0x5c9d3702 }
func (*ConstructorChatInvite_5C9D3702) TLName() string     { return "chatInvite" }
func (*ConstructorChatInvite_5C9D3702) isBoxedChatInvite() {}
func NewConstructorChatInvite_5C9D3702() *ConstructorChatInvite_5C9D3702 {
	return &ConstructorChatInvite_5C9D3702{}
}

type ConstructorChatInviteAlready_5A686D7C struct {
	FChat1 core.Value
}

func (*ConstructorChatInviteAlready_5A686D7C) TLID() uint32       { return 0x5a686d7c }
func (*ConstructorChatInviteAlready_5A686D7C) TLName() string     { return "chatInviteAlready" }
func (*ConstructorChatInviteAlready_5A686D7C) isBoxedChatInvite() {}
func NewConstructorChatInviteAlready_5A686D7C() *ConstructorChatInviteAlready_5A686D7C {
	return &ConstructorChatInviteAlready_5A686D7C{}
}

type ConstructorChatInviteExported_A22CBD96 struct {
	FFlags1                uint32
	FRevoked2              bool
	FPermanent3            bool
	FRequestNeeded4        bool
	FLink5                 core.String
	FAdminId6              int64
	FDate7                 int32
	FStartDate8            *int32
	FExpireDate9           *int32
	FUsageLimit10          *int32
	FUsage11               *int32
	FRequested12           *int32
	FSubscriptionExpired13 *int32
	FTitle14               *core.String
	FSubscriptionPricing15 core.Value
}

func (*ConstructorChatInviteExported_A22CBD96) TLID() uint32               { return 0xa22cbd96 }
func (*ConstructorChatInviteExported_A22CBD96) TLName() string             { return "chatInviteExported" }
func (*ConstructorChatInviteExported_A22CBD96) isBoxedExportedChatInvite() {}
func NewConstructorChatInviteExported_A22CBD96() *ConstructorChatInviteExported_A22CBD96 {
	return &ConstructorChatInviteExported_A22CBD96{}
}

type ConstructorChatInvitePeek_61695CB0 struct {
	FChat1    core.Value
	FExpires2 int32
}

func (*ConstructorChatInvitePeek_61695CB0) TLID() uint32       { return 0x61695cb0 }
func (*ConstructorChatInvitePeek_61695CB0) TLName() string     { return "chatInvitePeek" }
func (*ConstructorChatInvitePeek_61695CB0) isBoxedChatInvite() {}
func NewConstructorChatInvitePeek_61695CB0() *ConstructorChatInvitePeek_61695CB0 {
	return &ConstructorChatInvitePeek_61695CB0{}
}

type ConstructorChatInvitePublicJoinRequests_ED107AB7 struct {
}

func (*ConstructorChatInvitePublicJoinRequests_ED107AB7) TLID() uint32 { return 0xed107ab7 }
func (*ConstructorChatInvitePublicJoinRequests_ED107AB7) TLName() string {
	return "chatInvitePublicJoinRequests"
}
func (*ConstructorChatInvitePublicJoinRequests_ED107AB7) isBoxedExportedChatInvite() {}
func NewConstructorChatInvitePublicJoinRequests_ED107AB7() *ConstructorChatInvitePublicJoinRequests_ED107AB7 {
	return &ConstructorChatInvitePublicJoinRequests_ED107AB7{}
}

type ConstructorDocumentAttributeAnimated_11B58939 struct {
}

func (*ConstructorDocumentAttributeAnimated_11B58939) TLID() uint32 { return 0x11b58939 }
func (*ConstructorDocumentAttributeAnimated_11B58939) TLName() string {
	return "documentAttributeAnimated"
}
func (*ConstructorDocumentAttributeAnimated_11B58939) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeAnimated_11B58939() *ConstructorDocumentAttributeAnimated_11B58939 {
	return &ConstructorDocumentAttributeAnimated_11B58939{}
}

type ConstructorDocumentAttributeAudio_9852F9C6 struct {
	FFlags1     uint32
	FVoice2     bool
	FDuration3  int32
	FTitle4     *core.String
	FPerformer5 *core.String
	FWaveform6  *core.Bytes
}

func (*ConstructorDocumentAttributeAudio_9852F9C6) TLID() uint32              { return 0x9852f9c6 }
func (*ConstructorDocumentAttributeAudio_9852F9C6) TLName() string            { return "documentAttributeAudio" }
func (*ConstructorDocumentAttributeAudio_9852F9C6) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeAudio_9852F9C6() *ConstructorDocumentAttributeAudio_9852F9C6 {
	return &ConstructorDocumentAttributeAudio_9852F9C6{}
}

type ConstructorDocumentAttributeCustomEmoji_FD149899 struct {
	FFlags1      uint32
	FFree2       bool
	FTextColor3  bool
	FAlt4        core.String
	FStickerset5 core.Value
}

func (*ConstructorDocumentAttributeCustomEmoji_FD149899) TLID() uint32 { return 0xfd149899 }
func (*ConstructorDocumentAttributeCustomEmoji_FD149899) TLName() string {
	return "documentAttributeCustomEmoji"
}
func (*ConstructorDocumentAttributeCustomEmoji_FD149899) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeCustomEmoji_FD149899() *ConstructorDocumentAttributeCustomEmoji_FD149899 {
	return &ConstructorDocumentAttributeCustomEmoji_FD149899{}
}

type ConstructorDocumentAttributeFilename_15590068 struct {
	FFileName1 core.String
}

func (*ConstructorDocumentAttributeFilename_15590068) TLID() uint32 { return 0x15590068 }
func (*ConstructorDocumentAttributeFilename_15590068) TLName() string {
	return "documentAttributeFilename"
}
func (*ConstructorDocumentAttributeFilename_15590068) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeFilename_15590068() *ConstructorDocumentAttributeFilename_15590068 {
	return &ConstructorDocumentAttributeFilename_15590068{}
}

type ConstructorDocumentAttributeHasStickers_9801D2F7 struct {
}

func (*ConstructorDocumentAttributeHasStickers_9801D2F7) TLID() uint32 { return 0x9801d2f7 }
func (*ConstructorDocumentAttributeHasStickers_9801D2F7) TLName() string {
	return "documentAttributeHasStickers"
}
func (*ConstructorDocumentAttributeHasStickers_9801D2F7) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeHasStickers_9801D2F7() *ConstructorDocumentAttributeHasStickers_9801D2F7 {
	return &ConstructorDocumentAttributeHasStickers_9801D2F7{}
}

type ConstructorDocumentAttributeImageSize_6C37C15C struct {
	FW1 int32
	FH2 int32
}

func (*ConstructorDocumentAttributeImageSize_6C37C15C) TLID() uint32 { return 0x6c37c15c }
func (*ConstructorDocumentAttributeImageSize_6C37C15C) TLName() string {
	return "documentAttributeImageSize"
}
func (*ConstructorDocumentAttributeImageSize_6C37C15C) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeImageSize_6C37C15C() *ConstructorDocumentAttributeImageSize_6C37C15C {
	return &ConstructorDocumentAttributeImageSize_6C37C15C{}
}

type ConstructorDocumentAttributeSticker_6319D612 struct {
	FFlags1      uint32
	FMask2       bool
	FAlt3        core.String
	FStickerset4 core.Value
	FMaskCoords5 core.Value
}

func (*ConstructorDocumentAttributeSticker_6319D612) TLID() uint32 { return 0x6319d612 }
func (*ConstructorDocumentAttributeSticker_6319D612) TLName() string {
	return "documentAttributeSticker"
}
func (*ConstructorDocumentAttributeSticker_6319D612) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeSticker_6319D612() *ConstructorDocumentAttributeSticker_6319D612 {
	return &ConstructorDocumentAttributeSticker_6319D612{}
}

type ConstructorDocumentAttributeVideo_43C57C48 struct {
	FFlags1             uint32
	FRoundMessage2      bool
	FSupportsStreaming3 bool
	FNosound4           bool
	FDuration5          float64
	FW6                 int32
	FH7                 int32
	FPreloadPrefixSize8 *int32
	FVideoStartTs9      *float64
	FVideoCodec10       *core.String
}

func (*ConstructorDocumentAttributeVideo_43C57C48) TLID() uint32              { return 0x43c57c48 }
func (*ConstructorDocumentAttributeVideo_43C57C48) TLName() string            { return "documentAttributeVideo" }
func (*ConstructorDocumentAttributeVideo_43C57C48) isBoxedDocumentAttribute() {}
func NewConstructorDocumentAttributeVideo_43C57C48() *ConstructorDocumentAttributeVideo_43C57C48 {
	return &ConstructorDocumentAttributeVideo_43C57C48{}
}

type ConstructorInputBotInlineMessageGame_4B425864 struct {
	FFlags1       uint32
	FReplyMarkup2 core.Value
}

func (*ConstructorInputBotInlineMessageGame_4B425864) TLID() uint32 { return 0x4b425864 }
func (*ConstructorInputBotInlineMessageGame_4B425864) TLName() string {
	return "inputBotInlineMessageGame"
}
func (*ConstructorInputBotInlineMessageGame_4B425864) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageGame_4B425864() *ConstructorInputBotInlineMessageGame_4B425864 {
	return &ConstructorInputBotInlineMessageGame_4B425864{}
}

type ConstructorInputBotInlineMessageMediaAuto_3380C786 struct {
	FFlags1       uint32
	FInvertMedia2 bool
	FMessage3     core.String
	FEntities4    *[]core.Value
	FReplyMarkup5 core.Value
}

func (*ConstructorInputBotInlineMessageMediaAuto_3380C786) TLID() uint32 { return 0x3380c786 }
func (*ConstructorInputBotInlineMessageMediaAuto_3380C786) TLName() string {
	return "inputBotInlineMessageMediaAuto"
}
func (*ConstructorInputBotInlineMessageMediaAuto_3380C786) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageMediaAuto_3380C786() *ConstructorInputBotInlineMessageMediaAuto_3380C786 {
	return &ConstructorInputBotInlineMessageMediaAuto_3380C786{}
}

type ConstructorInputBotInlineMessageMediaContact_A6EDBFFD struct {
	FFlags1       uint32
	FPhoneNumber2 core.String
	FFirstName3   core.String
	FLastName4    core.String
	FVcard5       core.String
	FReplyMarkup6 core.Value
}

func (*ConstructorInputBotInlineMessageMediaContact_A6EDBFFD) TLID() uint32 { return 0xa6edbffd }
func (*ConstructorInputBotInlineMessageMediaContact_A6EDBFFD) TLName() string {
	return "inputBotInlineMessageMediaContact"
}
func (*ConstructorInputBotInlineMessageMediaContact_A6EDBFFD) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageMediaContact_A6EDBFFD() *ConstructorInputBotInlineMessageMediaContact_A6EDBFFD {
	return &ConstructorInputBotInlineMessageMediaContact_A6EDBFFD{}
}

type ConstructorInputBotInlineMessageMediaGeo_96929A85 struct {
	FFlags1                       uint32
	FGeoPoint2                    core.Value
	FHeading3                     *int32
	FPeriod4                      *int32
	FProximityNotificationRadius5 *int32
	FReplyMarkup6                 core.Value
}

func (*ConstructorInputBotInlineMessageMediaGeo_96929A85) TLID() uint32 { return 0x96929a85 }
func (*ConstructorInputBotInlineMessageMediaGeo_96929A85) TLName() string {
	return "inputBotInlineMessageMediaGeo"
}
func (*ConstructorInputBotInlineMessageMediaGeo_96929A85) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageMediaGeo_96929A85() *ConstructorInputBotInlineMessageMediaGeo_96929A85 {
	return &ConstructorInputBotInlineMessageMediaGeo_96929A85{}
}

type ConstructorInputBotInlineMessageMediaInvoice_D7E78225 struct {
	FFlags1        uint32
	FTitle2        core.String
	FDescription3  core.String
	FPhoto4        core.Value
	FInvoice5      core.Value
	FPayload6      core.Bytes
	FProvider7     core.String
	FProviderData8 core.Value
	FReplyMarkup9  core.Value
}

func (*ConstructorInputBotInlineMessageMediaInvoice_D7E78225) TLID() uint32 { return 0xd7e78225 }
func (*ConstructorInputBotInlineMessageMediaInvoice_D7E78225) TLName() string {
	return "inputBotInlineMessageMediaInvoice"
}
func (*ConstructorInputBotInlineMessageMediaInvoice_D7E78225) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageMediaInvoice_D7E78225() *ConstructorInputBotInlineMessageMediaInvoice_D7E78225 {
	return &ConstructorInputBotInlineMessageMediaInvoice_D7E78225{}
}

type ConstructorInputBotInlineMessageMediaVenue_417BBF11 struct {
	FFlags1       uint32
	FGeoPoint2    core.Value
	FTitle3       core.String
	FAddress4     core.String
	FProvider5    core.String
	FVenueId6     core.String
	FVenueType7   core.String
	FReplyMarkup8 core.Value
}

func (*ConstructorInputBotInlineMessageMediaVenue_417BBF11) TLID() uint32 { return 0x417bbf11 }
func (*ConstructorInputBotInlineMessageMediaVenue_417BBF11) TLName() string {
	return "inputBotInlineMessageMediaVenue"
}
func (*ConstructorInputBotInlineMessageMediaVenue_417BBF11) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageMediaVenue_417BBF11() *ConstructorInputBotInlineMessageMediaVenue_417BBF11 {
	return &ConstructorInputBotInlineMessageMediaVenue_417BBF11{}
}

type ConstructorInputBotInlineMessageMediaWebPage_BDDCC510 struct {
	FFlags1           uint32
	FInvertMedia2     bool
	FForceLargeMedia3 bool
	FForceSmallMedia4 bool
	FOptional5        bool
	FMessage6         core.String
	FEntities7        *[]core.Value
	FUrl8             core.String
	FReplyMarkup9     core.Value
}

func (*ConstructorInputBotInlineMessageMediaWebPage_BDDCC510) TLID() uint32 { return 0xbddcc510 }
func (*ConstructorInputBotInlineMessageMediaWebPage_BDDCC510) TLName() string {
	return "inputBotInlineMessageMediaWebPage"
}
func (*ConstructorInputBotInlineMessageMediaWebPage_BDDCC510) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageMediaWebPage_BDDCC510() *ConstructorInputBotInlineMessageMediaWebPage_BDDCC510 {
	return &ConstructorInputBotInlineMessageMediaWebPage_BDDCC510{}
}

type ConstructorInputBotInlineMessageRichMessage_B43DF56C struct {
	FFlags1       uint32
	FReplyMarkup2 core.Value
	FRichMessage3 core.Value
}

func (*ConstructorInputBotInlineMessageRichMessage_B43DF56C) TLID() uint32 { return 0xb43df56c }
func (*ConstructorInputBotInlineMessageRichMessage_B43DF56C) TLName() string {
	return "inputBotInlineMessageRichMessage"
}
func (*ConstructorInputBotInlineMessageRichMessage_B43DF56C) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageRichMessage_B43DF56C() *ConstructorInputBotInlineMessageRichMessage_B43DF56C {
	return &ConstructorInputBotInlineMessageRichMessage_B43DF56C{}
}

type ConstructorInputBotInlineMessageText_3DCD7A87 struct {
	FFlags1       uint32
	FNoWebpage2   bool
	FInvertMedia3 bool
	FMessage4     core.String
	FEntities5    *[]core.Value
	FReplyMarkup6 core.Value
}

func (*ConstructorInputBotInlineMessageText_3DCD7A87) TLID() uint32 { return 0x3dcd7a87 }
func (*ConstructorInputBotInlineMessageText_3DCD7A87) TLName() string {
	return "inputBotInlineMessageText"
}
func (*ConstructorInputBotInlineMessageText_3DCD7A87) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageText_3DCD7A87() *ConstructorInputBotInlineMessageText_3DCD7A87 {
	return &ConstructorInputBotInlineMessageText_3DCD7A87{}
}

type ConstructorInputBotInlineMessageWidget_F597A3F0 struct {
	FFlags1        uint32
	FAllowQueries2 bool
	FSharedWidget3 bool
	FInvertMedia4  bool
	FWidth5        int32
	FHeight6       int32
	FHtml7         core.String
	FPublicData8   *core.String
	FChatData9     *core.String
	FReplyMarkup10 core.Value
	FMessage11     core.String
	FEntities12    *[]core.Value
}

func (*ConstructorInputBotInlineMessageWidget_F597A3F0) TLID() uint32 { return 0xf597a3f0 }
func (*ConstructorInputBotInlineMessageWidget_F597A3F0) TLName() string {
	return "inputBotInlineMessageWidget"
}
func (*ConstructorInputBotInlineMessageWidget_F597A3F0) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageWidget_F597A3F0() *ConstructorInputBotInlineMessageWidget_F597A3F0 {
	return &ConstructorInputBotInlineMessageWidget_F597A3F0{}
}

type ConstructorInputBotInlineMessageWidgetId_FE8B792B struct {
	FFlags1       uint32
	FInvertMedia2 bool
	FWidgetId3    int64
	FChatData4    *core.String
	FReplyMarkup5 core.Value
	FMessage6     core.String
	FEntities7    *[]core.Value
}

func (*ConstructorInputBotInlineMessageWidgetId_FE8B792B) TLID() uint32 { return 0xfe8b792b }
func (*ConstructorInputBotInlineMessageWidgetId_FE8B792B) TLName() string {
	return "inputBotInlineMessageWidgetId"
}
func (*ConstructorInputBotInlineMessageWidgetId_FE8B792B) isBoxedInputBotInlineMessage() {}
func NewConstructorInputBotInlineMessageWidgetId_FE8B792B() *ConstructorInputBotInlineMessageWidgetId_FE8B792B {
	return &ConstructorInputBotInlineMessageWidgetId_FE8B792B{}
}

type ConstructorInputBotInlineResult_88BF9319 struct {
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

func (*ConstructorInputBotInlineResult_88BF9319) TLID() uint32                 { return 0x88bf9319 }
func (*ConstructorInputBotInlineResult_88BF9319) TLName() string               { return "inputBotInlineResult" }
func (*ConstructorInputBotInlineResult_88BF9319) isBoxedInputBotInlineResult() {}
func NewConstructorInputBotInlineResult_88BF9319() *ConstructorInputBotInlineResult_88BF9319 {
	return &ConstructorInputBotInlineResult_88BF9319{}
}

type ConstructorInputBotInlineResultDocument_FFF8FDC4 struct {
	FFlags1       uint32
	FId2          core.String
	FType3        core.String
	FTitle4       *core.String
	FDescription5 *core.String
	FDocument6    core.Value
	FSendMessage7 core.Value
}

func (*ConstructorInputBotInlineResultDocument_FFF8FDC4) TLID() uint32 { return 0xfff8fdc4 }
func (*ConstructorInputBotInlineResultDocument_FFF8FDC4) TLName() string {
	return "inputBotInlineResultDocument"
}
func (*ConstructorInputBotInlineResultDocument_FFF8FDC4) isBoxedInputBotInlineResult() {}
func NewConstructorInputBotInlineResultDocument_FFF8FDC4() *ConstructorInputBotInlineResultDocument_FFF8FDC4 {
	return &ConstructorInputBotInlineResultDocument_FFF8FDC4{}
}

type ConstructorInputBotInlineResultGame_4FA417F2 struct {
	FId1          core.String
	FShortName2   core.String
	FSendMessage3 core.Value
}

func (*ConstructorInputBotInlineResultGame_4FA417F2) TLID() uint32 { return 0x4fa417f2 }
func (*ConstructorInputBotInlineResultGame_4FA417F2) TLName() string {
	return "inputBotInlineResultGame"
}
func (*ConstructorInputBotInlineResultGame_4FA417F2) isBoxedInputBotInlineResult() {}
func NewConstructorInputBotInlineResultGame_4FA417F2() *ConstructorInputBotInlineResultGame_4FA417F2 {
	return &ConstructorInputBotInlineResultGame_4FA417F2{}
}

type ConstructorInputBotInlineResultPhoto_A8D864A7 struct {
	FId1          core.String
	FType2        core.String
	FPhoto3       core.Value
	FSendMessage4 core.Value
}

func (*ConstructorInputBotInlineResultPhoto_A8D864A7) TLID() uint32 { return 0xa8d864a7 }
func (*ConstructorInputBotInlineResultPhoto_A8D864A7) TLName() string {
	return "inputBotInlineResultPhoto"
}
func (*ConstructorInputBotInlineResultPhoto_A8D864A7) isBoxedInputBotInlineResult() {}
func NewConstructorInputBotInlineResultPhoto_A8D864A7() *ConstructorInputBotInlineResultPhoto_A8D864A7 {
	return &ConstructorInputBotInlineResultPhoto_A8D864A7{}
}

type ConstructorInputChannel_F35AEC28 struct {
	FChannelId1  int64
	FAccessHash2 int64
}

func (*ConstructorInputChannel_F35AEC28) TLID() uint32         { return 0xf35aec28 }
func (*ConstructorInputChannel_F35AEC28) TLName() string       { return "inputChannel" }
func (*ConstructorInputChannel_F35AEC28) isBoxedInputChannel() {}
func NewConstructorInputChannel_F35AEC28() *ConstructorInputChannel_F35AEC28 {
	return &ConstructorInputChannel_F35AEC28{}
}

type ConstructorInputChannelEmpty_EE8C1E86 struct {
}

func (*ConstructorInputChannelEmpty_EE8C1E86) TLID() uint32         { return 0xee8c1e86 }
func (*ConstructorInputChannelEmpty_EE8C1E86) TLName() string       { return "inputChannelEmpty" }
func (*ConstructorInputChannelEmpty_EE8C1E86) isBoxedInputChannel() {}
func NewConstructorInputChannelEmpty_EE8C1E86() *ConstructorInputChannelEmpty_EE8C1E86 {
	return &ConstructorInputChannelEmpty_EE8C1E86{}
}

type ConstructorInputChannelFromMessage_5B934F9D struct {
	FPeer1      core.Value
	FMsgId2     int32
	FChannelId3 int64
}

func (*ConstructorInputChannelFromMessage_5B934F9D) TLID() uint32         { return 0x5b934f9d }
func (*ConstructorInputChannelFromMessage_5B934F9D) TLName() string       { return "inputChannelFromMessage" }
func (*ConstructorInputChannelFromMessage_5B934F9D) isBoxedInputChannel() {}
func NewConstructorInputChannelFromMessage_5B934F9D() *ConstructorInputChannelFromMessage_5B934F9D {
	return &ConstructorInputChannelFromMessage_5B934F9D{}
}

type ConstructorInputMessageEntityMentionName_208E68C9 struct {
	FOffset1 int32
	FLength2 int32
	FUserId3 core.Value
}

func (*ConstructorInputMessageEntityMentionName_208E68C9) TLID() uint32 { return 0x208e68c9 }
func (*ConstructorInputMessageEntityMentionName_208E68C9) TLName() string {
	return "inputMessageEntityMentionName"
}
func (*ConstructorInputMessageEntityMentionName_208E68C9) isBoxedMessageEntity() {}
func NewConstructorInputMessageEntityMentionName_208E68C9() *ConstructorInputMessageEntityMentionName_208E68C9 {
	return &ConstructorInputMessageEntityMentionName_208E68C9{}
}

type ConstructorInputPrivacyKeyAbout_3823CC40 struct {
}

func (*ConstructorInputPrivacyKeyAbout_3823CC40) TLID() uint32            { return 0x3823cc40 }
func (*ConstructorInputPrivacyKeyAbout_3823CC40) TLName() string          { return "inputPrivacyKeyAbout" }
func (*ConstructorInputPrivacyKeyAbout_3823CC40) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyAbout_3823CC40() *ConstructorInputPrivacyKeyAbout_3823CC40 {
	return &ConstructorInputPrivacyKeyAbout_3823CC40{}
}

type ConstructorInputPrivacyKeyAddedByPhone_D1219BDD struct {
}

func (*ConstructorInputPrivacyKeyAddedByPhone_D1219BDD) TLID() uint32 { return 0xd1219bdd }
func (*ConstructorInputPrivacyKeyAddedByPhone_D1219BDD) TLName() string {
	return "inputPrivacyKeyAddedByPhone"
}
func (*ConstructorInputPrivacyKeyAddedByPhone_D1219BDD) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyAddedByPhone_D1219BDD() *ConstructorInputPrivacyKeyAddedByPhone_D1219BDD {
	return &ConstructorInputPrivacyKeyAddedByPhone_D1219BDD{}
}

type ConstructorInputPrivacyKeyBirthday_D65A11CC struct {
}

func (*ConstructorInputPrivacyKeyBirthday_D65A11CC) TLID() uint32            { return 0xd65a11cc }
func (*ConstructorInputPrivacyKeyBirthday_D65A11CC) TLName() string          { return "inputPrivacyKeyBirthday" }
func (*ConstructorInputPrivacyKeyBirthday_D65A11CC) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyBirthday_D65A11CC() *ConstructorInputPrivacyKeyBirthday_D65A11CC {
	return &ConstructorInputPrivacyKeyBirthday_D65A11CC{}
}

type ConstructorInputPrivacyKeyForwards_A4DD4C08 struct {
}

func (*ConstructorInputPrivacyKeyForwards_A4DD4C08) TLID() uint32            { return 0xa4dd4c08 }
func (*ConstructorInputPrivacyKeyForwards_A4DD4C08) TLName() string          { return "inputPrivacyKeyForwards" }
func (*ConstructorInputPrivacyKeyForwards_A4DD4C08) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyForwards_A4DD4C08() *ConstructorInputPrivacyKeyForwards_A4DD4C08 {
	return &ConstructorInputPrivacyKeyForwards_A4DD4C08{}
}

type ConstructorInputPrivacyKeyNoPaidMessages_BDC597B4 struct {
}

func (*ConstructorInputPrivacyKeyNoPaidMessages_BDC597B4) TLID() uint32 { return 0xbdc597b4 }
func (*ConstructorInputPrivacyKeyNoPaidMessages_BDC597B4) TLName() string {
	return "inputPrivacyKeyNoPaidMessages"
}
func (*ConstructorInputPrivacyKeyNoPaidMessages_BDC597B4) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyNoPaidMessages_BDC597B4() *ConstructorInputPrivacyKeyNoPaidMessages_BDC597B4 {
	return &ConstructorInputPrivacyKeyNoPaidMessages_BDC597B4{}
}

type ConstructorInputPrivacyKeyPhoneNumber_0352DAFA struct {
}

func (*ConstructorInputPrivacyKeyPhoneNumber_0352DAFA) TLID() uint32 { return 0x0352dafa }
func (*ConstructorInputPrivacyKeyPhoneNumber_0352DAFA) TLName() string {
	return "inputPrivacyKeyPhoneNumber"
}
func (*ConstructorInputPrivacyKeyPhoneNumber_0352DAFA) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyPhoneNumber_0352DAFA() *ConstructorInputPrivacyKeyPhoneNumber_0352DAFA {
	return &ConstructorInputPrivacyKeyPhoneNumber_0352DAFA{}
}

type ConstructorInputPrivacyKeyProfilePhoto_5719BACC struct {
}

func (*ConstructorInputPrivacyKeyProfilePhoto_5719BACC) TLID() uint32 { return 0x5719bacc }
func (*ConstructorInputPrivacyKeyProfilePhoto_5719BACC) TLName() string {
	return "inputPrivacyKeyProfilePhoto"
}
func (*ConstructorInputPrivacyKeyProfilePhoto_5719BACC) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyProfilePhoto_5719BACC() *ConstructorInputPrivacyKeyProfilePhoto_5719BACC {
	return &ConstructorInputPrivacyKeyProfilePhoto_5719BACC{}
}

type ConstructorInputPrivacyKeySavedMusic_4DBE9226 struct {
}

func (*ConstructorInputPrivacyKeySavedMusic_4DBE9226) TLID() uint32 { return 0x4dbe9226 }
func (*ConstructorInputPrivacyKeySavedMusic_4DBE9226) TLName() string {
	return "inputPrivacyKeySavedMusic"
}
func (*ConstructorInputPrivacyKeySavedMusic_4DBE9226) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeySavedMusic_4DBE9226() *ConstructorInputPrivacyKeySavedMusic_4DBE9226 {
	return &ConstructorInputPrivacyKeySavedMusic_4DBE9226{}
}

type ConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341 struct {
}

func (*ConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341) TLID() uint32 { return 0xe1732341 }
func (*ConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341) TLName() string {
	return "inputPrivacyKeyStarGiftsAutoSave"
}
func (*ConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341() *ConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341 {
	return &ConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341{}
}

type ConstructorInputPrivacyKeyVoiceMessages_AEE69D68 struct {
}

func (*ConstructorInputPrivacyKeyVoiceMessages_AEE69D68) TLID() uint32 { return 0xaee69d68 }
func (*ConstructorInputPrivacyKeyVoiceMessages_AEE69D68) TLName() string {
	return "inputPrivacyKeyVoiceMessages"
}
func (*ConstructorInputPrivacyKeyVoiceMessages_AEE69D68) isBoxedInputPrivacyKey() {}
func NewConstructorInputPrivacyKeyVoiceMessages_AEE69D68() *ConstructorInputPrivacyKeyVoiceMessages_AEE69D68 {
	return &ConstructorInputPrivacyKeyVoiceMessages_AEE69D68{}
}

type ConstructorInputPrivacyValueAllowAll_184B35CE struct {
}

func (*ConstructorInputPrivacyValueAllowAll_184B35CE) TLID() uint32 { return 0x184b35ce }
func (*ConstructorInputPrivacyValueAllowAll_184B35CE) TLName() string {
	return "inputPrivacyValueAllowAll"
}
func (*ConstructorInputPrivacyValueAllowAll_184B35CE) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueAllowAll_184B35CE() *ConstructorInputPrivacyValueAllowAll_184B35CE {
	return &ConstructorInputPrivacyValueAllowAll_184B35CE{}
}

type ConstructorInputPrivacyValueAllowBots_5A4FCCE5 struct {
}

func (*ConstructorInputPrivacyValueAllowBots_5A4FCCE5) TLID() uint32 { return 0x5a4fcce5 }
func (*ConstructorInputPrivacyValueAllowBots_5A4FCCE5) TLName() string {
	return "inputPrivacyValueAllowBots"
}
func (*ConstructorInputPrivacyValueAllowBots_5A4FCCE5) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueAllowBots_5A4FCCE5() *ConstructorInputPrivacyValueAllowBots_5A4FCCE5 {
	return &ConstructorInputPrivacyValueAllowBots_5A4FCCE5{}
}

type ConstructorInputPrivacyValueAllowChatParticipants_840649CF struct {
	FChats1 []int64
}

func (*ConstructorInputPrivacyValueAllowChatParticipants_840649CF) TLID() uint32 { return 0x840649cf }
func (*ConstructorInputPrivacyValueAllowChatParticipants_840649CF) TLName() string {
	return "inputPrivacyValueAllowChatParticipants"
}
func (*ConstructorInputPrivacyValueAllowChatParticipants_840649CF) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueAllowChatParticipants_840649CF() *ConstructorInputPrivacyValueAllowChatParticipants_840649CF {
	return &ConstructorInputPrivacyValueAllowChatParticipants_840649CF{}
}

type ConstructorInputPrivacyValueAllowCloseFriends_2F453E49 struct {
}

func (*ConstructorInputPrivacyValueAllowCloseFriends_2F453E49) TLID() uint32 { return 0x2f453e49 }
func (*ConstructorInputPrivacyValueAllowCloseFriends_2F453E49) TLName() string {
	return "inputPrivacyValueAllowCloseFriends"
}
func (*ConstructorInputPrivacyValueAllowCloseFriends_2F453E49) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueAllowCloseFriends_2F453E49() *ConstructorInputPrivacyValueAllowCloseFriends_2F453E49 {
	return &ConstructorInputPrivacyValueAllowCloseFriends_2F453E49{}
}

type ConstructorInputPrivacyValueAllowContacts_0D09E07B struct {
}

func (*ConstructorInputPrivacyValueAllowContacts_0D09E07B) TLID() uint32 { return 0x0d09e07b }
func (*ConstructorInputPrivacyValueAllowContacts_0D09E07B) TLName() string {
	return "inputPrivacyValueAllowContacts"
}
func (*ConstructorInputPrivacyValueAllowContacts_0D09E07B) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueAllowContacts_0D09E07B() *ConstructorInputPrivacyValueAllowContacts_0D09E07B {
	return &ConstructorInputPrivacyValueAllowContacts_0D09E07B{}
}

type ConstructorInputPrivacyValueAllowPremium_77CDC9F1 struct {
}

func (*ConstructorInputPrivacyValueAllowPremium_77CDC9F1) TLID() uint32 { return 0x77cdc9f1 }
func (*ConstructorInputPrivacyValueAllowPremium_77CDC9F1) TLName() string {
	return "inputPrivacyValueAllowPremium"
}
func (*ConstructorInputPrivacyValueAllowPremium_77CDC9F1) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueAllowPremium_77CDC9F1() *ConstructorInputPrivacyValueAllowPremium_77CDC9F1 {
	return &ConstructorInputPrivacyValueAllowPremium_77CDC9F1{}
}

type ConstructorInputPrivacyValueAllowUsers_131CC67F struct {
	FUsers1 []core.Value
}

func (*ConstructorInputPrivacyValueAllowUsers_131CC67F) TLID() uint32 { return 0x131cc67f }
func (*ConstructorInputPrivacyValueAllowUsers_131CC67F) TLName() string {
	return "inputPrivacyValueAllowUsers"
}
func (*ConstructorInputPrivacyValueAllowUsers_131CC67F) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueAllowUsers_131CC67F() *ConstructorInputPrivacyValueAllowUsers_131CC67F {
	return &ConstructorInputPrivacyValueAllowUsers_131CC67F{}
}

type ConstructorInputPrivacyValueDisallowAll_D66B66C9 struct {
}

func (*ConstructorInputPrivacyValueDisallowAll_D66B66C9) TLID() uint32 { return 0xd66b66c9 }
func (*ConstructorInputPrivacyValueDisallowAll_D66B66C9) TLName() string {
	return "inputPrivacyValueDisallowAll"
}
func (*ConstructorInputPrivacyValueDisallowAll_D66B66C9) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueDisallowAll_D66B66C9() *ConstructorInputPrivacyValueDisallowAll_D66B66C9 {
	return &ConstructorInputPrivacyValueDisallowAll_D66B66C9{}
}

type ConstructorInputPrivacyValueDisallowBots_C4E57915 struct {
}

func (*ConstructorInputPrivacyValueDisallowBots_C4E57915) TLID() uint32 { return 0xc4e57915 }
func (*ConstructorInputPrivacyValueDisallowBots_C4E57915) TLName() string {
	return "inputPrivacyValueDisallowBots"
}
func (*ConstructorInputPrivacyValueDisallowBots_C4E57915) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueDisallowBots_C4E57915() *ConstructorInputPrivacyValueDisallowBots_C4E57915 {
	return &ConstructorInputPrivacyValueDisallowBots_C4E57915{}
}

type ConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86 struct {
	FChats1 []int64
}

func (*ConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86) TLID() uint32 {
	return 0xe94f0f86
}
func (*ConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86) TLName() string {
	return "inputPrivacyValueDisallowChatParticipants"
}
func (*ConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86() *ConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86 {
	return &ConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86{}
}

type ConstructorInputPrivacyValueDisallowContacts_0BA52007 struct {
}

func (*ConstructorInputPrivacyValueDisallowContacts_0BA52007) TLID() uint32 { return 0x0ba52007 }
func (*ConstructorInputPrivacyValueDisallowContacts_0BA52007) TLName() string {
	return "inputPrivacyValueDisallowContacts"
}
func (*ConstructorInputPrivacyValueDisallowContacts_0BA52007) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueDisallowContacts_0BA52007() *ConstructorInputPrivacyValueDisallowContacts_0BA52007 {
	return &ConstructorInputPrivacyValueDisallowContacts_0BA52007{}
}

type ConstructorInputPrivacyValueDisallowUsers_90110467 struct {
	FUsers1 []core.Value
}

func (*ConstructorInputPrivacyValueDisallowUsers_90110467) TLID() uint32 { return 0x90110467 }
func (*ConstructorInputPrivacyValueDisallowUsers_90110467) TLName() string {
	return "inputPrivacyValueDisallowUsers"
}
func (*ConstructorInputPrivacyValueDisallowUsers_90110467) isBoxedInputPrivacyRule() {}
func NewConstructorInputPrivacyValueDisallowUsers_90110467() *ConstructorInputPrivacyValueDisallowUsers_90110467 {
	return &ConstructorInputPrivacyValueDisallowUsers_90110467{}
}

type ConstructorInputStickerSetAnimatedEmoji_028703C8 struct {
}

func (*ConstructorInputStickerSetAnimatedEmoji_028703C8) TLID() uint32 { return 0x028703c8 }
func (*ConstructorInputStickerSetAnimatedEmoji_028703C8) TLName() string {
	return "inputStickerSetAnimatedEmoji"
}
func (*ConstructorInputStickerSetAnimatedEmoji_028703C8) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetAnimatedEmoji_028703C8() *ConstructorInputStickerSetAnimatedEmoji_028703C8 {
	return &ConstructorInputStickerSetAnimatedEmoji_028703C8{}
}

type ConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739 struct {
}

func (*ConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739) TLID() uint32 { return 0x0cde3739 }
func (*ConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739) TLName() string {
	return "inputStickerSetAnimatedEmojiAnimations"
}
func (*ConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739() *ConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739 {
	return &ConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739{}
}

type ConstructorInputStickerSetDice_E67F520E struct {
	FEmoticon1 core.String
}

func (*ConstructorInputStickerSetDice_E67F520E) TLID() uint32            { return 0xe67f520e }
func (*ConstructorInputStickerSetDice_E67F520E) TLName() string          { return "inputStickerSetDice" }
func (*ConstructorInputStickerSetDice_E67F520E) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetDice_E67F520E() *ConstructorInputStickerSetDice_E67F520E {
	return &ConstructorInputStickerSetDice_E67F520E{}
}

type ConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553 struct {
}

func (*ConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553) TLID() uint32 {
	return 0x49748553
}
func (*ConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553) TLName() string {
	return "inputStickerSetEmojiChannelDefaultStatuses"
}
func (*ConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553() *ConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553 {
	return &ConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553{}
}

type ConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE struct {
}

func (*ConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE) TLID() uint32 { return 0x29d0f5ee }
func (*ConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE) TLName() string {
	return "inputStickerSetEmojiDefaultStatuses"
}
func (*ConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE() *ConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE {
	return &ConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE{}
}

type ConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9 struct {
}

func (*ConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9) TLID() uint32 { return 0x44c1f8e9 }
func (*ConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9) TLName() string {
	return "inputStickerSetEmojiDefaultTopicIcons"
}
func (*ConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9() *ConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9 {
	return &ConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9{}
}

type ConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE struct {
}

func (*ConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE) TLID() uint32 { return 0x04c4d4ce }
func (*ConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE) TLName() string {
	return "inputStickerSetEmojiGenericAnimations"
}
func (*ConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE() *ConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE {
	return &ConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE{}
}

type ConstructorInputStickerSetEmpty_FFB62B95 struct {
}

func (*ConstructorInputStickerSetEmpty_FFB62B95) TLID() uint32            { return 0xffb62b95 }
func (*ConstructorInputStickerSetEmpty_FFB62B95) TLName() string          { return "inputStickerSetEmpty" }
func (*ConstructorInputStickerSetEmpty_FFB62B95) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetEmpty_FFB62B95() *ConstructorInputStickerSetEmpty_FFB62B95 {
	return &ConstructorInputStickerSetEmpty_FFB62B95{}
}

type ConstructorInputStickerSetID_9DE7A269 struct {
	FId1         int64
	FAccessHash2 int64
}

func (*ConstructorInputStickerSetID_9DE7A269) TLID() uint32            { return 0x9de7a269 }
func (*ConstructorInputStickerSetID_9DE7A269) TLName() string          { return "inputStickerSetID" }
func (*ConstructorInputStickerSetID_9DE7A269) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetID_9DE7A269() *ConstructorInputStickerSetID_9DE7A269 {
	return &ConstructorInputStickerSetID_9DE7A269{}
}

type ConstructorInputStickerSetPremiumGifts_C88B3B02 struct {
}

func (*ConstructorInputStickerSetPremiumGifts_C88B3B02) TLID() uint32 { return 0xc88b3b02 }
func (*ConstructorInputStickerSetPremiumGifts_C88B3B02) TLName() string {
	return "inputStickerSetPremiumGifts"
}
func (*ConstructorInputStickerSetPremiumGifts_C88B3B02) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetPremiumGifts_C88B3B02() *ConstructorInputStickerSetPremiumGifts_C88B3B02 {
	return &ConstructorInputStickerSetPremiumGifts_C88B3B02{}
}

type ConstructorInputStickerSetShortName_861CC8A0 struct {
	FShortName1 core.String
}

func (*ConstructorInputStickerSetShortName_861CC8A0) TLID() uint32 { return 0x861cc8a0 }
func (*ConstructorInputStickerSetShortName_861CC8A0) TLName() string {
	return "inputStickerSetShortName"
}
func (*ConstructorInputStickerSetShortName_861CC8A0) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetShortName_861CC8A0() *ConstructorInputStickerSetShortName_861CC8A0 {
	return &ConstructorInputStickerSetShortName_861CC8A0{}
}

type ConstructorInputStickerSetTonGifts_1CF671A0 struct {
}

func (*ConstructorInputStickerSetTonGifts_1CF671A0) TLID() uint32            { return 0x1cf671a0 }
func (*ConstructorInputStickerSetTonGifts_1CF671A0) TLName() string          { return "inputStickerSetTonGifts" }
func (*ConstructorInputStickerSetTonGifts_1CF671A0) isBoxedInputStickerSet() {}
func NewConstructorInputStickerSetTonGifts_1CF671A0() *ConstructorInputStickerSetTonGifts_1CF671A0 {
	return &ConstructorInputStickerSetTonGifts_1CF671A0{}
}

type ConstructorKeyboardButton_2F67A72F struct {
	FFlags1 uint32
	FStyle2 core.Value
	FText3  core.String
	FType4  core.Value
}

func (*ConstructorKeyboardButton_2F67A72F) TLID() uint32           { return 0x2f67a72f }
func (*ConstructorKeyboardButton_2F67A72F) TLName() string         { return "keyboardButton" }
func (*ConstructorKeyboardButton_2F67A72F) isBoxedKeyboardButton() {}
func NewConstructorKeyboardButton_2F67A72F() *ConstructorKeyboardButton_2F67A72F {
	return &ConstructorKeyboardButton_2F67A72F{}
}

type ConstructorKeyboardButtonRow_77608B83 struct {
	FButtons1 []core.Value
}

func (*ConstructorKeyboardButtonRow_77608B83) TLID() uint32              { return 0x77608b83 }
func (*ConstructorKeyboardButtonRow_77608B83) TLName() string            { return "keyboardButtonRow" }
func (*ConstructorKeyboardButtonRow_77608B83) isBoxedKeyboardButtonRow() {}
func NewConstructorKeyboardButtonRow_77608B83() *ConstructorKeyboardButtonRow_77608B83 {
	return &ConstructorKeyboardButtonRow_77608B83{}
}

type ConstructorMessageEntityBankCard_761E6AF4 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityBankCard_761E6AF4) TLID() uint32          { return 0x761e6af4 }
func (*ConstructorMessageEntityBankCard_761E6AF4) TLName() string        { return "messageEntityBankCard" }
func (*ConstructorMessageEntityBankCard_761E6AF4) isBoxedMessageEntity() {}
func NewConstructorMessageEntityBankCard_761E6AF4() *ConstructorMessageEntityBankCard_761E6AF4 {
	return &ConstructorMessageEntityBankCard_761E6AF4{}
}

type ConstructorMessageEntityBlockquote_F1CCAAAC struct {
	FFlags1     uint32
	FCollapsed2 bool
	FOffset3    int32
	FLength4    int32
}

func (*ConstructorMessageEntityBlockquote_F1CCAAAC) TLID() uint32          { return 0xf1ccaaac }
func (*ConstructorMessageEntityBlockquote_F1CCAAAC) TLName() string        { return "messageEntityBlockquote" }
func (*ConstructorMessageEntityBlockquote_F1CCAAAC) isBoxedMessageEntity() {}
func NewConstructorMessageEntityBlockquote_F1CCAAAC() *ConstructorMessageEntityBlockquote_F1CCAAAC {
	return &ConstructorMessageEntityBlockquote_F1CCAAAC{}
}

type ConstructorMessageEntityBold_BD610BC9 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityBold_BD610BC9) TLID() uint32          { return 0xbd610bc9 }
func (*ConstructorMessageEntityBold_BD610BC9) TLName() string        { return "messageEntityBold" }
func (*ConstructorMessageEntityBold_BD610BC9) isBoxedMessageEntity() {}
func NewConstructorMessageEntityBold_BD610BC9() *ConstructorMessageEntityBold_BD610BC9 {
	return &ConstructorMessageEntityBold_BD610BC9{}
}

type ConstructorMessageEntityBotCommand_6CEF8AC7 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityBotCommand_6CEF8AC7) TLID() uint32          { return 0x6cef8ac7 }
func (*ConstructorMessageEntityBotCommand_6CEF8AC7) TLName() string        { return "messageEntityBotCommand" }
func (*ConstructorMessageEntityBotCommand_6CEF8AC7) isBoxedMessageEntity() {}
func NewConstructorMessageEntityBotCommand_6CEF8AC7() *ConstructorMessageEntityBotCommand_6CEF8AC7 {
	return &ConstructorMessageEntityBotCommand_6CEF8AC7{}
}

type ConstructorMessageEntityCashtag_4C4E743F struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityCashtag_4C4E743F) TLID() uint32          { return 0x4c4e743f }
func (*ConstructorMessageEntityCashtag_4C4E743F) TLName() string        { return "messageEntityCashtag" }
func (*ConstructorMessageEntityCashtag_4C4E743F) isBoxedMessageEntity() {}
func NewConstructorMessageEntityCashtag_4C4E743F() *ConstructorMessageEntityCashtag_4C4E743F {
	return &ConstructorMessageEntityCashtag_4C4E743F{}
}

type ConstructorMessageEntityCode_28A20571 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityCode_28A20571) TLID() uint32          { return 0x28a20571 }
func (*ConstructorMessageEntityCode_28A20571) TLName() string        { return "messageEntityCode" }
func (*ConstructorMessageEntityCode_28A20571) isBoxedMessageEntity() {}
func NewConstructorMessageEntityCode_28A20571() *ConstructorMessageEntityCode_28A20571 {
	return &ConstructorMessageEntityCode_28A20571{}
}

type ConstructorMessageEntityCustomEmoji_C8CF05F8 struct {
	FOffset1     int32
	FLength2     int32
	FDocumentId3 int64
}

func (*ConstructorMessageEntityCustomEmoji_C8CF05F8) TLID() uint32 { return 0xc8cf05f8 }
func (*ConstructorMessageEntityCustomEmoji_C8CF05F8) TLName() string {
	return "messageEntityCustomEmoji"
}
func (*ConstructorMessageEntityCustomEmoji_C8CF05F8) isBoxedMessageEntity() {}
func NewConstructorMessageEntityCustomEmoji_C8CF05F8() *ConstructorMessageEntityCustomEmoji_C8CF05F8 {
	return &ConstructorMessageEntityCustomEmoji_C8CF05F8{}
}

type ConstructorMessageEntityDiffDelete_0652C1C5 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityDiffDelete_0652C1C5) TLID() uint32          { return 0x0652c1c5 }
func (*ConstructorMessageEntityDiffDelete_0652C1C5) TLName() string        { return "messageEntityDiffDelete" }
func (*ConstructorMessageEntityDiffDelete_0652C1C5) isBoxedMessageEntity() {}
func NewConstructorMessageEntityDiffDelete_0652C1C5() *ConstructorMessageEntityDiffDelete_0652C1C5 {
	return &ConstructorMessageEntityDiffDelete_0652C1C5{}
}

type ConstructorMessageEntityDiffInsert_71777116 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityDiffInsert_71777116) TLID() uint32          { return 0x71777116 }
func (*ConstructorMessageEntityDiffInsert_71777116) TLName() string        { return "messageEntityDiffInsert" }
func (*ConstructorMessageEntityDiffInsert_71777116) isBoxedMessageEntity() {}
func NewConstructorMessageEntityDiffInsert_71777116() *ConstructorMessageEntityDiffInsert_71777116 {
	return &ConstructorMessageEntityDiffInsert_71777116{}
}

type ConstructorMessageEntityDiffReplace_C6C1E5A7 struct {
	FOffset1  int32
	FLength2  int32
	FOldText3 core.String
}

func (*ConstructorMessageEntityDiffReplace_C6C1E5A7) TLID() uint32 { return 0xc6c1e5a7 }
func (*ConstructorMessageEntityDiffReplace_C6C1E5A7) TLName() string {
	return "messageEntityDiffReplace"
}
func (*ConstructorMessageEntityDiffReplace_C6C1E5A7) isBoxedMessageEntity() {}
func NewConstructorMessageEntityDiffReplace_C6C1E5A7() *ConstructorMessageEntityDiffReplace_C6C1E5A7 {
	return &ConstructorMessageEntityDiffReplace_C6C1E5A7{}
}

type ConstructorMessageEntityEmail_64E475C2 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityEmail_64E475C2) TLID() uint32          { return 0x64e475c2 }
func (*ConstructorMessageEntityEmail_64E475C2) TLName() string        { return "messageEntityEmail" }
func (*ConstructorMessageEntityEmail_64E475C2) isBoxedMessageEntity() {}
func NewConstructorMessageEntityEmail_64E475C2() *ConstructorMessageEntityEmail_64E475C2 {
	return &ConstructorMessageEntityEmail_64E475C2{}
}

type ConstructorMessageEntityFormattedDate_904AC7C7 struct {
	FFlags1     uint32
	FRelative2  bool
	FShortTime3 bool
	FLongTime4  bool
	FShortDate5 bool
	FLongDate6  bool
	FDayOfWeek7 bool
	FOffset8    int32
	FLength9    int32
	FDate10     int32
}

func (*ConstructorMessageEntityFormattedDate_904AC7C7) TLID() uint32 { return 0x904ac7c7 }
func (*ConstructorMessageEntityFormattedDate_904AC7C7) TLName() string {
	return "messageEntityFormattedDate"
}
func (*ConstructorMessageEntityFormattedDate_904AC7C7) isBoxedMessageEntity() {}
func NewConstructorMessageEntityFormattedDate_904AC7C7() *ConstructorMessageEntityFormattedDate_904AC7C7 {
	return &ConstructorMessageEntityFormattedDate_904AC7C7{}
}

type ConstructorMessageEntityHashtag_6F635B0D struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityHashtag_6F635B0D) TLID() uint32          { return 0x6f635b0d }
func (*ConstructorMessageEntityHashtag_6F635B0D) TLName() string        { return "messageEntityHashtag" }
func (*ConstructorMessageEntityHashtag_6F635B0D) isBoxedMessageEntity() {}
func NewConstructorMessageEntityHashtag_6F635B0D() *ConstructorMessageEntityHashtag_6F635B0D {
	return &ConstructorMessageEntityHashtag_6F635B0D{}
}

type ConstructorMessageEntityItalic_826F8B60 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityItalic_826F8B60) TLID() uint32          { return 0x826f8b60 }
func (*ConstructorMessageEntityItalic_826F8B60) TLName() string        { return "messageEntityItalic" }
func (*ConstructorMessageEntityItalic_826F8B60) isBoxedMessageEntity() {}
func NewConstructorMessageEntityItalic_826F8B60() *ConstructorMessageEntityItalic_826F8B60 {
	return &ConstructorMessageEntityItalic_826F8B60{}
}

type ConstructorMessageEntityMention_FA04579D struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityMention_FA04579D) TLID() uint32          { return 0xfa04579d }
func (*ConstructorMessageEntityMention_FA04579D) TLName() string        { return "messageEntityMention" }
func (*ConstructorMessageEntityMention_FA04579D) isBoxedMessageEntity() {}
func NewConstructorMessageEntityMention_FA04579D() *ConstructorMessageEntityMention_FA04579D {
	return &ConstructorMessageEntityMention_FA04579D{}
}

type ConstructorMessageEntityMentionName_DC7B1140 struct {
	FOffset1 int32
	FLength2 int32
	FUserId3 int64
}

func (*ConstructorMessageEntityMentionName_DC7B1140) TLID() uint32 { return 0xdc7b1140 }
func (*ConstructorMessageEntityMentionName_DC7B1140) TLName() string {
	return "messageEntityMentionName"
}
func (*ConstructorMessageEntityMentionName_DC7B1140) isBoxedMessageEntity() {}
func NewConstructorMessageEntityMentionName_DC7B1140() *ConstructorMessageEntityMentionName_DC7B1140 {
	return &ConstructorMessageEntityMentionName_DC7B1140{}
}

type ConstructorMessageEntityPhone_9B69E34B struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityPhone_9B69E34B) TLID() uint32          { return 0x9b69e34b }
func (*ConstructorMessageEntityPhone_9B69E34B) TLName() string        { return "messageEntityPhone" }
func (*ConstructorMessageEntityPhone_9B69E34B) isBoxedMessageEntity() {}
func NewConstructorMessageEntityPhone_9B69E34B() *ConstructorMessageEntityPhone_9B69E34B {
	return &ConstructorMessageEntityPhone_9B69E34B{}
}

type ConstructorMessageEntityPre_73924BE0 struct {
	FOffset1   int32
	FLength2   int32
	FLanguage3 core.String
}

func (*ConstructorMessageEntityPre_73924BE0) TLID() uint32          { return 0x73924be0 }
func (*ConstructorMessageEntityPre_73924BE0) TLName() string        { return "messageEntityPre" }
func (*ConstructorMessageEntityPre_73924BE0) isBoxedMessageEntity() {}
func NewConstructorMessageEntityPre_73924BE0() *ConstructorMessageEntityPre_73924BE0 {
	return &ConstructorMessageEntityPre_73924BE0{}
}

type ConstructorMessageEntitySpoiler_32CA960F struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntitySpoiler_32CA960F) TLID() uint32          { return 0x32ca960f }
func (*ConstructorMessageEntitySpoiler_32CA960F) TLName() string        { return "messageEntitySpoiler" }
func (*ConstructorMessageEntitySpoiler_32CA960F) isBoxedMessageEntity() {}
func NewConstructorMessageEntitySpoiler_32CA960F() *ConstructorMessageEntitySpoiler_32CA960F {
	return &ConstructorMessageEntitySpoiler_32CA960F{}
}

type ConstructorMessageEntityStrike_BF0693D4 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityStrike_BF0693D4) TLID() uint32          { return 0xbf0693d4 }
func (*ConstructorMessageEntityStrike_BF0693D4) TLName() string        { return "messageEntityStrike" }
func (*ConstructorMessageEntityStrike_BF0693D4) isBoxedMessageEntity() {}
func NewConstructorMessageEntityStrike_BF0693D4() *ConstructorMessageEntityStrike_BF0693D4 {
	return &ConstructorMessageEntityStrike_BF0693D4{}
}

type ConstructorMessageEntityTextUrl_76A6D327 struct {
	FOffset1 int32
	FLength2 int32
	FUrl3    core.String
}

func (*ConstructorMessageEntityTextUrl_76A6D327) TLID() uint32          { return 0x76a6d327 }
func (*ConstructorMessageEntityTextUrl_76A6D327) TLName() string        { return "messageEntityTextUrl" }
func (*ConstructorMessageEntityTextUrl_76A6D327) isBoxedMessageEntity() {}
func NewConstructorMessageEntityTextUrl_76A6D327() *ConstructorMessageEntityTextUrl_76A6D327 {
	return &ConstructorMessageEntityTextUrl_76A6D327{}
}

type ConstructorMessageEntityTonAddress_FDABBFCD struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityTonAddress_FDABBFCD) TLID() uint32          { return 0xfdabbfcd }
func (*ConstructorMessageEntityTonAddress_FDABBFCD) TLName() string        { return "messageEntityTonAddress" }
func (*ConstructorMessageEntityTonAddress_FDABBFCD) isBoxedMessageEntity() {}
func NewConstructorMessageEntityTonAddress_FDABBFCD() *ConstructorMessageEntityTonAddress_FDABBFCD {
	return &ConstructorMessageEntityTonAddress_FDABBFCD{}
}

type ConstructorMessageEntityUnderline_9C4E7E8B struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityUnderline_9C4E7E8B) TLID() uint32          { return 0x9c4e7e8b }
func (*ConstructorMessageEntityUnderline_9C4E7E8B) TLName() string        { return "messageEntityUnderline" }
func (*ConstructorMessageEntityUnderline_9C4E7E8B) isBoxedMessageEntity() {}
func NewConstructorMessageEntityUnderline_9C4E7E8B() *ConstructorMessageEntityUnderline_9C4E7E8B {
	return &ConstructorMessageEntityUnderline_9C4E7E8B{}
}

type ConstructorMessageEntityUnknown_BB92BA95 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityUnknown_BB92BA95) TLID() uint32          { return 0xbb92ba95 }
func (*ConstructorMessageEntityUnknown_BB92BA95) TLName() string        { return "messageEntityUnknown" }
func (*ConstructorMessageEntityUnknown_BB92BA95) isBoxedMessageEntity() {}
func NewConstructorMessageEntityUnknown_BB92BA95() *ConstructorMessageEntityUnknown_BB92BA95 {
	return &ConstructorMessageEntityUnknown_BB92BA95{}
}

type ConstructorMessageEntityUrl_6ED02538 struct {
	FOffset1 int32
	FLength2 int32
}

func (*ConstructorMessageEntityUrl_6ED02538) TLID() uint32          { return 0x6ed02538 }
func (*ConstructorMessageEntityUrl_6ED02538) TLName() string        { return "messageEntityUrl" }
func (*ConstructorMessageEntityUrl_6ED02538) isBoxedMessageEntity() {}
func NewConstructorMessageEntityUrl_6ED02538() *ConstructorMessageEntityUrl_6ED02538 {
	return &ConstructorMessageEntityUrl_6ED02538{}
}

type ConstructorMessageRange_0AE30253 struct {
	FMinId1 int32
	FMaxId2 int32
}

func (*ConstructorMessageRange_0AE30253) TLID() uint32         { return 0x0ae30253 }
func (*ConstructorMessageRange_0AE30253) TLName() string       { return "messageRange" }
func (*ConstructorMessageRange_0AE30253) isBoxedMessageRange() {}
func NewConstructorMessageRange_0AE30253() *ConstructorMessageRange_0AE30253 {
	return &ConstructorMessageRange_0AE30253{}
}

type ConstructorPrivacyKeyAbout_A486B761 struct {
}

func (*ConstructorPrivacyKeyAbout_A486B761) TLID() uint32       { return 0xa486b761 }
func (*ConstructorPrivacyKeyAbout_A486B761) TLName() string     { return "privacyKeyAbout" }
func (*ConstructorPrivacyKeyAbout_A486B761) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyAbout_A486B761() *ConstructorPrivacyKeyAbout_A486B761 {
	return &ConstructorPrivacyKeyAbout_A486B761{}
}

type ConstructorPrivacyKeyAddedByPhone_42FFD42B struct {
}

func (*ConstructorPrivacyKeyAddedByPhone_42FFD42B) TLID() uint32       { return 0x42ffd42b }
func (*ConstructorPrivacyKeyAddedByPhone_42FFD42B) TLName() string     { return "privacyKeyAddedByPhone" }
func (*ConstructorPrivacyKeyAddedByPhone_42FFD42B) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyAddedByPhone_42FFD42B() *ConstructorPrivacyKeyAddedByPhone_42FFD42B {
	return &ConstructorPrivacyKeyAddedByPhone_42FFD42B{}
}

type ConstructorPrivacyKeyBirthday_2000A518 struct {
}

func (*ConstructorPrivacyKeyBirthday_2000A518) TLID() uint32       { return 0x2000a518 }
func (*ConstructorPrivacyKeyBirthday_2000A518) TLName() string     { return "privacyKeyBirthday" }
func (*ConstructorPrivacyKeyBirthday_2000A518) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyBirthday_2000A518() *ConstructorPrivacyKeyBirthday_2000A518 {
	return &ConstructorPrivacyKeyBirthday_2000A518{}
}

type ConstructorPrivacyKeyChatInvite_500E6DFA struct {
}

func (*ConstructorPrivacyKeyChatInvite_500E6DFA) TLID() uint32       { return 0x500e6dfa }
func (*ConstructorPrivacyKeyChatInvite_500E6DFA) TLName() string     { return "privacyKeyChatInvite" }
func (*ConstructorPrivacyKeyChatInvite_500E6DFA) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyChatInvite_500E6DFA() *ConstructorPrivacyKeyChatInvite_500E6DFA {
	return &ConstructorPrivacyKeyChatInvite_500E6DFA{}
}

type ConstructorPrivacyKeyForwards_69EC56A3 struct {
}

func (*ConstructorPrivacyKeyForwards_69EC56A3) TLID() uint32       { return 0x69ec56a3 }
func (*ConstructorPrivacyKeyForwards_69EC56A3) TLName() string     { return "privacyKeyForwards" }
func (*ConstructorPrivacyKeyForwards_69EC56A3) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyForwards_69EC56A3() *ConstructorPrivacyKeyForwards_69EC56A3 {
	return &ConstructorPrivacyKeyForwards_69EC56A3{}
}

type ConstructorPrivacyKeyNoPaidMessages_17D348D2 struct {
}

func (*ConstructorPrivacyKeyNoPaidMessages_17D348D2) TLID() uint32 { return 0x17d348d2 }
func (*ConstructorPrivacyKeyNoPaidMessages_17D348D2) TLName() string {
	return "privacyKeyNoPaidMessages"
}
func (*ConstructorPrivacyKeyNoPaidMessages_17D348D2) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyNoPaidMessages_17D348D2() *ConstructorPrivacyKeyNoPaidMessages_17D348D2 {
	return &ConstructorPrivacyKeyNoPaidMessages_17D348D2{}
}

type ConstructorPrivacyKeyPhoneCall_3D662B7B struct {
}

func (*ConstructorPrivacyKeyPhoneCall_3D662B7B) TLID() uint32       { return 0x3d662b7b }
func (*ConstructorPrivacyKeyPhoneCall_3D662B7B) TLName() string     { return "privacyKeyPhoneCall" }
func (*ConstructorPrivacyKeyPhoneCall_3D662B7B) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyPhoneCall_3D662B7B() *ConstructorPrivacyKeyPhoneCall_3D662B7B {
	return &ConstructorPrivacyKeyPhoneCall_3D662B7B{}
}

type ConstructorPrivacyKeyPhoneNumber_D19AE46D struct {
}

func (*ConstructorPrivacyKeyPhoneNumber_D19AE46D) TLID() uint32       { return 0xd19ae46d }
func (*ConstructorPrivacyKeyPhoneNumber_D19AE46D) TLName() string     { return "privacyKeyPhoneNumber" }
func (*ConstructorPrivacyKeyPhoneNumber_D19AE46D) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyPhoneNumber_D19AE46D() *ConstructorPrivacyKeyPhoneNumber_D19AE46D {
	return &ConstructorPrivacyKeyPhoneNumber_D19AE46D{}
}

type ConstructorPrivacyKeyPhoneP2P_39491CC8 struct {
}

func (*ConstructorPrivacyKeyPhoneP2P_39491CC8) TLID() uint32       { return 0x39491cc8 }
func (*ConstructorPrivacyKeyPhoneP2P_39491CC8) TLName() string     { return "privacyKeyPhoneP2P" }
func (*ConstructorPrivacyKeyPhoneP2P_39491CC8) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyPhoneP2P_39491CC8() *ConstructorPrivacyKeyPhoneP2P_39491CC8 {
	return &ConstructorPrivacyKeyPhoneP2P_39491CC8{}
}

type ConstructorPrivacyKeyProfilePhoto_96151FED struct {
}

func (*ConstructorPrivacyKeyProfilePhoto_96151FED) TLID() uint32       { return 0x96151fed }
func (*ConstructorPrivacyKeyProfilePhoto_96151FED) TLName() string     { return "privacyKeyProfilePhoto" }
func (*ConstructorPrivacyKeyProfilePhoto_96151FED) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyProfilePhoto_96151FED() *ConstructorPrivacyKeyProfilePhoto_96151FED {
	return &ConstructorPrivacyKeyProfilePhoto_96151FED{}
}

type ConstructorPrivacyKeySavedMusic_FF7A571B struct {
}

func (*ConstructorPrivacyKeySavedMusic_FF7A571B) TLID() uint32       { return 0xff7a571b }
func (*ConstructorPrivacyKeySavedMusic_FF7A571B) TLName() string     { return "privacyKeySavedMusic" }
func (*ConstructorPrivacyKeySavedMusic_FF7A571B) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeySavedMusic_FF7A571B() *ConstructorPrivacyKeySavedMusic_FF7A571B {
	return &ConstructorPrivacyKeySavedMusic_FF7A571B{}
}

type ConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8 struct {
}

func (*ConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8) TLID() uint32 { return 0x2ca4fdf8 }
func (*ConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8) TLName() string {
	return "privacyKeyStarGiftsAutoSave"
}
func (*ConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8() *ConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8 {
	return &ConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8{}
}

type ConstructorPrivacyKeyStatusTimestamp_BC2EAB30 struct {
}

func (*ConstructorPrivacyKeyStatusTimestamp_BC2EAB30) TLID() uint32 { return 0xbc2eab30 }
func (*ConstructorPrivacyKeyStatusTimestamp_BC2EAB30) TLName() string {
	return "privacyKeyStatusTimestamp"
}
func (*ConstructorPrivacyKeyStatusTimestamp_BC2EAB30) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyStatusTimestamp_BC2EAB30() *ConstructorPrivacyKeyStatusTimestamp_BC2EAB30 {
	return &ConstructorPrivacyKeyStatusTimestamp_BC2EAB30{}
}

type ConstructorPrivacyKeyVoiceMessages_0697F414 struct {
}

func (*ConstructorPrivacyKeyVoiceMessages_0697F414) TLID() uint32       { return 0x0697f414 }
func (*ConstructorPrivacyKeyVoiceMessages_0697F414) TLName() string     { return "privacyKeyVoiceMessages" }
func (*ConstructorPrivacyKeyVoiceMessages_0697F414) isBoxedPrivacyKey() {}
func NewConstructorPrivacyKeyVoiceMessages_0697F414() *ConstructorPrivacyKeyVoiceMessages_0697F414 {
	return &ConstructorPrivacyKeyVoiceMessages_0697F414{}
}

type ConstructorPrivacyValueAllowAll_65427B82 struct {
}

func (*ConstructorPrivacyValueAllowAll_65427B82) TLID() uint32        { return 0x65427b82 }
func (*ConstructorPrivacyValueAllowAll_65427B82) TLName() string      { return "privacyValueAllowAll" }
func (*ConstructorPrivacyValueAllowAll_65427B82) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueAllowAll_65427B82() *ConstructorPrivacyValueAllowAll_65427B82 {
	return &ConstructorPrivacyValueAllowAll_65427B82{}
}

type ConstructorPrivacyValueAllowBots_21461B5D struct {
}

func (*ConstructorPrivacyValueAllowBots_21461B5D) TLID() uint32        { return 0x21461b5d }
func (*ConstructorPrivacyValueAllowBots_21461B5D) TLName() string      { return "privacyValueAllowBots" }
func (*ConstructorPrivacyValueAllowBots_21461B5D) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueAllowBots_21461B5D() *ConstructorPrivacyValueAllowBots_21461B5D {
	return &ConstructorPrivacyValueAllowBots_21461B5D{}
}

type ConstructorPrivacyValueAllowChatParticipants_6B134E8E struct {
	FChats1 []int64
}

func (*ConstructorPrivacyValueAllowChatParticipants_6B134E8E) TLID() uint32 { return 0x6b134e8e }
func (*ConstructorPrivacyValueAllowChatParticipants_6B134E8E) TLName() string {
	return "privacyValueAllowChatParticipants"
}
func (*ConstructorPrivacyValueAllowChatParticipants_6B134E8E) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueAllowChatParticipants_6B134E8E() *ConstructorPrivacyValueAllowChatParticipants_6B134E8E {
	return &ConstructorPrivacyValueAllowChatParticipants_6B134E8E{}
}

type ConstructorPrivacyValueAllowCloseFriends_F7E8D89B struct {
}

func (*ConstructorPrivacyValueAllowCloseFriends_F7E8D89B) TLID() uint32 { return 0xf7e8d89b }
func (*ConstructorPrivacyValueAllowCloseFriends_F7E8D89B) TLName() string {
	return "privacyValueAllowCloseFriends"
}
func (*ConstructorPrivacyValueAllowCloseFriends_F7E8D89B) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueAllowCloseFriends_F7E8D89B() *ConstructorPrivacyValueAllowCloseFriends_F7E8D89B {
	return &ConstructorPrivacyValueAllowCloseFriends_F7E8D89B{}
}

type ConstructorPrivacyValueAllowContacts_FFFE1BAC struct {
}

func (*ConstructorPrivacyValueAllowContacts_FFFE1BAC) TLID() uint32 { return 0xfffe1bac }
func (*ConstructorPrivacyValueAllowContacts_FFFE1BAC) TLName() string {
	return "privacyValueAllowContacts"
}
func (*ConstructorPrivacyValueAllowContacts_FFFE1BAC) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueAllowContacts_FFFE1BAC() *ConstructorPrivacyValueAllowContacts_FFFE1BAC {
	return &ConstructorPrivacyValueAllowContacts_FFFE1BAC{}
}

type ConstructorPrivacyValueAllowPremium_ECE9814B struct {
}

func (*ConstructorPrivacyValueAllowPremium_ECE9814B) TLID() uint32 { return 0xece9814b }
func (*ConstructorPrivacyValueAllowPremium_ECE9814B) TLName() string {
	return "privacyValueAllowPremium"
}
func (*ConstructorPrivacyValueAllowPremium_ECE9814B) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueAllowPremium_ECE9814B() *ConstructorPrivacyValueAllowPremium_ECE9814B {
	return &ConstructorPrivacyValueAllowPremium_ECE9814B{}
}

type ConstructorPrivacyValueAllowUsers_B8905FB2 struct {
	FUsers1 []int64
}

func (*ConstructorPrivacyValueAllowUsers_B8905FB2) TLID() uint32        { return 0xb8905fb2 }
func (*ConstructorPrivacyValueAllowUsers_B8905FB2) TLName() string      { return "privacyValueAllowUsers" }
func (*ConstructorPrivacyValueAllowUsers_B8905FB2) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueAllowUsers_B8905FB2() *ConstructorPrivacyValueAllowUsers_B8905FB2 {
	return &ConstructorPrivacyValueAllowUsers_B8905FB2{}
}

type ConstructorPrivacyValueDisallowAll_8B73E763 struct {
}

func (*ConstructorPrivacyValueDisallowAll_8B73E763) TLID() uint32        { return 0x8b73e763 }
func (*ConstructorPrivacyValueDisallowAll_8B73E763) TLName() string      { return "privacyValueDisallowAll" }
func (*ConstructorPrivacyValueDisallowAll_8B73E763) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueDisallowAll_8B73E763() *ConstructorPrivacyValueDisallowAll_8B73E763 {
	return &ConstructorPrivacyValueDisallowAll_8B73E763{}
}

type ConstructorPrivacyValueDisallowBots_F6A5F82F struct {
}

func (*ConstructorPrivacyValueDisallowBots_F6A5F82F) TLID() uint32 { return 0xf6a5f82f }
func (*ConstructorPrivacyValueDisallowBots_F6A5F82F) TLName() string {
	return "privacyValueDisallowBots"
}
func (*ConstructorPrivacyValueDisallowBots_F6A5F82F) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueDisallowBots_F6A5F82F() *ConstructorPrivacyValueDisallowBots_F6A5F82F {
	return &ConstructorPrivacyValueDisallowBots_F6A5F82F{}
}

type ConstructorPrivacyValueDisallowChatParticipants_41C87565 struct {
	FChats1 []int64
}

func (*ConstructorPrivacyValueDisallowChatParticipants_41C87565) TLID() uint32 { return 0x41c87565 }
func (*ConstructorPrivacyValueDisallowChatParticipants_41C87565) TLName() string {
	return "privacyValueDisallowChatParticipants"
}
func (*ConstructorPrivacyValueDisallowChatParticipants_41C87565) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueDisallowChatParticipants_41C87565() *ConstructorPrivacyValueDisallowChatParticipants_41C87565 {
	return &ConstructorPrivacyValueDisallowChatParticipants_41C87565{}
}

type ConstructorPrivacyValueDisallowContacts_F888FA1A struct {
}

func (*ConstructorPrivacyValueDisallowContacts_F888FA1A) TLID() uint32 { return 0xf888fa1a }
func (*ConstructorPrivacyValueDisallowContacts_F888FA1A) TLName() string {
	return "privacyValueDisallowContacts"
}
func (*ConstructorPrivacyValueDisallowContacts_F888FA1A) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueDisallowContacts_F888FA1A() *ConstructorPrivacyValueDisallowContacts_F888FA1A {
	return &ConstructorPrivacyValueDisallowContacts_F888FA1A{}
}

type ConstructorPrivacyValueDisallowUsers_E4621141 struct {
	FUsers1 []int64
}

func (*ConstructorPrivacyValueDisallowUsers_E4621141) TLID() uint32 { return 0xe4621141 }
func (*ConstructorPrivacyValueDisallowUsers_E4621141) TLName() string {
	return "privacyValueDisallowUsers"
}
func (*ConstructorPrivacyValueDisallowUsers_E4621141) isBoxedPrivacyRule() {}
func NewConstructorPrivacyValueDisallowUsers_E4621141() *ConstructorPrivacyValueDisallowUsers_E4621141 {
	return &ConstructorPrivacyValueDisallowUsers_E4621141{}
}

type ConstructorReceivedNotifyMessage_A384B779 struct {
	FId1    int32
	FFlags2 int32
}

func (*ConstructorReceivedNotifyMessage_A384B779) TLID() uint32                  { return 0xa384b779 }
func (*ConstructorReceivedNotifyMessage_A384B779) TLName() string                { return "receivedNotifyMessage" }
func (*ConstructorReceivedNotifyMessage_A384B779) isBoxedReceivedNotifyMessage() {}
func NewConstructorReceivedNotifyMessage_A384B779() *ConstructorReceivedNotifyMessage_A384B779 {
	return &ConstructorReceivedNotifyMessage_A384B779{}
}

type ConstructorReplyInlineMarkup_B2B15770 struct {
	FFlags1      uint32
	FForceReply2 bool
	FRows3       []core.Value
}

func (*ConstructorReplyInlineMarkup_B2B15770) TLID() uint32        { return 0xb2b15770 }
func (*ConstructorReplyInlineMarkup_B2B15770) TLName() string      { return "replyInlineMarkup" }
func (*ConstructorReplyInlineMarkup_B2B15770) isBoxedReplyMarkup() {}
func NewConstructorReplyInlineMarkup_B2B15770() *ConstructorReplyInlineMarkup_B2B15770 {
	return &ConstructorReplyInlineMarkup_B2B15770{}
}

type ConstructorReplyKeyboardForceReply_86B40B08 struct {
	FFlags1       uint32
	FSingleUse2   bool
	FSelective3   bool
	FPlaceholder4 *core.String
}

func (*ConstructorReplyKeyboardForceReply_86B40B08) TLID() uint32        { return 0x86b40b08 }
func (*ConstructorReplyKeyboardForceReply_86B40B08) TLName() string      { return "replyKeyboardForceReply" }
func (*ConstructorReplyKeyboardForceReply_86B40B08) isBoxedReplyMarkup() {}
func NewConstructorReplyKeyboardForceReply_86B40B08() *ConstructorReplyKeyboardForceReply_86B40B08 {
	return &ConstructorReplyKeyboardForceReply_86B40B08{}
}

type ConstructorReplyKeyboardHide_A03E5B85 struct {
	FFlags1     uint32
	FSelective2 bool
}

func (*ConstructorReplyKeyboardHide_A03E5B85) TLID() uint32        { return 0xa03e5b85 }
func (*ConstructorReplyKeyboardHide_A03E5B85) TLName() string      { return "replyKeyboardHide" }
func (*ConstructorReplyKeyboardHide_A03E5B85) isBoxedReplyMarkup() {}
func NewConstructorReplyKeyboardHide_A03E5B85() *ConstructorReplyKeyboardHide_A03E5B85 {
	return &ConstructorReplyKeyboardHide_A03E5B85{}
}

type ConstructorReplyKeyboardMarkup_85DD99D1 struct {
	FFlags1       uint32
	FResize2      bool
	FSingleUse3   bool
	FSelective4   bool
	FPersistent5  bool
	FForceReply6  bool
	FRows7        []core.Value
	FPlaceholder8 *core.String
}

func (*ConstructorReplyKeyboardMarkup_85DD99D1) TLID() uint32        { return 0x85dd99d1 }
func (*ConstructorReplyKeyboardMarkup_85DD99D1) TLName() string      { return "replyKeyboardMarkup" }
func (*ConstructorReplyKeyboardMarkup_85DD99D1) isBoxedReplyMarkup() {}
func NewConstructorReplyKeyboardMarkup_85DD99D1() *ConstructorReplyKeyboardMarkup_85DD99D1 {
	return &ConstructorReplyKeyboardMarkup_85DD99D1{}
}

type ConstructorStickerPack_12B299D4 struct {
	FEmoticon1  core.String
	FDocuments2 []int64
}

func (*ConstructorStickerPack_12B299D4) TLID() uint32        { return 0x12b299d4 }
func (*ConstructorStickerPack_12B299D4) TLName() string      { return "stickerPack" }
func (*ConstructorStickerPack_12B299D4) isBoxedStickerPack() {}
func NewConstructorStickerPack_12B299D4() *ConstructorStickerPack_12B299D4 {
	return &ConstructorStickerPack_12B299D4{}
}

type ConstructorStickerSet_2DD14EDC struct {
	FFlags1              uint32
	FArchived2           bool
	FOfficial3           bool
	FMasks4              bool
	FEmojis5             bool
	FTextColor6          bool
	FChannelEmojiStatus7 bool
	FCreator8            bool
	FInstalledDate9      *int32
	FId10                int64
	FAccessHash11        int64
	FTitle12             core.String
	FShortName13         core.String
	FThumbs14            *[]core.Value
	FThumbDcId15         *int32
	FThumbVersion16      *int32
	FThumbDocumentId17   *int64
	FCount18             int32
	FHash19              int32
}

func (*ConstructorStickerSet_2DD14EDC) TLID() uint32       { return 0x2dd14edc }
func (*ConstructorStickerSet_2DD14EDC) TLName() string     { return "stickerSet" }
func (*ConstructorStickerSet_2DD14EDC) isBoxedStickerSet() {}
func NewConstructorStickerSet_2DD14EDC() *ConstructorStickerSet_2DD14EDC {
	return &ConstructorStickerSet_2DD14EDC{}
}

type ConstructorWebPage_E89C45B2 struct {
	FFlags1           uint32
	FHasLargeMedia2   bool
	FVideoCoverPhoto3 bool
	FId4              int64
	FUrl5             core.String
	FDisplayUrl6      core.String
	FHash7            int32
	FType8            *core.String
	FSiteName9        *core.String
	FTitle10          *core.String
	FDescription11    *core.String
	FPhoto12          core.Value
	FEmbedUrl13       *core.String
	FEmbedType14      *core.String
	FEmbedWidth15     *int32
	FEmbedHeight16    *int32
	FDuration17       *int32
	FAuthor18         *core.String
	FDocument19       core.Value
	FCachedPage20     core.Value
	FAttributes21     *[]core.Value
}

func (*ConstructorWebPage_E89C45B2) TLID() uint32    { return 0xe89c45b2 }
func (*ConstructorWebPage_E89C45B2) TLName() string  { return "webPage" }
func (*ConstructorWebPage_E89C45B2) isBoxedWebPage() {}
func NewConstructorWebPage_E89C45B2() *ConstructorWebPage_E89C45B2 {
	return &ConstructorWebPage_E89C45B2{}
}

type ConstructorWebPageEmpty_211A1788 struct {
	FFlags1 uint32
	FId2    int64
	FUrl3   *core.String
}

func (*ConstructorWebPageEmpty_211A1788) TLID() uint32    { return 0x211a1788 }
func (*ConstructorWebPageEmpty_211A1788) TLName() string  { return "webPageEmpty" }
func (*ConstructorWebPageEmpty_211A1788) isBoxedWebPage() {}
func NewConstructorWebPageEmpty_211A1788() *ConstructorWebPageEmpty_211A1788 {
	return &ConstructorWebPageEmpty_211A1788{}
}

type ConstructorWebPageNotModified_7311CA11 struct {
	FFlags1           uint32
	FCachedPageViews2 *int32
}

func (*ConstructorWebPageNotModified_7311CA11) TLID() uint32    { return 0x7311ca11 }
func (*ConstructorWebPageNotModified_7311CA11) TLName() string  { return "webPageNotModified" }
func (*ConstructorWebPageNotModified_7311CA11) isBoxedWebPage() {}
func NewConstructorWebPageNotModified_7311CA11() *ConstructorWebPageNotModified_7311CA11 {
	return &ConstructorWebPageNotModified_7311CA11{}
}

type ConstructorWebPagePending_B0D13E47 struct {
	FFlags1 uint32
	FId2    int64
	FUrl3   *core.String
	FDate4  int32
}

func (*ConstructorWebPagePending_B0D13E47) TLID() uint32    { return 0xb0d13e47 }
func (*ConstructorWebPagePending_B0D13E47) TLName() string  { return "webPagePending" }
func (*ConstructorWebPagePending_B0D13E47) isBoxedWebPage() {}
func NewConstructorWebPagePending_B0D13E47() *ConstructorWebPagePending_B0D13E47 {
	return &ConstructorWebPagePending_B0D13E47{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "accountDaysTTL", Constructor: 0xb8d0afdf, Result: "AccountDaysTTL", Function: false, Fields: []core.Field{{Name: "days", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountDaysTTL_B8D0AFDF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "authorization", Constructor: 0xad01d61d, Result: "Authorization", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "current", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "official_app", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "password_pending", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "encrypted_requests_disabled", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "call_requests_disabled", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "unconfirmed", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "hash", Type: "long", Flag: -1, Index: 7}, {Name: "device_model", Type: "string", Flag: -1, Index: 8}, {Name: "platform", Type: "string", Flag: -1, Index: 9}, {Name: "system_version", Type: "string", Flag: -1, Index: 10}, {Name: "api_id", Type: "int", Flag: -1, Index: 11}, {Name: "app_name", Type: "string", Flag: -1, Index: 12}, {Name: "app_version", Type: "string", Flag: -1, Index: 13}, {Name: "date_created", Type: "int", Flag: -1, Index: 14}, {Name: "date_active", Type: "int", Flag: -1, Index: 15}, {Name: "ip", Type: "string", Flag: -1, Index: 16}, {Name: "country", Type: "string", Flag: -1, Index: 17}, {Name: "region", Type: "string", Flag: -1, Index: 18}}}, func() core.Value { return &ConstructorAuthorization_AD01D61D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botCommand", Constructor: 0x9852d6d2, Result: "BotCommand", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "ephemeral", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "command", Type: "string", Flag: -1, Index: 2}, {Name: "description", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorBotCommand_9852D6D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInfo", Constructor: 0x4d8a0299, Result: "BotInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_preview_medias", Type: "flags.6?true", Flag: 6, Index: 1}, {Name: "user_id", Type: "flags.0?long", Flag: 0, Index: 2}, {Name: "description", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "description_photo", Type: "flags.4?Photo", Flag: 4, Index: 4}, {Name: "description_document", Type: "flags.5?Document", Flag: 5, Index: 5}, {Name: "commands", Type: "flags.2?Vector<BotCommand>", Flag: 2, Index: 6}, {Name: "menu_button", Type: "flags.3?BotMenuButton", Flag: 3, Index: 7}, {Name: "privacy_policy_url", Type: "flags.7?string", Flag: 7, Index: 8}, {Name: "app_settings", Type: "flags.8?BotAppSettings", Flag: 8, Index: 9}, {Name: "verifier_settings", Type: "flags.9?BotVerifierSettings", Flag: 9, Index: 10}}}, func() core.Value { return &ConstructorBotInfo_4D8A0299{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageMediaAuto", Constructor: 0x764cf810, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "message", Type: "string", Flag: -1, Index: 2}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 3}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorBotInlineMessageMediaAuto_764CF810{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageMediaContact", Constructor: 0x18d1cdc2, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "phone_number", Type: "string", Flag: -1, Index: 1}, {Name: "first_name", Type: "string", Flag: -1, Index: 2}, {Name: "last_name", Type: "string", Flag: -1, Index: 3}, {Name: "vcard", Type: "string", Flag: -1, Index: 4}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorBotInlineMessageMediaContact_18D1CDC2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageMediaGeo", Constructor: 0x051846fd, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "geo", Type: "GeoPoint", Flag: -1, Index: 1}, {Name: "heading", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "period", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "proximity_notification_radius", Type: "flags.3?int", Flag: 3, Index: 4}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorBotInlineMessageMediaGeo_051846FD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageMediaInvoice", Constructor: 0x354a9b09, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "shipping_address_requested", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "test", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "title", Type: "string", Flag: -1, Index: 3}, {Name: "description", Type: "string", Flag: -1, Index: 4}, {Name: "photo", Type: "flags.0?WebDocument", Flag: 0, Index: 5}, {Name: "currency", Type: "string", Flag: -1, Index: 6}, {Name: "total_amount", Type: "long", Flag: -1, Index: 7}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 8}}}, func() core.Value { return &ConstructorBotInlineMessageMediaInvoice_354A9B09{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageMediaVenue", Constructor: 0x8a86659c, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "geo", Type: "GeoPoint", Flag: -1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "address", Type: "string", Flag: -1, Index: 3}, {Name: "provider", Type: "string", Flag: -1, Index: 4}, {Name: "venue_id", Type: "string", Flag: -1, Index: 5}, {Name: "venue_type", Type: "string", Flag: -1, Index: 6}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 7}}}, func() core.Value { return &ConstructorBotInlineMessageMediaVenue_8A86659C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageMediaWebPage", Constructor: 0x809ad9a6, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "force_large_media", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "force_small_media", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "manual", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "safe", Type: "flags.8?true", Flag: 8, Index: 5}, {Name: "message", Type: "string", Flag: -1, Index: 6}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 7}, {Name: "url", Type: "string", Flag: -1, Index: 8}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 9}}}, func() core.Value { return &ConstructorBotInlineMessageMediaWebPage_809AD9A6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageRichMessage", Constructor: 0x0a617e7b, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 1}, {Name: "rich_message", Type: "RichMessage", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorBotInlineMessageRichMessage_0A617E7B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageText", Constructor: 0x8c7f65e2, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_webpage", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "invert_media", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "message", Type: "string", Flag: -1, Index: 3}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 4}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorBotInlineMessageText_8C7F65E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botInlineMessageWidget", Constructor: 0xbaa17834, Result: "BotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "width", Type: "int", Flag: -1, Index: 2}, {Name: "height", Type: "int", Flag: -1, Index: 3}, {Name: "payload", Type: "bytes", Flag: -1, Index: 4}, {Name: "public_data", Type: "flags.0?string", Flag: 0, Index: 5}, {Name: "public_data_hash", Type: "flags.0?long", Flag: 0, Index: 6}, {Name: "chat_data", Type: "flags.1?string", Flag: 1, Index: 7}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 8}, {Name: "widget_id", Type: "flags.3?long", Flag: 3, Index: 9}, {Name: "message", Type: "string", Flag: -1, Index: 10}, {Name: "entities", Type: "flags.4?Vector<MessageEntity>", Flag: 4, Index: 11}}}, func() core.Value { return &ConstructorBotInlineMessageWidget_BAA17834{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelMessagesFilter", Constructor: 0xcd77d957, Result: "ChannelMessagesFilter", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "exclude_new_messages", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "ranges", Type: "Vector<MessageRange>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorChannelMessagesFilter_CD77D957{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelMessagesFilterEmpty", Constructor: 0x94d42ee7, Result: "ChannelMessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelMessagesFilterEmpty_94D42EE7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipant", Constructor: 0x1bd54456, Result: "ChannelParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}, {Name: "subscription_until_date", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "rank", Type: "flags.2?string", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorChannelParticipant_1BD54456{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantAdmin", Constructor: 0x34c3bb53, Result: "ChannelParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_edit", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "self", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}, {Name: "inviter_id", Type: "flags.1?long", Flag: 1, Index: 4}, {Name: "promoted_by", Type: "long", Flag: -1, Index: 5}, {Name: "date", Type: "int", Flag: -1, Index: 6}, {Name: "admin_rights", Type: "ChatAdminRights", Flag: -1, Index: 7}, {Name: "rank", Type: "flags.2?string", Flag: 2, Index: 8}}}, func() core.Value { return &ConstructorChannelParticipantAdmin_34C3BB53{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantBanned", Constructor: 0xd5f0ad91, Result: "ChannelParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "left", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "kicked_by", Type: "long", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "banned_rights", Type: "ChatBannedRights", Flag: -1, Index: 5}, {Name: "rank", Type: "flags.2?string", Flag: 2, Index: 6}}}, func() core.Value { return &ConstructorChannelParticipantBanned_D5F0AD91{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantCreator", Constructor: 0x2fe601d3, Result: "ChannelParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "admin_rights", Type: "ChatAdminRights", Flag: -1, Index: 2}, {Name: "rank", Type: "flags.0?string", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorChannelParticipantCreator_2FE601D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantLeft", Constructor: 0x1b03f006, Result: "ChannelParticipant", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelParticipantLeft_1B03F006{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantSelf", Constructor: 0xa9478a1a, Result: "ChannelParticipant", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "via_request", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "inviter_id", Type: "long", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "subscription_until_date", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "rank", Type: "flags.2?string", Flag: 2, Index: 6}}}, func() core.Value { return &ConstructorChannelParticipantSelf_A9478A1A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsAdmins", Constructor: 0xb4608969, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelParticipantsAdmins_B4608969{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsBanned", Constructor: 0x1427a5e1, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{{Name: "q", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelParticipantsBanned_1427A5E1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsBots", Constructor: 0xb0d1865b, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelParticipantsBots_B0D1865B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsContacts", Constructor: 0xbb6ae88d, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{{Name: "q", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelParticipantsContacts_BB6AE88D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsKicked", Constructor: 0xa3b54985, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{{Name: "q", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelParticipantsKicked_A3B54985{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsMentions", Constructor: 0xe04b5ceb, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "q", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "top_msg_id", Type: "flags.1?int", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorChannelParticipantsMentions_E04B5CEB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsRecent", Constructor: 0xde3f3c79, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChannelParticipantsRecent_DE3F3C79{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "channelParticipantsSearch", Constructor: 0x0656ac4b, Result: "ChannelParticipantsFilter", Function: false, Fields: []core.Field{{Name: "q", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChannelParticipantsSearch_0656AC4B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatInvite", Constructor: 0x5c9d3702, Result: "ChatInvite", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "broadcast", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "public", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "megagroup", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "request_needed", Type: "flags.6?true", Flag: 6, Index: 5}, {Name: "verified", Type: "flags.7?true", Flag: 7, Index: 6}, {Name: "scam", Type: "flags.8?true", Flag: 8, Index: 7}, {Name: "fake", Type: "flags.9?true", Flag: 9, Index: 8}, {Name: "can_refulfill_subscription", Type: "flags.11?true", Flag: 11, Index: 9}, {Name: "title", Type: "string", Flag: -1, Index: 10}, {Name: "about", Type: "flags.5?string", Flag: 5, Index: 11}, {Name: "photo", Type: "Photo", Flag: -1, Index: 12}, {Name: "participants_count", Type: "int", Flag: -1, Index: 13}, {Name: "participants", Type: "flags.4?Vector<User>", Flag: 4, Index: 14}, {Name: "color", Type: "int", Flag: -1, Index: 15}, {Name: "subscription_pricing", Type: "flags.10?StarsSubscriptionPricing", Flag: 10, Index: 16}, {Name: "subscription_form_id", Type: "flags.12?long", Flag: 12, Index: 17}, {Name: "bot_verification", Type: "flags.13?BotVerification", Flag: 13, Index: 18}}}, func() core.Value { return &ConstructorChatInvite_5C9D3702{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatInviteAlready", Constructor: 0x5a686d7c, Result: "ChatInvite", Function: false, Fields: []core.Field{{Name: "chat", Type: "Chat", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorChatInviteAlready_5A686D7C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatInviteExported", Constructor: 0xa22cbd96, Result: "ExportedChatInvite", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoked", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "permanent", Type: "flags.5?true", Flag: 5, Index: 2}, {Name: "request_needed", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "link", Type: "string", Flag: -1, Index: 4}, {Name: "admin_id", Type: "long", Flag: -1, Index: 5}, {Name: "date", Type: "int", Flag: -1, Index: 6}, {Name: "start_date", Type: "flags.4?int", Flag: 4, Index: 7}, {Name: "expire_date", Type: "flags.1?int", Flag: 1, Index: 8}, {Name: "usage_limit", Type: "flags.2?int", Flag: 2, Index: 9}, {Name: "usage", Type: "flags.3?int", Flag: 3, Index: 10}, {Name: "requested", Type: "flags.7?int", Flag: 7, Index: 11}, {Name: "subscription_expired", Type: "flags.10?int", Flag: 10, Index: 12}, {Name: "title", Type: "flags.8?string", Flag: 8, Index: 13}, {Name: "subscription_pricing", Type: "flags.9?StarsSubscriptionPricing", Flag: 9, Index: 14}}}, func() core.Value { return &ConstructorChatInviteExported_A22CBD96{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatInvitePeek", Constructor: 0x61695cb0, Result: "ChatInvite", Function: false, Fields: []core.Field{{Name: "chat", Type: "Chat", Flag: -1, Index: 0}, {Name: "expires", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorChatInvitePeek_61695CB0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "chatInvitePublicJoinRequests", Constructor: 0xed107ab7, Result: "ExportedChatInvite", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorChatInvitePublicJoinRequests_ED107AB7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeAnimated", Constructor: 0x11b58939, Result: "DocumentAttribute", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorDocumentAttributeAnimated_11B58939{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeAudio", Constructor: 0x9852f9c6, Result: "DocumentAttribute", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "voice", Type: "flags.10?true", Flag: 10, Index: 1}, {Name: "duration", Type: "int", Flag: -1, Index: 2}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "performer", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "waveform", Type: "flags.2?bytes", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorDocumentAttributeAudio_9852F9C6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeCustomEmoji", Constructor: 0xfd149899, Result: "DocumentAttribute", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "free", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "text_color", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "alt", Type: "string", Flag: -1, Index: 3}, {Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorDocumentAttributeCustomEmoji_FD149899{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeFilename", Constructor: 0x15590068, Result: "DocumentAttribute", Function: false, Fields: []core.Field{{Name: "file_name", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorDocumentAttributeFilename_15590068{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeHasStickers", Constructor: 0x9801d2f7, Result: "DocumentAttribute", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorDocumentAttributeHasStickers_9801D2F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeImageSize", Constructor: 0x6c37c15c, Result: "DocumentAttribute", Function: false, Fields: []core.Field{{Name: "w", Type: "int", Flag: -1, Index: 0}, {Name: "h", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorDocumentAttributeImageSize_6C37C15C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeSticker", Constructor: 0x6319d612, Result: "DocumentAttribute", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "mask", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "alt", Type: "string", Flag: -1, Index: 2}, {Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 3}, {Name: "mask_coords", Type: "flags.0?MaskCoords", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorDocumentAttributeSticker_6319D612{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "documentAttributeVideo", Constructor: 0x43c57c48, Result: "DocumentAttribute", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "round_message", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "supports_streaming", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "nosound", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "duration", Type: "double", Flag: -1, Index: 4}, {Name: "w", Type: "int", Flag: -1, Index: 5}, {Name: "h", Type: "int", Flag: -1, Index: 6}, {Name: "preload_prefix_size", Type: "flags.2?int", Flag: 2, Index: 7}, {Name: "video_start_ts", Type: "flags.4?double", Flag: 4, Index: 8}, {Name: "video_codec", Type: "flags.5?string", Flag: 5, Index: 9}}}, func() core.Value { return &ConstructorDocumentAttributeVideo_43C57C48{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageGame", Constructor: 0x4b425864, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 1}}}, func() core.Value { return &ConstructorInputBotInlineMessageGame_4B425864{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageMediaAuto", Constructor: 0x3380c786, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "message", Type: "string", Flag: -1, Index: 2}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 3}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorInputBotInlineMessageMediaAuto_3380C786{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageMediaContact", Constructor: 0xa6edbffd, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "phone_number", Type: "string", Flag: -1, Index: 1}, {Name: "first_name", Type: "string", Flag: -1, Index: 2}, {Name: "last_name", Type: "string", Flag: -1, Index: 3}, {Name: "vcard", Type: "string", Flag: -1, Index: 4}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorInputBotInlineMessageMediaContact_A6EDBFFD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageMediaGeo", Constructor: 0x96929a85, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 1}, {Name: "heading", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "period", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "proximity_notification_radius", Type: "flags.3?int", Flag: 3, Index: 4}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorInputBotInlineMessageMediaGeo_96929A85{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageMediaInvoice", Constructor: 0xd7e78225, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "description", Type: "string", Flag: -1, Index: 2}, {Name: "photo", Type: "flags.0?InputWebDocument", Flag: 0, Index: 3}, {Name: "invoice", Type: "Invoice", Flag: -1, Index: 4}, {Name: "payload", Type: "bytes", Flag: -1, Index: 5}, {Name: "provider", Type: "string", Flag: -1, Index: 6}, {Name: "provider_data", Type: "DataJSON", Flag: -1, Index: 7}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 8}}}, func() core.Value { return &ConstructorInputBotInlineMessageMediaInvoice_D7E78225{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageMediaVenue", Constructor: 0x417bbf11, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "address", Type: "string", Flag: -1, Index: 3}, {Name: "provider", Type: "string", Flag: -1, Index: 4}, {Name: "venue_id", Type: "string", Flag: -1, Index: 5}, {Name: "venue_type", Type: "string", Flag: -1, Index: 6}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 7}}}, func() core.Value { return &ConstructorInputBotInlineMessageMediaVenue_417BBF11{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageMediaWebPage", Constructor: 0xbddcc510, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "force_large_media", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "force_small_media", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "optional", Type: "flags.6?true", Flag: 6, Index: 4}, {Name: "message", Type: "string", Flag: -1, Index: 5}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 6}, {Name: "url", Type: "string", Flag: -1, Index: 7}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 8}}}, func() core.Value { return &ConstructorInputBotInlineMessageMediaWebPage_BDDCC510{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageRichMessage", Constructor: 0xb43df56c, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 1}, {Name: "rich_message", Type: "InputRichMessage", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputBotInlineMessageRichMessage_B43DF56C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageText", Constructor: 0x3dcd7a87, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_webpage", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "invert_media", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "message", Type: "string", Flag: -1, Index: 3}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 4}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorInputBotInlineMessageText_3DCD7A87{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageWidget", Constructor: 0xf597a3f0, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "allow_queries", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "shared_widget", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "invert_media", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "width", Type: "int", Flag: -1, Index: 4}, {Name: "height", Type: "int", Flag: -1, Index: 5}, {Name: "html", Type: "string", Flag: -1, Index: 6}, {Name: "public_data", Type: "flags.2?string", Flag: 2, Index: 7}, {Name: "chat_data", Type: "flags.3?string", Flag: 3, Index: 8}, {Name: "reply_markup", Type: "flags.4?ReplyMarkup", Flag: 4, Index: 9}, {Name: "message", Type: "string", Flag: -1, Index: 10}, {Name: "entities", Type: "flags.5?Vector<MessageEntity>", Flag: 5, Index: 11}}}, func() core.Value { return &ConstructorInputBotInlineMessageWidget_F597A3F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineMessageWidgetId", Constructor: 0xfe8b792b, Result: "InputBotInlineMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invert_media", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "widget_id", Type: "long", Flag: -1, Index: 2}, {Name: "chat_data", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "reply_markup", Type: "flags.1?ReplyMarkup", Flag: 1, Index: 4}, {Name: "message", Type: "string", Flag: -1, Index: 5}, {Name: "entities", Type: "flags.2?Vector<MessageEntity>", Flag: 2, Index: 6}}}, func() core.Value { return &ConstructorInputBotInlineMessageWidgetId_FE8B792B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineResult", Constructor: 0x88bf9319, Result: "InputBotInlineResult", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "string", Flag: -1, Index: 1}, {Name: "type", Type: "string", Flag: -1, Index: 2}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "description", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "url", Type: "flags.3?string", Flag: 3, Index: 5}, {Name: "thumb", Type: "flags.4?InputWebDocument", Flag: 4, Index: 6}, {Name: "content", Type: "flags.5?InputWebDocument", Flag: 5, Index: 7}, {Name: "send_message", Type: "InputBotInlineMessage", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorInputBotInlineResult_88BF9319{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineResultDocument", Constructor: 0xfff8fdc4, Result: "InputBotInlineResult", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "string", Flag: -1, Index: 1}, {Name: "type", Type: "string", Flag: -1, Index: 2}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "description", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "document", Type: "InputDocument", Flag: -1, Index: 5}, {Name: "send_message", Type: "InputBotInlineMessage", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorInputBotInlineResultDocument_FFF8FDC4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineResultGame", Constructor: 0x4fa417f2, Result: "InputBotInlineResult", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "short_name", Type: "string", Flag: -1, Index: 1}, {Name: "send_message", Type: "InputBotInlineMessage", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputBotInlineResultGame_4FA417F2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBotInlineResultPhoto", Constructor: 0xa8d864a7, Result: "InputBotInlineResult", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "type", Type: "string", Flag: -1, Index: 1}, {Name: "photo", Type: "InputPhoto", Flag: -1, Index: 2}, {Name: "send_message", Type: "InputBotInlineMessage", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorInputBotInlineResultPhoto_A8D864A7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChannel", Constructor: 0xf35aec28, Result: "InputChannel", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputChannel_F35AEC28{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChannelEmpty", Constructor: 0xee8c1e86, Result: "InputChannel", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputChannelEmpty_EE8C1E86{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChannelFromMessage", Constructor: 0x5b934f9d, Result: "InputChannel", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "channel_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputChannelFromMessage_5B934F9D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessageEntityMentionName", Constructor: 0x208e68c9, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputMessageEntityMentionName_208E68C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyAbout", Constructor: 0x3823cc40, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyAbout_3823CC40{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyAddedByPhone", Constructor: 0xd1219bdd, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyAddedByPhone_D1219BDD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyBirthday", Constructor: 0xd65a11cc, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyBirthday_D65A11CC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyForwards", Constructor: 0xa4dd4c08, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyForwards_A4DD4C08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyNoPaidMessages", Constructor: 0xbdc597b4, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyNoPaidMessages_BDC597B4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyPhoneNumber", Constructor: 0x0352dafa, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyPhoneNumber_0352DAFA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyProfilePhoto", Constructor: 0x5719bacc, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyProfilePhoto_5719BACC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeySavedMusic", Constructor: 0x4dbe9226, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeySavedMusic_4DBE9226{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyStarGiftsAutoSave", Constructor: 0xe1732341, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyStarGiftsAutoSave_E1732341{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyKeyVoiceMessages", Constructor: 0xaee69d68, Result: "InputPrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyKeyVoiceMessages_AEE69D68{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueAllowAll", Constructor: 0x184b35ce, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueAllowAll_184B35CE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueAllowBots", Constructor: 0x5a4fcce5, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueAllowBots_5A4FCCE5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueAllowChatParticipants", Constructor: 0x840649cf, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{{Name: "chats", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPrivacyValueAllowChatParticipants_840649CF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueAllowCloseFriends", Constructor: 0x2f453e49, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueAllowCloseFriends_2F453E49{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueAllowContacts", Constructor: 0x0d09e07b, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueAllowContacts_0D09E07B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueAllowPremium", Constructor: 0x77cdc9f1, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueAllowPremium_77CDC9F1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueAllowUsers", Constructor: 0x131cc67f, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{{Name: "users", Type: "Vector<InputUser>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPrivacyValueAllowUsers_131CC67F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueDisallowAll", Constructor: 0xd66b66c9, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueDisallowAll_D66B66C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueDisallowBots", Constructor: 0xc4e57915, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueDisallowBots_C4E57915{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueDisallowChatParticipants", Constructor: 0xe94f0f86, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{{Name: "chats", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPrivacyValueDisallowChatParticipants_E94F0F86{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueDisallowContacts", Constructor: 0x0ba52007, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputPrivacyValueDisallowContacts_0BA52007{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPrivacyValueDisallowUsers", Constructor: 0x90110467, Result: "InputPrivacyRule", Function: false, Fields: []core.Field{{Name: "users", Type: "Vector<InputUser>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPrivacyValueDisallowUsers_90110467{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetAnimatedEmoji", Constructor: 0x028703c8, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetAnimatedEmoji_028703C8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetAnimatedEmojiAnimations", Constructor: 0x0cde3739, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetAnimatedEmojiAnimations_0CDE3739{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetDice", Constructor: 0xe67f520e, Result: "InputStickerSet", Function: false, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputStickerSetDice_E67F520E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetEmojiChannelDefaultStatuses", Constructor: 0x49748553, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetEmojiChannelDefaultStatuses_49748553{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetEmojiDefaultStatuses", Constructor: 0x29d0f5ee, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetEmojiDefaultStatuses_29D0F5EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetEmojiDefaultTopicIcons", Constructor: 0x44c1f8e9, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetEmojiDefaultTopicIcons_44C1F8E9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetEmojiGenericAnimations", Constructor: 0x04c4d4ce, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetEmojiGenericAnimations_04C4D4CE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetEmpty", Constructor: 0xffb62b95, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetEmpty_FFB62B95{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetID", Constructor: 0x9de7a269, Result: "InputStickerSet", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "access_hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputStickerSetID_9DE7A269{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetPremiumGifts", Constructor: 0xc88b3b02, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetPremiumGifts_C88B3B02{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetShortName", Constructor: 0x861cc8a0, Result: "InputStickerSet", Function: false, Fields: []core.Field{{Name: "short_name", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputStickerSetShortName_861CC8A0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStickerSetTonGifts", Constructor: 0x1cf671a0, Result: "InputStickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputStickerSetTonGifts_1CF671A0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "keyboardButton", Constructor: 0x2f67a72f, Result: "KeyboardButton", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "style", Type: "flags.10?KeyboardButtonStyle", Flag: 10, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}, {Name: "type", Type: "ButtonType", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorKeyboardButton_2F67A72F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "keyboardButtonRow", Constructor: 0x77608b83, Result: "KeyboardButtonRow", Function: false, Fields: []core.Field{{Name: "buttons", Type: "Vector<KeyboardButton>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorKeyboardButtonRow_77608B83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityBankCard", Constructor: 0x761e6af4, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityBankCard_761E6AF4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityBlockquote", Constructor: 0xf1ccaaac, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "collapsed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "offset", Type: "int", Flag: -1, Index: 2}, {Name: "length", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessageEntityBlockquote_F1CCAAAC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityBold", Constructor: 0xbd610bc9, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityBold_BD610BC9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityBotCommand", Constructor: 0x6cef8ac7, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityBotCommand_6CEF8AC7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityCashtag", Constructor: 0x4c4e743f, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityCashtag_4C4E743F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityCode", Constructor: 0x28a20571, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityCode_28A20571{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityCustomEmoji", Constructor: 0xc8cf05f8, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}, {Name: "document_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageEntityCustomEmoji_C8CF05F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityDiffDelete", Constructor: 0x0652c1c5, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityDiffDelete_0652C1C5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityDiffInsert", Constructor: 0x71777116, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityDiffInsert_71777116{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityDiffReplace", Constructor: 0xc6c1e5a7, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}, {Name: "old_text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageEntityDiffReplace_C6C1E5A7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityEmail", Constructor: 0x64e475c2, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityEmail_64E475C2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityFormattedDate", Constructor: 0x904ac7c7, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "relative", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "short_time", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "long_time", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "short_date", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "long_date", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "day_of_week", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "offset", Type: "int", Flag: -1, Index: 7}, {Name: "length", Type: "int", Flag: -1, Index: 8}, {Name: "date", Type: "int", Flag: -1, Index: 9}}}, func() core.Value { return &ConstructorMessageEntityFormattedDate_904AC7C7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityHashtag", Constructor: 0x6f635b0d, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityHashtag_6F635B0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityItalic", Constructor: 0x826f8b60, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityItalic_826F8B60{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityMention", Constructor: 0xfa04579d, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityMention_FA04579D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityMentionName", Constructor: 0xdc7b1140, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageEntityMentionName_DC7B1140{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityPhone", Constructor: 0x9b69e34b, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityPhone_9B69E34B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityPre", Constructor: 0x73924be0, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}, {Name: "language", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageEntityPre_73924BE0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntitySpoiler", Constructor: 0x32ca960f, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntitySpoiler_32CA960F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityStrike", Constructor: 0xbf0693d4, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityStrike_BF0693D4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityTextUrl", Constructor: 0x76a6d327, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}, {Name: "url", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageEntityTextUrl_76A6D327{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityTonAddress", Constructor: 0xfdabbfcd, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityTonAddress_FDABBFCD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityUnderline", Constructor: 0x9c4e7e8b, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityUnderline_9C4E7E8B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityUnknown", Constructor: 0xbb92ba95, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityUnknown_BB92BA95{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageEntityUrl", Constructor: 0x6ed02538, Result: "MessageEntity", Function: false, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageEntityUrl_6ED02538{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageRange", Constructor: 0x0ae30253, Result: "MessageRange", Function: false, Fields: []core.Field{{Name: "min_id", Type: "int", Flag: -1, Index: 0}, {Name: "max_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageRange_0AE30253{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyAbout", Constructor: 0xa486b761, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyAbout_A486B761{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyAddedByPhone", Constructor: 0x42ffd42b, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyAddedByPhone_42FFD42B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyBirthday", Constructor: 0x2000a518, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyBirthday_2000A518{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyChatInvite", Constructor: 0x500e6dfa, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyChatInvite_500E6DFA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyForwards", Constructor: 0x69ec56a3, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyForwards_69EC56A3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyNoPaidMessages", Constructor: 0x17d348d2, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyNoPaidMessages_17D348D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyPhoneCall", Constructor: 0x3d662b7b, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyPhoneCall_3D662B7B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyPhoneNumber", Constructor: 0xd19ae46d, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyPhoneNumber_D19AE46D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyPhoneP2P", Constructor: 0x39491cc8, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyPhoneP2P_39491CC8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyProfilePhoto", Constructor: 0x96151fed, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyProfilePhoto_96151FED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeySavedMusic", Constructor: 0xff7a571b, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeySavedMusic_FF7A571B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyStarGiftsAutoSave", Constructor: 0x2ca4fdf8, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyStarGiftsAutoSave_2CA4FDF8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyStatusTimestamp", Constructor: 0xbc2eab30, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyStatusTimestamp_BC2EAB30{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyKeyVoiceMessages", Constructor: 0x0697f414, Result: "PrivacyKey", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyKeyVoiceMessages_0697F414{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueAllowAll", Constructor: 0x65427b82, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueAllowAll_65427B82{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueAllowBots", Constructor: 0x21461b5d, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueAllowBots_21461B5D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueAllowChatParticipants", Constructor: 0x6b134e8e, Result: "PrivacyRule", Function: false, Fields: []core.Field{{Name: "chats", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPrivacyValueAllowChatParticipants_6B134E8E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueAllowCloseFriends", Constructor: 0xf7e8d89b, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueAllowCloseFriends_F7E8D89B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueAllowContacts", Constructor: 0xfffe1bac, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueAllowContacts_FFFE1BAC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueAllowPremium", Constructor: 0xece9814b, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueAllowPremium_ECE9814B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueAllowUsers", Constructor: 0xb8905fb2, Result: "PrivacyRule", Function: false, Fields: []core.Field{{Name: "users", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPrivacyValueAllowUsers_B8905FB2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueDisallowAll", Constructor: 0x8b73e763, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueDisallowAll_8B73E763{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueDisallowBots", Constructor: 0xf6a5f82f, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueDisallowBots_F6A5F82F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueDisallowChatParticipants", Constructor: 0x41c87565, Result: "PrivacyRule", Function: false, Fields: []core.Field{{Name: "chats", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPrivacyValueDisallowChatParticipants_41C87565{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueDisallowContacts", Constructor: 0xf888fa1a, Result: "PrivacyRule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPrivacyValueDisallowContacts_F888FA1A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "privacyValueDisallowUsers", Constructor: 0xe4621141, Result: "PrivacyRule", Function: false, Fields: []core.Field{{Name: "users", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPrivacyValueDisallowUsers_E4621141{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "receivedNotifyMessage", Constructor: 0xa384b779, Result: "ReceivedNotifyMessage", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "flags", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorReceivedNotifyMessage_A384B779{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "replyInlineMarkup", Constructor: 0xb2b15770, Result: "ReplyMarkup", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force_reply", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "rows", Type: "Vector<KeyboardInlineButtonRow>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorReplyInlineMarkup_B2B15770{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "replyKeyboardForceReply", Constructor: 0x86b40b08, Result: "ReplyMarkup", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "single_use", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "selective", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "placeholder", Type: "flags.3?string", Flag: 3, Index: 3}}}, func() core.Value { return &ConstructorReplyKeyboardForceReply_86B40B08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "replyKeyboardHide", Constructor: 0xa03e5b85, Result: "ReplyMarkup", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "selective", Type: "flags.2?true", Flag: 2, Index: 1}}}, func() core.Value { return &ConstructorReplyKeyboardHide_A03E5B85{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "replyKeyboardMarkup", Constructor: 0x85dd99d1, Result: "ReplyMarkup", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "resize", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "single_use", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "selective", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "persistent", Type: "flags.4?true", Flag: 4, Index: 4}, {Name: "force_reply", Type: "flags.5?true", Flag: 5, Index: 5}, {Name: "rows", Type: "Vector<KeyboardButtonRow>", Flag: -1, Index: 6}, {Name: "placeholder", Type: "flags.3?string", Flag: 3, Index: 7}}}, func() core.Value { return &ConstructorReplyKeyboardMarkup_85DD99D1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickerPack", Constructor: 0x12b299d4, Result: "StickerPack", Function: false, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}, {Name: "documents", Type: "Vector<long>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStickerPack_12B299D4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickerSet", Constructor: 0x2dd14edc, Result: "StickerSet", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "archived", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "official", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "masks", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "emojis", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "text_color", Type: "flags.9?true", Flag: 9, Index: 5}, {Name: "channel_emoji_status", Type: "flags.10?true", Flag: 10, Index: 6}, {Name: "creator", Type: "flags.11?true", Flag: 11, Index: 7}, {Name: "installed_date", Type: "flags.0?int", Flag: 0, Index: 8}, {Name: "id", Type: "long", Flag: -1, Index: 9}, {Name: "access_hash", Type: "long", Flag: -1, Index: 10}, {Name: "title", Type: "string", Flag: -1, Index: 11}, {Name: "short_name", Type: "string", Flag: -1, Index: 12}, {Name: "thumbs", Type: "flags.4?Vector<PhotoSize>", Flag: 4, Index: 13}, {Name: "thumb_dc_id", Type: "flags.4?int", Flag: 4, Index: 14}, {Name: "thumb_version", Type: "flags.4?int", Flag: 4, Index: 15}, {Name: "thumb_document_id", Type: "flags.8?long", Flag: 8, Index: 16}, {Name: "count", Type: "int", Flag: -1, Index: 17}, {Name: "hash", Type: "int", Flag: -1, Index: 18}}}, func() core.Value { return &ConstructorStickerSet_2DD14EDC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "webPage", Constructor: 0xe89c45b2, Result: "WebPage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_large_media", Type: "flags.13?true", Flag: 13, Index: 1}, {Name: "video_cover_photo", Type: "flags.14?true", Flag: 14, Index: 2}, {Name: "id", Type: "long", Flag: -1, Index: 3}, {Name: "url", Type: "string", Flag: -1, Index: 4}, {Name: "display_url", Type: "string", Flag: -1, Index: 5}, {Name: "hash", Type: "int", Flag: -1, Index: 6}, {Name: "type", Type: "flags.0?string", Flag: 0, Index: 7}, {Name: "site_name", Type: "flags.1?string", Flag: 1, Index: 8}, {Name: "title", Type: "flags.2?string", Flag: 2, Index: 9}, {Name: "description", Type: "flags.3?string", Flag: 3, Index: 10}, {Name: "photo", Type: "flags.4?Photo", Flag: 4, Index: 11}, {Name: "embed_url", Type: "flags.5?string", Flag: 5, Index: 12}, {Name: "embed_type", Type: "flags.5?string", Flag: 5, Index: 13}, {Name: "embed_width", Type: "flags.6?int", Flag: 6, Index: 14}, {Name: "embed_height", Type: "flags.6?int", Flag: 6, Index: 15}, {Name: "duration", Type: "flags.7?int", Flag: 7, Index: 16}, {Name: "author", Type: "flags.8?string", Flag: 8, Index: 17}, {Name: "document", Type: "flags.9?Document", Flag: 9, Index: 18}, {Name: "cached_page", Type: "flags.10?Page", Flag: 10, Index: 19}, {Name: "attributes", Type: "flags.12?Vector<WebPageAttribute>", Flag: 12, Index: 20}}}, func() core.Value { return &ConstructorWebPage_E89C45B2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "webPageEmpty", Constructor: 0x211a1788, Result: "WebPage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "long", Flag: -1, Index: 1}, {Name: "url", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorWebPageEmpty_211A1788{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "webPageNotModified", Constructor: 0x7311ca11, Result: "WebPage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "cached_page_views", Type: "flags.0?int", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorWebPageNotModified_7311CA11{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "webPagePending", Constructor: 0xb0d13e47, Result: "WebPage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "long", Flag: -1, Index: 1}, {Name: "url", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorWebPagePending_B0D13E47{} }); err != nil {
		return err
	}
	return nil
}
