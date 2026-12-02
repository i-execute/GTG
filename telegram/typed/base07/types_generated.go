package base07

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedAvailableEffect interface {
	core.Value
	isBoxedAvailableEffect()
}
type BoxedBirthday interface {
	core.Value
	isBoxedBirthday()
}
type BoxedBoost interface {
	core.Value
	isBoxedBoost()
}
type BoxedBotAppSettings interface {
	core.Value
	isBoxedBotAppSettings()
}
type BoxedBotBusinessConnection interface {
	core.Value
	isBoxedBotBusinessConnection()
}
type BoxedBotPreviewMedia interface {
	core.Value
	isBoxedBotPreviewMedia()
}
type BoxedBotVerification interface {
	core.Value
	isBoxedBotVerification()
}
type BoxedBotVerifierSettings interface {
	core.Value
	isBoxedBotVerifierSettings()
}
type BoxedBusinessAwayMessage interface {
	core.Value
	isBoxedBusinessAwayMessage()
}
type BoxedBusinessAwayMessageSchedule interface {
	core.Value
	isBoxedBusinessAwayMessageSchedule()
}
type BoxedBusinessBotRecipients interface {
	core.Value
	isBoxedBusinessBotRecipients()
}
type BoxedBusinessBotRights interface {
	core.Value
	isBoxedBusinessBotRights()
}
type BoxedBusinessChatLink interface {
	core.Value
	isBoxedBusinessChatLink()
}
type BoxedBusinessGreetingMessage interface {
	core.Value
	isBoxedBusinessGreetingMessage()
}
type BoxedBusinessIntro interface {
	core.Value
	isBoxedBusinessIntro()
}
type BoxedBusinessLocation interface {
	core.Value
	isBoxedBusinessLocation()
}
type BoxedBusinessRecipients interface {
	core.Value
	isBoxedBusinessRecipients()
}
type BoxedBusinessWeeklyOpen interface {
	core.Value
	isBoxedBusinessWeeklyOpen()
}
type BoxedBusinessWorkHours interface {
	core.Value
	isBoxedBusinessWorkHours()
}
type BoxedConnectedBot interface {
	core.Value
	isBoxedConnectedBot()
}
type BoxedConnectedBotStarRef interface {
	core.Value
	isBoxedConnectedBotStarRef()
}
type BoxedContactBirthday interface {
	core.Value
	isBoxedContactBirthday()
}
type BoxedDisallowedGiftsSettings interface {
	core.Value
	isBoxedDisallowedGiftsSettings()
}
type BoxedExportedStoryLink interface {
	core.Value
	isBoxedExportedStoryLink()
}
type BoxedFactCheck interface {
	core.Value
	isBoxedFactCheck()
}
type BoxedFoundStory interface {
	core.Value
	isBoxedFoundStory()
}
type BoxedGeoPointAddress interface {
	core.Value
	isBoxedGeoPointAddress()
}
type BoxedGroupCallDonor interface {
	core.Value
	isBoxedGroupCallDonor()
}
type BoxedGroupCallMessage interface {
	core.Value
	isBoxedGroupCallMessage()
}
type BoxedInputBusinessAwayMessage interface {
	core.Value
	isBoxedInputBusinessAwayMessage()
}
type BoxedInputBusinessBotRecipients interface {
	core.Value
	isBoxedInputBusinessBotRecipients()
}
type BoxedInputBusinessChatLink interface {
	core.Value
	isBoxedInputBusinessChatLink()
}
type BoxedInputBusinessGreetingMessage interface {
	core.Value
	isBoxedInputBusinessGreetingMessage()
}
type BoxedInputBusinessIntro interface {
	core.Value
	isBoxedInputBusinessIntro()
}
type BoxedInputBusinessRecipients interface {
	core.Value
	isBoxedInputBusinessRecipients()
}
type BoxedInputChatTheme interface {
	core.Value
	isBoxedInputChatTheme()
}
type BoxedInputCollectible interface {
	core.Value
	isBoxedInputCollectible()
}
type BoxedInputQuickReplyShortcut interface {
	core.Value
	isBoxedInputQuickReplyShortcut()
}
type BoxedInputReplyTo interface {
	core.Value
	isBoxedInputReplyTo()
}
type BoxedInputSavedStarGift interface {
	core.Value
	isBoxedInputSavedStarGift()
}
type BoxedInputStarsTransaction interface {
	core.Value
	isBoxedInputStarsTransaction()
}
type BoxedMediaArea interface {
	core.Value
	isBoxedMediaArea()
}
type BoxedMediaAreaCoordinates interface {
	core.Value
	isBoxedMediaAreaCoordinates()
}
type BoxedMessageReactor interface {
	core.Value
	isBoxedMessageReactor()
}
type BoxedMessageReportOption interface {
	core.Value
	isBoxedMessageReportOption()
}
type BoxedMissingInvitee interface {
	core.Value
	isBoxedMissingInvitee()
}
type BoxedMyBoost interface {
	core.Value
	isBoxedMyBoost()
}
type BoxedOutboxReadDate interface {
	core.Value
	isBoxedOutboxReadDate()
}
type BoxedPaidReactionPrivacy interface {
	core.Value
	isBoxedPaidReactionPrivacy()
}
type BoxedPeerColor interface {
	core.Value
	isBoxedPeerColor()
}
type BoxedPeerStories interface {
	core.Value
	isBoxedPeerStories()
}
type BoxedPendingSuggestion interface {
	core.Value
	isBoxedPendingSuggestion()
}
type BoxedPostInteractionCounters interface {
	core.Value
	isBoxedPostInteractionCounters()
}
type BoxedPremiumGiftCodeOption interface {
	core.Value
	isBoxedPremiumGiftCodeOption()
}
type BoxedPrepaidGiveaway interface {
	core.Value
	isBoxedPrepaidGiveaway()
}
type BoxedProfileTab interface {
	core.Value
	isBoxedProfileTab()
}
type BoxedPublicForward interface {
	core.Value
	isBoxedPublicForward()
}
type BoxedQuickReply interface {
	core.Value
	isBoxedQuickReply()
}
type BoxedReactionNotificationsFrom interface {
	core.Value
	isBoxedReactionNotificationsFrom()
}
type BoxedReactionsNotifySettings interface {
	core.Value
	isBoxedReactionsNotifySettings()
}
type BoxedReportResult interface {
	core.Value
	isBoxedReportResult()
}
type BoxedRequestedPeer interface {
	core.Value
	isBoxedRequestedPeer()
}
type BoxedRequirementToContact interface {
	core.Value
	isBoxedRequirementToContact()
}
type BoxedSavedDialog interface {
	core.Value
	isBoxedSavedDialog()
}
type BoxedSavedReactionTag interface {
	core.Value
	isBoxedSavedReactionTag()
}
type BoxedSavedStarGift interface {
	core.Value
	isBoxedSavedStarGift()
}
type BoxedSearchPostsFlood interface {
	core.Value
	isBoxedSearchPostsFlood()
}
type BoxedSmsJob interface {
	core.Value
	isBoxedSmsJob()
}
type BoxedSponsoredMessageReportOption interface {
	core.Value
	isBoxedSponsoredMessageReportOption()
}
type BoxedSponsoredPeer interface {
	core.Value
	isBoxedSponsoredPeer()
}
type BoxedStarGift interface {
	core.Value
	isBoxedStarGift()
}
type BoxedStarGiftAttribute interface {
	core.Value
	isBoxedStarGiftAttribute()
}
type BoxedStarGiftAttributeCounter interface {
	core.Value
	isBoxedStarGiftAttributeCounter()
}
type BoxedStarGiftAttributeId interface {
	core.Value
	isBoxedStarGiftAttributeId()
}
type BoxedStarGiftCollection interface {
	core.Value
	isBoxedStarGiftCollection()
}
type BoxedStarGiftUpgradePrice interface {
	core.Value
	isBoxedStarGiftUpgradePrice()
}
type BoxedStarRefProgram interface {
	core.Value
	isBoxedStarRefProgram()
}
type BoxedStarsAmount interface {
	core.Value
	isBoxedStarsAmount()
}
type BoxedStarsGiftOption interface {
	core.Value
	isBoxedStarsGiftOption()
}
type BoxedStarsGiveawayOption interface {
	core.Value
	isBoxedStarsGiveawayOption()
}
type BoxedStarsGiveawayWinnersOption interface {
	core.Value
	isBoxedStarsGiveawayWinnersOption()
}
type BoxedStarsRating interface {
	core.Value
	isBoxedStarsRating()
}
type BoxedStarsRevenueStatus interface {
	core.Value
	isBoxedStarsRevenueStatus()
}
type BoxedStarsSubscription interface {
	core.Value
	isBoxedStarsSubscription()
}
type BoxedStarsSubscriptionPricing interface {
	core.Value
	isBoxedStarsSubscriptionPricing()
}
type BoxedStarsTopupOption interface {
	core.Value
	isBoxedStarsTopupOption()
}
type BoxedStarsTransaction interface {
	core.Value
	isBoxedStarsTransaction()
}
type BoxedStarsTransactionPeer interface {
	core.Value
	isBoxedStarsTransactionPeer()
}
type BoxedStoriesStealthMode interface {
	core.Value
	isBoxedStoriesStealthMode()
}
type BoxedStoryAlbum interface {
	core.Value
	isBoxedStoryAlbum()
}
type BoxedStoryFwdHeader interface {
	core.Value
	isBoxedStoryFwdHeader()
}
type BoxedStoryItem interface {
	core.Value
	isBoxedStoryItem()
}
type BoxedStoryReaction interface {
	core.Value
	isBoxedStoryReaction()
}
type BoxedStoryView interface {
	core.Value
	isBoxedStoryView()
}
type BoxedSuggestedPost interface {
	core.Value
	isBoxedSuggestedPost()
}
type BoxedTimezone interface {
	core.Value
	isBoxedTimezone()
}
type BoxedTodoCompletion interface {
	core.Value
	isBoxedTodoCompletion()
}
type BoxedTodoItem interface {
	core.Value
	isBoxedTodoItem()
}
type BoxedTodoList interface {
	core.Value
	isBoxedTodoList()
}

type ConstructorAvailableEffect_93C3E27E struct {
	FFlags1             uint32
	FPremiumRequired2   bool
	FId3                int64
	FEmoticon4          core.String
	FStaticIconId5      *int64
	FEffectStickerId6   int64
	FEffectAnimationId7 *int64
}

func (*ConstructorAvailableEffect_93C3E27E) TLID() uint32            { return 0x93c3e27e }
func (*ConstructorAvailableEffect_93C3E27E) TLName() string          { return "availableEffect" }
func (*ConstructorAvailableEffect_93C3E27E) isBoxedAvailableEffect() {}
func NewConstructorAvailableEffect_93C3E27E() *ConstructorAvailableEffect_93C3E27E {
	return &ConstructorAvailableEffect_93C3E27E{}
}

type ConstructorBirthday_6C8E1E06 struct {
	FFlags1 uint32
	FDay2   int32
	FMonth3 int32
	FYear4  *int32
}

func (*ConstructorBirthday_6C8E1E06) TLID() uint32     { return 0x6c8e1e06 }
func (*ConstructorBirthday_6C8E1E06) TLName() string   { return "birthday" }
func (*ConstructorBirthday_6C8E1E06) isBoxedBirthday() {}
func NewConstructorBirthday_6C8E1E06() *ConstructorBirthday_6C8E1E06 {
	return &ConstructorBirthday_6C8E1E06{}
}

type ConstructorBoost_4B3E14D6 struct {
	FFlags1         uint32
	FGift2          bool
	FGiveaway3      bool
	FUnclaimed4     bool
	FId5            core.String
	FUserId6        *int64
	FGiveawayMsgId7 *int32
	FDate8          int32
	FExpires9       int32
	FUsedGiftSlug10 *core.String
	FMultiplier11   *int32
	FStars12        *int64
}

func (*ConstructorBoost_4B3E14D6) TLID() uint32                { return 0x4b3e14d6 }
func (*ConstructorBoost_4B3E14D6) TLName() string              { return "boost" }
func (*ConstructorBoost_4B3E14D6) isBoxedBoost()               {}
func NewConstructorBoost_4B3E14D6() *ConstructorBoost_4B3E14D6 { return &ConstructorBoost_4B3E14D6{} }

type ConstructorBotAppSettings_C99B1950 struct {
	FFlags1               uint32
	FPlaceholderPath2     *core.Bytes
	FBackgroundColor3     *int32
	FBackgroundDarkColor4 *int32
	FHeaderColor5         *int32
	FHeaderDarkColor6     *int32
}

func (*ConstructorBotAppSettings_C99B1950) TLID() uint32           { return 0xc99b1950 }
func (*ConstructorBotAppSettings_C99B1950) TLName() string         { return "botAppSettings" }
func (*ConstructorBotAppSettings_C99B1950) isBoxedBotAppSettings() {}
func NewConstructorBotAppSettings_C99B1950() *ConstructorBotAppSettings_C99B1950 {
	return &ConstructorBotAppSettings_C99B1950{}
}

type ConstructorBotBusinessConnection_8F34B2F5 struct {
	FFlags1        uint32
	FDisabled2     bool
	FConnectionId3 core.String
	FUserId4       int64
	FDcId5         int32
	FDate6         int32
	FRights7       core.Value
}

func (*ConstructorBotBusinessConnection_8F34B2F5) TLID() uint32                  { return 0x8f34b2f5 }
func (*ConstructorBotBusinessConnection_8F34B2F5) TLName() string                { return "botBusinessConnection" }
func (*ConstructorBotBusinessConnection_8F34B2F5) isBoxedBotBusinessConnection() {}
func NewConstructorBotBusinessConnection_8F34B2F5() *ConstructorBotBusinessConnection_8F34B2F5 {
	return &ConstructorBotBusinessConnection_8F34B2F5{}
}

type ConstructorBotPreviewMedia_23E91BA3 struct {
	FDate1  int32
	FMedia2 core.Value
}

func (*ConstructorBotPreviewMedia_23E91BA3) TLID() uint32            { return 0x23e91ba3 }
func (*ConstructorBotPreviewMedia_23E91BA3) TLName() string          { return "botPreviewMedia" }
func (*ConstructorBotPreviewMedia_23E91BA3) isBoxedBotPreviewMedia() {}
func NewConstructorBotPreviewMedia_23E91BA3() *ConstructorBotPreviewMedia_23E91BA3 {
	return &ConstructorBotPreviewMedia_23E91BA3{}
}

type ConstructorBotVerification_F72E0ED9 struct {
	FBotId1       int64
	FIcon2        int64
	FDescription3 core.Value
}

func (*ConstructorBotVerification_F72E0ED9) TLID() uint32            { return 0xf72e0ed9 }
func (*ConstructorBotVerification_F72E0ED9) TLName() string          { return "botVerification" }
func (*ConstructorBotVerification_F72E0ED9) isBoxedBotVerification() {}
func NewConstructorBotVerification_F72E0ED9() *ConstructorBotVerification_F72E0ED9 {
	return &ConstructorBotVerification_F72E0ED9{}
}

type ConstructorBotVerifierSettings_A12AEFFF struct {
	FFlags1                      uint32
	FCanModifyCustomDescription2 bool
	FIcon3                       int64
	FCompany4                    core.String
	FCustomDescription5          core.Value
}

func (*ConstructorBotVerifierSettings_A12AEFFF) TLID() uint32                { return 0xa12aefff }
func (*ConstructorBotVerifierSettings_A12AEFFF) TLName() string              { return "botVerifierSettings" }
func (*ConstructorBotVerifierSettings_A12AEFFF) isBoxedBotVerifierSettings() {}
func NewConstructorBotVerifierSettings_A12AEFFF() *ConstructorBotVerifierSettings_A12AEFFF {
	return &ConstructorBotVerifierSettings_A12AEFFF{}
}

type ConstructorBusinessAwayMessage_EF156A5C struct {
	FFlags1       uint32
	FOfflineOnly2 bool
	FShortcutId3  int32
	FSchedule4    core.Value
	FRecipients5  core.Value
}

func (*ConstructorBusinessAwayMessage_EF156A5C) TLID() uint32                { return 0xef156a5c }
func (*ConstructorBusinessAwayMessage_EF156A5C) TLName() string              { return "businessAwayMessage" }
func (*ConstructorBusinessAwayMessage_EF156A5C) isBoxedBusinessAwayMessage() {}
func NewConstructorBusinessAwayMessage_EF156A5C() *ConstructorBusinessAwayMessage_EF156A5C {
	return &ConstructorBusinessAwayMessage_EF156A5C{}
}

type ConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9 struct {
}

func (*ConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9) TLID() uint32 { return 0xc9b9e2b9 }
func (*ConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9) TLName() string {
	return "businessAwayMessageScheduleAlways"
}
func (*ConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9) isBoxedBusinessAwayMessageSchedule() {}
func NewConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9() *ConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9 {
	return &ConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9{}
}

type ConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC struct {
	FStartDate1 int32
	FEndDate2   int32
}

func (*ConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC) TLID() uint32 { return 0xcc4d9ecc }
func (*ConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC) TLName() string {
	return "businessAwayMessageScheduleCustom"
}
func (*ConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC) isBoxedBusinessAwayMessageSchedule() {}
func NewConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC() *ConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC {
	return &ConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC{}
}

type ConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501 struct {
}

func (*ConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501) TLID() uint32 {
	return 0xc3f2f501
}
func (*ConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501) TLName() string {
	return "businessAwayMessageScheduleOutsideWorkHours"
}
func (*ConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501) isBoxedBusinessAwayMessageSchedule() {
}
func NewConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501() *ConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501 {
	return &ConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501{}
}

type ConstructorBusinessBotRecipients_B88CF373 struct {
	FFlags1           uint32
	FExistingChats2   bool
	FNewChats3        bool
	FContacts4        bool
	FNonContacts5     bool
	FExcludeSelected6 bool
	FUsers7           *[]int64
	FExcludeUsers8    *[]int64
}

func (*ConstructorBusinessBotRecipients_B88CF373) TLID() uint32                  { return 0xb88cf373 }
func (*ConstructorBusinessBotRecipients_B88CF373) TLName() string                { return "businessBotRecipients" }
func (*ConstructorBusinessBotRecipients_B88CF373) isBoxedBusinessBotRecipients() {}
func NewConstructorBusinessBotRecipients_B88CF373() *ConstructorBusinessBotRecipients_B88CF373 {
	return &ConstructorBusinessBotRecipients_B88CF373{}
}

type ConstructorBusinessBotRights_A0624CF7 struct {
	FFlags1                    uint32
	FReply2                    bool
	FReadMessages3             bool
	FDeleteSentMessages4       bool
	FDeleteReceivedMessages5   bool
	FEditName6                 bool
	FEditBio7                  bool
	FEditProfilePhoto8         bool
	FEditUsername9             bool
	FViewGifts10               bool
	FSellGifts11               bool
	FChangeGiftSettings12      bool
	FTransferAndUpgradeGifts13 bool
	FTransferStars14           bool
	FManageStories15           bool
}

func (*ConstructorBusinessBotRights_A0624CF7) TLID() uint32              { return 0xa0624cf7 }
func (*ConstructorBusinessBotRights_A0624CF7) TLName() string            { return "businessBotRights" }
func (*ConstructorBusinessBotRights_A0624CF7) isBoxedBusinessBotRights() {}
func NewConstructorBusinessBotRights_A0624CF7() *ConstructorBusinessBotRights_A0624CF7 {
	return &ConstructorBusinessBotRights_A0624CF7{}
}

type ConstructorBusinessChatLink_B4AE666F struct {
	FFlags1    uint32
	FLink2     core.String
	FMessage3  core.String
	FEntities4 *[]core.Value
	FTitle5    *core.String
	FViews6    int32
}

func (*ConstructorBusinessChatLink_B4AE666F) TLID() uint32             { return 0xb4ae666f }
func (*ConstructorBusinessChatLink_B4AE666F) TLName() string           { return "businessChatLink" }
func (*ConstructorBusinessChatLink_B4AE666F) isBoxedBusinessChatLink() {}
func NewConstructorBusinessChatLink_B4AE666F() *ConstructorBusinessChatLink_B4AE666F {
	return &ConstructorBusinessChatLink_B4AE666F{}
}

type ConstructorBusinessGreetingMessage_E519ABAB struct {
	FShortcutId1     int32
	FRecipients2     core.Value
	FNoActivityDays3 int32
}

func (*ConstructorBusinessGreetingMessage_E519ABAB) TLID() uint32                    { return 0xe519abab }
func (*ConstructorBusinessGreetingMessage_E519ABAB) TLName() string                  { return "businessGreetingMessage" }
func (*ConstructorBusinessGreetingMessage_E519ABAB) isBoxedBusinessGreetingMessage() {}
func NewConstructorBusinessGreetingMessage_E519ABAB() *ConstructorBusinessGreetingMessage_E519ABAB {
	return &ConstructorBusinessGreetingMessage_E519ABAB{}
}

type ConstructorBusinessIntro_5A0A066D struct {
	FFlags1       uint32
	FTitle2       core.String
	FDescription3 core.String
	FSticker4     core.Value
}

func (*ConstructorBusinessIntro_5A0A066D) TLID() uint32          { return 0x5a0a066d }
func (*ConstructorBusinessIntro_5A0A066D) TLName() string        { return "businessIntro" }
func (*ConstructorBusinessIntro_5A0A066D) isBoxedBusinessIntro() {}
func NewConstructorBusinessIntro_5A0A066D() *ConstructorBusinessIntro_5A0A066D {
	return &ConstructorBusinessIntro_5A0A066D{}
}

type ConstructorBusinessLocation_AC5C1AF7 struct {
	FFlags1    uint32
	FGeoPoint2 core.Value
	FAddress3  core.String
}

func (*ConstructorBusinessLocation_AC5C1AF7) TLID() uint32             { return 0xac5c1af7 }
func (*ConstructorBusinessLocation_AC5C1AF7) TLName() string           { return "businessLocation" }
func (*ConstructorBusinessLocation_AC5C1AF7) isBoxedBusinessLocation() {}
func NewConstructorBusinessLocation_AC5C1AF7() *ConstructorBusinessLocation_AC5C1AF7 {
	return &ConstructorBusinessLocation_AC5C1AF7{}
}

