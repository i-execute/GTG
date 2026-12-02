package messages01

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedMessagesMyStickers interface {
	core.Value
	isBoxedMessagesMyStickers()
}
type BoxedMessagesPeerDialogs interface {
	core.Value
	isBoxedMessagesPeerDialogs()
}
type BoxedMessagesPeerSettings interface {
	core.Value
	isBoxedMessagesPeerSettings()
}
type BoxedMessagesPreparedInlineMessage interface {
	core.Value
	isBoxedMessagesPreparedInlineMessage()
}
type BoxedMessagesQuickReplies interface {
	core.Value
	isBoxedMessagesQuickReplies()
}
type BoxedMessagesReactions interface {
	core.Value
	isBoxedMessagesReactions()
}
type BoxedMessagesRecentStickers interface {
	core.Value
	isBoxedMessagesRecentStickers()
}
type BoxedMessagesSavedDialogs interface {
	core.Value
	isBoxedMessagesSavedDialogs()
}
type BoxedMessagesSavedGifs interface {
	core.Value
	isBoxedMessagesSavedGifs()
}
type BoxedMessagesSavedReactionTags interface {
	core.Value
	isBoxedMessagesSavedReactionTags()
}
type BoxedMessagesSearchCounter interface {
	core.Value
	isBoxedMessagesSearchCounter()
}
type BoxedMessagesSearchResultsCalendar interface {
	core.Value
	isBoxedMessagesSearchResultsCalendar()
}
type BoxedMessagesSearchResultsPositions interface {
	core.Value
	isBoxedMessagesSearchResultsPositions()
}
type BoxedMessagesSentEncryptedMessage interface {
	core.Value
	isBoxedMessagesSentEncryptedMessage()
}
type BoxedMessagesSponsoredMessages interface {
	core.Value
	isBoxedMessagesSponsoredMessages()
}
type BoxedMessagesStickerSet interface {
	core.Value
	isBoxedMessagesStickerSet()
}
type BoxedMessagesStickerSetInstallResult interface {
	core.Value
	isBoxedMessagesStickerSetInstallResult()
}
type BoxedMessagesStickers interface {
	core.Value
	isBoxedMessagesStickers()
}
type BoxedMessagesTranscribedAudio interface {
	core.Value
	isBoxedMessagesTranscribedAudio()
}
type BoxedMessagesTranslatedRichMessage interface {
	core.Value
	isBoxedMessagesTranslatedRichMessage()
}
type BoxedMessagesTranslatedText interface {
	core.Value
	isBoxedMessagesTranslatedText()
}
type BoxedMessagesVotesList interface {
	core.Value
	isBoxedMessagesVotesList()
}
type BoxedMessagesWebPage interface {
	core.Value
	isBoxedMessagesWebPage()
}
type BoxedMessagesWebPagePreview interface {
	core.Value
	isBoxedMessagesWebPagePreview()
}
type BoxedMessagesWidgetPublicData interface {
	core.Value
	isBoxedMessagesWidgetPublicData()
}

type ConstructorMessagesMyStickers_FAFF629D struct {
	FCount1 int32
	FSets2  []core.Value
}

func (*ConstructorMessagesMyStickers_FAFF629D) TLID() uint32               { return 0xfaff629d }
func (*ConstructorMessagesMyStickers_FAFF629D) TLName() string             { return "messages.myStickers" }
func (*ConstructorMessagesMyStickers_FAFF629D) isBoxedMessagesMyStickers() {}
func NewConstructorMessagesMyStickers_FAFF629D() *ConstructorMessagesMyStickers_FAFF629D {
	return &ConstructorMessagesMyStickers_FAFF629D{}
}

type ConstructorMessagesPeerDialogs_3371C354 struct {
	FDialogs1  []core.Value
	FMessages2 []core.Value
	FChats3    []core.Value
	FUsers4    []core.Value
	FState5    core.Value
}

func (*ConstructorMessagesPeerDialogs_3371C354) TLID() uint32                { return 0x3371c354 }
func (*ConstructorMessagesPeerDialogs_3371C354) TLName() string              { return "messages.peerDialogs" }
func (*ConstructorMessagesPeerDialogs_3371C354) isBoxedMessagesPeerDialogs() {}
func NewConstructorMessagesPeerDialogs_3371C354() *ConstructorMessagesPeerDialogs_3371C354 {
	return &ConstructorMessagesPeerDialogs_3371C354{}
}

type ConstructorMessagesPeerSettings_6880B94D struct {
	FSettings1 core.Value
	FChats2    []core.Value
	FUsers3    []core.Value
}

func (*ConstructorMessagesPeerSettings_6880B94D) TLID() uint32                 { return 0x6880b94d }
func (*ConstructorMessagesPeerSettings_6880B94D) TLName() string               { return "messages.peerSettings" }
func (*ConstructorMessagesPeerSettings_6880B94D) isBoxedMessagesPeerSettings() {}
func NewConstructorMessagesPeerSettings_6880B94D() *ConstructorMessagesPeerSettings_6880B94D {
	return &ConstructorMessagesPeerSettings_6880B94D{}
}

type ConstructorMessagesPreparedInlineMessage_FF57708D struct {
	FQueryId1   int64
	FResult2    core.Value
	FPeerTypes3 []core.Value
	FCacheTime4 int32
	FUsers5     []core.Value
}

func (*ConstructorMessagesPreparedInlineMessage_FF57708D) TLID() uint32 { return 0xff57708d }
func (*ConstructorMessagesPreparedInlineMessage_FF57708D) TLName() string {
	return "messages.preparedInlineMessage"
}
func (*ConstructorMessagesPreparedInlineMessage_FF57708D) isBoxedMessagesPreparedInlineMessage() {}
func NewConstructorMessagesPreparedInlineMessage_FF57708D() *ConstructorMessagesPreparedInlineMessage_FF57708D {
	return &ConstructorMessagesPreparedInlineMessage_FF57708D{}
}

type MethodMessagesProlongWebView_B0D81A83 struct {
	FFlags1   uint32
	FSilent2  bool
	FPeer3    core.Value
	FBot4     core.Value
	FQueryId5 int64
	FReplyTo6 core.Value
	FSendAs7  core.Value
}

func (*MethodMessagesProlongWebView_B0D81A83) TLID() uint32   { return 0xb0d81a83 }
func (*MethodMessagesProlongWebView_B0D81A83) TLName() string { return "messages.prolongWebView" }
func NewMethodMessagesProlongWebView_B0D81A83() *MethodMessagesProlongWebView_B0D81A83 {
	return &MethodMessagesProlongWebView_B0D81A83{}
}

type ConstructorMessagesQuickReplies_C68D6695 struct {
	FQuickReplies1 []core.Value
	FMessages2     []core.Value
	FChats3        []core.Value
	FUsers4        []core.Value
}

func (*ConstructorMessagesQuickReplies_C68D6695) TLID() uint32                 { return 0xc68d6695 }
func (*ConstructorMessagesQuickReplies_C68D6695) TLName() string               { return "messages.quickReplies" }
func (*ConstructorMessagesQuickReplies_C68D6695) isBoxedMessagesQuickReplies() {}
func NewConstructorMessagesQuickReplies_C68D6695() *ConstructorMessagesQuickReplies_C68D6695 {
	return &ConstructorMessagesQuickReplies_C68D6695{}
}

type ConstructorMessagesQuickRepliesNotModified_5F91EB5B struct {
}

func (*ConstructorMessagesQuickRepliesNotModified_5F91EB5B) TLID() uint32 { return 0x5f91eb5b }
func (*ConstructorMessagesQuickRepliesNotModified_5F91EB5B) TLName() string {
	return "messages.quickRepliesNotModified"
}
func (*ConstructorMessagesQuickRepliesNotModified_5F91EB5B) isBoxedMessagesQuickReplies() {}
func NewConstructorMessagesQuickRepliesNotModified_5F91EB5B() *ConstructorMessagesQuickRepliesNotModified_5F91EB5B {
	return &ConstructorMessagesQuickRepliesNotModified_5F91EB5B{}
}

type MethodMessagesRateTranscribedAudio_7F1D072F struct {
	FPeer1            core.Value
	FMsgId2           int32
	FTranscriptionId3 int64
	FGood4            core.Value
}

func (*MethodMessagesRateTranscribedAudio_7F1D072F) TLID() uint32 { return 0x7f1d072f }
func (*MethodMessagesRateTranscribedAudio_7F1D072F) TLName() string {
	return "messages.rateTranscribedAudio"
}
func NewMethodMessagesRateTranscribedAudio_7F1D072F() *MethodMessagesRateTranscribedAudio_7F1D072F {
	return &MethodMessagesRateTranscribedAudio_7F1D072F{}
}

type ConstructorMessagesReactions_EAFDF716 struct {
	FHash1      int64
	FReactions2 []core.Value
}

func (*ConstructorMessagesReactions_EAFDF716) TLID() uint32              { return 0xeafdf716 }
func (*ConstructorMessagesReactions_EAFDF716) TLName() string            { return "messages.reactions" }
func (*ConstructorMessagesReactions_EAFDF716) isBoxedMessagesReactions() {}
func NewConstructorMessagesReactions_EAFDF716() *ConstructorMessagesReactions_EAFDF716 {
	return &ConstructorMessagesReactions_EAFDF716{}
}

type ConstructorMessagesReactionsNotModified_B06FDBDF struct {
}

func (*ConstructorMessagesReactionsNotModified_B06FDBDF) TLID() uint32 { return 0xb06fdbdf }
func (*ConstructorMessagesReactionsNotModified_B06FDBDF) TLName() string {
	return "messages.reactionsNotModified"
}
func (*ConstructorMessagesReactionsNotModified_B06FDBDF) isBoxedMessagesReactions() {}
func NewConstructorMessagesReactionsNotModified_B06FDBDF() *ConstructorMessagesReactionsNotModified_B06FDBDF {
	return &ConstructorMessagesReactionsNotModified_B06FDBDF{}
}

type MethodMessagesReadDiscussion_F731A9F4 struct {
	FPeer1      core.Value
	FMsgId2     int32
	FReadMaxId3 int32
}

func (*MethodMessagesReadDiscussion_F731A9F4) TLID() uint32   { return 0xf731a9f4 }
func (*MethodMessagesReadDiscussion_F731A9F4) TLName() string { return "messages.readDiscussion" }
func NewMethodMessagesReadDiscussion_F731A9F4() *MethodMessagesReadDiscussion_F731A9F4 {
	return &MethodMessagesReadDiscussion_F731A9F4{}
}

type MethodMessagesReadEncryptedHistory_7F4B690A struct {
	FPeer1    core.Value
	FMaxDate2 int32
}

func (*MethodMessagesReadEncryptedHistory_7F4B690A) TLID() uint32 { return 0x7f4b690a }
func (*MethodMessagesReadEncryptedHistory_7F4B690A) TLName() string {
	return "messages.readEncryptedHistory"
}
func NewMethodMessagesReadEncryptedHistory_7F4B690A() *MethodMessagesReadEncryptedHistory_7F4B690A {
	return &MethodMessagesReadEncryptedHistory_7F4B690A{}
}

type MethodMessagesReadFeaturedStickers_5B118126 struct {
	FId1 []int64
}

func (*MethodMessagesReadFeaturedStickers_5B118126) TLID() uint32 { return 0x5b118126 }
func (*MethodMessagesReadFeaturedStickers_5B118126) TLName() string {
	return "messages.readFeaturedStickers"
}
func NewMethodMessagesReadFeaturedStickers_5B118126() *MethodMessagesReadFeaturedStickers_5B118126 {
	return &MethodMessagesReadFeaturedStickers_5B118126{}
}

type MethodMessagesReadHistory_0E306D3A struct {
	FPeer1  core.Value
	FMaxId2 int32
}

func (*MethodMessagesReadHistory_0E306D3A) TLID() uint32   { return 0x0e306d3a }
func (*MethodMessagesReadHistory_0E306D3A) TLName() string { return "messages.readHistory" }
func NewMethodMessagesReadHistory_0E306D3A() *MethodMessagesReadHistory_0E306D3A {
	return &MethodMessagesReadHistory_0E306D3A{}
}

type MethodMessagesReadMentions_36E5BF4D struct {
	FFlags1    uint32
	FPeer2     core.Value
	FTopMsgId3 *int32
}

func (*MethodMessagesReadMentions_36E5BF4D) TLID() uint32   { return 0x36e5bf4d }
func (*MethodMessagesReadMentions_36E5BF4D) TLName() string { return "messages.readMentions" }
func NewMethodMessagesReadMentions_36E5BF4D() *MethodMessagesReadMentions_36E5BF4D {
	return &MethodMessagesReadMentions_36E5BF4D{}
}

type MethodMessagesReadMessageContents_36A73F77 struct {
	FId1 []int32
}

func (*MethodMessagesReadMessageContents_36A73F77) TLID() uint32 { return 0x36a73f77 }
func (*MethodMessagesReadMessageContents_36A73F77) TLName() string {
	return "messages.readMessageContents"
}
func NewMethodMessagesReadMessageContents_36A73F77() *MethodMessagesReadMessageContents_36A73F77 {
	return &MethodMessagesReadMessageContents_36A73F77{}
}

type MethodMessagesReadPollVotes_1720B4D8 struct {
	FFlags1    uint32
	FPeer2     core.Value
	FTopMsgId3 *int32
}

func (*MethodMessagesReadPollVotes_1720B4D8) TLID() uint32   { return 0x1720b4d8 }
func (*MethodMessagesReadPollVotes_1720B4D8) TLName() string { return "messages.readPollVotes" }
func NewMethodMessagesReadPollVotes_1720B4D8() *MethodMessagesReadPollVotes_1720B4D8 {
	return &MethodMessagesReadPollVotes_1720B4D8{}
}

type MethodMessagesReadReactions_9EC44F93 struct {
	FFlags1       uint32
	FPeer2        core.Value
	FTopMsgId3    *int32
	FSavedPeerId4 core.Value
}

func (*MethodMessagesReadReactions_9EC44F93) TLID() uint32   { return 0x9ec44f93 }
func (*MethodMessagesReadReactions_9EC44F93) TLName() string { return "messages.readReactions" }
func NewMethodMessagesReadReactions_9EC44F93() *MethodMessagesReadReactions_9EC44F93 {
	return &MethodMessagesReadReactions_9EC44F93{}
}

type MethodMessagesReadSavedHistory_BA4A3B5B struct {
	FParentPeer1 core.Value
	FPeer2       core.Value
	FMaxId3      int32
}

func (*MethodMessagesReadSavedHistory_BA4A3B5B) TLID() uint32   { return 0xba4a3b5b }
func (*MethodMessagesReadSavedHistory_BA4A3B5B) TLName() string { return "messages.readSavedHistory" }
func NewMethodMessagesReadSavedHistory_BA4A3B5B() *MethodMessagesReadSavedHistory_BA4A3B5B {
	return &MethodMessagesReadSavedHistory_BA4A3B5B{}
}

type MethodMessagesReceivedMessages_05A954C0 struct {
	FMaxId1 int32
}

func (*MethodMessagesReceivedMessages_05A954C0) TLID() uint32   { return 0x05a954c0 }
func (*MethodMessagesReceivedMessages_05A954C0) TLName() string { return "messages.receivedMessages" }
func NewMethodMessagesReceivedMessages_05A954C0() *MethodMessagesReceivedMessages_05A954C0 {
	return &MethodMessagesReceivedMessages_05A954C0{}
}

type MethodMessagesReceivedQueue_55A5BB66 struct {
	FMaxQts1 int32
}

func (*MethodMessagesReceivedQueue_55A5BB66) TLID() uint32   { return 0x55a5bb66 }
func (*MethodMessagesReceivedQueue_55A5BB66) TLName() string { return "messages.receivedQueue" }
func NewMethodMessagesReceivedQueue_55A5BB66() *MethodMessagesReceivedQueue_55A5BB66 {
	return &MethodMessagesReceivedQueue_55A5BB66{}
}

type ConstructorMessagesRecentStickers_88D37C56 struct {
	FHash1     int64
	FPacks2    []core.Value
	FStickers3 []core.Value
	FDates4    []int32
}

func (*ConstructorMessagesRecentStickers_88D37C56) TLID() uint32                   { return 0x88d37c56 }
func (*ConstructorMessagesRecentStickers_88D37C56) TLName() string                 { return "messages.recentStickers" }
func (*ConstructorMessagesRecentStickers_88D37C56) isBoxedMessagesRecentStickers() {}
func NewConstructorMessagesRecentStickers_88D37C56() *ConstructorMessagesRecentStickers_88D37C56 {
	return &ConstructorMessagesRecentStickers_88D37C56{}
}

type ConstructorMessagesRecentStickersNotModified_0B17F890 struct {
}

func (*ConstructorMessagesRecentStickersNotModified_0B17F890) TLID() uint32 { return 0x0b17f890 }
func (*ConstructorMessagesRecentStickersNotModified_0B17F890) TLName() string {
	return "messages.recentStickersNotModified"
}
func (*ConstructorMessagesRecentStickersNotModified_0B17F890) isBoxedMessagesRecentStickers() {}
func NewConstructorMessagesRecentStickersNotModified_0B17F890() *ConstructorMessagesRecentStickersNotModified_0B17F890 {
	return &ConstructorMessagesRecentStickersNotModified_0B17F890{}
}

type MethodMessagesReorderPinnedDialogs_3B1ADF37 struct {
	FFlags1    uint32
	FForce2    bool
	FFolderId3 int32
	FOrder4    []core.Value
}

