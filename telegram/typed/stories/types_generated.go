package stories

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedStoriesAlbums interface {
	core.Value
	isBoxedStoriesAlbums()
}
type BoxedStoriesAllStories interface {
	core.Value
	isBoxedStoriesAllStories()
}
type BoxedStoriesCanSendStoryCount interface {
	core.Value
	isBoxedStoriesCanSendStoryCount()
}
type BoxedStoriesFoundStories interface {
	core.Value
	isBoxedStoriesFoundStories()
}
type BoxedStoriesPeerStories interface {
	core.Value
	isBoxedStoriesPeerStories()
}
type BoxedStoriesStories interface {
	core.Value
	isBoxedStoriesStories()
}
type BoxedStoriesStoryReactionsList interface {
	core.Value
	isBoxedStoriesStoryReactionsList()
}
type BoxedStoriesStoryViews interface {
	core.Value
	isBoxedStoriesStoryViews()
}
type BoxedStoriesStoryViewsList interface {
	core.Value
	isBoxedStoriesStoryViewsList()
}

type MethodStoriesActivateStealthMode_57BBD166 struct {
	FFlags1  uint32
	FPast2   bool
	FFuture3 bool
}

func (*MethodStoriesActivateStealthMode_57BBD166) TLID() uint32 { return 0x57bbd166 }
func (*MethodStoriesActivateStealthMode_57BBD166) TLName() string {
	return "stories.activateStealthMode"
}
func NewMethodStoriesActivateStealthMode_57BBD166() *MethodStoriesActivateStealthMode_57BBD166 {
	return &MethodStoriesActivateStealthMode_57BBD166{}
}

type ConstructorStoriesAlbums_C3987A3A struct {
	FHash1   int64
	FAlbums2 []core.Value
}

func (*ConstructorStoriesAlbums_C3987A3A) TLID() uint32          { return 0xc3987a3a }
func (*ConstructorStoriesAlbums_C3987A3A) TLName() string        { return "stories.albums" }
func (*ConstructorStoriesAlbums_C3987A3A) isBoxedStoriesAlbums() {}
func NewConstructorStoriesAlbums_C3987A3A() *ConstructorStoriesAlbums_C3987A3A {
	return &ConstructorStoriesAlbums_C3987A3A{}
}

type ConstructorStoriesAlbumsNotModified_564EDAEB struct {
}

func (*ConstructorStoriesAlbumsNotModified_564EDAEB) TLID() uint32 { return 0x564edaeb }
func (*ConstructorStoriesAlbumsNotModified_564EDAEB) TLName() string {
	return "stories.albumsNotModified"
}
func (*ConstructorStoriesAlbumsNotModified_564EDAEB) isBoxedStoriesAlbums() {}
func NewConstructorStoriesAlbumsNotModified_564EDAEB() *ConstructorStoriesAlbumsNotModified_564EDAEB {
	return &ConstructorStoriesAlbumsNotModified_564EDAEB{}
}

type ConstructorStoriesAllStories_6EFC5E81 struct {
	FFlags1       uint32
	FHasMore2     bool
	FCount3       int32
	FState4       core.String
	FPeerStories5 []core.Value
	FChats6       []core.Value
	FUsers7       []core.Value
	FStealthMode8 core.Value
}

func (*ConstructorStoriesAllStories_6EFC5E81) TLID() uint32              { return 0x6efc5e81 }
func (*ConstructorStoriesAllStories_6EFC5E81) TLName() string            { return "stories.allStories" }
func (*ConstructorStoriesAllStories_6EFC5E81) isBoxedStoriesAllStories() {}
func NewConstructorStoriesAllStories_6EFC5E81() *ConstructorStoriesAllStories_6EFC5E81 {
	return &ConstructorStoriesAllStories_6EFC5E81{}
}

type ConstructorStoriesAllStoriesNotModified_1158FE3E struct {
	FFlags1       uint32
	FState2       core.String
	FStealthMode3 core.Value
}

func (*ConstructorStoriesAllStoriesNotModified_1158FE3E) TLID() uint32 { return 0x1158fe3e }
func (*ConstructorStoriesAllStoriesNotModified_1158FE3E) TLName() string {
	return "stories.allStoriesNotModified"
}
func (*ConstructorStoriesAllStoriesNotModified_1158FE3E) isBoxedStoriesAllStories() {}
func NewConstructorStoriesAllStoriesNotModified_1158FE3E() *ConstructorStoriesAllStoriesNotModified_1158FE3E {
	return &ConstructorStoriesAllStoriesNotModified_1158FE3E{}
}

type MethodStoriesCanSendStory_30EB63F0 struct {
	FPeer1 core.Value
}

func (*MethodStoriesCanSendStory_30EB63F0) TLID() uint32   { return 0x30eb63f0 }
func (*MethodStoriesCanSendStory_30EB63F0) TLName() string { return "stories.canSendStory" }
func NewMethodStoriesCanSendStory_30EB63F0() *MethodStoriesCanSendStory_30EB63F0 {
	return &MethodStoriesCanSendStory_30EB63F0{}
}