type ConstructorBusinessRecipients_21108FF7 struct {
	FFlags1           uint32
	FExistingChats2   bool
	FNewChats3        bool
	FContacts4        bool
	FNonContacts5     bool
	FExcludeSelected6 bool
	FUsers7           *[]int64
}

func (*ConstructorBusinessRecipients_21108FF7) TLID() uint32               { return 0x21108ff7 }
func (*ConstructorBusinessRecipients_21108FF7) TLName() string             { return "businessRecipients" }
func (*ConstructorBusinessRecipients_21108FF7) isBoxedBusinessRecipients() {}
func NewConstructorBusinessRecipients_21108FF7() *ConstructorBusinessRecipients_21108FF7 {
	return &ConstructorBusinessRecipients_21108FF7{}
}

type ConstructorBusinessWeeklyOpen_120B1AB9 struct {
	FStartMinute1 int32
	FEndMinute2   int32
}

func (*ConstructorBusinessWeeklyOpen_120B1AB9) TLID() uint32               { return 0x120b1ab9 }
func (*ConstructorBusinessWeeklyOpen_120B1AB9) TLName() string             { return "businessWeeklyOpen" }
func (*ConstructorBusinessWeeklyOpen_120B1AB9) isBoxedBusinessWeeklyOpen() {}
func NewConstructorBusinessWeeklyOpen_120B1AB9() *ConstructorBusinessWeeklyOpen_120B1AB9 {
	return &ConstructorBusinessWeeklyOpen_120B1AB9{}
}

type ConstructorBusinessWorkHours_8C92B098 struct {
	FFlags1      uint32
	FOpenNow2    bool
	FTimezoneId3 core.String
	FWeeklyOpen4 []core.Value
}

func (*ConstructorBusinessWorkHours_8C92B098) TLID() uint32              { return 0x8c92b098 }
func (*ConstructorBusinessWorkHours_8C92B098) TLName() string            { return "businessWorkHours" }
func (*ConstructorBusinessWorkHours_8C92B098) isBoxedBusinessWorkHours() {}
func NewConstructorBusinessWorkHours_8C92B098() *ConstructorBusinessWorkHours_8C92B098 {
	return &ConstructorBusinessWorkHours_8C92B098{}
}

type ConstructorConnectedBot_033ED001 struct {
	FFlags1      uint32
	FBotId2      int64
	FRecipients3 core.Value
	FRights4     core.Value
	FDevice5     *core.String
	FDate6       *int32
	FLocation7   *core.String
}

func (*ConstructorConnectedBot_033ED001) TLID() uint32         { return 0x033ed001 }
func (*ConstructorConnectedBot_033ED001) TLName() string       { return "connectedBot" }
func (*ConstructorConnectedBot_033ED001) isBoxedConnectedBot() {}
func NewConstructorConnectedBot_033ED001() *ConstructorConnectedBot_033ED001 {
	return &ConstructorConnectedBot_033ED001{}
}

type ConstructorConnectedBotStarRef_19A13F71 struct {
	FFlags1              uint32
	FRevoked2            bool
	FUrl3                core.String
	FDate4               int32
	FBotId5              int64
	FCommissionPermille6 int32
	FDurationMonths7     *int32
	FParticipants8       int64
	FRevenue9            int64
}

func (*ConstructorConnectedBotStarRef_19A13F71) TLID() uint32                { return 0x19a13f71 }
func (*ConstructorConnectedBotStarRef_19A13F71) TLName() string              { return "connectedBotStarRef" }
func (*ConstructorConnectedBotStarRef_19A13F71) isBoxedConnectedBotStarRef() {}
func NewConstructorConnectedBotStarRef_19A13F71() *ConstructorConnectedBotStarRef_19A13F71 {
	return &ConstructorConnectedBotStarRef_19A13F71{}
}

type ConstructorContactBirthday_1D998733 struct {
	FContactId1 int64
	FBirthday2  core.Value
}

func (*ConstructorContactBirthday_1D998733) TLID() uint32            { return 0x1d998733 }
func (*ConstructorContactBirthday_1D998733) TLName() string          { return "contactBirthday" }
func (*ConstructorContactBirthday_1D998733) isBoxedContactBirthday() {}
func NewConstructorContactBirthday_1D998733() *ConstructorContactBirthday_1D998733 {
	return &ConstructorContactBirthday_1D998733{}
}

type ConstructorDisallowedGiftsSettings_71F276C4 struct {
	FFlags1                         uint32
	FDisallowUnlimitedStargifts2    bool
	FDisallowLimitedStargifts3      bool
	FDisallowUniqueStargifts4       bool
	FDisallowPremiumGifts5          bool
	FDisallowStargiftsFromChannels6 bool
}

func (*ConstructorDisallowedGiftsSettings_71F276C4) TLID() uint32                    { return 0x71f276c4 }
func (*ConstructorDisallowedGiftsSettings_71F276C4) TLName() string                  { return "disallowedGiftsSettings" }
func (*ConstructorDisallowedGiftsSettings_71F276C4) isBoxedDisallowedGiftsSettings() {}
func NewConstructorDisallowedGiftsSettings_71F276C4() *ConstructorDisallowedGiftsSettings_71F276C4 {
	return &ConstructorDisallowedGiftsSettings_71F276C4{}
}

type ConstructorExportedStoryLink_3FC9053B struct {
	FLink1 core.String
}

func (*ConstructorExportedStoryLink_3FC9053B) TLID() uint32              { return 0x3fc9053b }
func (*ConstructorExportedStoryLink_3FC9053B) TLName() string            { return "exportedStoryLink" }
func (*ConstructorExportedStoryLink_3FC9053B) isBoxedExportedStoryLink() {}
func NewConstructorExportedStoryLink_3FC9053B() *ConstructorExportedStoryLink_3FC9053B {
	return &ConstructorExportedStoryLink_3FC9053B{}
}

type ConstructorFactCheck_B89BFCCF struct {
	FFlags1     uint32
	FNeedCheck2 bool
	FCountry3   *core.String
	FText4      core.Value
	FHash5      int64
}

func (*ConstructorFactCheck_B89BFCCF) TLID() uint32      { return 0xb89bfccf }
func (*ConstructorFactCheck_B89BFCCF) TLName() string    { return "factCheck" }
func (*ConstructorFactCheck_B89BFCCF) isBoxedFactCheck() {}
func NewConstructorFactCheck_B89BFCCF() *ConstructorFactCheck_B89BFCCF {
	return &ConstructorFactCheck_B89BFCCF{}
}

type ConstructorFoundStory_E87ACBC0 struct {
	FPeer1  core.Value
	FStory2 core.Value
}

func (*ConstructorFoundStory_E87ACBC0) TLID() uint32       { return 0xe87acbc0 }
func (*ConstructorFoundStory_E87ACBC0) TLName() string     { return "foundStory" }
func (*ConstructorFoundStory_E87ACBC0) isBoxedFoundStory() {}
func NewConstructorFoundStory_E87ACBC0() *ConstructorFoundStory_E87ACBC0 {
	return &ConstructorFoundStory_E87ACBC0{}
}

type ConstructorGeoPointAddress_DE4C5D93 struct {
	FFlags1       uint32
	FCountryIso22 core.String
	FState3       *core.String
	FCity4        *core.String
	FStreet5      *core.String
}

func (*ConstructorGeoPointAddress_DE4C5D93) TLID() uint32            { return 0xde4c5d93 }
func (*ConstructorGeoPointAddress_DE4C5D93) TLName() string          { return "geoPointAddress" }
func (*ConstructorGeoPointAddress_DE4C5D93) isBoxedGeoPointAddress() {}
func NewConstructorGeoPointAddress_DE4C5D93() *ConstructorGeoPointAddress_DE4C5D93 {
	return &ConstructorGeoPointAddress_DE4C5D93{}
}

type ConstructorGroupCallDonor_EE430C85 struct {
	FFlags1  uint32
	FTop2    bool
	FMy3     bool
	FPeerId4 core.Value
	FStars5  int64
}

func (*ConstructorGroupCallDonor_EE430C85) TLID() uint32           { return 0xee430c85 }
func (*ConstructorGroupCallDonor_EE430C85) TLName() string         { return "groupCallDonor" }
func (*ConstructorGroupCallDonor_EE430C85) isBoxedGroupCallDonor() {}
func NewConstructorGroupCallDonor_EE430C85() *ConstructorGroupCallDonor_EE430C85 {
	return &ConstructorGroupCallDonor_EE430C85{}
}

type ConstructorGroupCallMessage_1A8AFC7E struct {
	FFlags1            uint32
	FFromAdmin2        bool
	FId3               int32
	FFromId4           core.Value
	FDate5             int32
	FMessage6          core.Value
	FPaidMessageStars7 *int64
}

func (*ConstructorGroupCallMessage_1A8AFC7E) TLID() uint32             { return 0x1a8afc7e }
func (*ConstructorGroupCallMessage_1A8AFC7E) TLName() string           { return "groupCallMessage" }
func (*ConstructorGroupCallMessage_1A8AFC7E) isBoxedGroupCallMessage() {}
func NewConstructorGroupCallMessage_1A8AFC7E() *ConstructorGroupCallMessage_1A8AFC7E {
	return &ConstructorGroupCallMessage_1A8AFC7E{}
}

type ConstructorInputBusinessAwayMessage_832175E0 struct {
	FFlags1       uint32
	FOfflineOnly2 bool
	FShortcutId3  int32
	FSchedule4    core.Value
	FRecipients5  core.Value
}

func (*ConstructorInputBusinessAwayMessage_832175E0) TLID() uint32 { return 0x832175e0 }
func (*ConstructorInputBusinessAwayMessage_832175E0) TLName() string {
	return "inputBusinessAwayMessage"
}
func (*ConstructorInputBusinessAwayMessage_832175E0) isBoxedInputBusinessAwayMessage() {}
func NewConstructorInputBusinessAwayMessage_832175E0() *ConstructorInputBusinessAwayMessage_832175E0 {
	return &ConstructorInputBusinessAwayMessage_832175E0{}
}

type ConstructorInputBusinessBotRecipients_C4E5921E struct {
	FFlags1           uint32
	FExistingChats2   bool
	FNewChats3        bool
	FContacts4        bool
	FNonContacts5     bool
	FExcludeSelected6 bool
	FUsers7           *[]core.Value
	FExcludeUsers8    *[]core.Value
}

func (*ConstructorInputBusinessBotRecipients_C4E5921E) TLID() uint32 { return 0xc4e5921e }
func (*ConstructorInputBusinessBotRecipients_C4E5921E) TLName() string {
	return "inputBusinessBotRecipients"
}
func (*ConstructorInputBusinessBotRecipients_C4E5921E) isBoxedInputBusinessBotRecipients() {}
func NewConstructorInputBusinessBotRecipients_C4E5921E() *ConstructorInputBusinessBotRecipients_C4E5921E {
	return &ConstructorInputBusinessBotRecipients_C4E5921E{}
}

type ConstructorInputBusinessChatLink_11679FA7 struct {
	FFlags1    uint32
	FMessage2  core.String
	FEntities3 *[]core.Value
	FTitle4    *core.String
}

func (*ConstructorInputBusinessChatLink_11679FA7) TLID() uint32                  { return 0x11679fa7 }
func (*ConstructorInputBusinessChatLink_11679FA7) TLName() string                { return "inputBusinessChatLink" }
func (*ConstructorInputBusinessChatLink_11679FA7) isBoxedInputBusinessChatLink() {}
func NewConstructorInputBusinessChatLink_11679FA7() *ConstructorInputBusinessChatLink_11679FA7 {
	return &ConstructorInputBusinessChatLink_11679FA7{}
}

type ConstructorInputBusinessGreetingMessage_0194CB3B struct {
	FShortcutId1     int32
	FRecipients2     core.Value
	FNoActivityDays3 int32
}

func (*ConstructorInputBusinessGreetingMessage_0194CB3B) TLID() uint32 { return 0x0194cb3b }
func (*ConstructorInputBusinessGreetingMessage_0194CB3B) TLName() string {
	return "inputBusinessGreetingMessage"
}
func (*ConstructorInputBusinessGreetingMessage_0194CB3B) isBoxedInputBusinessGreetingMessage() {}
func NewConstructorInputBusinessGreetingMessage_0194CB3B() *ConstructorInputBusinessGreetingMessage_0194CB3B {
	return &ConstructorInputBusinessGreetingMessage_0194CB3B{}
}

type ConstructorInputBusinessIntro_09C469CD struct {
	FFlags1       uint32
	FTitle2       core.String
	FDescription3 core.String
	FSticker4     core.Value
}

func (*ConstructorInputBusinessIntro_09C469CD) TLID() uint32               { return 0x09c469cd }
func (*ConstructorInputBusinessIntro_09C469CD) TLName() string             { return "inputBusinessIntro" }
func (*ConstructorInputBusinessIntro_09C469CD) isBoxedInputBusinessIntro() {}
func NewConstructorInputBusinessIntro_09C469CD() *ConstructorInputBusinessIntro_09C469CD {
	return &ConstructorInputBusinessIntro_09C469CD{}
}

type ConstructorInputBusinessRecipients_6F8B32AA struct {
	FFlags1           uint32
	FExistingChats2   bool
	FNewChats3        bool
	FContacts4        bool
	FNonContacts5     bool
	FExcludeSelected6 bool
	FUsers7           *[]core.Value
}

func (*ConstructorInputBusinessRecipients_6F8B32AA) TLID() uint32                    { return 0x6f8b32aa }
func (*ConstructorInputBusinessRecipients_6F8B32AA) TLName() string                  { return "inputBusinessRecipients" }
func (*ConstructorInputBusinessRecipients_6F8B32AA) isBoxedInputBusinessRecipients() {}
func NewConstructorInputBusinessRecipients_6F8B32AA() *ConstructorInputBusinessRecipients_6F8B32AA {
	return &ConstructorInputBusinessRecipients_6F8B32AA{}
}

type ConstructorInputChatTheme_C93DE95C struct {
	FEmoticon1 core.String
}

func (*ConstructorInputChatTheme_C93DE95C) TLID() uint32           { return 0xc93de95c }
func (*ConstructorInputChatTheme_C93DE95C) TLName() string         { return "inputChatTheme" }
func (*ConstructorInputChatTheme_C93DE95C) isBoxedInputChatTheme() {}
func NewConstructorInputChatTheme_C93DE95C() *ConstructorInputChatTheme_C93DE95C {
	return &ConstructorInputChatTheme_C93DE95C{}
}

type ConstructorInputChatThemeEmpty_83268483 struct {
}

func (*ConstructorInputChatThemeEmpty_83268483) TLID() uint32           { return 0x83268483 }
func (*ConstructorInputChatThemeEmpty_83268483) TLName() string         { return "inputChatThemeEmpty" }
func (*ConstructorInputChatThemeEmpty_83268483) isBoxedInputChatTheme() {}
func NewConstructorInputChatThemeEmpty_83268483() *ConstructorInputChatThemeEmpty_83268483 {
	return &ConstructorInputChatThemeEmpty_83268483{}
}

type ConstructorInputChatThemeUniqueGift_87E5DFE4 struct {
	FSlug1 core.String
}

func (*ConstructorInputChatThemeUniqueGift_87E5DFE4) TLID() uint32 { return 0x87e5dfe4 }
func (*ConstructorInputChatThemeUniqueGift_87E5DFE4) TLName() string {
	return "inputChatThemeUniqueGift"
}
func (*ConstructorInputChatThemeUniqueGift_87E5DFE4) isBoxedInputChatTheme() {}
func NewConstructorInputChatThemeUniqueGift_87E5DFE4() *ConstructorInputChatThemeUniqueGift_87E5DFE4 {
	return &ConstructorInputChatThemeUniqueGift_87E5DFE4{}
}

type ConstructorInputCollectiblePhone_A2E214A4 struct {
	FPhone1 core.String
}

func (*ConstructorInputCollectiblePhone_A2E214A4) TLID() uint32             { return 0xa2e214a4 }
func (*ConstructorInputCollectiblePhone_A2E214A4) TLName() string           { return "inputCollectiblePhone" }
func (*ConstructorInputCollectiblePhone_A2E214A4) isBoxedInputCollectible() {}
func NewConstructorInputCollectiblePhone_A2E214A4() *ConstructorInputCollectiblePhone_A2E214A4 {
	return &ConstructorInputCollectiblePhone_A2E214A4{}
}

type ConstructorInputCollectibleUsername_E39460A9 struct {
	FUsername1 core.String
}

func (*ConstructorInputCollectibleUsername_E39460A9) TLID() uint32 { return 0xe39460a9 }
func (*ConstructorInputCollectibleUsername_E39460A9) TLName() string {
	return "inputCollectibleUsername"
}
func (*ConstructorInputCollectibleUsername_E39460A9) isBoxedInputCollectible() {}
func NewConstructorInputCollectibleUsername_E39460A9() *ConstructorInputCollectibleUsername_E39460A9 {
	return &ConstructorInputCollectibleUsername_E39460A9{}
}

type ConstructorInputMediaAreaChannelPost_2271F2BF struct {
	FCoordinates1 core.Value
	FChannel2     core.Value
	FMsgId3       int32
}

func (*ConstructorInputMediaAreaChannelPost_2271F2BF) TLID() uint32 { return 0x2271f2bf }
func (*ConstructorInputMediaAreaChannelPost_2271F2BF) TLName() string {
	return "inputMediaAreaChannelPost"
}
func (*ConstructorInputMediaAreaChannelPost_2271F2BF) isBoxedMediaArea() {}
func NewConstructorInputMediaAreaChannelPost_2271F2BF() *ConstructorInputMediaAreaChannelPost_2271F2BF {
	return &ConstructorInputMediaAreaChannelPost_2271F2BF{}
}

type ConstructorInputMediaAreaVenue_B282217F struct {
	FCoordinates1 core.Value
	FQueryId2     int64
	FResultId3    core.String
}

func (*ConstructorInputMediaAreaVenue_B282217F) TLID() uint32      { return 0xb282217f }
func (*ConstructorInputMediaAreaVenue_B282217F) TLName() string    { return "inputMediaAreaVenue" }
func (*ConstructorInputMediaAreaVenue_B282217F) isBoxedMediaArea() {}
func NewConstructorInputMediaAreaVenue_B282217F() *ConstructorInputMediaAreaVenue_B282217F {
	return &ConstructorInputMediaAreaVenue_B282217F{}
}

type ConstructorInputPeerColorCollectible_B8EA86A9 struct {
	FCollectibleId1 int64
}

func (*ConstructorInputPeerColorCollectible_B8EA86A9) TLID() uint32 { return 0xb8ea86a9 }
func (*ConstructorInputPeerColorCollectible_B8EA86A9) TLName() string {
	return "inputPeerColorCollectible"
}
func (*ConstructorInputPeerColorCollectible_B8EA86A9) isBoxedPeerColor() {}
func NewConstructorInputPeerColorCollectible_B8EA86A9() *ConstructorInputPeerColorCollectible_B8EA86A9 {
	return &ConstructorInputPeerColorCollectible_B8EA86A9{}
}

type ConstructorInputQuickReplyShortcut_24596D41 struct {
	FShortcut1 core.String
}

func (*ConstructorInputQuickReplyShortcut_24596D41) TLID() uint32                    { return 0x24596d41 }
func (*ConstructorInputQuickReplyShortcut_24596D41) TLName() string                  { return "inputQuickReplyShortcut" }
func (*ConstructorInputQuickReplyShortcut_24596D41) isBoxedInputQuickReplyShortcut() {}
func NewConstructorInputQuickReplyShortcut_24596D41() *ConstructorInputQuickReplyShortcut_24596D41 {
	return &ConstructorInputQuickReplyShortcut_24596D41{}
}

type ConstructorInputQuickReplyShortcutId_01190CF1 struct {
	FShortcutId1 int32
}

func (*ConstructorInputQuickReplyShortcutId_01190CF1) TLID() uint32 { return 0x01190cf1 }
func (*ConstructorInputQuickReplyShortcutId_01190CF1) TLName() string {
	return "inputQuickReplyShortcutId"
}
func (*ConstructorInputQuickReplyShortcutId_01190CF1) isBoxedInputQuickReplyShortcut() {}
func NewConstructorInputQuickReplyShortcutId_01190CF1() *ConstructorInputQuickReplyShortcutId_01190CF1 {
	return &ConstructorInputQuickReplyShortcutId_01190CF1{}
}

type ConstructorInputReplyToEphemeralMessage_4119B95E struct {
	FId1 int32
}

func (*ConstructorInputReplyToEphemeralMessage_4119B95E) TLID() uint32 { return 0x4119b95e }
func (*ConstructorInputReplyToEphemeralMessage_4119B95E) TLName() string {
	return "inputReplyToEphemeralMessage"
}
func (*ConstructorInputReplyToEphemeralMessage_4119B95E) isBoxedInputReplyTo() {}
func NewConstructorInputReplyToEphemeralMessage_4119B95E() *ConstructorInputReplyToEphemeralMessage_4119B95E {
	return &ConstructorInputReplyToEphemeralMessage_4119B95E{}
}

type ConstructorInputReplyToMessage_75C1AD70 struct {
	FFlags1           uint32
	FReplyToMsgId2    int32
	FTopMsgId3        *int32
	FReplyToPeerId4   core.Value
	FQuoteText5       *core.String
	FQuoteEntities6   *[]core.Value
	FQuoteOffset7     *int32
	FMonoforumPeerId8 core.Value
	FTodoItemId9      *int32
	FPollOption10     *core.Bytes
	FQuoteRich11      *[]core.Value
}

func (*ConstructorInputReplyToMessage_75C1AD70) TLID() uint32         { return 0x75c1ad70 }
func (*ConstructorInputReplyToMessage_75C1AD70) TLName() string       { return "inputReplyToMessage" }
func (*ConstructorInputReplyToMessage_75C1AD70) isBoxedInputReplyTo() {}
func NewConstructorInputReplyToMessage_75C1AD70() *ConstructorInputReplyToMessage_75C1AD70 {
	return &ConstructorInputReplyToMessage_75C1AD70{}
}

type ConstructorInputReplyToMonoForum_69D66C45 struct {
	FMonoforumPeerId1 core.Value
}

func (*ConstructorInputReplyToMonoForum_69D66C45) TLID() uint32         { return 0x69d66c45 }
func (*ConstructorInputReplyToMonoForum_69D66C45) TLName() string       { return "inputReplyToMonoForum" }
func (*ConstructorInputReplyToMonoForum_69D66C45) isBoxedInputReplyTo() {}
func NewConstructorInputReplyToMonoForum_69D66C45() *ConstructorInputReplyToMonoForum_69D66C45 {
	return &ConstructorInputReplyToMonoForum_69D66C45{}
}

