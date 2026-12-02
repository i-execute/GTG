package messages00

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedMessagesAffectedFoundMessages interface {
	core.Value
	isBoxedMessagesAffectedFoundMessages()
}
type BoxedMessagesAffectedHistory interface {
	core.Value
	isBoxedMessagesAffectedHistory()
}
type BoxedMessagesAffectedMessages interface {
	core.Value
	isBoxedMessagesAffectedMessages()
}
type BoxedMessagesAllStickers interface {
	core.Value
	isBoxedMessagesAllStickers()
}
type BoxedMessagesArchivedStickers interface {
	core.Value
	isBoxedMessagesArchivedStickers()
}
type BoxedMessagesAvailableEffects interface {
	core.Value
	isBoxedMessagesAvailableEffects()
}
type BoxedMessagesAvailableReactions interface {
	core.Value
	isBoxedMessagesAvailableReactions()
}
type BoxedMessagesBotApp interface {
	core.Value
	isBoxedMessagesBotApp()
}
type BoxedMessagesBotCallbackAnswer interface {
	core.Value
	isBoxedMessagesBotCallbackAnswer()
}
type BoxedMessagesBotPreparedInlineMessage interface {
	core.Value
	isBoxedMessagesBotPreparedInlineMessage()
}
type BoxedMessagesBotResults interface {
	core.Value
	isBoxedMessagesBotResults()
}
type BoxedMessagesBotWidgetQueryAnswer interface {
	core.Value
	isBoxedMessagesBotWidgetQueryAnswer()
}
type BoxedMessagesChatAdminsWithInvites interface {
	core.Value
	isBoxedMessagesChatAdminsWithInvites()
}
type BoxedMessagesChatFull interface {
	core.Value
	isBoxedMessagesChatFull()
}
type BoxedMessagesChatInviteImporters interface {
	core.Value
	isBoxedMessagesChatInviteImporters()
}
type BoxedMessagesChatInviteJoinResult interface {
	core.Value
	isBoxedMessagesChatInviteJoinResult()
}
type BoxedMessagesChats interface {
	core.Value
	isBoxedMessagesChats()
}
type BoxedMessagesCheckedHistoryImportPeer interface {
	core.Value
	isBoxedMessagesCheckedHistoryImportPeer()
}
type BoxedMessagesComposedMessageWithAI interface {
	core.Value
	isBoxedMessagesComposedMessageWithAI()
}
type BoxedMessagesComposedRichMessageWithAI interface {
	core.Value
	isBoxedMessagesComposedRichMessageWithAI()
}
type BoxedMessagesDhConfig interface {
	core.Value
	isBoxedMessagesDhConfig()
}
type BoxedMessagesDialogFilters interface {
	core.Value
	isBoxedMessagesDialogFilters()
}
type BoxedMessagesDialogs interface {
	core.Value
	isBoxedMessagesDialogs()
}
type BoxedMessagesDiscussionMessage interface {
	core.Value
	isBoxedMessagesDiscussionMessage()
}
type BoxedMessagesEmojiGameInfo interface {
	core.Value
	isBoxedMessagesEmojiGameInfo()
}
type BoxedMessagesEmojiGameOutcome interface {
	core.Value
	isBoxedMessagesEmojiGameOutcome()
}
type BoxedMessagesEmojiGroups interface {
	core.Value
	isBoxedMessagesEmojiGroups()
}
type BoxedMessagesExportedChatInvite interface {
	core.Value
	isBoxedMessagesExportedChatInvite()
}
type BoxedMessagesExportedChatInvites interface {
	core.Value
	isBoxedMessagesExportedChatInvites()
}
type BoxedMessagesFavedStickers interface {
	core.Value
	isBoxedMessagesFavedStickers()
}
type BoxedMessagesFeaturedStickers interface {
	core.Value
	isBoxedMessagesFeaturedStickers()
}
type BoxedMessagesForumTopics interface {
	core.Value
	isBoxedMessagesForumTopics()
}
type BoxedMessagesFoundStickerSets interface {
	core.Value
	isBoxedMessagesFoundStickerSets()
}
type BoxedMessagesFoundStickers interface {
	core.Value
	isBoxedMessagesFoundStickers()
}
type BoxedMessagesHighScores interface {
	core.Value
	isBoxedMessagesHighScores()
}
type BoxedMessagesHistoryImport interface {
	core.Value
	isBoxedMessagesHistoryImport()
}
type BoxedMessagesHistoryImportParsed interface {
	core.Value
	isBoxedMessagesHistoryImportParsed()
}
type BoxedMessagesInactiveChats interface {
	core.Value
	isBoxedMessagesInactiveChats()
}
type BoxedMessagesInvitedUsers interface {
	core.Value
	isBoxedMessagesInvitedUsers()
}
type BoxedMessagesMessageEditData interface {
	core.Value
	isBoxedMessagesMessageEditData()
}
type BoxedMessagesMessageReactionsList interface {
	core.Value
	isBoxedMessagesMessageReactionsList()
}
type BoxedMessagesMessageViews interface {
	core.Value
	isBoxedMessagesMessageViews()
}
type BoxedMessagesMessages interface {
	core.Value
	isBoxedMessagesMessages()
}

type MethodMessagesAcceptEncryption_3DBC0415 struct {
	FPeer1           core.Value
	FGB2             core.Bytes
	FKeyFingerprint3 int64
}

func (*MethodMessagesAcceptEncryption_3DBC0415) TLID() uint32   { return 0x3dbc0415 }
func (*MethodMessagesAcceptEncryption_3DBC0415) TLName() string { return "messages.acceptEncryption" }
func NewMethodMessagesAcceptEncryption_3DBC0415() *MethodMessagesAcceptEncryption_3DBC0415 {
	return &MethodMessagesAcceptEncryption_3DBC0415{}
}

type MethodMessagesAcceptUrlAuth_18DD4E92 struct {
	FFlags1             uint32
	FWriteAllowed2      bool
	FSharePhoneNumber3  bool
	FPeer4              core.Value
	FMsgId5             *int32
	FButtonId6          *int32
	FUrl7               *core.String
	FMatchCode8         *core.String
	FTonconnectSession9 core.Value
}

func (*MethodMessagesAcceptUrlAuth_18DD4E92) TLID() uint32   { return 0x18dd4e92 }
func (*MethodMessagesAcceptUrlAuth_18DD4E92) TLName() string { return "messages.acceptUrlAuth" }
func NewMethodMessagesAcceptUrlAuth_18DD4E92() *MethodMessagesAcceptUrlAuth_18DD4E92 {
	return &MethodMessagesAcceptUrlAuth_18DD4E92{}
}

type MethodMessagesAddChatUser_CBC6D107 struct {
	FChatId1   int64
	FUserId2   core.Value
	FFwdLimit3 int32
}

func (*MethodMessagesAddChatUser_CBC6D107) TLID() uint32   { return 0xcbc6d107 }
func (*MethodMessagesAddChatUser_CBC6D107) TLName() string { return "messages.addChatUser" }
func NewMethodMessagesAddChatUser_CBC6D107() *MethodMessagesAddChatUser_CBC6D107 {
	return &MethodMessagesAddChatUser_CBC6D107{}
}

type MethodMessagesAddPollAnswer_19BC4B6D struct {
	FPeer1   core.Value
	FMsgId2  int32
	FAnswer3 core.Value
}

func (*MethodMessagesAddPollAnswer_19BC4B6D) TLID() uint32   { return 0x19bc4b6d }
func (*MethodMessagesAddPollAnswer_19BC4B6D) TLName() string { return "messages.addPollAnswer" }
func NewMethodMessagesAddPollAnswer_19BC4B6D() *MethodMessagesAddPollAnswer_19BC4B6D {
	return &MethodMessagesAddPollAnswer_19BC4B6D{}
}

type ConstructorMessagesAffectedFoundMessages_EF8D3E6C struct {
	FPts1      int32
	FPtsCount2 int32
	FOffset3   int32
	FMessages4 []int32
}

func (*ConstructorMessagesAffectedFoundMessages_EF8D3E6C) TLID() uint32 { return 0xef8d3e6c }
func (*ConstructorMessagesAffectedFoundMessages_EF8D3E6C) TLName() string {
	return "messages.affectedFoundMessages"
}
func (*ConstructorMessagesAffectedFoundMessages_EF8D3E6C) isBoxedMessagesAffectedFoundMessages() {}
func NewConstructorMessagesAffectedFoundMessages_EF8D3E6C() *ConstructorMessagesAffectedFoundMessages_EF8D3E6C {
	return &ConstructorMessagesAffectedFoundMessages_EF8D3E6C{}
}

type ConstructorMessagesAffectedHistory_B45C69D1 struct {
	FPts1      int32
	FPtsCount2 int32
	FOffset3   int32
}

func (*ConstructorMessagesAffectedHistory_B45C69D1) TLID() uint32 { return 0xb45c69d1 }
func (*ConstructorMessagesAffectedHistory_B45C69D1) TLName() string {
	return "messages.affectedHistory"
}
func (*ConstructorMessagesAffectedHistory_B45C69D1) isBoxedMessagesAffectedHistory() {}
func NewConstructorMessagesAffectedHistory_B45C69D1() *ConstructorMessagesAffectedHistory_B45C69D1 {
	return &ConstructorMessagesAffectedHistory_B45C69D1{}
}

type ConstructorMessagesAffectedMessages_84D19185 struct {
	FPts1      int32
	FPtsCount2 int32
}

func (*ConstructorMessagesAffectedMessages_84D19185) TLID() uint32 { return 0x84d19185 }
func (*ConstructorMessagesAffectedMessages_84D19185) TLName() string {
	return "messages.affectedMessages"
}
func (*ConstructorMessagesAffectedMessages_84D19185) isBoxedMessagesAffectedMessages() {}
func NewConstructorMessagesAffectedMessages_84D19185() *ConstructorMessagesAffectedMessages_84D19185 {
	return &ConstructorMessagesAffectedMessages_84D19185{}
}

type ConstructorMessagesAllStickers_CDBBCEBB struct {
	FHash1 int64
	FSets2 []core.Value
}

func (*ConstructorMessagesAllStickers_CDBBCEBB) TLID() uint32                { return 0xcdbbcebb }
func (*ConstructorMessagesAllStickers_CDBBCEBB) TLName() string              { return "messages.allStickers" }
func (*ConstructorMessagesAllStickers_CDBBCEBB) isBoxedMessagesAllStickers() {}
func NewConstructorMessagesAllStickers_CDBBCEBB() *ConstructorMessagesAllStickers_CDBBCEBB {
	return &ConstructorMessagesAllStickers_CDBBCEBB{}
}

type ConstructorMessagesAllStickersNotModified_E86602C3 struct {
}

func (*ConstructorMessagesAllStickersNotModified_E86602C3) TLID() uint32 { return 0xe86602c3 }
func (*ConstructorMessagesAllStickersNotModified_E86602C3) TLName() string {
	return "messages.allStickersNotModified"
}
func (*ConstructorMessagesAllStickersNotModified_E86602C3) isBoxedMessagesAllStickers() {}
func NewConstructorMessagesAllStickersNotModified_E86602C3() *ConstructorMessagesAllStickersNotModified_E86602C3 {
	return &ConstructorMessagesAllStickersNotModified_E86602C3{}
}

type MethodMessagesAppendTodoList_21A61057 struct {
	FPeer1  core.Value
	FMsgId2 int32
	FList3  []core.Value
}

func (*MethodMessagesAppendTodoList_21A61057) TLID() uint32   { return 0x21a61057 }
func (*MethodMessagesAppendTodoList_21A61057) TLName() string { return "messages.appendTodoList" }
func NewMethodMessagesAppendTodoList_21A61057() *MethodMessagesAppendTodoList_21A61057 {
	return &MethodMessagesAppendTodoList_21A61057{}
}

type ConstructorMessagesArchivedStickers_4FCBA9C8 struct {
	FCount1 int32
	FSets2  []core.Value
}

func (*ConstructorMessagesArchivedStickers_4FCBA9C8) TLID() uint32 { return 0x4fcba9c8 }
func (*ConstructorMessagesArchivedStickers_4FCBA9C8) TLName() string {
	return "messages.archivedStickers"
}
func (*ConstructorMessagesArchivedStickers_4FCBA9C8) isBoxedMessagesArchivedStickers() {}
func NewConstructorMessagesArchivedStickers_4FCBA9C8() *ConstructorMessagesArchivedStickers_4FCBA9C8 {
	return &ConstructorMessagesArchivedStickers_4FCBA9C8{}
}

type ConstructorMessagesAvailableEffects_BDDB616E struct {
	FHash1      int32
	FEffects2   []core.Value
	FDocuments3 []core.Value
}

func (*ConstructorMessagesAvailableEffects_BDDB616E) TLID() uint32 { return 0xbddb616e }
func (*ConstructorMessagesAvailableEffects_BDDB616E) TLName() string {
	return "messages.availableEffects"
}
func (*ConstructorMessagesAvailableEffects_BDDB616E) isBoxedMessagesAvailableEffects() {}
func NewConstructorMessagesAvailableEffects_BDDB616E() *ConstructorMessagesAvailableEffects_BDDB616E {
	return &ConstructorMessagesAvailableEffects_BDDB616E{}
}

type ConstructorMessagesAvailableEffectsNotModified_D1ED9A5B struct {
}

func (*ConstructorMessagesAvailableEffectsNotModified_D1ED9A5B) TLID() uint32 { return 0xd1ed9a5b }
func (*ConstructorMessagesAvailableEffectsNotModified_D1ED9A5B) TLName() string {
	return "messages.availableEffectsNotModified"
}
func (*ConstructorMessagesAvailableEffectsNotModified_D1ED9A5B) isBoxedMessagesAvailableEffects() {}
func NewConstructorMessagesAvailableEffectsNotModified_D1ED9A5B() *ConstructorMessagesAvailableEffectsNotModified_D1ED9A5B {
	return &ConstructorMessagesAvailableEffectsNotModified_D1ED9A5B{}
}

type ConstructorMessagesAvailableReactions_768E3AAD struct {
	FHash1      int32
	FReactions2 []core.Value
}

func (*ConstructorMessagesAvailableReactions_768E3AAD) TLID() uint32 { return 0x768e3aad }
func (*ConstructorMessagesAvailableReactions_768E3AAD) TLName() string {
	return "messages.availableReactions"
}
func (*ConstructorMessagesAvailableReactions_768E3AAD) isBoxedMessagesAvailableReactions() {}
func NewConstructorMessagesAvailableReactions_768E3AAD() *ConstructorMessagesAvailableReactions_768E3AAD {
	return &ConstructorMessagesAvailableReactions_768E3AAD{}
}

type ConstructorMessagesAvailableReactionsNotModified_9F071957 struct {
}

func (*ConstructorMessagesAvailableReactionsNotModified_9F071957) TLID() uint32 { return 0x9f071957 }
func (*ConstructorMessagesAvailableReactionsNotModified_9F071957) TLName() string {
	return "messages.availableReactionsNotModified"
}
func (*ConstructorMessagesAvailableReactionsNotModified_9F071957) isBoxedMessagesAvailableReactions() {
}
func NewConstructorMessagesAvailableReactionsNotModified_9F071957() *ConstructorMessagesAvailableReactionsNotModified_9F071957 {
	return &ConstructorMessagesAvailableReactionsNotModified_9F071957{}
}

type ConstructorMessagesBotApp_EB50ADF5 struct {
	FFlags1              uint32
	FInactive2           bool
	FRequestWriteAccess3 bool
	FHasSettings4        bool
	FApp5                core.Value
}

func (*ConstructorMessagesBotApp_EB50ADF5) TLID() uint32           { return 0xeb50adf5 }
func (*ConstructorMessagesBotApp_EB50ADF5) TLName() string         { return "messages.botApp" }
func (*ConstructorMessagesBotApp_EB50ADF5) isBoxedMessagesBotApp() {}
func NewConstructorMessagesBotApp_EB50ADF5() *ConstructorMessagesBotApp_EB50ADF5 {
	return &ConstructorMessagesBotApp_EB50ADF5{}
}

type ConstructorMessagesBotCallbackAnswer_36585EA4 struct {
	FFlags1     uint32
	FAlert2     bool
	FHasUrl3    bool
	FNativeUi4  bool
	FMessage5   *core.String
	FUrl6       *core.String
	FCacheTime7 int32
}

func (*ConstructorMessagesBotCallbackAnswer_36585EA4) TLID() uint32 { return 0x36585ea4 }
func (*ConstructorMessagesBotCallbackAnswer_36585EA4) TLName() string {
	return "messages.botCallbackAnswer"
}
func (*ConstructorMessagesBotCallbackAnswer_36585EA4) isBoxedMessagesBotCallbackAnswer() {}
func NewConstructorMessagesBotCallbackAnswer_36585EA4() *ConstructorMessagesBotCallbackAnswer_36585EA4 {
	return &ConstructorMessagesBotCallbackAnswer_36585EA4{}
}

type ConstructorMessagesBotPreparedInlineMessage_8ECF0511 struct {
	FId1         core.String
	FExpireDate2 int32
}

func (*ConstructorMessagesBotPreparedInlineMessage_8ECF0511) TLID() uint32 { return 0x8ecf0511 }
func (*ConstructorMessagesBotPreparedInlineMessage_8ECF0511) TLName() string {
	return "messages.botPreparedInlineMessage"
}
func (*ConstructorMessagesBotPreparedInlineMessage_8ECF0511) isBoxedMessagesBotPreparedInlineMessage() {
}
func NewConstructorMessagesBotPreparedInlineMessage_8ECF0511() *ConstructorMessagesBotPreparedInlineMessage_8ECF0511 {
	return &ConstructorMessagesBotPreparedInlineMessage_8ECF0511{}
}

type ConstructorMessagesBotResults_E021F2F6 struct {
	FFlags1         uint32
	FGallery2       bool
	FQueryId3       int64
	FNextOffset4    *core.String
	FSwitchPm5      core.Value
	FSwitchWebview6 core.Value
	FResults7       []core.Value
	FCacheTime8     int32
	FUsers9         []core.Value
}

func (*ConstructorMessagesBotResults_E021F2F6) TLID() uint32               { return 0xe021f2f6 }
func (*ConstructorMessagesBotResults_E021F2F6) TLName() string             { return "messages.botResults" }
func (*ConstructorMessagesBotResults_E021F2F6) isBoxedMessagesBotResults() {}
func NewConstructorMessagesBotResults_E021F2F6() *ConstructorMessagesBotResults_E021F2F6 {
	return &ConstructorMessagesBotResults_E021F2F6{}
}

type ConstructorMessagesBotWidgetQueryAnswer_95B73023 struct {
	FFlags1  uint32
	FResult2 *core.String
}

func (*ConstructorMessagesBotWidgetQueryAnswer_95B73023) TLID() uint32 { return 0x95b73023 }
func (*ConstructorMessagesBotWidgetQueryAnswer_95B73023) TLName() string {
	return "messages.botWidgetQueryAnswer"
}
func (*ConstructorMessagesBotWidgetQueryAnswer_95B73023) isBoxedMessagesBotWidgetQueryAnswer() {}
func NewConstructorMessagesBotWidgetQueryAnswer_95B73023() *ConstructorMessagesBotWidgetQueryAnswer_95B73023 {
	return &ConstructorMessagesBotWidgetQueryAnswer_95B73023{}
}

type ConstructorMessagesChatAdminsWithInvites_B69B72D7 struct {
	FAdmins1 []core.Value
	FUsers2  []core.Value
}

func (*ConstructorMessagesChatAdminsWithInvites_B69B72D7) TLID() uint32 { return 0xb69b72d7 }
func (*ConstructorMessagesChatAdminsWithInvites_B69B72D7) TLName() string {
	return "messages.chatAdminsWithInvites"
}
func (*ConstructorMessagesChatAdminsWithInvites_B69B72D7) isBoxedMessagesChatAdminsWithInvites() {}
func NewConstructorMessagesChatAdminsWithInvites_B69B72D7() *ConstructorMessagesChatAdminsWithInvites_B69B72D7 {
	return &ConstructorMessagesChatAdminsWithInvites_B69B72D7{}
}

type ConstructorMessagesChatFull_E5D7D19C struct {
	FFullChat1 core.Value
	FChats2    []core.Value
	FUsers3    []core.Value
}

func (*ConstructorMessagesChatFull_E5D7D19C) TLID() uint32             { return 0xe5d7d19c }
func (*ConstructorMessagesChatFull_E5D7D19C) TLName() string           { return "messages.chatFull" }
func (*ConstructorMessagesChatFull_E5D7D19C) isBoxedMessagesChatFull() {}
func NewConstructorMessagesChatFull_E5D7D19C() *ConstructorMessagesChatFull_E5D7D19C {
	return &ConstructorMessagesChatFull_E5D7D19C{}
}

type ConstructorMessagesChatInviteImporters_81B6B00A struct {
	FCount1     int32
	FImporters2 []core.Value
	FUsers3     []core.Value
}

func (*ConstructorMessagesChatInviteImporters_81B6B00A) TLID() uint32 { return 0x81b6b00a }
func (*ConstructorMessagesChatInviteImporters_81B6B00A) TLName() string {
	return "messages.chatInviteImporters"
}
func (*ConstructorMessagesChatInviteImporters_81B6B00A) isBoxedMessagesChatInviteImporters() {}
func NewConstructorMessagesChatInviteImporters_81B6B00A() *ConstructorMessagesChatInviteImporters_81B6B00A {
	return &ConstructorMessagesChatInviteImporters_81B6B00A{}
}

type ConstructorMessagesChatInviteJoinResultOk_445663A7 struct {
	FUpdates1 core.Value
}

func (*ConstructorMessagesChatInviteJoinResultOk_445663A7) TLID() uint32 { return 0x445663a7 }
func (*ConstructorMessagesChatInviteJoinResultOk_445663A7) TLName() string {
	return "messages.chatInviteJoinResultOk"
}
func (*ConstructorMessagesChatInviteJoinResultOk_445663A7) isBoxedMessagesChatInviteJoinResult() {}
func NewConstructorMessagesChatInviteJoinResultOk_445663A7() *ConstructorMessagesChatInviteJoinResultOk_445663A7 {
	return &ConstructorMessagesChatInviteJoinResultOk_445663A7{}
}

type ConstructorMessagesChatInviteJoinResultWebView_61CA29D3 struct {
	FBotId1   int64
	FQueryId2 int64
	FUsers3   []core.Value
}

func (*ConstructorMessagesChatInviteJoinResultWebView_61CA29D3) TLID() uint32 { return 0x61ca29d3 }
func (*ConstructorMessagesChatInviteJoinResultWebView_61CA29D3) TLName() string {
	return "messages.chatInviteJoinResultWebView"
}
func (*ConstructorMessagesChatInviteJoinResultWebView_61CA29D3) isBoxedMessagesChatInviteJoinResult() {
}
func NewConstructorMessagesChatInviteJoinResultWebView_61CA29D3() *ConstructorMessagesChatInviteJoinResultWebView_61CA29D3 {
	return &ConstructorMessagesChatInviteJoinResultWebView_61CA29D3{}
}

type ConstructorMessagesChats_64FF9FD5 struct {
	FChats1 []core.Value
}

func (*ConstructorMessagesChats_64FF9FD5) TLID() uint32          { return 0x64ff9fd5 }
func (*ConstructorMessagesChats_64FF9FD5) TLName() string        { return "messages.chats" }
func (*ConstructorMessagesChats_64FF9FD5) isBoxedMessagesChats() {}
func NewConstructorMessagesChats_64FF9FD5() *ConstructorMessagesChats_64FF9FD5 {
	return &ConstructorMessagesChats_64FF9FD5{}
}

type ConstructorMessagesChatsSlice_9CD81144 struct {
	FCount1 int32
	FChats2 []core.Value
}

func (*ConstructorMessagesChatsSlice_9CD81144) TLID() uint32          { return 0x9cd81144 }
func (*ConstructorMessagesChatsSlice_9CD81144) TLName() string        { return "messages.chatsSlice" }
func (*ConstructorMessagesChatsSlice_9CD81144) isBoxedMessagesChats() {}
func NewConstructorMessagesChatsSlice_9CD81144() *ConstructorMessagesChatsSlice_9CD81144 {
	return &ConstructorMessagesChatsSlice_9CD81144{}
}

type MethodMessagesCheckChatInvite_3EADB1BB struct {
	FHash1 core.String
}

func (*MethodMessagesCheckChatInvite_3EADB1BB) TLID() uint32   { return 0x3eadb1bb }
func (*MethodMessagesCheckChatInvite_3EADB1BB) TLName() string { return "messages.checkChatInvite" }
func NewMethodMessagesCheckChatInvite_3EADB1BB() *MethodMessagesCheckChatInvite_3EADB1BB {
	return &MethodMessagesCheckChatInvite_3EADB1BB{}
}