type ConstructorStoriesCanSendStoryCount_C387C04E struct {
	FCountRemains1 int32
}

func (*ConstructorStoriesCanSendStoryCount_C387C04E) TLID() uint32 { return 0xc387c04e }
func (*ConstructorStoriesCanSendStoryCount_C387C04E) TLName() string {
	return "stories.canSendStoryCount"
}
func (*ConstructorStoriesCanSendStoryCount_C387C04E) isBoxedStoriesCanSendStoryCount() {}
func NewConstructorStoriesCanSendStoryCount_C387C04E() *ConstructorStoriesCanSendStoryCount_C387C04E {
	return &ConstructorStoriesCanSendStoryCount_C387C04E{}
}

type MethodStoriesCreateAlbum_A36396E5 struct {
	FPeer1    core.Value
	FTitle2   core.String
	FStories3 []int32
}

func (*MethodStoriesCreateAlbum_A36396E5) TLID() uint32   { return 0xa36396e5 }
func (*MethodStoriesCreateAlbum_A36396E5) TLName() string { return "stories.createAlbum" }
func NewMethodStoriesCreateAlbum_A36396E5() *MethodStoriesCreateAlbum_A36396E5 {
	return &MethodStoriesCreateAlbum_A36396E5{}
}

type MethodStoriesDeleteAlbum_8D3456D0 struct {
	FPeer1    core.Value
	FAlbumId2 int32
}

func (*MethodStoriesDeleteAlbum_8D3456D0) TLID() uint32   { return 0x8d3456d0 }
func (*MethodStoriesDeleteAlbum_8D3456D0) TLName() string { return "stories.deleteAlbum" }
func NewMethodStoriesDeleteAlbum_8D3456D0() *MethodStoriesDeleteAlbum_8D3456D0 {
	return &MethodStoriesDeleteAlbum_8D3456D0{}
}

type MethodStoriesDeleteStories_AE59DB5F struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodStoriesDeleteStories_AE59DB5F) TLID() uint32   { return 0xae59db5f }
func (*MethodStoriesDeleteStories_AE59DB5F) TLName() string { return "stories.deleteStories" }
func NewMethodStoriesDeleteStories_AE59DB5F() *MethodStoriesDeleteStories_AE59DB5F {
	return &MethodStoriesDeleteStories_AE59DB5F{}
}

type MethodStoriesEditStory_2C63A72B struct {
	FFlags1        uint32
	FPeer2         core.Value
	FId3           int32
	FMedia4        core.Value
	FMediaAreas5   *[]core.Value
	FCaption6      *core.String
	FEntities7     *[]core.Value
	FPrivacyRules8 *[]core.Value
	FMusic9        core.Value
}

func (*MethodStoriesEditStory_2C63A72B) TLID() uint32   { return 0x2c63a72b }
func (*MethodStoriesEditStory_2C63A72B) TLName() string { return "stories.editStory" }
func NewMethodStoriesEditStory_2C63A72B() *MethodStoriesEditStory_2C63A72B {
	return &MethodStoriesEditStory_2C63A72B{}
}

type MethodStoriesExportStoryLink_7B8DEF20 struct {
	FPeer1 core.Value
	FId2   int32
}

func (*MethodStoriesExportStoryLink_7B8DEF20) TLID() uint32   { return 0x7b8def20 }
func (*MethodStoriesExportStoryLink_7B8DEF20) TLName() string { return "stories.exportStoryLink" }
func NewMethodStoriesExportStoryLink_7B8DEF20() *MethodStoriesExportStoryLink_7B8DEF20 {
	return &MethodStoriesExportStoryLink_7B8DEF20{}
}

type ConstructorStoriesFoundStories_E2DE7737 struct {
	FFlags1      uint32
	FCount2      int32
	FStories3    []core.Value
	FNextOffset4 *core.String
	FChats5      []core.Value
	FUsers6      []core.Value
}

func (*ConstructorStoriesFoundStories_E2DE7737) TLID() uint32                { return 0xe2de7737 }
func (*ConstructorStoriesFoundStories_E2DE7737) TLName() string              { return "stories.foundStories" }
func (*ConstructorStoriesFoundStories_E2DE7737) isBoxedStoriesFoundStories() {}
func NewConstructorStoriesFoundStories_E2DE7737() *ConstructorStoriesFoundStories_E2DE7737 {
	return &ConstructorStoriesFoundStories_E2DE7737{}
}

type MethodStoriesGetAlbumStories_AC806D61 struct {
	FPeer1    core.Value
	FAlbumId2 int32
	FOffset3  int32
	FLimit4   int32
}

func (*MethodStoriesGetAlbumStories_AC806D61) TLID() uint32   { return 0xac806d61 }
func (*MethodStoriesGetAlbumStories_AC806D61) TLName() string { return "stories.getAlbumStories" }
func NewMethodStoriesGetAlbumStories_AC806D61() *MethodStoriesGetAlbumStories_AC806D61 {
	return &MethodStoriesGetAlbumStories_AC806D61{}
}

type MethodStoriesGetAlbums_25B3EAC7 struct {
	FPeer1 core.Value
	FHash2 int64
}