type ConstructorInputReplyToStory_5881323A struct {
	FPeer1    core.Value
	FStoryId2 int32
}

func (*ConstructorInputReplyToStory_5881323A) TLID() uint32         { return 0x5881323a }
func (*ConstructorInputReplyToStory_5881323A) TLName() string       { return "inputReplyToStory" }
func (*ConstructorInputReplyToStory_5881323A) isBoxedInputReplyTo() {}
func NewConstructorInputReplyToStory_5881323A() *ConstructorInputReplyToStory_5881323A {
	return &ConstructorInputReplyToStory_5881323A{}
}

type ConstructorInputSavedStarGiftChat_F101AA7F struct {
	FPeer1    core.Value
	FSavedId2 int64
}

func (*ConstructorInputSavedStarGiftChat_F101AA7F) TLID() uint32               { return 0xf101aa7f }
func (*ConstructorInputSavedStarGiftChat_F101AA7F) TLName() string             { return "inputSavedStarGiftChat" }
func (*ConstructorInputSavedStarGiftChat_F101AA7F) isBoxedInputSavedStarGift() {}
func NewConstructorInputSavedStarGiftChat_F101AA7F() *ConstructorInputSavedStarGiftChat_F101AA7F {
	return &ConstructorInputSavedStarGiftChat_F101AA7F{}
}

type ConstructorInputSavedStarGiftSlug_2085C238 struct {
	FSlug1 core.String
}

func (*ConstructorInputSavedStarGiftSlug_2085C238) TLID() uint32               { return 0x2085c238 }
func (*ConstructorInputSavedStarGiftSlug_2085C238) TLName() string             { return "inputSavedStarGiftSlug" }
func (*ConstructorInputSavedStarGiftSlug_2085C238) isBoxedInputSavedStarGift() {}
func NewConstructorInputSavedStarGiftSlug_2085C238() *ConstructorInputSavedStarGiftSlug_2085C238 {
	return &ConstructorInputSavedStarGiftSlug_2085C238{}
}

type ConstructorInputSavedStarGiftUser_69279795 struct {
	FMsgId1 int32
}

func (*ConstructorInputSavedStarGiftUser_69279795) TLID() uint32               { return 0x69279795 }
func (*ConstructorInputSavedStarGiftUser_69279795) TLName() string             { return "inputSavedStarGiftUser" }
func (*ConstructorInputSavedStarGiftUser_69279795) isBoxedInputSavedStarGift() {}
func NewConstructorInputSavedStarGiftUser_69279795() *ConstructorInputSavedStarGiftUser_69279795 {
	return &ConstructorInputSavedStarGiftUser_69279795{}
}

type ConstructorInputStarsTransaction_206AE6D1 struct {
	FFlags1  uint32
	FRefund2 bool
	FId3     core.String
}

func (*ConstructorInputStarsTransaction_206AE6D1) TLID() uint32                  { return 0x206ae6d1 }
func (*ConstructorInputStarsTransaction_206AE6D1) TLName() string                { return "inputStarsTransaction" }
func (*ConstructorInputStarsTransaction_206AE6D1) isBoxedInputStarsTransaction() {}
func NewConstructorInputStarsTransaction_206AE6D1() *ConstructorInputStarsTransaction_206AE6D1 {
	return &ConstructorInputStarsTransaction_206AE6D1{}
}

type ConstructorMediaAreaChannelPost_770416AF struct {
	FCoordinates1 core.Value
	FChannelId2   int64
	FMsgId3       int32
}

func (*ConstructorMediaAreaChannelPost_770416AF) TLID() uint32      { return 0x770416af }
func (*ConstructorMediaAreaChannelPost_770416AF) TLName() string    { return "mediaAreaChannelPost" }
func (*ConstructorMediaAreaChannelPost_770416AF) isBoxedMediaArea() {}
func NewConstructorMediaAreaChannelPost_770416AF() *ConstructorMediaAreaChannelPost_770416AF {
	return &ConstructorMediaAreaChannelPost_770416AF{}
}

type ConstructorMediaAreaCoordinates_CFC9E002 struct {
	FFlags1    uint32
	FX2        float64
	FY3        float64
	FW4        float64
	FH5        float64
	FRotation6 float64
	FRadius7   *float64
}

func (*ConstructorMediaAreaCoordinates_CFC9E002) TLID() uint32                 { return 0xcfc9e002 }
func (*ConstructorMediaAreaCoordinates_CFC9E002) TLName() string               { return "mediaAreaCoordinates" }
func (*ConstructorMediaAreaCoordinates_CFC9E002) isBoxedMediaAreaCoordinates() {}
func NewConstructorMediaAreaCoordinates_CFC9E002() *ConstructorMediaAreaCoordinates_CFC9E002 {
	return &ConstructorMediaAreaCoordinates_CFC9E002{}
}

type ConstructorMediaAreaGeoPoint_CAD5452D struct {
	FFlags1       uint32
	FCoordinates2 core.Value
	FGeo3         core.Value
	FAddress4     core.Value
}

func (*ConstructorMediaAreaGeoPoint_CAD5452D) TLID() uint32      { return 0xcad5452d }
func (*ConstructorMediaAreaGeoPoint_CAD5452D) TLName() string    { return "mediaAreaGeoPoint" }
func (*ConstructorMediaAreaGeoPoint_CAD5452D) isBoxedMediaArea() {}
func NewConstructorMediaAreaGeoPoint_CAD5452D() *ConstructorMediaAreaGeoPoint_CAD5452D {
	return &ConstructorMediaAreaGeoPoint_CAD5452D{}
}

type ConstructorMediaAreaStarGift_5787686D struct {
	FCoordinates1 core.Value
	FSlug2        core.String
}

func (*ConstructorMediaAreaStarGift_5787686D) TLID() uint32      { return 0x5787686d }
func (*ConstructorMediaAreaStarGift_5787686D) TLName() string    { return "mediaAreaStarGift" }
func (*ConstructorMediaAreaStarGift_5787686D) isBoxedMediaArea() {}
func NewConstructorMediaAreaStarGift_5787686D() *ConstructorMediaAreaStarGift_5787686D {
	return &ConstructorMediaAreaStarGift_5787686D{}
}

type ConstructorMediaAreaSuggestedReaction_14455871 struct {
	FFlags1       uint32
	FDark2        bool
	FFlipped3     bool
	FCoordinates4 core.Value
	FReaction5    core.Value
}

func (*ConstructorMediaAreaSuggestedReaction_14455871) TLID() uint32 { return 0x14455871 }
func (*ConstructorMediaAreaSuggestedReaction_14455871) TLName() string {
	return "mediaAreaSuggestedReaction"
}
func (*ConstructorMediaAreaSuggestedReaction_14455871) isBoxedMediaArea() {}
func NewConstructorMediaAreaSuggestedReaction_14455871() *ConstructorMediaAreaSuggestedReaction_14455871 {
	return &ConstructorMediaAreaSuggestedReaction_14455871{}
}

type ConstructorMediaAreaUrl_37381085 struct {
	FCoordinates1 core.Value
	FUrl2         core.String
}

func (*ConstructorMediaAreaUrl_37381085) TLID() uint32      { return 0x37381085 }
func (*ConstructorMediaAreaUrl_37381085) TLName() string    { return "mediaAreaUrl" }
func (*ConstructorMediaAreaUrl_37381085) isBoxedMediaArea() {}
func NewConstructorMediaAreaUrl_37381085() *ConstructorMediaAreaUrl_37381085 {
	return &ConstructorMediaAreaUrl_37381085{}
}

type ConstructorMediaAreaVenue_BE82DB9C struct {
	FCoordinates1 core.Value
	FGeo2         core.Value
	FTitle3       core.String
	FAddress4     core.String
	FProvider5    core.String
	FVenueId6     core.String
	FVenueType7   core.String
}

func (*ConstructorMediaAreaVenue_BE82DB9C) TLID() uint32      { return 0xbe82db9c }
func (*ConstructorMediaAreaVenue_BE82DB9C) TLName() string    { return "mediaAreaVenue" }
func (*ConstructorMediaAreaVenue_BE82DB9C) isBoxedMediaArea() {}
func NewConstructorMediaAreaVenue_BE82DB9C() *ConstructorMediaAreaVenue_BE82DB9C {
	return &ConstructorMediaAreaVenue_BE82DB9C{}
}

type ConstructorMediaAreaWeather_49A6549C struct {
	FCoordinates1  core.Value
	FEmoji2        core.String
	FTemperatureC3 float64
	FColor4        int32
}

func (*ConstructorMediaAreaWeather_49A6549C) TLID() uint32      { return 0x49a6549c }
func (*ConstructorMediaAreaWeather_49A6549C) TLName() string    { return "mediaAreaWeather" }
func (*ConstructorMediaAreaWeather_49A6549C) isBoxedMediaArea() {}
func NewConstructorMediaAreaWeather_49A6549C() *ConstructorMediaAreaWeather_49A6549C {
	return &ConstructorMediaAreaWeather_49A6549C{}
}

type ConstructorMessageReactor_4BA3A95A struct {
	FFlags1     uint32
	FTop2       bool
	FMy3        bool
	FAnonymous4 bool
	FPeerId5    core.Value
	FCount6     int32
}

func (*ConstructorMessageReactor_4BA3A95A) TLID() uint32           { return 0x4ba3a95a }
func (*ConstructorMessageReactor_4BA3A95A) TLName() string         { return "messageReactor" }
func (*ConstructorMessageReactor_4BA3A95A) isBoxedMessageReactor() {}
func NewConstructorMessageReactor_4BA3A95A() *ConstructorMessageReactor_4BA3A95A {
	return &ConstructorMessageReactor_4BA3A95A{}
}

type ConstructorMessageReportOption_7903E3D9 struct {
	FText1   core.String
	FOption2 core.Bytes
}

func (*ConstructorMessageReportOption_7903E3D9) TLID() uint32                { return 0x7903e3d9 }
func (*ConstructorMessageReportOption_7903E3D9) TLName() string              { return "messageReportOption" }
func (*ConstructorMessageReportOption_7903E3D9) isBoxedMessageReportOption() {}
func NewConstructorMessageReportOption_7903E3D9() *ConstructorMessageReportOption_7903E3D9 {
	return &ConstructorMessageReportOption_7903E3D9{}
}

type ConstructorMissingInvitee_628C9224 struct {
	FFlags1                   uint32
	FPremiumWouldAllowInvite2 bool
	FPremiumRequiredForPm3    bool
	FUserId4                  int64
}

func (*ConstructorMissingInvitee_628C9224) TLID() uint32           { return 0x628c9224 }
func (*ConstructorMissingInvitee_628C9224) TLName() string         { return "missingInvitee" }
func (*ConstructorMissingInvitee_628C9224) isBoxedMissingInvitee() {}
func NewConstructorMissingInvitee_628C9224() *ConstructorMissingInvitee_628C9224 {
	return &ConstructorMissingInvitee_628C9224{}
}

type ConstructorMonoForumDialog_64407EA7 struct {
	FFlags1                   uint32
	FUnreadMark2              bool
	FNopaidMessagesException3 bool
	FPeer4                    core.Value
	FTopMessage5              int32
	FReadInboxMaxId6          int32
	FReadOutboxMaxId7         int32
	FUnreadCount8             int32
	FUnreadReactionsCount9    int32
	FDraft10                  core.Value
}

func (*ConstructorMonoForumDialog_64407EA7) TLID() uint32        { return 0x64407ea7 }
func (*ConstructorMonoForumDialog_64407EA7) TLName() string      { return "monoForumDialog" }
func (*ConstructorMonoForumDialog_64407EA7) isBoxedSavedDialog() {}
func NewConstructorMonoForumDialog_64407EA7() *ConstructorMonoForumDialog_64407EA7 {
	return &ConstructorMonoForumDialog_64407EA7{}
}

type ConstructorMyBoost_C448415C struct {
	FFlags1             uint32
	FSlot2              int32
	FPeer3              core.Value
	FDate4              int32
	FExpires5           int32
	FCooldownUntilDate6 *int32
}

func (*ConstructorMyBoost_C448415C) TLID() uint32    { return 0xc448415c }
func (*ConstructorMyBoost_C448415C) TLName() string  { return "myBoost" }
func (*ConstructorMyBoost_C448415C) isBoxedMyBoost() {}
func NewConstructorMyBoost_C448415C() *ConstructorMyBoost_C448415C {
	return &ConstructorMyBoost_C448415C{}
}

type ConstructorOutboxReadDate_3BB842AC struct {
	FDate1 int32
}

func (*ConstructorOutboxReadDate_3BB842AC) TLID() uint32           { return 0x3bb842ac }
func (*ConstructorOutboxReadDate_3BB842AC) TLName() string         { return "outboxReadDate" }
func (*ConstructorOutboxReadDate_3BB842AC) isBoxedOutboxReadDate() {}
func NewConstructorOutboxReadDate_3BB842AC() *ConstructorOutboxReadDate_3BB842AC {
	return &ConstructorOutboxReadDate_3BB842AC{}
}

type ConstructorPaidReactionPrivacyAnonymous_1F0C1AD9 struct {
}

func (*ConstructorPaidReactionPrivacyAnonymous_1F0C1AD9) TLID() uint32 { return 0x1f0c1ad9 }
func (*ConstructorPaidReactionPrivacyAnonymous_1F0C1AD9) TLName() string {
	return "paidReactionPrivacyAnonymous"
}
func (*ConstructorPaidReactionPrivacyAnonymous_1F0C1AD9) isBoxedPaidReactionPrivacy() {}
func NewConstructorPaidReactionPrivacyAnonymous_1F0C1AD9() *ConstructorPaidReactionPrivacyAnonymous_1F0C1AD9 {
	return &ConstructorPaidReactionPrivacyAnonymous_1F0C1AD9{}
}

type ConstructorPaidReactionPrivacyDefault_206AD49E struct {
}

func (*ConstructorPaidReactionPrivacyDefault_206AD49E) TLID() uint32 { return 0x206ad49e }
func (*ConstructorPaidReactionPrivacyDefault_206AD49E) TLName() string {
	return "paidReactionPrivacyDefault"
}
func (*ConstructorPaidReactionPrivacyDefault_206AD49E) isBoxedPaidReactionPrivacy() {}
func NewConstructorPaidReactionPrivacyDefault_206AD49E() *ConstructorPaidReactionPrivacyDefault_206AD49E {
	return &ConstructorPaidReactionPrivacyDefault_206AD49E{}
}

type ConstructorPaidReactionPrivacyPeer_DC6CFCF0 struct {
	FPeer1 core.Value
}

func (*ConstructorPaidReactionPrivacyPeer_DC6CFCF0) TLID() uint32                { return 0xdc6cfcf0 }
func (*ConstructorPaidReactionPrivacyPeer_DC6CFCF0) TLName() string              { return "paidReactionPrivacyPeer" }
func (*ConstructorPaidReactionPrivacyPeer_DC6CFCF0) isBoxedPaidReactionPrivacy() {}
func NewConstructorPaidReactionPrivacyPeer_DC6CFCF0() *ConstructorPaidReactionPrivacyPeer_DC6CFCF0 {
	return &ConstructorPaidReactionPrivacyPeer_DC6CFCF0{}
}

type ConstructorPeerColor_B54B5ACF struct {
	FFlags1             uint32
	FColor2             *int32
	FBackgroundEmojiId3 *int64
}

func (*ConstructorPeerColor_B54B5ACF) TLID() uint32      { return 0xb54b5acf }
func (*ConstructorPeerColor_B54B5ACF) TLName() string    { return "peerColor" }
func (*ConstructorPeerColor_B54B5ACF) isBoxedPeerColor() {}
func NewConstructorPeerColor_B54B5ACF() *ConstructorPeerColor_B54B5ACF {
	return &ConstructorPeerColor_B54B5ACF{}
}

type ConstructorPeerColorCollectible_B9C0639A struct {
	FFlags1             uint32
	FCollectibleId2     int64
	FGiftEmojiId3       int64
	FBackgroundEmojiId4 int64
	FAccentColor5       int32
	FColors6            []int32
	FDarkAccentColor7   *int32
	FDarkColors8        *[]int32
}

func (*ConstructorPeerColorCollectible_B9C0639A) TLID() uint32      { return 0xb9c0639a }
func (*ConstructorPeerColorCollectible_B9C0639A) TLName() string    { return "peerColorCollectible" }
func (*ConstructorPeerColorCollectible_B9C0639A) isBoxedPeerColor() {}
func NewConstructorPeerColorCollectible_B9C0639A() *ConstructorPeerColorCollectible_B9C0639A {
	return &ConstructorPeerColorCollectible_B9C0639A{}
}

type ConstructorPeerStories_9A35E999 struct {
	FFlags1     uint32
	FPeer2      core.Value
	FMaxReadId3 *int32
	FStories4   []core.Value
}

func (*ConstructorPeerStories_9A35E999) TLID() uint32        { return 0x9a35e999 }
func (*ConstructorPeerStories_9A35E999) TLName() string      { return "peerStories" }
func (*ConstructorPeerStories_9A35E999) isBoxedPeerStories() {}
func NewConstructorPeerStories_9A35E999() *ConstructorPeerStories_9A35E999 {
	return &ConstructorPeerStories_9A35E999{}
}

type ConstructorPendingSuggestion_E7E82E12 struct {
	FSuggestion1  core.String
	FTitle2       core.Value
	FDescription3 core.Value
	FUrl4         core.String
}

func (*ConstructorPendingSuggestion_E7E82E12) TLID() uint32              { return 0xe7e82e12 }
func (*ConstructorPendingSuggestion_E7E82E12) TLName() string            { return "pendingSuggestion" }
func (*ConstructorPendingSuggestion_E7E82E12) isBoxedPendingSuggestion() {}
func NewConstructorPendingSuggestion_E7E82E12() *ConstructorPendingSuggestion_E7E82E12 {
	return &ConstructorPendingSuggestion_E7E82E12{}
}

type ConstructorPostInteractionCountersMessage_E7058E7F struct {
	FMsgId1     int32
	FViews2     int32
	FForwards3  int32
	FReactions4 int32
}

func (*ConstructorPostInteractionCountersMessage_E7058E7F) TLID() uint32 { return 0xe7058e7f }
func (*ConstructorPostInteractionCountersMessage_E7058E7F) TLName() string {
	return "postInteractionCountersMessage"
}
func (*ConstructorPostInteractionCountersMessage_E7058E7F) isBoxedPostInteractionCounters() {}
func NewConstructorPostInteractionCountersMessage_E7058E7F() *ConstructorPostInteractionCountersMessage_E7058E7F {
	return &ConstructorPostInteractionCountersMessage_E7058E7F{}
}

type ConstructorPostInteractionCountersStory_8A480E27 struct {
	FStoryId1   int32
	FViews2     int32
	FForwards3  int32
	FReactions4 int32
}

func (*ConstructorPostInteractionCountersStory_8A480E27) TLID() uint32 { return 0x8a480e27 }
func (*ConstructorPostInteractionCountersStory_8A480E27) TLName() string {
	return "postInteractionCountersStory"
}
func (*ConstructorPostInteractionCountersStory_8A480E27) isBoxedPostInteractionCounters() {}
func NewConstructorPostInteractionCountersStory_8A480E27() *ConstructorPostInteractionCountersStory_8A480E27 {
	return &ConstructorPostInteractionCountersStory_8A480E27{}
}

type ConstructorPremiumGiftCodeOption_257E962B struct {
	FFlags1         uint32
	FUsers2         int32
	FMonths3        int32
	FStoreProduct4  *core.String
	FStoreQuantity5 *int32
	FCurrency6      core.String
	FAmount7        int64
}

func (*ConstructorPremiumGiftCodeOption_257E962B) TLID() uint32                  { return 0x257e962b }
func (*ConstructorPremiumGiftCodeOption_257E962B) TLName() string                { return "premiumGiftCodeOption" }
func (*ConstructorPremiumGiftCodeOption_257E962B) isBoxedPremiumGiftCodeOption() {}
func NewConstructorPremiumGiftCodeOption_257E962B() *ConstructorPremiumGiftCodeOption_257E962B {
	return &ConstructorPremiumGiftCodeOption_257E962B{}
}

type ConstructorPrepaidGiveaway_B2539D54 struct {
	FId1       int64
	FMonths2   int32
	FQuantity3 int32
	FDate4     int32
}

func (*ConstructorPrepaidGiveaway_B2539D54) TLID() uint32            { return 0xb2539d54 }
func (*ConstructorPrepaidGiveaway_B2539D54) TLName() string          { return "prepaidGiveaway" }
func (*ConstructorPrepaidGiveaway_B2539D54) isBoxedPrepaidGiveaway() {}
func NewConstructorPrepaidGiveaway_B2539D54() *ConstructorPrepaidGiveaway_B2539D54 {
	return &ConstructorPrepaidGiveaway_B2539D54{}
}

type ConstructorPrepaidStarsGiveaway_9A9D77E0 struct {
	FId1       int64
	FStars2    int64
	FQuantity3 int32
	FBoosts4   int32
	FDate5     int32
}

func (*ConstructorPrepaidStarsGiveaway_9A9D77E0) TLID() uint32            { return 0x9a9d77e0 }
func (*ConstructorPrepaidStarsGiveaway_9A9D77E0) TLName() string          { return "prepaidStarsGiveaway" }
func (*ConstructorPrepaidStarsGiveaway_9A9D77E0) isBoxedPrepaidGiveaway() {}
func NewConstructorPrepaidStarsGiveaway_9A9D77E0() *ConstructorPrepaidStarsGiveaway_9A9D77E0 {
	return &ConstructorPrepaidStarsGiveaway_9A9D77E0{}
}

type ConstructorProfileTabFiles_AB339C00 struct {
}

func (*ConstructorProfileTabFiles_AB339C00) TLID() uint32       { return 0xab339c00 }
func (*ConstructorProfileTabFiles_AB339C00) TLName() string     { return "profileTabFiles" }
func (*ConstructorProfileTabFiles_AB339C00) isBoxedProfileTab() {}
func NewConstructorProfileTabFiles_AB339C00() *ConstructorProfileTabFiles_AB339C00 {
	return &ConstructorProfileTabFiles_AB339C00{}
}