func (*MethodMessagesReorderPinnedDialogs_3B1ADF37) TLID() uint32 { return 0x3b1adf37 }
func (*MethodMessagesReorderPinnedDialogs_3B1ADF37) TLName() string {
	return "messages.reorderPinnedDialogs"
}
func NewMethodMessagesReorderPinnedDialogs_3B1ADF37() *MethodMessagesReorderPinnedDialogs_3B1ADF37 {
	return &MethodMessagesReorderPinnedDialogs_3B1ADF37{}
}

type MethodMessagesReorderPinnedForumTopics_0E7841F0 struct {
	FFlags1 uint32
	FForce2 bool
	FPeer3  core.Value
	FOrder4 []int32
}

func (*MethodMessagesReorderPinnedForumTopics_0E7841F0) TLID() uint32 { return 0x0e7841f0 }
func (*MethodMessagesReorderPinnedForumTopics_0E7841F0) TLName() string {
	return "messages.reorderPinnedForumTopics"
}
func NewMethodMessagesReorderPinnedForumTopics_0E7841F0() *MethodMessagesReorderPinnedForumTopics_0E7841F0 {
	return &MethodMessagesReorderPinnedForumTopics_0E7841F0{}
}

type MethodMessagesReorderPinnedSavedDialogs_8B716587 struct {
	FFlags1 uint32
	FForce2 bool
	FOrder3 []core.Value
}

func (*MethodMessagesReorderPinnedSavedDialogs_8B716587) TLID() uint32 { return 0x8b716587 }
func (*MethodMessagesReorderPinnedSavedDialogs_8B716587) TLName() string {
	return "messages.reorderPinnedSavedDialogs"
}
func NewMethodMessagesReorderPinnedSavedDialogs_8B716587() *MethodMessagesReorderPinnedSavedDialogs_8B716587 {
	return &MethodMessagesReorderPinnedSavedDialogs_8B716587{}
}

type MethodMessagesReorderQuickReplies_60331907 struct {
	FOrder1 []int32
}

func (*MethodMessagesReorderQuickReplies_60331907) TLID() uint32 { return 0x60331907 }
func (*MethodMessagesReorderQuickReplies_60331907) TLName() string {
	return "messages.reorderQuickReplies"
}
func NewMethodMessagesReorderQuickReplies_60331907() *MethodMessagesReorderQuickReplies_60331907 {
	return &MethodMessagesReorderQuickReplies_60331907{}
}

type MethodMessagesReorderStickerSets_78337739 struct {
	FFlags1  uint32
	FMasks2  bool
	FEmojis3 bool
	FOrder4  []int64
}

func (*MethodMessagesReorderStickerSets_78337739) TLID() uint32 { return 0x78337739 }
func (*MethodMessagesReorderStickerSets_78337739) TLName() string {
	return "messages.reorderStickerSets"
}
func NewMethodMessagesReorderStickerSets_78337739() *MethodMessagesReorderStickerSets_78337739 {
	return &MethodMessagesReorderStickerSets_78337739{}
}

type MethodMessagesReport_FC78AF9B struct {
	FPeer1    core.Value
	FId2      []int32
	FOption3  core.Bytes
	FMessage4 core.String
}

func (*MethodMessagesReport_FC78AF9B) TLID() uint32   { return 0xfc78af9b }
func (*MethodMessagesReport_FC78AF9B) TLName() string { return "messages.report" }
func NewMethodMessagesReport_FC78AF9B() *MethodMessagesReport_FC78AF9B {
	return &MethodMessagesReport_FC78AF9B{}
}

type MethodMessagesReportEncryptedSpam_4B0C8C0F struct {
	FPeer1 core.Value
}

func (*MethodMessagesReportEncryptedSpam_4B0C8C0F) TLID() uint32 { return 0x4b0c8c0f }
func (*MethodMessagesReportEncryptedSpam_4B0C8C0F) TLName() string {
	return "messages.reportEncryptedSpam"
}
func NewMethodMessagesReportEncryptedSpam_4B0C8C0F() *MethodMessagesReportEncryptedSpam_4B0C8C0F {
	return &MethodMessagesReportEncryptedSpam_4B0C8C0F{}
}

type MethodMessagesReportMessagesDelivery_5A6D7395 struct {
	FFlags1 uint32
	FPush2  bool
	FPeer3  core.Value
	FId4    []int32
}

func (*MethodMessagesReportMessagesDelivery_5A6D7395) TLID() uint32 { return 0x5a6d7395 }
func (*MethodMessagesReportMessagesDelivery_5A6D7395) TLName() string {
	return "messages.reportMessagesDelivery"
}
func NewMethodMessagesReportMessagesDelivery_5A6D7395() *MethodMessagesReportMessagesDelivery_5A6D7395 {
	return &MethodMessagesReportMessagesDelivery_5A6D7395{}
}

type MethodMessagesReportMusicListen_DDBCD819 struct {
	FId1               core.Value
	FListenedDuration2 int32
}

func (*MethodMessagesReportMusicListen_DDBCD819) TLID() uint32   { return 0xddbcd819 }
func (*MethodMessagesReportMusicListen_DDBCD819) TLName() string { return "messages.reportMusicListen" }
func NewMethodMessagesReportMusicListen_DDBCD819() *MethodMessagesReportMusicListen_DDBCD819 {
	return &MethodMessagesReportMusicListen_DDBCD819{}
}

type MethodMessagesReportReaction_3F64C076 struct {
	FPeer1         core.Value
	FId2           int32
	FReactionPeer3 core.Value
}

func (*MethodMessagesReportReaction_3F64C076) TLID() uint32   { return 0x3f64c076 }
func (*MethodMessagesReportReaction_3F64C076) TLName() string { return "messages.reportReaction" }
func NewMethodMessagesReportReaction_3F64C076() *MethodMessagesReportReaction_3F64C076 {
	return &MethodMessagesReportReaction_3F64C076{}
}

type MethodMessagesReportReadMetrics_4067C5E6 struct {
	FPeer1    core.Value
	FMetrics2 []core.Value
}

func (*MethodMessagesReportReadMetrics_4067C5E6) TLID() uint32   { return 0x4067c5e6 }
func (*MethodMessagesReportReadMetrics_4067C5E6) TLName() string { return "messages.reportReadMetrics" }
func NewMethodMessagesReportReadMetrics_4067C5E6() *MethodMessagesReportReadMetrics_4067C5E6 {
	return &MethodMessagesReportReadMetrics_4067C5E6{}
}

type MethodMessagesReportSpam_CF1592DB struct {
	FPeer1 core.Value
}

func (*MethodMessagesReportSpam_CF1592DB) TLID() uint32   { return 0xcf1592db }
func (*MethodMessagesReportSpam_CF1592DB) TLName() string { return "messages.reportSpam" }
func NewMethodMessagesReportSpam_CF1592DB() *MethodMessagesReportSpam_CF1592DB {
	return &MethodMessagesReportSpam_CF1592DB{}
}

type MethodMessagesReportSponsoredMessage_12CBF0C4 struct {
	FRandomId1 core.Bytes
	FOption2   core.Bytes
}

func (*MethodMessagesReportSponsoredMessage_12CBF0C4) TLID() uint32 { return 0x12cbf0c4 }
func (*MethodMessagesReportSponsoredMessage_12CBF0C4) TLName() string {
	return "messages.reportSponsoredMessage"
}
func NewMethodMessagesReportSponsoredMessage_12CBF0C4() *MethodMessagesReportSponsoredMessage_12CBF0C4 {
	return &MethodMessagesReportSponsoredMessage_12CBF0C4{}
}

type MethodMessagesRequestAppWebView_53618BCE struct {
	FFlags1        uint32
	FWriteAllowed2 bool
	FCompact3      bool
	FFullscreen4   bool
	FPeer5         core.Value
	FApp6          core.Value
	FStartParam7   *core.String
	FThemeParams8  core.Value
	FPlatform9     core.String
}

func (*MethodMessagesRequestAppWebView_53618BCE) TLID() uint32   { return 0x53618bce }
func (*MethodMessagesRequestAppWebView_53618BCE) TLName() string { return "messages.requestAppWebView" }
func NewMethodMessagesRequestAppWebView_53618BCE() *MethodMessagesRequestAppWebView_53618BCE {
	return &MethodMessagesRequestAppWebView_53618BCE{}
}

type MethodMessagesRequestChatJoinWebView_BA9EE679 struct {
	FFlags1       uint32
	FQueryId2     int64
	FThemeParams3 core.Value
	FPlatform4    core.String
}

func (*MethodMessagesRequestChatJoinWebView_BA9EE679) TLID() uint32 { return 0xba9ee679 }
func (*MethodMessagesRequestChatJoinWebView_BA9EE679) TLName() string {
	return "messages.requestChatJoinWebView"
}
func NewMethodMessagesRequestChatJoinWebView_BA9EE679() *MethodMessagesRequestChatJoinWebView_BA9EE679 {
	return &MethodMessagesRequestChatJoinWebView_BA9EE679{}
}

type MethodMessagesRequestEncryption_F64DAF43 struct {
	FUserId1   core.Value
	FRandomId2 int32
	FGA3       core.Bytes
}

func (*MethodMessagesRequestEncryption_F64DAF43) TLID() uint32   { return 0xf64daf43 }
func (*MethodMessagesRequestEncryption_F64DAF43) TLName() string { return "messages.requestEncryption" }
func NewMethodMessagesRequestEncryption_F64DAF43() *MethodMessagesRequestEncryption_F64DAF43 {
	return &MethodMessagesRequestEncryption_F64DAF43{}
}

type MethodMessagesRequestMainWebView_C9E01E7B struct {
	FFlags1       uint32
	FCompact2     bool
	FFullscreen3  bool
	FPeer4        core.Value
	FBot5         core.Value
	FStartParam6  *core.String
	FThemeParams7 core.Value
	FPlatform8    core.String
}

func (*MethodMessagesRequestMainWebView_C9E01E7B) TLID() uint32 { return 0xc9e01e7b }
func (*MethodMessagesRequestMainWebView_C9E01E7B) TLName() string {
	return "messages.requestMainWebView"
}
func NewMethodMessagesRequestMainWebView_C9E01E7B() *MethodMessagesRequestMainWebView_C9E01E7B {
	return &MethodMessagesRequestMainWebView_C9E01E7B{}
}

type MethodMessagesRequestSimpleWebView_413A3E73 struct {
	FFlags1             uint32
	FFromSwitchWebview2 bool
	FFromSideMenu3      bool
	FCompact4           bool
	FFullscreen5        bool
	FBot6               core.Value
	FUrl7               *core.String
	FStartParam8        *core.String
	FThemeParams9       core.Value
	FPlatform10         core.String
}

func (*MethodMessagesRequestSimpleWebView_413A3E73) TLID() uint32 { return 0x413a3e73 }
func (*MethodMessagesRequestSimpleWebView_413A3E73) TLName() string {
	return "messages.requestSimpleWebView"
}
func NewMethodMessagesRequestSimpleWebView_413A3E73() *MethodMessagesRequestSimpleWebView_413A3E73 {
	return &MethodMessagesRequestSimpleWebView_413A3E73{}
}

type MethodMessagesRequestUrlAuth_894CC99C struct {
	FFlags1       uint32
	FPeer2        core.Value
	FMsgId3       *int32
	FButtonId4    *int32
	FUrl5         *core.String
	FInAppOrigin6 *core.String
}

func (*MethodMessagesRequestUrlAuth_894CC99C) TLID() uint32   { return 0x894cc99c }
func (*MethodMessagesRequestUrlAuth_894CC99C) TLName() string { return "messages.requestUrlAuth" }
func NewMethodMessagesRequestUrlAuth_894CC99C() *MethodMessagesRequestUrlAuth_894CC99C {
	return &MethodMessagesRequestUrlAuth_894CC99C{}
}

type MethodMessagesRequestWebView_269DC2C1 struct {
	FFlags1        uint32
	FFromBotMenu2  bool
	FSilent3       bool
	FCompact4      bool
	FFullscreen5   bool
	FPeer6         core.Value
	FBot7          core.Value
	FUrl8          *core.String
	FStartParam9   *core.String
	FThemeParams10 core.Value
	FPlatform11    core.String
	FReplyTo12     core.Value
	FSendAs13      core.Value
}

func (*MethodMessagesRequestWebView_269DC2C1) TLID() uint32   { return 0x269dc2c1 }
func (*MethodMessagesRequestWebView_269DC2C1) TLName() string { return "messages.requestWebView" }
func NewMethodMessagesRequestWebView_269DC2C1() *MethodMessagesRequestWebView_269DC2C1 {
	return &MethodMessagesRequestWebView_269DC2C1{}
}

type MethodMessagesSaveDefaultSendAs_CCFDDF96 struct {
	FPeer1   core.Value
	FSendAs2 core.Value
}

func (*MethodMessagesSaveDefaultSendAs_CCFDDF96) TLID() uint32   { return 0xccfddf96 }
func (*MethodMessagesSaveDefaultSendAs_CCFDDF96) TLName() string { return "messages.saveDefaultSendAs" }
func NewMethodMessagesSaveDefaultSendAs_CCFDDF96() *MethodMessagesSaveDefaultSendAs_CCFDDF96 {
	return &MethodMessagesSaveDefaultSendAs_CCFDDF96{}
}

type MethodMessagesSaveDraft_AD0FA15C struct {
	FFlags1          uint32
	FNoWebpage2      bool
	FInvertMedia3    bool
	FReplyTo4        core.Value
	FPeer5           core.Value
	FMessage6        core.String
	FEntities7       *[]core.Value
	FMedia8          core.Value
	FEffect9         *int64
	FSuggestedPost10 core.Value
	FRichMessage11   core.Value
}

func (*MethodMessagesSaveDraft_AD0FA15C) TLID() uint32   { return 0xad0fa15c }
func (*MethodMessagesSaveDraft_AD0FA15C) TLName() string { return "messages.saveDraft" }
func NewMethodMessagesSaveDraft_AD0FA15C() *MethodMessagesSaveDraft_AD0FA15C {
	return &MethodMessagesSaveDraft_AD0FA15C{}
}

type MethodMessagesSaveGif_327A30CB struct {
	FId1     core.Value
	FUnsave2 core.Value
}

func (*MethodMessagesSaveGif_327A30CB) TLID() uint32   { return 0x327a30cb }
func (*MethodMessagesSaveGif_327A30CB) TLName() string { return "messages.saveGif" }
func NewMethodMessagesSaveGif_327A30CB() *MethodMessagesSaveGif_327A30CB {
	return &MethodMessagesSaveGif_327A30CB{}
}

type MethodMessagesSavePreparedInlineMessage_F21F7F2F struct {
	FFlags1     uint32
	FResult2    core.Value
	FUserId3    core.Value
	FPeerTypes4 *[]core.Value
}

func (*MethodMessagesSavePreparedInlineMessage_F21F7F2F) TLID() uint32 { return 0xf21f7f2f }
func (*MethodMessagesSavePreparedInlineMessage_F21F7F2F) TLName() string {
	return "messages.savePreparedInlineMessage"
}
func NewMethodMessagesSavePreparedInlineMessage_F21F7F2F() *MethodMessagesSavePreparedInlineMessage_F21F7F2F {
	return &MethodMessagesSavePreparedInlineMessage_F21F7F2F{}
}

type MethodMessagesSaveRecentSticker_392718F8 struct {
	FFlags1    uint32
	FAttached2 bool
	FId3       core.Value
	FUnsave4   core.Value
}

func (*MethodMessagesSaveRecentSticker_392718F8) TLID() uint32   { return 0x392718f8 }
func (*MethodMessagesSaveRecentSticker_392718F8) TLName() string { return "messages.saveRecentSticker" }
func NewMethodMessagesSaveRecentSticker_392718F8() *MethodMessagesSaveRecentSticker_392718F8 {
	return &MethodMessagesSaveRecentSticker_392718F8{}
}

type ConstructorMessagesSavedDialogs_F83AE221 struct {
	FDialogs1  []core.Value
	FMessages2 []core.Value
	FChats3    []core.Value
	FUsers4    []core.Value
}

func (*ConstructorMessagesSavedDialogs_F83AE221) TLID() uint32                 { return 0xf83ae221 }
func (*ConstructorMessagesSavedDialogs_F83AE221) TLName() string               { return "messages.savedDialogs" }
func (*ConstructorMessagesSavedDialogs_F83AE221) isBoxedMessagesSavedDialogs() {}
func NewConstructorMessagesSavedDialogs_F83AE221() *ConstructorMessagesSavedDialogs_F83AE221 {
	return &ConstructorMessagesSavedDialogs_F83AE221{}
}

type ConstructorMessagesSavedDialogsNotModified_C01F6FE8 struct {
	FCount1 int32
}

func (*ConstructorMessagesSavedDialogsNotModified_C01F6FE8) TLID() uint32 { return 0xc01f6fe8 }
func (*ConstructorMessagesSavedDialogsNotModified_C01F6FE8) TLName() string {
	return "messages.savedDialogsNotModified"
}
func (*ConstructorMessagesSavedDialogsNotModified_C01F6FE8) isBoxedMessagesSavedDialogs() {}
func NewConstructorMessagesSavedDialogsNotModified_C01F6FE8() *ConstructorMessagesSavedDialogsNotModified_C01F6FE8 {
	return &ConstructorMessagesSavedDialogsNotModified_C01F6FE8{}
}

type ConstructorMessagesSavedDialogsSlice_44BA9DD9 struct {
	FCount1    int32
	FDialogs2  []core.Value
	FMessages3 []core.Value
	FChats4    []core.Value
	FUsers5    []core.Value
}