func (*MethodStoriesGetAlbums_25B3EAC7) TLID() uint32   { return 0x25b3eac7 }
func (*MethodStoriesGetAlbums_25B3EAC7) TLName() string { return "stories.getAlbums" }
func NewMethodStoriesGetAlbums_25B3EAC7() *MethodStoriesGetAlbums_25B3EAC7 {
	return &MethodStoriesGetAlbums_25B3EAC7{}
}

type MethodStoriesGetAllReadPeerStories_9B5AE7F9 struct {
}

func (*MethodStoriesGetAllReadPeerStories_9B5AE7F9) TLID() uint32 { return 0x9b5ae7f9 }
func (*MethodStoriesGetAllReadPeerStories_9B5AE7F9) TLName() string {
	return "stories.getAllReadPeerStories"
}
func NewMethodStoriesGetAllReadPeerStories_9B5AE7F9() *MethodStoriesGetAllReadPeerStories_9B5AE7F9 {
	return &MethodStoriesGetAllReadPeerStories_9B5AE7F9{}
}

type MethodStoriesGetAllStories_EEB0D625 struct {
	FFlags1  uint32
	FNext2   bool
	FHidden3 bool
	FState4  *core.String
}

func (*MethodStoriesGetAllStories_EEB0D625) TLID() uint32   { return 0xeeb0d625 }
func (*MethodStoriesGetAllStories_EEB0D625) TLName() string { return "stories.getAllStories" }
func NewMethodStoriesGetAllStories_EEB0D625() *MethodStoriesGetAllStories_EEB0D625 {
	return &MethodStoriesGetAllStories_EEB0D625{}
}

type MethodStoriesGetChatsToSend_A56A8B60 struct {
}

func (*MethodStoriesGetChatsToSend_A56A8B60) TLID() uint32   { return 0xa56a8b60 }
func (*MethodStoriesGetChatsToSend_A56A8B60) TLName() string { return "stories.getChatsToSend" }
func NewMethodStoriesGetChatsToSend_A56A8B60() *MethodStoriesGetChatsToSend_A56A8B60 {
	return &MethodStoriesGetChatsToSend_A56A8B60{}
}

type MethodStoriesGetPeerMaxIDs_78499170 struct {
	FId1 []core.Value
}

func (*MethodStoriesGetPeerMaxIDs_78499170) TLID() uint32   { return 0x78499170 }
func (*MethodStoriesGetPeerMaxIDs_78499170) TLName() string { return "stories.getPeerMaxIDs" }
func NewMethodStoriesGetPeerMaxIDs_78499170() *MethodStoriesGetPeerMaxIDs_78499170 {
	return &MethodStoriesGetPeerMaxIDs_78499170{}
}

type MethodStoriesGetPeerStories_2C4ADA50 struct {
	FPeer1 core.Value
}

func (*MethodStoriesGetPeerStories_2C4ADA50) TLID() uint32   { return 0x2c4ada50 }
func (*MethodStoriesGetPeerStories_2C4ADA50) TLName() string { return "stories.getPeerStories" }
func NewMethodStoriesGetPeerStories_2C4ADA50() *MethodStoriesGetPeerStories_2C4ADA50 {
	return &MethodStoriesGetPeerStories_2C4ADA50{}
}

type MethodStoriesGetPinnedStories_5821A5DC struct {
	FPeer1     core.Value
	FOffsetId2 int32
	FLimit3    int32
}

func (*MethodStoriesGetPinnedStories_5821A5DC) TLID() uint32   { return 0x5821a5dc }
func (*MethodStoriesGetPinnedStories_5821A5DC) TLName() string { return "stories.getPinnedStories" }
func NewMethodStoriesGetPinnedStories_5821A5DC() *MethodStoriesGetPinnedStories_5821A5DC {
	return &MethodStoriesGetPinnedStories_5821A5DC{}
}

type MethodStoriesGetStoriesArchive_B4352016 struct {
	FPeer1     core.Value
	FOffsetId2 int32
	FLimit3    int32
}

func (*MethodStoriesGetStoriesArchive_B4352016) TLID() uint32   { return 0xb4352016 }
func (*MethodStoriesGetStoriesArchive_B4352016) TLName() string { return "stories.getStoriesArchive" }
func NewMethodStoriesGetStoriesArchive_B4352016() *MethodStoriesGetStoriesArchive_B4352016 {
	return &MethodStoriesGetStoriesArchive_B4352016{}
}

type MethodStoriesGetStoriesByID_5774CA74 struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodStoriesGetStoriesByID_5774CA74) TLID() uint32   { return 0x5774ca74 }
func (*MethodStoriesGetStoriesByID_5774CA74) TLName() string { return "stories.getStoriesByID" }
func NewMethodStoriesGetStoriesByID_5774CA74() *MethodStoriesGetStoriesByID_5774CA74 {
	return &MethodStoriesGetStoriesByID_5774CA74{}
}