type MethodMessagesCheckHistoryImport_43FE19F3 struct {
	FImportHead1 core.String
}

func (*MethodMessagesCheckHistoryImport_43FE19F3) TLID() uint32 { return 0x43fe19f3 }
func (*MethodMessagesCheckHistoryImport_43FE19F3) TLName() string {
	return "messages.checkHistoryImport"
}
func NewMethodMessagesCheckHistoryImport_43FE19F3() *MethodMessagesCheckHistoryImport_43FE19F3 {
	return &MethodMessagesCheckHistoryImport_43FE19F3{}
}

type MethodMessagesCheckHistoryImportPeer_5DC60F03 struct {
	FPeer1 core.Value
}

func (*MethodMessagesCheckHistoryImportPeer_5DC60F03) TLID() uint32 { return 0x5dc60f03 }
func (*MethodMessagesCheckHistoryImportPeer_5DC60F03) TLName() string {
	return "messages.checkHistoryImportPeer"
}
func NewMethodMessagesCheckHistoryImportPeer_5DC60F03() *MethodMessagesCheckHistoryImportPeer_5DC60F03 {
	return &MethodMessagesCheckHistoryImportPeer_5DC60F03{}
}

type MethodMessagesCheckQuickReplyShortcut_F1D0FBD3 struct {
	FShortcut1 core.String
}

func (*MethodMessagesCheckQuickReplyShortcut_F1D0FBD3) TLID() uint32 { return 0xf1d0fbd3 }
func (*MethodMessagesCheckQuickReplyShortcut_F1D0FBD3) TLName() string {
	return "messages.checkQuickReplyShortcut"
}
func NewMethodMessagesCheckQuickReplyShortcut_F1D0FBD3() *MethodMessagesCheckQuickReplyShortcut_F1D0FBD3 {
	return &MethodMessagesCheckQuickReplyShortcut_F1D0FBD3{}
}

type MethodMessagesCheckUrlAuthMatchCode_C9A47B0B struct {
	FUrl1       core.String
	FMatchCode2 core.String
}

func (*MethodMessagesCheckUrlAuthMatchCode_C9A47B0B) TLID() uint32 { return 0xc9a47b0b }
func (*MethodMessagesCheckUrlAuthMatchCode_C9A47B0B) TLName() string {
	return "messages.checkUrlAuthMatchCode"
}
func NewMethodMessagesCheckUrlAuthMatchCode_C9A47B0B() *MethodMessagesCheckUrlAuthMatchCode_C9A47B0B {
	return &MethodMessagesCheckUrlAuthMatchCode_C9A47B0B{}
}

type ConstructorMessagesCheckedHistoryImportPeer_A24DE717 struct {
	FConfirmText1 core.String
}

func (*ConstructorMessagesCheckedHistoryImportPeer_A24DE717) TLID() uint32 { return 0xa24de717 }
func (*ConstructorMessagesCheckedHistoryImportPeer_A24DE717) TLName() string {
	return "messages.checkedHistoryImportPeer"
}
func (*ConstructorMessagesCheckedHistoryImportPeer_A24DE717) isBoxedMessagesCheckedHistoryImportPeer() {
}
func NewConstructorMessagesCheckedHistoryImportPeer_A24DE717() *ConstructorMessagesCheckedHistoryImportPeer_A24DE717 {
	return &ConstructorMessagesCheckedHistoryImportPeer_A24DE717{}
}

type MethodMessagesClearAllDrafts_7E58EE9C struct {
}

func (*MethodMessagesClearAllDrafts_7E58EE9C) TLID() uint32   { return 0x7e58ee9c }
func (*MethodMessagesClearAllDrafts_7E58EE9C) TLName() string { return "messages.clearAllDrafts" }
func NewMethodMessagesClearAllDrafts_7E58EE9C() *MethodMessagesClearAllDrafts_7E58EE9C {
	return &MethodMessagesClearAllDrafts_7E58EE9C{}
}

type MethodMessagesClearRecentReactions_9DFEEFB4 struct {
}

func (*MethodMessagesClearRecentReactions_9DFEEFB4) TLID() uint32 { return 0x9dfeefb4 }
func (*MethodMessagesClearRecentReactions_9DFEEFB4) TLName() string {
	return "messages.clearRecentReactions"
}
func NewMethodMessagesClearRecentReactions_9DFEEFB4() *MethodMessagesClearRecentReactions_9DFEEFB4 {
	return &MethodMessagesClearRecentReactions_9DFEEFB4{}
}

type MethodMessagesClearRecentStickers_8999602D struct {
	FFlags1    uint32
	FAttached2 bool
}

func (*MethodMessagesClearRecentStickers_8999602D) TLID() uint32 { return 0x8999602d }
func (*MethodMessagesClearRecentStickers_8999602D) TLName() string {
	return "messages.clearRecentStickers"
}
func NewMethodMessagesClearRecentStickers_8999602D() *MethodMessagesClearRecentStickers_8999602D {
	return &MethodMessagesClearRecentStickers_8999602D{}
}

type MethodMessagesClickSponsoredMessage_8235057E struct {
	FFlags1      uint32
	FMedia2      bool
	FFullscreen3 bool
	FRandomId4   core.Bytes
}

func (*MethodMessagesClickSponsoredMessage_8235057E) TLID() uint32 { return 0x8235057e }
func (*MethodMessagesClickSponsoredMessage_8235057E) TLName() string {
	return "messages.clickSponsoredMessage"
}
func NewMethodMessagesClickSponsoredMessage_8235057E() *MethodMessagesClickSponsoredMessage_8235057E {
	return &MethodMessagesClickSponsoredMessage_8235057E{}
}

type MethodMessagesComposeMessageWithAI_DAECC589 struct {
	FFlags1           uint32
	FProofread2       bool
	FEmojify3         bool
	FText4            core.Value
	FTranslateToLang5 *core.String
	FTone6            core.Value
}

func (*MethodMessagesComposeMessageWithAI_DAECC589) TLID() uint32 { return 0xdaecc589 }
func (*MethodMessagesComposeMessageWithAI_DAECC589) TLName() string {
	return "messages.composeMessageWithAI"
}
func NewMethodMessagesComposeMessageWithAI_DAECC589() *MethodMessagesComposeMessageWithAI_DAECC589 {
	return &MethodMessagesComposeMessageWithAI_DAECC589{}
}

type MethodMessagesComposeRichMessageWithAI_8D7AE6AF struct {
	FFlags1           uint32
	FProofread2       bool
	FEmojify3         bool
	FText4            core.Value
	FTranslateToLang5 *core.String
	FTone6            core.Value
}

func (*MethodMessagesComposeRichMessageWithAI_8D7AE6AF) TLID() uint32 { return 0x8d7ae6af }
func (*MethodMessagesComposeRichMessageWithAI_8D7AE6AF) TLName() string {
	return "messages.composeRichMessageWithAI"
}
func NewMethodMessagesComposeRichMessageWithAI_8D7AE6AF() *MethodMessagesComposeRichMessageWithAI_8D7AE6AF {
	return &MethodMessagesComposeRichMessageWithAI_8D7AE6AF{}
}

type ConstructorMessagesComposedMessageWithAI_90D7ADFA struct {
	FFlags1      uint32
	FResultText2 core.Value
	FDiffText3   core.Value
}

func (*ConstructorMessagesComposedMessageWithAI_90D7ADFA) TLID() uint32 { return 0x90d7adfa }
func (*ConstructorMessagesComposedMessageWithAI_90D7ADFA) TLName() string {
	return "messages.composedMessageWithAI"
}
func (*ConstructorMessagesComposedMessageWithAI_90D7ADFA) isBoxedMessagesComposedMessageWithAI() {}
func NewConstructorMessagesComposedMessageWithAI_90D7ADFA() *ConstructorMessagesComposedMessageWithAI_90D7ADFA {
	return &ConstructorMessagesComposedMessageWithAI_90D7ADFA{}
}

type ConstructorMessagesComposedRichMessageWithAI_4C4537C8 struct {
	FResult1 core.Value
}

func (*ConstructorMessagesComposedRichMessageWithAI_4C4537C8) TLID() uint32 { return 0x4c4537c8 }
func (*ConstructorMessagesComposedRichMessageWithAI_4C4537C8) TLName() string {
	return "messages.composedRichMessageWithAI"
}
func (*ConstructorMessagesComposedRichMessageWithAI_4C4537C8) isBoxedMessagesComposedRichMessageWithAI() {
}
func NewConstructorMessagesComposedRichMessageWithAI_4C4537C8() *ConstructorMessagesComposedRichMessageWithAI_4C4537C8 {
	return &ConstructorMessagesComposedRichMessageWithAI_4C4537C8{}
}

type MethodMessagesCreateChat_92CEDDD4 struct {
	FFlags1     uint32
	FUsers2     []core.Value
	FTitle3     core.String
	FTtlPeriod4 *int32
}

func (*MethodMessagesCreateChat_92CEDDD4) TLID() uint32   { return 0x92ceddd4 }
func (*MethodMessagesCreateChat_92CEDDD4) TLName() string { return "messages.createChat" }
func NewMethodMessagesCreateChat_92CEDDD4() *MethodMessagesCreateChat_92CEDDD4 {
	return &MethodMessagesCreateChat_92CEDDD4{}
}

type MethodMessagesCreateForumTopic_2F98C3D5 struct {
	FFlags1        uint32
	FTitleMissing2 bool
	FPeer3         core.Value
	FTitle4        core.String
	FIconColor5    *int32
	FIconEmojiId6  *int64
	FRandomId7     int64
	FSendAs8       core.Value
}

func (*MethodMessagesCreateForumTopic_2F98C3D5) TLID() uint32   { return 0x2f98c3d5 }
func (*MethodMessagesCreateForumTopic_2F98C3D5) TLName() string { return "messages.createForumTopic" }
func NewMethodMessagesCreateForumTopic_2F98C3D5() *MethodMessagesCreateForumTopic_2F98C3D5 {
	return &MethodMessagesCreateForumTopic_2F98C3D5{}
}

type MethodMessagesDeclineUrlAuth_35436BBC struct {
	FUrl1 core.String
}

func (*MethodMessagesDeclineUrlAuth_35436BBC) TLID() uint32   { return 0x35436bbc }
func (*MethodMessagesDeclineUrlAuth_35436BBC) TLName() string { return "messages.declineUrlAuth" }
func NewMethodMessagesDeclineUrlAuth_35436BBC() *MethodMessagesDeclineUrlAuth_35436BBC {
	return &MethodMessagesDeclineUrlAuth_35436BBC{}
}

type MethodMessagesDeleteChat_5BD0EE50 struct {
	FChatId1 int64
}

func (*MethodMessagesDeleteChat_5BD0EE50) TLID() uint32   { return 0x5bd0ee50 }
func (*MethodMessagesDeleteChat_5BD0EE50) TLName() string { return "messages.deleteChat" }
func NewMethodMessagesDeleteChat_5BD0EE50() *MethodMessagesDeleteChat_5BD0EE50 {
	return &MethodMessagesDeleteChat_5BD0EE50{}
}

type MethodMessagesDeleteChatUser_A2185CAB struct {
	FFlags1         uint32
	FRevokeHistory2 bool
	FChatId3        int64
	FUserId4        core.Value
}

func (*MethodMessagesDeleteChatUser_A2185CAB) TLID() uint32   { return 0xa2185cab }
func (*MethodMessagesDeleteChatUser_A2185CAB) TLName() string { return "messages.deleteChatUser" }
func NewMethodMessagesDeleteChatUser_A2185CAB() *MethodMessagesDeleteChatUser_A2185CAB {
	return &MethodMessagesDeleteChatUser_A2185CAB{}
}

type MethodMessagesDeleteExportedChatInvite_D464A42B struct {
	FPeer1 core.Value
	FLink2 core.String
}

func (*MethodMessagesDeleteExportedChatInvite_D464A42B) TLID() uint32 { return 0xd464a42b }
func (*MethodMessagesDeleteExportedChatInvite_D464A42B) TLName() string {
	return "messages.deleteExportedChatInvite"
}
func NewMethodMessagesDeleteExportedChatInvite_D464A42B() *MethodMessagesDeleteExportedChatInvite_D464A42B {
	return &MethodMessagesDeleteExportedChatInvite_D464A42B{}
}

type MethodMessagesDeleteFactCheck_D1DA940C struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*MethodMessagesDeleteFactCheck_D1DA940C) TLID() uint32   { return 0xd1da940c }
func (*MethodMessagesDeleteFactCheck_D1DA940C) TLName() string { return "messages.deleteFactCheck" }
func NewMethodMessagesDeleteFactCheck_D1DA940C() *MethodMessagesDeleteFactCheck_D1DA940C {
	return &MethodMessagesDeleteFactCheck_D1DA940C{}
}

type MethodMessagesDeleteHistory_B08F922A struct {
	FFlags1     uint32
	FJustClear2 bool
	FRevoke3    bool
	FPeer4      core.Value
	FMaxId5     int32
	FMinDate6   *int32
	FMaxDate7   *int32
}

func (*MethodMessagesDeleteHistory_B08F922A) TLID() uint32   { return 0xb08f922a }
func (*MethodMessagesDeleteHistory_B08F922A) TLName() string { return "messages.deleteHistory" }
func NewMethodMessagesDeleteHistory_B08F922A() *MethodMessagesDeleteHistory_B08F922A {
	return &MethodMessagesDeleteHistory_B08F922A{}
}

type MethodMessagesDeleteMessages_E58E95D2 struct {
	FFlags1  uint32
	FRevoke2 bool
	FId3     []int32
}

func (*MethodMessagesDeleteMessages_E58E95D2) TLID() uint32   { return 0xe58e95d2 }
func (*MethodMessagesDeleteMessages_E58E95D2) TLName() string { return "messages.deleteMessages" }
func NewMethodMessagesDeleteMessages_E58E95D2() *MethodMessagesDeleteMessages_E58E95D2 {
	return &MethodMessagesDeleteMessages_E58E95D2{}
}

type MethodMessagesDeleteParticipantReaction_E3B7F82C struct {
	FPeer1        core.Value
	FMsgId2       int32
	FParticipant3 core.Value
}

func (*MethodMessagesDeleteParticipantReaction_E3B7F82C) TLID() uint32 { return 0xe3b7f82c }
func (*MethodMessagesDeleteParticipantReaction_E3B7F82C) TLName() string {
	return "messages.deleteParticipantReaction"
}
func NewMethodMessagesDeleteParticipantReaction_E3B7F82C() *MethodMessagesDeleteParticipantReaction_E3B7F82C {
	return &MethodMessagesDeleteParticipantReaction_E3B7F82C{}
}

type MethodMessagesDeleteParticipantReactions_A0B80CF8 struct {
	FPeer1        core.Value
	FParticipant2 core.Value
}

func (*MethodMessagesDeleteParticipantReactions_A0B80CF8) TLID() uint32 { return 0xa0b80cf8 }
func (*MethodMessagesDeleteParticipantReactions_A0B80CF8) TLName() string {
	return "messages.deleteParticipantReactions"
}
func NewMethodMessagesDeleteParticipantReactions_A0B80CF8() *MethodMessagesDeleteParticipantReactions_A0B80CF8 {
	return &MethodMessagesDeleteParticipantReactions_A0B80CF8{}
}

type MethodMessagesDeletePhoneCallHistory_F9CBE409 struct {
	FFlags1  uint32
	FRevoke2 bool
}

func (*MethodMessagesDeletePhoneCallHistory_F9CBE409) TLID() uint32 { return 0xf9cbe409 }
func (*MethodMessagesDeletePhoneCallHistory_F9CBE409) TLName() string {
	return "messages.deletePhoneCallHistory"
}
func NewMethodMessagesDeletePhoneCallHistory_F9CBE409() *MethodMessagesDeletePhoneCallHistory_F9CBE409 {
	return &MethodMessagesDeletePhoneCallHistory_F9CBE409{}
}

type MethodMessagesDeletePollAnswer_AC8505A5 struct {
	FPeer1   core.Value
	FMsgId2  int32
	FOption3 core.Bytes
}

func (*MethodMessagesDeletePollAnswer_AC8505A5) TLID() uint32   { return 0xac8505a5 }
func (*MethodMessagesDeletePollAnswer_AC8505A5) TLName() string { return "messages.deletePollAnswer" }
func NewMethodMessagesDeletePollAnswer_AC8505A5() *MethodMessagesDeletePollAnswer_AC8505A5 {
	return &MethodMessagesDeletePollAnswer_AC8505A5{}
}

type MethodMessagesDeleteQuickReplyMessages_E105E910 struct {
	FShortcutId1 int32
	FId2         []int32
}

func (*MethodMessagesDeleteQuickReplyMessages_E105E910) TLID() uint32 { return 0xe105e910 }
func (*MethodMessagesDeleteQuickReplyMessages_E105E910) TLName() string {
	return "messages.deleteQuickReplyMessages"
}
func NewMethodMessagesDeleteQuickReplyMessages_E105E910() *MethodMessagesDeleteQuickReplyMessages_E105E910 {
	return &MethodMessagesDeleteQuickReplyMessages_E105E910{}
}

type MethodMessagesDeleteQuickReplyShortcut_3CC04740 struct {
	FShortcutId1 int32
}

func (*MethodMessagesDeleteQuickReplyShortcut_3CC04740) TLID() uint32 { return 0x3cc04740 }
func (*MethodMessagesDeleteQuickReplyShortcut_3CC04740) TLName() string {
	return "messages.deleteQuickReplyShortcut"
}
func NewMethodMessagesDeleteQuickReplyShortcut_3CC04740() *MethodMessagesDeleteQuickReplyShortcut_3CC04740 {
	return &MethodMessagesDeleteQuickReplyShortcut_3CC04740{}
}

type MethodMessagesDeleteRevokedExportedChatInvites_56987BD5 struct {
	FPeer1    core.Value
	FAdminId2 core.Value
}

func (*MethodMessagesDeleteRevokedExportedChatInvites_56987BD5) TLID() uint32 { return 0x56987bd5 }
func (*MethodMessagesDeleteRevokedExportedChatInvites_56987BD5) TLName() string {
	return "messages.deleteRevokedExportedChatInvites"
}
func NewMethodMessagesDeleteRevokedExportedChatInvites_56987BD5() *MethodMessagesDeleteRevokedExportedChatInvites_56987BD5 {
	return &MethodMessagesDeleteRevokedExportedChatInvites_56987BD5{}
}

type MethodMessagesDeleteSavedHistory_4DC5085F struct {
	FFlags1      uint32
	FParentPeer2 core.Value
	FPeer3       core.Value
	FMaxId4      int32
	FMinDate5    *int32
	FMaxDate6    *int32
}

func (*MethodMessagesDeleteSavedHistory_4DC5085F) TLID() uint32 { return 0x4dc5085f }
func (*MethodMessagesDeleteSavedHistory_4DC5085F) TLName() string {
	return "messages.deleteSavedHistory"
}
func NewMethodMessagesDeleteSavedHistory_4DC5085F() *MethodMessagesDeleteSavedHistory_4DC5085F {
	return &MethodMessagesDeleteSavedHistory_4DC5085F{}
}

type MethodMessagesDeleteScheduledMessages_59AE2B16 struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodMessagesDeleteScheduledMessages_59AE2B16) TLID() uint32 { return 0x59ae2b16 }
func (*MethodMessagesDeleteScheduledMessages_59AE2B16) TLName() string {
	return "messages.deleteScheduledMessages"
}
func NewMethodMessagesDeleteScheduledMessages_59AE2B16() *MethodMessagesDeleteScheduledMessages_59AE2B16 {
	return &MethodMessagesDeleteScheduledMessages_59AE2B16{}
}

type MethodMessagesDeleteTopicHistory_D2816F10 struct {
	FPeer1     core.Value
	FTopMsgId2 int32
}

func (*MethodMessagesDeleteTopicHistory_D2816F10) TLID() uint32 { return 0xd2816f10 }
func (*MethodMessagesDeleteTopicHistory_D2816F10) TLName() string {
	return "messages.deleteTopicHistory"
}
func NewMethodMessagesDeleteTopicHistory_D2816F10() *MethodMessagesDeleteTopicHistory_D2816F10 {
	return &MethodMessagesDeleteTopicHistory_D2816F10{}
}

type ConstructorMessagesDhConfig_2C221EDD struct {
	FG1       int32
	FP2       core.Bytes
	FVersion3 int32
	FRandom4  core.Bytes
}

func (*ConstructorMessagesDhConfig_2C221EDD) TLID() uint32             { return 0x2c221edd }
func (*ConstructorMessagesDhConfig_2C221EDD) TLName() string           { return "messages.dhConfig" }
func (*ConstructorMessagesDhConfig_2C221EDD) isBoxedMessagesDhConfig() {}
func NewConstructorMessagesDhConfig_2C221EDD() *ConstructorMessagesDhConfig_2C221EDD {
	return &ConstructorMessagesDhConfig_2C221EDD{}
}

type ConstructorMessagesDhConfigNotModified_C0E24635 struct {
	FRandom1 core.Bytes
}

func (*ConstructorMessagesDhConfigNotModified_C0E24635) TLID() uint32 { return 0xc0e24635 }
func (*ConstructorMessagesDhConfigNotModified_C0E24635) TLName() string {
	return "messages.dhConfigNotModified"
}
func (*ConstructorMessagesDhConfigNotModified_C0E24635) isBoxedMessagesDhConfig() {}
func NewConstructorMessagesDhConfigNotModified_C0E24635() *ConstructorMessagesDhConfigNotModified_C0E24635 {
	return &ConstructorMessagesDhConfigNotModified_C0E24635{}
}

type ConstructorMessagesDialogFilters_2AD93719 struct {
	FFlags1       uint32
	FTagsEnabled2 bool
	FFilters3     []core.Value
}

func (*ConstructorMessagesDialogFilters_2AD93719) TLID() uint32                  { return 0x2ad93719 }
func (*ConstructorMessagesDialogFilters_2AD93719) TLName() string                { return "messages.dialogFilters" }
func (*ConstructorMessagesDialogFilters_2AD93719) isBoxedMessagesDialogFilters() {}
func NewConstructorMessagesDialogFilters_2AD93719() *ConstructorMessagesDialogFilters_2AD93719 {
	return &ConstructorMessagesDialogFilters_2AD93719{}
}

type ConstructorMessagesDialogs_15BA6C40 struct {
	FDialogs1  []core.Value
	FMessages2 []core.Value
	FChats3    []core.Value
	FUsers4    []core.Value
}

func (*ConstructorMessagesDialogs_15BA6C40) TLID() uint32            { return 0x15ba6c40 }
func (*ConstructorMessagesDialogs_15BA6C40) TLName() string          { return "messages.dialogs" }
func (*ConstructorMessagesDialogs_15BA6C40) isBoxedMessagesDialogs() {}
func NewConstructorMessagesDialogs_15BA6C40() *ConstructorMessagesDialogs_15BA6C40 {
	return &ConstructorMessagesDialogs_15BA6C40{}
}

type ConstructorMessagesDialogsNotModified_F0E3E596 struct {
	FCount1 int32
}

func (*ConstructorMessagesDialogsNotModified_F0E3E596) TLID() uint32 { return 0xf0e3e596 }
func (*ConstructorMessagesDialogsNotModified_F0E3E596) TLName() string {
	return "messages.dialogsNotModified"
}
func (*ConstructorMessagesDialogsNotModified_F0E3E596) isBoxedMessagesDialogs() {}
func NewConstructorMessagesDialogsNotModified_F0E3E596() *ConstructorMessagesDialogsNotModified_F0E3E596 {
	return &ConstructorMessagesDialogsNotModified_F0E3E596{}
}

type ConstructorMessagesDialogsSlice_71E094F3 struct {
	FCount1    int32
	FDialogs2  []core.Value
	FMessages3 []core.Value
	FChats4    []core.Value
	FUsers5    []core.Value
}

func (*ConstructorMessagesDialogsSlice_71E094F3) TLID() uint32            { return 0x71e094f3 }
func (*ConstructorMessagesDialogsSlice_71E094F3) TLName() string          { return "messages.dialogsSlice" }
func (*ConstructorMessagesDialogsSlice_71E094F3) isBoxedMessagesDialogs() {}
func NewConstructorMessagesDialogsSlice_71E094F3() *ConstructorMessagesDialogsSlice_71E094F3 {
	return &ConstructorMessagesDialogsSlice_71E094F3{}
}

type MethodMessagesDiscardEncryption_F393AEA0 struct {
	FFlags1         uint32
	FDeleteHistory2 bool
	FChatId3        int32
}