func (*ConstructorMessagesSavedDialogsSlice_44BA9DD9) TLID() uint32 { return 0x44ba9dd9 }
func (*ConstructorMessagesSavedDialogsSlice_44BA9DD9) TLName() string {
	return "messages.savedDialogsSlice"
}
func (*ConstructorMessagesSavedDialogsSlice_44BA9DD9) isBoxedMessagesSavedDialogs() {}
func NewConstructorMessagesSavedDialogsSlice_44BA9DD9() *ConstructorMessagesSavedDialogsSlice_44BA9DD9 {
	return &ConstructorMessagesSavedDialogsSlice_44BA9DD9{}
}

type ConstructorMessagesSavedGifs_84A02A0D struct {
	FHash1 int64
	FGifs2 []core.Value
}

func (*ConstructorMessagesSavedGifs_84A02A0D) TLID() uint32              { return 0x84a02a0d }
func (*ConstructorMessagesSavedGifs_84A02A0D) TLName() string            { return "messages.savedGifs" }
func (*ConstructorMessagesSavedGifs_84A02A0D) isBoxedMessagesSavedGifs() {}
func NewConstructorMessagesSavedGifs_84A02A0D() *ConstructorMessagesSavedGifs_84A02A0D {
	return &ConstructorMessagesSavedGifs_84A02A0D{}
}

type ConstructorMessagesSavedGifsNotModified_E8025CA2 struct {
}

func (*ConstructorMessagesSavedGifsNotModified_E8025CA2) TLID() uint32 { return 0xe8025ca2 }
func (*ConstructorMessagesSavedGifsNotModified_E8025CA2) TLName() string {
	return "messages.savedGifsNotModified"
}
func (*ConstructorMessagesSavedGifsNotModified_E8025CA2) isBoxedMessagesSavedGifs() {}
func NewConstructorMessagesSavedGifsNotModified_E8025CA2() *ConstructorMessagesSavedGifsNotModified_E8025CA2 {
	return &ConstructorMessagesSavedGifsNotModified_E8025CA2{}
}

type ConstructorMessagesSavedReactionTags_3259950A struct {
	FTags1 []core.Value
	FHash2 int64
}

func (*ConstructorMessagesSavedReactionTags_3259950A) TLID() uint32 { return 0x3259950a }
func (*ConstructorMessagesSavedReactionTags_3259950A) TLName() string {
	return "messages.savedReactionTags"
}
func (*ConstructorMessagesSavedReactionTags_3259950A) isBoxedMessagesSavedReactionTags() {}
func NewConstructorMessagesSavedReactionTags_3259950A() *ConstructorMessagesSavedReactionTags_3259950A {
	return &ConstructorMessagesSavedReactionTags_3259950A{}
}

type ConstructorMessagesSavedReactionTagsNotModified_889B59EF struct {
}

func (*ConstructorMessagesSavedReactionTagsNotModified_889B59EF) TLID() uint32 { return 0x889b59ef }
func (*ConstructorMessagesSavedReactionTagsNotModified_889B59EF) TLName() string {
	return "messages.savedReactionTagsNotModified"
}
func (*ConstructorMessagesSavedReactionTagsNotModified_889B59EF) isBoxedMessagesSavedReactionTags() {}
func NewConstructorMessagesSavedReactionTagsNotModified_889B59EF() *ConstructorMessagesSavedReactionTagsNotModified_889B59EF {
	return &ConstructorMessagesSavedReactionTagsNotModified_889B59EF{}
}

type MethodMessagesSearch_29EE847A struct {
	FFlags1         uint32
	FPeer2          core.Value
	FQ3             core.String
	FFromId4        core.Value
	FSavedPeerId5   core.Value
	FSavedReaction6 *[]core.Value
	FTopMsgId7      *int32
	FFilter8        core.Value
	FMinDate9       int32
	FMaxDate10      int32
	FOffsetId11     int32
	FAddOffset12    int32
	FLimit13        int32
	FMaxId14        int32
	FMinId15        int32
	FHash16         int64
}

func (*MethodMessagesSearch_29EE847A) TLID() uint32   { return 0x29ee847a }
func (*MethodMessagesSearch_29EE847A) TLName() string { return "messages.search" }
func NewMethodMessagesSearch_29EE847A() *MethodMessagesSearch_29EE847A {
	return &MethodMessagesSearch_29EE847A{}
}

type ConstructorMessagesSearchCounter_E844EBFF struct {
	FFlags1   uint32
	FInexact2 bool
	FFilter3  core.Value
	FCount4   int32
}

func (*ConstructorMessagesSearchCounter_E844EBFF) TLID() uint32                  { return 0xe844ebff }
func (*ConstructorMessagesSearchCounter_E844EBFF) TLName() string                { return "messages.searchCounter" }
func (*ConstructorMessagesSearchCounter_E844EBFF) isBoxedMessagesSearchCounter() {}
func NewConstructorMessagesSearchCounter_E844EBFF() *ConstructorMessagesSearchCounter_E844EBFF {
	return &ConstructorMessagesSearchCounter_E844EBFF{}
}

type MethodMessagesSearchCustomEmoji_2C11C0D7 struct {
	FEmoticon1 core.String
	FHash2     int64
}

func (*MethodMessagesSearchCustomEmoji_2C11C0D7) TLID() uint32   { return 0x2c11c0d7 }
func (*MethodMessagesSearchCustomEmoji_2C11C0D7) TLName() string { return "messages.searchCustomEmoji" }
func NewMethodMessagesSearchCustomEmoji_2C11C0D7() *MethodMessagesSearchCustomEmoji_2C11C0D7 {
	return &MethodMessagesSearchCustomEmoji_2C11C0D7{}
}

type MethodMessagesSearchEmojiStickerSets_92B4494C struct {
	FFlags1           uint32
	FExcludeFeatured2 bool
	FQ3               core.String
	FHash4            int64
}

func (*MethodMessagesSearchEmojiStickerSets_92B4494C) TLID() uint32 { return 0x92b4494c }
func (*MethodMessagesSearchEmojiStickerSets_92B4494C) TLName() string {
	return "messages.searchEmojiStickerSets"
}
func NewMethodMessagesSearchEmojiStickerSets_92B4494C() *MethodMessagesSearchEmojiStickerSets_92B4494C {
	return &MethodMessagesSearchEmojiStickerSets_92B4494C{}
}

type MethodMessagesSearchGlobal_6126A43C struct {
	FFlags1          uint32
	FBroadcastsOnly2 bool
	FGroupsOnly3     bool
	FUsersOnly4      bool
	FFolderId5       *int32
	FCommunity6      core.Value
	FQ7              core.String
	FFilter8         core.Value
	FMinDate9        int32
	FMaxDate10       int32
	FOffsetRate11    int32
	FOffsetPeer12    core.Value
	FOffsetId13      int32
	FLimit14         int32
}

func (*MethodMessagesSearchGlobal_6126A43C) TLID() uint32   { return 0x6126a43c }
func (*MethodMessagesSearchGlobal_6126A43C) TLName() string { return "messages.searchGlobal" }
func NewMethodMessagesSearchGlobal_6126A43C() *MethodMessagesSearchGlobal_6126A43C {
	return &MethodMessagesSearchGlobal_6126A43C{}
}

type ConstructorMessagesSearchResultsCalendar_147EE23C struct {
	FFlags1          uint32
	FInexact2        bool
	FCount3          int32
	FMinDate4        int32
	FMinMsgId5       int32
	FOffsetIdOffset6 *int32
	FPeriods7        []core.Value
	FMessages8       []core.Value
	FChats9          []core.Value
	FUsers10         []core.Value
}

func (*ConstructorMessagesSearchResultsCalendar_147EE23C) TLID() uint32 { return 0x147ee23c }
func (*ConstructorMessagesSearchResultsCalendar_147EE23C) TLName() string {
	return "messages.searchResultsCalendar"
}
func (*ConstructorMessagesSearchResultsCalendar_147EE23C) isBoxedMessagesSearchResultsCalendar() {}
func NewConstructorMessagesSearchResultsCalendar_147EE23C() *ConstructorMessagesSearchResultsCalendar_147EE23C {
	return &ConstructorMessagesSearchResultsCalendar_147EE23C{}
}

type ConstructorMessagesSearchResultsPositions_53B22BAF struct {
	FCount1     int32
	FPositions2 []core.Value
}

func (*ConstructorMessagesSearchResultsPositions_53B22BAF) TLID() uint32 { return 0x53b22baf }
func (*ConstructorMessagesSearchResultsPositions_53B22BAF) TLName() string {
	return "messages.searchResultsPositions"
}
func (*ConstructorMessagesSearchResultsPositions_53B22BAF) isBoxedMessagesSearchResultsPositions() {}
func NewConstructorMessagesSearchResultsPositions_53B22BAF() *ConstructorMessagesSearchResultsPositions_53B22BAF {
	return &ConstructorMessagesSearchResultsPositions_53B22BAF{}
}

type MethodMessagesSearchSentMedia_107E31A0 struct {
	FQ1      core.String
	FFilter2 core.Value
	FLimit3  int32
}

func (*MethodMessagesSearchSentMedia_107E31A0) TLID() uint32   { return 0x107e31a0 }
func (*MethodMessagesSearchSentMedia_107E31A0) TLName() string { return "messages.searchSentMedia" }
func NewMethodMessagesSearchSentMedia_107E31A0() *MethodMessagesSearchSentMedia_107E31A0 {
	return &MethodMessagesSearchSentMedia_107E31A0{}
}

type MethodMessagesSearchStickerSets_35705B8A struct {
	FFlags1           uint32
	FExcludeFeatured2 bool
	FQ3               core.String
	FHash4            int64
}

func (*MethodMessagesSearchStickerSets_35705B8A) TLID() uint32   { return 0x35705b8a }
func (*MethodMessagesSearchStickerSets_35705B8A) TLName() string { return "messages.searchStickerSets" }
func NewMethodMessagesSearchStickerSets_35705B8A() *MethodMessagesSearchStickerSets_35705B8A {
	return &MethodMessagesSearchStickerSets_35705B8A{}
}

type MethodMessagesSearchStickers_29B1C66A struct {
	FFlags1    uint32
	FEmojis2   bool
	FQ3        core.String
	FEmoticon4 core.String
	FLangCode5 []core.String
	FOffset6   int32
	FLimit7    int32
	FHash8     int64
}

func (*MethodMessagesSearchStickers_29B1C66A) TLID() uint32   { return 0x29b1c66a }
func (*MethodMessagesSearchStickers_29B1C66A) TLName() string { return "messages.searchStickers" }
func NewMethodMessagesSearchStickers_29B1C66A() *MethodMessagesSearchStickers_29B1C66A {
	return &MethodMessagesSearchStickers_29B1C66A{}
}

type MethodMessagesSendBotRequestedPeer_6C5CF2A7 struct {
	FFlags1          uint32
	FPeer2           core.Value
	FMsgId3          *int32
	FWebappReqId4    *core.String
	FButtonId5       int32
	FRequestedPeers6 []core.Value
}

func (*MethodMessagesSendBotRequestedPeer_6C5CF2A7) TLID() uint32 { return 0x6c5cf2a7 }
func (*MethodMessagesSendBotRequestedPeer_6C5CF2A7) TLName() string {
	return "messages.sendBotRequestedPeer"
}
func NewMethodMessagesSendBotRequestedPeer_6C5CF2A7() *MethodMessagesSendBotRequestedPeer_6C5CF2A7 {
	return &MethodMessagesSendBotRequestedPeer_6C5CF2A7{}
}

type MethodMessagesSendEncrypted_44FA7A15 struct {
	FFlags1    uint32
	FSilent2   bool
	FPeer3     core.Value
	FRandomId4 int64
	FData5     core.Bytes
}

func (*MethodMessagesSendEncrypted_44FA7A15) TLID() uint32   { return 0x44fa7a15 }
func (*MethodMessagesSendEncrypted_44FA7A15) TLName() string { return "messages.sendEncrypted" }
func NewMethodMessagesSendEncrypted_44FA7A15() *MethodMessagesSendEncrypted_44FA7A15 {
	return &MethodMessagesSendEncrypted_44FA7A15{}
}

type MethodMessagesSendEncryptedFile_5559481D struct {
	FFlags1    uint32
	FSilent2   bool
	FPeer3     core.Value
	FRandomId4 int64
	FData5     core.Bytes
	FFile6     core.Value
}

func (*MethodMessagesSendEncryptedFile_5559481D) TLID() uint32   { return 0x5559481d }
func (*MethodMessagesSendEncryptedFile_5559481D) TLName() string { return "messages.sendEncryptedFile" }
func NewMethodMessagesSendEncryptedFile_5559481D() *MethodMessagesSendEncryptedFile_5559481D {
	return &MethodMessagesSendEncryptedFile_5559481D{}
}

type MethodMessagesSendEncryptedService_32D439A4 struct {
	FPeer1     core.Value
	FRandomId2 int64
	FData3     core.Bytes
}

func (*MethodMessagesSendEncryptedService_32D439A4) TLID() uint32 { return 0x32d439a4 }
func (*MethodMessagesSendEncryptedService_32D439A4) TLName() string {
	return "messages.sendEncryptedService"
}
func NewMethodMessagesSendEncryptedService_32D439A4() *MethodMessagesSendEncryptedService_32D439A4 {
	return &MethodMessagesSendEncryptedService_32D439A4{}
}

type MethodMessagesSendInlineBotResult_C0CF7646 struct {
	FFlags1               uint32
	FSilent2              bool
	FBackground3          bool
	FClearDraft4          bool
	FHideVia5             bool
	FPeer6                core.Value
	FReplyTo7             core.Value
	FRandomId8            int64
	FQueryId9             int64
	FId10                 core.String
	FScheduleDate11       *int32
	FSendAs12             core.Value
	FQuickReplyShortcut13 core.Value
	FAllowPaidStars14     *int64
}

func (*MethodMessagesSendInlineBotResult_C0CF7646) TLID() uint32 { return 0xc0cf7646 }
func (*MethodMessagesSendInlineBotResult_C0CF7646) TLName() string {
	return "messages.sendInlineBotResult"
}
func NewMethodMessagesSendInlineBotResult_C0CF7646() *MethodMessagesSendInlineBotResult_C0CF7646 {
	return &MethodMessagesSendInlineBotResult_C0CF7646{}
}

type MethodMessagesSendMedia_0330E77F struct {
	FFlags1                  uint32
	FSilent2                 bool
	FBackground3             bool
	FClearDraft4             bool
	FNoforwards5             bool
	FUpdateStickersetsOrder6 bool
	FInvertMedia7            bool
	FAllowPaidFloodskip8     bool
	FPeer9                   core.Value
	FReplyTo10               core.Value
	FMedia11                 core.Value
	FMessage12               core.String
	FRandomId13              int64
	FReplyMarkup14           core.Value
	FEntities15              *[]core.Value
	FScheduleDate16          *int32
	FScheduleRepeatPeriod17  *int32
	FSendAs18                core.Value
	FQuickReplyShortcut19    core.Value
	FEffect20                *int64
	FAllowPaidStars21        *int64
	FSuggestedPost22         core.Value
}

func (*MethodMessagesSendMedia_0330E77F) TLID() uint32   { return 0x0330e77f }
func (*MethodMessagesSendMedia_0330E77F) TLName() string { return "messages.sendMedia" }
func NewMethodMessagesSendMedia_0330E77F() *MethodMessagesSendMedia_0330E77F {
	return &MethodMessagesSendMedia_0330E77F{}
}

type MethodMessagesSendMessage_FEF48F62 struct {
	FFlags1                  uint32
	FNoWebpage2              bool
	FSilent3                 bool
	FBackground4             bool
	FClearDraft5             bool
	FNoforwards6             bool
	FUpdateStickersetsOrder7 bool
	FInvertMedia8            bool
	FAllowPaidFloodskip9     bool
	FPeer10                  core.Value
	FReplyTo11               core.Value
	FMessage12               core.String
	FRandomId13              int64
	FReplyMarkup14           core.Value
	FEntities15              *[]core.Value
	FScheduleDate16          *int32
	FScheduleRepeatPeriod17  *int32
	FSendAs18                core.Value
	FQuickReplyShortcut19    core.Value
	FEffect20                *int64
	FAllowPaidStars21        *int64
	FSuggestedPost22         core.Value
	FRichMessage23           core.Value
}

func (*MethodMessagesSendMessage_FEF48F62) TLID() uint32   { return 0xfef48f62 }
func (*MethodMessagesSendMessage_FEF48F62) TLName() string { return "messages.sendMessage" }
func NewMethodMessagesSendMessage_FEF48F62() *MethodMessagesSendMessage_FEF48F62 {
	return &MethodMessagesSendMessage_FEF48F62{}
}

type MethodMessagesSendMultiMedia_1BF89D74 struct {
	FFlags1                  uint32
	FSilent2                 bool
	FBackground3             bool
	FClearDraft4             bool
	FNoforwards5             bool
	FUpdateStickersetsOrder6 bool
	FInvertMedia7            bool
	FAllowPaidFloodskip8     bool
	FPeer9                   core.Value
	FReplyTo10               core.Value
	FMultiMedia11            []core.Value
	FScheduleDate12          *int32
	FSendAs13                core.Value
	FQuickReplyShortcut14    core.Value
	FEffect15                *int64
	FAllowPaidStars16        *int64
}