type MethodStoriesGetStoriesViews_28E16CC8 struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodStoriesGetStoriesViews_28E16CC8) TLID() uint32   { return 0x28e16cc8 }
func (*MethodStoriesGetStoriesViews_28E16CC8) TLName() string { return "stories.getStoriesViews" }
func NewMethodStoriesGetStoriesViews_28E16CC8() *MethodStoriesGetStoriesViews_28E16CC8 {
	return &MethodStoriesGetStoriesViews_28E16CC8{}
}

type MethodStoriesGetStoryReactionsList_B9B2881F struct {
	FFlags1         uint32
	FForwardsFirst2 bool
	FPeer3          core.Value
	FId4            int32
	FReaction5      core.Value
	FOffset6        *core.String
	FLimit7         int32
}

func (*MethodStoriesGetStoryReactionsList_B9B2881F) TLID() uint32 { return 0xb9b2881f }
func (*MethodStoriesGetStoryReactionsList_B9B2881F) TLName() string {
	return "stories.getStoryReactionsList"
}
func NewMethodStoriesGetStoryReactionsList_B9B2881F() *MethodStoriesGetStoryReactionsList_B9B2881F {
	return &MethodStoriesGetStoryReactionsList_B9B2881F{}
}

type MethodStoriesGetStoryViewsList_7ED23C57 struct {
	FFlags1          uint32
	FJustContacts2   bool
	FReactionsFirst3 bool
	FForwardsFirst4  bool
	FPeer5           core.Value
	FQ6              *core.String
	FId7             int32
	FOffset8         core.String
	FLimit9          int32
}

func (*MethodStoriesGetStoryViewsList_7ED23C57) TLID() uint32   { return 0x7ed23c57 }
func (*MethodStoriesGetStoryViewsList_7ED23C57) TLName() string { return "stories.getStoryViewsList" }
func NewMethodStoriesGetStoryViewsList_7ED23C57() *MethodStoriesGetStoryViewsList_7ED23C57 {
	return &MethodStoriesGetStoryViewsList_7ED23C57{}
}

type MethodStoriesIncrementStoryViews_B2028AFB struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodStoriesIncrementStoryViews_B2028AFB) TLID() uint32 { return 0xb2028afb }
func (*MethodStoriesIncrementStoryViews_B2028AFB) TLName() string {
	return "stories.incrementStoryViews"
}
func NewMethodStoriesIncrementStoryViews_B2028AFB() *MethodStoriesIncrementStoryViews_B2028AFB {
	return &MethodStoriesIncrementStoryViews_B2028AFB{}
}

type ConstructorStoriesPeerStories_CAE68768 struct {
	FStories1 core.Value
	FChats2   []core.Value
	FUsers3   []core.Value
}

func (*ConstructorStoriesPeerStories_CAE68768) TLID() uint32               { return 0xcae68768 }
func (*ConstructorStoriesPeerStories_CAE68768) TLName() string             { return "stories.peerStories" }
func (*ConstructorStoriesPeerStories_CAE68768) isBoxedStoriesPeerStories() {}
func NewConstructorStoriesPeerStories_CAE68768() *ConstructorStoriesPeerStories_CAE68768 {
	return &ConstructorStoriesPeerStories_CAE68768{}
}

type MethodStoriesReadStories_A556DAC8 struct {
	FPeer1  core.Value
	FMaxId2 int32
}

func (*MethodStoriesReadStories_A556DAC8) TLID() uint32   { return 0xa556dac8 }
func (*MethodStoriesReadStories_A556DAC8) TLName() string { return "stories.readStories" }
func NewMethodStoriesReadStories_A556DAC8() *MethodStoriesReadStories_A556DAC8 {
	return &MethodStoriesReadStories_A556DAC8{}
}

type MethodStoriesReorderAlbums_8535FBD9 struct {
	FPeer1  core.Value
	FOrder2 []int32
}

func (*MethodStoriesReorderAlbums_8535FBD9) TLID() uint32   { return 0x8535fbd9 }
func (*MethodStoriesReorderAlbums_8535FBD9) TLName() string { return "stories.reorderAlbums" }
func NewMethodStoriesReorderAlbums_8535FBD9() *MethodStoriesReorderAlbums_8535FBD9 {
	return &MethodStoriesReorderAlbums_8535FBD9{}
}

type MethodStoriesReport_19D8EB45 struct {
	FPeer1    core.Value
	FId2      []int32
	FOption3  core.Bytes
	FMessage4 core.String
}

func (*MethodStoriesReport_19D8EB45) TLID() uint32   { return 0x19d8eb45 }
func (*MethodStoriesReport_19D8EB45) TLName() string { return "stories.report" }
func NewMethodStoriesReport_19D8EB45() *MethodStoriesReport_19D8EB45 {
	return &MethodStoriesReport_19D8EB45{}
}

type MethodStoriesSearchPosts_D1810907 struct {
	FFlags1   uint32
	FHashtag2 *core.String
	FArea3    core.Value
	FPeer4    core.Value
	FOffset5  core.String
	FLimit6   int32
}