type ConstructorProfileTabGifs_A2C0F695 struct {
}

func (*ConstructorProfileTabGifs_A2C0F695) TLID() uint32       { return 0xa2c0f695 }
func (*ConstructorProfileTabGifs_A2C0F695) TLName() string     { return "profileTabGifs" }
func (*ConstructorProfileTabGifs_A2C0F695) isBoxedProfileTab() {}
func NewConstructorProfileTabGifs_A2C0F695() *ConstructorProfileTabGifs_A2C0F695 {
	return &ConstructorProfileTabGifs_A2C0F695{}
}

type ConstructorProfileTabGifts_4D4BD46A struct {
}

func (*ConstructorProfileTabGifts_4D4BD46A) TLID() uint32       { return 0x4d4bd46a }
func (*ConstructorProfileTabGifts_4D4BD46A) TLName() string     { return "profileTabGifts" }
func (*ConstructorProfileTabGifts_4D4BD46A) isBoxedProfileTab() {}
func NewConstructorProfileTabGifts_4D4BD46A() *ConstructorProfileTabGifts_4D4BD46A {
	return &ConstructorProfileTabGifts_4D4BD46A{}
}

type ConstructorProfileTabLinks_D3656499 struct {
}

func (*ConstructorProfileTabLinks_D3656499) TLID() uint32       { return 0xd3656499 }
func (*ConstructorProfileTabLinks_D3656499) TLName() string     { return "profileTabLinks" }
func (*ConstructorProfileTabLinks_D3656499) isBoxedProfileTab() {}
func NewConstructorProfileTabLinks_D3656499() *ConstructorProfileTabLinks_D3656499 {
	return &ConstructorProfileTabLinks_D3656499{}
}

type ConstructorProfileTabMedia_72C64955 struct {
}

func (*ConstructorProfileTabMedia_72C64955) TLID() uint32       { return 0x72c64955 }
func (*ConstructorProfileTabMedia_72C64955) TLName() string     { return "profileTabMedia" }
func (*ConstructorProfileTabMedia_72C64955) isBoxedProfileTab() {}
func NewConstructorProfileTabMedia_72C64955() *ConstructorProfileTabMedia_72C64955 {
	return &ConstructorProfileTabMedia_72C64955{}
}

type ConstructorProfileTabMusic_9F27D26E struct {
}

func (*ConstructorProfileTabMusic_9F27D26E) TLID() uint32       { return 0x9f27d26e }
func (*ConstructorProfileTabMusic_9F27D26E) TLName() string     { return "profileTabMusic" }
func (*ConstructorProfileTabMusic_9F27D26E) isBoxedProfileTab() {}
func NewConstructorProfileTabMusic_9F27D26E() *ConstructorProfileTabMusic_9F27D26E {
	return &ConstructorProfileTabMusic_9F27D26E{}
}

type ConstructorProfileTabPosts_B98CD696 struct {
}

func (*ConstructorProfileTabPosts_B98CD696) TLID() uint32       { return 0xb98cd696 }
func (*ConstructorProfileTabPosts_B98CD696) TLName() string     { return "profileTabPosts" }
func (*ConstructorProfileTabPosts_B98CD696) isBoxedProfileTab() {}
func NewConstructorProfileTabPosts_B98CD696() *ConstructorProfileTabPosts_B98CD696 {
	return &ConstructorProfileTabPosts_B98CD696{}
}

type ConstructorProfileTabVoice_E477092E struct {
}

func (*ConstructorProfileTabVoice_E477092E) TLID() uint32       { return 0xe477092e }
func (*ConstructorProfileTabVoice_E477092E) TLName() string     { return "profileTabVoice" }
func (*ConstructorProfileTabVoice_E477092E) isBoxedProfileTab() {}
func NewConstructorProfileTabVoice_E477092E() *ConstructorProfileTabVoice_E477092E {
	return &ConstructorProfileTabVoice_E477092E{}
}

type ConstructorPublicForwardMessage_01F2BF4A struct {
	FMessage1 core.Value
}

func (*ConstructorPublicForwardMessage_01F2BF4A) TLID() uint32          { return 0x01f2bf4a }
func (*ConstructorPublicForwardMessage_01F2BF4A) TLName() string        { return "publicForwardMessage" }
func (*ConstructorPublicForwardMessage_01F2BF4A) isBoxedPublicForward() {}
func NewConstructorPublicForwardMessage_01F2BF4A() *ConstructorPublicForwardMessage_01F2BF4A {
	return &ConstructorPublicForwardMessage_01F2BF4A{}
}

type ConstructorPublicForwardStory_EDF3ADD0 struct {
	FPeer1  core.Value
	FStory2 core.Value
}

func (*ConstructorPublicForwardStory_EDF3ADD0) TLID() uint32          { return 0xedf3add0 }
func (*ConstructorPublicForwardStory_EDF3ADD0) TLName() string        { return "publicForwardStory" }
func (*ConstructorPublicForwardStory_EDF3ADD0) isBoxedPublicForward() {}
func NewConstructorPublicForwardStory_EDF3ADD0() *ConstructorPublicForwardStory_EDF3ADD0 {
	return &ConstructorPublicForwardStory_EDF3ADD0{}
}

type ConstructorQuickReply_0697102B struct {
	FShortcutId1 int32
	FShortcut2   core.String
	FTopMessage3 int32
	FCount4      int32
}

func (*ConstructorQuickReply_0697102B) TLID() uint32       { return 0x0697102b }
func (*ConstructorQuickReply_0697102B) TLName() string     { return "quickReply" }
func (*ConstructorQuickReply_0697102B) isBoxedQuickReply() {}
func NewConstructorQuickReply_0697102B() *ConstructorQuickReply_0697102B {
	return &ConstructorQuickReply_0697102B{}
}

type ConstructorReactionNotificationsFromAll_4B9E22A0 struct {
}

func (*ConstructorReactionNotificationsFromAll_4B9E22A0) TLID() uint32 { return 0x4b9e22a0 }
func (*ConstructorReactionNotificationsFromAll_4B9E22A0) TLName() string {
	return "reactionNotificationsFromAll"
}
func (*ConstructorReactionNotificationsFromAll_4B9E22A0) isBoxedReactionNotificationsFrom() {}
func NewConstructorReactionNotificationsFromAll_4B9E22A0() *ConstructorReactionNotificationsFromAll_4B9E22A0 {
	return &ConstructorReactionNotificationsFromAll_4B9E22A0{}
}

type ConstructorReactionNotificationsFromContacts_BAC3A61A struct {
}

func (*ConstructorReactionNotificationsFromContacts_BAC3A61A) TLID() uint32 { return 0xbac3a61a }
func (*ConstructorReactionNotificationsFromContacts_BAC3A61A) TLName() string {
	return "reactionNotificationsFromContacts"
}
func (*ConstructorReactionNotificationsFromContacts_BAC3A61A) isBoxedReactionNotificationsFrom() {}
func NewConstructorReactionNotificationsFromContacts_BAC3A61A() *ConstructorReactionNotificationsFromContacts_BAC3A61A {
	return &ConstructorReactionNotificationsFromContacts_BAC3A61A{}
}

type ConstructorReactionsNotifySettings_71E4EA58 struct {
	FFlags1               uint32
	FMessagesNotifyFrom2  core.Value
	FStoriesNotifyFrom3   core.Value
	FPollVotesNotifyFrom4 core.Value
	FSound5               core.Value
	FShowPreviews6        core.Value
}

func (*ConstructorReactionsNotifySettings_71E4EA58) TLID() uint32                    { return 0x71e4ea58 }
func (*ConstructorReactionsNotifySettings_71E4EA58) TLName() string                  { return "reactionsNotifySettings" }
func (*ConstructorReactionsNotifySettings_71E4EA58) isBoxedReactionsNotifySettings() {}
func NewConstructorReactionsNotifySettings_71E4EA58() *ConstructorReactionsNotifySettings_71E4EA58 {
	return &ConstructorReactionsNotifySettings_71E4EA58{}
}

type ConstructorReportResultAddComment_6F09AC31 struct {
	FFlags1    uint32
	FOptional2 bool
	FOption3   core.Bytes
}

func (*ConstructorReportResultAddComment_6F09AC31) TLID() uint32         { return 0x6f09ac31 }
func (*ConstructorReportResultAddComment_6F09AC31) TLName() string       { return "reportResultAddComment" }
func (*ConstructorReportResultAddComment_6F09AC31) isBoxedReportResult() {}
func NewConstructorReportResultAddComment_6F09AC31() *ConstructorReportResultAddComment_6F09AC31 {
	return &ConstructorReportResultAddComment_6F09AC31{}
}

type ConstructorReportResultChooseOption_F0E4E0B6 struct {
	FTitle1   core.String
	FOptions2 []core.Value
}

func (*ConstructorReportResultChooseOption_F0E4E0B6) TLID() uint32 { return 0xf0e4e0b6 }
func (*ConstructorReportResultChooseOption_F0E4E0B6) TLName() string {
	return "reportResultChooseOption"
}
func (*ConstructorReportResultChooseOption_F0E4E0B6) isBoxedReportResult() {}
func NewConstructorReportResultChooseOption_F0E4E0B6() *ConstructorReportResultChooseOption_F0E4E0B6 {
	return &ConstructorReportResultChooseOption_F0E4E0B6{}
}

type ConstructorReportResultReported_8DB33C4B struct {
}

func (*ConstructorReportResultReported_8DB33C4B) TLID() uint32         { return 0x8db33c4b }
func (*ConstructorReportResultReported_8DB33C4B) TLName() string       { return "reportResultReported" }
func (*ConstructorReportResultReported_8DB33C4B) isBoxedReportResult() {}
func NewConstructorReportResultReported_8DB33C4B() *ConstructorReportResultReported_8DB33C4B {
	return &ConstructorReportResultReported_8DB33C4B{}
}

type ConstructorRequestedPeerChannel_8BA403E4 struct {
	FFlags1     uint32
	FChannelId2 int64
	FTitle3     *core.String
	FUsername4  *core.String
	FPhoto5     core.Value
}

func (*ConstructorRequestedPeerChannel_8BA403E4) TLID() uint32          { return 0x8ba403e4 }
func (*ConstructorRequestedPeerChannel_8BA403E4) TLName() string        { return "requestedPeerChannel" }
func (*ConstructorRequestedPeerChannel_8BA403E4) isBoxedRequestedPeer() {}
func NewConstructorRequestedPeerChannel_8BA403E4() *ConstructorRequestedPeerChannel_8BA403E4 {
	return &ConstructorRequestedPeerChannel_8BA403E4{}
}

type ConstructorRequestedPeerChat_7307544F struct {
	FFlags1  uint32
	FChatId2 int64
	FTitle3  *core.String
	FPhoto4  core.Value
}

func (*ConstructorRequestedPeerChat_7307544F) TLID() uint32          { return 0x7307544f }
func (*ConstructorRequestedPeerChat_7307544F) TLName() string        { return "requestedPeerChat" }
func (*ConstructorRequestedPeerChat_7307544F) isBoxedRequestedPeer() {}
func NewConstructorRequestedPeerChat_7307544F() *ConstructorRequestedPeerChat_7307544F {
	return &ConstructorRequestedPeerChat_7307544F{}
}

type ConstructorRequestedPeerUser_D62FF46A struct {
	FFlags1     uint32
	FUserId2    int64
	FFirstName3 *core.String
	FLastName4  *core.String
	FUsername5  *core.String
	FPhoto6     core.Value
}

func (*ConstructorRequestedPeerUser_D62FF46A) TLID() uint32          { return 0xd62ff46a }
func (*ConstructorRequestedPeerUser_D62FF46A) TLName() string        { return "requestedPeerUser" }
func (*ConstructorRequestedPeerUser_D62FF46A) isBoxedRequestedPeer() {}
func NewConstructorRequestedPeerUser_D62FF46A() *ConstructorRequestedPeerUser_D62FF46A {
	return &ConstructorRequestedPeerUser_D62FF46A{}
}

type ConstructorRequirementToContactEmpty_050A9839 struct {
}

func (*ConstructorRequirementToContactEmpty_050A9839) TLID() uint32 { return 0x050a9839 }
func (*ConstructorRequirementToContactEmpty_050A9839) TLName() string {
	return "requirementToContactEmpty"
}
func (*ConstructorRequirementToContactEmpty_050A9839) isBoxedRequirementToContact() {}
func NewConstructorRequirementToContactEmpty_050A9839() *ConstructorRequirementToContactEmpty_050A9839 {
	return &ConstructorRequirementToContactEmpty_050A9839{}
}

type ConstructorRequirementToContactPaidMessages_B4F67E93 struct {
	FStarsAmount1 int64
}

func (*ConstructorRequirementToContactPaidMessages_B4F67E93) TLID() uint32 { return 0xb4f67e93 }
func (*ConstructorRequirementToContactPaidMessages_B4F67E93) TLName() string {
	return "requirementToContactPaidMessages"
}
func (*ConstructorRequirementToContactPaidMessages_B4F67E93) isBoxedRequirementToContact() {}
func NewConstructorRequirementToContactPaidMessages_B4F67E93() *ConstructorRequirementToContactPaidMessages_B4F67E93 {
	return &ConstructorRequirementToContactPaidMessages_B4F67E93{}
}

type ConstructorRequirementToContactPremium_E581E4E9 struct {
}

func (*ConstructorRequirementToContactPremium_E581E4E9) TLID() uint32 { return 0xe581e4e9 }
func (*ConstructorRequirementToContactPremium_E581E4E9) TLName() string {
	return "requirementToContactPremium"
}
func (*ConstructorRequirementToContactPremium_E581E4E9) isBoxedRequirementToContact() {}
func NewConstructorRequirementToContactPremium_E581E4E9() *ConstructorRequirementToContactPremium_E581E4E9 {
	return &ConstructorRequirementToContactPremium_E581E4E9{}
}

type ConstructorSavedDialog_BD87CB6C struct {
	FFlags1      uint32
	FPinned2     bool
	FPeer3       core.Value
	FTopMessage4 int32
}

func (*ConstructorSavedDialog_BD87CB6C) TLID() uint32        { return 0xbd87cb6c }
func (*ConstructorSavedDialog_BD87CB6C) TLName() string      { return "savedDialog" }
func (*ConstructorSavedDialog_BD87CB6C) isBoxedSavedDialog() {}
func NewConstructorSavedDialog_BD87CB6C() *ConstructorSavedDialog_BD87CB6C {
	return &ConstructorSavedDialog_BD87CB6C{}
}

type ConstructorSavedReactionTag_CB6FF828 struct {
	FFlags1    uint32
	FReaction2 core.Value
	FTitle3    *core.String
	FCount4    int32
}

func (*ConstructorSavedReactionTag_CB6FF828) TLID() uint32             { return 0xcb6ff828 }
func (*ConstructorSavedReactionTag_CB6FF828) TLName() string           { return "savedReactionTag" }
func (*ConstructorSavedReactionTag_CB6FF828) isBoxedSavedReactionTag() {}
func NewConstructorSavedReactionTag_CB6FF828() *ConstructorSavedReactionTag_CB6FF828 {
	return &ConstructorSavedReactionTag_CB6FF828{}
}

type ConstructorSavedStarGift_41DF43FC struct {
	FFlags1                     uint32
	FNameHidden2                bool
	FUnsaved3                   bool
	FRefunded4                  bool
	FCanUpgrade5                bool
	FPinnedToTop6               bool
	FUpgradeSeparate7           bool
	FFromId8                    core.Value
	FDate9                      int32
	FGift10                     core.Value
	FMessage11                  core.Value
	FMsgId12                    *int32
	FSavedId13                  *int64
	FConvertStars14             *int64
	FUpgradeStars15             *int64
	FCanExportAt16              *int32
	FTransferStars17            *int64
	FCanTransferAt18            *int32
	FCanResellAt19              *int32
	FCollectionId20             *[]int32
	FPrepaidUpgradeHash21       *core.String
	FDropOriginalDetailsStars22 *int64
	FGiftNum23                  *int32
	FCanCraftAt24               *int32
}

func (*ConstructorSavedStarGift_41DF43FC) TLID() uint32          { return 0x41df43fc }
func (*ConstructorSavedStarGift_41DF43FC) TLName() string        { return "savedStarGift" }
func (*ConstructorSavedStarGift_41DF43FC) isBoxedSavedStarGift() {}
func NewConstructorSavedStarGift_41DF43FC() *ConstructorSavedStarGift_41DF43FC {
	return &ConstructorSavedStarGift_41DF43FC{}
}

type ConstructorSearchPostsFlood_3E0B5B6A struct {
	FFlags1       uint32
	FQueryIsFree2 bool
	FTotalDaily3  int32
	FRemains4     int32
	FWaitTill5    *int32
	FStarsAmount6 int64
}

func (*ConstructorSearchPostsFlood_3E0B5B6A) TLID() uint32             { return 0x3e0b5b6a }
func (*ConstructorSearchPostsFlood_3E0B5B6A) TLName() string           { return "searchPostsFlood" }
func (*ConstructorSearchPostsFlood_3E0B5B6A) isBoxedSearchPostsFlood() {}
func NewConstructorSearchPostsFlood_3E0B5B6A() *ConstructorSearchPostsFlood_3E0B5B6A {
	return &ConstructorSearchPostsFlood_3E0B5B6A{}
}

type ConstructorSmsJob_E6A1EEB8 struct {
	FJobId1       core.String
	FPhoneNumber2 core.String
	FText3        core.String
}

func (*ConstructorSmsJob_E6A1EEB8) TLID() uint32   { return 0xe6a1eeb8 }
func (*ConstructorSmsJob_E6A1EEB8) TLName() string { return "smsJob" }
func (*ConstructorSmsJob_E6A1EEB8) isBoxedSmsJob() {}
func NewConstructorSmsJob_E6A1EEB8() *ConstructorSmsJob_E6A1EEB8 {
	return &ConstructorSmsJob_E6A1EEB8{}
}

type ConstructorSponsoredMessageReportOption_430D3150 struct {
	FText1   core.String
	FOption2 core.Bytes
}

func (*ConstructorSponsoredMessageReportOption_430D3150) TLID() uint32 { return 0x430d3150 }
func (*ConstructorSponsoredMessageReportOption_430D3150) TLName() string {
	return "sponsoredMessageReportOption"
}
func (*ConstructorSponsoredMessageReportOption_430D3150) isBoxedSponsoredMessageReportOption() {}
func NewConstructorSponsoredMessageReportOption_430D3150() *ConstructorSponsoredMessageReportOption_430D3150 {
	return &ConstructorSponsoredMessageReportOption_430D3150{}
}

type ConstructorSponsoredPeer_C69708D3 struct {
	FFlags1          uint32
	FRandomId2       core.Bytes
	FPeer3           core.Value
	FSponsorInfo4    *core.String
	FAdditionalInfo5 *core.String
}

func (*ConstructorSponsoredPeer_C69708D3) TLID() uint32          { return 0xc69708d3 }
func (*ConstructorSponsoredPeer_C69708D3) TLName() string        { return "sponsoredPeer" }
func (*ConstructorSponsoredPeer_C69708D3) isBoxedSponsoredPeer() {}
func NewConstructorSponsoredPeer_C69708D3() *ConstructorSponsoredPeer_C69708D3 {
	return &ConstructorSponsoredPeer_C69708D3{}
}

type ConstructorStarGift_313A9547 struct {
	FFlags1                uint32
	FLimited2              bool
	FSoldOut3              bool
	FBirthday4             bool
	FRequirePremium5       bool
	FLimitedPerUser6       bool
	FPeerColorAvailable7   bool
	FAuction8              bool
	FId9                   int64
	FSticker10             core.Value
	FStars11               int64
	FAvailabilityRemains12 *int32
	FAvailabilityTotal13   *int32
	FAvailabilityResale14  *int64
	FConvertStars15        int64
	FFirstSaleDate16       *int32
	FLastSaleDate17        *int32
	FUpgradeStars18        *int64
	FResellMinStars19      *int64
	FTitle20               *core.String
	FReleasedBy21          core.Value
	FPerUserTotal22        *int32
	FPerUserRemains23      *int32
	FLockedUntilDate24     *int32
	FAuctionSlug25         *core.String
	FGiftsPerRound26       *int32
	FAuctionStartDate27    *int32
	FUpgradeVariants28     *int32
	FBackground29          core.Value
}

func (*ConstructorStarGift_313A9547) TLID() uint32     { return 0x313a9547 }
func (*ConstructorStarGift_313A9547) TLName() string   { return "starGift" }
func (*ConstructorStarGift_313A9547) isBoxedStarGift() {}
func NewConstructorStarGift_313A9547() *ConstructorStarGift_313A9547 {
	return &ConstructorStarGift_313A9547{}
}

type ConstructorStarGiftAttributeBackdrop_9F2504E4 struct {
	FName1         core.String
	FBackdropId2   int32
	FCenterColor3  int32
	FEdgeColor4    int32
	FPatternColor5 int32
	FTextColor6    int32
	FRarity7       core.Value
}

func (*ConstructorStarGiftAttributeBackdrop_9F2504E4) TLID() uint32 { return 0x9f2504e4 }
func (*ConstructorStarGiftAttributeBackdrop_9F2504E4) TLName() string {
	return "starGiftAttributeBackdrop"
}
func (*ConstructorStarGiftAttributeBackdrop_9F2504E4) isBoxedStarGiftAttribute() {}
func NewConstructorStarGiftAttributeBackdrop_9F2504E4() *ConstructorStarGiftAttributeBackdrop_9F2504E4 {
	return &ConstructorStarGiftAttributeBackdrop_9F2504E4{}
}

type ConstructorStarGiftAttributeCounter_2EB1B658 struct {
	FAttribute1 core.Value
	FCount2     int32
}

func (*ConstructorStarGiftAttributeCounter_2EB1B658) TLID() uint32 { return 0x2eb1b658 }
func (*ConstructorStarGiftAttributeCounter_2EB1B658) TLName() string {
	return "starGiftAttributeCounter"
}
func (*ConstructorStarGiftAttributeCounter_2EB1B658) isBoxedStarGiftAttributeCounter() {}
func NewConstructorStarGiftAttributeCounter_2EB1B658() *ConstructorStarGiftAttributeCounter_2EB1B658 {
	return &ConstructorStarGiftAttributeCounter_2EB1B658{}
}