func (*MethodMessagesDiscardEncryption_F393AEA0) TLID() uint32   { return 0xf393aea0 }
func (*MethodMessagesDiscardEncryption_F393AEA0) TLName() string { return "messages.discardEncryption" }
func NewMethodMessagesDiscardEncryption_F393AEA0() *MethodMessagesDiscardEncryption_F393AEA0 {
	return &MethodMessagesDiscardEncryption_F393AEA0{}
}

type ConstructorMessagesDiscussionMessage_A6341782 struct {
	FFlags1           uint32
	FMessages2        []core.Value
	FMaxId3           *int32
	FReadInboxMaxId4  *int32
	FReadOutboxMaxId5 *int32
	FUnreadCount6     int32
	FChats7           []core.Value
	FUsers8           []core.Value
}

func (*ConstructorMessagesDiscussionMessage_A6341782) TLID() uint32 { return 0xa6341782 }
func (*ConstructorMessagesDiscussionMessage_A6341782) TLName() string {
	return "messages.discussionMessage"
}
func (*ConstructorMessagesDiscussionMessage_A6341782) isBoxedMessagesDiscussionMessage() {}
func NewConstructorMessagesDiscussionMessage_A6341782() *ConstructorMessagesDiscussionMessage_A6341782 {
	return &ConstructorMessagesDiscussionMessage_A6341782{}
}

type MethodMessagesEditChatAbout_DEF60797 struct {
	FPeer1  core.Value
	FAbout2 core.String
}

func (*MethodMessagesEditChatAbout_DEF60797) TLID() uint32   { return 0xdef60797 }
func (*MethodMessagesEditChatAbout_DEF60797) TLName() string { return "messages.editChatAbout" }
func NewMethodMessagesEditChatAbout_DEF60797() *MethodMessagesEditChatAbout_DEF60797 {
	return &MethodMessagesEditChatAbout_DEF60797{}
}

type MethodMessagesEditChatAdmin_A85BD1C2 struct {
	FChatId1  int64
	FUserId2  core.Value
	FIsAdmin3 core.Value
}

func (*MethodMessagesEditChatAdmin_A85BD1C2) TLID() uint32   { return 0xa85bd1c2 }
func (*MethodMessagesEditChatAdmin_A85BD1C2) TLName() string { return "messages.editChatAdmin" }
func NewMethodMessagesEditChatAdmin_A85BD1C2() *MethodMessagesEditChatAdmin_A85BD1C2 {
	return &MethodMessagesEditChatAdmin_A85BD1C2{}
}

type MethodMessagesEditChatCreator_F743B857 struct {
	FPeer1     core.Value
	FUserId2   core.Value
	FPassword3 core.Value
}

func (*MethodMessagesEditChatCreator_F743B857) TLID() uint32   { return 0xf743b857 }
func (*MethodMessagesEditChatCreator_F743B857) TLName() string { return "messages.editChatCreator" }
func NewMethodMessagesEditChatCreator_F743B857() *MethodMessagesEditChatCreator_F743B857 {
	return &MethodMessagesEditChatCreator_F743B857{}
}

type MethodMessagesEditChatDefaultBannedRights_A5866B41 struct {
	FPeer1         core.Value
	FBannedRights2 core.Value
}

func (*MethodMessagesEditChatDefaultBannedRights_A5866B41) TLID() uint32 { return 0xa5866b41 }
func (*MethodMessagesEditChatDefaultBannedRights_A5866B41) TLName() string {
	return "messages.editChatDefaultBannedRights"
}
func NewMethodMessagesEditChatDefaultBannedRights_A5866B41() *MethodMessagesEditChatDefaultBannedRights_A5866B41 {
	return &MethodMessagesEditChatDefaultBannedRights_A5866B41{}
}

type MethodMessagesEditChatParticipantRank_A00F32B0 struct {
	FPeer1        core.Value
	FParticipant2 core.Value
	FRank3        core.String
}

func (*MethodMessagesEditChatParticipantRank_A00F32B0) TLID() uint32 { return 0xa00f32b0 }
func (*MethodMessagesEditChatParticipantRank_A00F32B0) TLName() string {
	return "messages.editChatParticipantRank"
}
func NewMethodMessagesEditChatParticipantRank_A00F32B0() *MethodMessagesEditChatParticipantRank_A00F32B0 {
	return &MethodMessagesEditChatParticipantRank_A00F32B0{}
}

type MethodMessagesEditChatPhoto_35DDD674 struct {
	FChatId1 int64
	FPhoto2  core.Value
}

func (*MethodMessagesEditChatPhoto_35DDD674) TLID() uint32   { return 0x35ddd674 }
func (*MethodMessagesEditChatPhoto_35DDD674) TLName() string { return "messages.editChatPhoto" }
func NewMethodMessagesEditChatPhoto_35DDD674() *MethodMessagesEditChatPhoto_35DDD674 {
	return &MethodMessagesEditChatPhoto_35DDD674{}
}

type MethodMessagesEditChatTitle_73783FFD struct {
	FChatId1 int64
	FTitle2  core.String
}

func (*MethodMessagesEditChatTitle_73783FFD) TLID() uint32   { return 0x73783ffd }
func (*MethodMessagesEditChatTitle_73783FFD) TLName() string { return "messages.editChatTitle" }
func NewMethodMessagesEditChatTitle_73783FFD() *MethodMessagesEditChatTitle_73783FFD {
	return &MethodMessagesEditChatTitle_73783FFD{}
}

type MethodMessagesEditExportedChatInvite_BDCA2F75 struct {
	FFlags1         uint32
	FRevoked2       bool
	FPeer3          core.Value
	FLink4          core.String
	FExpireDate5    *int32
	FUsageLimit6    *int32
	FRequestNeeded7 core.Value
	FTitle8         *core.String
}

func (*MethodMessagesEditExportedChatInvite_BDCA2F75) TLID() uint32 { return 0xbdca2f75 }
func (*MethodMessagesEditExportedChatInvite_BDCA2F75) TLName() string {
	return "messages.editExportedChatInvite"
}
func NewMethodMessagesEditExportedChatInvite_BDCA2F75() *MethodMessagesEditExportedChatInvite_BDCA2F75 {
	return &MethodMessagesEditExportedChatInvite_BDCA2F75{}
}

type MethodMessagesEditFactCheck_0589EE75 struct {
	FPeer1  core.Value
	FMsgId2 int32
	FText3  core.Value
}

func (*MethodMessagesEditFactCheck_0589EE75) TLID() uint32   { return 0x0589ee75 }
func (*MethodMessagesEditFactCheck_0589EE75) TLName() string { return "messages.editFactCheck" }
func NewMethodMessagesEditFactCheck_0589EE75() *MethodMessagesEditFactCheck_0589EE75 {
	return &MethodMessagesEditFactCheck_0589EE75{}
}

type MethodMessagesEditForumTopic_CECC1134 struct {
	FFlags1       uint32
	FPeer2        core.Value
	FTopicId3     int32
	FTitle4       *core.String
	FIconEmojiId5 *int64
	FClosed6      core.Value
	FHidden7      core.Value
}

func (*MethodMessagesEditForumTopic_CECC1134) TLID() uint32   { return 0xcecc1134 }
func (*MethodMessagesEditForumTopic_CECC1134) TLName() string { return "messages.editForumTopic" }
func NewMethodMessagesEditForumTopic_CECC1134() *MethodMessagesEditForumTopic_CECC1134 {
	return &MethodMessagesEditForumTopic_CECC1134{}
}

type MethodMessagesEditInlineBotMessage_A423BB51 struct {
	FFlags1       uint32
	FNoWebpage2   bool
	FInvertMedia3 bool
	FId4          core.Value
	FMessage5     *core.String
	FMedia6       core.Value
	FReplyMarkup7 core.Value
	FEntities8    *[]core.Value
	FRichMessage9 core.Value
}

func (*MethodMessagesEditInlineBotMessage_A423BB51) TLID() uint32 { return 0xa423bb51 }
func (*MethodMessagesEditInlineBotMessage_A423BB51) TLName() string {
	return "messages.editInlineBotMessage"
}
func NewMethodMessagesEditInlineBotMessage_A423BB51() *MethodMessagesEditInlineBotMessage_A423BB51 {
	return &MethodMessagesEditInlineBotMessage_A423BB51{}
}

type MethodMessagesEditInlineBotMessageWidgetData_6396CE2B struct {
	FFlags1      uint32
	FId2         core.Value
	FPublicData3 *core.String
	FChatData4   *core.String
}

func (*MethodMessagesEditInlineBotMessageWidgetData_6396CE2B) TLID() uint32 { return 0x6396ce2b }
func (*MethodMessagesEditInlineBotMessageWidgetData_6396CE2B) TLName() string {
	return "messages.editInlineBotMessageWidgetData"
}
func NewMethodMessagesEditInlineBotMessageWidgetData_6396CE2B() *MethodMessagesEditInlineBotMessageWidgetData_6396CE2B {
	return &MethodMessagesEditInlineBotMessageWidgetData_6396CE2B{}
}

type MethodMessagesEditMessage_B106E66C struct {
	FFlags1                 uint32
	FNoWebpage2             bool
	FInvertMedia3           bool
	FPeer4                  core.Value
	FId5                    int32
	FMessage6               *core.String
	FMedia7                 core.Value
	FReplyMarkup8           core.Value
	FEntities9              *[]core.Value
	FScheduleDate10         *int32
	FScheduleRepeatPeriod11 *int32
	FQuickReplyShortcutId12 *int32
	FRichMessage13          core.Value
}

func (*MethodMessagesEditMessage_B106E66C) TLID() uint32   { return 0xb106e66c }
func (*MethodMessagesEditMessage_B106E66C) TLName() string { return "messages.editMessage" }
func NewMethodMessagesEditMessage_B106E66C() *MethodMessagesEditMessage_B106E66C {
	return &MethodMessagesEditMessage_B106E66C{}
}

type MethodMessagesEditMessageWidgetData_F624BC1E struct {
	FFlags1      uint32
	FPeer2       core.Value
	FId3         int32
	FPublicData4 *core.String
	FChatData5   *core.String
}

func (*MethodMessagesEditMessageWidgetData_F624BC1E) TLID() uint32 { return 0xf624bc1e }
func (*MethodMessagesEditMessageWidgetData_F624BC1E) TLName() string {
	return "messages.editMessageWidgetData"
}
func NewMethodMessagesEditMessageWidgetData_F624BC1E() *MethodMessagesEditMessageWidgetData_F624BC1E {
	return &MethodMessagesEditMessageWidgetData_F624BC1E{}
}

type MethodMessagesEditQuickReplyShortcut_5C003CEF struct {
	FShortcutId1 int32
	FShortcut2   core.String
}

func (*MethodMessagesEditQuickReplyShortcut_5C003CEF) TLID() uint32 { return 0x5c003cef }
func (*MethodMessagesEditQuickReplyShortcut_5C003CEF) TLName() string {
	return "messages.editQuickReplyShortcut"
}
func NewMethodMessagesEditQuickReplyShortcut_5C003CEF() *MethodMessagesEditQuickReplyShortcut_5C003CEF {
	return &MethodMessagesEditQuickReplyShortcut_5C003CEF{}
}

type MethodMessagesEditWidgetData_EAC343C0 struct {
	FFlags1      uint32
	FWidgetId2   int64
	FPublicData3 core.String
	FCacheTime4  *int32
}

func (*MethodMessagesEditWidgetData_EAC343C0) TLID() uint32   { return 0xeac343c0 }
func (*MethodMessagesEditWidgetData_EAC343C0) TLName() string { return "messages.editWidgetData" }
func NewMethodMessagesEditWidgetData_EAC343C0() *MethodMessagesEditWidgetData_EAC343C0 {
	return &MethodMessagesEditWidgetData_EAC343C0{}
}

type ConstructorMessagesEmojiGameDiceInfo_44E56023 struct {
	FFlags1         uint32
	FGameHash2      core.String
	FPrevStake3     int64
	FCurrentStreak4 int32
	FParams5        []int32
	FPlaysLeft6     *int32
}

func (*ConstructorMessagesEmojiGameDiceInfo_44E56023) TLID() uint32 { return 0x44e56023 }
func (*ConstructorMessagesEmojiGameDiceInfo_44E56023) TLName() string {
	return "messages.emojiGameDiceInfo"
}
func (*ConstructorMessagesEmojiGameDiceInfo_44E56023) isBoxedMessagesEmojiGameInfo() {}
func NewConstructorMessagesEmojiGameDiceInfo_44E56023() *ConstructorMessagesEmojiGameDiceInfo_44E56023 {
	return &ConstructorMessagesEmojiGameDiceInfo_44E56023{}
}

type ConstructorMessagesEmojiGameOutcome_DA2AD647 struct {
	FSeed1           core.Bytes
	FStakeTonAmount2 int64
	FTonAmount3      int64
}

func (*ConstructorMessagesEmojiGameOutcome_DA2AD647) TLID() uint32 { return 0xda2ad647 }
func (*ConstructorMessagesEmojiGameOutcome_DA2AD647) TLName() string {
	return "messages.emojiGameOutcome"
}
func (*ConstructorMessagesEmojiGameOutcome_DA2AD647) isBoxedMessagesEmojiGameOutcome() {}
func NewConstructorMessagesEmojiGameOutcome_DA2AD647() *ConstructorMessagesEmojiGameOutcome_DA2AD647 {
	return &ConstructorMessagesEmojiGameOutcome_DA2AD647{}
}

type ConstructorMessagesEmojiGameUnavailable_59E65335 struct {
}

func (*ConstructorMessagesEmojiGameUnavailable_59E65335) TLID() uint32 { return 0x59e65335 }
func (*ConstructorMessagesEmojiGameUnavailable_59E65335) TLName() string {
	return "messages.emojiGameUnavailable"
}
func (*ConstructorMessagesEmojiGameUnavailable_59E65335) isBoxedMessagesEmojiGameInfo() {}
func NewConstructorMessagesEmojiGameUnavailable_59E65335() *ConstructorMessagesEmojiGameUnavailable_59E65335 {
	return &ConstructorMessagesEmojiGameUnavailable_59E65335{}
}

type ConstructorMessagesEmojiGroups_881FB94B struct {
	FHash1   int32
	FGroups2 []core.Value
}

func (*ConstructorMessagesEmojiGroups_881FB94B) TLID() uint32                { return 0x881fb94b }
func (*ConstructorMessagesEmojiGroups_881FB94B) TLName() string              { return "messages.emojiGroups" }
func (*ConstructorMessagesEmojiGroups_881FB94B) isBoxedMessagesEmojiGroups() {}
func NewConstructorMessagesEmojiGroups_881FB94B() *ConstructorMessagesEmojiGroups_881FB94B {
	return &ConstructorMessagesEmojiGroups_881FB94B{}
}

type ConstructorMessagesEmojiGroupsNotModified_6FB4AD87 struct {
}

func (*ConstructorMessagesEmojiGroupsNotModified_6FB4AD87) TLID() uint32 { return 0x6fb4ad87 }
func (*ConstructorMessagesEmojiGroupsNotModified_6FB4AD87) TLName() string {
	return "messages.emojiGroupsNotModified"
}
func (*ConstructorMessagesEmojiGroupsNotModified_6FB4AD87) isBoxedMessagesEmojiGroups() {}
func NewConstructorMessagesEmojiGroupsNotModified_6FB4AD87() *ConstructorMessagesEmojiGroupsNotModified_6FB4AD87 {
	return &ConstructorMessagesEmojiGroupsNotModified_6FB4AD87{}
}

type MethodMessagesExportChatInvite_A455DE90 struct {
	FFlags1                 uint32
	FLegacyRevokePermanent2 bool
	FRequestNeeded3         bool
	FPeer4                  core.Value
	FExpireDate5            *int32
	FUsageLimit6            *int32
	FTitle7                 *core.String
	FSubscriptionPricing8   core.Value
}

func (*MethodMessagesExportChatInvite_A455DE90) TLID() uint32   { return 0xa455de90 }
func (*MethodMessagesExportChatInvite_A455DE90) TLName() string { return "messages.exportChatInvite" }
func NewMethodMessagesExportChatInvite_A455DE90() *MethodMessagesExportChatInvite_A455DE90 {
	return &MethodMessagesExportChatInvite_A455DE90{}
}

type ConstructorMessagesExportedChatInvite_1871BE50 struct {
	FInvite1 core.Value
	FUsers2  []core.Value
}

func (*ConstructorMessagesExportedChatInvite_1871BE50) TLID() uint32 { return 0x1871be50 }
func (*ConstructorMessagesExportedChatInvite_1871BE50) TLName() string {
	return "messages.exportedChatInvite"
}
func (*ConstructorMessagesExportedChatInvite_1871BE50) isBoxedMessagesExportedChatInvite() {}
func NewConstructorMessagesExportedChatInvite_1871BE50() *ConstructorMessagesExportedChatInvite_1871BE50 {
	return &ConstructorMessagesExportedChatInvite_1871BE50{}
}

type ConstructorMessagesExportedChatInviteReplaced_222600EF struct {
	FInvite1    core.Value
	FNewInvite2 core.Value
	FUsers3     []core.Value
}

func (*ConstructorMessagesExportedChatInviteReplaced_222600EF) TLID() uint32 { return 0x222600ef }
func (*ConstructorMessagesExportedChatInviteReplaced_222600EF) TLName() string {
	return "messages.exportedChatInviteReplaced"
}
func (*ConstructorMessagesExportedChatInviteReplaced_222600EF) isBoxedMessagesExportedChatInvite() {}
func NewConstructorMessagesExportedChatInviteReplaced_222600EF() *ConstructorMessagesExportedChatInviteReplaced_222600EF {
	return &ConstructorMessagesExportedChatInviteReplaced_222600EF{}
}

type ConstructorMessagesExportedChatInvites_BDC62DCC struct {
	FCount1   int32
	FInvites2 []core.Value
	FUsers3   []core.Value
}

func (*ConstructorMessagesExportedChatInvites_BDC62DCC) TLID() uint32 { return 0xbdc62dcc }
func (*ConstructorMessagesExportedChatInvites_BDC62DCC) TLName() string {
	return "messages.exportedChatInvites"
}
func (*ConstructorMessagesExportedChatInvites_BDC62DCC) isBoxedMessagesExportedChatInvites() {}
func NewConstructorMessagesExportedChatInvites_BDC62DCC() *ConstructorMessagesExportedChatInvites_BDC62DCC {
	return &ConstructorMessagesExportedChatInvites_BDC62DCC{}
}

type MethodMessagesFaveSticker_B9FFC55B struct {
	FId1     core.Value
	FUnfave2 core.Value
}

func (*MethodMessagesFaveSticker_B9FFC55B) TLID() uint32   { return 0xb9ffc55b }
func (*MethodMessagesFaveSticker_B9FFC55B) TLName() string { return "messages.faveSticker" }
func NewMethodMessagesFaveSticker_B9FFC55B() *MethodMessagesFaveSticker_B9FFC55B {
	return &MethodMessagesFaveSticker_B9FFC55B{}
}

type ConstructorMessagesFavedStickers_2CB51097 struct {
	FHash1     int64
	FPacks2    []core.Value
	FStickers3 []core.Value
}

func (*ConstructorMessagesFavedStickers_2CB51097) TLID() uint32                  { return 0x2cb51097 }
func (*ConstructorMessagesFavedStickers_2CB51097) TLName() string                { return "messages.favedStickers" }
func (*ConstructorMessagesFavedStickers_2CB51097) isBoxedMessagesFavedStickers() {}
func NewConstructorMessagesFavedStickers_2CB51097() *ConstructorMessagesFavedStickers_2CB51097 {
	return &ConstructorMessagesFavedStickers_2CB51097{}
}

type ConstructorMessagesFavedStickersNotModified_9E8FA6D3 struct {
}

func (*ConstructorMessagesFavedStickersNotModified_9E8FA6D3) TLID() uint32 { return 0x9e8fa6d3 }
func (*ConstructorMessagesFavedStickersNotModified_9E8FA6D3) TLName() string {
	return "messages.favedStickersNotModified"
}
func (*ConstructorMessagesFavedStickersNotModified_9E8FA6D3) isBoxedMessagesFavedStickers() {}
func NewConstructorMessagesFavedStickersNotModified_9E8FA6D3() *ConstructorMessagesFavedStickersNotModified_9E8FA6D3 {
	return &ConstructorMessagesFavedStickersNotModified_9E8FA6D3{}
}

type ConstructorMessagesFeaturedStickers_BE382906 struct {
	FFlags1   uint32
	FPremium2 bool
	FHash3    int64
	FCount4   int32
	FSets5    []core.Value
	FUnread6  []int64
}

func (*ConstructorMessagesFeaturedStickers_BE382906) TLID() uint32 { return 0xbe382906 }
func (*ConstructorMessagesFeaturedStickers_BE382906) TLName() string {
	return "messages.featuredStickers"
}
func (*ConstructorMessagesFeaturedStickers_BE382906) isBoxedMessagesFeaturedStickers() {}
func NewConstructorMessagesFeaturedStickers_BE382906() *ConstructorMessagesFeaturedStickers_BE382906 {
	return &ConstructorMessagesFeaturedStickers_BE382906{}
}

type ConstructorMessagesFeaturedStickersNotModified_C6DC0C66 struct {
	FCount1 int32
}

func (*ConstructorMessagesFeaturedStickersNotModified_C6DC0C66) TLID() uint32 { return 0xc6dc0c66 }
func (*ConstructorMessagesFeaturedStickersNotModified_C6DC0C66) TLName() string {
	return "messages.featuredStickersNotModified"
}
func (*ConstructorMessagesFeaturedStickersNotModified_C6DC0C66) isBoxedMessagesFeaturedStickers() {}
func NewConstructorMessagesFeaturedStickersNotModified_C6DC0C66() *ConstructorMessagesFeaturedStickersNotModified_C6DC0C66 {
	return &ConstructorMessagesFeaturedStickersNotModified_C6DC0C66{}
}

type ConstructorMessagesForumTopics_367617D3 struct {
	FFlags1             uint32
	FOrderByCreateDate2 bool
	FCount3             int32
	FTopics4            []core.Value
	FMessages5          []core.Value
	FChats6             []core.Value
	FUsers7             []core.Value
	FPts8               int32
}

func (*ConstructorMessagesForumTopics_367617D3) TLID() uint32                { return 0x367617d3 }
func (*ConstructorMessagesForumTopics_367617D3) TLName() string              { return "messages.forumTopics" }
func (*ConstructorMessagesForumTopics_367617D3) isBoxedMessagesForumTopics() {}
func NewConstructorMessagesForumTopics_367617D3() *ConstructorMessagesForumTopics_367617D3 {
	return &ConstructorMessagesForumTopics_367617D3{}
}

type MethodMessagesForwardMessages_13704A7C struct {
	FFlags1                 uint32
	FSilent2                bool
	FBackground3            bool
	FWithMyScore4           bool
	FDropAuthor5            bool
	FDropMediaCaptions6     bool
	FNoforwards7            bool
	FAllowPaidFloodskip8    bool
	FFromEphemeral9         bool
	FFromPeer10             core.Value
	FId11                   []int32
	FRandomId12             []int64
	FToPeer13               core.Value
	FTopMsgId14             *int32
	FReplyTo15              core.Value
	FScheduleDate16         *int32
	FScheduleRepeatPeriod17 *int32
	FSendAs18               core.Value
	FQuickReplyShortcut19   core.Value
	FEffect20               *int64
	FVideoTimestamp21       *int32
	FAllowPaidStars22       *int64
	FSuggestedPost23        core.Value
}

func (*MethodMessagesForwardMessages_13704A7C) TLID() uint32   { return 0x13704a7c }
func (*MethodMessagesForwardMessages_13704A7C) TLName() string { return "messages.forwardMessages" }
func NewMethodMessagesForwardMessages_13704A7C() *MethodMessagesForwardMessages_13704A7C {
	return &MethodMessagesForwardMessages_13704A7C{}
}

type ConstructorMessagesFoundStickerSets_8AF09DD2 struct {
	FHash1 int64
	FSets2 []core.Value
}

func (*ConstructorMessagesFoundStickerSets_8AF09DD2) TLID() uint32 { return 0x8af09dd2 }
func (*ConstructorMessagesFoundStickerSets_8AF09DD2) TLName() string {
	return "messages.foundStickerSets"
}
func (*ConstructorMessagesFoundStickerSets_8AF09DD2) isBoxedMessagesFoundStickerSets() {}
func NewConstructorMessagesFoundStickerSets_8AF09DD2() *ConstructorMessagesFoundStickerSets_8AF09DD2 {
	return &ConstructorMessagesFoundStickerSets_8AF09DD2{}
}