func (*MethodStoriesSearchPosts_D1810907) TLID() uint32   { return 0xd1810907 }
func (*MethodStoriesSearchPosts_D1810907) TLName() string { return "stories.searchPosts" }
func NewMethodStoriesSearchPosts_D1810907() *MethodStoriesSearchPosts_D1810907 {
	return &MethodStoriesSearchPosts_D1810907{}
}

type MethodStoriesSendReaction_7FD736B2 struct {
	FFlags1       uint32
	FAddToRecent2 bool
	FPeer3        core.Value
	FStoryId4     int32
	FReaction5    core.Value
}

func (*MethodStoriesSendReaction_7FD736B2) TLID() uint32   { return 0x7fd736b2 }
func (*MethodStoriesSendReaction_7FD736B2) TLName() string { return "stories.sendReaction" }
func NewMethodStoriesSendReaction_7FD736B2() *MethodStoriesSendReaction_7FD736B2 {
	return &MethodStoriesSendReaction_7FD736B2{}
}

type MethodStoriesSendStory_8F9E6898 struct {
	FFlags1         uint32
	FPinned2        bool
	FNoforwards3    bool
	FFwdModified4   bool
	FPeer5          core.Value
	FMedia6         core.Value
	FMediaAreas7    *[]core.Value
	FCaption8       *core.String
	FEntities9      *[]core.Value
	FPrivacyRules10 []core.Value
	FRandomId11     int64
	FPeriod12       *int32
	FFwdFromId13    core.Value
	FFwdFromStory14 *int32
	FAlbums15       *[]int32
	FMusic16        core.Value
}

func (*MethodStoriesSendStory_8F9E6898) TLID() uint32   { return 0x8f9e6898 }
func (*MethodStoriesSendStory_8F9E6898) TLName() string { return "stories.sendStory" }
func NewMethodStoriesSendStory_8F9E6898() *MethodStoriesSendStory_8F9E6898 {
	return &MethodStoriesSendStory_8F9E6898{}
}

type MethodStoriesStartLive_D069CCDE struct {
	FFlags1                  uint32
	FPinned2                 bool
	FNoforwards3             bool
	FRtmpStream4             bool
	FPeer5                   core.Value
	FCaption6                *core.String
	FEntities7               *[]core.Value
	FPrivacyRules8           []core.Value
	FRandomId9               int64
	FMessagesEnabled10       core.Value
	FSendPaidMessagesStars11 *int64
}

func (*MethodStoriesStartLive_D069CCDE) TLID() uint32   { return 0xd069ccde }
func (*MethodStoriesStartLive_D069CCDE) TLName() string { return "stories.startLive" }
func NewMethodStoriesStartLive_D069CCDE() *MethodStoriesStartLive_D069CCDE {
	return &MethodStoriesStartLive_D069CCDE{}
}

type ConstructorStoriesStories_63C3DD0A struct {
	FFlags1       uint32
	FCount2       int32
	FStories3     []core.Value
	FPinnedToTop4 *[]int32
	FChats5       []core.Value
	FUsers6       []core.Value
}

func (*ConstructorStoriesStories_63C3DD0A) TLID() uint32           { return 0x63c3dd0a }
func (*ConstructorStoriesStories_63C3DD0A) TLName() string         { return "stories.stories" }
func (*ConstructorStoriesStories_63C3DD0A) isBoxedStoriesStories() {}
func NewConstructorStoriesStories_63C3DD0A() *ConstructorStoriesStories_63C3DD0A {
	return &ConstructorStoriesStories_63C3DD0A{}
}

type ConstructorStoriesStoryReactionsList_AA5F789C struct {
	FFlags1      uint32
	FCount2      int32
	FReactions3  []core.Value
	FChats4      []core.Value
	FUsers5      []core.Value
	FNextOffset6 *core.String
}

func (*ConstructorStoriesStoryReactionsList_AA5F789C) TLID() uint32 { return 0xaa5f789c }
func (*ConstructorStoriesStoryReactionsList_AA5F789C) TLName() string {
	return "stories.storyReactionsList"
}
func (*ConstructorStoriesStoryReactionsList_AA5F789C) isBoxedStoriesStoryReactionsList() {}
func NewConstructorStoriesStoryReactionsList_AA5F789C() *ConstructorStoriesStoryReactionsList_AA5F789C {
	return &ConstructorStoriesStoryReactionsList_AA5F789C{}
}

type ConstructorStoriesStoryViews_DE9EED1D struct {
	FViews1 []core.Value
	FUsers2 []core.Value
}

func (*ConstructorStoriesStoryViews_DE9EED1D) TLID() uint32              { return 0xde9eed1d }
func (*ConstructorStoriesStoryViews_DE9EED1D) TLName() string            { return "stories.storyViews" }
func (*ConstructorStoriesStoryViews_DE9EED1D) isBoxedStoriesStoryViews() {}
func NewConstructorStoriesStoryViews_DE9EED1D() *ConstructorStoriesStoryViews_DE9EED1D {
	return &ConstructorStoriesStoryViews_DE9EED1D{}
}

type ConstructorStoriesStoryViewsList_59D78FC5 struct {
	FFlags1          uint32
	FCount2          int32
	FViewsCount3     int32
	FForwardsCount4  int32
	FReactionsCount5 int32
	FViews6          []core.Value
	FChats7          []core.Value
	FUsers8          []core.Value
	FNextOffset9     *core.String
}