type ConstructorStarGiftAttributeIdBackdrop_1F01C757 struct {
	FBackdropId1 int32
}

func (*ConstructorStarGiftAttributeIdBackdrop_1F01C757) TLID() uint32 { return 0x1f01c757 }
func (*ConstructorStarGiftAttributeIdBackdrop_1F01C757) TLName() string {
	return "starGiftAttributeIdBackdrop"
}
func (*ConstructorStarGiftAttributeIdBackdrop_1F01C757) isBoxedStarGiftAttributeId() {}
func NewConstructorStarGiftAttributeIdBackdrop_1F01C757() *ConstructorStarGiftAttributeIdBackdrop_1F01C757 {
	return &ConstructorStarGiftAttributeIdBackdrop_1F01C757{}
}

type ConstructorStarGiftAttributeIdModel_48AAAE3C struct {
	FDocumentId1 int64
}

func (*ConstructorStarGiftAttributeIdModel_48AAAE3C) TLID() uint32 { return 0x48aaae3c }
func (*ConstructorStarGiftAttributeIdModel_48AAAE3C) TLName() string {
	return "starGiftAttributeIdModel"
}
func (*ConstructorStarGiftAttributeIdModel_48AAAE3C) isBoxedStarGiftAttributeId() {}
func NewConstructorStarGiftAttributeIdModel_48AAAE3C() *ConstructorStarGiftAttributeIdModel_48AAAE3C {
	return &ConstructorStarGiftAttributeIdModel_48AAAE3C{}
}

type ConstructorStarGiftAttributeIdPattern_4A162433 struct {
	FDocumentId1 int64
}

func (*ConstructorStarGiftAttributeIdPattern_4A162433) TLID() uint32 { return 0x4a162433 }
func (*ConstructorStarGiftAttributeIdPattern_4A162433) TLName() string {
	return "starGiftAttributeIdPattern"
}
func (*ConstructorStarGiftAttributeIdPattern_4A162433) isBoxedStarGiftAttributeId() {}
func NewConstructorStarGiftAttributeIdPattern_4A162433() *ConstructorStarGiftAttributeIdPattern_4A162433 {
	return &ConstructorStarGiftAttributeIdPattern_4A162433{}
}

type ConstructorStarGiftAttributeModel_565251E2 struct {
	FFlags1    uint32
	FCrafted2  bool
	FName3     core.String
	FDocument4 core.Value
	FRarity5   core.Value
}

func (*ConstructorStarGiftAttributeModel_565251E2) TLID() uint32              { return 0x565251e2 }
func (*ConstructorStarGiftAttributeModel_565251E2) TLName() string            { return "starGiftAttributeModel" }
func (*ConstructorStarGiftAttributeModel_565251E2) isBoxedStarGiftAttribute() {}
func NewConstructorStarGiftAttributeModel_565251E2() *ConstructorStarGiftAttributeModel_565251E2 {
	return &ConstructorStarGiftAttributeModel_565251E2{}
}

type ConstructorStarGiftAttributeOriginalDetails_E0BFF26C struct {
	FFlags1       uint32
	FSenderId2    core.Value
	FRecipientId3 core.Value
	FDate4        int32
	FMessage5     core.Value
}

func (*ConstructorStarGiftAttributeOriginalDetails_E0BFF26C) TLID() uint32 { return 0xe0bff26c }
func (*ConstructorStarGiftAttributeOriginalDetails_E0BFF26C) TLName() string {
	return "starGiftAttributeOriginalDetails"
}
func (*ConstructorStarGiftAttributeOriginalDetails_E0BFF26C) isBoxedStarGiftAttribute() {}
func NewConstructorStarGiftAttributeOriginalDetails_E0BFF26C() *ConstructorStarGiftAttributeOriginalDetails_E0BFF26C {
	return &ConstructorStarGiftAttributeOriginalDetails_E0BFF26C{}
}

type ConstructorStarGiftAttributePattern_4E7085EA struct {
	FName1     core.String
	FDocument2 core.Value
	FRarity3   core.Value
}

func (*ConstructorStarGiftAttributePattern_4E7085EA) TLID() uint32 { return 0x4e7085ea }
func (*ConstructorStarGiftAttributePattern_4E7085EA) TLName() string {
	return "starGiftAttributePattern"
}
func (*ConstructorStarGiftAttributePattern_4E7085EA) isBoxedStarGiftAttribute() {}
func NewConstructorStarGiftAttributePattern_4E7085EA() *ConstructorStarGiftAttributePattern_4E7085EA {
	return &ConstructorStarGiftAttributePattern_4E7085EA{}
}

type ConstructorStarGiftCollection_9D6B13B0 struct {
	FFlags1        uint32
	FCollectionId2 int32
	FTitle3        core.String
	FIcon4         core.Value
	FGiftsCount5   int32
	FHash6         int64
}

func (*ConstructorStarGiftCollection_9D6B13B0) TLID() uint32               { return 0x9d6b13b0 }
func (*ConstructorStarGiftCollection_9D6B13B0) TLName() string             { return "starGiftCollection" }
func (*ConstructorStarGiftCollection_9D6B13B0) isBoxedStarGiftCollection() {}
func NewConstructorStarGiftCollection_9D6B13B0() *ConstructorStarGiftCollection_9D6B13B0 {
	return &ConstructorStarGiftCollection_9D6B13B0{}
}

type ConstructorStarGiftUnique_85F0A9CD struct {
	FFlags1                uint32
	FRequirePremium2       bool
	FResaleTonOnly3        bool
	FThemeAvailable4       bool
	FBurned5               bool
	FCrafted6              bool
	FId7                   int64
	FGiftId8               int64
	FTitle9                core.String
	FSlug10                core.String
	FNum11                 int32
	FOwnerId12             core.Value
	FOwnerName13           *core.String
	FOwnerAddress14        *core.String
	FAttributes15          []core.Value
	FAvailabilityIssued16  int32
	FAvailabilityTotal17   int32
	FGiftAddress18         *core.String
	FResellAmount19        *[]core.Value
	FReleasedBy20          core.Value
	FValueAmount21         *int64
	FValueCurrency22       *core.String
	FValueUsdAmount23      *int64
	FThemePeer24           core.Value
	FPeerColor25           core.Value
	FHostId26              core.Value
	FOfferMinStars27       *int32
	FCraftChancePermille28 *int32
}

func (*ConstructorStarGiftUnique_85F0A9CD) TLID() uint32     { return 0x85f0a9cd }
func (*ConstructorStarGiftUnique_85F0A9CD) TLName() string   { return "starGiftUnique" }
func (*ConstructorStarGiftUnique_85F0A9CD) isBoxedStarGift() {}
func NewConstructorStarGiftUnique_85F0A9CD() *ConstructorStarGiftUnique_85F0A9CD {
	return &ConstructorStarGiftUnique_85F0A9CD{}
}

type ConstructorStarGiftUpgradePrice_99EA331D struct {
	FDate1         int32
	FUpgradeStars2 int64
}

func (*ConstructorStarGiftUpgradePrice_99EA331D) TLID() uint32                 { return 0x99ea331d }
func (*ConstructorStarGiftUpgradePrice_99EA331D) TLName() string               { return "starGiftUpgradePrice" }
func (*ConstructorStarGiftUpgradePrice_99EA331D) isBoxedStarGiftUpgradePrice() {}
func NewConstructorStarGiftUpgradePrice_99EA331D() *ConstructorStarGiftUpgradePrice_99EA331D {
	return &ConstructorStarGiftUpgradePrice_99EA331D{}
}

type ConstructorStarRefProgram_DD0C66F2 struct {
	FFlags1               uint32
	FBotId2               int64
	FCommissionPermille3  int32
	FDurationMonths4      *int32
	FEndDate5             *int32
	FDailyRevenuePerUser6 core.Value
}

func (*ConstructorStarRefProgram_DD0C66F2) TLID() uint32           { return 0xdd0c66f2 }
func (*ConstructorStarRefProgram_DD0C66F2) TLName() string         { return "starRefProgram" }
func (*ConstructorStarRefProgram_DD0C66F2) isBoxedStarRefProgram() {}
func NewConstructorStarRefProgram_DD0C66F2() *ConstructorStarRefProgram_DD0C66F2 {
	return &ConstructorStarRefProgram_DD0C66F2{}
}

type ConstructorStarsAmount_BBB6B4A3 struct {
	FAmount1 int64
	FNanos2  int32
}

func (*ConstructorStarsAmount_BBB6B4A3) TLID() uint32        { return 0xbbb6b4a3 }
func (*ConstructorStarsAmount_BBB6B4A3) TLName() string      { return "starsAmount" }
func (*ConstructorStarsAmount_BBB6B4A3) isBoxedStarsAmount() {}
func NewConstructorStarsAmount_BBB6B4A3() *ConstructorStarsAmount_BBB6B4A3 {
	return &ConstructorStarsAmount_BBB6B4A3{}
}

type ConstructorStarsGiftOption_5E0589F1 struct {
	FFlags1        uint32
	FExtended2     bool
	FStars3        int64
	FStoreProduct4 *core.String
	FCurrency5     core.String
	FAmount6       int64
}

func (*ConstructorStarsGiftOption_5E0589F1) TLID() uint32            { return 0x5e0589f1 }
func (*ConstructorStarsGiftOption_5E0589F1) TLName() string          { return "starsGiftOption" }
func (*ConstructorStarsGiftOption_5E0589F1) isBoxedStarsGiftOption() {}
func NewConstructorStarsGiftOption_5E0589F1() *ConstructorStarsGiftOption_5E0589F1 {
	return &ConstructorStarsGiftOption_5E0589F1{}
}

type ConstructorStarsGiveawayOption_94CE852A struct {
	FFlags1        uint32
	FExtended2     bool
	FDefault3      bool
	FStars4        int64
	FYearlyBoosts5 int32
	FStoreProduct6 *core.String
	FCurrency7     core.String
	FAmount8       int64
	FWinners9      []core.Value
}

func (*ConstructorStarsGiveawayOption_94CE852A) TLID() uint32                { return 0x94ce852a }
func (*ConstructorStarsGiveawayOption_94CE852A) TLName() string              { return "starsGiveawayOption" }
func (*ConstructorStarsGiveawayOption_94CE852A) isBoxedStarsGiveawayOption() {}
func NewConstructorStarsGiveawayOption_94CE852A() *ConstructorStarsGiveawayOption_94CE852A {
	return &ConstructorStarsGiveawayOption_94CE852A{}
}

type ConstructorStarsGiveawayWinnersOption_54236209 struct {
	FFlags1        uint32
	FDefault2      bool
	FUsers3        int32
	FPerUserStars4 int64
}

func (*ConstructorStarsGiveawayWinnersOption_54236209) TLID() uint32 { return 0x54236209 }
func (*ConstructorStarsGiveawayWinnersOption_54236209) TLName() string {
	return "starsGiveawayWinnersOption"
}
func (*ConstructorStarsGiveawayWinnersOption_54236209) isBoxedStarsGiveawayWinnersOption() {}
func NewConstructorStarsGiveawayWinnersOption_54236209() *ConstructorStarsGiveawayWinnersOption_54236209 {
	return &ConstructorStarsGiveawayWinnersOption_54236209{}
}

type ConstructorStarsRating_1B0E4F07 struct {
	FFlags1             uint32
	FLevel2             int32
	FCurrentLevelStars3 int64
	FStars4             int64
	FNextLevelStars5    *int64
}

func (*ConstructorStarsRating_1B0E4F07) TLID() uint32        { return 0x1b0e4f07 }
func (*ConstructorStarsRating_1B0E4F07) TLName() string      { return "starsRating" }
func (*ConstructorStarsRating_1B0E4F07) isBoxedStarsRating() {}
func NewConstructorStarsRating_1B0E4F07() *ConstructorStarsRating_1B0E4F07 {
	return &ConstructorStarsRating_1B0E4F07{}
}

type ConstructorStarsRevenueStatus_FEBE5491 struct {
	FFlags1             uint32
	FWithdrawalEnabled2 bool
	FCurrentBalance3    core.Value
	FAvailableBalance4  core.Value
	FOverallRevenue5    core.Value
	FNextWithdrawalAt6  *int32
}

func (*ConstructorStarsRevenueStatus_FEBE5491) TLID() uint32               { return 0xfebe5491 }
func (*ConstructorStarsRevenueStatus_FEBE5491) TLName() string             { return "starsRevenueStatus" }
func (*ConstructorStarsRevenueStatus_FEBE5491) isBoxedStarsRevenueStatus() {}
func NewConstructorStarsRevenueStatus_FEBE5491() *ConstructorStarsRevenueStatus_FEBE5491 {
	return &ConstructorStarsRevenueStatus_FEBE5491{}
}

type ConstructorStarsSubscription_2E6EAB1A struct {
	FFlags1           uint32
	FCanceled2        bool
	FCanRefulfill3    bool
	FMissingBalance4  bool
	FBotCanceled5     bool
	FId6              core.String
	FPeer7            core.Value
	FUntilDate8       int32
	FPricing9         core.Value
	FChatInviteHash10 *core.String
	FTitle11          *core.String
	FPhoto12          core.Value
	FInvoiceSlug13    *core.String
}

func (*ConstructorStarsSubscription_2E6EAB1A) TLID() uint32              { return 0x2e6eab1a }
func (*ConstructorStarsSubscription_2E6EAB1A) TLName() string            { return "starsSubscription" }
func (*ConstructorStarsSubscription_2E6EAB1A) isBoxedStarsSubscription() {}
func NewConstructorStarsSubscription_2E6EAB1A() *ConstructorStarsSubscription_2E6EAB1A {
	return &ConstructorStarsSubscription_2E6EAB1A{}
}

type ConstructorStarsSubscriptionPricing_05416D58 struct {
	FPeriod1 int32
	FAmount2 int64
}

func (*ConstructorStarsSubscriptionPricing_05416D58) TLID() uint32 { return 0x05416d58 }
func (*ConstructorStarsSubscriptionPricing_05416D58) TLName() string {
	return "starsSubscriptionPricing"
}
func (*ConstructorStarsSubscriptionPricing_05416D58) isBoxedStarsSubscriptionPricing() {}
func NewConstructorStarsSubscriptionPricing_05416D58() *ConstructorStarsSubscriptionPricing_05416D58 {
	return &ConstructorStarsSubscriptionPricing_05416D58{}
}

type ConstructorStarsTonAmount_74AEE3E0 struct {
	FAmount1 int64
}

func (*ConstructorStarsTonAmount_74AEE3E0) TLID() uint32        { return 0x74aee3e0 }
func (*ConstructorStarsTonAmount_74AEE3E0) TLName() string      { return "starsTonAmount" }
func (*ConstructorStarsTonAmount_74AEE3E0) isBoxedStarsAmount() {}
func NewConstructorStarsTonAmount_74AEE3E0() *ConstructorStarsTonAmount_74AEE3E0 {
	return &ConstructorStarsTonAmount_74AEE3E0{}
}

type ConstructorStarsTopupOption_0BD915C0 struct {
	FFlags1        uint32
	FExtended2     bool
	FStars3        int64
	FStoreProduct4 *core.String
	FCurrency5     core.String
	FAmount6       int64
}

func (*ConstructorStarsTopupOption_0BD915C0) TLID() uint32             { return 0x0bd915c0 }
func (*ConstructorStarsTopupOption_0BD915C0) TLName() string           { return "starsTopupOption" }
func (*ConstructorStarsTopupOption_0BD915C0) isBoxedStarsTopupOption() {}
func NewConstructorStarsTopupOption_0BD915C0() *ConstructorStarsTopupOption_0BD915C0 {
	return &ConstructorStarsTopupOption_0BD915C0{}
}

type ConstructorStarsTransaction_13659EB0 struct {
	FFlags1                        uint32
	FRefund2                       bool
	FPending3                      bool
	FFailed4                       bool
	FGift5                         bool
	FReaction6                     bool
	FStargiftUpgrade7              bool
	FBusinessTransfer8             bool
	FStargiftResale9               bool
	FPostsSearch10                 bool
	FStargiftPrepaidUpgrade11      bool
	FStargiftDropOriginalDetails12 bool
	FPhonegroupMessage13           bool
	FStargiftAuctionBid14          bool
	FOffer15                       bool
	FId16                          core.String
	FAmount17                      core.Value
	FDate18                        int32
	FPeer19                        core.Value
	FTitle20                       *core.String
	FDescription21                 *core.String
	FPhoto22                       core.Value
	FTransactionDate23             *int32
	FTransactionUrl24              *core.String
	FBotPayload25                  *core.Bytes
	FMsgId26                       *int32
	FExtendedMedia27               *[]core.Value
	FSubscriptionPeriod28          *int32
	FGiveawayPostId29              *int32
	FStargift30                    core.Value
	FFloodskipNumber31             *int32
	FStarrefCommissionPermille32   *int32
	FStarrefPeer33                 core.Value
	FStarrefAmount34               core.Value
	FPaidMessages35                *int32
	FPremiumGiftMonths36           *int32
	FAdsProceedsFromDate37         *int32
	FAdsProceedsToDate38           *int32
}

func (*ConstructorStarsTransaction_13659EB0) TLID() uint32             { return 0x13659eb0 }
func (*ConstructorStarsTransaction_13659EB0) TLName() string           { return "starsTransaction" }
func (*ConstructorStarsTransaction_13659EB0) isBoxedStarsTransaction() {}
func NewConstructorStarsTransaction_13659EB0() *ConstructorStarsTransaction_13659EB0 {
	return &ConstructorStarsTransaction_13659EB0{}
}

type ConstructorStarsTransactionPeer_D80DA15D struct {
	FPeer1 core.Value
}

func (*ConstructorStarsTransactionPeer_D80DA15D) TLID() uint32                 { return 0xd80da15d }
func (*ConstructorStarsTransactionPeer_D80DA15D) TLName() string               { return "starsTransactionPeer" }
func (*ConstructorStarsTransactionPeer_D80DA15D) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeer_D80DA15D() *ConstructorStarsTransactionPeer_D80DA15D {
	return &ConstructorStarsTransactionPeer_D80DA15D{}
}

type ConstructorStarsTransactionPeerAPI_F9677AAD struct {
}

func (*ConstructorStarsTransactionPeerAPI_F9677AAD) TLID() uint32                 { return 0xf9677aad }
func (*ConstructorStarsTransactionPeerAPI_F9677AAD) TLName() string               { return "starsTransactionPeerAPI" }
func (*ConstructorStarsTransactionPeerAPI_F9677AAD) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeerAPI_F9677AAD() *ConstructorStarsTransactionPeerAPI_F9677AAD {
	return &ConstructorStarsTransactionPeerAPI_F9677AAD{}
}

type ConstructorStarsTransactionPeerAds_60682812 struct {
}

func (*ConstructorStarsTransactionPeerAds_60682812) TLID() uint32                 { return 0x60682812 }
func (*ConstructorStarsTransactionPeerAds_60682812) TLName() string               { return "starsTransactionPeerAds" }
func (*ConstructorStarsTransactionPeerAds_60682812) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeerAds_60682812() *ConstructorStarsTransactionPeerAds_60682812 {
	return &ConstructorStarsTransactionPeerAds_60682812{}
}

type ConstructorStarsTransactionPeerAppStore_B457B375 struct {
}

func (*ConstructorStarsTransactionPeerAppStore_B457B375) TLID() uint32 { return 0xb457b375 }
func (*ConstructorStarsTransactionPeerAppStore_B457B375) TLName() string {
	return "starsTransactionPeerAppStore"
}
func (*ConstructorStarsTransactionPeerAppStore_B457B375) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeerAppStore_B457B375() *ConstructorStarsTransactionPeerAppStore_B457B375 {
	return &ConstructorStarsTransactionPeerAppStore_B457B375{}
}

type ConstructorStarsTransactionPeerFragment_E92FD902 struct {
}

func (*ConstructorStarsTransactionPeerFragment_E92FD902) TLID() uint32 { return 0xe92fd902 }
func (*ConstructorStarsTransactionPeerFragment_E92FD902) TLName() string {
	return "starsTransactionPeerFragment"
}
func (*ConstructorStarsTransactionPeerFragment_E92FD902) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeerFragment_E92FD902() *ConstructorStarsTransactionPeerFragment_E92FD902 {
	return &ConstructorStarsTransactionPeerFragment_E92FD902{}
}

type ConstructorStarsTransactionPeerPlayMarket_7B560A0B struct {
}

func (*ConstructorStarsTransactionPeerPlayMarket_7B560A0B) TLID() uint32 { return 0x7b560a0b }
func (*ConstructorStarsTransactionPeerPlayMarket_7B560A0B) TLName() string {
	return "starsTransactionPeerPlayMarket"
}
func (*ConstructorStarsTransactionPeerPlayMarket_7B560A0B) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeerPlayMarket_7B560A0B() *ConstructorStarsTransactionPeerPlayMarket_7B560A0B {
	return &ConstructorStarsTransactionPeerPlayMarket_7B560A0B{}
}

type ConstructorStarsTransactionPeerPremiumBot_250DBAF8 struct {
}

func (*ConstructorStarsTransactionPeerPremiumBot_250DBAF8) TLID() uint32 { return 0x250dbaf8 }
func (*ConstructorStarsTransactionPeerPremiumBot_250DBAF8) TLName() string {
	return "starsTransactionPeerPremiumBot"
}
func (*ConstructorStarsTransactionPeerPremiumBot_250DBAF8) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeerPremiumBot_250DBAF8() *ConstructorStarsTransactionPeerPremiumBot_250DBAF8 {
	return &ConstructorStarsTransactionPeerPremiumBot_250DBAF8{}
}

type ConstructorStarsTransactionPeerUnsupported_95F2BFE4 struct {
}

func (*ConstructorStarsTransactionPeerUnsupported_95F2BFE4) TLID() uint32 { return 0x95f2bfe4 }
func (*ConstructorStarsTransactionPeerUnsupported_95F2BFE4) TLName() string {
	return "starsTransactionPeerUnsupported"
}
func (*ConstructorStarsTransactionPeerUnsupported_95F2BFE4) isBoxedStarsTransactionPeer() {}
func NewConstructorStarsTransactionPeerUnsupported_95F2BFE4() *ConstructorStarsTransactionPeerUnsupported_95F2BFE4 {
	return &ConstructorStarsTransactionPeerUnsupported_95F2BFE4{}
}

type ConstructorStoriesStealthMode_712E27FD struct {
	FFlags1             uint32
	FActiveUntilDate2   *int32
	FCooldownUntilDate3 *int32
}