type ConstructorMessagesFoundStickerSetsNotModified_0D54B65D struct {
}

func (*ConstructorMessagesFoundStickerSetsNotModified_0D54B65D) TLID() uint32 { return 0x0d54b65d }
func (*ConstructorMessagesFoundStickerSetsNotModified_0D54B65D) TLName() string {
	return "messages.foundStickerSetsNotModified"
}
func (*ConstructorMessagesFoundStickerSetsNotModified_0D54B65D) isBoxedMessagesFoundStickerSets() {}
func NewConstructorMessagesFoundStickerSetsNotModified_0D54B65D() *ConstructorMessagesFoundStickerSetsNotModified_0D54B65D {
	return &ConstructorMessagesFoundStickerSetsNotModified_0D54B65D{}
}

type ConstructorMessagesFoundStickers_82C9E290 struct {
	FFlags1      uint32
	FNextOffset2 *int32
	FHash3       int64
	FStickers4   []core.Value
}

func (*ConstructorMessagesFoundStickers_82C9E290) TLID() uint32                  { return 0x82c9e290 }
func (*ConstructorMessagesFoundStickers_82C9E290) TLName() string                { return "messages.foundStickers" }
func (*ConstructorMessagesFoundStickers_82C9E290) isBoxedMessagesFoundStickers() {}
func NewConstructorMessagesFoundStickers_82C9E290() *ConstructorMessagesFoundStickers_82C9E290 {
	return &ConstructorMessagesFoundStickers_82C9E290{}
}

type ConstructorMessagesFoundStickersNotModified_6010C534 struct {
	FFlags1      uint32
	FNextOffset2 *int32
}

func (*ConstructorMessagesFoundStickersNotModified_6010C534) TLID() uint32 { return 0x6010c534 }
func (*ConstructorMessagesFoundStickersNotModified_6010C534) TLName() string {
	return "messages.foundStickersNotModified"
}
func (*ConstructorMessagesFoundStickersNotModified_6010C534) isBoxedMessagesFoundStickers() {}
func NewConstructorMessagesFoundStickersNotModified_6010C534() *ConstructorMessagesFoundStickersNotModified_6010C534 {
	return &ConstructorMessagesFoundStickersNotModified_6010C534{}
}

type MethodMessagesGetAdminsWithInvites_3920E6EF struct {
	FPeer1 core.Value
}

func (*MethodMessagesGetAdminsWithInvites_3920E6EF) TLID() uint32 { return 0x3920e6ef }
func (*MethodMessagesGetAdminsWithInvites_3920E6EF) TLName() string {
	return "messages.getAdminsWithInvites"
}
func NewMethodMessagesGetAdminsWithInvites_3920E6EF() *MethodMessagesGetAdminsWithInvites_3920E6EF {
	return &MethodMessagesGetAdminsWithInvites_3920E6EF{}
}

type MethodMessagesGetAllDrafts_6A3F8D65 struct {
}

func (*MethodMessagesGetAllDrafts_6A3F8D65) TLID() uint32   { return 0x6a3f8d65 }
func (*MethodMessagesGetAllDrafts_6A3F8D65) TLName() string { return "messages.getAllDrafts" }
func NewMethodMessagesGetAllDrafts_6A3F8D65() *MethodMessagesGetAllDrafts_6A3F8D65 {
	return &MethodMessagesGetAllDrafts_6A3F8D65{}
}

type MethodMessagesGetAllStickers_B8A0A1A8 struct {
	FHash1 int64
}

func (*MethodMessagesGetAllStickers_B8A0A1A8) TLID() uint32   { return 0xb8a0a1a8 }
func (*MethodMessagesGetAllStickers_B8A0A1A8) TLName() string { return "messages.getAllStickers" }
func NewMethodMessagesGetAllStickers_B8A0A1A8() *MethodMessagesGetAllStickers_B8A0A1A8 {
	return &MethodMessagesGetAllStickers_B8A0A1A8{}
}

type MethodMessagesGetArchivedStickers_57F17692 struct {
	FFlags1    uint32
	FMasks2    bool
	FEmojis3   bool
	FOffsetId4 int64
	FLimit5    int32
}

func (*MethodMessagesGetArchivedStickers_57F17692) TLID() uint32 { return 0x57f17692 }
func (*MethodMessagesGetArchivedStickers_57F17692) TLName() string {
	return "messages.getArchivedStickers"
}
func NewMethodMessagesGetArchivedStickers_57F17692() *MethodMessagesGetArchivedStickers_57F17692 {
	return &MethodMessagesGetArchivedStickers_57F17692{}
}

type MethodMessagesGetAttachMenuBot_77216192 struct {
	FBot1 core.Value
}

func (*MethodMessagesGetAttachMenuBot_77216192) TLID() uint32   { return 0x77216192 }
func (*MethodMessagesGetAttachMenuBot_77216192) TLName() string { return "messages.getAttachMenuBot" }
func NewMethodMessagesGetAttachMenuBot_77216192() *MethodMessagesGetAttachMenuBot_77216192 {
	return &MethodMessagesGetAttachMenuBot_77216192{}
}

type MethodMessagesGetAttachMenuBots_16FCC2CB struct {
	FHash1 int64
}

func (*MethodMessagesGetAttachMenuBots_16FCC2CB) TLID() uint32   { return 0x16fcc2cb }
func (*MethodMessagesGetAttachMenuBots_16FCC2CB) TLName() string { return "messages.getAttachMenuBots" }
func NewMethodMessagesGetAttachMenuBots_16FCC2CB() *MethodMessagesGetAttachMenuBots_16FCC2CB {
	return &MethodMessagesGetAttachMenuBots_16FCC2CB{}
}

type MethodMessagesGetAttachedStickers_CC5B67CC struct {
	FMedia1 core.Value
}

func (*MethodMessagesGetAttachedStickers_CC5B67CC) TLID() uint32 { return 0xcc5b67cc }
func (*MethodMessagesGetAttachedStickers_CC5B67CC) TLName() string {
	return "messages.getAttachedStickers"
}
func NewMethodMessagesGetAttachedStickers_CC5B67CC() *MethodMessagesGetAttachedStickers_CC5B67CC {
	return &MethodMessagesGetAttachedStickers_CC5B67CC{}
}

type MethodMessagesGetAvailableEffects_DEA20A39 struct {
	FHash1 int32
}

func (*MethodMessagesGetAvailableEffects_DEA20A39) TLID() uint32 { return 0xdea20a39 }
func (*MethodMessagesGetAvailableEffects_DEA20A39) TLName() string {
	return "messages.getAvailableEffects"
}
func NewMethodMessagesGetAvailableEffects_DEA20A39() *MethodMessagesGetAvailableEffects_DEA20A39 {
	return &MethodMessagesGetAvailableEffects_DEA20A39{}
}

type MethodMessagesGetAvailableReactions_18DEA0AC struct {
	FHash1 int32
}

func (*MethodMessagesGetAvailableReactions_18DEA0AC) TLID() uint32 { return 0x18dea0ac }
func (*MethodMessagesGetAvailableReactions_18DEA0AC) TLName() string {
	return "messages.getAvailableReactions"
}
func NewMethodMessagesGetAvailableReactions_18DEA0AC() *MethodMessagesGetAvailableReactions_18DEA0AC {
	return &MethodMessagesGetAvailableReactions_18DEA0AC{}
}

type MethodMessagesGetBotApp_34FDC5C3 struct {
	FApp1  core.Value
	FHash2 int64
}

func (*MethodMessagesGetBotApp_34FDC5C3) TLID() uint32   { return 0x34fdc5c3 }
func (*MethodMessagesGetBotApp_34FDC5C3) TLName() string { return "messages.getBotApp" }
func NewMethodMessagesGetBotApp_34FDC5C3() *MethodMessagesGetBotApp_34FDC5C3 {
	return &MethodMessagesGetBotApp_34FDC5C3{}
}

type MethodMessagesGetBotCallbackAnswer_9342CA07 struct {
	FFlags1    uint32
	FGame2     bool
	FPeer3     core.Value
	FMsgId4    int32
	FData5     *core.Bytes
	FPassword6 core.Value
}

func (*MethodMessagesGetBotCallbackAnswer_9342CA07) TLID() uint32 { return 0x9342ca07 }
func (*MethodMessagesGetBotCallbackAnswer_9342CA07) TLName() string {
	return "messages.getBotCallbackAnswer"
}
func NewMethodMessagesGetBotCallbackAnswer_9342CA07() *MethodMessagesGetBotCallbackAnswer_9342CA07 {
	return &MethodMessagesGetBotCallbackAnswer_9342CA07{}
}

type MethodMessagesGetBotWidgetQueryAnswer_5C550579 struct {
	FPeer1      core.Value
	FMsgId2     int32
	FQueryType3 core.Value
	FData4      core.Bytes
}

func (*MethodMessagesGetBotWidgetQueryAnswer_5C550579) TLID() uint32 { return 0x5c550579 }
func (*MethodMessagesGetBotWidgetQueryAnswer_5C550579) TLName() string {
	return "messages.getBotWidgetQueryAnswer"
}
func NewMethodMessagesGetBotWidgetQueryAnswer_5C550579() *MethodMessagesGetBotWidgetQueryAnswer_5C550579 {
	return &MethodMessagesGetBotWidgetQueryAnswer_5C550579{}
}

type MethodMessagesGetChatInviteImporters_DF04DD4E struct {
	FFlags1               uint32
	FRequested2           bool
	FSubscriptionExpired3 bool
	FPeer4                core.Value
	FLink5                *core.String
	FQ6                   *core.String
	FOffsetDate7          int32
	FOffsetUser8          core.Value
	FLimit9               int32
}

func (*MethodMessagesGetChatInviteImporters_DF04DD4E) TLID() uint32 { return 0xdf04dd4e }
func (*MethodMessagesGetChatInviteImporters_DF04DD4E) TLName() string {
	return "messages.getChatInviteImporters"
}
func NewMethodMessagesGetChatInviteImporters_DF04DD4E() *MethodMessagesGetChatInviteImporters_DF04DD4E {
	return &MethodMessagesGetChatInviteImporters_DF04DD4E{}
}

type MethodMessagesGetChats_49E9528F struct {
	FId1 []int64
}

func (*MethodMessagesGetChats_49E9528F) TLID() uint32   { return 0x49e9528f }
func (*MethodMessagesGetChats_49E9528F) TLName() string { return "messages.getChats" }
func NewMethodMessagesGetChats_49E9528F() *MethodMessagesGetChats_49E9528F {
	return &MethodMessagesGetChats_49E9528F{}
}

type MethodMessagesGetCommonChats_E40CA104 struct {
	FUserId1 core.Value
	FMaxId2  int64
	FLimit3  int32
}

func (*MethodMessagesGetCommonChats_E40CA104) TLID() uint32   { return 0xe40ca104 }
func (*MethodMessagesGetCommonChats_E40CA104) TLName() string { return "messages.getCommonChats" }
func NewMethodMessagesGetCommonChats_E40CA104() *MethodMessagesGetCommonChats_E40CA104 {
	return &MethodMessagesGetCommonChats_E40CA104{}
}

type MethodMessagesGetCustomEmojiDocuments_D9AB0F54 struct {
	FDocumentId1 []int64
}

func (*MethodMessagesGetCustomEmojiDocuments_D9AB0F54) TLID() uint32 { return 0xd9ab0f54 }
func (*MethodMessagesGetCustomEmojiDocuments_D9AB0F54) TLName() string {
	return "messages.getCustomEmojiDocuments"
}
func NewMethodMessagesGetCustomEmojiDocuments_D9AB0F54() *MethodMessagesGetCustomEmojiDocuments_D9AB0F54 {
	return &MethodMessagesGetCustomEmojiDocuments_D9AB0F54{}
}

type MethodMessagesGetDefaultHistoryTTL_658B7188 struct {
}

func (*MethodMessagesGetDefaultHistoryTTL_658B7188) TLID() uint32 { return 0x658b7188 }
func (*MethodMessagesGetDefaultHistoryTTL_658B7188) TLName() string {
	return "messages.getDefaultHistoryTTL"
}
func NewMethodMessagesGetDefaultHistoryTTL_658B7188() *MethodMessagesGetDefaultHistoryTTL_658B7188 {
	return &MethodMessagesGetDefaultHistoryTTL_658B7188{}
}

type MethodMessagesGetDefaultTagReactions_BDF93428 struct {
	FHash1 int64
}

func (*MethodMessagesGetDefaultTagReactions_BDF93428) TLID() uint32 { return 0xbdf93428 }
func (*MethodMessagesGetDefaultTagReactions_BDF93428) TLName() string {
	return "messages.getDefaultTagReactions"
}
func NewMethodMessagesGetDefaultTagReactions_BDF93428() *MethodMessagesGetDefaultTagReactions_BDF93428 {
	return &MethodMessagesGetDefaultTagReactions_BDF93428{}
}

type MethodMessagesGetDhConfig_26CF8950 struct {
	FVersion1      int32
	FRandomLength2 int32
}

func (*MethodMessagesGetDhConfig_26CF8950) TLID() uint32   { return 0x26cf8950 }
func (*MethodMessagesGetDhConfig_26CF8950) TLName() string { return "messages.getDhConfig" }
func NewMethodMessagesGetDhConfig_26CF8950() *MethodMessagesGetDhConfig_26CF8950 {
	return &MethodMessagesGetDhConfig_26CF8950{}
}

type MethodMessagesGetDialogFilters_EFD48C89 struct {
}

func (*MethodMessagesGetDialogFilters_EFD48C89) TLID() uint32   { return 0xefd48c89 }
func (*MethodMessagesGetDialogFilters_EFD48C89) TLName() string { return "messages.getDialogFilters" }
func NewMethodMessagesGetDialogFilters_EFD48C89() *MethodMessagesGetDialogFilters_EFD48C89 {
	return &MethodMessagesGetDialogFilters_EFD48C89{}
}

type MethodMessagesGetDialogUnreadMarks_21202222 struct {
	FFlags1      uint32
	FParentPeer2 core.Value
}

func (*MethodMessagesGetDialogUnreadMarks_21202222) TLID() uint32 { return 0x21202222 }
func (*MethodMessagesGetDialogUnreadMarks_21202222) TLName() string {
	return "messages.getDialogUnreadMarks"
}
func NewMethodMessagesGetDialogUnreadMarks_21202222() *MethodMessagesGetDialogUnreadMarks_21202222 {
	return &MethodMessagesGetDialogUnreadMarks_21202222{}
}

type MethodMessagesGetDialogs_A0F4CB4F struct {
	FFlags1         uint32
	FExcludePinned2 bool
	FFolderId3      *int32
	FOffsetDate4    int32
	FOffsetId5      int32
	FOffsetPeer6    core.Value
	FLimit7         int32
	FHash8          int64
}

func (*MethodMessagesGetDialogs_A0F4CB4F) TLID() uint32   { return 0xa0f4cb4f }
func (*MethodMessagesGetDialogs_A0F4CB4F) TLName() string { return "messages.getDialogs" }
func NewMethodMessagesGetDialogs_A0F4CB4F() *MethodMessagesGetDialogs_A0F4CB4F {
	return &MethodMessagesGetDialogs_A0F4CB4F{}
}

type MethodMessagesGetDiscussionMessage_446972FD struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*MethodMessagesGetDiscussionMessage_446972FD) TLID() uint32 { return 0x446972fd }
func (*MethodMessagesGetDiscussionMessage_446972FD) TLName() string {
	return "messages.getDiscussionMessage"
}
func NewMethodMessagesGetDiscussionMessage_446972FD() *MethodMessagesGetDiscussionMessage_446972FD {
	return &MethodMessagesGetDiscussionMessage_446972FD{}
}

type MethodMessagesGetDocumentByHash_B1F2061F struct {
	FSha2561   core.Bytes
	FSize2     int64
	FMimeType3 core.String
}

func (*MethodMessagesGetDocumentByHash_B1F2061F) TLID() uint32   { return 0xb1f2061f }
func (*MethodMessagesGetDocumentByHash_B1F2061F) TLName() string { return "messages.getDocumentByHash" }
func NewMethodMessagesGetDocumentByHash_B1F2061F() *MethodMessagesGetDocumentByHash_B1F2061F {
	return &MethodMessagesGetDocumentByHash_B1F2061F{}
}

type MethodMessagesGetEmojiGameInfo_FB7E8CA7 struct {
}

func (*MethodMessagesGetEmojiGameInfo_FB7E8CA7) TLID() uint32   { return 0xfb7e8ca7 }
func (*MethodMessagesGetEmojiGameInfo_FB7E8CA7) TLName() string { return "messages.getEmojiGameInfo" }
func NewMethodMessagesGetEmojiGameInfo_FB7E8CA7() *MethodMessagesGetEmojiGameInfo_FB7E8CA7 {
	return &MethodMessagesGetEmojiGameInfo_FB7E8CA7{}
}

type MethodMessagesGetEmojiGroups_7488CE5B struct {
	FHash1 int32
}

func (*MethodMessagesGetEmojiGroups_7488CE5B) TLID() uint32   { return 0x7488ce5b }
func (*MethodMessagesGetEmojiGroups_7488CE5B) TLName() string { return "messages.getEmojiGroups" }
func NewMethodMessagesGetEmojiGroups_7488CE5B() *MethodMessagesGetEmojiGroups_7488CE5B {
	return &MethodMessagesGetEmojiGroups_7488CE5B{}
}

type MethodMessagesGetEmojiKeywords_35A0E062 struct {
	FLangCode1 core.String
}

func (*MethodMessagesGetEmojiKeywords_35A0E062) TLID() uint32   { return 0x35a0e062 }
func (*MethodMessagesGetEmojiKeywords_35A0E062) TLName() string { return "messages.getEmojiKeywords" }
func NewMethodMessagesGetEmojiKeywords_35A0E062() *MethodMessagesGetEmojiKeywords_35A0E062 {
	return &MethodMessagesGetEmojiKeywords_35A0E062{}
}

type MethodMessagesGetEmojiKeywordsDifference_1508B6AF struct {
	FLangCode1    core.String
	FFromVersion2 int32
}

func (*MethodMessagesGetEmojiKeywordsDifference_1508B6AF) TLID() uint32 { return 0x1508b6af }
func (*MethodMessagesGetEmojiKeywordsDifference_1508B6AF) TLName() string {
	return "messages.getEmojiKeywordsDifference"
}
func NewMethodMessagesGetEmojiKeywordsDifference_1508B6AF() *MethodMessagesGetEmojiKeywordsDifference_1508B6AF {
	return &MethodMessagesGetEmojiKeywordsDifference_1508B6AF{}
}

type MethodMessagesGetEmojiKeywordsLanguages_4E9963B2 struct {
	FLangCodes1 []core.String
}

func (*MethodMessagesGetEmojiKeywordsLanguages_4E9963B2) TLID() uint32 { return 0x4e9963b2 }
func (*MethodMessagesGetEmojiKeywordsLanguages_4E9963B2) TLName() string {
	return "messages.getEmojiKeywordsLanguages"
}
func NewMethodMessagesGetEmojiKeywordsLanguages_4E9963B2() *MethodMessagesGetEmojiKeywordsLanguages_4E9963B2 {
	return &MethodMessagesGetEmojiKeywordsLanguages_4E9963B2{}
}

type MethodMessagesGetEmojiProfilePhotoGroups_21A548F3 struct {
	FHash1 int32
}

func (*MethodMessagesGetEmojiProfilePhotoGroups_21A548F3) TLID() uint32 { return 0x21a548f3 }
func (*MethodMessagesGetEmojiProfilePhotoGroups_21A548F3) TLName() string {
	return "messages.getEmojiProfilePhotoGroups"
}
func NewMethodMessagesGetEmojiProfilePhotoGroups_21A548F3() *MethodMessagesGetEmojiProfilePhotoGroups_21A548F3 {
	return &MethodMessagesGetEmojiProfilePhotoGroups_21A548F3{}
}

type MethodMessagesGetEmojiStatusGroups_2ECD56CD struct {
	FHash1 int32
}

func (*MethodMessagesGetEmojiStatusGroups_2ECD56CD) TLID() uint32 { return 0x2ecd56cd }
func (*MethodMessagesGetEmojiStatusGroups_2ECD56CD) TLName() string {
	return "messages.getEmojiStatusGroups"
}
func NewMethodMessagesGetEmojiStatusGroups_2ECD56CD() *MethodMessagesGetEmojiStatusGroups_2ECD56CD {
	return &MethodMessagesGetEmojiStatusGroups_2ECD56CD{}
}

type MethodMessagesGetEmojiStickerGroups_1DD840F5 struct {
	FHash1 int32
}

func (*MethodMessagesGetEmojiStickerGroups_1DD840F5) TLID() uint32 { return 0x1dd840f5 }
func (*MethodMessagesGetEmojiStickerGroups_1DD840F5) TLName() string {
	return "messages.getEmojiStickerGroups"
}
func NewMethodMessagesGetEmojiStickerGroups_1DD840F5() *MethodMessagesGetEmojiStickerGroups_1DD840F5 {
	return &MethodMessagesGetEmojiStickerGroups_1DD840F5{}
}

type MethodMessagesGetEmojiStickers_FBFCA18F struct {
	FHash1 int64
}

func (*MethodMessagesGetEmojiStickers_FBFCA18F) TLID() uint32   { return 0xfbfca18f }
func (*MethodMessagesGetEmojiStickers_FBFCA18F) TLName() string { return "messages.getEmojiStickers" }
func NewMethodMessagesGetEmojiStickers_FBFCA18F() *MethodMessagesGetEmojiStickers_FBFCA18F {
	return &MethodMessagesGetEmojiStickers_FBFCA18F{}
}

type MethodMessagesGetEmojiURL_D5B10C26 struct {
	FLangCode1 core.String
}

func (*MethodMessagesGetEmojiURL_D5B10C26) TLID() uint32   { return 0xd5b10c26 }
func (*MethodMessagesGetEmojiURL_D5B10C26) TLName() string { return "messages.getEmojiURL" }
func NewMethodMessagesGetEmojiURL_D5B10C26() *MethodMessagesGetEmojiURL_D5B10C26 {
	return &MethodMessagesGetEmojiURL_D5B10C26{}
}

type MethodMessagesGetExportedChatInvite_73746F5C struct {
	FPeer1 core.Value
	FLink2 core.String
}

func (*MethodMessagesGetExportedChatInvite_73746F5C) TLID() uint32 { return 0x73746f5c }
func (*MethodMessagesGetExportedChatInvite_73746F5C) TLName() string {
	return "messages.getExportedChatInvite"
}
func NewMethodMessagesGetExportedChatInvite_73746F5C() *MethodMessagesGetExportedChatInvite_73746F5C {
	return &MethodMessagesGetExportedChatInvite_73746F5C{}
}

type MethodMessagesGetExportedChatInvites_A2B5A3F6 struct {
	FFlags1      uint32
	FRevoked2    bool
	FPeer3       core.Value
	FAdminId4    core.Value
	FOffsetDate5 *int32
	FOffsetLink6 *core.String
	FLimit7      int32
}

func (*MethodMessagesGetExportedChatInvites_A2B5A3F6) TLID() uint32 { return 0xa2b5a3f6 }
func (*MethodMessagesGetExportedChatInvites_A2B5A3F6) TLName() string {
	return "messages.getExportedChatInvites"
}
func NewMethodMessagesGetExportedChatInvites_A2B5A3F6() *MethodMessagesGetExportedChatInvites_A2B5A3F6 {
	return &MethodMessagesGetExportedChatInvites_A2B5A3F6{}
}

type MethodMessagesGetExtendedMedia_84F80814 struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodMessagesGetExtendedMedia_84F80814) TLID() uint32   { return 0x84f80814 }
func (*MethodMessagesGetExtendedMedia_84F80814) TLName() string { return "messages.getExtendedMedia" }
func NewMethodMessagesGetExtendedMedia_84F80814() *MethodMessagesGetExtendedMedia_84F80814 {
	return &MethodMessagesGetExtendedMedia_84F80814{}
}

type MethodMessagesGetFactCheck_B9CDC5EE struct {
	FPeer1  core.Value
	FMsgId2 []int32
}

func (*MethodMessagesGetFactCheck_B9CDC5EE) TLID() uint32   { return 0xb9cdc5ee }
func (*MethodMessagesGetFactCheck_B9CDC5EE) TLName() string { return "messages.getFactCheck" }
func NewMethodMessagesGetFactCheck_B9CDC5EE() *MethodMessagesGetFactCheck_B9CDC5EE {
	return &MethodMessagesGetFactCheck_B9CDC5EE{}
}

type MethodMessagesGetFavedStickers_04F1AAA9 struct {
	FHash1 int64
}