func (*ConstructorStoriesStoryViewsList_59D78FC5) TLID() uint32                  { return 0x59d78fc5 }
func (*ConstructorStoriesStoryViewsList_59D78FC5) TLName() string                { return "stories.storyViewsList" }
func (*ConstructorStoriesStoryViewsList_59D78FC5) isBoxedStoriesStoryViewsList() {}
func NewConstructorStoriesStoryViewsList_59D78FC5() *ConstructorStoriesStoryViewsList_59D78FC5 {
	return &ConstructorStoriesStoryViewsList_59D78FC5{}
}

type MethodStoriesToggleAllStoriesHidden_7C2557C4 struct {
	FHidden1 core.Value
}

func (*MethodStoriesToggleAllStoriesHidden_7C2557C4) TLID() uint32 { return 0x7c2557c4 }
func (*MethodStoriesToggleAllStoriesHidden_7C2557C4) TLName() string {
	return "stories.toggleAllStoriesHidden"
}
func NewMethodStoriesToggleAllStoriesHidden_7C2557C4() *MethodStoriesToggleAllStoriesHidden_7C2557C4 {
	return &MethodStoriesToggleAllStoriesHidden_7C2557C4{}
}

type MethodStoriesTogglePeerStoriesHidden_BD0415C4 struct {
	FPeer1   core.Value
	FHidden2 core.Value
}

func (*MethodStoriesTogglePeerStoriesHidden_BD0415C4) TLID() uint32 { return 0xbd0415c4 }
func (*MethodStoriesTogglePeerStoriesHidden_BD0415C4) TLName() string {
	return "stories.togglePeerStoriesHidden"
}
func NewMethodStoriesTogglePeerStoriesHidden_BD0415C4() *MethodStoriesTogglePeerStoriesHidden_BD0415C4 {
	return &MethodStoriesTogglePeerStoriesHidden_BD0415C4{}
}

type MethodStoriesTogglePinned_9A75A1EF struct {
	FPeer1   core.Value
	FId2     []int32
	FPinned3 core.Value
}

func (*MethodStoriesTogglePinned_9A75A1EF) TLID() uint32   { return 0x9a75a1ef }
func (*MethodStoriesTogglePinned_9A75A1EF) TLName() string { return "stories.togglePinned" }
func NewMethodStoriesTogglePinned_9A75A1EF() *MethodStoriesTogglePinned_9A75A1EF {
	return &MethodStoriesTogglePinned_9A75A1EF{}
}

type MethodStoriesTogglePinnedToTop_0B297E9B struct {
	FPeer1 core.Value
	FId2   []int32
}

func (*MethodStoriesTogglePinnedToTop_0B297E9B) TLID() uint32   { return 0x0b297e9b }
func (*MethodStoriesTogglePinnedToTop_0B297E9B) TLName() string { return "stories.togglePinnedToTop" }
func NewMethodStoriesTogglePinnedToTop_0B297E9B() *MethodStoriesTogglePinnedToTop_0B297E9B {
	return &MethodStoriesTogglePinnedToTop_0B297E9B{}
}

type MethodStoriesUpdateAlbum_5E5259B6 struct {
	FFlags1         uint32
	FPeer2          core.Value
	FAlbumId3       int32
	FTitle4         *core.String
	FDeleteStories5 *[]int32
	FAddStories6    *[]int32
	FOrder7         *[]int32
}