func (*ConstructorStoriesStealthMode_712E27FD) TLID() uint32               { return 0x712e27fd }
func (*ConstructorStoriesStealthMode_712E27FD) TLName() string             { return "storiesStealthMode" }
func (*ConstructorStoriesStealthMode_712E27FD) isBoxedStoriesStealthMode() {}
func NewConstructorStoriesStealthMode_712E27FD() *ConstructorStoriesStealthMode_712E27FD {
	return &ConstructorStoriesStealthMode_712E27FD{}
}

type ConstructorStoryAlbum_9325705A struct {
	FFlags1     uint32
	FAlbumId2   int32
	FTitle3     core.String
	FIconPhoto4 core.Value
	FIconVideo5 core.Value
}

func (*ConstructorStoryAlbum_9325705A) TLID() uint32       { return 0x9325705a }
func (*ConstructorStoryAlbum_9325705A) TLName() string     { return "storyAlbum" }
func (*ConstructorStoryAlbum_9325705A) isBoxedStoryAlbum() {}
func NewConstructorStoryAlbum_9325705A() *ConstructorStoryAlbum_9325705A {
	return &ConstructorStoryAlbum_9325705A{}
}

type ConstructorStoryFwdHeader_B826E150 struct {
	FFlags1    uint32
	FModified2 bool
	FFrom3     core.Value
	FFromName4 *core.String
	FStoryId5  *int32
}

func (*ConstructorStoryFwdHeader_B826E150) TLID() uint32           { return 0xb826e150 }
func (*ConstructorStoryFwdHeader_B826E150) TLName() string         { return "storyFwdHeader" }
func (*ConstructorStoryFwdHeader_B826E150) isBoxedStoryFwdHeader() {}
func NewConstructorStoryFwdHeader_B826E150() *ConstructorStoryFwdHeader_B826E150 {
	return &ConstructorStoryFwdHeader_B826E150{}
}

type ConstructorStoryItem_16A4B93C struct {
	FFlags1            uint32
	FPinned2           bool
	FPublic3           bool
	FCloseFriends4     bool
	FMin5              bool
	FNoforwards6       bool
	FEdited7           bool
	FContacts8         bool
	FSelectedContacts9 bool
	FOut10             bool
	FId11              int32
	FDate12            int32
	FFromId13          core.Value
	FFwdFrom14         core.Value
	FExpireDate15      int32
	FCaption16         *core.String
	FEntities17        *[]core.Value
	FMedia18           core.Value
	FMediaAreas19      *[]core.Value
	FPrivacy20         *[]core.Value
	FViews21           core.Value
	FSentReaction22    core.Value
	FAlbums23          *[]int32
	FMusic24           core.Value
}

func (*ConstructorStoryItem_16A4B93C) TLID() uint32      { return 0x16a4b93c }
func (*ConstructorStoryItem_16A4B93C) TLName() string    { return "storyItem" }
func (*ConstructorStoryItem_16A4B93C) isBoxedStoryItem() {}
func NewConstructorStoryItem_16A4B93C() *ConstructorStoryItem_16A4B93C {
	return &ConstructorStoryItem_16A4B93C{}
}

type ConstructorStoryItemDeleted_51E6EE4F struct {
	FId1 int32
}

func (*ConstructorStoryItemDeleted_51E6EE4F) TLID() uint32      { return 0x51e6ee4f }
func (*ConstructorStoryItemDeleted_51E6EE4F) TLName() string    { return "storyItemDeleted" }
func (*ConstructorStoryItemDeleted_51E6EE4F) isBoxedStoryItem() {}
func NewConstructorStoryItemDeleted_51E6EE4F() *ConstructorStoryItemDeleted_51E6EE4F {
	return &ConstructorStoryItemDeleted_51E6EE4F{}
}

type ConstructorStoryItemSkipped_FFADC913 struct {
	FFlags1        uint32
	FCloseFriends2 bool
	FLive3         bool
	FId4           int32
	FDate5         int32
	FExpireDate6   int32
}

func (*ConstructorStoryItemSkipped_FFADC913) TLID() uint32      { return 0xffadc913 }
func (*ConstructorStoryItemSkipped_FFADC913) TLName() string    { return "storyItemSkipped" }
func (*ConstructorStoryItemSkipped_FFADC913) isBoxedStoryItem() {}
func NewConstructorStoryItemSkipped_FFADC913() *ConstructorStoryItemSkipped_FFADC913 {
	return &ConstructorStoryItemSkipped_FFADC913{}
}

type ConstructorStoryReaction_6090D6D5 struct {
	FPeerId1   core.Value
	FDate2     int32
	FReaction3 core.Value
}

func (*ConstructorStoryReaction_6090D6D5) TLID() uint32          { return 0x6090d6d5 }
func (*ConstructorStoryReaction_6090D6D5) TLName() string        { return "storyReaction" }
func (*ConstructorStoryReaction_6090D6D5) isBoxedStoryReaction() {}
func NewConstructorStoryReaction_6090D6D5() *ConstructorStoryReaction_6090D6D5 {
	return &ConstructorStoryReaction_6090D6D5{}
}

type ConstructorStoryReactionPublicForward_BBAB2643 struct {
	FMessage1 core.Value
}

func (*ConstructorStoryReactionPublicForward_BBAB2643) TLID() uint32 { return 0xbbab2643 }
func (*ConstructorStoryReactionPublicForward_BBAB2643) TLName() string {
	return "storyReactionPublicForward"
}
func (*ConstructorStoryReactionPublicForward_BBAB2643) isBoxedStoryReaction() {}
func NewConstructorStoryReactionPublicForward_BBAB2643() *ConstructorStoryReactionPublicForward_BBAB2643 {
	return &ConstructorStoryReactionPublicForward_BBAB2643{}
}

type ConstructorStoryReactionPublicRepost_CFCD0F13 struct {
	FPeerId1 core.Value
	FStory2  core.Value
}

func (*ConstructorStoryReactionPublicRepost_CFCD0F13) TLID() uint32 { return 0xcfcd0f13 }
func (*ConstructorStoryReactionPublicRepost_CFCD0F13) TLName() string {
	return "storyReactionPublicRepost"
}
func (*ConstructorStoryReactionPublicRepost_CFCD0F13) isBoxedStoryReaction() {}
func NewConstructorStoryReactionPublicRepost_CFCD0F13() *ConstructorStoryReactionPublicRepost_CFCD0F13 {
	return &ConstructorStoryReactionPublicRepost_CFCD0F13{}
}

type ConstructorStoryView_B0BDEAC5 struct {
	FFlags1                uint32
	FBlocked2              bool
	FBlockedMyStoriesFrom3 bool
	FUserId4               int64
	FDate5                 int32
	FReaction6             core.Value
}

func (*ConstructorStoryView_B0BDEAC5) TLID() uint32      { return 0xb0bdeac5 }
func (*ConstructorStoryView_B0BDEAC5) TLName() string    { return "storyView" }
func (*ConstructorStoryView_B0BDEAC5) isBoxedStoryView() {}
func NewConstructorStoryView_B0BDEAC5() *ConstructorStoryView_B0BDEAC5 {
	return &ConstructorStoryView_B0BDEAC5{}
}

type ConstructorStoryViewPublicForward_9083670B struct {
	FFlags1                uint32
	FBlocked2              bool
	FBlockedMyStoriesFrom3 bool
	FMessage4              core.Value
}

func (*ConstructorStoryViewPublicForward_9083670B) TLID() uint32      { return 0x9083670b }
func (*ConstructorStoryViewPublicForward_9083670B) TLName() string    { return "storyViewPublicForward" }
func (*ConstructorStoryViewPublicForward_9083670B) isBoxedStoryView() {}
func NewConstructorStoryViewPublicForward_9083670B() *ConstructorStoryViewPublicForward_9083670B {
	return &ConstructorStoryViewPublicForward_9083670B{}
}

type ConstructorStoryViewPublicRepost_BD74CF49 struct {
	FFlags1                uint32
	FBlocked2              bool
	FBlockedMyStoriesFrom3 bool
	FPeerId4               core.Value
	FStory5                core.Value
}

func (*ConstructorStoryViewPublicRepost_BD74CF49) TLID() uint32      { return 0xbd74cf49 }
func (*ConstructorStoryViewPublicRepost_BD74CF49) TLName() string    { return "storyViewPublicRepost" }
func (*ConstructorStoryViewPublicRepost_BD74CF49) isBoxedStoryView() {}
func NewConstructorStoryViewPublicRepost_BD74CF49() *ConstructorStoryViewPublicRepost_BD74CF49 {
	return &ConstructorStoryViewPublicRepost_BD74CF49{}
}

type ConstructorSuggestedPost_0E8E37E5 struct {
	FFlags1        uint32
	FAccepted2     bool
	FRejected3     bool
	FPrice4        core.Value
	FScheduleDate5 *int32
}

func (*ConstructorSuggestedPost_0E8E37E5) TLID() uint32          { return 0x0e8e37e5 }
func (*ConstructorSuggestedPost_0E8E37E5) TLName() string        { return "suggestedPost" }
func (*ConstructorSuggestedPost_0E8E37E5) isBoxedSuggestedPost() {}
func NewConstructorSuggestedPost_0E8E37E5() *ConstructorSuggestedPost_0E8E37E5 {
	return &ConstructorSuggestedPost_0E8E37E5{}
}

type ConstructorTimezone_FF9289F5 struct {
	FId1        core.String
	FName2      core.String
	FUtcOffset3 int32
}

func (*ConstructorTimezone_FF9289F5) TLID() uint32     { return 0xff9289f5 }
func (*ConstructorTimezone_FF9289F5) TLName() string   { return "timezone" }
func (*ConstructorTimezone_FF9289F5) isBoxedTimezone() {}
func NewConstructorTimezone_FF9289F5() *ConstructorTimezone_FF9289F5 {
	return &ConstructorTimezone_FF9289F5{}
}

type ConstructorTodoCompletion_221BB5E4 struct {
	FId1          int32
	FCompletedBy2 core.Value
	FDate3        int32
}

func (*ConstructorTodoCompletion_221BB5E4) TLID() uint32           { return 0x221bb5e4 }
func (*ConstructorTodoCompletion_221BB5E4) TLName() string         { return "todoCompletion" }
func (*ConstructorTodoCompletion_221BB5E4) isBoxedTodoCompletion() {}
func NewConstructorTodoCompletion_221BB5E4() *ConstructorTodoCompletion_221BB5E4 {
	return &ConstructorTodoCompletion_221BB5E4{}
}

type ConstructorTodoItem_CBA9A52F struct {
	FId1    int32
	FTitle2 core.Value
}

func (*ConstructorTodoItem_CBA9A52F) TLID() uint32     { return 0xcba9a52f }
func (*ConstructorTodoItem_CBA9A52F) TLName() string   { return "todoItem" }
func (*ConstructorTodoItem_CBA9A52F) isBoxedTodoItem() {}
func NewConstructorTodoItem_CBA9A52F() *ConstructorTodoItem_CBA9A52F {
	return &ConstructorTodoItem_CBA9A52F{}
}

type ConstructorTodoList_49B92A26 struct {
	FFlags1             uint32
	FOthersCanAppend2   bool
	FOthersCanComplete3 bool
	FTitle4             core.Value
	FList5              []core.Value
}