func (*MethodMessagesGetFavedStickers_04F1AAA9) TLID() uint32   { return 0x04f1aaa9 }
func (*MethodMessagesGetFavedStickers_04F1AAA9) TLName() string { return "messages.getFavedStickers" }
func NewMethodMessagesGetFavedStickers_04F1AAA9() *MethodMessagesGetFavedStickers_04F1AAA9 {
	return &MethodMessagesGetFavedStickers_04F1AAA9{}
}

type MethodMessagesGetFeaturedEmojiStickers_0ECF6736 struct {
	FHash1 int64
}

func (*MethodMessagesGetFeaturedEmojiStickers_0ECF6736) TLID() uint32 { return 0x0ecf6736 }
func (*MethodMessagesGetFeaturedEmojiStickers_0ECF6736) TLName() string {
	return "messages.getFeaturedEmojiStickers"
}
func NewMethodMessagesGetFeaturedEmojiStickers_0ECF6736() *MethodMessagesGetFeaturedEmojiStickers_0ECF6736 {
	return &MethodMessagesGetFeaturedEmojiStickers_0ECF6736{}
}

type MethodMessagesGetFeaturedStickers_64780B14 struct {
	FHash1 int64
}

func (*MethodMessagesGetFeaturedStickers_64780B14) TLID() uint32 { return 0x64780b14 }
func (*MethodMessagesGetFeaturedStickers_64780B14) TLName() string {
	return "messages.getFeaturedStickers"
}
func NewMethodMessagesGetFeaturedStickers_64780B14() *MethodMessagesGetFeaturedStickers_64780B14 {
	return &MethodMessagesGetFeaturedStickers_64780B14{}
}

type MethodMessagesGetForumTopics_3BA47BFF struct {
	FFlags1       uint32
	FPeer2        core.Value
	FQ3           *core.String
	FOffsetDate4  int32
	FOffsetId5    int32
	FOffsetTopic6 int32
	FLimit7       int32
}

func (*MethodMessagesGetForumTopics_3BA47BFF) TLID() uint32   { return 0x3ba47bff }
func (*MethodMessagesGetForumTopics_3BA47BFF) TLName() string { return "messages.getForumTopics" }
func NewMethodMessagesGetForumTopics_3BA47BFF() *MethodMessagesGetForumTopics_3BA47BFF {
	return &MethodMessagesGetForumTopics_3BA47BFF{}
}

type MethodMessagesGetForumTopicsByID_AF0A4A08 struct {
	FPeer1   core.Value
	FTopics2 []int32
}

func (*MethodMessagesGetForumTopicsByID_AF0A4A08) TLID() uint32 { return 0xaf0a4a08 }
func (*MethodMessagesGetForumTopicsByID_AF0A4A08) TLName() string {
	return "messages.getForumTopicsByID"
}
func NewMethodMessagesGetForumTopicsByID_AF0A4A08() *MethodMessagesGetForumTopicsByID_AF0A4A08 {
	return &MethodMessagesGetForumTopicsByID_AF0A4A08{}
}

type MethodMessagesGetFullChat_AEB00B34 struct {
	FChatId1 int64
}

func (*MethodMessagesGetFullChat_AEB00B34) TLID() uint32   { return 0xaeb00b34 }
func (*MethodMessagesGetFullChat_AEB00B34) TLName() string { return "messages.getFullChat" }
func NewMethodMessagesGetFullChat_AEB00B34() *MethodMessagesGetFullChat_AEB00B34 {
	return &MethodMessagesGetFullChat_AEB00B34{}
}

type MethodMessagesGetFutureChatCreatorAfterLeave_3B7D0EA6 struct {
	FPeer1 core.Value
}

func (*MethodMessagesGetFutureChatCreatorAfterLeave_3B7D0EA6) TLID() uint32 { return 0x3b7d0ea6 }
func (*MethodMessagesGetFutureChatCreatorAfterLeave_3B7D0EA6) TLName() string {
	return "messages.getFutureChatCreatorAfterLeave"
}
func NewMethodMessagesGetFutureChatCreatorAfterLeave_3B7D0EA6() *MethodMessagesGetFutureChatCreatorAfterLeave_3B7D0EA6 {
	return &MethodMessagesGetFutureChatCreatorAfterLeave_3B7D0EA6{}
}

type MethodMessagesGetGameHighScores_E822649D struct {
	FPeer1   core.Value
	FId2     int32
	FUserId3 core.Value
}

func (*MethodMessagesGetGameHighScores_E822649D) TLID() uint32   { return 0xe822649d }
func (*MethodMessagesGetGameHighScores_E822649D) TLName() string { return "messages.getGameHighScores" }
func NewMethodMessagesGetGameHighScores_E822649D() *MethodMessagesGetGameHighScores_E822649D {
	return &MethodMessagesGetGameHighScores_E822649D{}
}

type MethodMessagesGetInlineBotResults_514E999D struct {
	FFlags1    uint32
	FBot2      core.Value
	FPeer3     core.Value
	FGeoPoint4 core.Value
	FQuery5    core.String
	FOffset6   core.String
}

func (*MethodMessagesGetInlineBotResults_514E999D) TLID() uint32 { return 0x514e999d }
func (*MethodMessagesGetInlineBotResults_514E999D) TLName() string {
	return "messages.getInlineBotResults"
}
func NewMethodMessagesGetInlineBotResults_514E999D() *MethodMessagesGetInlineBotResults_514E999D {
	return &MethodMessagesGetInlineBotResults_514E999D{}
}

type MethodMessagesGetInlineGameHighScores_0F635E1B struct {
	FId1     core.Value
	FUserId2 core.Value
}

func (*MethodMessagesGetInlineGameHighScores_0F635E1B) TLID() uint32 { return 0x0f635e1b }
func (*MethodMessagesGetInlineGameHighScores_0F635E1B) TLName() string {
	return "messages.getInlineGameHighScores"
}
func NewMethodMessagesGetInlineGameHighScores_0F635E1B() *MethodMessagesGetInlineGameHighScores_0F635E1B {
	return &MethodMessagesGetInlineGameHighScores_0F635E1B{}
}

type MethodMessagesGetMaskStickers_640F82B8 struct {
	FHash1 int64
}

func (*MethodMessagesGetMaskStickers_640F82B8) TLID() uint32   { return 0x640f82b8 }
func (*MethodMessagesGetMaskStickers_640F82B8) TLName() string { return "messages.getMaskStickers" }
func NewMethodMessagesGetMaskStickers_640F82B8() *MethodMessagesGetMaskStickers_640F82B8 {
	return &MethodMessagesGetMaskStickers_640F82B8{}
}

type MethodMessagesGetMessageEditData_FDA68D36 struct {
	FPeer1 core.Value
	FId2   int32
}

func (*MethodMessagesGetMessageEditData_FDA68D36) TLID() uint32 { return 0xfda68d36 }
func (*MethodMessagesGetMessageEditData_FDA68D36) TLName() string {
	return "messages.getMessageEditData"
}
func NewMethodMessagesGetMessageEditData_FDA68D36() *MethodMessagesGetMessageEditData_FDA68D36 {
	return &MethodMessagesGetMessageEditData_FDA68D36{}
}

type MethodMessagesGetMessageReactionsList_461B3F48 struct {
	FFlags1    uint32
	FPeer2     core.Value
	FId3       int32
	FReaction4 core.Value
	FOffset5   *core.String
	FLimit6    int32
}

func (*MethodMessagesGetMessageReactionsList_461B3F48) TLID() uint32 { return 0x461b3f48 }
func (*MethodMessagesGetMessageReactionsList_461B3F48) TLName() string {
	return "messages.getMessageReactionsList"
}
func NewMethodMessagesGetMessageReactionsList_461B3F48() *MethodMessagesGetMessageReactionsList_461B3F48 {
	return &MethodMessagesGetMessageReactionsList_461B3F48{}
}

type MethodMessagesGetMessageReadParticipants_31C1C44F struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*MethodMessagesGetMessageReadParticipants_31C1C44F) TLID() uint32 { return 0x31c1c44f }
func (*MethodMessagesGetMessageReadParticipants_31C1C44F) TLName() string {
	return "messages.getMessageReadParticipants"
}
func NewMethodMessagesGetMessageReadParticipants_31C1C44F() *MethodMessagesGetMessageReadParticipants_31C1C44F {
	return &MethodMessagesGetMessageReadParticipants_31C1C44F{}
}

type MethodMessagesGetMessages_63C66506 struct {
	FId1 []core.Value
}

func (*MethodMessagesGetMessages_63C66506) TLID() uint32   { return 0x63c66506 }
func (*MethodMessagesGetMessages_63C66506) TLName() string { return "messages.getMessages" }
func NewMethodMessagesGetMessages_63C66506() *MethodMessagesGetMessages_63C66506 {
	return &MethodMessagesGetMessages_63C66506{}
}

type MethodMessagesGetMessagesReactions_8BBA90E6 struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodMessagesGetMessagesReactions_8BBA90E6) TLID() uint32 { return 0x8bba90e6 }
func (*MethodMessagesGetMessagesReactions_8BBA90E6) TLName() string {
	return "messages.getMessagesReactions"
}
func NewMethodMessagesGetMessagesReactions_8BBA90E6() *MethodMessagesGetMessagesReactions_8BBA90E6 {
	return &MethodMessagesGetMessagesReactions_8BBA90E6{}
}

type MethodMessagesGetMessagesViews_5784D3E1 struct {
	FPeer1      core.Value
	FId2        []int32
	FIncrement3 core.Value
}

func (*MethodMessagesGetMessagesViews_5784D3E1) TLID() uint32   { return 0x5784d3e1 }
func (*MethodMessagesGetMessagesViews_5784D3E1) TLName() string { return "messages.getMessagesViews" }
func NewMethodMessagesGetMessagesViews_5784D3E1() *MethodMessagesGetMessagesViews_5784D3E1 {
	return &MethodMessagesGetMessagesViews_5784D3E1{}
}

type MethodMessagesGetMyStickers_D0B5E1FC struct {
	FOffsetId1 int64
	FLimit2    int32
}

func (*MethodMessagesGetMyStickers_D0B5E1FC) TLID() uint32   { return 0xd0b5e1fc }
func (*MethodMessagesGetMyStickers_D0B5E1FC) TLName() string { return "messages.getMyStickers" }
func NewMethodMessagesGetMyStickers_D0B5E1FC() *MethodMessagesGetMyStickers_D0B5E1FC {
	return &MethodMessagesGetMyStickers_D0B5E1FC{}
}

type MethodMessagesGetOldFeaturedStickers_7ED094A1 struct {
	FOffset1 int32
	FLimit2  int32
	FHash3   int64
}

func (*MethodMessagesGetOldFeaturedStickers_7ED094A1) TLID() uint32 { return 0x7ed094a1 }
func (*MethodMessagesGetOldFeaturedStickers_7ED094A1) TLName() string {
	return "messages.getOldFeaturedStickers"
}
func NewMethodMessagesGetOldFeaturedStickers_7ED094A1() *MethodMessagesGetOldFeaturedStickers_7ED094A1 {
	return &MethodMessagesGetOldFeaturedStickers_7ED094A1{}
}

type MethodMessagesGetOnlines_6E2BE050 struct {
	FPeer1 core.Value
}

func (*MethodMessagesGetOnlines_6E2BE050) TLID() uint32   { return 0x6e2be050 }
func (*MethodMessagesGetOnlines_6E2BE050) TLName() string { return "messages.getOnlines" }
func NewMethodMessagesGetOnlines_6E2BE050() *MethodMessagesGetOnlines_6E2BE050 {
	return &MethodMessagesGetOnlines_6E2BE050{}
}

type MethodMessagesGetOutboxReadDate_8C4BFE5D struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*MethodMessagesGetOutboxReadDate_8C4BFE5D) TLID() uint32   { return 0x8c4bfe5d }
func (*MethodMessagesGetOutboxReadDate_8C4BFE5D) TLName() string { return "messages.getOutboxReadDate" }
func NewMethodMessagesGetOutboxReadDate_8C4BFE5D() *MethodMessagesGetOutboxReadDate_8C4BFE5D {
	return &MethodMessagesGetOutboxReadDate_8C4BFE5D{}
}

type MethodMessagesGetPaidReactionPrivacy_472455AA struct {
}

func (*MethodMessagesGetPaidReactionPrivacy_472455AA) TLID() uint32 { return 0x472455aa }
func (*MethodMessagesGetPaidReactionPrivacy_472455AA) TLName() string {
	return "messages.getPaidReactionPrivacy"
}
func NewMethodMessagesGetPaidReactionPrivacy_472455AA() *MethodMessagesGetPaidReactionPrivacy_472455AA {
	return &MethodMessagesGetPaidReactionPrivacy_472455AA{}
}

type MethodMessagesGetPeerDialogs_E470BCFD struct {
	FPeers1 []core.Value
}

func (*MethodMessagesGetPeerDialogs_E470BCFD) TLID() uint32   { return 0xe470bcfd }
func (*MethodMessagesGetPeerDialogs_E470BCFD) TLName() string { return "messages.getPeerDialogs" }
func NewMethodMessagesGetPeerDialogs_E470BCFD() *MethodMessagesGetPeerDialogs_E470BCFD {
	return &MethodMessagesGetPeerDialogs_E470BCFD{}
}

type MethodMessagesGetPeerSettings_EFD9A6A2 struct {
	FPeer1 core.Value
}

func (*MethodMessagesGetPeerSettings_EFD9A6A2) TLID() uint32   { return 0xefd9a6a2 }
func (*MethodMessagesGetPeerSettings_EFD9A6A2) TLName() string { return "messages.getPeerSettings" }
func NewMethodMessagesGetPeerSettings_EFD9A6A2() *MethodMessagesGetPeerSettings_EFD9A6A2 {
	return &MethodMessagesGetPeerSettings_EFD9A6A2{}
}

type MethodMessagesGetPersonalChannelHistory_55FB0996 struct {
	FUserId1 core.Value
	FLimit2  int32
	FMaxId3  int32
	FMinId4  int32
	FHash5   int64
}

func (*MethodMessagesGetPersonalChannelHistory_55FB0996) TLID() uint32 { return 0x55fb0996 }
func (*MethodMessagesGetPersonalChannelHistory_55FB0996) TLName() string {
	return "messages.getPersonalChannelHistory"
}
func NewMethodMessagesGetPersonalChannelHistory_55FB0996() *MethodMessagesGetPersonalChannelHistory_55FB0996 {
	return &MethodMessagesGetPersonalChannelHistory_55FB0996{}
}

type MethodMessagesGetPinnedDialogs_D6B94DF2 struct {
	FFolderId1 int32
}

func (*MethodMessagesGetPinnedDialogs_D6B94DF2) TLID() uint32   { return 0xd6b94df2 }
func (*MethodMessagesGetPinnedDialogs_D6B94DF2) TLName() string { return "messages.getPinnedDialogs" }
func NewMethodMessagesGetPinnedDialogs_D6B94DF2() *MethodMessagesGetPinnedDialogs_D6B94DF2 {
	return &MethodMessagesGetPinnedDialogs_D6B94DF2{}
}

type MethodMessagesGetPinnedSavedDialogs_D63D94E0 struct {
}

func (*MethodMessagesGetPinnedSavedDialogs_D63D94E0) TLID() uint32 { return 0xd63d94e0 }
func (*MethodMessagesGetPinnedSavedDialogs_D63D94E0) TLName() string {
	return "messages.getPinnedSavedDialogs"
}
func NewMethodMessagesGetPinnedSavedDialogs_D63D94E0() *MethodMessagesGetPinnedSavedDialogs_D63D94E0 {
	return &MethodMessagesGetPinnedSavedDialogs_D63D94E0{}
}

type MethodMessagesGetPollResults_EDA3E33B struct {
	FPeer1     core.Value
	FMsgId2    int32
	FPollHash3 int64
}

func (*MethodMessagesGetPollResults_EDA3E33B) TLID() uint32   { return 0xeda3e33b }
func (*MethodMessagesGetPollResults_EDA3E33B) TLName() string { return "messages.getPollResults" }
func NewMethodMessagesGetPollResults_EDA3E33B() *MethodMessagesGetPollResults_EDA3E33B {
	return &MethodMessagesGetPollResults_EDA3E33B{}
}

type MethodMessagesGetPollVotes_B86E380E struct {
	FFlags1  uint32
	FPeer2   core.Value
	FId3     int32
	FOption4 *core.Bytes
	FOffset5 *core.String
	FLimit6  int32
}

func (*MethodMessagesGetPollVotes_B86E380E) TLID() uint32   { return 0xb86e380e }
func (*MethodMessagesGetPollVotes_B86E380E) TLName() string { return "messages.getPollVotes" }
func NewMethodMessagesGetPollVotes_B86E380E() *MethodMessagesGetPollVotes_B86E380E {
	return &MethodMessagesGetPollVotes_B86E380E{}
}

type MethodMessagesGetPreparedInlineMessage_857EBDB8 struct {
	FBot1 core.Value
	FId2  core.String
}

func (*MethodMessagesGetPreparedInlineMessage_857EBDB8) TLID() uint32 { return 0x857ebdb8 }
func (*MethodMessagesGetPreparedInlineMessage_857EBDB8) TLName() string {
	return "messages.getPreparedInlineMessage"
}
func NewMethodMessagesGetPreparedInlineMessage_857EBDB8() *MethodMessagesGetPreparedInlineMessage_857EBDB8 {
	return &MethodMessagesGetPreparedInlineMessage_857EBDB8{}
}

type MethodMessagesGetQuickReplies_D483F2A8 struct {
	FHash1 int64
}

func (*MethodMessagesGetQuickReplies_D483F2A8) TLID() uint32   { return 0xd483f2a8 }
func (*MethodMessagesGetQuickReplies_D483F2A8) TLName() string { return "messages.getQuickReplies" }
func NewMethodMessagesGetQuickReplies_D483F2A8() *MethodMessagesGetQuickReplies_D483F2A8 {
	return &MethodMessagesGetQuickReplies_D483F2A8{}
}

type MethodMessagesGetQuickReplyMessages_94A495C3 struct {
	FFlags1      uint32
	FShortcutId2 int32
	FId3         *[]int32
	FHash4       int64
}

func (*MethodMessagesGetQuickReplyMessages_94A495C3) TLID() uint32 { return 0x94a495c3 }
func (*MethodMessagesGetQuickReplyMessages_94A495C3) TLName() string {
	return "messages.getQuickReplyMessages"
}
func NewMethodMessagesGetQuickReplyMessages_94A495C3() *MethodMessagesGetQuickReplyMessages_94A495C3 {
	return &MethodMessagesGetQuickReplyMessages_94A495C3{}
}

type MethodMessagesGetRecentLocations_702A40E0 struct {
	FPeer1  core.Value
	FLimit2 int32
	FHash3  int64
}

func (*MethodMessagesGetRecentLocations_702A40E0) TLID() uint32 { return 0x702a40e0 }
func (*MethodMessagesGetRecentLocations_702A40E0) TLName() string {
	return "messages.getRecentLocations"
}
func NewMethodMessagesGetRecentLocations_702A40E0() *MethodMessagesGetRecentLocations_702A40E0 {
	return &MethodMessagesGetRecentLocations_702A40E0{}
}

type MethodMessagesGetRecentReactions_39461DB2 struct {
	FLimit1 int32
	FHash2  int64
}

func (*MethodMessagesGetRecentReactions_39461DB2) TLID() uint32 { return 0x39461db2 }
func (*MethodMessagesGetRecentReactions_39461DB2) TLName() string {
	return "messages.getRecentReactions"
}
func NewMethodMessagesGetRecentReactions_39461DB2() *MethodMessagesGetRecentReactions_39461DB2 {
	return &MethodMessagesGetRecentReactions_39461DB2{}
}

type MethodMessagesGetRecentStickers_9DA9403B struct {
	FFlags1    uint32
	FAttached2 bool
	FHash3     int64
}

func (*MethodMessagesGetRecentStickers_9DA9403B) TLID() uint32   { return 0x9da9403b }
func (*MethodMessagesGetRecentStickers_9DA9403B) TLName() string { return "messages.getRecentStickers" }
func NewMethodMessagesGetRecentStickers_9DA9403B() *MethodMessagesGetRecentStickers_9DA9403B {
	return &MethodMessagesGetRecentStickers_9DA9403B{}
}

type MethodMessagesGetReplies_22DDD30C struct {
	FPeer1       core.Value
	FMsgId2      int32
	FOffsetId3   int32
	FOffsetDate4 int32
	FAddOffset5  int32
	FLimit6      int32
	FMaxId7      int32
	FMinId8      int32
	FHash9       int64
}

func (*MethodMessagesGetReplies_22DDD30C) TLID() uint32   { return 0x22ddd30c }
func (*MethodMessagesGetReplies_22DDD30C) TLName() string { return "messages.getReplies" }
func NewMethodMessagesGetReplies_22DDD30C() *MethodMessagesGetReplies_22DDD30C {
	return &MethodMessagesGetReplies_22DDD30C{}
}

type MethodMessagesGetRichMessage_501569CF struct {
	FPeer1 core.Value
	FId2   int32
}

func (*MethodMessagesGetRichMessage_501569CF) TLID() uint32   { return 0x501569cf }
func (*MethodMessagesGetRichMessage_501569CF) TLName() string { return "messages.getRichMessage" }
func NewMethodMessagesGetRichMessage_501569CF() *MethodMessagesGetRichMessage_501569CF {
	return &MethodMessagesGetRichMessage_501569CF{}
}

type MethodMessagesGetSavedDialogs_1E91FC99 struct {
	FFlags1         uint32
	FExcludePinned2 bool
	FParentPeer3    core.Value
	FOffsetDate4    int32
	FOffsetId5      int32
	FOffsetPeer6    core.Value
	FLimit7         int32
	FHash8          int64
}

func (*MethodMessagesGetSavedDialogs_1E91FC99) TLID() uint32   { return 0x1e91fc99 }
func (*MethodMessagesGetSavedDialogs_1E91FC99) TLName() string { return "messages.getSavedDialogs" }
func NewMethodMessagesGetSavedDialogs_1E91FC99() *MethodMessagesGetSavedDialogs_1E91FC99 {
	return &MethodMessagesGetSavedDialogs_1E91FC99{}
}

type MethodMessagesGetSavedDialogsByID_6F6F9C96 struct {
	FFlags1      uint32
	FParentPeer2 core.Value
	FIds3        []core.Value
}

func (*MethodMessagesGetSavedDialogsByID_6F6F9C96) TLID() uint32 { return 0x6f6f9c96 }
func (*MethodMessagesGetSavedDialogsByID_6F6F9C96) TLName() string {
	return "messages.getSavedDialogsByID"
}
func NewMethodMessagesGetSavedDialogsByID_6F6F9C96() *MethodMessagesGetSavedDialogsByID_6F6F9C96 {
	return &MethodMessagesGetSavedDialogsByID_6F6F9C96{}
}

type MethodMessagesGetSavedGifs_5CF09635 struct {
	FHash1 int64
}

func (*MethodMessagesGetSavedGifs_5CF09635) TLID() uint32   { return 0x5cf09635 }
func (*MethodMessagesGetSavedGifs_5CF09635) TLName() string { return "messages.getSavedGifs" }
func NewMethodMessagesGetSavedGifs_5CF09635() *MethodMessagesGetSavedGifs_5CF09635 {
	return &MethodMessagesGetSavedGifs_5CF09635{}
}

type MethodMessagesGetSavedHistory_998AB009 struct {
	FFlags1      uint32
	FParentPeer2 core.Value
	FPeer3       core.Value
	FOffsetId4   int32
	FOffsetDate5 int32
	FAddOffset6  int32
	FLimit7      int32
	FMaxId8      int32
	FMinId9      int32
	FHash10      int64
}

func (*MethodMessagesGetSavedHistory_998AB009) TLID() uint32   { return 0x998ab009 }
func (*MethodMessagesGetSavedHistory_998AB009) TLName() string { return "messages.getSavedHistory" }
func NewMethodMessagesGetSavedHistory_998AB009() *MethodMessagesGetSavedHistory_998AB009 {
	return &MethodMessagesGetSavedHistory_998AB009{}
}

type MethodMessagesGetSavedReactionTags_3637E05B struct {
	FFlags1 uint32
	FPeer2  core.Value
	FHash3  int64
}

func (*MethodMessagesGetSavedReactionTags_3637E05B) TLID() uint32 { return 0x3637e05b }
func (*MethodMessagesGetSavedReactionTags_3637E05B) TLName() string {
	return "messages.getSavedReactionTags"
}
func NewMethodMessagesGetSavedReactionTags_3637E05B() *MethodMessagesGetSavedReactionTags_3637E05B {
	return &MethodMessagesGetSavedReactionTags_3637E05B{}
}