func (*MethodStoriesUpdateAlbum_5E5259B6) TLID() uint32   { return 0x5e5259b6 }
func (*MethodStoriesUpdateAlbum_5E5259B6) TLName() string { return "stories.updateAlbum" }
func NewMethodStoriesUpdateAlbum_5E5259B6() *MethodStoriesUpdateAlbum_5E5259B6 {
	return &MethodStoriesUpdateAlbum_5E5259B6{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "stories.activateStealthMode", Constructor: 0x57bbd166, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "past", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "future", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &MethodStoriesActivateStealthMode_57BBD166{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.albums", Constructor: 0xc3987a3a, Result: "stories.Albums", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "albums", Type: "Vector<StoryAlbum>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStoriesAlbums_C3987A3A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.albumsNotModified", Constructor: 0x564edaeb, Result: "stories.Albums", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStoriesAlbumsNotModified_564EDAEB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.allStories", Constructor: 0x6efc5e81, Result: "stories.AllStories", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_more", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "count", Type: "int", Flag: -1, Index: 2}, {Name: "state", Type: "string", Flag: -1, Index: 3}, {Name: "peer_stories", Type: "Vector<PeerStories>", Flag: -1, Index: 4}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 5}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 6}, {Name: "stealth_mode", Type: "StoriesStealthMode", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorStoriesAllStories_6EFC5E81{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.allStoriesNotModified", Constructor: 0x1158fe3e, Result: "stories.AllStories", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "state", Type: "string", Flag: -1, Index: 1}, {Name: "stealth_mode", Type: "StoriesStealthMode", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorStoriesAllStoriesNotModified_1158FE3E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.canSendStory", Constructor: 0x30eb63f0, Result: "stories.CanSendStoryCount", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStoriesCanSendStory_30EB63F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.canSendStoryCount", Constructor: 0xc387c04e, Result: "stories.CanSendStoryCount", Function: false, Fields: []core.Field{{Name: "count_remains", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStoriesCanSendStoryCount_C387C04E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.createAlbum", Constructor: 0xa36396e5, Result: "StoryAlbum", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "stories", Type: "Vector<int>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodStoriesCreateAlbum_A36396E5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.deleteAlbum", Constructor: 0x8d3456d0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "album_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesDeleteAlbum_8D3456D0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.deleteStories", Constructor: 0xae59db5f, Result: "Vector<int>", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesDeleteStories_AE59DB5F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.editStory", Constructor: 0x2c63a72b, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "media", Type: "flags.0?InputMedia", Flag: 0, Index: 3}, {Name: "media_areas", Type: "flags.3?Vector<MediaArea>", Flag: 3, Index: 4}, {Name: "caption", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 6}, {Name: "privacy_rules", Type: "flags.2?Vector<InputPrivacyRule>", Flag: 2, Index: 7}, {Name: "music", Type: "flags.4?InputDocument", Flag: 4, Index: 8}}}, func() core.Value { return &MethodStoriesEditStory_2C63A72B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.exportStoryLink", Constructor: 0x7b8def20, Result: "ExportedStoryLink", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesExportStoryLink_7B8DEF20{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.foundStories", Constructor: 0xe2de7737, Result: "stories.FoundStories", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "stories", Type: "Vector<FoundStory>", Flag: -1, Index: 2}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorStoriesFoundStories_E2DE7737{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getAlbumStories", Constructor: 0xac806d61, Result: "stories.Stories", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "album_id", Type: "int", Flag: -1, Index: 1}, {Name: "offset", Type: "int", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodStoriesGetAlbumStories_AC806D61{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getAlbums", Constructor: 0x25b3eac7, Result: "stories.Albums", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesGetAlbums_25B3EAC7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getAllReadPeerStories", Constructor: 0x9b5ae7f9, Result: "Updates", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodStoriesGetAllReadPeerStories_9B5AE7F9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getAllStories", Constructor: 0xeeb0d625, Result: "stories.AllStories", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "next", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "hidden", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "state", Type: "flags.0?string", Flag: 0, Index: 3}}}, func() core.Value { return &MethodStoriesGetAllStories_EEB0D625{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getChatsToSend", Constructor: 0xa56a8b60, Result: "messages.Chats", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodStoriesGetChatsToSend_A56A8B60{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getPeerMaxIDs", Constructor: 0x78499170, Result: "Vector<RecentStory>", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<InputPeer>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStoriesGetPeerMaxIDs_78499170{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getPeerStories", Constructor: 0x2c4ada50, Result: "stories.PeerStories", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStoriesGetPeerStories_2C4ADA50{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getPinnedStories", Constructor: 0x5821a5dc, Result: "stories.Stories", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "offset_id", Type: "int", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodStoriesGetPinnedStories_5821A5DC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getStoriesArchive", Constructor: 0xb4352016, Result: "stories.Stories", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "offset_id", Type: "int", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodStoriesGetStoriesArchive_B4352016{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getStoriesByID", Constructor: 0x5774ca74, Result: "stories.Stories", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesGetStoriesByID_5774CA74{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getStoriesViews", Constructor: 0x28e16cc8, Result: "stories.StoryViews", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesGetStoriesViews_28E16CC8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getStoryReactionsList", Constructor: 0xb9b2881f, Result: "stories.StoryReactionsList", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "forwards_first", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "id", Type: "int", Flag: -1, Index: 3}, {Name: "reaction", Type: "flags.0?Reaction", Flag: 0, Index: 4}, {Name: "offset", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "limit", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &MethodStoriesGetStoryReactionsList_B9B2881F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.getStoryViewsList", Constructor: 0x7ed23c57, Result: "stories.StoryViewsList", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "just_contacts", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "reactions_first", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "forwards_first", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "q", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "id", Type: "int", Flag: -1, Index: 6}, {Name: "offset", Type: "string", Flag: -1, Index: 7}, {Name: "limit", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &MethodStoriesGetStoryViewsList_7ED23C57{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.incrementStoryViews", Constructor: 0xb2028afb, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesIncrementStoryViews_B2028AFB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.peerStories", Constructor: 0xcae68768, Result: "stories.PeerStories", Function: false, Fields: []core.Field{{Name: "stories", Type: "PeerStories", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorStoriesPeerStories_CAE68768{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.readStories", Constructor: 0xa556dac8, Result: "Vector<int>", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "max_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesReadStories_A556DAC8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.reorderAlbums", Constructor: 0x8535fbd9, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "order", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesReorderAlbums_8535FBD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.report", Constructor: 0x19d8eb45, Result: "ReportResult", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}, {Name: "option", Type: "bytes", Flag: -1, Index: 2}, {Name: "message", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodStoriesReport_19D8EB45{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.searchPosts", Constructor: 0xd1810907, Result: "stories.FoundStories", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "hashtag", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "area", Type: "flags.1?MediaArea", Flag: 1, Index: 2}, {Name: "peer", Type: "flags.2?InputPeer", Flag: 2, Index: 3}, {Name: "offset", Type: "string", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodStoriesSearchPosts_D1810907{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.sendReaction", Constructor: 0x7fd736b2, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "add_to_recent", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "story_id", Type: "int", Flag: -1, Index: 3}, {Name: "reaction", Type: "Reaction", Flag: -1, Index: 4}}}, func() core.Value { return &MethodStoriesSendReaction_7FD736B2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.sendStory", Constructor: 0x8f9e6898, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "noforwards", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "fwd_modified", Type: "flags.7?true", Flag: 7, Index: 3}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "media", Type: "InputMedia", Flag: -1, Index: 5}, {Name: "media_areas", Type: "flags.5?Vector<MediaArea>", Flag: 5, Index: 6}, {Name: "caption", Type: "flags.0?string", Flag: 0, Index: 7}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 8}, {Name: "privacy_rules", Type: "Vector<InputPrivacyRule>", Flag: -1, Index: 9}, {Name: "random_id", Type: "long", Flag: -1, Index: 10}, {Name: "period", Type: "flags.3?int", Flag: 3, Index: 11}, {Name: "fwd_from_id", Type: "flags.6?InputPeer", Flag: 6, Index: 12}, {Name: "fwd_from_story", Type: "flags.6?int", Flag: 6, Index: 13}, {Name: "albums", Type: "flags.8?Vector<int>", Flag: 8, Index: 14}, {Name: "music", Type: "flags.9?InputDocument", Flag: 9, Index: 15}}}, func() core.Value { return &MethodStoriesSendStory_8F9E6898{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.startLive", Constructor: 0xd069ccde, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "noforwards", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "rtmp_stream", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 4}, {Name: "caption", Type: "flags.0?string", Flag: 0, Index: 5}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 6}, {Name: "privacy_rules", Type: "Vector<InputPrivacyRule>", Flag: -1, Index: 7}, {Name: "random_id", Type: "long", Flag: -1, Index: 8}, {Name: "messages_enabled", Type: "flags.6?Bool", Flag: 6, Index: 9}, {Name: "send_paid_messages_stars", Type: "flags.7?long", Flag: 7, Index: 10}}}, func() core.Value { return &MethodStoriesStartLive_D069CCDE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.stories", Constructor: 0x63c3dd0a, Result: "stories.Stories", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "stories", Type: "Vector<StoryItem>", Flag: -1, Index: 2}, {Name: "pinned_to_top", Type: "flags.0?Vector<int>", Flag: 0, Index: 3}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorStoriesStories_63C3DD0A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.storyReactionsList", Constructor: 0xaa5f789c, Result: "stories.StoryReactionsList", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "reactions", Type: "Vector<StoryReaction>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorStoriesStoryReactionsList_AA5F789C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.storyViews", Constructor: 0xde9eed1d, Result: "stories.StoryViews", Function: false, Fields: []core.Field{{Name: "views", Type: "Vector<StoryViews>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorStoriesStoryViews_DE9EED1D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.storyViewsList", Constructor: 0x59d78fc5, Result: "stories.StoryViewsList", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "views_count", Type: "int", Flag: -1, Index: 2}, {Name: "forwards_count", Type: "int", Flag: -1, Index: 3}, {Name: "reactions_count", Type: "int", Flag: -1, Index: 4}, {Name: "views", Type: "Vector<StoryView>", Flag: -1, Index: 5}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 6}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 7}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 8}}}, func() core.Value { return &ConstructorStoriesStoryViewsList_59D78FC5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.toggleAllStoriesHidden", Constructor: 0x7c2557c4, Result: "Bool", Function: true, Fields: []core.Field{{Name: "hidden", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStoriesToggleAllStoriesHidden_7C2557C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.togglePeerStoriesHidden", Constructor: 0xbd0415c4, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "hidden", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesTogglePeerStoriesHidden_BD0415C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.togglePinned", Constructor: 0x9a75a1ef, Result: "Vector<int>", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}, {Name: "pinned", Type: "Bool", Flag: -1, Index: 2}}}, func() core.Value { return &MethodStoriesTogglePinned_9A75A1EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.togglePinnedToTop", Constructor: 0x0b297e9b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "id", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStoriesTogglePinnedToTop_0B297E9B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stories.updateAlbum", Constructor: 0x5e5259b6, Result: "StoryAlbum", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "album_id", Type: "int", Flag: -1, Index: 2}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "delete_stories", Type: "flags.1?Vector<int>", Flag: 1, Index: 4}, {Name: "add_stories", Type: "flags.2?Vector<int>", Flag: 2, Index: 5}, {Name: "order", Type: "flags.3?Vector<int>", Flag: 3, Index: 6}}}, func() core.Value { return &MethodStoriesUpdateAlbum_5E5259B6{} }); err != nil {
		return err
	}
	return nil
}