func (*ConstructorTodoList_49B92A26) TLID() uint32     { return 0x49b92a26 }
func (*ConstructorTodoList_49B92A26) TLName() string   { return "todoList" }
func (*ConstructorTodoList_49B92A26) isBoxedTodoList() {}
func NewConstructorTodoList_49B92A26() *ConstructorTodoList_49B92A26 {
	return &ConstructorTodoList_49B92A26{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "availableEffect", Constructor: 0x93c3e27e, Result: "AvailableEffect", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "premium_required", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "id", Type: "long", Flag: -1, Index: 2}, {Name: "emoticon", Type: "string", Flag: -1, Index: 3}, {Name: "static_icon_id", Type: "flags.0?long", Flag: 0, Index: 4}, {Name: "effect_sticker_id", Type: "long", Flag: -1, Index: 5}, {Name: "effect_animation_id", Type: "flags.1?long", Flag: 1, Index: 6}}}, func() core.Value { return &ConstructorAvailableEffect_93C3E27E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "birthday", Constructor: 0x6c8e1e06, Result: "Birthday", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "day", Type: "int", Flag: -1, Index: 1}, {Name: "month", Type: "int", Flag: -1, Index: 2}, {Name: "year", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorBirthday_6C8E1E06{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "boost", Constructor: 0x4b3e14d6, Result: "Boost", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "gift", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "giveaway", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "unclaimed", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "id", Type: "string", Flag: -1, Index: 4}, {Name: "user_id", Type: "flags.0?long", Flag: 0, Index: 5}, {Name: "giveaway_msg_id", Type: "flags.2?int", Flag: 2, Index: 6}, {Name: "date", Type: "int", Flag: -1, Index: 7}, {Name: "expires", Type: "int", Flag: -1, Index: 8}, {Name: "used_gift_slug", Type: "flags.4?string", Flag: 4, Index: 9}, {Name: "multiplier", Type: "flags.5?int", Flag: 5, Index: 10}, {Name: "stars", Type: "flags.6?long", Flag: 6, Index: 11}}}, func() core.Value { return &ConstructorBoost_4B3E14D6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botAppSettings", Constructor: 0xc99b1950, Result: "BotAppSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "placeholder_path", Type: "flags.0?bytes", Flag: 0, Index: 1}, {Name: "background_color", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "background_dark_color", Type: "flags.2?int", Flag: 2, Index: 3}, {Name: "header_color", Type: "flags.3?int", Flag: 3, Index: 4}, {Name: "header_dark_color", Type: "flags.4?int", Flag: 4, Index: 5}}}, func() core.Value { return &ConstructorBotAppSettings_C99B1950{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botBusinessConnection", Constructor: 0x8f34b2f5, Result: "BotBusinessConnection", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "disabled", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "connection_id", Type: "string", Flag: -1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}, {Name: "dc_id", Type: "int", Flag: -1, Index: 4}, {Name: "date", Type: "int", Flag: -1, Index: 5}, {Name: "rights", Type: "flags.2?BusinessBotRights", Flag: 2, Index: 6}}}, func() core.Value { return &ConstructorBotBusinessConnection_8F34B2F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botPreviewMedia", Constructor: 0x23e91ba3, Result: "BotPreviewMedia", Function: false, Fields: []core.Field{{Name: "date", Type: "int", Flag: -1, Index: 0}, {Name: "media", Type: "MessageMedia", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorBotPreviewMedia_23E91BA3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botVerification", Constructor: 0xf72e0ed9, Result: "BotVerification", Function: false, Fields: []core.Field{{Name: "bot_id", Type: "long", Flag: -1, Index: 0}, {Name: "icon", Type: "long", Flag: -1, Index: 1}, {Name: "description", Type: "TextWithEntities", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorBotVerification_F72E0ED9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "botVerifierSettings", Constructor: 0xa12aefff, Result: "BotVerifierSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_modify_custom_description", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "icon", Type: "long", Flag: -1, Index: 2}, {Name: "company", Type: "string", Flag: -1, Index: 3}, {Name: "custom_description", Type: "flags.0?TextWithEntities", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorBotVerifierSettings_A12AEFFF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessAwayMessage", Constructor: 0xef156a5c, Result: "BusinessAwayMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "offline_only", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "shortcut_id", Type: "int", Flag: -1, Index: 2}, {Name: "schedule", Type: "BusinessAwayMessageSchedule", Flag: -1, Index: 3}, {Name: "recipients", Type: "BusinessRecipients", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorBusinessAwayMessage_EF156A5C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessAwayMessageScheduleAlways", Constructor: 0xc9b9e2b9, Result: "BusinessAwayMessageSchedule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBusinessAwayMessageScheduleAlways_C9B9E2B9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessAwayMessageScheduleCustom", Constructor: 0xcc4d9ecc, Result: "BusinessAwayMessageSchedule", Function: false, Fields: []core.Field{{Name: "start_date", Type: "int", Flag: -1, Index: 0}, {Name: "end_date", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorBusinessAwayMessageScheduleCustom_CC4D9ECC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessAwayMessageScheduleOutsideWorkHours", Constructor: 0xc3f2f501, Result: "BusinessAwayMessageSchedule", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorBusinessAwayMessageScheduleOutsideWorkHours_C3F2F501{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessBotRecipients", Constructor: 0xb88cf373, Result: "BusinessBotRecipients", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "existing_chats", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "new_chats", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "contacts", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "non_contacts", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "exclude_selected", Type: "flags.5?true", Flag: 5, Index: 5}, {Name: "users", Type: "flags.4?Vector<long>", Flag: 4, Index: 6}, {Name: "exclude_users", Type: "flags.6?Vector<long>", Flag: 6, Index: 7}}}, func() core.Value { return &ConstructorBusinessBotRecipients_B88CF373{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessBotRights", Constructor: 0xa0624cf7, Result: "BusinessBotRights", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reply", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "read_messages", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "delete_sent_messages", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "delete_received_messages", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "edit_name", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "edit_bio", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "edit_profile_photo", Type: "flags.6?true", Flag: 6, Index: 7}, {Name: "edit_username", Type: "flags.7?true", Flag: 7, Index: 8}, {Name: "view_gifts", Type: "flags.8?true", Flag: 8, Index: 9}, {Name: "sell_gifts", Type: "flags.9?true", Flag: 9, Index: 10}, {Name: "change_gift_settings", Type: "flags.10?true", Flag: 10, Index: 11}, {Name: "transfer_and_upgrade_gifts", Type: "flags.11?true", Flag: 11, Index: 12}, {Name: "transfer_stars", Type: "flags.12?true", Flag: 12, Index: 13}, {Name: "manage_stories", Type: "flags.13?true", Flag: 13, Index: 14}}}, func() core.Value { return &ConstructorBusinessBotRights_A0624CF7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessChatLink", Constructor: 0xb4ae666f, Result: "BusinessChatLink", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "link", Type: "string", Flag: -1, Index: 1}, {Name: "message", Type: "string", Flag: -1, Index: 2}, {Name: "entities", Type: "flags.0?Vector<MessageEntity>", Flag: 0, Index: 3}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "views", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorBusinessChatLink_B4AE666F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessGreetingMessage", Constructor: 0xe519abab, Result: "BusinessGreetingMessage", Function: false, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}, {Name: "recipients", Type: "BusinessRecipients", Flag: -1, Index: 1}, {Name: "no_activity_days", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorBusinessGreetingMessage_E519ABAB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessIntro", Constructor: 0x5a0a066d, Result: "BusinessIntro", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "description", Type: "string", Flag: -1, Index: 2}, {Name: "sticker", Type: "flags.0?Document", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorBusinessIntro_5A0A066D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessLocation", Constructor: 0xac5c1af7, Result: "BusinessLocation", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "geo_point", Type: "flags.0?GeoPoint", Flag: 0, Index: 1}, {Name: "address", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorBusinessLocation_AC5C1AF7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessRecipients", Constructor: 0x21108ff7, Result: "BusinessRecipients", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "existing_chats", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "new_chats", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "contacts", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "non_contacts", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "exclude_selected", Type: "flags.5?true", Flag: 5, Index: 5}, {Name: "users", Type: "flags.4?Vector<long>", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorBusinessRecipients_21108FF7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessWeeklyOpen", Constructor: 0x120b1ab9, Result: "BusinessWeeklyOpen", Function: false, Fields: []core.Field{{Name: "start_minute", Type: "int", Flag: -1, Index: 0}, {Name: "end_minute", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorBusinessWeeklyOpen_120B1AB9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "businessWorkHours", Constructor: 0x8c92b098, Result: "BusinessWorkHours", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "open_now", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "timezone_id", Type: "string", Flag: -1, Index: 2}, {Name: "weekly_open", Type: "Vector<BusinessWeeklyOpen>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorBusinessWorkHours_8C92B098{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "connectedBot", Constructor: 0x033ed001, Result: "ConnectedBot", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "bot_id", Type: "long", Flag: -1, Index: 1}, {Name: "recipients", Type: "BusinessBotRecipients", Flag: -1, Index: 2}, {Name: "rights", Type: "BusinessBotRights", Flag: -1, Index: 3}, {Name: "device", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "date", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "location", Type: "flags.2?string", Flag: 2, Index: 6}}}, func() core.Value { return &ConstructorConnectedBot_033ED001{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "connectedBotStarRef", Constructor: 0x19a13f71, Result: "ConnectedBotStarRef", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoked", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "url", Type: "string", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "bot_id", Type: "long", Flag: -1, Index: 4}, {Name: "commission_permille", Type: "int", Flag: -1, Index: 5}, {Name: "duration_months", Type: "flags.0?int", Flag: 0, Index: 6}, {Name: "participants", Type: "long", Flag: -1, Index: 7}, {Name: "revenue", Type: "long", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorConnectedBotStarRef_19A13F71{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contactBirthday", Constructor: 0x1d998733, Result: "ContactBirthday", Function: false, Fields: []core.Field{{Name: "contact_id", Type: "long", Flag: -1, Index: 0}, {Name: "birthday", Type: "Birthday", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorContactBirthday_1D998733{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "disallowedGiftsSettings", Constructor: 0x71f276c4, Result: "DisallowedGiftsSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "disallow_unlimited_stargifts", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "disallow_limited_stargifts", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "disallow_unique_stargifts", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "disallow_premium_gifts", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "disallow_stargifts_from_channels", Type: "flags.4?true", Flag: 4, Index: 5}}}, func() core.Value { return &ConstructorDisallowedGiftsSettings_71F276C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "exportedStoryLink", Constructor: 0x3fc9053b, Result: "ExportedStoryLink", Function: false, Fields: []core.Field{{Name: "link", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorExportedStoryLink_3FC9053B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "factCheck", Constructor: 0xb89bfccf, Result: "FactCheck", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "need_check", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "country", Type: "flags.1?string", Flag: 1, Index: 2}, {Name: "text", Type: "flags.1?TextWithEntities", Flag: 1, Index: 3}, {Name: "hash", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorFactCheck_B89BFCCF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "foundStory", Constructor: 0xe87acbc0, Result: "FoundStory", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "story", Type: "StoryItem", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorFoundStory_E87ACBC0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "geoPointAddress", Constructor: 0xde4c5d93, Result: "GeoPointAddress", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "country_iso2", Type: "string", Flag: -1, Index: 1}, {Name: "state", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "city", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "street", Type: "flags.2?string", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorGeoPointAddress_DE4C5D93{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "groupCallDonor", Constructor: 0xee430c85, Result: "GroupCallDonor", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "top", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "my", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer_id", Type: "flags.3?Peer", Flag: 3, Index: 3}, {Name: "stars", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorGroupCallDonor_EE430C85{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "groupCallMessage", Constructor: 0x1a8afc7e, Result: "GroupCallMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "from_admin", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "from_id", Type: "Peer", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "message", Type: "TextWithEntities", Flag: -1, Index: 5}, {Name: "paid_message_stars", Type: "flags.0?long", Flag: 0, Index: 6}}}, func() core.Value { return &ConstructorGroupCallMessage_1A8AFC7E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBusinessAwayMessage", Constructor: 0x832175e0, Result: "InputBusinessAwayMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "offline_only", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "shortcut_id", Type: "int", Flag: -1, Index: 2}, {Name: "schedule", Type: "BusinessAwayMessageSchedule", Flag: -1, Index: 3}, {Name: "recipients", Type: "InputBusinessRecipients", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorInputBusinessAwayMessage_832175E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBusinessBotRecipients", Constructor: 0xc4e5921e, Result: "InputBusinessBotRecipients", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "existing_chats", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "new_chats", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "contacts", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "non_contacts", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "exclude_selected", Type: "flags.5?true", Flag: 5, Index: 5}, {Name: "users", Type: "flags.4?Vector<InputUser>", Flag: 4, Index: 6}, {Name: "exclude_users", Type: "flags.6?Vector<InputUser>", Flag: 6, Index: 7}}}, func() core.Value { return &ConstructorInputBusinessBotRecipients_C4E5921E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBusinessChatLink", Constructor: 0x11679fa7, Result: "InputBusinessChatLink", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "message", Type: "string", Flag: -1, Index: 1}, {Name: "entities", Type: "flags.0?Vector<MessageEntity>", Flag: 0, Index: 2}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 3}}}, func() core.Value { return &ConstructorInputBusinessChatLink_11679FA7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBusinessGreetingMessage", Constructor: 0x0194cb3b, Result: "InputBusinessGreetingMessage", Function: false, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}, {Name: "recipients", Type: "InputBusinessRecipients", Flag: -1, Index: 1}, {Name: "no_activity_days", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputBusinessGreetingMessage_0194CB3B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBusinessIntro", Constructor: 0x09c469cd, Result: "InputBusinessIntro", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "description", Type: "string", Flag: -1, Index: 2}, {Name: "sticker", Type: "flags.0?InputDocument", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorInputBusinessIntro_09C469CD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputBusinessRecipients", Constructor: 0x6f8b32aa, Result: "InputBusinessRecipients", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "existing_chats", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "new_chats", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "contacts", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "non_contacts", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "exclude_selected", Type: "flags.5?true", Flag: 5, Index: 5}, {Name: "users", Type: "flags.4?Vector<InputUser>", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorInputBusinessRecipients_6F8B32AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChatTheme", Constructor: 0xc93de95c, Result: "InputChatTheme", Function: false, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputChatTheme_C93DE95C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChatThemeEmpty", Constructor: 0x83268483, Result: "InputChatTheme", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputChatThemeEmpty_83268483{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputChatThemeUniqueGift", Constructor: 0x87e5dfe4, Result: "InputChatTheme", Function: false, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputChatThemeUniqueGift_87E5DFE4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputCollectiblePhone", Constructor: 0xa2e214a4, Result: "InputCollectible", Function: false, Fields: []core.Field{{Name: "phone", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputCollectiblePhone_A2E214A4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputCollectibleUsername", Constructor: 0xe39460a9, Result: "InputCollectible", Function: false, Fields: []core.Field{{Name: "username", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputCollectibleUsername_E39460A9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaAreaChannelPost", Constructor: 0x2271f2bf, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "channel", Type: "InputChannel", Flag: -1, Index: 1}, {Name: "msg_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputMediaAreaChannelPost_2271F2BF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMediaAreaVenue", Constructor: 0xb282217f, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "result_id", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputMediaAreaVenue_B282217F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerColorCollectible", Constructor: 0xb8ea86a9, Result: "PeerColor", Function: false, Fields: []core.Field{{Name: "collectible_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputPeerColorCollectible_B8EA86A9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputQuickReplyShortcut", Constructor: 0x24596d41, Result: "InputQuickReplyShortcut", Function: false, Fields: []core.Field{{Name: "shortcut", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputQuickReplyShortcut_24596D41{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputQuickReplyShortcutId", Constructor: 0x01190cf1, Result: "InputQuickReplyShortcut", Function: false, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputQuickReplyShortcutId_01190CF1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReplyToEphemeralMessage", Constructor: 0x4119b95e, Result: "InputReplyTo", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputReplyToEphemeralMessage_4119B95E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReplyToMessage", Constructor: 0x75c1ad70, Result: "InputReplyTo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reply_to_msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "reply_to_peer_id", Type: "flags.1?InputPeer", Flag: 1, Index: 3}, {Name: "quote_text", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "quote_entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 5}, {Name: "quote_offset", Type: "flags.4?int", Flag: 4, Index: 6}, {Name: "monoforum_peer_id", Type: "flags.5?InputPeer", Flag: 5, Index: 7}, {Name: "todo_item_id", Type: "flags.6?int", Flag: 6, Index: 8}, {Name: "poll_option", Type: "flags.7?bytes", Flag: 7, Index: 9}, {Name: "quote_rich", Type: "flags.8?Vector<RichText>", Flag: 8, Index: 10}}}, func() core.Value { return &ConstructorInputReplyToMessage_75C1AD70{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReplyToMonoForum", Constructor: 0x69d66c45, Result: "InputReplyTo", Function: false, Fields: []core.Field{{Name: "monoforum_peer_id", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputReplyToMonoForum_69D66C45{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReplyToStory", Constructor: 0x5881323a, Result: "InputReplyTo", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "story_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputReplyToStory_5881323A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSavedStarGiftChat", Constructor: 0xf101aa7f, Result: "InputSavedStarGift", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "saved_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputSavedStarGiftChat_F101AA7F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSavedStarGiftSlug", Constructor: 0x2085c238, Result: "InputSavedStarGift", Function: false, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputSavedStarGiftSlug_2085C238{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputSavedStarGiftUser", Constructor: 0x69279795, Result: "InputSavedStarGift", Function: false, Fields: []core.Field{{Name: "msg_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputSavedStarGiftUser_69279795{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputStarsTransaction", Constructor: 0x206ae6d1, Result: "InputStarsTransaction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "refund", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorInputStarsTransaction_206AE6D1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaChannelPost", Constructor: 0x770416af, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "channel_id", Type: "long", Flag: -1, Index: 1}, {Name: "msg_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMediaAreaChannelPost_770416AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaCoordinates", Constructor: 0xcfc9e002, Result: "MediaAreaCoordinates", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "x", Type: "double", Flag: -1, Index: 1}, {Name: "y", Type: "double", Flag: -1, Index: 2}, {Name: "w", Type: "double", Flag: -1, Index: 3}, {Name: "h", Type: "double", Flag: -1, Index: 4}, {Name: "rotation", Type: "double", Flag: -1, Index: 5}, {Name: "radius", Type: "flags.0?double", Flag: 0, Index: 6}}}, func() core.Value { return &ConstructorMediaAreaCoordinates_CFC9E002{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaGeoPoint", Constructor: 0xcad5452d, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 1}, {Name: "geo", Type: "GeoPoint", Flag: -1, Index: 2}, {Name: "address", Type: "flags.0?GeoPointAddress", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorMediaAreaGeoPoint_CAD5452D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaStarGift", Constructor: 0x5787686d, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "slug", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMediaAreaStarGift_5787686D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaSuggestedReaction", Constructor: 0x14455871, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "flipped", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 3}, {Name: "reaction", Type: "Reaction", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorMediaAreaSuggestedReaction_14455871{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaUrl", Constructor: 0x37381085, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "url", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMediaAreaUrl_37381085{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaVenue", Constructor: 0xbe82db9c, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "geo", Type: "GeoPoint", Flag: -1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "address", Type: "string", Flag: -1, Index: 3}, {Name: "provider", Type: "string", Flag: -1, Index: 4}, {Name: "venue_id", Type: "string", Flag: -1, Index: 5}, {Name: "venue_type", Type: "string", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorMediaAreaVenue_BE82DB9C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "mediaAreaWeather", Constructor: 0x49a6549c, Result: "MediaArea", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "emoji", Type: "string", Flag: -1, Index: 1}, {Name: "temperature_c", Type: "double", Flag: -1, Index: 2}, {Name: "color", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMediaAreaWeather_49A6549C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageReactor", Constructor: 0x4ba3a95a, Result: "MessageReactor", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "top", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "my", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "anonymous", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "peer_id", Type: "flags.3?Peer", Flag: 3, Index: 4}, {Name: "count", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorMessageReactor_4BA3A95A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageReportOption", Constructor: 0x7903e3d9, Result: "MessageReportOption", Function: false, Fields: []core.Field{{Name: "text", Type: "string", Flag: -1, Index: 0}, {Name: "option", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageReportOption_7903E3D9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "missingInvitee", Constructor: 0x628c9224, Result: "MissingInvitee", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "premium_would_allow_invite", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "premium_required_for_pm", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMissingInvitee_628C9224{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "monoForumDialog", Constructor: 0x64407ea7, Result: "SavedDialog", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unread_mark", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "nopaid_messages_exception", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "peer", Type: "Peer", Flag: -1, Index: 3}, {Name: "top_message", Type: "int", Flag: -1, Index: 4}, {Name: "read_inbox_max_id", Type: "int", Flag: -1, Index: 5}, {Name: "read_outbox_max_id", Type: "int", Flag: -1, Index: 6}, {Name: "unread_count", Type: "int", Flag: -1, Index: 7}, {Name: "unread_reactions_count", Type: "int", Flag: -1, Index: 8}, {Name: "draft", Type: "flags.1?DraftMessage", Flag: 1, Index: 9}}}, func() core.Value { return &ConstructorMonoForumDialog_64407EA7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "myBoost", Constructor: 0xc448415c, Result: "MyBoost", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "slot", Type: "int", Flag: -1, Index: 1}, {Name: "peer", Type: "flags.0?Peer", Flag: 0, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "expires", Type: "int", Flag: -1, Index: 4}, {Name: "cooldown_until_date", Type: "flags.1?int", Flag: 1, Index: 5}}}, func() core.Value { return &ConstructorMyBoost_C448415C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "outboxReadDate", Constructor: 0x3bb842ac, Result: "OutboxReadDate", Function: false, Fields: []core.Field{{Name: "date", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorOutboxReadDate_3BB842AC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "paidReactionPrivacyAnonymous", Constructor: 0x1f0c1ad9, Result: "PaidReactionPrivacy", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPaidReactionPrivacyAnonymous_1F0C1AD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "paidReactionPrivacyDefault", Constructor: 0x206ad49e, Result: "PaidReactionPrivacy", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPaidReactionPrivacyDefault_206AD49E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "paidReactionPrivacyPeer", Constructor: 0xdc6cfcf0, Result: "PaidReactionPrivacy", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaidReactionPrivacyPeer_DC6CFCF0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerColor", Constructor: 0xb54b5acf, Result: "PeerColor", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "color", Type: "flags.0?int", Flag: 0, Index: 1}, {Name: "background_emoji_id", Type: "flags.1?long", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorPeerColor_B54B5ACF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerColorCollectible", Constructor: 0xb9c0639a, Result: "PeerColor", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "collectible_id", Type: "long", Flag: -1, Index: 1}, {Name: "gift_emoji_id", Type: "long", Flag: -1, Index: 2}, {Name: "background_emoji_id", Type: "long", Flag: -1, Index: 3}, {Name: "accent_color", Type: "int", Flag: -1, Index: 4}, {Name: "colors", Type: "Vector<int>", Flag: -1, Index: 5}, {Name: "dark_accent_color", Type: "flags.0?int", Flag: 0, Index: 6}, {Name: "dark_colors", Type: "flags.1?Vector<int>", Flag: 1, Index: 7}}}, func() core.Value { return &ConstructorPeerColorCollectible_B9C0639A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerStories", Constructor: 0x9a35e999, Result: "PeerStories", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "max_read_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "stories", Type: "Vector<StoryItem>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPeerStories_9A35E999{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "pendingSuggestion", Constructor: 0xe7e82e12, Result: "PendingSuggestion", Function: false, Fields: []core.Field{{Name: "suggestion", Type: "string", Flag: -1, Index: 0}, {Name: "title", Type: "TextWithEntities", Flag: -1, Index: 1}, {Name: "description", Type: "TextWithEntities", Flag: -1, Index: 2}, {Name: "url", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPendingSuggestion_E7E82E12{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "postInteractionCountersMessage", Constructor: 0xe7058e7f, Result: "PostInteractionCounters", Function: false, Fields: []core.Field{{Name: "msg_id", Type: "int", Flag: -1, Index: 0}, {Name: "views", Type: "int", Flag: -1, Index: 1}, {Name: "forwards", Type: "int", Flag: -1, Index: 2}, {Name: "reactions", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPostInteractionCountersMessage_E7058E7F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "postInteractionCountersStory", Constructor: 0x8a480e27, Result: "PostInteractionCounters", Function: false, Fields: []core.Field{{Name: "story_id", Type: "int", Flag: -1, Index: 0}, {Name: "views", Type: "int", Flag: -1, Index: 1}, {Name: "forwards", Type: "int", Flag: -1, Index: 2}, {Name: "reactions", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPostInteractionCountersStory_8A480E27{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premiumGiftCodeOption", Constructor: 0x257e962b, Result: "PremiumGiftCodeOption", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "users", Type: "int", Flag: -1, Index: 1}, {Name: "months", Type: "int", Flag: -1, Index: 2}, {Name: "store_product", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "store_quantity", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "currency", Type: "string", Flag: -1, Index: 5}, {Name: "amount", Type: "long", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorPremiumGiftCodeOption_257E962B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "prepaidGiveaway", Constructor: 0xb2539d54, Result: "PrepaidGiveaway", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "months", Type: "int", Flag: -1, Index: 1}, {Name: "quantity", Type: "int", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPrepaidGiveaway_B2539D54{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "prepaidStarsGiveaway", Constructor: 0x9a9d77e0, Result: "PrepaidGiveaway", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "stars", Type: "long", Flag: -1, Index: 1}, {Name: "quantity", Type: "int", Flag: -1, Index: 2}, {Name: "boosts", Type: "int", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorPrepaidStarsGiveaway_9A9D77E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabFiles", Constructor: 0xab339c00, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabFiles_AB339C00{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabGifs", Constructor: 0xa2c0f695, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabGifs_A2C0F695{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabGifts", Constructor: 0x4d4bd46a, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabGifts_4D4BD46A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabLinks", Constructor: 0xd3656499, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabLinks_D3656499{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabMedia", Constructor: 0x72c64955, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabMedia_72C64955{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabMusic", Constructor: 0x9f27d26e, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabMusic_9F27D26E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabPosts", Constructor: 0xb98cd696, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabPosts_B98CD696{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "profileTabVoice", Constructor: 0xe477092e, Result: "ProfileTab", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorProfileTabVoice_E477092E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "publicForwardMessage", Constructor: 0x01f2bf4a, Result: "PublicForward", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPublicForwardMessage_01F2BF4A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "publicForwardStory", Constructor: 0xedf3add0, Result: "PublicForward", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "story", Type: "StoryItem", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPublicForwardStory_EDF3ADD0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "quickReply", Constructor: 0x0697102b, Result: "QuickReply", Function: false, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}, {Name: "shortcut", Type: "string", Flag: -1, Index: 1}, {Name: "top_message", Type: "int", Flag: -1, Index: 2}, {Name: "count", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorQuickReply_0697102B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "reactionNotificationsFromAll", Constructor: 0x4b9e22a0, Result: "ReactionNotificationsFrom", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorReactionNotificationsFromAll_4B9E22A0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "reactionNotificationsFromContacts", Constructor: 0xbac3a61a, Result: "ReactionNotificationsFrom", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorReactionNotificationsFromContacts_BAC3A61A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "reactionsNotifySettings", Constructor: 0x71e4ea58, Result: "ReactionsNotifySettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "messages_notify_from", Type: "flags.0?ReactionNotificationsFrom", Flag: 0, Index: 1}, {Name: "stories_notify_from", Type: "flags.1?ReactionNotificationsFrom", Flag: 1, Index: 2}, {Name: "poll_votes_notify_from", Type: "flags.2?ReactionNotificationsFrom", Flag: 2, Index: 3}, {Name: "sound", Type: "NotificationSound", Flag: -1, Index: 4}, {Name: "show_previews", Type: "Bool", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorReactionsNotifySettings_71E4EA58{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "reportResultAddComment", Constructor: 0x6f09ac31, Result: "ReportResult", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "optional", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "option", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorReportResultAddComment_6F09AC31{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "reportResultChooseOption", Constructor: 0xf0e4e0b6, Result: "ReportResult", Function: false, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}, {Name: "options", Type: "Vector<MessageReportOption>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorReportResultChooseOption_F0E4E0B6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "reportResultReported", Constructor: 0x8db33c4b, Result: "ReportResult", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorReportResultReported_8DB33C4B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "requestedPeerChannel", Constructor: 0x8ba403e4, Result: "RequestedPeer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel_id", Type: "long", Flag: -1, Index: 1}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "username", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "photo", Type: "flags.2?Photo", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorRequestedPeerChannel_8BA403E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "requestedPeerChat", Constructor: 0x7307544f, Result: "RequestedPeer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "chat_id", Type: "long", Flag: -1, Index: 1}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "photo", Type: "flags.2?Photo", Flag: 2, Index: 3}}}, func() core.Value { return &ConstructorRequestedPeerChat_7307544F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "requestedPeerUser", Constructor: 0xd62ff46a, Result: "RequestedPeer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "first_name", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "last_name", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "username", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "photo", Type: "flags.2?Photo", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorRequestedPeerUser_D62FF46A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "requirementToContactEmpty", Constructor: 0x050a9839, Result: "RequirementToContact", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorRequirementToContactEmpty_050A9839{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "requirementToContactPaidMessages", Constructor: 0xb4f67e93, Result: "RequirementToContact", Function: false, Fields: []core.Field{{Name: "stars_amount", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorRequirementToContactPaidMessages_B4F67E93{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "requirementToContactPremium", Constructor: 0xe581e4e9, Result: "RequirementToContact", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorRequirementToContactPremium_E581E4E9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "savedDialog", Constructor: 0xbd87cb6c, Result: "SavedDialog", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "top_message", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorSavedDialog_BD87CB6C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "savedReactionTag", Constructor: 0xcb6ff828, Result: "SavedReactionTag", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reaction", Type: "Reaction", Flag: -1, Index: 1}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "count", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorSavedReactionTag_CB6FF828{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "savedStarGift", Constructor: 0x41df43fc, Result: "SavedStarGift", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "name_hidden", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "unsaved", Type: "flags.5?true", Flag: 5, Index: 2}, {Name: "refunded", Type: "flags.9?true", Flag: 9, Index: 3}, {Name: "can_upgrade", Type: "flags.10?true", Flag: 10, Index: 4}, {Name: "pinned_to_top", Type: "flags.12?true", Flag: 12, Index: 5}, {Name: "upgrade_separate", Type: "flags.17?true", Flag: 17, Index: 6}, {Name: "from_id", Type: "flags.1?Peer", Flag: 1, Index: 7}, {Name: "date", Type: "int", Flag: -1, Index: 8}, {Name: "gift", Type: "StarGift", Flag: -1, Index: 9}, {Name: "message", Type: "flags.2?TextWithEntities", Flag: 2, Index: 10}, {Name: "msg_id", Type: "flags.3?int", Flag: 3, Index: 11}, {Name: "saved_id", Type: "flags.11?long", Flag: 11, Index: 12}, {Name: "convert_stars", Type: "flags.4?long", Flag: 4, Index: 13}, {Name: "upgrade_stars", Type: "flags.6?long", Flag: 6, Index: 14}, {Name: "can_export_at", Type: "flags.7?int", Flag: 7, Index: 15}, {Name: "transfer_stars", Type: "flags.8?long", Flag: 8, Index: 16}, {Name: "can_transfer_at", Type: "flags.13?int", Flag: 13, Index: 17}, {Name: "can_resell_at", Type: "flags.14?int", Flag: 14, Index: 18}, {Name: "collection_id", Type: "flags.15?Vector<int>", Flag: 15, Index: 19}, {Name: "prepaid_upgrade_hash", Type: "flags.16?string", Flag: 16, Index: 20}, {Name: "drop_original_details_stars", Type: "flags.18?long", Flag: 18, Index: 21}, {Name: "gift_num", Type: "flags.19?int", Flag: 19, Index: 22}, {Name: "can_craft_at", Type: "flags.20?int", Flag: 20, Index: 23}}}, func() core.Value { return &ConstructorSavedStarGift_41DF43FC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "searchPostsFlood", Constructor: 0x3e0b5b6a, Result: "SearchPostsFlood", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_is_free", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "total_daily", Type: "int", Flag: -1, Index: 2}, {Name: "remains", Type: "int", Flag: -1, Index: 3}, {Name: "wait_till", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "stars_amount", Type: "long", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorSearchPostsFlood_3E0B5B6A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsJob", Constructor: 0xe6a1eeb8, Result: "SmsJob", Function: false, Fields: []core.Field{{Name: "job_id", Type: "string", Flag: -1, Index: 0}, {Name: "phone_number", Type: "string", Flag: -1, Index: 1}, {Name: "text", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorSmsJob_E6A1EEB8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sponsoredMessageReportOption", Constructor: 0x430d3150, Result: "SponsoredMessageReportOption", Function: false, Fields: []core.Field{{Name: "text", Type: "string", Flag: -1, Index: 0}, {Name: "option", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorSponsoredMessageReportOption_430D3150{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "sponsoredPeer", Constructor: 0xc69708d3, Result: "SponsoredPeer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "random_id", Type: "bytes", Flag: -1, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "sponsor_info", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "additional_info", Type: "flags.1?string", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorSponsoredPeer_C69708D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGift", Constructor: 0x313a9547, Result: "StarGift", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "limited", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "sold_out", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "birthday", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "require_premium", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "limited_per_user", Type: "flags.8?true", Flag: 8, Index: 5}, {Name: "peer_color_available", Type: "flags.10?true", Flag: 10, Index: 6}, {Name: "auction", Type: "flags.11?true", Flag: 11, Index: 7}, {Name: "id", Type: "long", Flag: -1, Index: 8}, {Name: "sticker", Type: "Document", Flag: -1, Index: 9}, {Name: "stars", Type: "long", Flag: -1, Index: 10}, {Name: "availability_remains", Type: "flags.0?int", Flag: 0, Index: 11}, {Name: "availability_total", Type: "flags.0?int", Flag: 0, Index: 12}, {Name: "availability_resale", Type: "flags.4?long", Flag: 4, Index: 13}, {Name: "convert_stars", Type: "long", Flag: -1, Index: 14}, {Name: "first_sale_date", Type: "flags.1?int", Flag: 1, Index: 15}, {Name: "last_sale_date", Type: "flags.1?int", Flag: 1, Index: 16}, {Name: "upgrade_stars", Type: "flags.3?long", Flag: 3, Index: 17}, {Name: "resell_min_stars", Type: "flags.4?long", Flag: 4, Index: 18}, {Name: "title", Type: "flags.5?string", Flag: 5, Index: 19}, {Name: "released_by", Type: "flags.6?Peer", Flag: 6, Index: 20}, {Name: "per_user_total", Type: "flags.8?int", Flag: 8, Index: 21}, {Name: "per_user_remains", Type: "flags.8?int", Flag: 8, Index: 22}, {Name: "locked_until_date", Type: "flags.9?int", Flag: 9, Index: 23}, {Name: "auction_slug", Type: "flags.11?string", Flag: 11, Index: 24}, {Name: "gifts_per_round", Type: "flags.11?int", Flag: 11, Index: 25}, {Name: "auction_start_date", Type: "flags.11?int", Flag: 11, Index: 26}, {Name: "upgrade_variants", Type: "flags.12?int", Flag: 12, Index: 27}, {Name: "background", Type: "flags.13?StarGiftBackground", Flag: 13, Index: 28}}}, func() core.Value { return &ConstructorStarGift_313A9547{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributeBackdrop", Constructor: 0x9f2504e4, Result: "StarGiftAttribute", Function: false, Fields: []core.Field{{Name: "name", Type: "string", Flag: -1, Index: 0}, {Name: "backdrop_id", Type: "int", Flag: -1, Index: 1}, {Name: "center_color", Type: "int", Flag: -1, Index: 2}, {Name: "edge_color", Type: "int", Flag: -1, Index: 3}, {Name: "pattern_color", Type: "int", Flag: -1, Index: 4}, {Name: "text_color", Type: "int", Flag: -1, Index: 5}, {Name: "rarity", Type: "StarGiftAttributeRarity", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorStarGiftAttributeBackdrop_9F2504E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributeCounter", Constructor: 0x2eb1b658, Result: "StarGiftAttributeCounter", Function: false, Fields: []core.Field{{Name: "attribute", Type: "StarGiftAttributeId", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStarGiftAttributeCounter_2EB1B658{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributeIdBackdrop", Constructor: 0x1f01c757, Result: "StarGiftAttributeId", Function: false, Fields: []core.Field{{Name: "backdrop_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStarGiftAttributeIdBackdrop_1F01C757{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributeIdModel", Constructor: 0x48aaae3c, Result: "StarGiftAttributeId", Function: false, Fields: []core.Field{{Name: "document_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStarGiftAttributeIdModel_48AAAE3C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributeIdPattern", Constructor: 0x4a162433, Result: "StarGiftAttributeId", Function: false, Fields: []core.Field{{Name: "document_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStarGiftAttributeIdPattern_4A162433{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributeModel", Constructor: 0x565251e2, Result: "StarGiftAttribute", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "crafted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "name", Type: "string", Flag: -1, Index: 2}, {Name: "document", Type: "Document", Flag: -1, Index: 3}, {Name: "rarity", Type: "StarGiftAttributeRarity", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorStarGiftAttributeModel_565251E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributeOriginalDetails", Constructor: 0xe0bff26c, Result: "StarGiftAttribute", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "sender_id", Type: "flags.0?Peer", Flag: 0, Index: 1}, {Name: "recipient_id", Type: "Peer", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "message", Type: "flags.1?TextWithEntities", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorStarGiftAttributeOriginalDetails_E0BFF26C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftAttributePattern", Constructor: 0x4e7085ea, Result: "StarGiftAttribute", Function: false, Fields: []core.Field{{Name: "name", Type: "string", Flag: -1, Index: 0}, {Name: "document", Type: "Document", Flag: -1, Index: 1}, {Name: "rarity", Type: "StarGiftAttributeRarity", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorStarGiftAttributePattern_4E7085EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftCollection", Constructor: 0x9d6b13b0, Result: "StarGiftCollection", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "collection_id", Type: "int", Flag: -1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "icon", Type: "flags.0?Document", Flag: 0, Index: 3}, {Name: "gifts_count", Type: "int", Flag: -1, Index: 4}, {Name: "hash", Type: "long", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorStarGiftCollection_9D6B13B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftUnique", Constructor: 0x85f0a9cd, Result: "StarGift", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "require_premium", Type: "flags.6?true", Flag: 6, Index: 1}, {Name: "resale_ton_only", Type: "flags.7?true", Flag: 7, Index: 2}, {Name: "theme_available", Type: "flags.9?true", Flag: 9, Index: 3}, {Name: "burned", Type: "flags.14?true", Flag: 14, Index: 4}, {Name: "crafted", Type: "flags.15?true", Flag: 15, Index: 5}, {Name: "id", Type: "long", Flag: -1, Index: 6}, {Name: "gift_id", Type: "long", Flag: -1, Index: 7}, {Name: "title", Type: "string", Flag: -1, Index: 8}, {Name: "slug", Type: "string", Flag: -1, Index: 9}, {Name: "num", Type: "int", Flag: -1, Index: 10}, {Name: "owner_id", Type: "flags.0?Peer", Flag: 0, Index: 11}, {Name: "owner_name", Type: "flags.1?string", Flag: 1, Index: 12}, {Name: "owner_address", Type: "flags.2?string", Flag: 2, Index: 13}, {Name: "attributes", Type: "Vector<StarGiftAttribute>", Flag: -1, Index: 14}, {Name: "availability_issued", Type: "int", Flag: -1, Index: 15}, {Name: "availability_total", Type: "int", Flag: -1, Index: 16}, {Name: "gift_address", Type: "flags.3?string", Flag: 3, Index: 17}, {Name: "resell_amount", Type: "flags.4?Vector<StarsAmount>", Flag: 4, Index: 18}, {Name: "released_by", Type: "flags.5?Peer", Flag: 5, Index: 19}, {Name: "value_amount", Type: "flags.8?long", Flag: 8, Index: 20}, {Name: "value_currency", Type: "flags.8?string", Flag: 8, Index: 21}, {Name: "value_usd_amount", Type: "flags.8?long", Flag: 8, Index: 22}, {Name: "theme_peer", Type: "flags.10?Peer", Flag: 10, Index: 23}, {Name: "peer_color", Type: "flags.11?PeerColor", Flag: 11, Index: 24}, {Name: "host_id", Type: "flags.12?Peer", Flag: 12, Index: 25}, {Name: "offer_min_stars", Type: "flags.13?int", Flag: 13, Index: 26}, {Name: "craft_chance_permille", Type: "flags.16?int", Flag: 16, Index: 27}}}, func() core.Value { return &ConstructorStarGiftUnique_85F0A9CD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starGiftUpgradePrice", Constructor: 0x99ea331d, Result: "StarGiftUpgradePrice", Function: false, Fields: []core.Field{{Name: "date", Type: "int", Flag: -1, Index: 0}, {Name: "upgrade_stars", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStarGiftUpgradePrice_99EA331D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starRefProgram", Constructor: 0xdd0c66f2, Result: "StarRefProgram", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "bot_id", Type: "long", Flag: -1, Index: 1}, {Name: "commission_permille", Type: "int", Flag: -1, Index: 2}, {Name: "duration_months", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "end_date", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "daily_revenue_per_user", Type: "flags.2?StarsAmount", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorStarRefProgram_DD0C66F2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsAmount", Constructor: 0xbbb6b4a3, Result: "StarsAmount", Function: false, Fields: []core.Field{{Name: "amount", Type: "long", Flag: -1, Index: 0}, {Name: "nanos", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStarsAmount_BBB6B4A3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsGiftOption", Constructor: 0x5e0589f1, Result: "StarsGiftOption", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "extended", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "stars", Type: "long", Flag: -1, Index: 2}, {Name: "store_product", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "currency", Type: "string", Flag: -1, Index: 4}, {Name: "amount", Type: "long", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorStarsGiftOption_5E0589F1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsGiveawayOption", Constructor: 0x94ce852a, Result: "StarsGiveawayOption", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "extended", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "default", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "stars", Type: "long", Flag: -1, Index: 3}, {Name: "yearly_boosts", Type: "int", Flag: -1, Index: 4}, {Name: "store_product", Type: "flags.2?string", Flag: 2, Index: 5}, {Name: "currency", Type: "string", Flag: -1, Index: 6}, {Name: "amount", Type: "long", Flag: -1, Index: 7}, {Name: "winners", Type: "Vector<StarsGiveawayWinnersOption>", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorStarsGiveawayOption_94CE852A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsGiveawayWinnersOption", Constructor: 0x54236209, Result: "StarsGiveawayWinnersOption", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "default", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "users", Type: "int", Flag: -1, Index: 2}, {Name: "per_user_stars", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorStarsGiveawayWinnersOption_54236209{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsRating", Constructor: 0x1b0e4f07, Result: "StarsRating", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "level", Type: "int", Flag: -1, Index: 1}, {Name: "current_level_stars", Type: "long", Flag: -1, Index: 2}, {Name: "stars", Type: "long", Flag: -1, Index: 3}, {Name: "next_level_stars", Type: "flags.0?long", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorStarsRating_1B0E4F07{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsRevenueStatus", Constructor: 0xfebe5491, Result: "StarsRevenueStatus", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "withdrawal_enabled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "current_balance", Type: "StarsAmount", Flag: -1, Index: 2}, {Name: "available_balance", Type: "StarsAmount", Flag: -1, Index: 3}, {Name: "overall_revenue", Type: "StarsAmount", Flag: -1, Index: 4}, {Name: "next_withdrawal_at", Type: "flags.1?int", Flag: 1, Index: 5}}}, func() core.Value { return &ConstructorStarsRevenueStatus_FEBE5491{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsSubscription", Constructor: 0x2e6eab1a, Result: "StarsSubscription", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "canceled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "can_refulfill", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "missing_balance", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "bot_canceled", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "id", Type: "string", Flag: -1, Index: 5}, {Name: "peer", Type: "Peer", Flag: -1, Index: 6}, {Name: "until_date", Type: "int", Flag: -1, Index: 7}, {Name: "pricing", Type: "StarsSubscriptionPricing", Flag: -1, Index: 8}, {Name: "chat_invite_hash", Type: "flags.3?string", Flag: 3, Index: 9}, {Name: "title", Type: "flags.4?string", Flag: 4, Index: 10}, {Name: "photo", Type: "flags.5?WebDocument", Flag: 5, Index: 11}, {Name: "invoice_slug", Type: "flags.6?string", Flag: 6, Index: 12}}}, func() core.Value { return &ConstructorStarsSubscription_2E6EAB1A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsSubscriptionPricing", Constructor: 0x05416d58, Result: "StarsSubscriptionPricing", Function: false, Fields: []core.Field{{Name: "period", Type: "int", Flag: -1, Index: 0}, {Name: "amount", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStarsSubscriptionPricing_05416D58{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTonAmount", Constructor: 0x74aee3e0, Result: "StarsAmount", Function: false, Fields: []core.Field{{Name: "amount", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStarsTonAmount_74AEE3E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTopupOption", Constructor: 0x0bd915c0, Result: "StarsTopupOption", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "extended", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "stars", Type: "long", Flag: -1, Index: 2}, {Name: "store_product", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "currency", Type: "string", Flag: -1, Index: 4}, {Name: "amount", Type: "long", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorStarsTopupOption_0BD915C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransaction", Constructor: 0x13659eb0, Result: "StarsTransaction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "refund", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "pending", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "failed", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "gift", Type: "flags.10?true", Flag: 10, Index: 4}, {Name: "reaction", Type: "flags.11?true", Flag: 11, Index: 5}, {Name: "stargift_upgrade", Type: "flags.18?true", Flag: 18, Index: 6}, {Name: "business_transfer", Type: "flags.21?true", Flag: 21, Index: 7}, {Name: "stargift_resale", Type: "flags.22?true", Flag: 22, Index: 8}, {Name: "posts_search", Type: "flags.24?true", Flag: 24, Index: 9}, {Name: "stargift_prepaid_upgrade", Type: "flags.25?true", Flag: 25, Index: 10}, {Name: "stargift_drop_original_details", Type: "flags.26?true", Flag: 26, Index: 11}, {Name: "phonegroup_message", Type: "flags.27?true", Flag: 27, Index: 12}, {Name: "stargift_auction_bid", Type: "flags.28?true", Flag: 28, Index: 13}, {Name: "offer", Type: "flags.29?true", Flag: 29, Index: 14}, {Name: "id", Type: "string", Flag: -1, Index: 15}, {Name: "amount", Type: "StarsAmount", Flag: -1, Index: 16}, {Name: "date", Type: "int", Flag: -1, Index: 17}, {Name: "peer", Type: "StarsTransactionPeer", Flag: -1, Index: 18}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 19}, {Name: "description", Type: "flags.1?string", Flag: 1, Index: 20}, {Name: "photo", Type: "flags.2?WebDocument", Flag: 2, Index: 21}, {Name: "transaction_date", Type: "flags.5?int", Flag: 5, Index: 22}, {Name: "transaction_url", Type: "flags.5?string", Flag: 5, Index: 23}, {Name: "bot_payload", Type: "flags.7?bytes", Flag: 7, Index: 24}, {Name: "msg_id", Type: "flags.8?int", Flag: 8, Index: 25}, {Name: "extended_media", Type: "flags.9?Vector<MessageMedia>", Flag: 9, Index: 26}, {Name: "subscription_period", Type: "flags.12?int", Flag: 12, Index: 27}, {Name: "giveaway_post_id", Type: "flags.13?int", Flag: 13, Index: 28}, {Name: "stargift", Type: "flags.14?StarGift", Flag: 14, Index: 29}, {Name: "floodskip_number", Type: "flags.15?int", Flag: 15, Index: 30}, {Name: "starref_commission_permille", Type: "flags.16?int", Flag: 16, Index: 31}, {Name: "starref_peer", Type: "flags.17?Peer", Flag: 17, Index: 32}, {Name: "starref_amount", Type: "flags.17?StarsAmount", Flag: 17, Index: 33}, {Name: "paid_messages", Type: "flags.19?int", Flag: 19, Index: 34}, {Name: "premium_gift_months", Type: "flags.20?int", Flag: 20, Index: 35}, {Name: "ads_proceeds_from_date", Type: "flags.23?int", Flag: 23, Index: 36}, {Name: "ads_proceeds_to_date", Type: "flags.23?int", Flag: 23, Index: 37}}}, func() core.Value { return &ConstructorStarsTransaction_13659EB0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeer", Constructor: 0xd80da15d, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStarsTransactionPeer_D80DA15D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeerAPI", Constructor: 0xf9677aad, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStarsTransactionPeerAPI_F9677AAD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeerAds", Constructor: 0x60682812, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStarsTransactionPeerAds_60682812{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeerAppStore", Constructor: 0xb457b375, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStarsTransactionPeerAppStore_B457B375{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeerFragment", Constructor: 0xe92fd902, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStarsTransactionPeerFragment_E92FD902{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeerPlayMarket", Constructor: 0x7b560a0b, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStarsTransactionPeerPlayMarket_7B560A0B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeerPremiumBot", Constructor: 0x250dbaf8, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStarsTransactionPeerPremiumBot_250DBAF8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "starsTransactionPeerUnsupported", Constructor: 0x95f2bfe4, Result: "StarsTransactionPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStarsTransactionPeerUnsupported_95F2BFE4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storiesStealthMode", Constructor: 0x712e27fd, Result: "StoriesStealthMode", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "active_until_date", Type: "flags.0?int", Flag: 0, Index: 1}, {Name: "cooldown_until_date", Type: "flags.1?int", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorStoriesStealthMode_712E27FD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyAlbum", Constructor: 0x9325705a, Result: "StoryAlbum", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "album_id", Type: "int", Flag: -1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "icon_photo", Type: "flags.0?Photo", Flag: 0, Index: 3}, {Name: "icon_video", Type: "flags.1?Document", Flag: 1, Index: 4}}}, func() core.Value { return &ConstructorStoryAlbum_9325705A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyFwdHeader", Constructor: 0xb826e150, Result: "StoryFwdHeader", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "modified", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "from", Type: "flags.0?Peer", Flag: 0, Index: 2}, {Name: "from_name", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "story_id", Type: "flags.2?int", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorStoryFwdHeader_B826E150{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyItem", Constructor: 0x16a4b93c, Result: "StoryItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "public", Type: "flags.7?true", Flag: 7, Index: 2}, {Name: "close_friends", Type: "flags.8?true", Flag: 8, Index: 3}, {Name: "min", Type: "flags.9?true", Flag: 9, Index: 4}, {Name: "noforwards", Type: "flags.10?true", Flag: 10, Index: 5}, {Name: "edited", Type: "flags.11?true", Flag: 11, Index: 6}, {Name: "contacts", Type: "flags.12?true", Flag: 12, Index: 7}, {Name: "selected_contacts", Type: "flags.13?true", Flag: 13, Index: 8}, {Name: "out", Type: "flags.16?true", Flag: 16, Index: 9}, {Name: "id", Type: "int", Flag: -1, Index: 10}, {Name: "date", Type: "int", Flag: -1, Index: 11}, {Name: "from_id", Type: "flags.18?Peer", Flag: 18, Index: 12}, {Name: "fwd_from", Type: "flags.17?StoryFwdHeader", Flag: 17, Index: 13}, {Name: "expire_date", Type: "int", Flag: -1, Index: 14}, {Name: "caption", Type: "flags.0?string", Flag: 0, Index: 15}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 16}, {Name: "media", Type: "MessageMedia", Flag: -1, Index: 17}, {Name: "media_areas", Type: "flags.14?Vector<MediaArea>", Flag: 14, Index: 18}, {Name: "privacy", Type: "flags.2?Vector<PrivacyRule>", Flag: 2, Index: 19}, {Name: "views", Type: "flags.3?StoryViews", Flag: 3, Index: 20}, {Name: "sent_reaction", Type: "flags.15?Reaction", Flag: 15, Index: 21}, {Name: "albums", Type: "flags.19?Vector<int>", Flag: 19, Index: 22}, {Name: "music", Type: "flags.20?Document", Flag: 20, Index: 23}}}, func() core.Value { return &ConstructorStoryItem_16A4B93C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyItemDeleted", Constructor: 0x51e6ee4f, Result: "StoryItem", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStoryItemDeleted_51E6EE4F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyItemSkipped", Constructor: 0xffadc913, Result: "StoryItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "close_friends", Type: "flags.8?true", Flag: 8, Index: 1}, {Name: "live", Type: "flags.9?true", Flag: 9, Index: 2}, {Name: "id", Type: "int", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "expire_date", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorStoryItemSkipped_FFADC913{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyReaction", Constructor: 0x6090d6d5, Result: "StoryReaction", Function: false, Fields: []core.Field{{Name: "peer_id", Type: "Peer", Flag: -1, Index: 0}, {Name: "date", Type: "int", Flag: -1, Index: 1}, {Name: "reaction", Type: "Reaction", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorStoryReaction_6090D6D5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyReactionPublicForward", Constructor: 0xbbab2643, Result: "StoryReaction", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStoryReactionPublicForward_BBAB2643{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyReactionPublicRepost", Constructor: 0xcfcd0f13, Result: "StoryReaction", Function: false, Fields: []core.Field{{Name: "peer_id", Type: "Peer", Flag: -1, Index: 0}, {Name: "story", Type: "StoryItem", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStoryReactionPublicRepost_CFCD0F13{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyView", Constructor: 0xb0bdeac5, Result: "StoryView", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "blocked", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "blocked_my_stories_from", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "user_id", Type: "long", Flag: -1, Index: 3}, {Name: "date", Type: "int", Flag: -1, Index: 4}, {Name: "reaction", Type: "flags.2?Reaction", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorStoryView_B0BDEAC5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyViewPublicForward", Constructor: 0x9083670b, Result: "StoryView", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "blocked", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "blocked_my_stories_from", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "message", Type: "Message", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorStoryViewPublicForward_9083670B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storyViewPublicRepost", Constructor: 0xbd74cf49, Result: "StoryView", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "blocked", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "blocked_my_stories_from", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer_id", Type: "Peer", Flag: -1, Index: 3}, {Name: "story", Type: "StoryItem", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorStoryViewPublicRepost_BD74CF49{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "suggestedPost", Constructor: 0x0e8e37e5, Result: "SuggestedPost", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "accepted", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "rejected", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "price", Type: "flags.3?StarsAmount", Flag: 3, Index: 3}, {Name: "schedule_date", Type: "flags.0?int", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorSuggestedPost_0E8E37E5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "timezone", Constructor: 0xff9289f5, Result: "Timezone", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "name", Type: "string", Flag: -1, Index: 1}, {Name: "utc_offset", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorTimezone_FF9289F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "todoCompletion", Constructor: 0x221bb5e4, Result: "TodoCompletion", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "completed_by", Type: "Peer", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorTodoCompletion_221BB5E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "todoItem", Constructor: 0xcba9a52f, Result: "TodoItem", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "title", Type: "TextWithEntities", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorTodoItem_CBA9A52F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "todoList", Constructor: 0x49b92a26, Result: "TodoList", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "others_can_append", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "others_can_complete", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "title", Type: "TextWithEntities", Flag: -1, Index: 3}, {Name: "list", Type: "Vector<TodoItem>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorTodoList_49B92A26{} }); err != nil {
		return err
	}
	return nil
}