func (*MethodMessagesSendMultiMedia_1BF89D74) TLID() uint32   { return 0x1bf89d74 }
func (*MethodMessagesSendMultiMedia_1BF89D74) TLName() string { return "messages.sendMultiMedia" }
func NewMethodMessagesSendMultiMedia_1BF89D74() *MethodMessagesSendMultiMedia_1BF89D74 {
	return &MethodMessagesSendMultiMedia_1BF89D74{}
}

type MethodMessagesSendPaidReaction_58BBCB50 struct {
	FFlags1    uint32
	FPeer2     core.Value
	FMsgId3    int32
	FCount4    int32
	FRandomId5 int64
	FPrivate6  core.Value
}

func (*MethodMessagesSendPaidReaction_58BBCB50) TLID() uint32   { return 0x58bbcb50 }
func (*MethodMessagesSendPaidReaction_58BBCB50) TLName() string { return "messages.sendPaidReaction" }
func NewMethodMessagesSendPaidReaction_58BBCB50() *MethodMessagesSendPaidReaction_58BBCB50 {
	return &MethodMessagesSendPaidReaction_58BBCB50{}
}

type MethodMessagesSendQuickReplyMessages_6C750DE1 struct {
	FPeer1       core.Value
	FShortcutId2 int32
	FId3         []int32
	FRandomId4   []int64
}

func (*MethodMessagesSendQuickReplyMessages_6C750DE1) TLID() uint32 { return 0x6c750de1 }
func (*MethodMessagesSendQuickReplyMessages_6C750DE1) TLName() string {
	return "messages.sendQuickReplyMessages"
}
func NewMethodMessagesSendQuickReplyMessages_6C750DE1() *MethodMessagesSendQuickReplyMessages_6C750DE1 {
	return &MethodMessagesSendQuickReplyMessages_6C750DE1{}
}

type MethodMessagesSendReaction_D30D78D4 struct {
	FFlags1       uint32
	FBig2         bool
	FAddToRecent3 bool
	FPeer4        core.Value
	FMsgId5       int32
	FReaction6    *[]core.Value
}

func (*MethodMessagesSendReaction_D30D78D4) TLID() uint32   { return 0xd30d78d4 }
func (*MethodMessagesSendReaction_D30D78D4) TLName() string { return "messages.sendReaction" }
func NewMethodMessagesSendReaction_D30D78D4() *MethodMessagesSendReaction_D30D78D4 {
	return &MethodMessagesSendReaction_D30D78D4{}
}

type MethodMessagesSendScheduledMessages_BD38850A struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodMessagesSendScheduledMessages_BD38850A) TLID() uint32 { return 0xbd38850a }
func (*MethodMessagesSendScheduledMessages_BD38850A) TLName() string {
	return "messages.sendScheduledMessages"
}
func NewMethodMessagesSendScheduledMessages_BD38850A() *MethodMessagesSendScheduledMessages_BD38850A {
	return &MethodMessagesSendScheduledMessages_BD38850A{}
}

type MethodMessagesSendScreenshotNotification_A1405817 struct {
	FPeer1     core.Value
	FReplyTo2  core.Value
	FRandomId3 int64
}

func (*MethodMessagesSendScreenshotNotification_A1405817) TLID() uint32 { return 0xa1405817 }
func (*MethodMessagesSendScreenshotNotification_A1405817) TLName() string {
	return "messages.sendScreenshotNotification"
}
func NewMethodMessagesSendScreenshotNotification_A1405817() *MethodMessagesSendScreenshotNotification_A1405817 {
	return &MethodMessagesSendScreenshotNotification_A1405817{}
}

type MethodMessagesSendVote_10EA6184 struct {
	FPeer1    core.Value
	FMsgId2   int32
	FOptions3 []core.Bytes
}

func (*MethodMessagesSendVote_10EA6184) TLID() uint32   { return 0x10ea6184 }
func (*MethodMessagesSendVote_10EA6184) TLName() string { return "messages.sendVote" }
func NewMethodMessagesSendVote_10EA6184() *MethodMessagesSendVote_10EA6184 {
	return &MethodMessagesSendVote_10EA6184{}
}

type MethodMessagesSendWebViewData_DC0242C8 struct {
	FBot1        core.Value
	FRandomId2   int64
	FButtonText3 core.String
	FData4       core.String
}

func (*MethodMessagesSendWebViewData_DC0242C8) TLID() uint32   { return 0xdc0242c8 }
func (*MethodMessagesSendWebViewData_DC0242C8) TLName() string { return "messages.sendWebViewData" }
func NewMethodMessagesSendWebViewData_DC0242C8() *MethodMessagesSendWebViewData_DC0242C8 {
	return &MethodMessagesSendWebViewData_DC0242C8{}
}

type MethodMessagesSendWebViewResultMessage_0A4314F5 struct {
	FBotQueryId1 core.String
	FResult2     core.Value
}

func (*MethodMessagesSendWebViewResultMessage_0A4314F5) TLID() uint32 { return 0x0a4314f5 }
func (*MethodMessagesSendWebViewResultMessage_0A4314F5) TLName() string {
	return "messages.sendWebViewResultMessage"
}
func NewMethodMessagesSendWebViewResultMessage_0A4314F5() *MethodMessagesSendWebViewResultMessage_0A4314F5 {
	return &MethodMessagesSendWebViewResultMessage_0A4314F5{}
}

type ConstructorMessagesSentEncryptedFile_9493FF32 struct {
	FDate1 int32
	FFile2 core.Value
}

func (*ConstructorMessagesSentEncryptedFile_9493FF32) TLID() uint32 { return 0x9493ff32 }
func (*ConstructorMessagesSentEncryptedFile_9493FF32) TLName() string {
	return "messages.sentEncryptedFile"
}
func (*ConstructorMessagesSentEncryptedFile_9493FF32) isBoxedMessagesSentEncryptedMessage() {}
func NewConstructorMessagesSentEncryptedFile_9493FF32() *ConstructorMessagesSentEncryptedFile_9493FF32 {
	return &ConstructorMessagesSentEncryptedFile_9493FF32{}
}

type ConstructorMessagesSentEncryptedMessage_560F8935 struct {
	FDate1 int32
}

func (*ConstructorMessagesSentEncryptedMessage_560F8935) TLID() uint32 { return 0x560f8935 }
func (*ConstructorMessagesSentEncryptedMessage_560F8935) TLName() string {
	return "messages.sentEncryptedMessage"
}
func (*ConstructorMessagesSentEncryptedMessage_560F8935) isBoxedMessagesSentEncryptedMessage() {}
func NewConstructorMessagesSentEncryptedMessage_560F8935() *ConstructorMessagesSentEncryptedMessage_560F8935 {
	return &ConstructorMessagesSentEncryptedMessage_560F8935{}
}

type MethodMessagesSetBotCallbackAnswer_D58F130A struct {
	FFlags1     uint32
	FAlert2     bool
	FQueryId3   int64
	FMessage4   *core.String
	FUrl5       *core.String
	FCacheTime6 int32
}

func (*MethodMessagesSetBotCallbackAnswer_D58F130A) TLID() uint32 { return 0xd58f130a }
func (*MethodMessagesSetBotCallbackAnswer_D58F130A) TLName() string {
	return "messages.setBotCallbackAnswer"
}
func NewMethodMessagesSetBotCallbackAnswer_D58F130A() *MethodMessagesSetBotCallbackAnswer_D58F130A {
	return &MethodMessagesSetBotCallbackAnswer_D58F130A{}
}

type MethodMessagesSetBotGuestChatResult_B8F106E3 struct {
	FQueryId1 int64
	FResult2  core.Value
}

func (*MethodMessagesSetBotGuestChatResult_B8F106E3) TLID() uint32 { return 0xb8f106e3 }
func (*MethodMessagesSetBotGuestChatResult_B8F106E3) TLName() string {
	return "messages.setBotGuestChatResult"
}
func NewMethodMessagesSetBotGuestChatResult_B8F106E3() *MethodMessagesSetBotGuestChatResult_B8F106E3 {
	return &MethodMessagesSetBotGuestChatResult_B8F106E3{}
}

type MethodMessagesSetBotPrecheckoutResults_09C2DD95 struct {
	FFlags1   uint32
	FSuccess2 bool
	FQueryId3 int64
	FError4   *core.String
}

func (*MethodMessagesSetBotPrecheckoutResults_09C2DD95) TLID() uint32 { return 0x09c2dd95 }
func (*MethodMessagesSetBotPrecheckoutResults_09C2DD95) TLName() string {
	return "messages.setBotPrecheckoutResults"
}
func NewMethodMessagesSetBotPrecheckoutResults_09C2DD95() *MethodMessagesSetBotPrecheckoutResults_09C2DD95 {
	return &MethodMessagesSetBotPrecheckoutResults_09C2DD95{}
}

type MethodMessagesSetBotShippingResults_E5F672FA struct {
	FFlags1           uint32
	FQueryId2         int64
	FError3           *core.String
	FShippingOptions4 *[]core.Value
}

func (*MethodMessagesSetBotShippingResults_E5F672FA) TLID() uint32 { return 0xe5f672fa }
func (*MethodMessagesSetBotShippingResults_E5F672FA) TLName() string {
	return "messages.setBotShippingResults"
}
func NewMethodMessagesSetBotShippingResults_E5F672FA() *MethodMessagesSetBotShippingResults_E5F672FA {
	return &MethodMessagesSetBotShippingResults_E5F672FA{}
}

type MethodMessagesSetBotWidgetQueryAnswer_F8CDEC6A struct {
	FFlags1   uint32
	FQueryId2 int64
	FResult3  *core.String
}

func (*MethodMessagesSetBotWidgetQueryAnswer_F8CDEC6A) TLID() uint32 { return 0xf8cdec6a }
func (*MethodMessagesSetBotWidgetQueryAnswer_F8CDEC6A) TLName() string {
	return "messages.setBotWidgetQueryAnswer"
}
func NewMethodMessagesSetBotWidgetQueryAnswer_F8CDEC6A() *MethodMessagesSetBotWidgetQueryAnswer_F8CDEC6A {
	return &MethodMessagesSetBotWidgetQueryAnswer_F8CDEC6A{}
}

type MethodMessagesSetChatAvailableReactions_864B2581 struct {
	FFlags1              uint32
	FPeer2               core.Value
	FAvailableReactions3 core.Value
	FReactionsLimit4     *int32
	FPaidEnabled5        core.Value
}

func (*MethodMessagesSetChatAvailableReactions_864B2581) TLID() uint32 { return 0x864b2581 }
func (*MethodMessagesSetChatAvailableReactions_864B2581) TLName() string {
	return "messages.setChatAvailableReactions"
}
func NewMethodMessagesSetChatAvailableReactions_864B2581() *MethodMessagesSetChatAvailableReactions_864B2581 {
	return &MethodMessagesSetChatAvailableReactions_864B2581{}
}

type MethodMessagesSetChatTheme_081202C9 struct {
	FPeer1  core.Value
	FTheme2 core.Value
}

func (*MethodMessagesSetChatTheme_081202C9) TLID() uint32   { return 0x081202c9 }
func (*MethodMessagesSetChatTheme_081202C9) TLName() string { return "messages.setChatTheme" }
func NewMethodMessagesSetChatTheme_081202C9() *MethodMessagesSetChatTheme_081202C9 {
	return &MethodMessagesSetChatTheme_081202C9{}
}

type MethodMessagesSetChatWallPaper_8FFACAE1 struct {
	FFlags1     uint32
	FForBoth2   bool
	FRevert3    bool
	FPeer4      core.Value
	FWallpaper5 core.Value
	FSettings6  core.Value
	FId7        *int32
}

func (*MethodMessagesSetChatWallPaper_8FFACAE1) TLID() uint32   { return 0x8ffacae1 }
func (*MethodMessagesSetChatWallPaper_8FFACAE1) TLName() string { return "messages.setChatWallPaper" }
func NewMethodMessagesSetChatWallPaper_8FFACAE1() *MethodMessagesSetChatWallPaper_8FFACAE1 {
	return &MethodMessagesSetChatWallPaper_8FFACAE1{}
}

type MethodMessagesSetDefaultHistoryTTL_9EB51445 struct {
	FPeriod1 int32
}

func (*MethodMessagesSetDefaultHistoryTTL_9EB51445) TLID() uint32 { return 0x9eb51445 }
func (*MethodMessagesSetDefaultHistoryTTL_9EB51445) TLName() string {
	return "messages.setDefaultHistoryTTL"
}
func NewMethodMessagesSetDefaultHistoryTTL_9EB51445() *MethodMessagesSetDefaultHistoryTTL_9EB51445 {
	return &MethodMessagesSetDefaultHistoryTTL_9EB51445{}
}

type MethodMessagesSetDefaultReaction_4F47A016 struct {
	FReaction1 core.Value
}

func (*MethodMessagesSetDefaultReaction_4F47A016) TLID() uint32 { return 0x4f47a016 }
func (*MethodMessagesSetDefaultReaction_4F47A016) TLName() string {
	return "messages.setDefaultReaction"
}
func NewMethodMessagesSetDefaultReaction_4F47A016() *MethodMessagesSetDefaultReaction_4F47A016 {
	return &MethodMessagesSetDefaultReaction_4F47A016{}
}

type MethodMessagesSetEncryptedTyping_791451ED struct {
	FPeer1   core.Value
	FTyping2 core.Value
}

func (*MethodMessagesSetEncryptedTyping_791451ED) TLID() uint32 { return 0x791451ed }
func (*MethodMessagesSetEncryptedTyping_791451ED) TLName() string {
	return "messages.setEncryptedTyping"
}
func NewMethodMessagesSetEncryptedTyping_791451ED() *MethodMessagesSetEncryptedTyping_791451ED {
	return &MethodMessagesSetEncryptedTyping_791451ED{}
}

type MethodMessagesSetGameScore_8EF8ECC0 struct {
	FFlags1       uint32
	FEditMessage2 bool
	FForce3       bool
	FPeer4        core.Value
	FId5          int32
	FUserId6      core.Value
	FScore7       int32
}

func (*MethodMessagesSetGameScore_8EF8ECC0) TLID() uint32   { return 0x8ef8ecc0 }
func (*MethodMessagesSetGameScore_8EF8ECC0) TLName() string { return "messages.setGameScore" }
func NewMethodMessagesSetGameScore_8EF8ECC0() *MethodMessagesSetGameScore_8EF8ECC0 {
	return &MethodMessagesSetGameScore_8EF8ECC0{}
}

type MethodMessagesSetHistoryTTL_B80E5FE4 struct {
	FPeer1   core.Value
	FPeriod2 int32
}

func (*MethodMessagesSetHistoryTTL_B80E5FE4) TLID() uint32   { return 0xb80e5fe4 }
func (*MethodMessagesSetHistoryTTL_B80E5FE4) TLName() string { return "messages.setHistoryTTL" }
func NewMethodMessagesSetHistoryTTL_B80E5FE4() *MethodMessagesSetHistoryTTL_B80E5FE4 {
	return &MethodMessagesSetHistoryTTL_B80E5FE4{}
}

type MethodMessagesSetInlineBotResults_BB12A419 struct {
	FFlags1         uint32
	FGallery2       bool
	FPrivate3       bool
	FQueryId4       int64
	FResults5       []core.Value
	FCacheTime6     int32
	FNextOffset7    *core.String
	FSwitchPm8      core.Value
	FSwitchWebview9 core.Value
}

func (*MethodMessagesSetInlineBotResults_BB12A419) TLID() uint32 { return 0xbb12a419 }
func (*MethodMessagesSetInlineBotResults_BB12A419) TLName() string {
	return "messages.setInlineBotResults"
}
func NewMethodMessagesSetInlineBotResults_BB12A419() *MethodMessagesSetInlineBotResults_BB12A419 {
	return &MethodMessagesSetInlineBotResults_BB12A419{}
}

type MethodMessagesSetInlineGameScore_15AD9F64 struct {
	FFlags1       uint32
	FEditMessage2 bool
	FForce3       bool
	FId4          core.Value
	FUserId5      core.Value
	FScore6       int32
}

func (*MethodMessagesSetInlineGameScore_15AD9F64) TLID() uint32 { return 0x15ad9f64 }
func (*MethodMessagesSetInlineGameScore_15AD9F64) TLName() string {
	return "messages.setInlineGameScore"
}
func NewMethodMessagesSetInlineGameScore_15AD9F64() *MethodMessagesSetInlineGameScore_15AD9F64 {
	return &MethodMessagesSetInlineGameScore_15AD9F64{}
}

type MethodMessagesSetShareTheme_698A9B1A struct {
	FPeer1  core.Value
	FTheme2 core.Value
}

func (*MethodMessagesSetShareTheme_698A9B1A) TLID() uint32   { return 0x698a9b1a }
func (*MethodMessagesSetShareTheme_698A9B1A) TLName() string { return "messages.setShareTheme" }
func NewMethodMessagesSetShareTheme_698A9B1A() *MethodMessagesSetShareTheme_698A9B1A {
	return &MethodMessagesSetShareTheme_698A9B1A{}
}

type MethodMessagesSetTyping_58943EE2 struct {
	FFlags1    uint32
	FPeer2     core.Value
	FTopMsgId3 *int32
	FAction4   core.Value
}

func (*MethodMessagesSetTyping_58943EE2) TLID() uint32   { return 0x58943ee2 }
func (*MethodMessagesSetTyping_58943EE2) TLName() string { return "messages.setTyping" }
func NewMethodMessagesSetTyping_58943EE2() *MethodMessagesSetTyping_58943EE2 {
	return &MethodMessagesSetTyping_58943EE2{}
}