type MethodMessagesGetScheduledHistory_F516760B struct {
	FPeer1 core.Value
	FHash2 int64
}

func (*MethodMessagesGetScheduledHistory_F516760B) TLID() uint32 { return 0xf516760b }
func (*MethodMessagesGetScheduledHistory_F516760B) TLName() string {
	return "messages.getScheduledHistory"
}
func NewMethodMessagesGetScheduledHistory_F516760B() *MethodMessagesGetScheduledHistory_F516760B {
	return &MethodMessagesGetScheduledHistory_F516760B{}
}

type MethodMessagesGetScheduledMessages_BDBB0464 struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodMessagesGetScheduledMessages_BDBB0464) TLID() uint32 { return 0xbdbb0464 }
func (*MethodMessagesGetScheduledMessages_BDBB0464) TLName() string {
	return "messages.getScheduledMessages"
}
func NewMethodMessagesGetScheduledMessages_BDBB0464() *MethodMessagesGetScheduledMessages_BDBB0464 {
	return &MethodMessagesGetScheduledMessages_BDBB0464{}
}

type MethodMessagesGetSearchCounters_1BBCF300 struct {
	FFlags1       uint32
	FPeer2        core.Value
	FSavedPeerId3 core.Value
	FTopMsgId4    *int32
	FFilters5     []core.Value
}

func (*MethodMessagesGetSearchCounters_1BBCF300) TLID() uint32   { return 0x1bbcf300 }
func (*MethodMessagesGetSearchCounters_1BBCF300) TLName() string { return "messages.getSearchCounters" }
func NewMethodMessagesGetSearchCounters_1BBCF300() *MethodMessagesGetSearchCounters_1BBCF300 {
	return &MethodMessagesGetSearchCounters_1BBCF300{}
}

type MethodMessagesGetSearchResultsCalendar_6AA3F6BD struct {
	FFlags1       uint32
	FPeer2        core.Value
	FSavedPeerId3 core.Value
	FFilter4      core.Value
	FOffsetId5    int32
	FOffsetDate6  int32
}

func (*MethodMessagesGetSearchResultsCalendar_6AA3F6BD) TLID() uint32 { return 0x6aa3f6bd }
func (*MethodMessagesGetSearchResultsCalendar_6AA3F6BD) TLName() string {
	return "messages.getSearchResultsCalendar"
}
func NewMethodMessagesGetSearchResultsCalendar_6AA3F6BD() *MethodMessagesGetSearchResultsCalendar_6AA3F6BD {
	return &MethodMessagesGetSearchResultsCalendar_6AA3F6BD{}
}

type MethodMessagesGetSearchResultsPositions_9C7F2F10 struct {
	FFlags1       uint32
	FPeer2        core.Value
	FSavedPeerId3 core.Value
	FFilter4      core.Value
	FOffsetId5    int32
	FLimit6       int32
}

func (*MethodMessagesGetSearchResultsPositions_9C7F2F10) TLID() uint32 { return 0x9c7f2f10 }
func (*MethodMessagesGetSearchResultsPositions_9C7F2F10) TLName() string {
	return "messages.getSearchResultsPositions"
}
func NewMethodMessagesGetSearchResultsPositions_9C7F2F10() *MethodMessagesGetSearchResultsPositions_9C7F2F10 {
	return &MethodMessagesGetSearchResultsPositions_9C7F2F10{}
}

type MethodMessagesGetShareThemeBackdrops_F4599EF2 struct {
	FHash1 int32
}

func (*MethodMessagesGetShareThemeBackdrops_F4599EF2) TLID() uint32 { return 0xf4599ef2 }
func (*MethodMessagesGetShareThemeBackdrops_F4599EF2) TLName() string {
	return "messages.getShareThemeBackdrops"
}
func NewMethodMessagesGetShareThemeBackdrops_F4599EF2() *MethodMessagesGetShareThemeBackdrops_F4599EF2 {
	return &MethodMessagesGetShareThemeBackdrops_F4599EF2{}
}

type MethodMessagesGetSplitRanges_1CFF7E08 struct {
}

func (*MethodMessagesGetSplitRanges_1CFF7E08) TLID() uint32   { return 0x1cff7e08 }
func (*MethodMessagesGetSplitRanges_1CFF7E08) TLName() string { return "messages.getSplitRanges" }
func NewMethodMessagesGetSplitRanges_1CFF7E08() *MethodMessagesGetSplitRanges_1CFF7E08 {
	return &MethodMessagesGetSplitRanges_1CFF7E08{}
}

type MethodMessagesGetSponsoredMessages_3D6CE850 struct {
	FFlags1 uint32
	FPeer2  core.Value
	FMsgId3 *int32
}

func (*MethodMessagesGetSponsoredMessages_3D6CE850) TLID() uint32 { return 0x3d6ce850 }
func (*MethodMessagesGetSponsoredMessages_3D6CE850) TLName() string {
	return "messages.getSponsoredMessages"
}
func NewMethodMessagesGetSponsoredMessages_3D6CE850() *MethodMessagesGetSponsoredMessages_3D6CE850 {
	return &MethodMessagesGetSponsoredMessages_3D6CE850{}
}

type MethodMessagesGetStickerSet_C8A0EC74 struct {
	FStickerset1 core.Value
	FHash2       int32
}

func (*MethodMessagesGetStickerSet_C8A0EC74) TLID() uint32   { return 0xc8a0ec74 }
func (*MethodMessagesGetStickerSet_C8A0EC74) TLName() string { return "messages.getStickerSet" }
func NewMethodMessagesGetStickerSet_C8A0EC74() *MethodMessagesGetStickerSet_C8A0EC74 {
	return &MethodMessagesGetStickerSet_C8A0EC74{}
}

type MethodMessagesGetStickers_D5A5D3A1 struct {
	FEmoticon1 core.String
	FHash2     int64
}

func (*MethodMessagesGetStickers_D5A5D3A1) TLID() uint32   { return 0xd5a5d3a1 }
func (*MethodMessagesGetStickers_D5A5D3A1) TLName() string { return "messages.getStickers" }
func NewMethodMessagesGetStickers_D5A5D3A1() *MethodMessagesGetStickers_D5A5D3A1 {
	return &MethodMessagesGetStickers_D5A5D3A1{}
}

type MethodMessagesGetSuggestedDialogFilters_A29CD42C struct {
}

func (*MethodMessagesGetSuggestedDialogFilters_A29CD42C) TLID() uint32 { return 0xa29cd42c }
func (*MethodMessagesGetSuggestedDialogFilters_A29CD42C) TLName() string {
	return "messages.getSuggestedDialogFilters"
}
func NewMethodMessagesGetSuggestedDialogFilters_A29CD42C() *MethodMessagesGetSuggestedDialogFilters_A29CD42C {
	return &MethodMessagesGetSuggestedDialogFilters_A29CD42C{}
}

type MethodMessagesGetTopReactions_BB8125BA struct {
	FLimit1 int32
	FHash2  int64
}

func (*MethodMessagesGetTopReactions_BB8125BA) TLID() uint32   { return 0xbb8125ba }
func (*MethodMessagesGetTopReactions_BB8125BA) TLName() string { return "messages.getTopReactions" }
func NewMethodMessagesGetTopReactions_BB8125BA() *MethodMessagesGetTopReactions_BB8125BA {
	return &MethodMessagesGetTopReactions_BB8125BA{}
}

type MethodMessagesGetTranscriptionLangs_BA6CD9AA struct {
	FFlags1 uint32
	FPeer2  core.Value
}

func (*MethodMessagesGetTranscriptionLangs_BA6CD9AA) TLID() uint32 { return 0xba6cd9aa }
func (*MethodMessagesGetTranscriptionLangs_BA6CD9AA) TLName() string {
	return "messages.getTranscriptionLangs"
}
func NewMethodMessagesGetTranscriptionLangs_BA6CD9AA() *MethodMessagesGetTranscriptionLangs_BA6CD9AA {
	return &MethodMessagesGetTranscriptionLangs_BA6CD9AA{}
}

type MethodMessagesGetUnreadMentions_F107E790 struct {
	FFlags1     uint32
	FPeer2      core.Value
	FTopMsgId3  *int32
	FOffsetId4  int32
	FAddOffset5 int32
	FLimit6     int32
	FMaxId7     int32
	FMinId8     int32
}

func (*MethodMessagesGetUnreadMentions_F107E790) TLID() uint32   { return 0xf107e790 }
func (*MethodMessagesGetUnreadMentions_F107E790) TLName() string { return "messages.getUnreadMentions" }
func NewMethodMessagesGetUnreadMentions_F107E790() *MethodMessagesGetUnreadMentions_F107E790 {
	return &MethodMessagesGetUnreadMentions_F107E790{}
}

type MethodMessagesGetUnreadPollVotes_43286CF2 struct {
	FFlags1     uint32
	FPeer2      core.Value
	FTopMsgId3  *int32
	FOffsetId4  int32
	FAddOffset5 int32
	FLimit6     int32
	FMaxId7     int32
	FMinId8     int32
}

func (*MethodMessagesGetUnreadPollVotes_43286CF2) TLID() uint32 { return 0x43286cf2 }
func (*MethodMessagesGetUnreadPollVotes_43286CF2) TLName() string {
	return "messages.getUnreadPollVotes"
}
func NewMethodMessagesGetUnreadPollVotes_43286CF2() *MethodMessagesGetUnreadPollVotes_43286CF2 {
	return &MethodMessagesGetUnreadPollVotes_43286CF2{}
}

type MethodMessagesGetUnreadReactions_BD7F90AC struct {
	FFlags1       uint32
	FPeer2        core.Value
	FTopMsgId3    *int32
	FSavedPeerId4 core.Value
	FOffsetId5    int32
	FAddOffset6   int32
	FLimit7       int32
	FMaxId8       int32
	FMinId9       int32
}

func (*MethodMessagesGetUnreadReactions_BD7F90AC) TLID() uint32 { return 0xbd7f90ac }
func (*MethodMessagesGetUnreadReactions_BD7F90AC) TLName() string {
	return "messages.getUnreadReactions"
}
func NewMethodMessagesGetUnreadReactions_BD7F90AC() *MethodMessagesGetUnreadReactions_BD7F90AC {
	return &MethodMessagesGetUnreadReactions_BD7F90AC{}
}

type MethodMessagesGetWebPage_8D9692A3 struct {
	FUrl1  core.String
	FHash2 int32
}

func (*MethodMessagesGetWebPage_8D9692A3) TLID() uint32   { return 0x8d9692a3 }
func (*MethodMessagesGetWebPage_8D9692A3) TLName() string { return "messages.getWebPage" }
func NewMethodMessagesGetWebPage_8D9692A3() *MethodMessagesGetWebPage_8D9692A3 {
	return &MethodMessagesGetWebPage_8D9692A3{}
}

type MethodMessagesGetWebPagePreview_570D6F6F struct {
	FFlags1    uint32
	FMessage2  core.String
	FEntities3 *[]core.Value
}

func (*MethodMessagesGetWebPagePreview_570D6F6F) TLID() uint32   { return 0x570d6f6f }
func (*MethodMessagesGetWebPagePreview_570D6F6F) TLName() string { return "messages.getWebPagePreview" }
func NewMethodMessagesGetWebPagePreview_570D6F6F() *MethodMessagesGetWebPagePreview_570D6F6F {
	return &MethodMessagesGetWebPagePreview_570D6F6F{}
}

type MethodMessagesGetWidgetPublicData_6FC53181 struct {
	FPeer1  core.Value
	FMsgId2 int32
	FHash3  int64
}

func (*MethodMessagesGetWidgetPublicData_6FC53181) TLID() uint32 { return 0x6fc53181 }
func (*MethodMessagesGetWidgetPublicData_6FC53181) TLName() string {
	return "messages.getWidgetPublicData"
}
func NewMethodMessagesGetWidgetPublicData_6FC53181() *MethodMessagesGetWidgetPublicData_6FC53181 {
	return &MethodMessagesGetWidgetPublicData_6FC53181{}
}

type MethodMessagesHideAllChatJoinRequests_E085F4EA struct {
	FFlags1    uint32
	FApproved2 bool
	FPeer3     core.Value
	FLink4     *core.String
}

func (*MethodMessagesHideAllChatJoinRequests_E085F4EA) TLID() uint32 { return 0xe085f4ea }
func (*MethodMessagesHideAllChatJoinRequests_E085F4EA) TLName() string {
	return "messages.hideAllChatJoinRequests"
}
func NewMethodMessagesHideAllChatJoinRequests_E085F4EA() *MethodMessagesHideAllChatJoinRequests_E085F4EA {
	return &MethodMessagesHideAllChatJoinRequests_E085F4EA{}
}

type MethodMessagesHideChatJoinRequest_7FE7E815 struct {
	FFlags1    uint32
	FApproved2 bool
	FPeer3     core.Value
	FUserId4   core.Value
}

func (*MethodMessagesHideChatJoinRequest_7FE7E815) TLID() uint32 { return 0x7fe7e815 }
func (*MethodMessagesHideChatJoinRequest_7FE7E815) TLName() string {
	return "messages.hideChatJoinRequest"
}
func NewMethodMessagesHideChatJoinRequest_7FE7E815() *MethodMessagesHideChatJoinRequest_7FE7E815 {
	return &MethodMessagesHideChatJoinRequest_7FE7E815{}
}

type MethodMessagesHidePeerSettingsBar_4FACB138 struct {
	FPeer1 core.Value
}

func (*MethodMessagesHidePeerSettingsBar_4FACB138) TLID() uint32 { return 0x4facb138 }
func (*MethodMessagesHidePeerSettingsBar_4FACB138) TLName() string {
	return "messages.hidePeerSettingsBar"
}
func NewMethodMessagesHidePeerSettingsBar_4FACB138() *MethodMessagesHidePeerSettingsBar_4FACB138 {
	return &MethodMessagesHidePeerSettingsBar_4FACB138{}
}

type ConstructorMessagesHighScores_9A3BFD99 struct {
	FScores1 []core.Value
	FUsers2  []core.Value
}

func (*ConstructorMessagesHighScores_9A3BFD99) TLID() uint32               { return 0x9a3bfd99 }
func (*ConstructorMessagesHighScores_9A3BFD99) TLName() string             { return "messages.highScores" }
func (*ConstructorMessagesHighScores_9A3BFD99) isBoxedMessagesHighScores() {}
func NewConstructorMessagesHighScores_9A3BFD99() *ConstructorMessagesHighScores_9A3BFD99 {
	return &ConstructorMessagesHighScores_9A3BFD99{}
}

type ConstructorMessagesHistoryImport_1662AF0B struct {
	FId1 int64
}

func (*ConstructorMessagesHistoryImport_1662AF0B) TLID() uint32                  { return 0x1662af0b }
func (*ConstructorMessagesHistoryImport_1662AF0B) TLName() string                { return "messages.historyImport" }
func (*ConstructorMessagesHistoryImport_1662AF0B) isBoxedMessagesHistoryImport() {}
func NewConstructorMessagesHistoryImport_1662AF0B() *ConstructorMessagesHistoryImport_1662AF0B {
	return &ConstructorMessagesHistoryImport_1662AF0B{}
}

type ConstructorMessagesHistoryImportParsed_5E0FB7B9 struct {
	FFlags1 uint32
	FPm2    bool
	FGroup3 bool
	FTitle4 *core.String
}

func (*ConstructorMessagesHistoryImportParsed_5E0FB7B9) TLID() uint32 { return 0x5e0fb7b9 }
func (*ConstructorMessagesHistoryImportParsed_5E0FB7B9) TLName() string {
	return "messages.historyImportParsed"
}
func (*ConstructorMessagesHistoryImportParsed_5E0FB7B9) isBoxedMessagesHistoryImportParsed() {}
func NewConstructorMessagesHistoryImportParsed_5E0FB7B9() *ConstructorMessagesHistoryImportParsed_5E0FB7B9 {
	return &ConstructorMessagesHistoryImportParsed_5E0FB7B9{}
}

type MethodMessagesImportChatInvite_DE91436E struct {
	FHash1 core.String
}

func (*MethodMessagesImportChatInvite_DE91436E) TLID() uint32   { return 0xde91436e }
func (*MethodMessagesImportChatInvite_DE91436E) TLName() string { return "messages.importChatInvite" }
func NewMethodMessagesImportChatInvite_DE91436E() *MethodMessagesImportChatInvite_DE91436E {
	return &MethodMessagesImportChatInvite_DE91436E{}
}

type ConstructorMessagesInactiveChats_A927FEC5 struct {
	FDates1 []int32
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorMessagesInactiveChats_A927FEC5) TLID() uint32                  { return 0xa927fec5 }
func (*ConstructorMessagesInactiveChats_A927FEC5) TLName() string                { return "messages.inactiveChats" }
func (*ConstructorMessagesInactiveChats_A927FEC5) isBoxedMessagesInactiveChats() {}
func NewConstructorMessagesInactiveChats_A927FEC5() *ConstructorMessagesInactiveChats_A927FEC5 {
	return &ConstructorMessagesInactiveChats_A927FEC5{}
}

type MethodMessagesInitHistoryImport_34090C3B struct {
	FPeer1       core.Value
	FFile2       core.Value
	FMediaCount3 int32
}

func (*MethodMessagesInitHistoryImport_34090C3B) TLID() uint32   { return 0x34090c3b }
func (*MethodMessagesInitHistoryImport_34090C3B) TLName() string { return "messages.initHistoryImport" }
func NewMethodMessagesInitHistoryImport_34090C3B() *MethodMessagesInitHistoryImport_34090C3B {
	return &MethodMessagesInitHistoryImport_34090C3B{}
}

type MethodMessagesInstallStickerSet_C78FE460 struct {
	FStickerset1 core.Value
	FArchived2   core.Value
}

func (*MethodMessagesInstallStickerSet_C78FE460) TLID() uint32   { return 0xc78fe460 }
func (*MethodMessagesInstallStickerSet_C78FE460) TLName() string { return "messages.installStickerSet" }
func NewMethodMessagesInstallStickerSet_C78FE460() *MethodMessagesInstallStickerSet_C78FE460 {
	return &MethodMessagesInstallStickerSet_C78FE460{}
}

type ConstructorMessagesInvitedUsers_7F5DEFA6 struct {
	FUpdates1         core.Value
	FMissingInvitees2 []core.Value
}

func (*ConstructorMessagesInvitedUsers_7F5DEFA6) TLID() uint32                 { return 0x7f5defa6 }
func (*ConstructorMessagesInvitedUsers_7F5DEFA6) TLName() string               { return "messages.invitedUsers" }
func (*ConstructorMessagesInvitedUsers_7F5DEFA6) isBoxedMessagesInvitedUsers() {}
func NewConstructorMessagesInvitedUsers_7F5DEFA6() *ConstructorMessagesInvitedUsers_7F5DEFA6 {
	return &ConstructorMessagesInvitedUsers_7F5DEFA6{}
}

type MethodMessagesMarkDialogUnread_8C5006F8 struct {
	FFlags1      uint32
	FUnread2     bool
	FParentPeer3 core.Value
	FPeer4       core.Value
}

func (*MethodMessagesMarkDialogUnread_8C5006F8) TLID() uint32   { return 0x8c5006f8 }
func (*MethodMessagesMarkDialogUnread_8C5006F8) TLName() string { return "messages.markDialogUnread" }
func NewMethodMessagesMarkDialogUnread_8C5006F8() *MethodMessagesMarkDialogUnread_8C5006F8 {
	return &MethodMessagesMarkDialogUnread_8C5006F8{}
}

type ConstructorMessagesMessageEditData_26B5DDE6 struct {
	FFlags1   uint32
	FCaption2 bool
}

func (*ConstructorMessagesMessageEditData_26B5DDE6) TLID() uint32 { return 0x26b5dde6 }
func (*ConstructorMessagesMessageEditData_26B5DDE6) TLName() string {
	return "messages.messageEditData"
}
func (*ConstructorMessagesMessageEditData_26B5DDE6) isBoxedMessagesMessageEditData() {}
func NewConstructorMessagesMessageEditData_26B5DDE6() *ConstructorMessagesMessageEditData_26B5DDE6 {
	return &ConstructorMessagesMessageEditData_26B5DDE6{}
}

type ConstructorMessagesMessageReactionsList_31BD492D struct {
	FFlags1      uint32
	FCount2      int32
	FReactions3  []core.Value
	FChats4      []core.Value
	FUsers5      []core.Value
	FNextOffset6 *core.String
}

func (*ConstructorMessagesMessageReactionsList_31BD492D) TLID() uint32 { return 0x31bd492d }
func (*ConstructorMessagesMessageReactionsList_31BD492D) TLName() string {
	return "messages.messageReactionsList"
}
func (*ConstructorMessagesMessageReactionsList_31BD492D) isBoxedMessagesMessageReactionsList() {}
func NewConstructorMessagesMessageReactionsList_31BD492D() *ConstructorMessagesMessageReactionsList_31BD492D {
	return &ConstructorMessagesMessageReactionsList_31BD492D{}
}

type ConstructorMessagesMessageViews_B6C4F543 struct {
	FViews1 []core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorMessagesMessageViews_B6C4F543) TLID() uint32                 { return 0xb6c4f543 }
func (*ConstructorMessagesMessageViews_B6C4F543) TLName() string               { return "messages.messageViews" }
func (*ConstructorMessagesMessageViews_B6C4F543) isBoxedMessagesMessageViews() {}
func NewConstructorMessagesMessageViews_B6C4F543() *ConstructorMessagesMessageViews_B6C4F543 {
	return &ConstructorMessagesMessageViews_B6C4F543{}
}

type ConstructorMessagesMessagesNotModified_74535F21 struct {
	FCount1 int32
}

func (*ConstructorMessagesMessagesNotModified_74535F21) TLID() uint32 { return 0x74535f21 }
func (*ConstructorMessagesMessagesNotModified_74535F21) TLName() string {
	return "messages.messagesNotModified"
}
func (*ConstructorMessagesMessagesNotModified_74535F21) isBoxedMessagesMessages() {}
func NewConstructorMessagesMessagesNotModified_74535F21() *ConstructorMessagesMessagesNotModified_74535F21 {
	return &ConstructorMessagesMessagesNotModified_74535F21{}
}

type MethodMessagesMigrateChat_A2875319 struct {
	FChatId1 int64
}