type ConstructorMessagesSponsoredMessages_FFDA656D struct {
	FFlags1        uint32
	FPostsBetween2 *int32
	FStartDelay3   *int32
	FBetweenDelay4 *int32
	FMessages5     []core.Value
	FChats6        []core.Value
	FUsers7        []core.Value
}

func (*ConstructorMessagesSponsoredMessages_FFDA656D) TLID() uint32 { return 0xffda656d }
func (*ConstructorMessagesSponsoredMessages_FFDA656D) TLName() string {
	return "messages.sponsoredMessages"
}
func (*ConstructorMessagesSponsoredMessages_FFDA656D) isBoxedMessagesSponsoredMessages() {}
func NewConstructorMessagesSponsoredMessages_FFDA656D() *ConstructorMessagesSponsoredMessages_FFDA656D {
	return &ConstructorMessagesSponsoredMessages_FFDA656D{}
}

type ConstructorMessagesSponsoredMessagesEmpty_1839490F struct {
}

func (*ConstructorMessagesSponsoredMessagesEmpty_1839490F) TLID() uint32 { return 0x1839490f }
func (*ConstructorMessagesSponsoredMessagesEmpty_1839490F) TLName() string {
	return "messages.sponsoredMessagesEmpty"
}
func (*ConstructorMessagesSponsoredMessagesEmpty_1839490F) isBoxedMessagesSponsoredMessages() {}
func NewConstructorMessagesSponsoredMessagesEmpty_1839490F() *ConstructorMessagesSponsoredMessagesEmpty_1839490F {
	return &ConstructorMessagesSponsoredMessagesEmpty_1839490F{}
}

type MethodMessagesStartBot_E6DF7378 struct {
	FBot1        core.Value
	FPeer2       core.Value
	FRandomId3   int64
	FStartParam4 core.String
}

func (*MethodMessagesStartBot_E6DF7378) TLID() uint32   { return 0xe6df7378 }
func (*MethodMessagesStartBot_E6DF7378) TLName() string { return "messages.startBot" }
func NewMethodMessagesStartBot_E6DF7378() *MethodMessagesStartBot_E6DF7378 {
	return &MethodMessagesStartBot_E6DF7378{}
}

type MethodMessagesStartHistoryImport_B43DF344 struct {
	FPeer1     core.Value
	FImportId2 int64
}

func (*MethodMessagesStartHistoryImport_B43DF344) TLID() uint32 { return 0xb43df344 }
func (*MethodMessagesStartHistoryImport_B43DF344) TLName() string {
	return "messages.startHistoryImport"
}
func NewMethodMessagesStartHistoryImport_B43DF344() *MethodMessagesStartHistoryImport_B43DF344 {
	return &MethodMessagesStartHistoryImport_B43DF344{}
}

type ConstructorMessagesStickerSet_6E153F16 struct {
	FSet1       core.Value
	FPacks2     []core.Value
	FKeywords3  []core.Value
	FDocuments4 []core.Value
}

func (*ConstructorMessagesStickerSet_6E153F16) TLID() uint32               { return 0x6e153f16 }
func (*ConstructorMessagesStickerSet_6E153F16) TLName() string             { return "messages.stickerSet" }
func (*ConstructorMessagesStickerSet_6E153F16) isBoxedMessagesStickerSet() {}
func NewConstructorMessagesStickerSet_6E153F16() *ConstructorMessagesStickerSet_6E153F16 {
	return &ConstructorMessagesStickerSet_6E153F16{}
}

type ConstructorMessagesStickerSetInstallResultArchive_35E410A8 struct {
	FSets1 []core.Value
}

func (*ConstructorMessagesStickerSetInstallResultArchive_35E410A8) TLID() uint32 { return 0x35e410a8 }
func (*ConstructorMessagesStickerSetInstallResultArchive_35E410A8) TLName() string {
	return "messages.stickerSetInstallResultArchive"
}
func (*ConstructorMessagesStickerSetInstallResultArchive_35E410A8) isBoxedMessagesStickerSetInstallResult() {
}
func NewConstructorMessagesStickerSetInstallResultArchive_35E410A8() *ConstructorMessagesStickerSetInstallResultArchive_35E410A8 {
	return &ConstructorMessagesStickerSetInstallResultArchive_35E410A8{}
}

type ConstructorMessagesStickerSetInstallResultSuccess_38641628 struct {
}

func (*ConstructorMessagesStickerSetInstallResultSuccess_38641628) TLID() uint32 { return 0x38641628 }
func (*ConstructorMessagesStickerSetInstallResultSuccess_38641628) TLName() string {
	return "messages.stickerSetInstallResultSuccess"
}
func (*ConstructorMessagesStickerSetInstallResultSuccess_38641628) isBoxedMessagesStickerSetInstallResult() {
}
func NewConstructorMessagesStickerSetInstallResultSuccess_38641628() *ConstructorMessagesStickerSetInstallResultSuccess_38641628 {
	return &ConstructorMessagesStickerSetInstallResultSuccess_38641628{}
}

type ConstructorMessagesStickerSetNotModified_D3F924EB struct {
}

func (*ConstructorMessagesStickerSetNotModified_D3F924EB) TLID() uint32 { return 0xd3f924eb }
func (*ConstructorMessagesStickerSetNotModified_D3F924EB) TLName() string {
	return "messages.stickerSetNotModified"
}
func (*ConstructorMessagesStickerSetNotModified_D3F924EB) isBoxedMessagesStickerSet() {}
func NewConstructorMessagesStickerSetNotModified_D3F924EB() *ConstructorMessagesStickerSetNotModified_D3F924EB {
	return &ConstructorMessagesStickerSetNotModified_D3F924EB{}
}

type ConstructorMessagesStickers_30A6EC7E struct {
	FHash1     int64
	FStickers2 []core.Value
}

func (*ConstructorMessagesStickers_30A6EC7E) TLID() uint32             { return 0x30a6ec7e }
func (*ConstructorMessagesStickers_30A6EC7E) TLName() string           { return "messages.stickers" }
func (*ConstructorMessagesStickers_30A6EC7E) isBoxedMessagesStickers() {}
func NewConstructorMessagesStickers_30A6EC7E() *ConstructorMessagesStickers_30A6EC7E {
	return &ConstructorMessagesStickers_30A6EC7E{}
}

type ConstructorMessagesStickersNotModified_F1749A22 struct {
}

func (*ConstructorMessagesStickersNotModified_F1749A22) TLID() uint32 { return 0xf1749a22 }
func (*ConstructorMessagesStickersNotModified_F1749A22) TLName() string {
	return "messages.stickersNotModified"
}
func (*ConstructorMessagesStickersNotModified_F1749A22) isBoxedMessagesStickers() {}
func NewConstructorMessagesStickersNotModified_F1749A22() *ConstructorMessagesStickersNotModified_F1749A22 {
	return &ConstructorMessagesStickersNotModified_F1749A22{}
}

type MethodMessagesSummarizeText_ABBBD346 struct {
	FFlags1  uint32
	FPeer2   core.Value
	FId3     int32
	FToLang4 *core.String
	FTone5   *core.String
}

func (*MethodMessagesSummarizeText_ABBBD346) TLID() uint32   { return 0xabbbd346 }
func (*MethodMessagesSummarizeText_ABBBD346) TLName() string { return "messages.summarizeText" }
func NewMethodMessagesSummarizeText_ABBBD346() *MethodMessagesSummarizeText_ABBBD346 {
	return &MethodMessagesSummarizeText_ABBBD346{}
}

type MethodMessagesToggleBotInAttachMenu_69F59D69 struct {
	FFlags1        uint32
	FWriteAllowed2 bool
	FBot3          core.Value
	FEnabled4      core.Value
}

func (*MethodMessagesToggleBotInAttachMenu_69F59D69) TLID() uint32 { return 0x69f59d69 }
func (*MethodMessagesToggleBotInAttachMenu_69F59D69) TLName() string {
	return "messages.toggleBotInAttachMenu"
}
func NewMethodMessagesToggleBotInAttachMenu_69F59D69() *MethodMessagesToggleBotInAttachMenu_69F59D69 {
	return &MethodMessagesToggleBotInAttachMenu_69F59D69{}
}

type MethodMessagesToggleDialogFilterTags_FD2DDA49 struct {
	FEnabled1 core.Value
}

func (*MethodMessagesToggleDialogFilterTags_FD2DDA49) TLID() uint32 { return 0xfd2dda49 }
func (*MethodMessagesToggleDialogFilterTags_FD2DDA49) TLName() string {
	return "messages.toggleDialogFilterTags"
}
func NewMethodMessagesToggleDialogFilterTags_FD2DDA49() *MethodMessagesToggleDialogFilterTags_FD2DDA49 {
	return &MethodMessagesToggleDialogFilterTags_FD2DDA49{}
}

type MethodMessagesToggleDialogPin_A731E257 struct {
	FFlags1  uint32
	FPinned2 bool
	FPeer3   core.Value
}

func (*MethodMessagesToggleDialogPin_A731E257) TLID() uint32   { return 0xa731e257 }
func (*MethodMessagesToggleDialogPin_A731E257) TLName() string { return "messages.toggleDialogPin" }
func NewMethodMessagesToggleDialogPin_A731E257() *MethodMessagesToggleDialogPin_A731E257 {
	return &MethodMessagesToggleDialogPin_A731E257{}
}

type MethodMessagesToggleNoForwards_B2081A35 struct {
	FFlags1        uint32
	FPeer2         core.Value
	FEnabled3      core.Value
	FRequestMsgId4 *int32
}

func (*MethodMessagesToggleNoForwards_B2081A35) TLID() uint32   { return 0xb2081a35 }
func (*MethodMessagesToggleNoForwards_B2081A35) TLName() string { return "messages.toggleNoForwards" }
func NewMethodMessagesToggleNoForwards_B2081A35() *MethodMessagesToggleNoForwards_B2081A35 {
	return &MethodMessagesToggleNoForwards_B2081A35{}
}

type MethodMessagesTogglePaidReactionPrivacy_435885B5 struct {
	FPeer1    core.Value
	FMsgId2   int32
	FPrivate3 core.Value
}

func (*MethodMessagesTogglePaidReactionPrivacy_435885B5) TLID() uint32 { return 0x435885b5 }
func (*MethodMessagesTogglePaidReactionPrivacy_435885B5) TLName() string {
	return "messages.togglePaidReactionPrivacy"
}
func NewMethodMessagesTogglePaidReactionPrivacy_435885B5() *MethodMessagesTogglePaidReactionPrivacy_435885B5 {
	return &MethodMessagesTogglePaidReactionPrivacy_435885B5{}
}

type MethodMessagesTogglePeerTranslations_E47CB579 struct {
	FFlags1    uint32
	FDisabled2 bool
	FPeer3     core.Value
}

func (*MethodMessagesTogglePeerTranslations_E47CB579) TLID() uint32 { return 0xe47cb579 }
func (*MethodMessagesTogglePeerTranslations_E47CB579) TLName() string {
	return "messages.togglePeerTranslations"
}
func NewMethodMessagesTogglePeerTranslations_E47CB579() *MethodMessagesTogglePeerTranslations_E47CB579 {
	return &MethodMessagesTogglePeerTranslations_E47CB579{}
}

type MethodMessagesToggleSavedDialogPin_AC81BBDE struct {
	FFlags1  uint32
	FPinned2 bool
	FPeer3   core.Value
}

func (*MethodMessagesToggleSavedDialogPin_AC81BBDE) TLID() uint32 { return 0xac81bbde }
func (*MethodMessagesToggleSavedDialogPin_AC81BBDE) TLName() string {
	return "messages.toggleSavedDialogPin"
}
func NewMethodMessagesToggleSavedDialogPin_AC81BBDE() *MethodMessagesToggleSavedDialogPin_AC81BBDE {
	return &MethodMessagesToggleSavedDialogPin_AC81BBDE{}
}

type MethodMessagesToggleStickerSets_B5052FEA struct {
	FFlags1       uint32
	FUninstall2   bool
	FArchive3     bool
	FUnarchive4   bool
	FStickersets5 []core.Value
}

func (*MethodMessagesToggleStickerSets_B5052FEA) TLID() uint32   { return 0xb5052fea }
func (*MethodMessagesToggleStickerSets_B5052FEA) TLName() string { return "messages.toggleStickerSets" }
func NewMethodMessagesToggleStickerSets_B5052FEA() *MethodMessagesToggleStickerSets_B5052FEA {
	return &MethodMessagesToggleStickerSets_B5052FEA{}
}

type MethodMessagesToggleSuggestedPostApproval_8107455C struct {
	FFlags1         uint32
	FReject2        bool
	FPeer3          core.Value
	FMsgId4         int32
	FScheduleDate5  *int32
	FRejectComment6 *core.String
}

func (*MethodMessagesToggleSuggestedPostApproval_8107455C) TLID() uint32 { return 0x8107455c }
func (*MethodMessagesToggleSuggestedPostApproval_8107455C) TLName() string {
	return "messages.toggleSuggestedPostApproval"
}
func NewMethodMessagesToggleSuggestedPostApproval_8107455C() *MethodMessagesToggleSuggestedPostApproval_8107455C {
	return &MethodMessagesToggleSuggestedPostApproval_8107455C{}
}

type MethodMessagesToggleTodoCompleted_D3E03124 struct {
	FPeer1        core.Value
	FMsgId2       int32
	FCompleted3   []int32
	FIncompleted4 []int32
}

func (*MethodMessagesToggleTodoCompleted_D3E03124) TLID() uint32 { return 0xd3e03124 }
func (*MethodMessagesToggleTodoCompleted_D3E03124) TLName() string {
	return "messages.toggleTodoCompleted"
}
func NewMethodMessagesToggleTodoCompleted_D3E03124() *MethodMessagesToggleTodoCompleted_D3E03124 {
	return &MethodMessagesToggleTodoCompleted_D3E03124{}
}

type MethodMessagesTranscribeAudio_269E9A49 struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*MethodMessagesTranscribeAudio_269E9A49) TLID() uint32   { return 0x269e9a49 }
func (*MethodMessagesTranscribeAudio_269E9A49) TLName() string { return "messages.transcribeAudio" }
func NewMethodMessagesTranscribeAudio_269E9A49() *MethodMessagesTranscribeAudio_269E9A49 {
	return &MethodMessagesTranscribeAudio_269E9A49{}
}

type MethodMessagesTranscribeAudioFile_072D2EF7 struct {
	FFile1 core.Value
}

func (*MethodMessagesTranscribeAudioFile_072D2EF7) TLID() uint32 { return 0x072d2ef7 }
func (*MethodMessagesTranscribeAudioFile_072D2EF7) TLName() string {
	return "messages.transcribeAudioFile"
}
func NewMethodMessagesTranscribeAudioFile_072D2EF7() *MethodMessagesTranscribeAudioFile_072D2EF7 {
	return &MethodMessagesTranscribeAudioFile_072D2EF7{}
}

type ConstructorMessagesTranscribedAudio_CFB9D957 struct {
	FFlags1                 uint32
	FPending2               bool
	FTranscriptionId3       int64
	FText4                  core.String
	FTrialRemainsNum5       *int32
	FTrialRemainsUntilDate6 *int32
}

func (*ConstructorMessagesTranscribedAudio_CFB9D957) TLID() uint32 { return 0xcfb9d957 }
func (*ConstructorMessagesTranscribedAudio_CFB9D957) TLName() string {
	return "messages.transcribedAudio"
}
func (*ConstructorMessagesTranscribedAudio_CFB9D957) isBoxedMessagesTranscribedAudio() {}
func NewConstructorMessagesTranscribedAudio_CFB9D957() *ConstructorMessagesTranscribedAudio_CFB9D957 {
	return &ConstructorMessagesTranscribedAudio_CFB9D957{}
}

type ConstructorMessagesTranslateResult_33DB32F8 struct {
	FResult1 []core.Value
}

func (*ConstructorMessagesTranslateResult_33DB32F8) TLID() uint32 { return 0x33db32f8 }
func (*ConstructorMessagesTranslateResult_33DB32F8) TLName() string {
	return "messages.translateResult"
}
func (*ConstructorMessagesTranslateResult_33DB32F8) isBoxedMessagesTranslatedText() {}
func NewConstructorMessagesTranslateResult_33DB32F8() *ConstructorMessagesTranslateResult_33DB32F8 {
	return &ConstructorMessagesTranslateResult_33DB32F8{}
}

type MethodMessagesTranslateRichMessage_1A542004 struct {
	FFlags1  uint32
	FPeer2   core.Value
	FId3     *[]int32
	FText4   *[]core.Value
	FToLang5 core.String
	FTone6   *core.String
}

func (*MethodMessagesTranslateRichMessage_1A542004) TLID() uint32 { return 0x1a542004 }
func (*MethodMessagesTranslateRichMessage_1A542004) TLName() string {
	return "messages.translateRichMessage"
}
func NewMethodMessagesTranslateRichMessage_1A542004() *MethodMessagesTranslateRichMessage_1A542004 {
	return &MethodMessagesTranslateRichMessage_1A542004{}
}

type MethodMessagesTranslateText_A5EEC345 struct {
	FFlags1  uint32
	FPeer2   core.Value
	FId3     *[]int32
	FText4   *[]core.Value
	FToLang5 core.String
	FTone6   *core.String
}

func (*MethodMessagesTranslateText_A5EEC345) TLID() uint32   { return 0xa5eec345 }
func (*MethodMessagesTranslateText_A5EEC345) TLName() string { return "messages.translateText" }
func NewMethodMessagesTranslateText_A5EEC345() *MethodMessagesTranslateText_A5EEC345 {
	return &MethodMessagesTranslateText_A5EEC345{}
}

type ConstructorMessagesTranslatedRichMessage_4203998F struct {
	FResult1 []core.Value
}

func (*ConstructorMessagesTranslatedRichMessage_4203998F) TLID() uint32 { return 0x4203998f }
func (*ConstructorMessagesTranslatedRichMessage_4203998F) TLName() string {
	return "messages.translatedRichMessage"
}
func (*ConstructorMessagesTranslatedRichMessage_4203998F) isBoxedMessagesTranslatedRichMessage() {}
func NewConstructorMessagesTranslatedRichMessage_4203998F() *ConstructorMessagesTranslatedRichMessage_4203998F {
	return &ConstructorMessagesTranslatedRichMessage_4203998F{}
}

type MethodMessagesUninstallStickerSet_F96E55DE struct {
	FStickerset1 core.Value
}

func (*MethodMessagesUninstallStickerSet_F96E55DE) TLID() uint32 { return 0xf96e55de }
func (*MethodMessagesUninstallStickerSet_F96E55DE) TLName() string {
	return "messages.uninstallStickerSet"
}
func NewMethodMessagesUninstallStickerSet_F96E55DE() *MethodMessagesUninstallStickerSet_F96E55DE {
	return &MethodMessagesUninstallStickerSet_F96E55DE{}
}

type MethodMessagesUnpinAllMessages_062DD747 struct {
	FFlags1       uint32
	FPeer2        core.Value
	FTopMsgId3    *int32
	FSavedPeerId4 core.Value
}

func (*MethodMessagesUnpinAllMessages_062DD747) TLID() uint32   { return 0x062dd747 }
func (*MethodMessagesUnpinAllMessages_062DD747) TLName() string { return "messages.unpinAllMessages" }
func NewMethodMessagesUnpinAllMessages_062DD747() *MethodMessagesUnpinAllMessages_062DD747 {
	return &MethodMessagesUnpinAllMessages_062DD747{}
}

type MethodMessagesUpdateDialogFilter_1AD4A04A struct {
	FFlags1  uint32
	FId2     int32
	FFilter3 core.Value
}

func (*MethodMessagesUpdateDialogFilter_1AD4A04A) TLID() uint32 { return 0x1ad4a04a }
func (*MethodMessagesUpdateDialogFilter_1AD4A04A) TLName() string {
	return "messages.updateDialogFilter"
}
func NewMethodMessagesUpdateDialogFilter_1AD4A04A() *MethodMessagesUpdateDialogFilter_1AD4A04A {
	return &MethodMessagesUpdateDialogFilter_1AD4A04A{}
}

type MethodMessagesUpdateDialogFiltersOrder_C563C1E4 struct {
	FOrder1 []int32
}

func (*MethodMessagesUpdateDialogFiltersOrder_C563C1E4) TLID() uint32 { return 0xc563c1e4 }
func (*MethodMessagesUpdateDialogFiltersOrder_C563C1E4) TLName() string {
	return "messages.updateDialogFiltersOrder"
}
func NewMethodMessagesUpdateDialogFiltersOrder_C563C1E4() *MethodMessagesUpdateDialogFiltersOrder_C563C1E4 {
	return &MethodMessagesUpdateDialogFiltersOrder_C563C1E4{}
}

type MethodMessagesUpdatePinnedForumTopic_175DF251 struct {
	FPeer1    core.Value
	FTopicId2 int32
	FPinned3  core.Value
}

func (*MethodMessagesUpdatePinnedForumTopic_175DF251) TLID() uint32 { return 0x175df251 }
func (*MethodMessagesUpdatePinnedForumTopic_175DF251) TLName() string {
	return "messages.updatePinnedForumTopic"
}
func NewMethodMessagesUpdatePinnedForumTopic_175DF251() *MethodMessagesUpdatePinnedForumTopic_175DF251 {
	return &MethodMessagesUpdatePinnedForumTopic_175DF251{}
}

type MethodMessagesUpdatePinnedMessage_D2AAF7EC struct {
	FFlags1     uint32
	FSilent2    bool
	FUnpin3     bool
	FPmOneside4 bool
	FPeer5      core.Value
	FId6        int32
}

func (*MethodMessagesUpdatePinnedMessage_D2AAF7EC) TLID() uint32 { return 0xd2aaf7ec }
func (*MethodMessagesUpdatePinnedMessage_D2AAF7EC) TLName() string {
	return "messages.updatePinnedMessage"
}
func NewMethodMessagesUpdatePinnedMessage_D2AAF7EC() *MethodMessagesUpdatePinnedMessage_D2AAF7EC {
	return &MethodMessagesUpdatePinnedMessage_D2AAF7EC{}
}

type MethodMessagesUpdateSavedReactionTag_60297DEC struct {
	FFlags1    uint32
	FReaction2 core.Value
	FTitle3    *core.String
}

func (*MethodMessagesUpdateSavedReactionTag_60297DEC) TLID() uint32 { return 0x60297dec }
func (*MethodMessagesUpdateSavedReactionTag_60297DEC) TLName() string {
	return "messages.updateSavedReactionTag"
}
func NewMethodMessagesUpdateSavedReactionTag_60297DEC() *MethodMessagesUpdateSavedReactionTag_60297DEC {
	return &MethodMessagesUpdateSavedReactionTag_60297DEC{}
}

type MethodMessagesUploadEncryptedFile_5057C497 struct {
	FPeer1 core.Value
	FFile2 core.Value
}

func (*MethodMessagesUploadEncryptedFile_5057C497) TLID() uint32 { return 0x5057c497 }
func (*MethodMessagesUploadEncryptedFile_5057C497) TLName() string {
	return "messages.uploadEncryptedFile"
}
func NewMethodMessagesUploadEncryptedFile_5057C497() *MethodMessagesUploadEncryptedFile_5057C497 {
	return &MethodMessagesUploadEncryptedFile_5057C497{}
}

type MethodMessagesUploadImportedMedia_2A862092 struct {
	FPeer1     core.Value
	FImportId2 int64
	FFileName3 core.String
	FMedia4    core.Value
}

func (*MethodMessagesUploadImportedMedia_2A862092) TLID() uint32 { return 0x2a862092 }
func (*MethodMessagesUploadImportedMedia_2A862092) TLName() string {
	return "messages.uploadImportedMedia"
}
func NewMethodMessagesUploadImportedMedia_2A862092() *MethodMessagesUploadImportedMedia_2A862092 {
	return &MethodMessagesUploadImportedMedia_2A862092{}
}

type MethodMessagesUploadMedia_14967978 struct {
	FFlags1                uint32
	FBusinessConnectionId2 *core.String
	FPeer3                 core.Value
	FMedia4                core.Value
}

func (*MethodMessagesUploadMedia_14967978) TLID() uint32   { return 0x14967978 }
func (*MethodMessagesUploadMedia_14967978) TLName() string { return "messages.uploadMedia" }
func NewMethodMessagesUploadMedia_14967978() *MethodMessagesUploadMedia_14967978 {
	return &MethodMessagesUploadMedia_14967978{}
}

type MethodMessagesViewSponsoredMessage_269E3643 struct {
	FRandomId1 core.Bytes
}

func (*MethodMessagesViewSponsoredMessage_269E3643) TLID() uint32 { return 0x269e3643 }
func (*MethodMessagesViewSponsoredMessage_269E3643) TLName() string {
	return "messages.viewSponsoredMessage"
}
func NewMethodMessagesViewSponsoredMessage_269E3643() *MethodMessagesViewSponsoredMessage_269E3643 {
	return &MethodMessagesViewSponsoredMessage_269E3643{}
}

type ConstructorMessagesVotesList_4899484E struct {
	FFlags1      uint32
	FCount2      int32
	FVotes3      []core.Value
	FChats4      []core.Value
	FUsers5      []core.Value
	FNextOffset6 *core.String
}

func (*ConstructorMessagesVotesList_4899484E) TLID() uint32              { return 0x4899484e }
func (*ConstructorMessagesVotesList_4899484E) TLName() string            { return "messages.votesList" }
func (*ConstructorMessagesVotesList_4899484E) isBoxedMessagesVotesList() {}
func NewConstructorMessagesVotesList_4899484E() *ConstructorMessagesVotesList_4899484E {
	return &ConstructorMessagesVotesList_4899484E{}
}

type ConstructorMessagesWebPage_FD5E12BD struct {
	FWebpage1 core.Value
	FChats2   []core.Value
	FUsers3   []core.Value
}

func (*ConstructorMessagesWebPage_FD5E12BD) TLID() uint32            { return 0xfd5e12bd }
func (*ConstructorMessagesWebPage_FD5E12BD) TLName() string          { return "messages.webPage" }
func (*ConstructorMessagesWebPage_FD5E12BD) isBoxedMessagesWebPage() {}
func NewConstructorMessagesWebPage_FD5E12BD() *ConstructorMessagesWebPage_FD5E12BD {
	return &ConstructorMessagesWebPage_FD5E12BD{}
}

type ConstructorMessagesWebPagePreview_8C9A88AC struct {
	FMedia1 core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorMessagesWebPagePreview_8C9A88AC) TLID() uint32                   { return 0x8c9a88ac }
func (*ConstructorMessagesWebPagePreview_8C9A88AC) TLName() string                 { return "messages.webPagePreview" }
func (*ConstructorMessagesWebPagePreview_8C9A88AC) isBoxedMessagesWebPagePreview() {}
func NewConstructorMessagesWebPagePreview_8C9A88AC() *ConstructorMessagesWebPagePreview_8C9A88AC {
	return &ConstructorMessagesWebPagePreview_8C9A88AC{}
}

type ConstructorMessagesWidgetPublicData_04493BFF struct {
	FHash1   int64
	FData2   core.String
	FPeriod3 int32
}

func (*ConstructorMessagesWidgetPublicData_04493BFF) TLID() uint32 { return 0x04493bff }
func (*ConstructorMessagesWidgetPublicData_04493BFF) TLName() string {
	return "messages.widgetPublicData"
}
func (*ConstructorMessagesWidgetPublicData_04493BFF) isBoxedMessagesWidgetPublicData() {}
func NewConstructorMessagesWidgetPublicData_04493BFF() *ConstructorMessagesWidgetPublicData_04493BFF {
	return &ConstructorMessagesWidgetPublicData_04493BFF{}
}

type ConstructorMessagesWidgetPublicDataNotModified_B9196E57 struct {
	FPeriod1 int32
}