func (*MethodMessagesMigrateChat_A2875319) TLID() uint32   { return 0xa2875319 }
func (*MethodMessagesMigrateChat_A2875319) TLName() string { return "messages.migrateChat" }
func NewMethodMessagesMigrateChat_A2875319() *MethodMessagesMigrateChat_A2875319 {
	return &MethodMessagesMigrateChat_A2875319{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "messages.acceptEncryption", Constructor: 0x3dbc0415, Result: "EncryptedChat", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputEncryptedChat", Flag: -1, Index: 0}, {Name: "g_b", Type: "bytes", Flag: -1, Index: 1}, {Name: "key_fingerprint", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesAcceptEncryption_3DBC0415{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.acceptUrlAuth", Constructor: 0x18dd4e92, Result: "UrlAuthResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "write_allowed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "share_phone_number", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "peer", Type: "flags.1?InputPeer", Flag: 1, Index: 3}, {Name: "msg_id", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "button_id", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "url", Type: "flags.2?string", Flag: 2, Index: 6}, {Name: "match_code", Type: "flags.4?string", Flag: 4, Index: 7}, {Name: "tonconnect_session", Type: "flags.5?InputTonConnectOauthSession", Flag: 5, Index: 8}}}, func() core.Value { return &MethodMessagesAcceptUrlAuth_18DD4E92{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.addChatUser", Constructor: 0xcbc6d107, Result: "messages.InvitedUsers", Function: true, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 1}, {Name: "fwd_limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesAddChatUser_CBC6D107{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.addPollAnswer", Constructor: 0x19bc4b6d, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "answer", Type: "PollAnswer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesAddPollAnswer_19BC4B6D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.affectedFoundMessages", Constructor: 0xef8d3e6c, Result: "messages.AffectedFoundMessages", Function: false, Fields: []core.Field{{Name: "pts", Type: "int", Flag: -1, Index: 0}, {Name: "pts_count", Type: "int", Flag: -1, Index: 1}, {Name: "offset", Type: "int", Flag: -1, Index: 2}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesAffectedFoundMessages_EF8D3E6C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.affectedHistory", Constructor: 0xb45c69d1, Result: "messages.AffectedHistory", Function: false, Fields: []core.Field{{Name: "pts", Type: "int", Flag: -1, Index: 0}, {Name: "pts_count", Type: "int", Flag: -1, Index: 1}, {Name: "offset", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesAffectedHistory_B45C69D1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.affectedMessages", Constructor: 0x84d19185, Result: "messages.AffectedMessages", Function: false, Fields: []core.Field{{Name: "pts", Type: "int", Flag: -1, Index: 0}, {Name: "pts_count", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesAffectedMessages_84D19185{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.allStickers", Constructor: 0xcdbbcebb, Result: "messages.AllStickers", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "sets", Type: "Vector<StickerSet>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesAllStickers_CDBBCEBB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.allStickersNotModified", Constructor: 0xe86602c3, Result: "messages.AllStickers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesAllStickersNotModified_E86602C3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.appendTodoList", Constructor: 0x21a61057, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "list", Type: "Vector<TodoItem>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesAppendTodoList_21A61057{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.archivedStickers", Constructor: 0x4fcba9c8, Result: "messages.ArchivedStickers", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "sets", Type: "Vector<StickerSetCovered>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesArchivedStickers_4FCBA9C8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.availableEffects", Constructor: 0xbddb616e, Result: "messages.AvailableEffects", Function: false, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}, {Name: "effects", Type: "Vector<AvailableEffect>", Flag: -1, Index: 1}, {Name: "documents", Type: "Vector<Document>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesAvailableEffects_BDDB616E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.availableEffectsNotModified", Constructor: 0xd1ed9a5b, Result: "messages.AvailableEffects", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesAvailableEffectsNotModified_D1ED9A5B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.availableReactions", Constructor: 0x768e3aad, Result: "messages.AvailableReactions", Function: false, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}, {Name: "reactions", Type: "Vector<AvailableReaction>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesAvailableReactions_768E3AAD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.availableReactionsNotModified", Constructor: 0x9f071957, Result: "messages.AvailableReactions", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesAvailableReactionsNotModified_9F071957{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.botApp", Constructor: 0xeb50adf5, Result: "messages.BotApp", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "inactive", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "request_write_access", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "has_settings", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "app", Type: "BotApp", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorMessagesBotApp_EB50ADF5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.botCallbackAnswer", Constructor: 0x36585ea4, Result: "messages.BotCallbackAnswer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "alert", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "has_url", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "native_ui", Type: "flags.4?true", Flag: 4, Index: 3}, {Name: "message", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "url", Type: "flags.2?string", Flag: 2, Index: 5}, {Name: "cache_time", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorMessagesBotCallbackAnswer_36585EA4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.botPreparedInlineMessage", Constructor: 0x8ecf0511, Result: "messages.BotPreparedInlineMessage", Function: false, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}, {Name: "expire_date", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesBotPreparedInlineMessage_8ECF0511{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.botResults", Constructor: 0xe021f2f6, Result: "messages.BotResults", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "gallery", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "query_id", Type: "long", Flag: -1, Index: 2}, {Name: "next_offset", Type: "flags.1?string", Flag: 1, Index: 3}, {Name: "switch_pm", Type: "flags.2?InlineBotSwitchPM", Flag: 2, Index: 4}, {Name: "switch_webview", Type: "flags.3?InlineBotWebView", Flag: 3, Index: 5}, {Name: "results", Type: "Vector<BotInlineResult>", Flag: -1, Index: 6}, {Name: "cache_time", Type: "int", Flag: -1, Index: 7}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorMessagesBotResults_E021F2F6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.botWidgetQueryAnswer", Constructor: 0x95b73023, Result: "messages.BotWidgetQueryAnswer", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "result", Type: "flags.0?string", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorMessagesBotWidgetQueryAnswer_95B73023{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.chatAdminsWithInvites", Constructor: 0xb69b72d7, Result: "messages.ChatAdminsWithInvites", Function: false, Fields: []core.Field{{Name: "admins", Type: "Vector<ChatAdminWithInvites>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesChatAdminsWithInvites_B69B72D7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.chatFull", Constructor: 0xe5d7d19c, Result: "messages.ChatFull", Function: false, Fields: []core.Field{{Name: "full_chat", Type: "ChatFull", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesChatFull_E5D7D19C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.chatInviteImporters", Constructor: 0x81b6b00a, Result: "messages.ChatInviteImporters", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "importers", Type: "Vector<ChatInviteImporter>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesChatInviteImporters_81B6B00A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.chatInviteJoinResultOk", Constructor: 0x445663a7, Result: "messages.ChatInviteJoinResult", Function: false, Fields: []core.Field{{Name: "updates", Type: "Updates", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesChatInviteJoinResultOk_445663A7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.chatInviteJoinResultWebView", Constructor: 0x61ca29d3, Result: "messages.ChatInviteJoinResult", Function: false, Fields: []core.Field{{Name: "bot_id", Type: "long", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesChatInviteJoinResultWebView_61CA29D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.chats", Constructor: 0x64ff9fd5, Result: "messages.Chats", Function: false, Fields: []core.Field{{Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesChats_64FF9FD5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.chatsSlice", Constructor: 0x9cd81144, Result: "messages.Chats", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesChatsSlice_9CD81144{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.checkChatInvite", Constructor: 0x3eadb1bb, Result: "ChatInvite", Function: true, Fields: []core.Field{{Name: "hash", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesCheckChatInvite_3EADB1BB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.checkHistoryImport", Constructor: 0x43fe19f3, Result: "messages.HistoryImportParsed", Function: true, Fields: []core.Field{{Name: "import_head", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesCheckHistoryImport_43FE19F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.checkHistoryImportPeer", Constructor: 0x5dc60f03, Result: "messages.CheckedHistoryImportPeer", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesCheckHistoryImportPeer_5DC60F03{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.checkQuickReplyShortcut", Constructor: 0xf1d0fbd3, Result: "Bool", Function: true, Fields: []core.Field{{Name: "shortcut", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesCheckQuickReplyShortcut_F1D0FBD3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.checkUrlAuthMatchCode", Constructor: 0xc9a47b0b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "match_code", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesCheckUrlAuthMatchCode_C9A47B0B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.checkedHistoryImportPeer", Constructor: 0xa24de717, Result: "messages.CheckedHistoryImportPeer", Function: false, Fields: []core.Field{{Name: "confirm_text", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesCheckedHistoryImportPeer_A24DE717{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.clearAllDrafts", Constructor: 0x7e58ee9c, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesClearAllDrafts_7E58EE9C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.clearRecentReactions", Constructor: 0x9dfeefb4, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesClearRecentReactions_9DFEEFB4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.clearRecentStickers", Constructor: 0x8999602d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "attached", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &MethodMessagesClearRecentStickers_8999602D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.clickSponsoredMessage", Constructor: 0x8235057e, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "media", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "fullscreen", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "random_id", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesClickSponsoredMessage_8235057E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.composeMessageWithAI", Constructor: 0xdaecc589, Result: "messages.ComposedMessageWithAI", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "proofread", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojify", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "text", Type: "TextWithEntities", Flag: -1, Index: 3}, {Name: "translate_to_lang", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "tone", Type: "flags.2?InputAiComposeTone", Flag: 2, Index: 5}}}, func() core.Value { return &MethodMessagesComposeMessageWithAI_DAECC589{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.composeRichMessageWithAI", Constructor: 0x8d7ae6af, Result: "messages.ComposedRichMessageWithAI", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "proofread", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojify", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "text", Type: "flags.4?InputRichMessage", Flag: 4, Index: 3}, {Name: "translate_to_lang", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "tone", Type: "flags.2?InputAiComposeTone", Flag: 2, Index: 5}}}, func() core.Value { return &MethodMessagesComposeRichMessageWithAI_8D7AE6AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.composedMessageWithAI", Constructor: 0x90d7adfa, Result: "messages.ComposedMessageWithAI", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "result_text", Type: "TextWithEntities", Flag: -1, Index: 1}, {Name: "diff_text", Type: "flags.0?TextWithEntities", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorMessagesComposedMessageWithAI_90D7ADFA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.composedRichMessageWithAI", Constructor: 0x4c4537c8, Result: "messages.ComposedRichMessageWithAI", Function: false, Fields: []core.Field{{Name: "result", Type: "RichMessage", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesComposedRichMessageWithAI_4C4537C8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.createChat", Constructor: 0x92ceddd4, Result: "messages.InvitedUsers", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<InputUser>", Flag: -1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "ttl_period", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &MethodMessagesCreateChat_92CEDDD4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.createForumTopic", Constructor: 0x2f98c3d5, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "title_missing", Type: "flags.4?true", Flag: 4, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "title", Type: "string", Flag: -1, Index: 3}, {Name: "icon_color", Type: "flags.0?int", Flag: 0, Index: 4}, {Name: "icon_emoji_id", Type: "flags.3?long", Flag: 3, Index: 5}, {Name: "random_id", Type: "long", Flag: -1, Index: 6}, {Name: "send_as", Type: "flags.2?InputPeer", Flag: 2, Index: 7}}}, func() core.Value { return &MethodMessagesCreateForumTopic_2F98C3D5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.declineUrlAuth", Constructor: 0x35436bbc, Result: "Bool", Function: true, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesDeclineUrlAuth_35436BBC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteChat", Constructor: 0x5bd0ee50, Result: "Bool", Function: true, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesDeleteChat_5BD0EE50{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteChatUser", Constructor: 0xa2185cab, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoke_history", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "chat_id", Type: "long", Flag: -1, Index: 2}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesDeleteChatUser_A2185CAB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteExportedChatInvite", Constructor: 0xd464a42b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "link", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesDeleteExportedChatInvite_D464A42B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteFactCheck", Constructor: 0xd1da940c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesDeleteFactCheck_D1DA940C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteHistory", Constructor: 0xb08f922a, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "just_clear", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "revoke", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "max_id", Type: "int", Flag: -1, Index: 4}, {Name: "min_date", Type: "flags.2?int", Flag: 2, Index: 5}, {Name: "max_date", Type: "flags.3?int", Flag: 3, Index: 6}}}, func() core.Value { return &MethodMessagesDeleteHistory_B08F922A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteMessages", Constructor: 0xe58e95d2, Result: "messages.AffectedMessages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoke", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesDeleteMessages_E58E95D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteParticipantReaction", Constructor: 0xe3b7f82c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesDeleteParticipantReaction_E3B7F82C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteParticipantReactions", Constructor: 0xa0b80cf8, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesDeleteParticipantReactions_A0B80CF8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deletePhoneCallHistory", Constructor: 0xf9cbe409, Result: "messages.AffectedFoundMessages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoke", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &MethodMessagesDeletePhoneCallHistory_F9CBE409{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deletePollAnswer", Constructor: 0xac8505a5, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "option", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesDeletePollAnswer_AC8505A5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteQuickReplyMessages", Constructor: 0xe105e910, Result: "Updates", Function: true, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesDeleteQuickReplyMessages_E105E910{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteQuickReplyShortcut", Constructor: 0x3cc04740, Result: "Bool", Function: true, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesDeleteQuickReplyShortcut_3CC04740{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteRevokedExportedChatInvites", Constructor: 0x56987bd5, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "admin_id", Type: "InputUser", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesDeleteRevokedExportedChatInvites_56987BD5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteSavedHistory", Constructor: 0x4dc5085f, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "parent_peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "max_id", Type: "int", Flag: -1, Index: 3}, {Name: "min_date", Type: "flags.2?int", Flag: 2, Index: 4}, {Name: "max_date", Type: "flags.3?int", Flag: 3, Index: 5}}}, func() core.Value { return &MethodMessagesDeleteSavedHistory_4DC5085F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteScheduledMessages", Constructor: 0x59ae2b16, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesDeleteScheduledMessages_59AE2B16{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.deleteTopicHistory", Constructor: 0xd2816f10, Result: "messages.AffectedHistory", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "top_msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesDeleteTopicHistory_D2816F10{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.dhConfig", Constructor: 0x2c221edd, Result: "messages.DhConfig", Function: false, Fields: []core.Field{{Name: "g", Type: "int", Flag: -1, Index: 0}, {Name: "p", Type: "bytes", Flag: -1, Index: 1}, {Name: "version", Type: "int", Flag: -1, Index: 2}, {Name: "random", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesDhConfig_2C221EDD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.dhConfigNotModified", Constructor: 0xc0e24635, Result: "messages.DhConfig", Function: false, Fields: []core.Field{{Name: "random", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesDhConfigNotModified_C0E24635{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.dialogFilters", Constructor: 0x2ad93719, Result: "messages.DialogFilters", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "tags_enabled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "filters", Type: "Vector<DialogFilter>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesDialogFilters_2AD93719{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.dialogs", Constructor: 0x15ba6c40, Result: "messages.Dialogs", Function: false, Fields: []core.Field{{Name: "dialogs", Type: "Vector<Dialog>", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesDialogs_15BA6C40{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.dialogsNotModified", Constructor: 0xf0e3e596, Result: "messages.Dialogs", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesDialogsNotModified_F0E3E596{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.dialogsSlice", Constructor: 0x71e094f3, Result: "messages.Dialogs", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "dialogs", Type: "Vector<Dialog>", Flag: -1, Index: 1}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorMessagesDialogsSlice_71E094F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.discardEncryption", Constructor: 0xf393aea0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "delete_history", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "chat_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesDiscardEncryption_F393AEA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.discussionMessage", Constructor: 0xa6341782, Result: "messages.DiscussionMessage", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 1}, {Name: "max_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "read_inbox_max_id", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "read_outbox_max_id", Type: "flags.2?int", Flag: 2, Index: 4}, {Name: "unread_count", Type: "int", Flag: -1, Index: 5}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 6}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorMessagesDiscussionMessage_A6341782{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editChatAbout", Constructor: 0xdef60797, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "about", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesEditChatAbout_DEF60797{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editChatAdmin", Constructor: 0xa85bd1c2, Result: "Bool", Function: true, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 1}, {Name: "is_admin", Type: "Bool", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesEditChatAdmin_A85BD1C2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editChatCreator", Constructor: 0xf743b857, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 1}, {Name: "password", Type: "InputCheckPasswordSRP", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesEditChatCreator_F743B857{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editChatDefaultBannedRights", Constructor: 0xa5866b41, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "banned_rights", Type: "ChatBannedRights", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesEditChatDefaultBannedRights_A5866B41{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editChatParticipantRank", Constructor: 0xa00f32b0, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "participant", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "rank", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesEditChatParticipantRank_A00F32B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editChatPhoto", Constructor: 0x35ddd674, Result: "Updates", Function: true, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "photo", Type: "InputChatPhoto", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesEditChatPhoto_35DDD674{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editChatTitle", Constructor: 0x73783ffd, Result: "Updates", Function: true, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesEditChatTitle_73783FFD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editExportedChatInvite", Constructor: 0xbdca2f75, Result: "messages.ExportedChatInvite", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoked", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "link", Type: "string", Flag: -1, Index: 3}, {Name: "expire_date", Type: "flags.0?int", Flag: 0, Index: 4}, {Name: "usage_limit", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "request_needed", Type: "flags.3?Bool", Flag: 3, Index: 6}, {Name: "title", Type: "flags.4?string", Flag: 4, Index: 7}}}, func() core.Value { return &MethodMessagesEditExportedChatInvite_BDCA2F75{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editFactCheck", Constructor: 0x0589ee75, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "text", Type: "TextWithEntities", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesEditFactCheck_0589EE75{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editForumTopic", Constructor: 0xcecc1134, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "topic_id", Type: "int", Flag: -1, Index: 2}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "icon_emoji_id", Type: "flags.1?long", Flag: 1, Index: 4}, {Name: "closed", Type: "flags.2?Bool", Flag: 2, Index: 5}, {Name: "hidden", Type: "flags.3?Bool", Flag: 3, Index: 6}}}, func() core.Value { return &MethodMessagesEditForumTopic_CECC1134{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editInlineBotMessage", Constructor: 0xa423bb51, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_webpage", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "invert_media", Type: "flags.16?true", Flag: 16, Index: 2}, {Name: "id", Type: "InputBotInlineMessageID", Flag: -1, Index: 3}, {Name: "message", Type: "flags.11?string", Flag: 11, Index: 4}, {Name: "media", Type: "flags.14?InputMedia", Flag: 14, Index: 5}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 6}, {Name: "entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 7}, {Name: "rich_message", Type: "flags.23?InputRichMessage", Flag: 23, Index: 8}}}, func() core.Value { return &MethodMessagesEditInlineBotMessage_A423BB51{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editInlineBotMessageWidgetData", Constructor: 0x6396ce2b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "InputBotInlineMessageID", Flag: -1, Index: 1}, {Name: "public_data", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "chat_data", Type: "flags.1?string", Flag: 1, Index: 3}}}, func() core.Value { return &MethodMessagesEditInlineBotMessageWidgetData_6396CE2B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editMessage", Constructor: 0xb106e66c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_webpage", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "invert_media", Type: "flags.16?true", Flag: 16, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "id", Type: "int", Flag: -1, Index: 4}, {Name: "message", Type: "flags.11?string", Flag: 11, Index: 5}, {Name: "media", Type: "flags.14?InputMedia", Flag: 14, Index: 6}, {Name: "reply_markup", Type: "flags.2?ReplyMarkup", Flag: 2, Index: 7}, {Name: "entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 8}, {Name: "schedule_date", Type: "flags.15?int", Flag: 15, Index: 9}, {Name: "schedule_repeat_period", Type: "flags.18?int", Flag: 18, Index: 10}, {Name: "quick_reply_shortcut_id", Type: "flags.17?int", Flag: 17, Index: 11}, {Name: "rich_message", Type: "flags.23?InputRichMessage", Flag: 23, Index: 12}}}, func() core.Value { return &MethodMessagesEditMessage_B106E66C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editMessageWidgetData", Constructor: 0xf624bc1e, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "public_data", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "chat_data", Type: "flags.1?string", Flag: 1, Index: 4}}}, func() core.Value { return &MethodMessagesEditMessageWidgetData_F624BC1E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editQuickReplyShortcut", Constructor: 0x5c003cef, Result: "Bool", Function: true, Fields: []core.Field{{Name: "shortcut_id", Type: "int", Flag: -1, Index: 0}, {Name: "shortcut", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesEditQuickReplyShortcut_5C003CEF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.editWidgetData", Constructor: 0xeac343c0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "widget_id", Type: "long", Flag: -1, Index: 1}, {Name: "public_data", Type: "string", Flag: -1, Index: 2}, {Name: "cache_time", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &MethodMessagesEditWidgetData_EAC343C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.emojiGameDiceInfo", Constructor: 0x44e56023, Result: "messages.EmojiGameInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "game_hash", Type: "string", Flag: -1, Index: 1}, {Name: "prev_stake", Type: "long", Flag: -1, Index: 2}, {Name: "current_streak", Type: "int", Flag: -1, Index: 3}, {Name: "params", Type: "Vector<int>", Flag: -1, Index: 4}, {Name: "plays_left", Type: "flags.0?int", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorMessagesEmojiGameDiceInfo_44E56023{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.emojiGameOutcome", Constructor: 0xda2ad647, Result: "messages.EmojiGameOutcome", Function: false, Fields: []core.Field{{Name: "seed", Type: "bytes", Flag: -1, Index: 0}, {Name: "stake_ton_amount", Type: "long", Flag: -1, Index: 1}, {Name: "ton_amount", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesEmojiGameOutcome_DA2AD647{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.emojiGameUnavailable", Constructor: 0x59e65335, Result: "messages.EmojiGameInfo", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesEmojiGameUnavailable_59E65335{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.emojiGroups", Constructor: 0x881fb94b, Result: "messages.EmojiGroups", Function: false, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}, {Name: "groups", Type: "Vector<EmojiGroup>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesEmojiGroups_881FB94B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.emojiGroupsNotModified", Constructor: 0x6fb4ad87, Result: "messages.EmojiGroups", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesEmojiGroupsNotModified_6FB4AD87{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.exportChatInvite", Constructor: 0xa455de90, Result: "ExportedChatInvite", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "legacy_revoke_permanent", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "request_needed", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "expire_date", Type: "flags.0?int", Flag: 0, Index: 4}, {Name: "usage_limit", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "title", Type: "flags.4?string", Flag: 4, Index: 6}, {Name: "subscription_pricing", Type: "flags.5?StarsSubscriptionPricing", Flag: 5, Index: 7}}}, func() core.Value { return &MethodMessagesExportChatInvite_A455DE90{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.exportedChatInvite", Constructor: 0x1871be50, Result: "messages.ExportedChatInvite", Function: false, Fields: []core.Field{{Name: "invite", Type: "ExportedChatInvite", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesExportedChatInvite_1871BE50{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.exportedChatInviteReplaced", Constructor: 0x222600ef, Result: "messages.ExportedChatInvite", Function: false, Fields: []core.Field{{Name: "invite", Type: "ExportedChatInvite", Flag: -1, Index: 0}, {Name: "new_invite", Type: "ExportedChatInvite", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesExportedChatInviteReplaced_222600EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.exportedChatInvites", Constructor: 0xbdc62dcc, Result: "messages.ExportedChatInvites", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "invites", Type: "Vector<ExportedChatInvite>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesExportedChatInvites_BDC62DCC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.faveSticker", Constructor: 0xb9ffc55b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "InputDocument", Flag: -1, Index: 0}, {Name: "unfave", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesFaveSticker_B9FFC55B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.favedStickers", Constructor: 0x2cb51097, Result: "messages.FavedStickers", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "packs", Type: "Vector<StickerPack>", Flag: -1, Index: 1}, {Name: "stickers", Type: "Vector<Document>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesFavedStickers_2CB51097{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.favedStickersNotModified", Constructor: 0x9e8fa6d3, Result: "messages.FavedStickers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesFavedStickersNotModified_9E8FA6D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.featuredStickers", Constructor: 0xbe382906, Result: "messages.FeaturedStickers", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "premium", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}, {Name: "count", Type: "int", Flag: -1, Index: 3}, {Name: "sets", Type: "Vector<StickerSetCovered>", Flag: -1, Index: 4}, {Name: "unread", Type: "Vector<long>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorMessagesFeaturedStickers_BE382906{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.featuredStickersNotModified", Constructor: 0xc6dc0c66, Result: "messages.FeaturedStickers", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesFeaturedStickersNotModified_C6DC0C66{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.forumTopics", Constructor: 0x367617d3, Result: "messages.ForumTopics", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "order_by_create_date", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "count", Type: "int", Flag: -1, Index: 2}, {Name: "topics", Type: "Vector<ForumTopic>", Flag: -1, Index: 3}, {Name: "messages", Type: "Vector<Message>", Flag: -1, Index: 4}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 5}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 6}, {Name: "pts", Type: "int", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorMessagesForumTopics_367617D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.forwardMessages", Constructor: 0x13704a7c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "silent", Type: "flags.5?true", Flag: 5, Index: 1}, {Name: "background", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "with_my_score", Type: "flags.8?true", Flag: 8, Index: 3}, {Name: "drop_author", Type: "flags.11?true", Flag: 11, Index: 4}, {Name: "drop_media_captions", Type: "flags.12?true", Flag: 12, Index: 5}, {Name: "noforwards", Type: "flags.14?true", Flag: 14, Index: 6}, {Name: "allow_paid_floodskip", Type: "flags.19?true", Flag: 19, Index: 7}, {Name: "from_ephemeral", Type: "flags.25?true", Flag: 25, Index: 8}, {Name: "from_peer", Type: "InputPeer", Flag: -1, Index: 9}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 10}, {Name: "random_id", Type: "Vector<long>", Flag: -1, Index: 11}, {Name: "to_peer", Type: "InputPeer", Flag: -1, Index: 12}, {Name: "top_msg_id", Type: "flags.9?int", Flag: 9, Index: 13}, {Name: "reply_to", Type: "flags.22?InputReplyTo", Flag: 22, Index: 14}, {Name: "schedule_date", Type: "flags.10?int", Flag: 10, Index: 15}, {Name: "schedule_repeat_period", Type: "flags.24?int", Flag: 24, Index: 16}, {Name: "send_as", Type: "flags.13?InputPeer", Flag: 13, Index: 17}, {Name: "quick_reply_shortcut", Type: "flags.17?InputQuickReplyShortcut", Flag: 17, Index: 18}, {Name: "effect", Type: "flags.18?long", Flag: 18, Index: 19}, {Name: "video_timestamp", Type: "flags.20?int", Flag: 20, Index: 20}, {Name: "allow_paid_stars", Type: "flags.21?long", Flag: 21, Index: 21}, {Name: "suggested_post", Type: "flags.23?SuggestedPost", Flag: 23, Index: 22}}}, func() core.Value { return &MethodMessagesForwardMessages_13704A7C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.foundStickerSets", Constructor: 0x8af09dd2, Result: "messages.FoundStickerSets", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "sets", Type: "Vector<StickerSetCovered>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesFoundStickerSets_8AF09DD2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.foundStickerSetsNotModified", Constructor: 0x0d54b65d, Result: "messages.FoundStickerSets", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessagesFoundStickerSetsNotModified_0D54B65D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.foundStickers", Constructor: 0x82c9e290, Result: "messages.FoundStickers", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "next_offset", Type: "flags.0?int", Flag: 0, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}, {Name: "stickers", Type: "Vector<Document>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessagesFoundStickers_82C9E290{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.foundStickersNotModified", Constructor: 0x6010c534, Result: "messages.FoundStickers", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "next_offset", Type: "flags.0?int", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorMessagesFoundStickersNotModified_6010C534{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAdminsWithInvites", Constructor: 0x3920e6ef, Result: "messages.ChatAdminsWithInvites", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetAdminsWithInvites_3920E6EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAllDrafts", Constructor: 0x6a3f8d65, Result: "Updates", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetAllDrafts_6A3F8D65{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAllStickers", Constructor: 0xb8a0a1a8, Result: "messages.AllStickers", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetAllStickers_B8A0A1A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getArchivedStickers", Constructor: 0x57f17692, Result: "messages.ArchivedStickers", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "masks", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojis", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "offset_id", Type: "long", Flag: -1, Index: 3}, {Name: "limit", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodMessagesGetArchivedStickers_57F17692{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAttachMenuBot", Constructor: 0x77216192, Result: "AttachMenuBotsBot", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetAttachMenuBot_77216192{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAttachMenuBots", Constructor: 0x16fcc2cb, Result: "AttachMenuBots", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetAttachMenuBots_16FCC2CB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAttachedStickers", Constructor: 0xcc5b67cc, Result: "Vector<StickerSetCovered>", Function: true, Fields: []core.Field{{Name: "media", Type: "InputStickeredMedia", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetAttachedStickers_CC5B67CC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAvailableEffects", Constructor: 0xdea20a39, Result: "messages.AvailableEffects", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetAvailableEffects_DEA20A39{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getAvailableReactions", Constructor: 0x18dea0ac, Result: "messages.AvailableReactions", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetAvailableReactions_18DEA0AC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getBotApp", Constructor: 0x34fdc5c3, Result: "messages.BotApp", Function: true, Fields: []core.Field{{Name: "app", Type: "InputBotApp", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetBotApp_34FDC5C3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getBotCallbackAnswer", Constructor: 0x9342ca07, Result: "messages.BotCallbackAnswer", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "game", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "msg_id", Type: "int", Flag: -1, Index: 3}, {Name: "data", Type: "flags.0?bytes", Flag: 0, Index: 4}, {Name: "password", Type: "flags.2?InputCheckPasswordSRP", Flag: 2, Index: 5}}}, func() core.Value { return &MethodMessagesGetBotCallbackAnswer_9342CA07{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getBotWidgetQueryAnswer", Constructor: 0x5c550579, Result: "messages.BotWidgetQueryAnswer", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "query_type", Type: "WidgetQueryType", Flag: -1, Index: 2}, {Name: "data", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesGetBotWidgetQueryAnswer_5C550579{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getChatInviteImporters", Constructor: 0xdf04dd4e, Result: "messages.ChatInviteImporters", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "requested", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "subscription_expired", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "link", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "q", Type: "flags.2?string", Flag: 2, Index: 5}, {Name: "offset_date", Type: "int", Flag: -1, Index: 6}, {Name: "offset_user", Type: "InputUser", Flag: -1, Index: 7}, {Name: "limit", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &MethodMessagesGetChatInviteImporters_DF04DD4E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getChats", Constructor: 0x49e9528f, Result: "messages.Chats", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetChats_49E9528F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getCommonChats", Constructor: 0xe40ca104, Result: "messages.Chats", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "max_id", Type: "long", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetCommonChats_E40CA104{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getCustomEmojiDocuments", Constructor: 0xd9ab0f54, Result: "Vector<Document>", Function: true, Fields: []core.Field{{Name: "document_id", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetCustomEmojiDocuments_D9AB0F54{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDefaultHistoryTTL", Constructor: 0x658b7188, Result: "DefaultHistoryTTL", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetDefaultHistoryTTL_658B7188{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDefaultTagReactions", Constructor: 0xbdf93428, Result: "messages.Reactions", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetDefaultTagReactions_BDF93428{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDhConfig", Constructor: 0x26cf8950, Result: "messages.DhConfig", Function: true, Fields: []core.Field{{Name: "version", Type: "int", Flag: -1, Index: 0}, {Name: "random_length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetDhConfig_26CF8950{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDialogFilters", Constructor: 0xefd48c89, Result: "messages.DialogFilters", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetDialogFilters_EFD48C89{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDialogUnreadMarks", Constructor: 0x21202222, Result: "Vector<DialogPeer>", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "parent_peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}}}, func() core.Value { return &MethodMessagesGetDialogUnreadMarks_21202222{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDialogs", Constructor: 0xa0f4cb4f, Result: "messages.Dialogs", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "exclude_pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "folder_id", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "offset_date", Type: "int", Flag: -1, Index: 3}, {Name: "offset_id", Type: "int", Flag: -1, Index: 4}, {Name: "offset_peer", Type: "InputPeer", Flag: -1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}, {Name: "hash", Type: "long", Flag: -1, Index: 7}}}, func() core.Value { return &MethodMessagesGetDialogs_A0F4CB4F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDiscussionMessage", Constructor: 0x446972fd, Result: "messages.DiscussionMessage", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetDiscussionMessage_446972FD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getDocumentByHash", Constructor: 0xb1f2061f, Result: "Document", Function: true, Fields: []core.Field{{Name: "sha256", Type: "bytes", Flag: -1, Index: 0}, {Name: "size", Type: "long", Flag: -1, Index: 1}, {Name: "mime_type", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetDocumentByHash_B1F2061F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiGameInfo", Constructor: 0xfb7e8ca7, Result: "messages.EmojiGameInfo", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetEmojiGameInfo_FB7E8CA7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiGroups", Constructor: 0x7488ce5b, Result: "messages.EmojiGroups", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiGroups_7488CE5B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiKeywords", Constructor: 0x35a0e062, Result: "EmojiKeywordsDifference", Function: true, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiKeywords_35A0E062{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiKeywordsDifference", Constructor: 0x1508b6af, Result: "EmojiKeywordsDifference", Function: true, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}, {Name: "from_version", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetEmojiKeywordsDifference_1508B6AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiKeywordsLanguages", Constructor: 0x4e9963b2, Result: "Vector<EmojiLanguage>", Function: true, Fields: []core.Field{{Name: "lang_codes", Type: "Vector<string>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiKeywordsLanguages_4E9963B2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiProfilePhotoGroups", Constructor: 0x21a548f3, Result: "messages.EmojiGroups", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiProfilePhotoGroups_21A548F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiStatusGroups", Constructor: 0x2ecd56cd, Result: "messages.EmojiGroups", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiStatusGroups_2ECD56CD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiStickerGroups", Constructor: 0x1dd840f5, Result: "messages.EmojiGroups", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiStickerGroups_1DD840F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiStickers", Constructor: 0xfbfca18f, Result: "messages.AllStickers", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiStickers_FBFCA18F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getEmojiURL", Constructor: 0xd5b10c26, Result: "EmojiURL", Function: true, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetEmojiURL_D5B10C26{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getExportedChatInvite", Constructor: 0x73746f5c, Result: "messages.ExportedChatInvite", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "link", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetExportedChatInvite_73746F5C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getExportedChatInvites", Constructor: 0xa2b5a3f6, Result: "messages.ExportedChatInvites", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoked", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "admin_id", Type: "InputUser", Flag: -1, Index: 3}, {Name: "offset_date", Type: "flags.2?int", Flag: 2, Index: 4}, {Name: "offset_link", Type: "flags.2?string", Flag: 2, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &MethodMessagesGetExportedChatInvites_A2B5A3F6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getExtendedMedia", Constructor: 0x84f80814, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetExtendedMedia_84F80814{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getFactCheck", Constructor: 0xb9cdc5ee, Result: "Vector<FactCheck>", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetFactCheck_B9CDC5EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getFavedStickers", Constructor: 0x04f1aaa9, Result: "messages.FavedStickers", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetFavedStickers_04F1AAA9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getFeaturedEmojiStickers", Constructor: 0x0ecf6736, Result: "messages.FeaturedStickers", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetFeaturedEmojiStickers_0ECF6736{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getFeaturedStickers", Constructor: 0x64780b14, Result: "messages.FeaturedStickers", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetFeaturedStickers_64780B14{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getForumTopics", Constructor: 0x3ba47bff, Result: "messages.ForumTopics", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "q", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "offset_date", Type: "int", Flag: -1, Index: 3}, {Name: "offset_id", Type: "int", Flag: -1, Index: 4}, {Name: "offset_topic", Type: "int", Flag: -1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &MethodMessagesGetForumTopics_3BA47BFF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getForumTopicsByID", Constructor: 0xaf0a4a08, Result: "messages.ForumTopics", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "topics", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetForumTopicsByID_AF0A4A08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getFullChat", Constructor: 0xaeb00b34, Result: "messages.ChatFull", Function: true, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetFullChat_AEB00B34{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getFutureChatCreatorAfterLeave", Constructor: 0x3b7d0ea6, Result: "User", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetFutureChatCreatorAfterLeave_3B7D0EA6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getGameHighScores", Constructor: 0xe822649d, Result: "messages.HighScores", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetGameHighScores_E822649D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getInlineBotResults", Constructor: 0x514e999d, Result: "messages.BotResults", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "geo_point", Type: "flags.0?InputGeoPoint", Flag: 0, Index: 3}, {Name: "query", Type: "string", Flag: -1, Index: 4}, {Name: "offset", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesGetInlineBotResults_514E999D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getInlineGameHighScores", Constructor: 0x0f635e1b, Result: "messages.HighScores", Function: true, Fields: []core.Field{{Name: "id", Type: "InputBotInlineMessageID", Flag: -1, Index: 0}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetInlineGameHighScores_0F635E1B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMaskStickers", Constructor: 0x640f82b8, Result: "messages.AllStickers", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetMaskStickers_640F82B8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMessageEditData", Constructor: 0xfda68d36, Result: "messages.MessageEditData", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetMessageEditData_FDA68D36{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMessageReactionsList", Constructor: 0x461b3f48, Result: "messages.MessageReactionsList", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "reaction", Type: "flags.0?Reaction", Flag: 0, Index: 3}, {Name: "offset", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesGetMessageReactionsList_461B3F48{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMessageReadParticipants", Constructor: 0x31c1c44f, Result: "Vector<ReadParticipantDate>", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetMessageReadParticipants_31C1C44F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMessages", Constructor: 0x63c66506, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<InputMessage>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetMessages_63C66506{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMessagesReactions", Constructor: 0x8bba90e6, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetMessagesReactions_8BBA90E6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMessagesViews", Constructor: 0x5784d3e1, Result: "messages.MessageViews", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}, {Name: "increment", Type: "Bool", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetMessagesViews_5784D3E1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getMyStickers", Constructor: 0xd0b5e1fc, Result: "messages.MyStickers", Function: true, Fields: []core.Field{{Name: "offset_id", Type: "long", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetMyStickers_D0B5E1FC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getOldFeaturedStickers", Constructor: 0x7ed094a1, Result: "messages.FeaturedStickers", Function: true, Fields: []core.Field{{Name: "offset", Type: "int", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetOldFeaturedStickers_7ED094A1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getOnlines", Constructor: 0x6e2be050, Result: "ChatOnlines", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetOnlines_6E2BE050{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getOutboxReadDate", Constructor: 0x8c4bfe5d, Result: "OutboxReadDate", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetOutboxReadDate_8C4BFE5D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPaidReactionPrivacy", Constructor: 0x472455aa, Result: "Updates", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetPaidReactionPrivacy_472455AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPeerDialogs", Constructor: 0xe470bcfd, Result: "messages.PeerDialogs", Function: true, Fields: []core.Field{{Name: "peers", Type: "Vector<InputDialogPeer>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetPeerDialogs_E470BCFD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPeerSettings", Constructor: 0xefd9a6a2, Result: "messages.PeerSettings", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetPeerSettings_EFD9A6A2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPersonalChannelHistory", Constructor: 0x55fb0996, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}, {Name: "max_id", Type: "int", Flag: -1, Index: 2}, {Name: "min_id", Type: "int", Flag: -1, Index: 3}, {Name: "hash", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &MethodMessagesGetPersonalChannelHistory_55FB0996{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPinnedDialogs", Constructor: 0xd6b94df2, Result: "messages.PeerDialogs", Function: true, Fields: []core.Field{{Name: "folder_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetPinnedDialogs_D6B94DF2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPinnedSavedDialogs", Constructor: 0xd63d94e0, Result: "messages.SavedDialogs", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetPinnedSavedDialogs_D63D94E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPollResults", Constructor: 0xeda3e33b, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "poll_hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetPollResults_EDA3E33B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPollVotes", Constructor: 0xb86e380e, Result: "messages.VotesList", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "option", Type: "flags.0?bytes", Flag: 0, Index: 3}, {Name: "offset", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesGetPollVotes_B86E380E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getPreparedInlineMessage", Constructor: 0x857ebdb8, Result: "messages.PreparedInlineMessage", Function: true, Fields: []core.Field{{Name: "bot", Type: "InputUser", Flag: -1, Index: 0}, {Name: "id", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetPreparedInlineMessage_857EBDB8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getQuickReplies", Constructor: 0xd483f2a8, Result: "messages.QuickReplies", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetQuickReplies_D483F2A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getQuickReplyMessages", Constructor: 0x94a495c3, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "shortcut_id", Type: "int", Flag: -1, Index: 1}, {Name: "id", Type: "flags.0?Vector<int>", Flag: 0, Index: 2}, {Name: "hash", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesGetQuickReplyMessages_94A495C3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getRecentLocations", Constructor: 0x702a40e0, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetRecentLocations_702A40E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getRecentReactions", Constructor: 0x39461db2, Result: "messages.Reactions", Function: true, Fields: []core.Field{{Name: "limit", Type: "int", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetRecentReactions_39461DB2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getRecentStickers", Constructor: 0x9da9403b, Result: "messages.RecentStickers", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "attached", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetRecentStickers_9DA9403B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getReplies", Constructor: 0x22ddd30c, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "offset_id", Type: "int", Flag: -1, Index: 2}, {Name: "offset_date", Type: "int", Flag: -1, Index: 3}, {Name: "add_offset", Type: "int", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}, {Name: "max_id", Type: "int", Flag: -1, Index: 6}, {Name: "min_id", Type: "int", Flag: -1, Index: 7}, {Name: "hash", Type: "long", Flag: -1, Index: 8}}}, func() core.Value { return &MethodMessagesGetReplies_22DDD30C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getRichMessage", Constructor: 0x501569cf, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetRichMessage_501569CF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSavedDialogs", Constructor: 0x1e91fc99, Result: "messages.SavedDialogs", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "exclude_pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "parent_peer", Type: "flags.1?InputPeer", Flag: 1, Index: 2}, {Name: "offset_date", Type: "int", Flag: -1, Index: 3}, {Name: "offset_id", Type: "int", Flag: -1, Index: 4}, {Name: "offset_peer", Type: "InputPeer", Flag: -1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}, {Name: "hash", Type: "long", Flag: -1, Index: 7}}}, func() core.Value { return &MethodMessagesGetSavedDialogs_1E91FC99{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSavedDialogsByID", Constructor: 0x6f6f9c96, Result: "messages.SavedDialogs", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "parent_peer", Type: "flags.1?InputPeer", Flag: 1, Index: 1}, {Name: "ids", Type: "Vector<InputPeer>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetSavedDialogsByID_6F6F9C96{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSavedGifs", Constructor: 0x5cf09635, Result: "messages.SavedGifs", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetSavedGifs_5CF09635{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSavedHistory", Constructor: 0x998ab009, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "parent_peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "offset_id", Type: "int", Flag: -1, Index: 3}, {Name: "offset_date", Type: "int", Flag: -1, Index: 4}, {Name: "add_offset", Type: "int", Flag: -1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}, {Name: "max_id", Type: "int", Flag: -1, Index: 7}, {Name: "min_id", Type: "int", Flag: -1, Index: 8}, {Name: "hash", Type: "long", Flag: -1, Index: 9}}}, func() core.Value { return &MethodMessagesGetSavedHistory_998AB009{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSavedReactionTags", Constructor: 0x3637e05b, Result: "messages.SavedReactionTags", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetSavedReactionTags_3637E05B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getScheduledHistory", Constructor: 0xf516760b, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetScheduledHistory_F516760B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getScheduledMessages", Constructor: 0xbdbb0464, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetScheduledMessages_BDBB0464{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSearchCounters", Constructor: 0x1bbcf300, Result: "Vector<messages.SearchCounter>", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "saved_peer_id", Type: "flags.2?InputPeer", Flag: 2, Index: 2}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "filters", Type: "Vector<MessagesFilter>", Flag: -1, Index: 4}}}, func() core.Value { return &MethodMessagesGetSearchCounters_1BBCF300{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSearchResultsCalendar", Constructor: 0x6aa3f6bd, Result: "messages.SearchResultsCalendar", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "saved_peer_id", Type: "flags.2?InputPeer", Flag: 2, Index: 2}, {Name: "filter", Type: "MessagesFilter", Flag: -1, Index: 3}, {Name: "offset_id", Type: "int", Flag: -1, Index: 4}, {Name: "offset_date", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesGetSearchResultsCalendar_6AA3F6BD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSearchResultsPositions", Constructor: 0x9c7f2f10, Result: "messages.SearchResultsPositions", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "saved_peer_id", Type: "flags.2?InputPeer", Flag: 2, Index: 2}, {Name: "filter", Type: "MessagesFilter", Flag: -1, Index: 3}, {Name: "offset_id", Type: "int", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodMessagesGetSearchResultsPositions_9C7F2F10{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getShareThemeBackdrops", Constructor: 0xf4599ef2, Result: "ShareThemeBackdrops", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesGetShareThemeBackdrops_F4599EF2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSplitRanges", Constructor: 0x1cff7e08, Result: "Vector<MessageRange>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetSplitRanges_1CFF7E08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSponsoredMessages", Constructor: 0x3d6ce850, Result: "messages.SponsoredMessages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "msg_id", Type: "flags.0?int", Flag: 0, Index: 2}}}, func() core.Value { return &MethodMessagesGetSponsoredMessages_3D6CE850{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getStickerSet", Constructor: 0xc8a0ec74, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "hash", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetStickerSet_C8A0EC74{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getStickers", Constructor: 0xd5a5d3a1, Result: "messages.Stickers", Function: true, Fields: []core.Field{{Name: "emoticon", Type: "string", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetStickers_D5A5D3A1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getSuggestedDialogFilters", Constructor: 0xa29cd42c, Result: "Vector<DialogFilterSuggested>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodMessagesGetSuggestedDialogFilters_A29CD42C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getTopReactions", Constructor: 0xbb8125ba, Result: "messages.Reactions", Function: true, Fields: []core.Field{{Name: "limit", Type: "int", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetTopReactions_BB8125BA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getTranscriptionLangs", Constructor: 0xba6cd9aa, Result: "Vector<string>", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}}}, func() core.Value { return &MethodMessagesGetTranscriptionLangs_BA6CD9AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getUnreadMentions", Constructor: 0xf107e790, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "offset_id", Type: "int", Flag: -1, Index: 3}, {Name: "add_offset", Type: "int", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}, {Name: "max_id", Type: "int", Flag: -1, Index: 6}, {Name: "min_id", Type: "int", Flag: -1, Index: 7}}}, func() core.Value { return &MethodMessagesGetUnreadMentions_F107E790{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getUnreadPollVotes", Constructor: 0x43286cf2, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "offset_id", Type: "int", Flag: -1, Index: 3}, {Name: "add_offset", Type: "int", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}, {Name: "max_id", Type: "int", Flag: -1, Index: 6}, {Name: "min_id", Type: "int", Flag: -1, Index: 7}}}, func() core.Value { return &MethodMessagesGetUnreadPollVotes_43286CF2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getUnreadReactions", Constructor: 0xbd7f90ac, Result: "messages.Messages", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "saved_peer_id", Type: "flags.1?InputPeer", Flag: 1, Index: 3}, {Name: "offset_id", Type: "int", Flag: -1, Index: 4}, {Name: "add_offset", Type: "int", Flag: -1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}, {Name: "max_id", Type: "int", Flag: -1, Index: 7}, {Name: "min_id", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &MethodMessagesGetUnreadReactions_BD7F90AC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getWebPage", Constructor: 0x8d9692a3, Result: "messages.WebPage", Function: true, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "hash", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesGetWebPage_8D9692A3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getWebPagePreview", Constructor: 0x570d6f6f, Result: "messages.WebPagePreview", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "message", Type: "string", Flag: -1, Index: 1}, {Name: "entities", Type: "flags.3?Vector<MessageEntity>", Flag: 3, Index: 2}}}, func() core.Value { return &MethodMessagesGetWebPagePreview_570D6F6F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.getWidgetPublicData", Constructor: 0x6fc53181, Result: "messages.WidgetPublicData", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesGetWidgetPublicData_6FC53181{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.hideAllChatJoinRequests", Constructor: 0xe085f4ea, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "approved", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "link", Type: "flags.1?string", Flag: 1, Index: 3}}}, func() core.Value { return &MethodMessagesHideAllChatJoinRequests_E085F4EA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.hideChatJoinRequest", Constructor: 0x7fe7e815, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "approved", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesHideChatJoinRequest_7FE7E815{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.hidePeerSettingsBar", Constructor: 0x4facb138, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesHidePeerSettingsBar_4FACB138{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.highScores", Constructor: 0x9a3bfd99, Result: "messages.HighScores", Function: false, Fields: []core.Field{{Name: "scores", Type: "Vector<HighScore>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesHighScores_9A3BFD99{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.historyImport", Constructor: 0x1662af0b, Result: "messages.HistoryImport", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesHistoryImport_1662AF0B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.historyImportParsed", Constructor: 0x5e0fb7b9, Result: "messages.HistoryImportParsed", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pm", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "group", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "title", Type: "flags.2?string", Flag: 2, Index: 3}}}, func() core.Value { return &ConstructorMessagesHistoryImportParsed_5E0FB7B9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.importChatInvite", Constructor: 0xde91436e, Result: "messages.ChatInviteJoinResult", Function: true, Fields: []core.Field{{Name: "hash", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesImportChatInvite_DE91436E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.inactiveChats", Constructor: 0xa927fec5, Result: "messages.InactiveChats", Function: false, Fields: []core.Field{{Name: "dates", Type: "Vector<int>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesInactiveChats_A927FEC5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.initHistoryImport", Constructor: 0x34090c3b, Result: "messages.HistoryImport", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "file", Type: "InputFile", Flag: -1, Index: 1}, {Name: "media_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodMessagesInitHistoryImport_34090C3B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.installStickerSet", Constructor: 0xc78fe460, Result: "messages.StickerSetInstallResult", Function: true, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "archived", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodMessagesInstallStickerSet_C78FE460{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.invitedUsers", Constructor: 0x7f5defa6, Result: "messages.InvitedUsers", Function: false, Fields: []core.Field{{Name: "updates", Type: "Updates", Flag: -1, Index: 0}, {Name: "missing_invitees", Type: "Vector<MissingInvitee>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessagesInvitedUsers_7F5DEFA6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.markDialogUnread", Constructor: 0x8c5006f8, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unread", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "parent_peer", Type: "flags.1?InputPeer", Flag: 1, Index: 2}, {Name: "peer", Type: "InputDialogPeer", Flag: -1, Index: 3}}}, func() core.Value { return &MethodMessagesMarkDialogUnread_8C5006F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.messageEditData", Constructor: 0x26b5dde6, Result: "messages.MessageEditData", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "caption", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorMessagesMessageEditData_26B5DDE6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.messageReactionsList", Constructor: 0x31bd492d, Result: "messages.MessageReactionsList", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "reactions", Type: "Vector<MessagePeerReaction>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorMessagesMessageReactionsList_31BD492D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.messageViews", Constructor: 0xb6c4f543, Result: "messages.MessageViews", Function: false, Fields: []core.Field{{Name: "views", Type: "Vector<MessageViews>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessagesMessageViews_B6C4F543{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.messagesNotModified", Constructor: 0x74535f21, Result: "messages.Messages", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessagesMessagesNotModified_74535F21{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messages.migrateChat", Constructor: 0xa2875319, Result: "Updates", Function: true, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodMessagesMigrateChat_A2875319{} }); err != nil {
		return err
	}
	return nil
}