func (*ConstructorMessagesWidgetPublicDataNotModified_B9196E57) TLID() uint32 { return 0xb9196e57 }
func (*ConstructorMessagesWidgetPublicDataNotModified_B9196E57) TLName() string {
	return "messages.widgetPublicDataNotModified"
}
func (*ConstructorMessagesWidgetPublicDataNotModified_B9196E57) isBoxedMessagesWidgetPublicData() {}
func NewConstructorMessagesWidgetPublicDataNotModified_B9196E57() *ConstructorMessagesWidgetPublicDataNotModified_B9196E57 {
	return &ConstructorMessagesWidgetPublicDataNotModified_B9196E57{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "messages.myStickers", Constructor: 0xfaff629d, Result: "messages.MyStickers", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "sets", Type: "Vector<StickerSetCovered>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesMyStickers_FAFF629D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.peerDialogs", Constructor: 0x3371c354, Result: "messages.PeerDialogs", Function: false, Fields: []core.Field{{Name: "dialogs", Type: "Vector<Dialog>", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}, {Name: "state", Type: "updates.State", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorMessagesPeerDialogs_3371C354{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.peerSettings", Constructor: 0x6880b94d, Result: "messages.PeerSettings", Function: false, Fields: []core.Field{{Name: "settings", Type: "PeerSettings", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesPeerSettings_6880B94D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.preparedInlineMessage", Constructor: 0xff57708d, Result: "messages.PreparedInlineMessage", Function: false, Fields: []core.Field{{Name: "query_id", Type: "long", Flag: -1, Index: 0}, {Name: "result", Type: "BotInlineResult", Flag: -1, Index: 1}, {Name: "peer_types", Type: "Vector<InlineQueryPeerType>", Flag: -1, Index: 2}, {Name: "cache_time", Type: "int", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorMessagesPreparedInlineMessage_FF57708D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.prolongWebView", Constructor: 0xb0d81a83, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 3}, {Name: "query_id", Type: "long", Flag: -1, Index: 4}, {Name: "reply_to", Type: "flags.0?InputReplyTo", Flag: 0, Index: 5}, {Name: "send_as", Type: "flags.13?InputPeer", Flag: 13, Index: 6}}}, func() core.Value { return &MethodMessagesProlongWebView_B0D81A83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.quickReplies", Constructor: 0xc68d6695, Result: "messages.QuickReplies", Function: false, Fields: []core.Field{{Name: "quick_replies", Type: "Vector<QuickReply>", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesQuickReplies_C68D6695{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.quickRepliesNotModified", Constructor: 0x5f91eb5b, Result: "messages.QuickReplies", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesQuickRepliesNotModified_5F91EB5B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.rateTranscribedAudio", Constructor: 0x7f1d072f, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "transcription_id", Type: "long", Flag: -1, Index: 2}, {Name: "good", Type: "Bool", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesRateTranscribedAudio_7F1D072F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reactions", Constructor: 0xeafdf716, Result: "messages.Reactions", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "reactions", Type: "Vector<Reaction>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesReactions_EAFDF716{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reactionsNotModified", Constructor: 0xb06fdbdf, Result: "messages.Reactions", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesReactionsNotModified_B06FDBDF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readDiscussion", Constructor: 0xf731a9f4, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "read_max_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesReadDiscussion_F731A9F4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readEncryptedHistory", Constructor: 0x7f4b690a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 0}, {Name: "max_date", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesReadEncryptedHistory_7F4B690A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readFeaturedStickers", Constructor: 0x5b118126, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesReadFeaturedStickers_5B118126{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readHistory", Constructor: 0x0e306d3a, Result: "messages.AffectedMessages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "max_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesReadHistory_0E306D3A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readMentions", Constructor: 0x36e5bf4d, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}}}, func() core.Value { return &MethodMessagesReadMentions_36E5BF4D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readMessageContents", Constructor: 0x36a73f77, Result: "messages.AffectedMessages", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<int>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesReadMessageContents_36A73F77{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readPollVotes", Constructor: 0x1720b4d8, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}}}, func() core.Value { return &MethodMessagesReadPollVotes_1720B4D8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readReactions", Constructor: 0x9ec44f93, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "saved_peer_id", Type: "flags.1?InputPeer", Flag: 1, Index: 3}}}, func() core.Value { return &MethodMessagesReadReactions_9EC44F93{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.readSavedHistory", Constructor: 0xba4a3b5b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "parent_peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "max_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesReadSavedHistory_BA4A3B5B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.receivedMessages", Constructor: 0x05a954c0, Result: "Vector<ReceivedNotifyMessage>", Function: true, Fields: []core.Field{{Name: "max_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesReceivedMessages_05A954C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.receivedQueue", Constructor: 0x55a5bb66, Result: "Vector<long>", Function: true, Fields: []core.Field{{Name: "max_qts", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesReceivedQueue_55A5BB66{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.recentStickers", Constructor: 0x88d37c56, Result: "messages.RecentStickers", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "packs", Type: "Vector<StickerPack>", Flag: -1, Index: 1}, {Name: "stickers", Type: "Vector<Document>", Flag: -1, Index: 2}, {Name: "dates", Type: "Vector<int>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesRecentStickers_88D37C56{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.recentStickersNotModified", Constructor: 0x0b17f890, Result: "messages.RecentStickers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesRecentStickersNotModified_0B17F890{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reorderPinnedDialogs", Constructor: 0x3b1adf37, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "folder_id", Type: "int", Flag: -1, Index: 2}, {Name: "order", Type: "Vector<InputDialogPeer>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesReorderPinnedDialogs_3B1ADF37{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reorderPinnedForumTopics", Constructor: 0x0e7841f0, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "order", Type: "Vector<int>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesReorderPinnedForumTopics_0E7841F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reorderPinnedSavedDialogs", Constructor: 0x8b716587, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "order", Type: "Vector<InputDialogPeer>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesReorderPinnedSavedDialogs_8B716587{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reorderQuickReplies", Constructor: 0x60331907, Result: "Bool", Function: true, Fields: []core.Field{{Name: "order", Type: "Vector<int>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesReorderQuickReplies_60331907{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reorderStickerSets", Constructor: 0x78337739, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "masks", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojis", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "order", Type: "Vector<long>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesReorderStickerSets_78337739{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.report", Constructor: 0xfc78af9b, Result: "ReportResult", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}, {Name: "option", Type: "bytes", Flag: -1, Index: 2}, {Name: "message", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesReport_FC78AF9B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reportEncryptedSpam", Constructor: 0x4b0c8c0f, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesReportEncryptedSpam_4B0C8C0F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reportMessagesDelivery", Constructor: 0x5a6d7395, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "push", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesReportMessagesDelivery_5A6D7395{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reportMusicListen", Constructor: 0xddbcd819, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "InputDocument", Flag: -1, Index: 0}, {Name: "listened_duration", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesReportMusicListen_DDBCD819{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reportReaction", Constructor: 0x3f64c076, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "reaction_peer", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesReportReaction_3F64C076{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reportReadMetrics", Constructor: 0x4067c5e6, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "metrics", Type: "Vector<InputMessageReadMetric>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesReportReadMetrics_4067C5E6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reportSpam", Constructor: 0xcf1592db, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesReportSpam_CF1592DB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.reportSponsoredMessage", Constructor: 0x12cbf0c4, Result: "channels.SponsoredMessageReportResult", Function: true, Fields: []core.Field{{Name: "random_id", Type: "bytes", Flag: -1, Index: 0}, {Name: "option", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesReportSponsoredMessage_12CBF0C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.requestAppWebView", Constructor: 0x53618bce, Result: "WebViewResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "write_allowed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "compact", Type: "flags.7?true", Flag: 7, Index: 2}, {Name: "fullscreen", Type: "flags.8?true", Flag: 8, Index: 3}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "app", Type: "InputBotApp", Flag: -1, Index: 5}, {Name: "start_param", Type: "flags.1?string", Flag: 1, Index: 6}, {Name: "theme_params", Type: "flags.2?DataJSON", Flag: 2, Index: 7}, {Name: "platform", Type: "string", Flag: -1, Index: 8}}}, func() core.Value { return &MethodMessagesRequestAppWebView_53618BCE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.requestChatJoinWebView", Constructor: 0xba9ee679, Result: "WebViewResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "theme_params", Type: "flags.0?DataJSON", Flag: 0, Index: 2}, {Name: "platform", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesRequestChatJoinWebView_BA9EE679{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.requestEncryption", Constructor: 0xf64daf43, Result: "EncryptedChat", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "random_id", Type: "int", Flag: -1, Index: 1}, {Name: "g_a", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesRequestEncryption_F64DAF43{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.requestMainWebView", Constructor: 0xc9e01e7b, Result: "WebViewResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "compact", Type: "flags.7?true", Flag: 7, Index: 1}, {Name: "fullscreen", Type: "flags.8?true", Flag: 8, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 4}, {Name: "start_param", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "theme_params", Type: "flags.0?DataJSON", Flag: 0, Index: 6}, {Name: "platform", Type: "string", Flag: -1, Index: 7}}}, func() core.Value { return &MethodMessagesRequestMainWebView_C9E01E7B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.requestSimpleWebView", Constructor: 0x413a3e73, Result: "WebViewResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "from_switch_webview", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "from_side_menu", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "compact", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "fullscreen", Type: "flags.8?true", Flag: 8, Index: 4}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 5}, {Name: "url", Type: "flags.3?string", Flag: 3, Index: 6}, {Name: "start_param", Type: "flags.4?string", Flag: 4, Index: 7}, {Name: "theme_params", Type: "flags.0?DataJSON", Flag: 0, Index: 8}, {Name: "platform", Type: "string", Flag: -1, Index: 9}}}, func() core.Value { return &MethodMessagesRequestSimpleWebView_413A3E73{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.requestUrlAuth", Constructor: 0x894cc99c, Result: "UrlAuthResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.1?InputPeer", Flag: 1, Index: 1}, {Name: "msg_id", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "button_id", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "url", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "in_app_origin", Type: "flags.3?string", Flag: 3, Index: 5}}}, func() core.Value { return &MethodMessagesRequestUrlAuth_894CC99C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.requestWebView", Constructor: 0x269dc2c1, Result: "WebViewResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "from_bot_menu", Type: "flags.4?true", Flag: 4, Index: 1}, {Name: "silent", Type: "flags.5?true", Flag: 5, Index: 2}, {Name: "compact", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "fullscreen", Type: "flags.8?true", Flag: 8, Index: 4}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 5}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 6}, {Name: "url", Type: "flags.1?string", Flag: 1, Index: 7}, {Name: "start_param", Type: "flags.3?string", Flag: 3, Index: 8}, {Name: "theme_params", Type: "flags.2?DataJSON", Flag: 2, Index: 9}, {Name: "platform", Type: "string", Flag: -1, Index: 10}, {Name: "reply_to", Type: "flags.0?InputReplyTo", Flag: 0, Index: 11}, {Name: "send_as", Type: "flags.13?InputPeer", Flag: 13, Index: 12}}}, func() core.Value { return &MethodMessagesRequestWebView_269DC2C1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.saveDefaultSendAs", Constructor: 0xccfddf96, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "send_as", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSaveDefaultSendAs_CCFDDF96{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.saveDraft", Constructor: 0xad0fa15c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_webpage", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "invert_media", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "reply_to", Type: "flags.4?InputReplyTo", Flag: 4, Index: 3}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "message", Type: "string", Flag: -1, Index: 5}, {Name: "entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 6}, {Name: "media", Type: "flags.5?InputMedia", Flag: 5, Index: 7}, {Name: "effect", Type: "flags.7?long", Flag: 7, Index: 8}, {Name: "suggested_post", Type: "flags.8?SuggestedPost", Flag: 8, Index: 9}, {Name: "rich_message", Type: "flags.9?InputRichMessage", Flag: 9, Index: 10}}}, func() core.Value { return &MethodMessagesSaveDraft_AD0FA15C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.saveGif", Constructor: 0x327a30cb, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "InputDocument", Flag: -1, Index: 0}, {Name: "unsave", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSaveGif_327A30CB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savePreparedInlineMessage", Constructor: 0xf21f7f2f, Result: "messages.BotPreparedInlineMessage", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "result", Type: "InputBotInlineResult", Flag: -1, Index: 1}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 2}, {Name: "peer_types", Type: "flags.0?Vector<InlineQueryPeerType>", Flag: 0, Index: 3}}}, func() core.Value { return &MethodMessagesSavePreparedInlineMessage_F21F7F2F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.saveRecentSticker", Constructor: 0x392718f8, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "attached", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "InputDocument", Flag: -1, Index: 2}, {Name: "unsave", Type: "Bool", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesSaveRecentSticker_392718F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savedDialogs", Constructor: 0xf83ae221, Result: "messages.SavedDialogs", Function: false, Fields: []core.Field{{Name: "dialogs", Type: "Vector<SavedDialog>", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesSavedDialogs_F83AE221{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savedDialogsNotModified", Constructor: 0xc01f6fe8, Result: "messages.SavedDialogs", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesSavedDialogsNotModified_C01F6FE8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savedDialogsSlice", Constructor: 0x44ba9dd9, Result: "messages.SavedDialogs", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "dialogs", Type: "Vector<SavedDialog>", Flag: -1, Index: 1}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorMessagesSavedDialogsSlice_44BA9DD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savedGifs", Constructor: 0x84a02a0d, Result: "messages.SavedGifs", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "gifs", Type: "Vector<Document>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesSavedGifs_84A02A0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savedGifsNotModified", Constructor: 0xe8025ca2, Result: "messages.SavedGifs", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesSavedGifsNotModified_E8025CA2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savedReactionTags", Constructor: 0x3259950a, Result: "messages.SavedReactionTags", Function: false, Fields: []core.Field{{Name: "tags", Type: "Vector<SavedReactionTag>", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesSavedReactionTags_3259950A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.savedReactionTagsNotModified", Constructor: 0x889b59ef, Result: "messages.SavedReactionTags", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesSavedReactionTagsNotModified_889B59EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.search", Constructor: 0x29ee847a, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "q", Type: "string", Flag: -1, Index: 2}, {Name: "from_id", Type: "flags.0?InputPeer", Flag: 0, Index: 3}, {Name: "saved_peer_id", Type: "flags.2?InputPeer", Flag: 2, Index: 4}, {Name: "saved_reaction", Type: "flags.3?Vector<Reaction>", Flag: 3, Index: 5}, {Name: "top_msg_id", Type: "flags.1?int", Flag: 1, Index: 6}, {Name: "filter", Type: "MessagesFilter", Flag: -1, Index: 7}, {Name: "min_date", Type: "int", Flag: -1, Index: 8}, {Name: "max_date", Type: "int", Flag: -1, Index: 9}, {Name: "offset_id", Type: "int", Flag: -1, Index: 10}, {Name: "add_offset", Type: "int", Flag: -1, Index: 11}, {Name: "limit", Type: "int", Flag: -1, Index: 12}, {Name: "max_id", Type: "int", Flag: -1, Index: 13}, {Name: "min_id", Type: "int", Flag: -1, Index: 14}, {Name: "hash", Type: "long", Flag: -1, Index: 15}}}, func() core.Value { return &MethodMessagesSearch_29EE847A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchCounter", Constructor: 0xe844ebff, Result: "messages.SearchCounter", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "inexact", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "filter", Type: "MessagesFilter", Flag: -1, Index: 2}, {Name: "count", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesSearchCounter_E844EBFF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchCustomEmoji", Constructor: 0x2c11c0d7, Result: "EmojiList", Function: true, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSearchCustomEmoji_2C11C0D7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchEmojiStickerSets", Constructor: 0x92b4494c, Result: "messages.FoundStickerSets", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "exclude_featured", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "q", Type: "string", Flag: -1, Index: 2}, {Name: "hash", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesSearchEmojiStickerSets_92B4494C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchGlobal", Constructor: 0x6126a43c, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "broadcasts_only", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "groups_only", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "users_only", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "folder_id", Type: "flags.0?int", Flag: 0, Index: 4}, {Name: "community", Type: "flags.4?InputChannel", Flag: 4, Index: 5}, {Name: "q", Type: "string", Flag: -1, Index: 6}, {Name: "filter", Type: "MessagesFilter", Flag: -1, Index: 7}, {Name: "min_date", Type: "int", Flag: -1, Index: 8}, {Name: "max_date", Type: "int", Flag: -1, Index: 9}, {Name: "offset_rate", Type: "int", Flag: -1, Index: 10}, {Name: "offset_peer", Type: "InputPeer", Flag: -1, Index: 11}, {Name: "offset_id", Type: "int", Flag: -1, Index: 12}, {Name: "limit", Type: "int", Flag: -1, Index: 13}}}, func() core.Value { return &MethodMessagesSearchGlobal_6126A43C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchResultsCalendar", Constructor: 0x147ee23c, Result: "messages.SearchResultsCalendar", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "inexact", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "count", Type: "int", Flag: -1, Index: 2}, {Name: "min_date", Type: "int", Flag: -1, Index: 3}, {Name: "min_msg_id", Type: "int", Flag: -1, Index: 4}, {Name: "offset_id_offset", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "periods", Type: "Vector<SearchResultsCalendarPeriod>", Flag: -1, Index: 6}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 7}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 8}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 9}}}, func() core.Value { return &ConstructorMessagesSearchResultsCalendar_147EE23C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchResultsPositions", Constructor: 0x53b22baf, Result: "messages.SearchResultsPositions", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "positions", Type: "Vector<SearchResultsPosition>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesSearchResultsPositions_53B22BAF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchSentMedia", Constructor: 0x107e31a0, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "q", Type: "string", Flag: -1, Index: 0}, {Name: "filter", Type: "MessagesFilter", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesSearchSentMedia_107E31A0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchStickerSets", Constructor: 0x35705b8a, Result: "messages.FoundStickerSets", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "exclude_featured", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "q", Type: "string", Flag: -1, Index: 2}, {Name: "hash", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesSearchStickerSets_35705B8A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.searchStickers", Constructor: 0x29b1c66a, Result: "messages.FoundStickers", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "emojis", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "q", Type: "string", Flag: -1, Index: 2}, {Name: "emoticon", Type: "string", Flag: -1, Index: 3}, {Name: "lang_code", Type: "Vector<string>", Flag: -1, Index: 4}, {Name: "offset", Type: "int", Flag: -1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}, {Name: "hash", Type: "long", Flag: -1, Index: 7}}}, func() core.Value { return &MethodMessagesSearchStickers_29B1C66A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendBotRequestedPeer", Constructor: 0x6c5cf2a7, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "webapp_req_id", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "button_id", Type: "int", Flag: -1, Index: 4}, {Name: "requested_peers", Type: "Vector<InputPeer>", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesSendBotRequestedPeer_6C5CF2A7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendEncrypted", Constructor: 0x44fa7a15, Result: "messages.SentEncryptedMessage", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 2}, {Name: "random_id", Type: "long", Flag: -1, Index: 3}, {Name: "data", Type: "bytes", Flag: -1, Index: 4}}}, func() core.Value { return &MethodMessagesSendEncrypted_44FA7A15{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendEncryptedFile", Constructor: 0x5559481d, Result: "messages.SentEncryptedMessage", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 2}, {Name: "random_id", Type: "long", Flag: -1, Index: 3}, {Name: "data", Type: "bytes", Flag: -1, Index: 4}, {Name: "file", Type: "InputEncryptedFile", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesSendEncryptedFile_5559481D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendEncryptedService", Constructor: 0x32d439a4, Result: "messages.SentEncryptedMessage", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 0}, {Name: "random_id", Type: "long", Flag: -1, Index: 1}, {Name: "data", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesSendEncryptedService_32D439A4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendInlineBotResult", Constructor: 0xc0cf7646, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "background", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "clear_draft", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "hide_via", Type: "flags.11?true", Flag: 11, Index: 4}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 5}, {Name: "reply_to", Type: "flags.0?InputReplyTo", Flag: 0, Index: 6}, {Name: "random_id", Type: "long", Flag: -1, Index: 7}, {Name: "query_id", Type: "long", Flag: -1, Index: 8}, {Name: "id", Type: "string", Flag: -1, Index: 9}, {Name: "schedule_date", Type: "flags.10?int", Flag: 10, Index: 10}, {Name: "send_as", Type: "flags.13?InputPeer", Flag: 13, Index: 11}, {Name: "quick_reply_shortcut", Type: "flags.17?InputQuickReplyShortcut", Flag: 17, Index: 12}, {Name: "allow_paid_stars", Type: "flags.21?long", Flag: 21, Index: 13}}}, func() core.Value { return &MethodMessagesSendInlineBotResult_C0CF7646{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendMedia", Constructor: 0x0330e77f, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "background", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "clear_draft", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "noforwards", Type: "flags.14?true", Flag: 14, Index: 4}, {Name: "update_stickersets_order", Type: "flags.15?true", Flag: 15, Index: 5}, {Name: "invert_media", Type: "flags.16?true", Flag: 16, Index: 6}, {Name: "allow_paid_floodskip", Type: "flags.19?true", Flag: 19, Index: 7}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 8}, {Name: "reply_to", Type: "flags.0?InputReplyTo", Flag: 0, Index: 9}, {Name: "media", Type: "InputMedia", Flag: -1, Index: 10}, {Name: "message", Type: "string", Flag: -1, Index: 11}, {Name: "random_id", Type: "long", Flag: -1, Index: 12}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 13}, {Name: "entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 14}, {Name: "schedule_date", Type: "flags.10?int", Flag: 10, Index: 15}, {Name: "schedule_repeat_period", Type: "flags.24?int", Flag: 24, Index: 16}, {Name: "send_as", Type: "flags.13?InputPeer", Flag: 13, Index: 17}, {Name: "quick_reply_shortcut", Type: "flags.17?InputQuickReplyShortcut", Flag: 17, Index: 18}, {Name: "effect", Type: "flags.18?long", Flag: 18, Index: 19}, {Name: "allow_paid_stars", Type: "flags.21?long", Flag: 21, Index: 20}, {Name: "suggested_post", Type: "flags.22?SuggestedPost", Flag: 22, Index: 21}}}, func() core.Value { return &MethodMessagesSendMedia_0330E77F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendMessage", Constructor: 0xfef48f62, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_webpage", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "silent", Type: "flags.5?true", Flag: 5, Index: 2}, {Name: "background", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "clear_draft", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "noforwards", Type: "flags.14?true", Flag: 14, Index: 5}, {Name: "update_stickersets_order", Type: "flags.15?true", Flag: 15, Index: 6}, {Name: "invert_media", Type: "flags.16?true", Flag: 16, Index: 7}, {Name: "allow_paid_floodskip", Type: "flags.19?true", Flag: 19, Index: 8}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 9}, {Name: "reply_to", Type: "flags.0?InputReplyTo", Flag: 0, Index: 10}, {Name: "message", Type: "string", Flag: -1, Index: 11}, {Name: "random_id", Type: "long", Flag: -1, Index: 12}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 13}, {Name: "entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 14}, {Name: "schedule_date", Type: "flags.10?int", Flag: 10, Index: 15}, {Name: "schedule_repeat_period", Type: "flags.24?int", Flag: 24, Index: 16}, {Name: "send_as", Type: "flags.13?InputPeer", Flag: 13, Index: 17}, {Name: "quick_reply_shortcut", Type: "flags.17?InputQuickReplyShortcut", Flag: 17, Index: 18}, {Name: "effect", Type: "flags.18?long", Flag: 18, Index: 19}, {Name: "allow_paid_stars", Type: "flags.21?long", Flag: 21, Index: 20}, {Name: "suggested_post", Type: "flags.22?SuggestedPost", Flag: 22, Index: 21}, {Name: "rich_message", Type: "flags.23?InputRichMessage", Flag: 23, Index: 22}}}, func() core.Value { return &MethodMessagesSendMessage_FEF48F62{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendMultiMedia", Constructor: 0x1bf89d74, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "background", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "clear_draft", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "noforwards", Type: "flags.14?true", Flag: 14, Index: 4}, {Name: "update_stickersets_order", Type: "flags.15?true", Flag: 15, Index: 5}, {Name: "invert_media", Type: "flags.16?true", Flag: 16, Index: 6}, {Name: "allow_paid_floodskip", Type: "flags.19?true", Flag: 19, Index: 7}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 8}, {Name: "reply_to", Type: "flags.0?InputReplyTo", Flag: 0, Index: 9}, {Name: "multi_media", Type: "Vector<InputSingleMedia>", Flag: -1, Index: 10}, {Name: "schedule_date", Type: "flags.10?int", Flag: 10, Index: 11}, {Name: "send_as", Type: "flags.13?InputPeer", Flag: 13, Index: 12}, {Name: "quick_reply_shortcut", Type: "flags.17?InputQuickReplyShortcut", Flag: 17, Index: 13}, {Name: "effect", Type: "flags.18?long", Flag: 18, Index: 14}, {Name: "allow_paid_stars", Type: "flags.21?long", Flag: 21, Index: 15}}}, func() core.Value { return &MethodMessagesSendMultiMedia_1BF89D74{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendPaidReaction", Constructor: 0x58bbcb50, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "msg_id", Type: "int", Flag: -1, Index: 2}, {Name: "count", Type: "int", Flag: -1, Index: 3}, {Name: "random_id", Type: "long", Flag: -1, Index: 4}, {Name: "private", Type: "flags.0?PaidReactionPrivacy", Flag: 0, Index: 5}}}, func() core.Value { return &MethodMessagesSendPaidReaction_58BBCB50{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendQuickReplyMessages", Constructor: 0x6c750de1, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "shortcut_id", Type: "int", Flag: -1, Index: 1}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 2}, {Name: "random_id", Type: "Vector<long>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesSendQuickReplyMessages_6C750DE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendReaction", Constructor: 0xd30d78d4, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "big", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "add_to_recent", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "msg_id", Type: "int", Flag: -1, Index: 4}, {Name: "reaction", Type: "flags.0?Vector<Reaction>", Flag: 0, Index: 5}}}, func() core.Value { return &MethodMessagesSendReaction_D30D78D4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendScheduledMessages", Constructor: 0xbd38850a, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSendScheduledMessages_BD38850A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendScreenshotNotification", Constructor: 0xa1405817, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "reply_to", Type: "InputReplyTo", Flag: -1, Index: 1}, {Name: "random_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesSendScreenshotNotification_A1405817{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendVote", Constructor: 0x10ea6184, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "options", Type: "Vector<bytes>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesSendVote_10EA6184{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendWebViewData", Constructor: 0xdc0242c8, Result: "Updates", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "random_id", Type: "long", Flag: -1, Index: 1}, {Name: "button_text", Type: "string", Flag: -1, Index: 2}, {Name: "data", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesSendWebViewData_DC0242C8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sendWebViewResultMessage", Constructor: 0x0a4314f5, Result: "WebViewMessageSent", Function: true, Fields: []core.Field{{Name: "bot_query_id", Type: "string", Flag: -1, Index: 0}, {Name: "result", Type: "InputBotInlineResult", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSendWebViewResultMessage_0A4314F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sentEncryptedFile", Constructor: 0x9493ff32, Result: "messages.SentEncryptedMessage", Function: false, Fields: []core.Field{{Name: "date", Type: "int", Flag: -1, Index: 0}, {Name: "file", Type: "EncryptedFile", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesSentEncryptedFile_9493FF32{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sentEncryptedMessage", Constructor: 0x560f8935, Result: "messages.SentEncryptedMessage", Function: false, Fields: []core.Field{{Name: "date", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesSentEncryptedMessage_560F8935{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setBotCallbackAnswer", Constructor: 0xd58f130a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "alert", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "query_id", Type: "long", Flag: -1, Index: 2}, {Name: "message", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "url", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "cache_time", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesSetBotCallbackAnswer_D58F130A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setBotGuestChatResult", Constructor: 0xb8f106e3, Result: "InputBotInlineMessageID", Function: true, Fields: []core.Field{{Name: "query_id", Type: "long", Flag: -1, Index: 0}, {Name: "result", Type: "InputBotInlineResult", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSetBotGuestChatResult_B8F106E3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setBotPrecheckoutResults", Constructor: 0x09c2dd95, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "success", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "query_id", Type: "long", Flag: -1, Index: 2}, {Name: "error", Type: "flags.0?string", Flag: 0, Index: 3}}}, func() core.Value { return &MethodMessagesSetBotPrecheckoutResults_09C2DD95{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setBotShippingResults", Constructor: 0xe5f672fa, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "error", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "shipping_options", Type: "flags.1?Vector<ShippingOption>", Flag: 1, Index: 3}}}, func() core.Value { return &MethodMessagesSetBotShippingResults_E5F672FA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setBotWidgetQueryAnswer", Constructor: 0xf8cdec6a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "result", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &MethodMessagesSetBotWidgetQueryAnswer_F8CDEC6A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setChatAvailableReactions", Constructor: 0x864b2581, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "available_reactions", Type: "ChatReactions", Flag: -1, Index: 2}, {Name: "reactions_limit", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "paid_enabled", Type: "flags.1?Bool", Flag: 1, Index: 4}}}, func() core.Value { return &MethodMessagesSetChatAvailableReactions_864B2581{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setChatTheme", Constructor: 0x081202c9, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "theme", Type: "InputChatTheme", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSetChatTheme_081202C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setChatWallPaper", Constructor: 0x8ffacae1, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "for_both", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "revert", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "wallpaper", Type: "flags.0?InputWallPaper", Flag: 0, Index: 4}, {Name: "settings", Type: "flags.2?WallPaperSettings", Flag: 2, Index: 5}, {Name: "id", Type: "flags.1?int", Flag: 1, Index: 6}}}, func() core.Value { return &MethodMessagesSetChatWallPaper_8FFACAE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setDefaultHistoryTTL", Constructor: 0x9eb51445, Result: "Bool", Function: true, Fields: []core.Field{{Name: "period", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesSetDefaultHistoryTTL_9EB51445{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setDefaultReaction", Constructor: 0x4f47a016, Result: "Bool", Function: true, Fields: []core.Field{{Name: "reaction", Type: "Reaction", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesSetDefaultReaction_4F47A016{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setEncryptedTyping", Constructor: 0x791451ed, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 0}, {Name: "typing", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSetEncryptedTyping_791451ED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setGameScore", Constructor: 0x8ef8ecc0, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "edit_message", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "force", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "id", Type: "int", Flag: -1, Index: 4}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 5}, {Name: "score", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &MethodMessagesSetGameScore_8EF8ECC0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setHistoryTTL", Constructor: 0xb80e5fe4, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "period", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSetHistoryTTL_B80E5FE4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setInlineBotResults", Constructor: 0xbb12a419, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "gallery", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "private", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "query_id", Type: "long", Flag: -1, Index: 3}, {Name: "results", Type: "Vector<InputBotInlineResult>", Flag: -1, Index: 4}, {Name: "cache_time", Type: "int", Flag: -1, Index: 5}, {Name: "next_offset", Type: "flags.2?string", Flag: 2, Index: 6}, {Name: "switch_pm", Type: "flags.3?InlineBotSwitchPM", Flag: 3, Index: 7}, {Name: "switch_webview", Type: "flags.4?InlineBotWebView", Flag: 4, Index: 8}}}, func() core.Value { return &MethodMessagesSetInlineBotResults_BB12A419{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setInlineGameScore", Constructor: 0x15ad9f64, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "edit_message", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "force", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "id", Type: "InputBotInlineMessageID", Flag: -1, Index: 3}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 4}, {Name: "score", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesSetInlineGameScore_15AD9F64{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setShareTheme", Constructor: 0x698a9b1a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "theme", Type: "ShareTheme", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesSetShareTheme_698A9B1A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.setTyping", Constructor: 0x58943ee2, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "action", Type: "SendMessageAction", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesSetTyping_58943EE2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sponsoredMessages", Constructor: 0xffda656d, Result: "messages.SponsoredMessages", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "posts_between", Type: "flags.0?int", Flag: 0, Index: 1}, {Name: "start_delay", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "between_delay", Type: "flags.2?int", Flag: 2, Index: 3}, {Name: "messages", Type: "Vector<SponsoredMessage>", Flag: -1, Index: 4}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 5}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorMessagesSponsoredMessages_FFDA656D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.sponsoredMessagesEmpty", Constructor: 0x1839490f, Result: "messages.SponsoredMessages", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesSponsoredMessagesEmpty_1839490F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.startBot", Constructor: 0xe6df7378, Result: "Updates", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "random_id", Type: "long", Flag: -1, Index: 2}, {Name: "start_param", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesStartBot_E6DF7378{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.startHistoryImport", Constructor: 0xb43df344, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "import_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesStartHistoryImport_B43DF344{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.stickerSet", Constructor: 0x6e153f16, Result: "messages.StickerSet", Function: false, Fields: []core.Field{{Name: "set", Type: "StickerSet", Flag: -1, Index: 0}, {Name: "packs", Type: "Vector<StickerPack>", Flag: -1, Index: 1}, {Name: "keywords", Type: "Vector<StickerKeyword>", Flag: -1, Index: 2}, {Name: "documents", Type: "Vector<Document>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesStickerSet_6E153F16{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.stickerSetInstallResultArchive", Constructor: 0x35e410a8, Result: "messages.StickerSetInstallResult", Function: false, Fields: []core.Field{{Name: "sets", Type: "Vector<StickerSetCovered>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesStickerSetInstallResultArchive_35E410A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.stickerSetInstallResultSuccess", Constructor: 0x38641628, Result: "messages.StickerSetInstallResult", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesStickerSetInstallResultSuccess_38641628{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.stickerSetNotModified", Constructor: 0xd3f924eb, Result: "messages.StickerSet", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesStickerSetNotModified_D3F924EB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.stickers", Constructor: 0x30a6ec7e, Result: "messages.Stickers", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "stickers", Type: "Vector<Document>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesStickers_30A6EC7E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.stickersNotModified", Constructor: 0xf1749a22, Result: "messages.Stickers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesStickersNotModified_F1749A22{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.summarizeText", Constructor: 0xabbbd346, Result: "TextWithEntities", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "to_lang", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "tone", Type: "flags.2?string", Flag: 2, Index: 4}}}, func() core.Value { return &MethodMessagesSummarizeText_ABBBD346{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleBotInAttachMenu", Constructor: 0x69f59d69, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "write_allowed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 2}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesToggleBotInAttachMenu_69F59D69{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleDialogFilterTags", Constructor: 0xfd2dda49, Result: "Bool", Function: true, Fields: []core.Field{{Name: "enabled", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesToggleDialogFilterTags_FD2DDA49{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleDialogPin", Constructor: 0xa731e257, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputDialogPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesToggleDialogPin_A731E257{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleNoForwards", Constructor: 0xb2081a35, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "enabled", Type: "Bool", Flag: -1, Index: 2}, {Name: "request_msg_id", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &MethodMessagesToggleNoForwards_B2081A35{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.togglePaidReactionPrivacy", Constructor: 0x435885b5, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "private", Type: "PaidReactionPrivacy", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesTogglePaidReactionPrivacy_435885B5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.togglePeerTranslations", Constructor: 0xe47cb579, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "disabled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesTogglePeerTranslations_E47CB579{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleSavedDialogPin", Constructor: 0xac81bbde, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputDialogPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesToggleSavedDialogPin_AC81BBDE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleStickerSets", Constructor: 0xb5052fea, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "uninstall", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "archive", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "unarchive", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "stickersets", Type: "Vector<InputStickerSet>", Flag: -1, Index: 4}}}, func() core.Value { return &MethodMessagesToggleStickerSets_B5052FEA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleSuggestedPostApproval", Constructor: 0x8107455c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reject", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "msg_id", Type: "int", Flag: -1, Index: 3}, {Name: "schedule_date", Type: "flags.0?int", Flag: 0, Index: 4}, {Name: "reject_comment", Type: "flags.2?string", Flag: 2, Index: 5}}}, func() core.Value { return &MethodMessagesToggleSuggestedPostApproval_8107455C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.toggleTodoCompleted", Constructor: 0xd3e03124, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "completed", Type: "Vector<int>", Flag: -1, Index: 2}, {Name: "incompleted", Type: "Vector<int>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesToggleTodoCompleted_D3E03124{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.transcribeAudio", Constructor: 0x269e9a49, Result: "messages.TranscribedAudio", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesTranscribeAudio_269E9A49{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.transcribeAudioFile", Constructor: 0x072d2ef7, Result: "messages.TranscribedAudio", Function: true, Fields: []core.Field{{Name: "file", Type: "InputFile", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesTranscribeAudioFile_072D2EF7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.transcribedAudio", Constructor: 0xcfb9d957, Result: "messages.TranscribedAudio", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pending", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "transcription_id", Type: "long", Flag: -1, Index: 2}, {Name: "text", Type: "string", Flag: -1, Index: 3}, {Name: "trial_remains_num", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "trial_remains_until_date", Type: "flags.1?int", Flag: 1, Index: 5}}}, func() core.Value { return &ConstructorMessagesTranscribedAudio_CFB9D957{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.translateResult", Constructor: 0x33db32f8, Result: "messages.TranslatedText", Function: false, Fields: []core.Field{{Name: "result", Type: "Vector<TextWithEntities>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesTranslateResult_33DB32F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.translateRichMessage", Constructor: 0x1a542004, Result: "messages.TranslatedRichMessage", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "id", Type: "flags.0?Vector<int>", Flag: 0, Index: 2}, {Name: "text", Type: "flags.1?Vector<InputRichMessage>", Flag: 1, Index: 3}, {Name: "to_lang", Type: "string", Flag: -1, Index: 4}, {Name: "tone", Type: "flags.2?string", Flag: 2, Index: 5}}}, func() core.Value { return &MethodMessagesTranslateRichMessage_1A542004{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.translateText", Constructor: 0xa5eec345, Result: "messages.TranslatedText", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "id", Type: "flags.0?Vector<int>", Flag: 0, Index: 2}, {Name: "text", Type: "flags.1?Vector<TextWithEntities>", Flag: 1, Index: 3}, {Name: "to_lang", Type: "string", Flag: -1, Index: 4}, {Name: "tone", Type: "flags.2?string", Flag: 2, Index: 5}}}, func() core.Value { return &MethodMessagesTranslateText_A5EEC345{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.translatedRichMessage", Constructor: 0x4203998f, Result: "messages.TranslatedRichMessage", Function: false, Fields: []core.Field{{Name: "result", Type: "Vector<RichMessage>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesTranslatedRichMessage_4203998F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.uninstallStickerSet", Constructor: 0xf96e55de, Result: "Bool", Function: true, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesUninstallStickerSet_F96E55DE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.unpinAllMessages", Constructor: 0x062dd747, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "saved_peer_id", Type: "flags.1?InputPeer", Flag: 1, Index: 3}}}, func() core.Value { return &MethodMessagesUnpinAllMessages_062DD747{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.updateDialogFilter", Constructor: 0x1ad4a04a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "filter", Type: "flags.0?DialogFilter", Flag: 0, Index: 2}}}, func() core.Value { return &MethodMessagesUpdateDialogFilter_1AD4A04A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.updateDialogFiltersOrder", Constructor: 0xc563c1e4, Result: "Bool", Function: true, Fields: []core.Field{{Name: "order", Type: "Vector<int>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesUpdateDialogFiltersOrder_C563C1E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.updatePinnedForumTopic", Constructor: 0x175df251, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "topic_id", Type: "int", Flag: -1, Index: 1}, {Name: "pinned", Type: "Bool", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesUpdatePinnedForumTopic_175DF251{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.updatePinnedMessage", Constructor: 0xd2aaf7ec, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "unpin", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "pm_oneside", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "id", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesUpdatePinnedMessage_D2AAF7EC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.updateSavedReactionTag", Constructor: 0x60297dec, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reaction", Type: "Reaction", Flag: -1, Index: 1}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &MethodMessagesUpdateSavedReactionTag_60297DEC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.uploadEncryptedFile", Constructor: 0x5057c497, Result: "EncryptedFile", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 0}, {Name: "file", Type: "InputEncryptedFile", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesUploadEncryptedFile_5057C497{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.uploadImportedMedia", Constructor: 0x2a862092, Result: "MessageMedia", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "import_id", Type: "long", Flag: -1, Index: 1}, {Name: "file_name", Type: "string", Flag: -1, Index: 2}, {Name: "media", Type: "InputMedia", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesUploadImportedMedia_2A862092{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.uploadMedia", Constructor: 0x14967978, Result: "MessageMedia", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "business_connection_id", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "media", Type: "InputMedia", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesUploadMedia_14967978{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.viewSponsoredMessage", Constructor: 0x269e3643, Result: "Bool", Function: true, Fields: []core.Field{{Name: "random_id", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesViewSponsoredMessage_269E3643{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.votesList", Constructor: 0x4899484e, Result: "messages.VotesList", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "votes", Type: "Vector<MessagePeerVote>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorMessagesVotesList_4899484E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.webPage", Constructor: 0xfd5e12bd, Result: "messages.WebPage", Function: false, Fields: []core.Field{{Name: "webpage", Type: "WebPage", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesWebPage_FD5E12BD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.webPagePreview", Constructor: 0x8c9a88ac, Result: "messages.WebPagePreview", Function: false, Fields: []core.Field{{Name: "media", Type: "MessageMedia", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesWebPagePreview_8C9A88AC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.widgetPublicData", Constructor: 0x04493bff, Result: "messages.WidgetPublicData", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "data", Type: "string", Flag: -1, Index: 1}, {Name: "period", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesWidgetPublicData_04493BFF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.widgetPublicDataNotModified", Constructor: 0xb9196e57, Result: "messages.WidgetPublicData", Function: false, Fields: []core.Field{{Name: "period", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesWidgetPublicDataNotModified_B9196E57{} }); err != nil {
		return err
	}
	return nil
}
