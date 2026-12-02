package base01

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedContact interface {
	core.Value
	isBoxedContact()
}
type BoxedContactStatus interface {
	core.Value
	isBoxedContactStatus()
}
type BoxedDialog interface {
	core.Value
	isBoxedDialog()
}
type BoxedGeoPoint interface {
	core.Value
	isBoxedGeoPoint()
}
type BoxedImportedContact interface {
	core.Value
	isBoxedImportedContact()
}
type BoxedInputNotifyPeer interface {
	core.Value
	isBoxedInputNotifyPeer()
}
type BoxedInputPeerNotifySettings interface {
	core.Value
	isBoxedInputPeerNotifySettings()
}
type BoxedMessageAction interface {
	core.Value
	isBoxedMessageAction()
}
type BoxedMessagesFilter interface {
	core.Value
	isBoxedMessagesFilter()
}
type BoxedPeerNotifySettings interface {
	core.Value
	isBoxedPeerNotifySettings()
}
type BoxedPeerSettings interface {
	core.Value
	isBoxedPeerSettings()
}
type BoxedPhoto interface {
	core.Value
	isBoxedPhoto()
}
type BoxedPhotoSize interface {
	core.Value
	isBoxedPhotoSize()
}
type BoxedReportReason interface {
	core.Value
	isBoxedReportReason()
}
type BoxedUpdate interface {
	core.Value
	isBoxedUpdate()
}
type BoxedUserFull interface {
	core.Value
	isBoxedUserFull()
}
type BoxedWallPaper interface {
	core.Value
	isBoxedWallPaper()
}

type ConstructorContact_145ADE0B struct {
	FUserId1 int64
	FMutual2 core.Value
}

func (*ConstructorContact_145ADE0B) TLID() uint32    { return 0x145ade0b }
func (*ConstructorContact_145ADE0B) TLName() string  { return "contact" }
func (*ConstructorContact_145ADE0B) isBoxedContact() {}
func NewConstructorContact_145ADE0B() *ConstructorContact_145ADE0B {
	return &ConstructorContact_145ADE0B{}
}

type ConstructorContactStatus_16D9703B struct {
	FUserId1 int64
	FStatus2 core.Value
}

func (*ConstructorContactStatus_16D9703B) TLID() uint32          { return 0x16d9703b }
func (*ConstructorContactStatus_16D9703B) TLName() string        { return "contactStatus" }
func (*ConstructorContactStatus_16D9703B) isBoxedContactStatus() {}
func NewConstructorContactStatus_16D9703B() *ConstructorContactStatus_16D9703B {
	return &ConstructorContactStatus_16D9703B{}
}

type ConstructorDialog_FC89F7F3 struct {
	FFlags1                 uint32
	FPinned2                bool
	FUnreadMark3            bool
	FViewForumAsMessages4   bool
	FPeer5                  core.Value
	FTopMessage6            int32
	FReadInboxMaxId7        int32
	FReadOutboxMaxId8       int32
	FUnreadCount9           int32
	FUnreadMentionsCount10  int32
	FUnreadReactionsCount11 int32
	FUnreadPollVotesCount12 int32
	FNotifySettings13       core.Value
	FPts14                  *int32
	FDraft15                core.Value
	FFolderId16             *int32
	FTtlPeriod17            *int32
}

func (*ConstructorDialog_FC89F7F3) TLID() uint32   { return 0xfc89f7f3 }
func (*ConstructorDialog_FC89F7F3) TLName() string { return "dialog" }
func (*ConstructorDialog_FC89F7F3) isBoxedDialog() {}
func NewConstructorDialog_FC89F7F3() *ConstructorDialog_FC89F7F3 {
	return &ConstructorDialog_FC89F7F3{}
}

type ConstructorDialogCommunity_F78A0973 struct {
	FFlags1          uint32
	FPinned2         bool
	FCommunityId3    int64
	FNotifySettings4 core.Value
}

func (*ConstructorDialogCommunity_F78A0973) TLID() uint32   { return 0xf78a0973 }
func (*ConstructorDialogCommunity_F78A0973) TLName() string { return "dialogCommunity" }
func (*ConstructorDialogCommunity_F78A0973) isBoxedDialog() {}
func NewConstructorDialogCommunity_F78A0973() *ConstructorDialogCommunity_F78A0973 {
	return &ConstructorDialogCommunity_F78A0973{}
}

type ConstructorDialogFolder_71BD134C struct {
	FFlags1                      uint32
	FPinned2                     bool
	FFolder3                     core.Value
	FPeer4                       core.Value
	FTopMessage5                 int32
	FUnreadMutedPeersCount6      int32
	FUnreadUnmutedPeersCount7    int32
	FUnreadMutedMessagesCount8   int32
	FUnreadUnmutedMessagesCount9 int32
}

func (*ConstructorDialogFolder_71BD134C) TLID() uint32   { return 0x71bd134c }
func (*ConstructorDialogFolder_71BD134C) TLName() string { return "dialogFolder" }
func (*ConstructorDialogFolder_71BD134C) isBoxedDialog() {}
func NewConstructorDialogFolder_71BD134C() *ConstructorDialogFolder_71BD134C {
	return &ConstructorDialogFolder_71BD134C{}
}

type ConstructorGeoPoint_B2A2F663 struct {
	FFlags1          uint32
	FLong2           float64
	FLat3            float64
	FAccessHash4     int64
	FAccuracyRadius5 *int32
}

func (*ConstructorGeoPoint_B2A2F663) TLID() uint32     { return 0xb2a2f663 }
func (*ConstructorGeoPoint_B2A2F663) TLName() string   { return "geoPoint" }
func (*ConstructorGeoPoint_B2A2F663) isBoxedGeoPoint() {}
func NewConstructorGeoPoint_B2A2F663() *ConstructorGeoPoint_B2A2F663 {
	return &ConstructorGeoPoint_B2A2F663{}
}

type ConstructorGeoPointEmpty_1117DD5F struct {
}

func (*ConstructorGeoPointEmpty_1117DD5F) TLID() uint32     { return 0x1117dd5f }
func (*ConstructorGeoPointEmpty_1117DD5F) TLName() string   { return "geoPointEmpty" }
func (*ConstructorGeoPointEmpty_1117DD5F) isBoxedGeoPoint() {}
func NewConstructorGeoPointEmpty_1117DD5F() *ConstructorGeoPointEmpty_1117DD5F {
	return &ConstructorGeoPointEmpty_1117DD5F{}
}

type ConstructorImportedContact_C13E3C50 struct {
	FUserId1   int64
	FClientId2 int64
}

func (*ConstructorImportedContact_C13E3C50) TLID() uint32            { return 0xc13e3c50 }
func (*ConstructorImportedContact_C13E3C50) TLName() string          { return "importedContact" }
func (*ConstructorImportedContact_C13E3C50) isBoxedImportedContact() {}
func NewConstructorImportedContact_C13E3C50() *ConstructorImportedContact_C13E3C50 {
	return &ConstructorImportedContact_C13E3C50{}
}

type ConstructorInputMessagesFilterChatPhotos_3A20ECB8 struct {
}

func (*ConstructorInputMessagesFilterChatPhotos_3A20ECB8) TLID() uint32 { return 0x3a20ecb8 }
func (*ConstructorInputMessagesFilterChatPhotos_3A20ECB8) TLName() string {
	return "inputMessagesFilterChatPhotos"
}
func (*ConstructorInputMessagesFilterChatPhotos_3A20ECB8) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterChatPhotos_3A20ECB8() *ConstructorInputMessagesFilterChatPhotos_3A20ECB8 {
	return &ConstructorInputMessagesFilterChatPhotos_3A20ECB8{}
}

type ConstructorInputMessagesFilterContacts_E062DB83 struct {
}

func (*ConstructorInputMessagesFilterContacts_E062DB83) TLID() uint32 { return 0xe062db83 }
func (*ConstructorInputMessagesFilterContacts_E062DB83) TLName() string {
	return "inputMessagesFilterContacts"
}
func (*ConstructorInputMessagesFilterContacts_E062DB83) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterContacts_E062DB83() *ConstructorInputMessagesFilterContacts_E062DB83 {
	return &ConstructorInputMessagesFilterContacts_E062DB83{}
}

type ConstructorInputMessagesFilterDocument_9EDDF188 struct {
}

func (*ConstructorInputMessagesFilterDocument_9EDDF188) TLID() uint32 { return 0x9eddf188 }
func (*ConstructorInputMessagesFilterDocument_9EDDF188) TLName() string {
	return "inputMessagesFilterDocument"
}
func (*ConstructorInputMessagesFilterDocument_9EDDF188) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterDocument_9EDDF188() *ConstructorInputMessagesFilterDocument_9EDDF188 {
	return &ConstructorInputMessagesFilterDocument_9EDDF188{}
}

type ConstructorInputMessagesFilterEmpty_57E2F66C struct {
}

func (*ConstructorInputMessagesFilterEmpty_57E2F66C) TLID() uint32 { return 0x57e2f66c }
func (*ConstructorInputMessagesFilterEmpty_57E2F66C) TLName() string {
	return "inputMessagesFilterEmpty"
}
func (*ConstructorInputMessagesFilterEmpty_57E2F66C) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterEmpty_57E2F66C() *ConstructorInputMessagesFilterEmpty_57E2F66C {
	return &ConstructorInputMessagesFilterEmpty_57E2F66C{}
}

type ConstructorInputMessagesFilterGeo_E7026D0D struct {
}

func (*ConstructorInputMessagesFilterGeo_E7026D0D) TLID() uint32           { return 0xe7026d0d }
func (*ConstructorInputMessagesFilterGeo_E7026D0D) TLName() string         { return "inputMessagesFilterGeo" }
func (*ConstructorInputMessagesFilterGeo_E7026D0D) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterGeo_E7026D0D() *ConstructorInputMessagesFilterGeo_E7026D0D {
	return &ConstructorInputMessagesFilterGeo_E7026D0D{}
}

type ConstructorInputMessagesFilterGif_FFC86587 struct {
}

func (*ConstructorInputMessagesFilterGif_FFC86587) TLID() uint32           { return 0xffc86587 }
func (*ConstructorInputMessagesFilterGif_FFC86587) TLName() string         { return "inputMessagesFilterGif" }
func (*ConstructorInputMessagesFilterGif_FFC86587) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterGif_FFC86587() *ConstructorInputMessagesFilterGif_FFC86587 {
	return &ConstructorInputMessagesFilterGif_FFC86587{}
}

type ConstructorInputMessagesFilterMusic_3751B49E struct {
}

func (*ConstructorInputMessagesFilterMusic_3751B49E) TLID() uint32 { return 0x3751b49e }
func (*ConstructorInputMessagesFilterMusic_3751B49E) TLName() string {
	return "inputMessagesFilterMusic"
}
func (*ConstructorInputMessagesFilterMusic_3751B49E) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterMusic_3751B49E() *ConstructorInputMessagesFilterMusic_3751B49E {
	return &ConstructorInputMessagesFilterMusic_3751B49E{}
}

type ConstructorInputMessagesFilterMyMentions_C1F8E69A struct {
}

func (*ConstructorInputMessagesFilterMyMentions_C1F8E69A) TLID() uint32 { return 0xc1f8e69a }
func (*ConstructorInputMessagesFilterMyMentions_C1F8E69A) TLName() string {
	return "inputMessagesFilterMyMentions"
}
func (*ConstructorInputMessagesFilterMyMentions_C1F8E69A) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterMyMentions_C1F8E69A() *ConstructorInputMessagesFilterMyMentions_C1F8E69A {
	return &ConstructorInputMessagesFilterMyMentions_C1F8E69A{}
}

type ConstructorInputMessagesFilterPhoneCalls_80C99768 struct {
	FFlags1  uint32
	FMissed2 bool
}

func (*ConstructorInputMessagesFilterPhoneCalls_80C99768) TLID() uint32 { return 0x80c99768 }
func (*ConstructorInputMessagesFilterPhoneCalls_80C99768) TLName() string {
	return "inputMessagesFilterPhoneCalls"
}
func (*ConstructorInputMessagesFilterPhoneCalls_80C99768) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterPhoneCalls_80C99768() *ConstructorInputMessagesFilterPhoneCalls_80C99768 {
	return &ConstructorInputMessagesFilterPhoneCalls_80C99768{}
}

type ConstructorInputMessagesFilterPhotoVideo_56E9F0E4 struct {
}

func (*ConstructorInputMessagesFilterPhotoVideo_56E9F0E4) TLID() uint32 { return 0x56e9f0e4 }
func (*ConstructorInputMessagesFilterPhotoVideo_56E9F0E4) TLName() string {
	return "inputMessagesFilterPhotoVideo"
}
func (*ConstructorInputMessagesFilterPhotoVideo_56E9F0E4) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterPhotoVideo_56E9F0E4() *ConstructorInputMessagesFilterPhotoVideo_56E9F0E4 {
	return &ConstructorInputMessagesFilterPhotoVideo_56E9F0E4{}
}

type ConstructorInputMessagesFilterPhotos_9609A51C struct {
}

func (*ConstructorInputMessagesFilterPhotos_9609A51C) TLID() uint32 { return 0x9609a51c }
func (*ConstructorInputMessagesFilterPhotos_9609A51C) TLName() string {
	return "inputMessagesFilterPhotos"
}
func (*ConstructorInputMessagesFilterPhotos_9609A51C) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterPhotos_9609A51C() *ConstructorInputMessagesFilterPhotos_9609A51C {
	return &ConstructorInputMessagesFilterPhotos_9609A51C{}
}

type ConstructorInputMessagesFilterPinned_1BB00451 struct {
}

func (*ConstructorInputMessagesFilterPinned_1BB00451) TLID() uint32 { return 0x1bb00451 }
func (*ConstructorInputMessagesFilterPinned_1BB00451) TLName() string {
	return "inputMessagesFilterPinned"
}
func (*ConstructorInputMessagesFilterPinned_1BB00451) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterPinned_1BB00451() *ConstructorInputMessagesFilterPinned_1BB00451 {
	return &ConstructorInputMessagesFilterPinned_1BB00451{}
}

type ConstructorInputMessagesFilterPoll_FA2BC90A struct {
}

func (*ConstructorInputMessagesFilterPoll_FA2BC90A) TLID() uint32           { return 0xfa2bc90a }
func (*ConstructorInputMessagesFilterPoll_FA2BC90A) TLName() string         { return "inputMessagesFilterPoll" }
func (*ConstructorInputMessagesFilterPoll_FA2BC90A) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterPoll_FA2BC90A() *ConstructorInputMessagesFilterPoll_FA2BC90A {
	return &ConstructorInputMessagesFilterPoll_FA2BC90A{}
}

type ConstructorInputMessagesFilterRoundVideo_B549DA53 struct {
}

func (*ConstructorInputMessagesFilterRoundVideo_B549DA53) TLID() uint32 { return 0xb549da53 }
func (*ConstructorInputMessagesFilterRoundVideo_B549DA53) TLName() string {
	return "inputMessagesFilterRoundVideo"
}
func (*ConstructorInputMessagesFilterRoundVideo_B549DA53) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterRoundVideo_B549DA53() *ConstructorInputMessagesFilterRoundVideo_B549DA53 {
	return &ConstructorInputMessagesFilterRoundVideo_B549DA53{}
}

type ConstructorInputMessagesFilterRoundVoice_7A7C17A4 struct {
}

func (*ConstructorInputMessagesFilterRoundVoice_7A7C17A4) TLID() uint32 { return 0x7a7c17a4 }
func (*ConstructorInputMessagesFilterRoundVoice_7A7C17A4) TLName() string {
	return "inputMessagesFilterRoundVoice"
}
func (*ConstructorInputMessagesFilterRoundVoice_7A7C17A4) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterRoundVoice_7A7C17A4() *ConstructorInputMessagesFilterRoundVoice_7A7C17A4 {
	return &ConstructorInputMessagesFilterRoundVoice_7A7C17A4{}
}

type ConstructorInputMessagesFilterUrl_7EF0DD87 struct {
}

func (*ConstructorInputMessagesFilterUrl_7EF0DD87) TLID() uint32           { return 0x7ef0dd87 }
func (*ConstructorInputMessagesFilterUrl_7EF0DD87) TLName() string         { return "inputMessagesFilterUrl" }
func (*ConstructorInputMessagesFilterUrl_7EF0DD87) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterUrl_7EF0DD87() *ConstructorInputMessagesFilterUrl_7EF0DD87 {
	return &ConstructorInputMessagesFilterUrl_7EF0DD87{}
}

type ConstructorInputMessagesFilterVideo_9FC00E65 struct {
}

func (*ConstructorInputMessagesFilterVideo_9FC00E65) TLID() uint32 { return 0x9fc00e65 }
func (*ConstructorInputMessagesFilterVideo_9FC00E65) TLName() string {
	return "inputMessagesFilterVideo"
}
func (*ConstructorInputMessagesFilterVideo_9FC00E65) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterVideo_9FC00E65() *ConstructorInputMessagesFilterVideo_9FC00E65 {
	return &ConstructorInputMessagesFilterVideo_9FC00E65{}
}

type ConstructorInputMessagesFilterVoice_50F5C392 struct {
}

func (*ConstructorInputMessagesFilterVoice_50F5C392) TLID() uint32 { return 0x50f5c392 }
func (*ConstructorInputMessagesFilterVoice_50F5C392) TLName() string {
	return "inputMessagesFilterVoice"
}
func (*ConstructorInputMessagesFilterVoice_50F5C392) isBoxedMessagesFilter() {}
func NewConstructorInputMessagesFilterVoice_50F5C392() *ConstructorInputMessagesFilterVoice_50F5C392 {
	return &ConstructorInputMessagesFilterVoice_50F5C392{}
}

type ConstructorInputNotifyBroadcasts_B1DB7C7E struct {
}

func (*ConstructorInputNotifyBroadcasts_B1DB7C7E) TLID() uint32            { return 0xb1db7c7e }
func (*ConstructorInputNotifyBroadcasts_B1DB7C7E) TLName() string          { return "inputNotifyBroadcasts" }
func (*ConstructorInputNotifyBroadcasts_B1DB7C7E) isBoxedInputNotifyPeer() {}
func NewConstructorInputNotifyBroadcasts_B1DB7C7E() *ConstructorInputNotifyBroadcasts_B1DB7C7E {
	return &ConstructorInputNotifyBroadcasts_B1DB7C7E{}
}

type ConstructorInputNotifyChats_4A95E84E struct {
}

func (*ConstructorInputNotifyChats_4A95E84E) TLID() uint32            { return 0x4a95e84e }
func (*ConstructorInputNotifyChats_4A95E84E) TLName() string          { return "inputNotifyChats" }
func (*ConstructorInputNotifyChats_4A95E84E) isBoxedInputNotifyPeer() {}
func NewConstructorInputNotifyChats_4A95E84E() *ConstructorInputNotifyChats_4A95E84E {
	return &ConstructorInputNotifyChats_4A95E84E{}
}

type ConstructorInputNotifyCommunity_27BB1ADC struct {
	FCommunity1 core.Value
}

func (*ConstructorInputNotifyCommunity_27BB1ADC) TLID() uint32            { return 0x27bb1adc }
func (*ConstructorInputNotifyCommunity_27BB1ADC) TLName() string          { return "inputNotifyCommunity" }
func (*ConstructorInputNotifyCommunity_27BB1ADC) isBoxedInputNotifyPeer() {}
func NewConstructorInputNotifyCommunity_27BB1ADC() *ConstructorInputNotifyCommunity_27BB1ADC {
	return &ConstructorInputNotifyCommunity_27BB1ADC{}
}

type ConstructorInputNotifyForumTopic_5C467992 struct {
	FPeer1     core.Value
	FTopMsgId2 int32
}

func (*ConstructorInputNotifyForumTopic_5C467992) TLID() uint32            { return 0x5c467992 }
func (*ConstructorInputNotifyForumTopic_5C467992) TLName() string          { return "inputNotifyForumTopic" }
func (*ConstructorInputNotifyForumTopic_5C467992) isBoxedInputNotifyPeer() {}
func NewConstructorInputNotifyForumTopic_5C467992() *ConstructorInputNotifyForumTopic_5C467992 {
	return &ConstructorInputNotifyForumTopic_5C467992{}
}

type ConstructorInputNotifyPeer_B8BC5B0C struct {
	FPeer1 core.Value
}

func (*ConstructorInputNotifyPeer_B8BC5B0C) TLID() uint32            { return 0xb8bc5b0c }
func (*ConstructorInputNotifyPeer_B8BC5B0C) TLName() string          { return "inputNotifyPeer" }
func (*ConstructorInputNotifyPeer_B8BC5B0C) isBoxedInputNotifyPeer() {}
func NewConstructorInputNotifyPeer_B8BC5B0C() *ConstructorInputNotifyPeer_B8BC5B0C {
	return &ConstructorInputNotifyPeer_B8BC5B0C{}
}

type ConstructorInputNotifyUsers_193B4417 struct {
}

func (*ConstructorInputNotifyUsers_193B4417) TLID() uint32            { return 0x193b4417 }
func (*ConstructorInputNotifyUsers_193B4417) TLName() string          { return "inputNotifyUsers" }
func (*ConstructorInputNotifyUsers_193B4417) isBoxedInputNotifyPeer() {}
func NewConstructorInputNotifyUsers_193B4417() *ConstructorInputNotifyUsers_193B4417 {
	return &ConstructorInputNotifyUsers_193B4417{}
}

type ConstructorInputPeerNotifySettings_CACB6AE2 struct {
	FFlags1             uint32
	FShowPreviews2      core.Value
	FSilent3            core.Value
	FMuteUntil4         *int32
	FSound5             core.Value
	FStoriesMuted6      core.Value
	FStoriesHideSender7 core.Value
	FStoriesSound8      core.Value
}

func (*ConstructorInputPeerNotifySettings_CACB6AE2) TLID() uint32                    { return 0xcacb6ae2 }
func (*ConstructorInputPeerNotifySettings_CACB6AE2) TLName() string                  { return "inputPeerNotifySettings" }
func (*ConstructorInputPeerNotifySettings_CACB6AE2) isBoxedInputPeerNotifySettings() {}
func NewConstructorInputPeerNotifySettings_CACB6AE2() *ConstructorInputPeerNotifySettings_CACB6AE2 {
	return &ConstructorInputPeerNotifySettings_CACB6AE2{}
}

type ConstructorInputReportReasonChildAbuse_ADF44EE3 struct {
}

func (*ConstructorInputReportReasonChildAbuse_ADF44EE3) TLID() uint32 { return 0xadf44ee3 }
func (*ConstructorInputReportReasonChildAbuse_ADF44EE3) TLName() string {
	return "inputReportReasonChildAbuse"
}
func (*ConstructorInputReportReasonChildAbuse_ADF44EE3) isBoxedReportReason() {}
func NewConstructorInputReportReasonChildAbuse_ADF44EE3() *ConstructorInputReportReasonChildAbuse_ADF44EE3 {
	return &ConstructorInputReportReasonChildAbuse_ADF44EE3{}
}

type ConstructorInputReportReasonCopyright_9B89F93A struct {
}

func (*ConstructorInputReportReasonCopyright_9B89F93A) TLID() uint32 { return 0x9b89f93a }
func (*ConstructorInputReportReasonCopyright_9B89F93A) TLName() string {
	return "inputReportReasonCopyright"
}
func (*ConstructorInputReportReasonCopyright_9B89F93A) isBoxedReportReason() {}
func NewConstructorInputReportReasonCopyright_9B89F93A() *ConstructorInputReportReasonCopyright_9B89F93A {
	return &ConstructorInputReportReasonCopyright_9B89F93A{}
}

type ConstructorInputReportReasonFake_F5DDD6E7 struct {
}

func (*ConstructorInputReportReasonFake_F5DDD6E7) TLID() uint32         { return 0xf5ddd6e7 }
func (*ConstructorInputReportReasonFake_F5DDD6E7) TLName() string       { return "inputReportReasonFake" }
func (*ConstructorInputReportReasonFake_F5DDD6E7) isBoxedReportReason() {}
func NewConstructorInputReportReasonFake_F5DDD6E7() *ConstructorInputReportReasonFake_F5DDD6E7 {
	return &ConstructorInputReportReasonFake_F5DDD6E7{}
}

type ConstructorInputReportReasonGeoIrrelevant_DBD4FEED struct {
}

func (*ConstructorInputReportReasonGeoIrrelevant_DBD4FEED) TLID() uint32 { return 0xdbd4feed }
func (*ConstructorInputReportReasonGeoIrrelevant_DBD4FEED) TLName() string {
	return "inputReportReasonGeoIrrelevant"
}
func (*ConstructorInputReportReasonGeoIrrelevant_DBD4FEED) isBoxedReportReason() {}
func NewConstructorInputReportReasonGeoIrrelevant_DBD4FEED() *ConstructorInputReportReasonGeoIrrelevant_DBD4FEED {
	return &ConstructorInputReportReasonGeoIrrelevant_DBD4FEED{}
}

type ConstructorInputReportReasonIllegalDrugs_0A8EB2BE struct {
}

func (*ConstructorInputReportReasonIllegalDrugs_0A8EB2BE) TLID() uint32 { return 0x0a8eb2be }
func (*ConstructorInputReportReasonIllegalDrugs_0A8EB2BE) TLName() string {
	return "inputReportReasonIllegalDrugs"
}
func (*ConstructorInputReportReasonIllegalDrugs_0A8EB2BE) isBoxedReportReason() {}
func NewConstructorInputReportReasonIllegalDrugs_0A8EB2BE() *ConstructorInputReportReasonIllegalDrugs_0A8EB2BE {
	return &ConstructorInputReportReasonIllegalDrugs_0A8EB2BE{}
}

type ConstructorInputReportReasonOther_C1E4A2B1 struct {
}

func (*ConstructorInputReportReasonOther_C1E4A2B1) TLID() uint32         { return 0xc1e4a2b1 }
func (*ConstructorInputReportReasonOther_C1E4A2B1) TLName() string       { return "inputReportReasonOther" }
func (*ConstructorInputReportReasonOther_C1E4A2B1) isBoxedReportReason() {}
func NewConstructorInputReportReasonOther_C1E4A2B1() *ConstructorInputReportReasonOther_C1E4A2B1 {
	return &ConstructorInputReportReasonOther_C1E4A2B1{}
}

type ConstructorInputReportReasonPersonalDetails_9EC7863D struct {
}

func (*ConstructorInputReportReasonPersonalDetails_9EC7863D) TLID() uint32 { return 0x9ec7863d }
func (*ConstructorInputReportReasonPersonalDetails_9EC7863D) TLName() string {
	return "inputReportReasonPersonalDetails"
}
func (*ConstructorInputReportReasonPersonalDetails_9EC7863D) isBoxedReportReason() {}
func NewConstructorInputReportReasonPersonalDetails_9EC7863D() *ConstructorInputReportReasonPersonalDetails_9EC7863D {
	return &ConstructorInputReportReasonPersonalDetails_9EC7863D{}
}

type ConstructorInputReportReasonPornography_2E59D922 struct {
}

func (*ConstructorInputReportReasonPornography_2E59D922) TLID() uint32 { return 0x2e59d922 }
func (*ConstructorInputReportReasonPornography_2E59D922) TLName() string {
	return "inputReportReasonPornography"
}
func (*ConstructorInputReportReasonPornography_2E59D922) isBoxedReportReason() {}
func NewConstructorInputReportReasonPornography_2E59D922() *ConstructorInputReportReasonPornography_2E59D922 {
	return &ConstructorInputReportReasonPornography_2E59D922{}
}

type ConstructorInputReportReasonSpam_58DBCAB8 struct {
}

func (*ConstructorInputReportReasonSpam_58DBCAB8) TLID() uint32         { return 0x58dbcab8 }
func (*ConstructorInputReportReasonSpam_58DBCAB8) TLName() string       { return "inputReportReasonSpam" }
func (*ConstructorInputReportReasonSpam_58DBCAB8) isBoxedReportReason() {}
func NewConstructorInputReportReasonSpam_58DBCAB8() *ConstructorInputReportReasonSpam_58DBCAB8 {
	return &ConstructorInputReportReasonSpam_58DBCAB8{}
}

type ConstructorInputReportReasonViolence_1E22C78D struct {
}

func (*ConstructorInputReportReasonViolence_1E22C78D) TLID() uint32 { return 0x1e22c78d }
func (*ConstructorInputReportReasonViolence_1E22C78D) TLName() string {
	return "inputReportReasonViolence"
}
func (*ConstructorInputReportReasonViolence_1E22C78D) isBoxedReportReason() {}
func NewConstructorInputReportReasonViolence_1E22C78D() *ConstructorInputReportReasonViolence_1E22C78D {
	return &ConstructorInputReportReasonViolence_1E22C78D{}
}

type ConstructorMessageActionBoostApply_CC02AA6D struct {
	FBoosts1 int32
}

func (*ConstructorMessageActionBoostApply_CC02AA6D) TLID() uint32          { return 0xcc02aa6d }
func (*ConstructorMessageActionBoostApply_CC02AA6D) TLName() string        { return "messageActionBoostApply" }
func (*ConstructorMessageActionBoostApply_CC02AA6D) isBoxedMessageAction() {}
func NewConstructorMessageActionBoostApply_CC02AA6D() *ConstructorMessageActionBoostApply_CC02AA6D {
	return &ConstructorMessageActionBoostApply_CC02AA6D{}
}

type ConstructorMessageActionChangeCommunity_5D20BAE8 struct {
	FFlags1       uint32
	FCommunityId2 *int64
}

func (*ConstructorMessageActionChangeCommunity_5D20BAE8) TLID() uint32 { return 0x5d20bae8 }
func (*ConstructorMessageActionChangeCommunity_5D20BAE8) TLName() string {
	return "messageActionChangeCommunity"
}
func (*ConstructorMessageActionChangeCommunity_5D20BAE8) isBoxedMessageAction() {}
func NewConstructorMessageActionChangeCommunity_5D20BAE8() *ConstructorMessageActionChangeCommunity_5D20BAE8 {
	return &ConstructorMessageActionChangeCommunity_5D20BAE8{}
}

type ConstructorMessageActionChangeCreator_E188503B struct {
	FNewCreatorId1 int64
}

func (*ConstructorMessageActionChangeCreator_E188503B) TLID() uint32 { return 0xe188503b }
func (*ConstructorMessageActionChangeCreator_E188503B) TLName() string {
	return "messageActionChangeCreator"
}
func (*ConstructorMessageActionChangeCreator_E188503B) isBoxedMessageAction() {}
func NewConstructorMessageActionChangeCreator_E188503B() *ConstructorMessageActionChangeCreator_E188503B {
	return &ConstructorMessageActionChangeCreator_E188503B{}
}

type ConstructorMessageActionChatJoinedViaCommunity_4A8BFE80 struct {
	FCommunityId1 int64
}

func (*ConstructorMessageActionChatJoinedViaCommunity_4A8BFE80) TLID() uint32 { return 0x4a8bfe80 }
func (*ConstructorMessageActionChatJoinedViaCommunity_4A8BFE80) TLName() string {
	return "messageActionChatJoinedViaCommunity"
}
func (*ConstructorMessageActionChatJoinedViaCommunity_4A8BFE80) isBoxedMessageAction() {}
func NewConstructorMessageActionChatJoinedViaCommunity_4A8BFE80() *ConstructorMessageActionChatJoinedViaCommunity_4A8BFE80 {
	return &ConstructorMessageActionChatJoinedViaCommunity_4A8BFE80{}
}

type ConstructorMessageActionConferenceCall_2FFE2F7A struct {
	FFlags1             uint32
	FMissed2            bool
	FActive3            bool
	FVideo4             bool
	FCallId5            int64
	FDuration6          *int32
	FOtherParticipants7 *[]core.Value
}

func (*ConstructorMessageActionConferenceCall_2FFE2F7A) TLID() uint32 { return 0x2ffe2f7a }
func (*ConstructorMessageActionConferenceCall_2FFE2F7A) TLName() string {
	return "messageActionConferenceCall"
}
func (*ConstructorMessageActionConferenceCall_2FFE2F7A) isBoxedMessageAction() {}
func NewConstructorMessageActionConferenceCall_2FFE2F7A() *ConstructorMessageActionConferenceCall_2FFE2F7A {
	return &ConstructorMessageActionConferenceCall_2FFE2F7A{}
}

type ConstructorMessageActionGiftStars_45D5B021 struct {
	FFlags1          uint32
	FCurrency2       core.String
	FAmount3         int64
	FStars4          int64
	FCryptoCurrency5 *core.String
	FCryptoAmount6   *int64
	FTransactionId7  *core.String
}

func (*ConstructorMessageActionGiftStars_45D5B021) TLID() uint32          { return 0x45d5b021 }
func (*ConstructorMessageActionGiftStars_45D5B021) TLName() string        { return "messageActionGiftStars" }
func (*ConstructorMessageActionGiftStars_45D5B021) isBoxedMessageAction() {}
func NewConstructorMessageActionGiftStars_45D5B021() *ConstructorMessageActionGiftStars_45D5B021 {
	return &ConstructorMessageActionGiftStars_45D5B021{}
}

type ConstructorMessageActionGiftTon_A8A3C699 struct {
	FFlags1          uint32
	FCurrency2       core.String
	FAmount3         int64
	FCryptoCurrency4 core.String
	FCryptoAmount5   int64
	FTransactionId6  *core.String
}

func (*ConstructorMessageActionGiftTon_A8A3C699) TLID() uint32          { return 0xa8a3c699 }
func (*ConstructorMessageActionGiftTon_A8A3C699) TLName() string        { return "messageActionGiftTon" }
func (*ConstructorMessageActionGiftTon_A8A3C699) isBoxedMessageAction() {}
func NewConstructorMessageActionGiftTon_A8A3C699() *ConstructorMessageActionGiftTon_A8A3C699 {
	return &ConstructorMessageActionGiftTon_A8A3C699{}
}

type ConstructorMessageActionGramTransfer_9329EA33 struct {
	FFlags1            uint32
	FCommentEncrypted2 bool
	FAmount3           int64
	FPeerAddress4      core.String
	FTransactionId5    core.String
	FComment6          *core.String
}

func (*ConstructorMessageActionGramTransfer_9329EA33) TLID() uint32 { return 0x9329ea33 }
func (*ConstructorMessageActionGramTransfer_9329EA33) TLName() string {
	return "messageActionGramTransfer"
}
func (*ConstructorMessageActionGramTransfer_9329EA33) isBoxedMessageAction() {}
func NewConstructorMessageActionGramTransfer_9329EA33() *ConstructorMessageActionGramTransfer_9329EA33 {
	return &ConstructorMessageActionGramTransfer_9329EA33{}
}

type ConstructorMessageActionManagedBotCreated_16605E3E struct {
	FBotId1 int64
}

func (*ConstructorMessageActionManagedBotCreated_16605E3E) TLID() uint32 { return 0x16605e3e }
func (*ConstructorMessageActionManagedBotCreated_16605E3E) TLName() string {
	return "messageActionManagedBotCreated"
}
func (*ConstructorMessageActionManagedBotCreated_16605E3E) isBoxedMessageAction() {}
func NewConstructorMessageActionManagedBotCreated_16605E3E() *ConstructorMessageActionManagedBotCreated_16605E3E {
	return &ConstructorMessageActionManagedBotCreated_16605E3E{}
}

type ConstructorMessageActionNewCreatorPending_B07ED085 struct {
	FNewCreatorId1 int64
}

func (*ConstructorMessageActionNewCreatorPending_B07ED085) TLID() uint32 { return 0xb07ed085 }
func (*ConstructorMessageActionNewCreatorPending_B07ED085) TLName() string {
	return "messageActionNewCreatorPending"
}
func (*ConstructorMessageActionNewCreatorPending_B07ED085) isBoxedMessageAction() {}
func NewConstructorMessageActionNewCreatorPending_B07ED085() *ConstructorMessageActionNewCreatorPending_B07ED085 {
	return &ConstructorMessageActionNewCreatorPending_B07ED085{}
}

type ConstructorMessageActionNoForwardsRequest_3E2793BA struct {
	FFlags1     uint32
	FExpired2   bool
	FPrevValue3 core.Value
	FNewValue4  core.Value
}

func (*ConstructorMessageActionNoForwardsRequest_3E2793BA) TLID() uint32 { return 0x3e2793ba }
func (*ConstructorMessageActionNoForwardsRequest_3E2793BA) TLName() string {
	return "messageActionNoForwardsRequest"
}
func (*ConstructorMessageActionNoForwardsRequest_3E2793BA) isBoxedMessageAction() {}
func NewConstructorMessageActionNoForwardsRequest_3E2793BA() *ConstructorMessageActionNoForwardsRequest_3E2793BA {
	return &ConstructorMessageActionNoForwardsRequest_3E2793BA{}
}

type ConstructorMessageActionNoForwardsToggle_BF7D6572 struct {
	FPrevValue1 core.Value
	FNewValue2  core.Value
}

func (*ConstructorMessageActionNoForwardsToggle_BF7D6572) TLID() uint32 { return 0xbf7d6572 }
func (*ConstructorMessageActionNoForwardsToggle_BF7D6572) TLName() string {
	return "messageActionNoForwardsToggle"
}
func (*ConstructorMessageActionNoForwardsToggle_BF7D6572) isBoxedMessageAction() {}
func NewConstructorMessageActionNoForwardsToggle_BF7D6572() *ConstructorMessageActionNoForwardsToggle_BF7D6572 {
	return &ConstructorMessageActionNoForwardsToggle_BF7D6572{}
}

type ConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6 struct {
}

func (*ConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6) TLID() uint32 { return 0xc1d2f1c6 }
func (*ConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6) TLName() string {
	return "messageActionNoPaidMessagesTokenUsed"
}
func (*ConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6) isBoxedMessageAction() {}
func NewConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6() *ConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6 {
	return &ConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6{}
}

type ConstructorMessageActionPaidMessagesPrice_84B88578 struct {
	FFlags1                    uint32
	FBroadcastMessagesAllowed2 bool
	FStars3                    int64
}

func (*ConstructorMessageActionPaidMessagesPrice_84B88578) TLID() uint32 { return 0x84b88578 }
func (*ConstructorMessageActionPaidMessagesPrice_84B88578) TLName() string {
	return "messageActionPaidMessagesPrice"
}
func (*ConstructorMessageActionPaidMessagesPrice_84B88578) isBoxedMessageAction() {}
func NewConstructorMessageActionPaidMessagesPrice_84B88578() *ConstructorMessageActionPaidMessagesPrice_84B88578 {
	return &ConstructorMessageActionPaidMessagesPrice_84B88578{}
}

type ConstructorMessageActionPaidMessagesRefunded_AC1F1FCD struct {
	FCount1 int32
	FStars2 int64
}

func (*ConstructorMessageActionPaidMessagesRefunded_AC1F1FCD) TLID() uint32 { return 0xac1f1fcd }
func (*ConstructorMessageActionPaidMessagesRefunded_AC1F1FCD) TLName() string {
	return "messageActionPaidMessagesRefunded"
}
func (*ConstructorMessageActionPaidMessagesRefunded_AC1F1FCD) isBoxedMessageAction() {}
func NewConstructorMessageActionPaidMessagesRefunded_AC1F1FCD() *ConstructorMessageActionPaidMessagesRefunded_AC1F1FCD {
	return &ConstructorMessageActionPaidMessagesRefunded_AC1F1FCD{}
}

type ConstructorMessageActionPaymentRefunded_41B3E202 struct {
	FFlags1       uint32
	FPeer2        core.Value
	FCurrency3    core.String
	FTotalAmount4 int64
	FPayload5     *core.Bytes
	FCharge6      core.Value
}

func (*ConstructorMessageActionPaymentRefunded_41B3E202) TLID() uint32 { return 0x41b3e202 }
func (*ConstructorMessageActionPaymentRefunded_41B3E202) TLName() string {
	return "messageActionPaymentRefunded"
}
func (*ConstructorMessageActionPaymentRefunded_41B3E202) isBoxedMessageAction() {}
func NewConstructorMessageActionPaymentRefunded_41B3E202() *ConstructorMessageActionPaymentRefunded_41B3E202 {
	return &ConstructorMessageActionPaymentRefunded_41B3E202{}
}

type ConstructorMessageActionPollAppendAnswer_9DA1CD6C struct {
	FAnswer1 core.Value
}

func (*ConstructorMessageActionPollAppendAnswer_9DA1CD6C) TLID() uint32 { return 0x9da1cd6c }
func (*ConstructorMessageActionPollAppendAnswer_9DA1CD6C) TLName() string {
	return "messageActionPollAppendAnswer"
}
func (*ConstructorMessageActionPollAppendAnswer_9DA1CD6C) isBoxedMessageAction() {}
func NewConstructorMessageActionPollAppendAnswer_9DA1CD6C() *ConstructorMessageActionPollAppendAnswer_9DA1CD6C {
	return &ConstructorMessageActionPollAppendAnswer_9DA1CD6C{}
}

type ConstructorMessageActionPollDeleteAnswer_399674DC struct {
	FAnswer1 core.Value
}

func (*ConstructorMessageActionPollDeleteAnswer_399674DC) TLID() uint32 { return 0x399674dc }
func (*ConstructorMessageActionPollDeleteAnswer_399674DC) TLName() string {
	return "messageActionPollDeleteAnswer"
}
func (*ConstructorMessageActionPollDeleteAnswer_399674DC) isBoxedMessageAction() {}
func NewConstructorMessageActionPollDeleteAnswer_399674DC() *ConstructorMessageActionPollDeleteAnswer_399674DC {
	return &ConstructorMessageActionPollDeleteAnswer_399674DC{}
}

type ConstructorMessageActionPrizeStars_B00C47A2 struct {
	FFlags1         uint32
	FUnclaimed2     bool
	FStars3         int64
	FTransactionId4 core.String
	FBoostPeer5     core.Value
	FGiveawayMsgId6 int32
}

func (*ConstructorMessageActionPrizeStars_B00C47A2) TLID() uint32          { return 0xb00c47a2 }
func (*ConstructorMessageActionPrizeStars_B00C47A2) TLName() string        { return "messageActionPrizeStars" }
func (*ConstructorMessageActionPrizeStars_B00C47A2) isBoxedMessageAction() {}
func NewConstructorMessageActionPrizeStars_B00C47A2() *ConstructorMessageActionPrizeStars_B00C47A2 {
	return &ConstructorMessageActionPrizeStars_B00C47A2{}
}

type ConstructorMessageActionRequestedPeerSentMe_93B31848 struct {
	FButtonId1 int32
	FPeers2    []core.Value
}

func (*ConstructorMessageActionRequestedPeerSentMe_93B31848) TLID() uint32 { return 0x93b31848 }
func (*ConstructorMessageActionRequestedPeerSentMe_93B31848) TLName() string {
	return "messageActionRequestedPeerSentMe"
}
func (*ConstructorMessageActionRequestedPeerSentMe_93B31848) isBoxedMessageAction() {}
func NewConstructorMessageActionRequestedPeerSentMe_93B31848() *ConstructorMessageActionRequestedPeerSentMe_93B31848 {
	return &ConstructorMessageActionRequestedPeerSentMe_93B31848{}
}

type ConstructorMessageActionStarGift_EA2C31D3 struct {
	FFlags1               uint32
	FNameHidden2          bool
	FSaved3               bool
	FConverted4           bool
	FUpgraded5            bool
	FRefunded6            bool
	FCanUpgrade7          bool
	FPrepaidUpgrade8      bool
	FUpgradeSeparate9     bool
	FAuctionAcquired10    bool
	FGift11               core.Value
	FMessage12            core.Value
	FConvertStars13       *int64
	FUpgradeMsgId14       *int32
	FUpgradeStars15       *int64
	FFromId16             core.Value
	FPeer17               core.Value
	FSavedId18            *int64
	FPrepaidUpgradeHash19 *core.String
	FGiftMsgId20          *int32
	FToId21               core.Value
	FGiftNum22            *int32
}

func (*ConstructorMessageActionStarGift_EA2C31D3) TLID() uint32          { return 0xea2c31d3 }
func (*ConstructorMessageActionStarGift_EA2C31D3) TLName() string        { return "messageActionStarGift" }
func (*ConstructorMessageActionStarGift_EA2C31D3) isBoxedMessageAction() {}
func NewConstructorMessageActionStarGift_EA2C31D3() *ConstructorMessageActionStarGift_EA2C31D3 {
	return &ConstructorMessageActionStarGift_EA2C31D3{}
}

type ConstructorMessageActionStarGiftPurchaseOffer_774278D4 struct {
	FFlags1     uint32
	FAccepted2  bool
	FDeclined3  bool
	FGift4      core.Value
	FPrice5     core.Value
	FExpiresAt6 int32
}

func (*ConstructorMessageActionStarGiftPurchaseOffer_774278D4) TLID() uint32 { return 0x774278d4 }
func (*ConstructorMessageActionStarGiftPurchaseOffer_774278D4) TLName() string {
	return "messageActionStarGiftPurchaseOffer"
}
func (*ConstructorMessageActionStarGiftPurchaseOffer_774278D4) isBoxedMessageAction() {}
func NewConstructorMessageActionStarGiftPurchaseOffer_774278D4() *ConstructorMessageActionStarGiftPurchaseOffer_774278D4 {
	return &ConstructorMessageActionStarGiftPurchaseOffer_774278D4{}
}

type ConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B struct {
	FFlags1   uint32
	FExpired2 bool
	FGift3    core.Value
	FPrice4   core.Value
}

func (*ConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B) TLID() uint32 {
	return 0x73ada76b
}
func (*ConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B) TLName() string {
	return "messageActionStarGiftPurchaseOfferDeclined"
}
func (*ConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B) isBoxedMessageAction() {}
func NewConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B() *ConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B {
	return &ConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B{}
}

type ConstructorMessageActionStarGiftUnique_7E1C1187 struct {
	FFlags1                     uint32
	FUpgrade2                   bool
	FTransferred3               bool
	FSaved4                     bool
	FRefunded5                  bool
	FPrepaidUpgrade6            bool
	FAssigned7                  bool
	FFromOffer8                 bool
	FCraft9                     bool
	FNameHidden10               bool
	FGift11                     core.Value
	FCanExportAt12              *int32
	FTransferStars13            *int64
	FFromId14                   core.Value
	FPeer15                     core.Value
	FSavedId16                  *int64
	FResaleAmount17             core.Value
	FCanTransferAt18            *int32
	FCanResellAt19              *int32
	FDropOriginalDetailsStars20 *int64
	FCanCraftAt21               *int32
	FMessage22                  core.Value
}

func (*ConstructorMessageActionStarGiftUnique_7E1C1187) TLID() uint32 { return 0x7e1c1187 }
func (*ConstructorMessageActionStarGiftUnique_7E1C1187) TLName() string {
	return "messageActionStarGiftUnique"
}
func (*ConstructorMessageActionStarGiftUnique_7E1C1187) isBoxedMessageAction() {}
func NewConstructorMessageActionStarGiftUnique_7E1C1187() *ConstructorMessageActionStarGiftUnique_7E1C1187 {
	return &ConstructorMessageActionStarGiftUnique_7E1C1187{}
}

type ConstructorMessageActionSuggestBirthday_2C8F2A25 struct {
	FBirthday1 core.Value
}

func (*ConstructorMessageActionSuggestBirthday_2C8F2A25) TLID() uint32 { return 0x2c8f2a25 }
func (*ConstructorMessageActionSuggestBirthday_2C8F2A25) TLName() string {
	return "messageActionSuggestBirthday"
}
func (*ConstructorMessageActionSuggestBirthday_2C8F2A25) isBoxedMessageAction() {}
func NewConstructorMessageActionSuggestBirthday_2C8F2A25() *ConstructorMessageActionSuggestBirthday_2C8F2A25 {
	return &ConstructorMessageActionSuggestBirthday_2C8F2A25{}
}

type ConstructorMessageActionSuggestedPostApproval_EE7A1596 struct {
	FFlags1         uint32
	FRejected2      bool
	FBalanceTooLow3 bool
	FRejectComment4 *core.String
	FScheduleDate5  *int32
	FPrice6         core.Value
}

func (*ConstructorMessageActionSuggestedPostApproval_EE7A1596) TLID() uint32 { return 0xee7a1596 }
func (*ConstructorMessageActionSuggestedPostApproval_EE7A1596) TLName() string {
	return "messageActionSuggestedPostApproval"
}
func (*ConstructorMessageActionSuggestedPostApproval_EE7A1596) isBoxedMessageAction() {}
func NewConstructorMessageActionSuggestedPostApproval_EE7A1596() *ConstructorMessageActionSuggestedPostApproval_EE7A1596 {
	return &ConstructorMessageActionSuggestedPostApproval_EE7A1596{}
}

type ConstructorMessageActionSuggestedPostRefund_69F916F8 struct {
	FFlags1          uint32
	FPayerInitiated2 bool
}

func (*ConstructorMessageActionSuggestedPostRefund_69F916F8) TLID() uint32 { return 0x69f916f8 }
func (*ConstructorMessageActionSuggestedPostRefund_69F916F8) TLName() string {
	return "messageActionSuggestedPostRefund"
}
func (*ConstructorMessageActionSuggestedPostRefund_69F916F8) isBoxedMessageAction() {}
func NewConstructorMessageActionSuggestedPostRefund_69F916F8() *ConstructorMessageActionSuggestedPostRefund_69F916F8 {
	return &ConstructorMessageActionSuggestedPostRefund_69F916F8{}
}

type ConstructorMessageActionSuggestedPostSuccess_95DDCF69 struct {
	FPrice1 core.Value
}

func (*ConstructorMessageActionSuggestedPostSuccess_95DDCF69) TLID() uint32 { return 0x95ddcf69 }
func (*ConstructorMessageActionSuggestedPostSuccess_95DDCF69) TLName() string {
	return "messageActionSuggestedPostSuccess"
}
func (*ConstructorMessageActionSuggestedPostSuccess_95DDCF69) isBoxedMessageAction() {}
func NewConstructorMessageActionSuggestedPostSuccess_95DDCF69() *ConstructorMessageActionSuggestedPostSuccess_95DDCF69 {
	return &ConstructorMessageActionSuggestedPostSuccess_95DDCF69{}
}

type ConstructorMessageActionTodoAppendTasks_C7EDBC83 struct {
	FList1 []core.Value
}

func (*ConstructorMessageActionTodoAppendTasks_C7EDBC83) TLID() uint32 { return 0xc7edbc83 }
func (*ConstructorMessageActionTodoAppendTasks_C7EDBC83) TLName() string {
	return "messageActionTodoAppendTasks"
}
func (*ConstructorMessageActionTodoAppendTasks_C7EDBC83) isBoxedMessageAction() {}
func NewConstructorMessageActionTodoAppendTasks_C7EDBC83() *ConstructorMessageActionTodoAppendTasks_C7EDBC83 {
	return &ConstructorMessageActionTodoAppendTasks_C7EDBC83{}
}

type ConstructorMessageActionTodoCompletions_CC7C5C89 struct {
	FCompleted1   []int32
	FIncompleted2 []int32
}

func (*ConstructorMessageActionTodoCompletions_CC7C5C89) TLID() uint32 { return 0xcc7c5c89 }
func (*ConstructorMessageActionTodoCompletions_CC7C5C89) TLName() string {
	return "messageActionTodoCompletions"
}
func (*ConstructorMessageActionTodoCompletions_CC7C5C89) isBoxedMessageAction() {}
func NewConstructorMessageActionTodoCompletions_CC7C5C89() *ConstructorMessageActionTodoCompletions_CC7C5C89 {
	return &ConstructorMessageActionTodoCompletions_CC7C5C89{}
}

type ConstructorMessageActionWalletTonConnectRequest_69B8C4BF struct {
	FFlags1     uint32
	FAccepted2  bool
	FDeclined3  bool
	FSessionId4 int64
	FExpires5   int32
	FTopic6     *core.String
	FTraceId7   *core.String
	FDappName8  *core.String
}

func (*ConstructorMessageActionWalletTonConnectRequest_69B8C4BF) TLID() uint32 { return 0x69b8c4bf }
func (*ConstructorMessageActionWalletTonConnectRequest_69B8C4BF) TLName() string {
	return "messageActionWalletTonConnectRequest"
}
func (*ConstructorMessageActionWalletTonConnectRequest_69B8C4BF) isBoxedMessageAction() {}
func NewConstructorMessageActionWalletTonConnectRequest_69B8C4BF() *ConstructorMessageActionWalletTonConnectRequest_69B8C4BF {
	return &ConstructorMessageActionWalletTonConnectRequest_69B8C4BF{}
}

type ConstructorPeerNotifySettings_99622C0C struct {
	FFlags1                uint32
	FShowPreviews2         core.Value
	FSilent3               core.Value
	FMuteUntil4            *int32
	FIosSound5             core.Value
	FAndroidSound6         core.Value
	FOtherSound7           core.Value
	FStoriesMuted8         core.Value
	FStoriesHideSender9    core.Value
	FStoriesIosSound10     core.Value
	FStoriesAndroidSound11 core.Value
	FStoriesOtherSound12   core.Value
}

func (*ConstructorPeerNotifySettings_99622C0C) TLID() uint32               { return 0x99622c0c }
func (*ConstructorPeerNotifySettings_99622C0C) TLName() string             { return "peerNotifySettings" }
func (*ConstructorPeerNotifySettings_99622C0C) isBoxedPeerNotifySettings() {}
func NewConstructorPeerNotifySettings_99622C0C() *ConstructorPeerNotifySettings_99622C0C {
	return &ConstructorPeerNotifySettings_99622C0C{}
}

type ConstructorPeerSettings_F47741F7 struct {
	FFlags1                   uint32
	FReportSpam2              bool
	FAddContact3              bool
	FBlockContact4            bool
	FShareContact5            bool
	FNeedContactsException6   bool
	FReportGeo7               bool
	FAutoarchived8            bool
	FInviteMembers9           bool
	FRequestChatBroadcast10   bool
	FBusinessBotPaused11      bool
	FBusinessBotCanReply12    bool
	FGeoDistance13            *int32
	FRequestChatTitle14       *core.String
	FRequestChatDate15        *int32
	FBusinessBotId16          *int64
	FBusinessBotManageUrl17   *core.String
	FChargePaidMessageStars18 *int64
	FRegistrationMonth19      *core.String
	FPhoneCountry20           *core.String
	FNameChangeDate21         *int32
	FPhotoChangeDate22        *int32
}

func (*ConstructorPeerSettings_F47741F7) TLID() uint32         { return 0xf47741f7 }
func (*ConstructorPeerSettings_F47741F7) TLName() string       { return "peerSettings" }
func (*ConstructorPeerSettings_F47741F7) isBoxedPeerSettings() {}
func NewConstructorPeerSettings_F47741F7() *ConstructorPeerSettings_F47741F7 {
	return &ConstructorPeerSettings_F47741F7{}
}

type ConstructorPhoto_FB197A65 struct {
	FFlags1         uint32
	FHasStickers2   bool
	FId3            int64
	FAccessHash4    int64
	FFileReference5 core.Bytes
	FDate6          int32
	FSizes7         []core.Value
	FVideoSizes8    *[]core.Value
	FDcId9          int32
}

func (*ConstructorPhoto_FB197A65) TLID() uint32                { return 0xfb197a65 }
func (*ConstructorPhoto_FB197A65) TLName() string              { return "photo" }
func (*ConstructorPhoto_FB197A65) isBoxedPhoto()               {}
func NewConstructorPhoto_FB197A65() *ConstructorPhoto_FB197A65 { return &ConstructorPhoto_FB197A65{} }

type ConstructorPhotoCachedSize_021E1AD6 struct {
	FType1  core.String
	FW2     int32
	FH3     int32
	FBytes4 core.Bytes
}

func (*ConstructorPhotoCachedSize_021E1AD6) TLID() uint32      { return 0x021e1ad6 }
func (*ConstructorPhotoCachedSize_021E1AD6) TLName() string    { return "photoCachedSize" }
func (*ConstructorPhotoCachedSize_021E1AD6) isBoxedPhotoSize() {}
func NewConstructorPhotoCachedSize_021E1AD6() *ConstructorPhotoCachedSize_021E1AD6 {
	return &ConstructorPhotoCachedSize_021E1AD6{}
}

type ConstructorPhotoEmpty_2331B22D struct {
	FId1 int64
}

func (*ConstructorPhotoEmpty_2331B22D) TLID() uint32   { return 0x2331b22d }
func (*ConstructorPhotoEmpty_2331B22D) TLName() string { return "photoEmpty" }
func (*ConstructorPhotoEmpty_2331B22D) isBoxedPhoto()  {}
func NewConstructorPhotoEmpty_2331B22D() *ConstructorPhotoEmpty_2331B22D {
	return &ConstructorPhotoEmpty_2331B22D{}
}

type ConstructorPhotoPathSize_D8214D41 struct {
	FType1  core.String
	FBytes2 core.Bytes
}

func (*ConstructorPhotoPathSize_D8214D41) TLID() uint32      { return 0xd8214d41 }
func (*ConstructorPhotoPathSize_D8214D41) TLName() string    { return "photoPathSize" }
func (*ConstructorPhotoPathSize_D8214D41) isBoxedPhotoSize() {}
func NewConstructorPhotoPathSize_D8214D41() *ConstructorPhotoPathSize_D8214D41 {
	return &ConstructorPhotoPathSize_D8214D41{}
}

type ConstructorPhotoSize_75C78E60 struct {
	FType1 core.String
	FW2    int32
	FH3    int32
	FSize4 int32
}

func (*ConstructorPhotoSize_75C78E60) TLID() uint32      { return 0x75c78e60 }
func (*ConstructorPhotoSize_75C78E60) TLName() string    { return "photoSize" }
func (*ConstructorPhotoSize_75C78E60) isBoxedPhotoSize() {}
func NewConstructorPhotoSize_75C78E60() *ConstructorPhotoSize_75C78E60 {
	return &ConstructorPhotoSize_75C78E60{}
}

type ConstructorPhotoSizeEmpty_0E17E23C struct {
	FType1 core.String
}

func (*ConstructorPhotoSizeEmpty_0E17E23C) TLID() uint32      { return 0x0e17e23c }
func (*ConstructorPhotoSizeEmpty_0E17E23C) TLName() string    { return "photoSizeEmpty" }
func (*ConstructorPhotoSizeEmpty_0E17E23C) isBoxedPhotoSize() {}
func NewConstructorPhotoSizeEmpty_0E17E23C() *ConstructorPhotoSizeEmpty_0E17E23C {
	return &ConstructorPhotoSizeEmpty_0E17E23C{}
}

type ConstructorPhotoSizeProgressive_FA3EFB95 struct {
	FType1  core.String
	FW2     int32
	FH3     int32
	FSizes4 []int32
}

func (*ConstructorPhotoSizeProgressive_FA3EFB95) TLID() uint32      { return 0xfa3efb95 }
func (*ConstructorPhotoSizeProgressive_FA3EFB95) TLName() string    { return "photoSizeProgressive" }
func (*ConstructorPhotoSizeProgressive_FA3EFB95) isBoxedPhotoSize() {}
func NewConstructorPhotoSizeProgressive_FA3EFB95() *ConstructorPhotoSizeProgressive_FA3EFB95 {
	return &ConstructorPhotoSizeProgressive_FA3EFB95{}
}

type ConstructorPhotoStrippedSize_E0B0BC2E struct {
	FType1  core.String
	FBytes2 core.Bytes
}

func (*ConstructorPhotoStrippedSize_E0B0BC2E) TLID() uint32      { return 0xe0b0bc2e }
func (*ConstructorPhotoStrippedSize_E0B0BC2E) TLName() string    { return "photoStrippedSize" }
func (*ConstructorPhotoStrippedSize_E0B0BC2E) isBoxedPhotoSize() {}
func NewConstructorPhotoStrippedSize_E0B0BC2E() *ConstructorPhotoStrippedSize_E0B0BC2E {
	return &ConstructorPhotoStrippedSize_E0B0BC2E{}
}

type ConstructorUpdateBotCallbackQuery_B9CFC48D struct {
	FFlags1         uint32
	FQueryId2       int64
	FUserId3        int64
	FPeer4          core.Value
	FMsgId5         int32
	FChatInstance6  int64
	FData7          *core.Bytes
	FGameShortName8 *core.String
}

func (*ConstructorUpdateBotCallbackQuery_B9CFC48D) TLID() uint32   { return 0xb9cfc48d }
func (*ConstructorUpdateBotCallbackQuery_B9CFC48D) TLName() string { return "updateBotCallbackQuery" }
func (*ConstructorUpdateBotCallbackQuery_B9CFC48D) isBoxedUpdate() {}
func NewConstructorUpdateBotCallbackQuery_B9CFC48D() *ConstructorUpdateBotCallbackQuery_B9CFC48D {
	return &ConstructorUpdateBotCallbackQuery_B9CFC48D{}
}

type ConstructorUpdateBotInlineQuery_496F379C struct {
	FFlags1    uint32
	FQueryId2  int64
	FUserId3   int64
	FQuery4    core.String
	FGeo5      core.Value
	FPeerType6 core.Value
	FOffset7   core.String
}

func (*ConstructorUpdateBotInlineQuery_496F379C) TLID() uint32   { return 0x496f379c }
func (*ConstructorUpdateBotInlineQuery_496F379C) TLName() string { return "updateBotInlineQuery" }
func (*ConstructorUpdateBotInlineQuery_496F379C) isBoxedUpdate() {}
func NewConstructorUpdateBotInlineQuery_496F379C() *ConstructorUpdateBotInlineQuery_496F379C {
	return &ConstructorUpdateBotInlineQuery_496F379C{}
}

type ConstructorUpdateBotInlineSend_12F12A07 struct {
	FFlags1  uint32
	FUserId2 int64
	FQuery3  core.String
	FGeo4    core.Value
	FId5     core.String
	FMsgId6  core.Value
}

func (*ConstructorUpdateBotInlineSend_12F12A07) TLID() uint32   { return 0x12f12a07 }
func (*ConstructorUpdateBotInlineSend_12F12A07) TLName() string { return "updateBotInlineSend" }
func (*ConstructorUpdateBotInlineSend_12F12A07) isBoxedUpdate() {}
func NewConstructorUpdateBotInlineSend_12F12A07() *ConstructorUpdateBotInlineSend_12F12A07 {
	return &ConstructorUpdateBotInlineSend_12F12A07{}
}

type ConstructorUpdateBotPrecheckoutQuery_8CAA9A96 struct {
	FFlags1            uint32
	FQueryId2          int64
	FUserId3           int64
	FPayload4          core.Bytes
	FInfo5             core.Value
	FShippingOptionId6 *core.String
	FCurrency7         core.String
	FTotalAmount8      int64
}

func (*ConstructorUpdateBotPrecheckoutQuery_8CAA9A96) TLID() uint32 { return 0x8caa9a96 }
func (*ConstructorUpdateBotPrecheckoutQuery_8CAA9A96) TLName() string {
	return "updateBotPrecheckoutQuery"
}
func (*ConstructorUpdateBotPrecheckoutQuery_8CAA9A96) isBoxedUpdate() {}
func NewConstructorUpdateBotPrecheckoutQuery_8CAA9A96() *ConstructorUpdateBotPrecheckoutQuery_8CAA9A96 {
	return &ConstructorUpdateBotPrecheckoutQuery_8CAA9A96{}
}

type ConstructorUpdateBotShippingQuery_B5AEFD7D struct {
	FQueryId1         int64
	FUserId2          int64
	FPayload3         core.Bytes
	FShippingAddress4 core.Value
}

func (*ConstructorUpdateBotShippingQuery_B5AEFD7D) TLID() uint32   { return 0xb5aefd7d }
func (*ConstructorUpdateBotShippingQuery_B5AEFD7D) TLName() string { return "updateBotShippingQuery" }
func (*ConstructorUpdateBotShippingQuery_B5AEFD7D) isBoxedUpdate() {}
func NewConstructorUpdateBotShippingQuery_B5AEFD7D() *ConstructorUpdateBotShippingQuery_B5AEFD7D {
	return &ConstructorUpdateBotShippingQuery_B5AEFD7D{}
}

type ConstructorUpdateBotWebhookJSON_8317C0C3 struct {
	FData1 core.Value
}

func (*ConstructorUpdateBotWebhookJSON_8317C0C3) TLID() uint32   { return 0x8317c0c3 }
func (*ConstructorUpdateBotWebhookJSON_8317C0C3) TLName() string { return "updateBotWebhookJSON" }
func (*ConstructorUpdateBotWebhookJSON_8317C0C3) isBoxedUpdate() {}
func NewConstructorUpdateBotWebhookJSON_8317C0C3() *ConstructorUpdateBotWebhookJSON_8317C0C3 {
	return &ConstructorUpdateBotWebhookJSON_8317C0C3{}
}

type ConstructorUpdateBotWebhookJSONQuery_9B9240A6 struct {
	FQueryId1 int64
	FData2    core.Value
	FTimeout3 int32
}

func (*ConstructorUpdateBotWebhookJSONQuery_9B9240A6) TLID() uint32 { return 0x9b9240a6 }
func (*ConstructorUpdateBotWebhookJSONQuery_9B9240A6) TLName() string {
	return "updateBotWebhookJSONQuery"
}
func (*ConstructorUpdateBotWebhookJSONQuery_9B9240A6) isBoxedUpdate() {}
func NewConstructorUpdateBotWebhookJSONQuery_9B9240A6() *ConstructorUpdateBotWebhookJSONQuery_9B9240A6 {
	return &ConstructorUpdateBotWebhookJSONQuery_9B9240A6{}
}

type ConstructorUpdateChannel_635B4C09 struct {
	FChannelId1 int64
}

func (*ConstructorUpdateChannel_635B4C09) TLID() uint32   { return 0x635b4c09 }
func (*ConstructorUpdateChannel_635B4C09) TLName() string { return "updateChannel" }
func (*ConstructorUpdateChannel_635B4C09) isBoxedUpdate() {}
func NewConstructorUpdateChannel_635B4C09() *ConstructorUpdateChannel_635B4C09 {
	return &ConstructorUpdateChannel_635B4C09{}
}

type ConstructorUpdateChannelAvailableMessages_B23FC698 struct {
	FChannelId1      int64
	FAvailableMinId2 int32
}

func (*ConstructorUpdateChannelAvailableMessages_B23FC698) TLID() uint32 { return 0xb23fc698 }
func (*ConstructorUpdateChannelAvailableMessages_B23FC698) TLName() string {
	return "updateChannelAvailableMessages"
}
func (*ConstructorUpdateChannelAvailableMessages_B23FC698) isBoxedUpdate() {}
func NewConstructorUpdateChannelAvailableMessages_B23FC698() *ConstructorUpdateChannelAvailableMessages_B23FC698 {
	return &ConstructorUpdateChannelAvailableMessages_B23FC698{}
}

type ConstructorUpdateChannelMessageViews_F226AC08 struct {
	FChannelId1 int64
	FId2        int32
	FViews3     int32
}

func (*ConstructorUpdateChannelMessageViews_F226AC08) TLID() uint32 { return 0xf226ac08 }
func (*ConstructorUpdateChannelMessageViews_F226AC08) TLName() string {
	return "updateChannelMessageViews"
}
func (*ConstructorUpdateChannelMessageViews_F226AC08) isBoxedUpdate() {}
func NewConstructorUpdateChannelMessageViews_F226AC08() *ConstructorUpdateChannelMessageViews_F226AC08 {
	return &ConstructorUpdateChannelMessageViews_F226AC08{}
}

type ConstructorUpdateChannelReadMessagesContents_25F324F7 struct {
	FFlags1       uint32
	FChannelId2   int64
	FTopMsgId3    *int32
	FSavedPeerId4 core.Value
	FMessages5    []int32
}

func (*ConstructorUpdateChannelReadMessagesContents_25F324F7) TLID() uint32 { return 0x25f324f7 }
func (*ConstructorUpdateChannelReadMessagesContents_25F324F7) TLName() string {
	return "updateChannelReadMessagesContents"
}
func (*ConstructorUpdateChannelReadMessagesContents_25F324F7) isBoxedUpdate() {}
func NewConstructorUpdateChannelReadMessagesContents_25F324F7() *ConstructorUpdateChannelReadMessagesContents_25F324F7 {
	return &ConstructorUpdateChannelReadMessagesContents_25F324F7{}
}

type ConstructorUpdateChannelTooLong_108D941F struct {
	FFlags1     uint32
	FChannelId2 int64
	FPts3       *int32
}

func (*ConstructorUpdateChannelTooLong_108D941F) TLID() uint32   { return 0x108d941f }
func (*ConstructorUpdateChannelTooLong_108D941F) TLName() string { return "updateChannelTooLong" }
func (*ConstructorUpdateChannelTooLong_108D941F) isBoxedUpdate() {}
func NewConstructorUpdateChannelTooLong_108D941F() *ConstructorUpdateChannelTooLong_108D941F {
	return &ConstructorUpdateChannelTooLong_108D941F{}
}

type ConstructorUpdateChannelWebPage_2F2BA99F struct {
	FChannelId1 int64
	FWebpage2   core.Value
	FPts3       int32
	FPtsCount4  int32
}

func (*ConstructorUpdateChannelWebPage_2F2BA99F) TLID() uint32   { return 0x2f2ba99f }
func (*ConstructorUpdateChannelWebPage_2F2BA99F) TLName() string { return "updateChannelWebPage" }
func (*ConstructorUpdateChannelWebPage_2F2BA99F) isBoxedUpdate() {}
func NewConstructorUpdateChannelWebPage_2F2BA99F() *ConstructorUpdateChannelWebPage_2F2BA99F {
	return &ConstructorUpdateChannelWebPage_2F2BA99F{}
}

type ConstructorUpdateChatDefaultBannedRights_54C01850 struct {
	FPeer1                core.Value
	FDefaultBannedRights2 core.Value
	FVersion3             int32
}

func (*ConstructorUpdateChatDefaultBannedRights_54C01850) TLID() uint32 { return 0x54c01850 }
func (*ConstructorUpdateChatDefaultBannedRights_54C01850) TLName() string {
	return "updateChatDefaultBannedRights"
}
func (*ConstructorUpdateChatDefaultBannedRights_54C01850) isBoxedUpdate() {}
func NewConstructorUpdateChatDefaultBannedRights_54C01850() *ConstructorUpdateChatDefaultBannedRights_54C01850 {
	return &ConstructorUpdateChatDefaultBannedRights_54C01850{}
}

type ConstructorUpdateChatParticipantAdd_3DDA5451 struct {
	FChatId1    int64
	FUserId2    int64
	FInviterId3 int64
	FDate4      int32
	FVersion5   int32
}

func (*ConstructorUpdateChatParticipantAdd_3DDA5451) TLID() uint32 { return 0x3dda5451 }
func (*ConstructorUpdateChatParticipantAdd_3DDA5451) TLName() string {
	return "updateChatParticipantAdd"
}
func (*ConstructorUpdateChatParticipantAdd_3DDA5451) isBoxedUpdate() {}
func NewConstructorUpdateChatParticipantAdd_3DDA5451() *ConstructorUpdateChatParticipantAdd_3DDA5451 {
	return &ConstructorUpdateChatParticipantAdd_3DDA5451{}
}

type ConstructorUpdateChatParticipantAdmin_D7CA61A2 struct {
	FChatId1  int64
	FUserId2  int64
	FIsAdmin3 core.Value
	FVersion4 int32
}

func (*ConstructorUpdateChatParticipantAdmin_D7CA61A2) TLID() uint32 { return 0xd7ca61a2 }
func (*ConstructorUpdateChatParticipantAdmin_D7CA61A2) TLName() string {
	return "updateChatParticipantAdmin"
}
func (*ConstructorUpdateChatParticipantAdmin_D7CA61A2) isBoxedUpdate() {}
func NewConstructorUpdateChatParticipantAdmin_D7CA61A2() *ConstructorUpdateChatParticipantAdmin_D7CA61A2 {
	return &ConstructorUpdateChatParticipantAdmin_D7CA61A2{}
}

type ConstructorUpdateChatParticipantDelete_E32F3D77 struct {
	FChatId1  int64
	FUserId2  int64
	FVersion3 int32
}

func (*ConstructorUpdateChatParticipantDelete_E32F3D77) TLID() uint32 { return 0xe32f3d77 }
func (*ConstructorUpdateChatParticipantDelete_E32F3D77) TLName() string {
	return "updateChatParticipantDelete"
}
func (*ConstructorUpdateChatParticipantDelete_E32F3D77) isBoxedUpdate() {}
func NewConstructorUpdateChatParticipantDelete_E32F3D77() *ConstructorUpdateChatParticipantDelete_E32F3D77 {
	return &ConstructorUpdateChatParticipantDelete_E32F3D77{}
}

type ConstructorUpdateChatParticipants_07761198 struct {
	FParticipants1 core.Value
}

func (*ConstructorUpdateChatParticipants_07761198) TLID() uint32   { return 0x07761198 }
func (*ConstructorUpdateChatParticipants_07761198) TLName() string { return "updateChatParticipants" }
func (*ConstructorUpdateChatParticipants_07761198) isBoxedUpdate() {}
func NewConstructorUpdateChatParticipants_07761198() *ConstructorUpdateChatParticipants_07761198 {
	return &ConstructorUpdateChatParticipants_07761198{}
}

type ConstructorUpdateChatUserTyping_83487AF0 struct {
	FChatId1 int64
	FFromId2 core.Value
	FAction3 core.Value
}

func (*ConstructorUpdateChatUserTyping_83487AF0) TLID() uint32   { return 0x83487af0 }
func (*ConstructorUpdateChatUserTyping_83487AF0) TLName() string { return "updateChatUserTyping" }
func (*ConstructorUpdateChatUserTyping_83487AF0) isBoxedUpdate() {}
func NewConstructorUpdateChatUserTyping_83487AF0() *ConstructorUpdateChatUserTyping_83487AF0 {
	return &ConstructorUpdateChatUserTyping_83487AF0{}
}

type ConstructorUpdateConfig_A229DD06 struct {
}

func (*ConstructorUpdateConfig_A229DD06) TLID() uint32   { return 0xa229dd06 }
func (*ConstructorUpdateConfig_A229DD06) TLName() string { return "updateConfig" }
func (*ConstructorUpdateConfig_A229DD06) isBoxedUpdate() {}
func NewConstructorUpdateConfig_A229DD06() *ConstructorUpdateConfig_A229DD06 {
	return &ConstructorUpdateConfig_A229DD06{}
}

type ConstructorUpdateContactsReset_7084A7BE struct {
}

func (*ConstructorUpdateContactsReset_7084A7BE) TLID() uint32   { return 0x7084a7be }
func (*ConstructorUpdateContactsReset_7084A7BE) TLName() string { return "updateContactsReset" }
func (*ConstructorUpdateContactsReset_7084A7BE) isBoxedUpdate() {}
func NewConstructorUpdateContactsReset_7084A7BE() *ConstructorUpdateContactsReset_7084A7BE {
	return &ConstructorUpdateContactsReset_7084A7BE{}
}

type ConstructorUpdateDcOptions_8E5E9873 struct {
	FDcOptions1 []core.Value
}

func (*ConstructorUpdateDcOptions_8E5E9873) TLID() uint32   { return 0x8e5e9873 }
func (*ConstructorUpdateDcOptions_8E5E9873) TLName() string { return "updateDcOptions" }
func (*ConstructorUpdateDcOptions_8E5E9873) isBoxedUpdate() {}
func NewConstructorUpdateDcOptions_8E5E9873() *ConstructorUpdateDcOptions_8E5E9873 {
	return &ConstructorUpdateDcOptions_8E5E9873{}
}

type ConstructorUpdateDeleteChannelMessages_C32D5B12 struct {
	FChannelId1 int64
	FMessages2  []int32
	FPts3       int32
	FPtsCount4  int32
}

func (*ConstructorUpdateDeleteChannelMessages_C32D5B12) TLID() uint32 { return 0xc32d5b12 }
func (*ConstructorUpdateDeleteChannelMessages_C32D5B12) TLName() string {
	return "updateDeleteChannelMessages"
}
func (*ConstructorUpdateDeleteChannelMessages_C32D5B12) isBoxedUpdate() {}
func NewConstructorUpdateDeleteChannelMessages_C32D5B12() *ConstructorUpdateDeleteChannelMessages_C32D5B12 {
	return &ConstructorUpdateDeleteChannelMessages_C32D5B12{}
}

type ConstructorUpdateDeleteMessages_A20DB0E5 struct {
	FMessages1 []int32
	FPts2      int32
	FPtsCount3 int32
}

func (*ConstructorUpdateDeleteMessages_A20DB0E5) TLID() uint32   { return 0xa20db0e5 }
func (*ConstructorUpdateDeleteMessages_A20DB0E5) TLName() string { return "updateDeleteMessages" }
func (*ConstructorUpdateDeleteMessages_A20DB0E5) isBoxedUpdate() {}
func NewConstructorUpdateDeleteMessages_A20DB0E5() *ConstructorUpdateDeleteMessages_A20DB0E5 {
	return &ConstructorUpdateDeleteMessages_A20DB0E5{}
}

type ConstructorUpdateDeleteScheduledMessages_F2A71983 struct {
	FFlags1        uint32
	FPeer2         core.Value
	FMessages3     []int32
	FSentMessages4 *[]int32
}

func (*ConstructorUpdateDeleteScheduledMessages_F2A71983) TLID() uint32 { return 0xf2a71983 }
func (*ConstructorUpdateDeleteScheduledMessages_F2A71983) TLName() string {
	return "updateDeleteScheduledMessages"
}
func (*ConstructorUpdateDeleteScheduledMessages_F2A71983) isBoxedUpdate() {}
func NewConstructorUpdateDeleteScheduledMessages_F2A71983() *ConstructorUpdateDeleteScheduledMessages_F2A71983 {
	return &ConstructorUpdateDeleteScheduledMessages_F2A71983{}
}

type ConstructorUpdateDialogPinned_6E6FE51C struct {
	FFlags1    uint32
	FPinned2   bool
	FFolderId3 *int32
	FPeer4     core.Value
}

func (*ConstructorUpdateDialogPinned_6E6FE51C) TLID() uint32   { return 0x6e6fe51c }
func (*ConstructorUpdateDialogPinned_6E6FE51C) TLName() string { return "updateDialogPinned" }
func (*ConstructorUpdateDialogPinned_6E6FE51C) isBoxedUpdate() {}
func NewConstructorUpdateDialogPinned_6E6FE51C() *ConstructorUpdateDialogPinned_6E6FE51C {
	return &ConstructorUpdateDialogPinned_6E6FE51C{}
}

type ConstructorUpdateDialogUnreadMark_B658F23E struct {
	FFlags1       uint32
	FUnread2      bool
	FPeer3        core.Value
	FSavedPeerId4 core.Value
}

func (*ConstructorUpdateDialogUnreadMark_B658F23E) TLID() uint32   { return 0xb658f23e }
func (*ConstructorUpdateDialogUnreadMark_B658F23E) TLName() string { return "updateDialogUnreadMark" }
func (*ConstructorUpdateDialogUnreadMark_B658F23E) isBoxedUpdate() {}
func NewConstructorUpdateDialogUnreadMark_B658F23E() *ConstructorUpdateDialogUnreadMark_B658F23E {
	return &ConstructorUpdateDialogUnreadMark_B658F23E{}
}

type ConstructorUpdateDraftMessage_EDFC111E struct {
	FFlags1       uint32
	FPeer2        core.Value
	FTopMsgId3    *int32
	FSavedPeerId4 core.Value
	FDraft5       core.Value
}

func (*ConstructorUpdateDraftMessage_EDFC111E) TLID() uint32   { return 0xedfc111e }
func (*ConstructorUpdateDraftMessage_EDFC111E) TLName() string { return "updateDraftMessage" }
func (*ConstructorUpdateDraftMessage_EDFC111E) isBoxedUpdate() {}
func NewConstructorUpdateDraftMessage_EDFC111E() *ConstructorUpdateDraftMessage_EDFC111E {
	return &ConstructorUpdateDraftMessage_EDFC111E{}
}

type ConstructorUpdateEditChannelMessage_1B3F4DF7 struct {
	FMessage1  core.Value
	FPts2      int32
	FPtsCount3 int32
}

func (*ConstructorUpdateEditChannelMessage_1B3F4DF7) TLID() uint32 { return 0x1b3f4df7 }
func (*ConstructorUpdateEditChannelMessage_1B3F4DF7) TLName() string {
	return "updateEditChannelMessage"
}
func (*ConstructorUpdateEditChannelMessage_1B3F4DF7) isBoxedUpdate() {}
func NewConstructorUpdateEditChannelMessage_1B3F4DF7() *ConstructorUpdateEditChannelMessage_1B3F4DF7 {
	return &ConstructorUpdateEditChannelMessage_1B3F4DF7{}
}

type ConstructorUpdateEditMessage_E40370A3 struct {
	FMessage1  core.Value
	FPts2      int32
	FPtsCount3 int32
}

func (*ConstructorUpdateEditMessage_E40370A3) TLID() uint32   { return 0xe40370a3 }
func (*ConstructorUpdateEditMessage_E40370A3) TLName() string { return "updateEditMessage" }
func (*ConstructorUpdateEditMessage_E40370A3) isBoxedUpdate() {}
func NewConstructorUpdateEditMessage_E40370A3() *ConstructorUpdateEditMessage_E40370A3 {
	return &ConstructorUpdateEditMessage_E40370A3{}
}

type ConstructorUpdateEncryptedChatTyping_1710F156 struct {
	FChatId1 int32
}

func (*ConstructorUpdateEncryptedChatTyping_1710F156) TLID() uint32 { return 0x1710f156 }
func (*ConstructorUpdateEncryptedChatTyping_1710F156) TLName() string {
	return "updateEncryptedChatTyping"
}
func (*ConstructorUpdateEncryptedChatTyping_1710F156) isBoxedUpdate() {}
func NewConstructorUpdateEncryptedChatTyping_1710F156() *ConstructorUpdateEncryptedChatTyping_1710F156 {
	return &ConstructorUpdateEncryptedChatTyping_1710F156{}
}

type ConstructorUpdateEncryptedMessagesRead_38FE25B7 struct {
	FChatId1  int32
	FMaxDate2 int32
	FDate3    int32
}

func (*ConstructorUpdateEncryptedMessagesRead_38FE25B7) TLID() uint32 { return 0x38fe25b7 }
func (*ConstructorUpdateEncryptedMessagesRead_38FE25B7) TLName() string {
	return "updateEncryptedMessagesRead"
}
func (*ConstructorUpdateEncryptedMessagesRead_38FE25B7) isBoxedUpdate() {}
func NewConstructorUpdateEncryptedMessagesRead_38FE25B7() *ConstructorUpdateEncryptedMessagesRead_38FE25B7 {
	return &ConstructorUpdateEncryptedMessagesRead_38FE25B7{}
}

type ConstructorUpdateEncryption_B4A2E88D struct {
	FChat1 core.Value
	FDate2 int32
}

func (*ConstructorUpdateEncryption_B4A2E88D) TLID() uint32   { return 0xb4a2e88d }
func (*ConstructorUpdateEncryption_B4A2E88D) TLName() string { return "updateEncryption" }
func (*ConstructorUpdateEncryption_B4A2E88D) isBoxedUpdate() {}
func NewConstructorUpdateEncryption_B4A2E88D() *ConstructorUpdateEncryption_B4A2E88D {
	return &ConstructorUpdateEncryption_B4A2E88D{}
}

type ConstructorUpdateFavedStickers_E511996D struct {
}

func (*ConstructorUpdateFavedStickers_E511996D) TLID() uint32   { return 0xe511996d }
func (*ConstructorUpdateFavedStickers_E511996D) TLName() string { return "updateFavedStickers" }
func (*ConstructorUpdateFavedStickers_E511996D) isBoxedUpdate() {}
func NewConstructorUpdateFavedStickers_E511996D() *ConstructorUpdateFavedStickers_E511996D {
	return &ConstructorUpdateFavedStickers_E511996D{}
}

type ConstructorUpdateFolderPeers_19360DC0 struct {
	FFolderPeers1 []core.Value
	FPts2         int32
	FPtsCount3    int32
}

func (*ConstructorUpdateFolderPeers_19360DC0) TLID() uint32   { return 0x19360dc0 }
func (*ConstructorUpdateFolderPeers_19360DC0) TLName() string { return "updateFolderPeers" }
func (*ConstructorUpdateFolderPeers_19360DC0) isBoxedUpdate() {}
func NewConstructorUpdateFolderPeers_19360DC0() *ConstructorUpdateFolderPeers_19360DC0 {
	return &ConstructorUpdateFolderPeers_19360DC0{}
}

type ConstructorUpdateGeoLiveViewed_871FB939 struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*ConstructorUpdateGeoLiveViewed_871FB939) TLID() uint32   { return 0x871fb939 }
func (*ConstructorUpdateGeoLiveViewed_871FB939) TLName() string { return "updateGeoLiveViewed" }
func (*ConstructorUpdateGeoLiveViewed_871FB939) isBoxedUpdate() {}
func NewConstructorUpdateGeoLiveViewed_871FB939() *ConstructorUpdateGeoLiveViewed_871FB939 {
	return &ConstructorUpdateGeoLiveViewed_871FB939{}
}

type ConstructorUpdateInlineBotCallbackQuery_691E9052 struct {
	FFlags1         uint32
	FQueryId2       int64
	FUserId3        int64
	FMsgId4         core.Value
	FChatInstance5  int64
	FData6          *core.Bytes
	FGameShortName7 *core.String
}

func (*ConstructorUpdateInlineBotCallbackQuery_691E9052) TLID() uint32 { return 0x691e9052 }
func (*ConstructorUpdateInlineBotCallbackQuery_691E9052) TLName() string {
	return "updateInlineBotCallbackQuery"
}
func (*ConstructorUpdateInlineBotCallbackQuery_691E9052) isBoxedUpdate() {}
func NewConstructorUpdateInlineBotCallbackQuery_691E9052() *ConstructorUpdateInlineBotCallbackQuery_691E9052 {
	return &ConstructorUpdateInlineBotCallbackQuery_691E9052{}
}

type ConstructorUpdateLangPack_56022F4D struct {
	FDifference1 core.Value
}

func (*ConstructorUpdateLangPack_56022F4D) TLID() uint32   { return 0x56022f4d }
func (*ConstructorUpdateLangPack_56022F4D) TLName() string { return "updateLangPack" }
func (*ConstructorUpdateLangPack_56022F4D) isBoxedUpdate() {}
func NewConstructorUpdateLangPack_56022F4D() *ConstructorUpdateLangPack_56022F4D {
	return &ConstructorUpdateLangPack_56022F4D{}
}

type ConstructorUpdateLangPackTooLong_46560264 struct {
	FLangCode1 core.String
}

func (*ConstructorUpdateLangPackTooLong_46560264) TLID() uint32   { return 0x46560264 }
func (*ConstructorUpdateLangPackTooLong_46560264) TLName() string { return "updateLangPackTooLong" }
func (*ConstructorUpdateLangPackTooLong_46560264) isBoxedUpdate() {}
func NewConstructorUpdateLangPackTooLong_46560264() *ConstructorUpdateLangPackTooLong_46560264 {
	return &ConstructorUpdateLangPackTooLong_46560264{}
}

type ConstructorUpdateLoginToken_564FE691 struct {
}

func (*ConstructorUpdateLoginToken_564FE691) TLID() uint32   { return 0x564fe691 }
func (*ConstructorUpdateLoginToken_564FE691) TLName() string { return "updateLoginToken" }
func (*ConstructorUpdateLoginToken_564FE691) isBoxedUpdate() {}
func NewConstructorUpdateLoginToken_564FE691() *ConstructorUpdateLoginToken_564FE691 {
	return &ConstructorUpdateLoginToken_564FE691{}
}

type ConstructorUpdateMessageID_4E90BFD6 struct {
	FId1       int32
	FRandomId2 int64
}

func (*ConstructorUpdateMessageID_4E90BFD6) TLID() uint32   { return 0x4e90bfd6 }
func (*ConstructorUpdateMessageID_4E90BFD6) TLName() string { return "updateMessageID" }
func (*ConstructorUpdateMessageID_4E90BFD6) isBoxedUpdate() {}
func NewConstructorUpdateMessageID_4E90BFD6() *ConstructorUpdateMessageID_4E90BFD6 {
	return &ConstructorUpdateMessageID_4E90BFD6{}
}

type ConstructorUpdateMessagePoll_D64C522B struct {
	FFlags1    uint32
	FPeer2     core.Value
	FMsgId3    *int32
	FTopMsgId4 *int32
	FPollId5   int64
	FPoll6     core.Value
	FResults7  core.Value
}

func (*ConstructorUpdateMessagePoll_D64C522B) TLID() uint32   { return 0xd64c522b }
func (*ConstructorUpdateMessagePoll_D64C522B) TLName() string { return "updateMessagePoll" }
func (*ConstructorUpdateMessagePoll_D64C522B) isBoxedUpdate() {}
func NewConstructorUpdateMessagePoll_D64C522B() *ConstructorUpdateMessagePoll_D64C522B {
	return &ConstructorUpdateMessagePoll_D64C522B{}
}

type ConstructorUpdateMessagePollVote_7699F014 struct {
	FPollId1    int64
	FPeer2      core.Value
	FOptions3   []core.Bytes
	FPositions4 []int32
	FQts5       int32
}

func (*ConstructorUpdateMessagePollVote_7699F014) TLID() uint32   { return 0x7699f014 }
func (*ConstructorUpdateMessagePollVote_7699F014) TLName() string { return "updateMessagePollVote" }
func (*ConstructorUpdateMessagePollVote_7699F014) isBoxedUpdate() {}
func NewConstructorUpdateMessagePollVote_7699F014() *ConstructorUpdateMessagePollVote_7699F014 {
	return &ConstructorUpdateMessagePollVote_7699F014{}
}

type ConstructorUpdateNewAuthorization_8951ABEF struct {
	FFlags1       uint32
	FUnconfirmed2 bool
	FHash3        int64
	FDate4        *int32
	FDevice5      *core.String
	FLocation6    *core.String
}

func (*ConstructorUpdateNewAuthorization_8951ABEF) TLID() uint32   { return 0x8951abef }
func (*ConstructorUpdateNewAuthorization_8951ABEF) TLName() string { return "updateNewAuthorization" }
func (*ConstructorUpdateNewAuthorization_8951ABEF) isBoxedUpdate() {}
func NewConstructorUpdateNewAuthorization_8951ABEF() *ConstructorUpdateNewAuthorization_8951ABEF {
	return &ConstructorUpdateNewAuthorization_8951ABEF{}
}

type ConstructorUpdateNewChannelMessage_62BA04D9 struct {
	FMessage1  core.Value
	FPts2      int32
	FPtsCount3 int32
}

func (*ConstructorUpdateNewChannelMessage_62BA04D9) TLID() uint32   { return 0x62ba04d9 }
func (*ConstructorUpdateNewChannelMessage_62BA04D9) TLName() string { return "updateNewChannelMessage" }
func (*ConstructorUpdateNewChannelMessage_62BA04D9) isBoxedUpdate() {}
func NewConstructorUpdateNewChannelMessage_62BA04D9() *ConstructorUpdateNewChannelMessage_62BA04D9 {
	return &ConstructorUpdateNewChannelMessage_62BA04D9{}
}

type ConstructorUpdateNewEncryptedMessage_12BCBD9A struct {
	FMessage1 core.Value
	FQts2     int32
}

func (*ConstructorUpdateNewEncryptedMessage_12BCBD9A) TLID() uint32 { return 0x12bcbd9a }
func (*ConstructorUpdateNewEncryptedMessage_12BCBD9A) TLName() string {
	return "updateNewEncryptedMessage"
}
func (*ConstructorUpdateNewEncryptedMessage_12BCBD9A) isBoxedUpdate() {}
func NewConstructorUpdateNewEncryptedMessage_12BCBD9A() *ConstructorUpdateNewEncryptedMessage_12BCBD9A {
	return &ConstructorUpdateNewEncryptedMessage_12BCBD9A{}
}

type ConstructorUpdateNewMessage_1F2B0AFD struct {
	FMessage1  core.Value
	FPts2      int32
	FPtsCount3 int32
}

func (*ConstructorUpdateNewMessage_1F2B0AFD) TLID() uint32   { return 0x1f2b0afd }
func (*ConstructorUpdateNewMessage_1F2B0AFD) TLName() string { return "updateNewMessage" }
func (*ConstructorUpdateNewMessage_1F2B0AFD) isBoxedUpdate() {}
func NewConstructorUpdateNewMessage_1F2B0AFD() *ConstructorUpdateNewMessage_1F2B0AFD {
	return &ConstructorUpdateNewMessage_1F2B0AFD{}
}

type ConstructorUpdateNewScheduledMessage_39A51DFB struct {
	FMessage1 core.Value
}

func (*ConstructorUpdateNewScheduledMessage_39A51DFB) TLID() uint32 { return 0x39a51dfb }
func (*ConstructorUpdateNewScheduledMessage_39A51DFB) TLName() string {
	return "updateNewScheduledMessage"
}
func (*ConstructorUpdateNewScheduledMessage_39A51DFB) isBoxedUpdate() {}
func NewConstructorUpdateNewScheduledMessage_39A51DFB() *ConstructorUpdateNewScheduledMessage_39A51DFB {
	return &ConstructorUpdateNewScheduledMessage_39A51DFB{}
}

type ConstructorUpdateNewStickerSet_688A30AA struct {
	FStickerset1 core.Value
}

func (*ConstructorUpdateNewStickerSet_688A30AA) TLID() uint32   { return 0x688a30aa }
func (*ConstructorUpdateNewStickerSet_688A30AA) TLName() string { return "updateNewStickerSet" }
func (*ConstructorUpdateNewStickerSet_688A30AA) isBoxedUpdate() {}
func NewConstructorUpdateNewStickerSet_688A30AA() *ConstructorUpdateNewStickerSet_688A30AA {
	return &ConstructorUpdateNewStickerSet_688A30AA{}
}

type ConstructorUpdateNotifySettings_BEC268EF struct {
	FPeer1           core.Value
	FNotifySettings2 core.Value
}

func (*ConstructorUpdateNotifySettings_BEC268EF) TLID() uint32   { return 0xbec268ef }
func (*ConstructorUpdateNotifySettings_BEC268EF) TLName() string { return "updateNotifySettings" }
func (*ConstructorUpdateNotifySettings_BEC268EF) isBoxedUpdate() {}
func NewConstructorUpdateNotifySettings_BEC268EF() *ConstructorUpdateNotifySettings_BEC268EF {
	return &ConstructorUpdateNotifySettings_BEC268EF{}
}

type ConstructorUpdatePeerLocated_B4AFCFB0 struct {
	FPeers1 []core.Value
}

func (*ConstructorUpdatePeerLocated_B4AFCFB0) TLID() uint32   { return 0xb4afcfb0 }
func (*ConstructorUpdatePeerLocated_B4AFCFB0) TLName() string { return "updatePeerLocated" }
func (*ConstructorUpdatePeerLocated_B4AFCFB0) isBoxedUpdate() {}
func NewConstructorUpdatePeerLocated_B4AFCFB0() *ConstructorUpdatePeerLocated_B4AFCFB0 {
	return &ConstructorUpdatePeerLocated_B4AFCFB0{}
}

type ConstructorUpdatePeerSettings_6A7E7366 struct {
	FPeer1     core.Value
	FSettings2 core.Value
}

func (*ConstructorUpdatePeerSettings_6A7E7366) TLID() uint32   { return 0x6a7e7366 }
func (*ConstructorUpdatePeerSettings_6A7E7366) TLName() string { return "updatePeerSettings" }
func (*ConstructorUpdatePeerSettings_6A7E7366) isBoxedUpdate() {}
func NewConstructorUpdatePeerSettings_6A7E7366() *ConstructorUpdatePeerSettings_6A7E7366 {
	return &ConstructorUpdatePeerSettings_6A7E7366{}
}

type ConstructorUpdatePhoneCall_AB0F6B1E struct {
	FPhoneCall1 core.Value
}

func (*ConstructorUpdatePhoneCall_AB0F6B1E) TLID() uint32   { return 0xab0f6b1e }
func (*ConstructorUpdatePhoneCall_AB0F6B1E) TLName() string { return "updatePhoneCall" }
func (*ConstructorUpdatePhoneCall_AB0F6B1E) isBoxedUpdate() {}
func NewConstructorUpdatePhoneCall_AB0F6B1E() *ConstructorUpdatePhoneCall_AB0F6B1E {
	return &ConstructorUpdatePhoneCall_AB0F6B1E{}
}

type ConstructorUpdatePinnedDialogs_FA0F3CA2 struct {
	FFlags1    uint32
	FFolderId2 *int32
	FOrder3    *[]core.Value
}

func (*ConstructorUpdatePinnedDialogs_FA0F3CA2) TLID() uint32   { return 0xfa0f3ca2 }
func (*ConstructorUpdatePinnedDialogs_FA0F3CA2) TLName() string { return "updatePinnedDialogs" }
func (*ConstructorUpdatePinnedDialogs_FA0F3CA2) isBoxedUpdate() {}
func NewConstructorUpdatePinnedDialogs_FA0F3CA2() *ConstructorUpdatePinnedDialogs_FA0F3CA2 {
	return &ConstructorUpdatePinnedDialogs_FA0F3CA2{}
}

type ConstructorUpdatePrivacy_EE3B272A struct {
	FKey1   core.Value
	FRules2 []core.Value
}

func (*ConstructorUpdatePrivacy_EE3B272A) TLID() uint32   { return 0xee3b272a }
func (*ConstructorUpdatePrivacy_EE3B272A) TLName() string { return "updatePrivacy" }
func (*ConstructorUpdatePrivacy_EE3B272A) isBoxedUpdate() {}
func NewConstructorUpdatePrivacy_EE3B272A() *ConstructorUpdatePrivacy_EE3B272A {
	return &ConstructorUpdatePrivacy_EE3B272A{}
}

type ConstructorUpdatePtsChanged_3354678F struct {
}

func (*ConstructorUpdatePtsChanged_3354678F) TLID() uint32   { return 0x3354678f }
func (*ConstructorUpdatePtsChanged_3354678F) TLName() string { return "updatePtsChanged" }
func (*ConstructorUpdatePtsChanged_3354678F) isBoxedUpdate() {}
func NewConstructorUpdatePtsChanged_3354678F() *ConstructorUpdatePtsChanged_3354678F {
	return &ConstructorUpdatePtsChanged_3354678F{}
}

type ConstructorUpdateReadChannelInbox_922E6E10 struct {
	FFlags1            uint32
	FFolderId2         *int32
	FChannelId3        int64
	FMaxId4            int32
	FStillUnreadCount5 int32
	FPts6              int32
}

func (*ConstructorUpdateReadChannelInbox_922E6E10) TLID() uint32   { return 0x922e6e10 }
func (*ConstructorUpdateReadChannelInbox_922E6E10) TLName() string { return "updateReadChannelInbox" }
func (*ConstructorUpdateReadChannelInbox_922E6E10) isBoxedUpdate() {}
func NewConstructorUpdateReadChannelInbox_922E6E10() *ConstructorUpdateReadChannelInbox_922E6E10 {
	return &ConstructorUpdateReadChannelInbox_922E6E10{}
}

type ConstructorUpdateReadChannelOutbox_B75F99A9 struct {
	FChannelId1 int64
	FMaxId2     int32
}

func (*ConstructorUpdateReadChannelOutbox_B75F99A9) TLID() uint32   { return 0xb75f99a9 }
func (*ConstructorUpdateReadChannelOutbox_B75F99A9) TLName() string { return "updateReadChannelOutbox" }
func (*ConstructorUpdateReadChannelOutbox_B75F99A9) isBoxedUpdate() {}
func NewConstructorUpdateReadChannelOutbox_B75F99A9() *ConstructorUpdateReadChannelOutbox_B75F99A9 {
	return &ConstructorUpdateReadChannelOutbox_B75F99A9{}
}

type ConstructorUpdateReadFeaturedStickers_571D2742 struct {
}

func (*ConstructorUpdateReadFeaturedStickers_571D2742) TLID() uint32 { return 0x571d2742 }
func (*ConstructorUpdateReadFeaturedStickers_571D2742) TLName() string {
	return "updateReadFeaturedStickers"
}
func (*ConstructorUpdateReadFeaturedStickers_571D2742) isBoxedUpdate() {}
func NewConstructorUpdateReadFeaturedStickers_571D2742() *ConstructorUpdateReadFeaturedStickers_571D2742 {
	return &ConstructorUpdateReadFeaturedStickers_571D2742{}
}

type ConstructorUpdateReadHistoryInbox_9E84BC99 struct {
	FFlags1            uint32
	FFolderId2         *int32
	FPeer3             core.Value
	FTopMsgId4         *int32
	FMaxId5            int32
	FStillUnreadCount6 int32
	FPts7              int32
	FPtsCount8         int32
}

func (*ConstructorUpdateReadHistoryInbox_9E84BC99) TLID() uint32   { return 0x9e84bc99 }
func (*ConstructorUpdateReadHistoryInbox_9E84BC99) TLName() string { return "updateReadHistoryInbox" }
func (*ConstructorUpdateReadHistoryInbox_9E84BC99) isBoxedUpdate() {}
func NewConstructorUpdateReadHistoryInbox_9E84BC99() *ConstructorUpdateReadHistoryInbox_9E84BC99 {
	return &ConstructorUpdateReadHistoryInbox_9E84BC99{}
}

type ConstructorUpdateReadHistoryOutbox_2F2F21BF struct {
	FPeer1     core.Value
	FMaxId2    int32
	FPts3      int32
	FPtsCount4 int32
}

func (*ConstructorUpdateReadHistoryOutbox_2F2F21BF) TLID() uint32   { return 0x2f2f21bf }
func (*ConstructorUpdateReadHistoryOutbox_2F2F21BF) TLName() string { return "updateReadHistoryOutbox" }
func (*ConstructorUpdateReadHistoryOutbox_2F2F21BF) isBoxedUpdate() {}
func NewConstructorUpdateReadHistoryOutbox_2F2F21BF() *ConstructorUpdateReadHistoryOutbox_2F2F21BF {
	return &ConstructorUpdateReadHistoryOutbox_2F2F21BF{}
}

type ConstructorUpdateReadMessagesContents_F8227181 struct {
	FFlags1    uint32
	FMessages2 []int32
	FPts3      int32
	FPtsCount4 int32
	FDate5     *int32
}

func (*ConstructorUpdateReadMessagesContents_F8227181) TLID() uint32 { return 0xf8227181 }
func (*ConstructorUpdateReadMessagesContents_F8227181) TLName() string {
	return "updateReadMessagesContents"
}
func (*ConstructorUpdateReadMessagesContents_F8227181) isBoxedUpdate() {}
func NewConstructorUpdateReadMessagesContents_F8227181() *ConstructorUpdateReadMessagesContents_F8227181 {
	return &ConstructorUpdateReadMessagesContents_F8227181{}
}

type ConstructorUpdateRecentStickers_9A422C20 struct {
}

func (*ConstructorUpdateRecentStickers_9A422C20) TLID() uint32   { return 0x9a422c20 }
func (*ConstructorUpdateRecentStickers_9A422C20) TLName() string { return "updateRecentStickers" }
func (*ConstructorUpdateRecentStickers_9A422C20) isBoxedUpdate() {}
func NewConstructorUpdateRecentStickers_9A422C20() *ConstructorUpdateRecentStickers_9A422C20 {
	return &ConstructorUpdateRecentStickers_9A422C20{}
}

type ConstructorUpdateSavedGifs_9375341E struct {
}

func (*ConstructorUpdateSavedGifs_9375341E) TLID() uint32   { return 0x9375341e }
func (*ConstructorUpdateSavedGifs_9375341E) TLName() string { return "updateSavedGifs" }
func (*ConstructorUpdateSavedGifs_9375341E) isBoxedUpdate() {}
func NewConstructorUpdateSavedGifs_9375341E() *ConstructorUpdateSavedGifs_9375341E {
	return &ConstructorUpdateSavedGifs_9375341E{}
}

type ConstructorUpdateServiceNotification_EBE46819 struct {
	FFlags1       uint32
	FPopup2       bool
	FInvertMedia3 bool
	FInboxDate4   *int32
	FType5        core.String
	FMessage6     core.String
	FMedia7       core.Value
	FEntities8    []core.Value
}

func (*ConstructorUpdateServiceNotification_EBE46819) TLID() uint32 { return 0xebe46819 }
func (*ConstructorUpdateServiceNotification_EBE46819) TLName() string {
	return "updateServiceNotification"
}
func (*ConstructorUpdateServiceNotification_EBE46819) isBoxedUpdate() {}
func NewConstructorUpdateServiceNotification_EBE46819() *ConstructorUpdateServiceNotification_EBE46819 {
	return &ConstructorUpdateServiceNotification_EBE46819{}
}

type ConstructorUpdateStickerSets_31C24808 struct {
	FFlags1  uint32
	FMasks2  bool
	FEmojis3 bool
}

func (*ConstructorUpdateStickerSets_31C24808) TLID() uint32   { return 0x31c24808 }
func (*ConstructorUpdateStickerSets_31C24808) TLName() string { return "updateStickerSets" }
func (*ConstructorUpdateStickerSets_31C24808) isBoxedUpdate() {}
func NewConstructorUpdateStickerSets_31C24808() *ConstructorUpdateStickerSets_31C24808 {
	return &ConstructorUpdateStickerSets_31C24808{}
}

type ConstructorUpdateStickerSetsOrder_0BB2D201 struct {
	FFlags1  uint32
	FMasks2  bool
	FEmojis3 bool
	FOrder4  []int64
}

func (*ConstructorUpdateStickerSetsOrder_0BB2D201) TLID() uint32   { return 0x0bb2d201 }
func (*ConstructorUpdateStickerSetsOrder_0BB2D201) TLName() string { return "updateStickerSetsOrder" }
func (*ConstructorUpdateStickerSetsOrder_0BB2D201) isBoxedUpdate() {}
func NewConstructorUpdateStickerSetsOrder_0BB2D201() *ConstructorUpdateStickerSetsOrder_0BB2D201 {
	return &ConstructorUpdateStickerSetsOrder_0BB2D201{}
}

type ConstructorUpdateTheme_8216FBA3 struct {
	FTheme1 core.Value
}

func (*ConstructorUpdateTheme_8216FBA3) TLID() uint32   { return 0x8216fba3 }
func (*ConstructorUpdateTheme_8216FBA3) TLName() string { return "updateTheme" }
func (*ConstructorUpdateTheme_8216FBA3) isBoxedUpdate() {}
func NewConstructorUpdateTheme_8216FBA3() *ConstructorUpdateTheme_8216FBA3 {
	return &ConstructorUpdateTheme_8216FBA3{}
}

type ConstructorUpdateUserName_A7848924 struct {
	FUserId1    int64
	FFirstName2 core.String
	FLastName3  core.String
	FUsernames4 []core.Value
}

func (*ConstructorUpdateUserName_A7848924) TLID() uint32   { return 0xa7848924 }
func (*ConstructorUpdateUserName_A7848924) TLName() string { return "updateUserName" }
func (*ConstructorUpdateUserName_A7848924) isBoxedUpdate() {}
func NewConstructorUpdateUserName_A7848924() *ConstructorUpdateUserName_A7848924 {
	return &ConstructorUpdateUserName_A7848924{}
}

type ConstructorUpdateUserPhone_05492A13 struct {
	FUserId1 int64
	FPhone2  core.String
}

func (*ConstructorUpdateUserPhone_05492A13) TLID() uint32   { return 0x05492a13 }
func (*ConstructorUpdateUserPhone_05492A13) TLName() string { return "updateUserPhone" }
func (*ConstructorUpdateUserPhone_05492A13) isBoxedUpdate() {}
func NewConstructorUpdateUserPhone_05492A13() *ConstructorUpdateUserPhone_05492A13 {
	return &ConstructorUpdateUserPhone_05492A13{}
}

type ConstructorUpdateUserStatus_E5BDF8DE struct {
	FUserId1 int64
	FStatus2 core.Value
}

func (*ConstructorUpdateUserStatus_E5BDF8DE) TLID() uint32   { return 0xe5bdf8de }
func (*ConstructorUpdateUserStatus_E5BDF8DE) TLName() string { return "updateUserStatus" }
func (*ConstructorUpdateUserStatus_E5BDF8DE) isBoxedUpdate() {}
func NewConstructorUpdateUserStatus_E5BDF8DE() *ConstructorUpdateUserStatus_E5BDF8DE {
	return &ConstructorUpdateUserStatus_E5BDF8DE{}
}

type ConstructorUpdateUserTyping_2A17BF5C struct {
	FFlags1    uint32
	FUserId2   int64
	FTopMsgId3 *int32
	FAction4   core.Value
}

func (*ConstructorUpdateUserTyping_2A17BF5C) TLID() uint32   { return 0x2a17bf5c }
func (*ConstructorUpdateUserTyping_2A17BF5C) TLName() string { return "updateUserTyping" }
func (*ConstructorUpdateUserTyping_2A17BF5C) isBoxedUpdate() {}
func NewConstructorUpdateUserTyping_2A17BF5C() *ConstructorUpdateUserTyping_2A17BF5C {
	return &ConstructorUpdateUserTyping_2A17BF5C{}
}

type ConstructorUpdateWebPage_7F891213 struct {
	FWebpage1  core.Value
	FPts2      int32
	FPtsCount3 int32
}

func (*ConstructorUpdateWebPage_7F891213) TLID() uint32   { return 0x7f891213 }
func (*ConstructorUpdateWebPage_7F891213) TLName() string { return "updateWebPage" }
func (*ConstructorUpdateWebPage_7F891213) isBoxedUpdate() {}
func NewConstructorUpdateWebPage_7F891213() *ConstructorUpdateWebPage_7F891213 {
	return &ConstructorUpdateWebPage_7F891213{}
}

type ConstructorUserFull_B90C2AFD struct {
	FFlags1                     uint32
	FBlocked2                   bool
	FPhoneCallsAvailable3       bool
	FPhoneCallsPrivate4         bool
	FCanPinMessage5             bool
	FHasScheduled6              bool
	FVideoCallsAvailable7       bool
	FVoiceMessagesForbidden8    bool
	FTranslationsDisabled9      bool
	FStoriesPinnedAvailable10   bool
	FBlockedMyStoriesFrom11     bool
	FWallpaperOverridden12      bool
	FContactRequirePremium13    bool
	FReadDatesPrivate14         bool
	FFlags215                   uint32
	FSponsoredEnabled16         bool
	FCanViewRevenue17           bool
	FBotCanManageEmojiStatus18  bool
	FDisplayGiftsButton19       bool
	FNoforwardsMyEnabled20      bool
	FNoforwardsPeerEnabled21    bool
	FUnofficialSecurityRisk22   bool
	FId23                       int64
	FAbout24                    *core.String
	FSettings25                 core.Value
	FPersonalPhoto26            core.Value
	FProfilePhoto27             core.Value
	FFallbackPhoto28            core.Value
	FNotifySettings29           core.Value
	FBotInfo30                  core.Value
	FPinnedMsgId31              *int32
	FCommonChatsCount32         int32
	FFolderId33                 *int32
	FTtlPeriod34                *int32
	FTheme35                    core.Value
	FPrivateForwardName36       *core.String
	FBotGroupAdminRights37      core.Value
	FBotBroadcastAdminRights38  core.Value
	FWallpaper39                core.Value
	FStories40                  core.Value
	FBusinessWorkHours41        core.Value
	FBusinessLocation42         core.Value
	FBusinessGreetingMessage43  core.Value
	FBusinessAwayMessage44      core.Value
	FBusinessIntro45            core.Value
	FBirthday46                 core.Value
	FPersonalChannelId47        *int64
	FPersonalChannelMessage48   *int32
	FStargiftsCount49           *int32
	FStarrefProgram50           core.Value
	FBotVerification51          core.Value
	FSendPaidMessagesStars52    *int64
	FDisallowedGifts53          core.Value
	FStarsRating54              core.Value
	FStarsMyPendingRating55     core.Value
	FStarsMyPendingRatingDate56 *int32
	FMainTab57                  core.Value
	FSavedMusic58               core.Value
	FNote59                     core.Value
	FBotManagerId60             *int64
	FWalletCard61               core.Value
	FShareTheme62               core.Value
}

func (*ConstructorUserFull_B90C2AFD) TLID() uint32     { return 0xb90c2afd }
func (*ConstructorUserFull_B90C2AFD) TLName() string   { return "userFull" }
func (*ConstructorUserFull_B90C2AFD) isBoxedUserFull() {}
func NewConstructorUserFull_B90C2AFD() *ConstructorUserFull_B90C2AFD {
	return &ConstructorUserFull_B90C2AFD{}
}

type ConstructorWallPaper_A437C3ED struct {
	FId1         int64
	FFlags2      uint32
	FCreator3    bool
	FDefault4    bool
	FPattern5    bool
	FDark6       bool
	FAccessHash7 int64
	FSlug8       core.String
	FDocument9   core.Value
	FSettings10  core.Value
}

func (*ConstructorWallPaper_A437C3ED) TLID() uint32      { return 0xa437c3ed }
func (*ConstructorWallPaper_A437C3ED) TLName() string    { return "wallPaper" }
func (*ConstructorWallPaper_A437C3ED) isBoxedWallPaper() {}
func NewConstructorWallPaper_A437C3ED() *ConstructorWallPaper_A437C3ED {
	return &ConstructorWallPaper_A437C3ED{}
}

type ConstructorWallPaperNoFile_E0804116 struct {
	FId1       int64
	FFlags2    uint32
	FDefault3  bool
	FDark4     bool
	FSettings5 core.Value
}

func (*ConstructorWallPaperNoFile_E0804116) TLID() uint32      { return 0xe0804116 }
func (*ConstructorWallPaperNoFile_E0804116) TLName() string    { return "wallPaperNoFile" }
func (*ConstructorWallPaperNoFile_E0804116) isBoxedWallPaper() {}
func NewConstructorWallPaperNoFile_E0804116() *ConstructorWallPaperNoFile_E0804116 {
	return &ConstructorWallPaperNoFile_E0804116{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "contact", Constructor: 0x145ade0b, Result: "Contact", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "mutual", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorContact_145ADE0B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contactStatus", Constructor: 0x16d9703b, Result: "ContactStatus", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "status", Type: "UserStatus", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorContactStatus_16D9703B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dialog", Constructor: 0xfc89f7f3, Result: "Dialog", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "unread_mark", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "view_forum_as_messages", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "peer", Type: "Peer", Flag: -1, Index: 4}, {Name: "top_message", Type: "int", Flag: -1, Index: 5}, {Name: "read_inbox_max_id", Type: "int", Flag: -1, Index: 6}, {Name: "read_outbox_max_id", Type: "int", Flag: -1, Index: 7}, {Name: "unread_count", Type: "int", Flag: -1, Index: 8}, {Name: "unread_mentions_count", Type: "int", Flag: -1, Index: 9}, {Name: "unread_reactions_count", Type: "int", Flag: -1, Index: 10}, {Name: "unread_poll_votes_count", Type: "int", Flag: -1, Index: 11}, {Name: "notify_settings", Type: "PeerNotifySettings", Flag: -1, Index: 12}, {Name: "pts", Type: "flags.0?int", Flag: 0, Index: 13}, {Name: "draft", Type: "flags.1?DraftMessage", Flag: 1, Index: 14}, {Name: "folder_id", Type: "flags.4?int", Flag: 4, Index: 15}, {Name: "ttl_period", Type: "flags.5?int", Flag: 5, Index: 16}}}, func() core.Value { return &ConstructorDialog_FC89F7F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dialogCommunity", Constructor: 0xf78a0973, Result: "Dialog", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "community_id", Type: "long", Flag: -1, Index: 2}, {Name: "notify_settings", Type: "PeerNotifySettings", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorDialogCommunity_F78A0973{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "dialogFolder", Constructor: 0x71bd134c, Result: "Dialog", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "folder", Type: "Folder", Flag: -1, Index: 2}, {Name: "peer", Type: "Peer", Flag: -1, Index: 3}, {Name: "top_message", Type: "int", Flag: -1, Index: 4}, {Name: "unread_muted_peers_count", Type: "int", Flag: -1, Index: 5}, {Name: "unread_unmuted_peers_count", Type: "int", Flag: -1, Index: 6}, {Name: "unread_muted_messages_count", Type: "int", Flag: -1, Index: 7}, {Name: "unread_unmuted_messages_count", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorDialogFolder_71BD134C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "geoPoint", Constructor: 0xb2a2f663, Result: "GeoPoint", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "long", Type: "double", Flag: -1, Index: 1}, {Name: "lat", Type: "double", Flag: -1, Index: 2}, {Name: "access_hash", Type: "long", Flag: -1, Index: 3}, {Name: "accuracy_radius", Type: "flags.0?int", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorGeoPoint_B2A2F663{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "geoPointEmpty", Constructor: 0x1117dd5f, Result: "GeoPoint", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorGeoPointEmpty_1117DD5F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "importedContact", Constructor: 0xc13e3c50, Result: "ImportedContact", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "client_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorImportedContact_C13E3C50{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterChatPhotos", Constructor: 0x3a20ecb8, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterChatPhotos_3A20ECB8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterContacts", Constructor: 0xe062db83, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterContacts_E062DB83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterDocument", Constructor: 0x9eddf188, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterDocument_9EDDF188{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterEmpty", Constructor: 0x57e2f66c, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterEmpty_57E2F66C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterGeo", Constructor: 0xe7026d0d, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterGeo_E7026D0D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterGif", Constructor: 0xffc86587, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterGif_FFC86587{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterMusic", Constructor: 0x3751b49e, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterMusic_3751B49E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterMyMentions", Constructor: 0xc1f8e69a, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterMyMentions_C1F8E69A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterPhoneCalls", Constructor: 0x80c99768, Result: "MessagesFilter", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "missed", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorInputMessagesFilterPhoneCalls_80C99768{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterPhotoVideo", Constructor: 0x56e9f0e4, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterPhotoVideo_56E9F0E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterPhotos", Constructor: 0x9609a51c, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterPhotos_9609A51C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterPinned", Constructor: 0x1bb00451, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterPinned_1BB00451{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterPoll", Constructor: 0xfa2bc90a, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterPoll_FA2BC90A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterRoundVideo", Constructor: 0xb549da53, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterRoundVideo_B549DA53{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterRoundVoice", Constructor: 0x7a7c17a4, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterRoundVoice_7A7C17A4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterUrl", Constructor: 0x7ef0dd87, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterUrl_7EF0DD87{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterVideo", Constructor: 0x9fc00e65, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterVideo_9FC00E65{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputMessagesFilterVoice", Constructor: 0x50f5c392, Result: "MessagesFilter", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputMessagesFilterVoice_50F5C392{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputNotifyBroadcasts", Constructor: 0xb1db7c7e, Result: "InputNotifyPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputNotifyBroadcasts_B1DB7C7E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputNotifyChats", Constructor: 0x4a95e84e, Result: "InputNotifyPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputNotifyChats_4A95E84E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputNotifyCommunity", Constructor: 0x27bb1adc, Result: "InputNotifyPeer", Function: false, Fields: []core.Field{{Name: "community", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputNotifyCommunity_27BB1ADC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputNotifyForumTopic", Constructor: 0x5c467992, Result: "InputNotifyPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "top_msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorInputNotifyForumTopic_5C467992{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputNotifyPeer", Constructor: 0xb8bc5b0c, Result: "InputNotifyPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorInputNotifyPeer_B8BC5B0C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputNotifyUsers", Constructor: 0x193b4417, Result: "InputNotifyPeer", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputNotifyUsers_193B4417{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputPeerNotifySettings", Constructor: 0xcacb6ae2, Result: "InputPeerNotifySettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "show_previews", Type: "flags.0?Bool", Flag: 0, Index: 1}, {Name: "silent", Type: "flags.1?Bool", Flag: 1, Index: 2}, {Name: "mute_until", Type: "flags.2?int", Flag: 2, Index: 3}, {Name: "sound", Type: "flags.3?NotificationSound", Flag: 3, Index: 4}, {Name: "stories_muted", Type: "flags.6?Bool", Flag: 6, Index: 5}, {Name: "stories_hide_sender", Type: "flags.7?Bool", Flag: 7, Index: 6}, {Name: "stories_sound", Type: "flags.8?NotificationSound", Flag: 8, Index: 7}}}, func() core.Value { return &ConstructorInputPeerNotifySettings_CACB6AE2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonChildAbuse", Constructor: 0xadf44ee3, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonChildAbuse_ADF44EE3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonCopyright", Constructor: 0x9b89f93a, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonCopyright_9B89F93A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonFake", Constructor: 0xf5ddd6e7, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonFake_F5DDD6E7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonGeoIrrelevant", Constructor: 0xdbd4feed, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonGeoIrrelevant_DBD4FEED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonIllegalDrugs", Constructor: 0x0a8eb2be, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonIllegalDrugs_0A8EB2BE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonOther", Constructor: 0xc1e4a2b1, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonOther_C1E4A2B1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonPersonalDetails", Constructor: 0x9ec7863d, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonPersonalDetails_9EC7863D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonPornography", Constructor: 0x2e59d922, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonPornography_2E59D922{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonSpam", Constructor: 0x58dbcab8, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonSpam_58DBCAB8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "inputReportReasonViolence", Constructor: 0x1e22c78d, Result: "ReportReason", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorInputReportReasonViolence_1E22C78D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionBoostApply", Constructor: 0xcc02aa6d, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "boosts", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionBoostApply_CC02AA6D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChangeCommunity", Constructor: 0x5d20bae8, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "community_id", Type: "flags.0?long", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorMessageActionChangeCommunity_5D20BAE8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChangeCreator", Constructor: 0xe188503b, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "new_creator_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChangeCreator_E188503B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionChatJoinedViaCommunity", Constructor: 0x4a8bfe80, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "community_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionChatJoinedViaCommunity_4A8BFE80{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionConferenceCall", Constructor: 0x2ffe2f7a, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "missed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "active", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "video", Type: "flags.4?true", Flag: 4, Index: 3}, {Name: "call_id", Type: "long", Flag: -1, Index: 4}, {Name: "duration", Type: "flags.2?int", Flag: 2, Index: 5}, {Name: "other_participants", Type: "flags.3?Vector<Peer>", Flag: 3, Index: 6}}}, func() core.Value { return &ConstructorMessageActionConferenceCall_2FFE2F7A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGiftStars", Constructor: 0x45d5b021, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "currency", Type: "string", Flag: -1, Index: 1}, {Name: "amount", Type: "long", Flag: -1, Index: 2}, {Name: "stars", Type: "long", Flag: -1, Index: 3}, {Name: "crypto_currency", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "crypto_amount", Type: "flags.0?long", Flag: 0, Index: 5}, {Name: "transaction_id", Type: "flags.1?string", Flag: 1, Index: 6}}}, func() core.Value { return &ConstructorMessageActionGiftStars_45D5B021{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGiftTon", Constructor: 0xa8a3c699, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "currency", Type: "string", Flag: -1, Index: 1}, {Name: "amount", Type: "long", Flag: -1, Index: 2}, {Name: "crypto_currency", Type: "string", Flag: -1, Index: 3}, {Name: "crypto_amount", Type: "long", Flag: -1, Index: 4}, {Name: "transaction_id", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorMessageActionGiftTon_A8A3C699{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionGramTransfer", Constructor: 0x9329ea33, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "comment_encrypted", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "amount", Type: "long", Flag: -1, Index: 2}, {Name: "peer_address", Type: "string", Flag: -1, Index: 3}, {Name: "transaction_id", Type: "string", Flag: -1, Index: 4}, {Name: "comment", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorMessageActionGramTransfer_9329EA33{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionManagedBotCreated", Constructor: 0x16605e3e, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "bot_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionManagedBotCreated_16605E3E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionNewCreatorPending", Constructor: 0xb07ed085, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "new_creator_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionNewCreatorPending_B07ED085{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionNoForwardsRequest", Constructor: 0x3e2793ba, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "expired", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "prev_value", Type: "Bool", Flag: -1, Index: 2}, {Name: "new_value", Type: "Bool", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessageActionNoForwardsRequest_3E2793BA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionNoForwardsToggle", Constructor: 0xbf7d6572, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "prev_value", Type: "Bool", Flag: -1, Index: 0}, {Name: "new_value", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionNoForwardsToggle_BF7D6572{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionNoPaidMessagesTokenUsed", Constructor: 0xc1d2f1c6, Result: "MessageAction", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorMessageActionNoPaidMessagesTokenUsed_C1D2F1C6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPaidMessagesPrice", Constructor: 0x84b88578, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "broadcast_messages_allowed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "stars", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorMessageActionPaidMessagesPrice_84B88578{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPaidMessagesRefunded", Constructor: 0xac1f1fcd, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "stars", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionPaidMessagesRefunded_AC1F1FCD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPaymentRefunded", Constructor: 0x41b3e202, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "currency", Type: "string", Flag: -1, Index: 2}, {Name: "total_amount", Type: "long", Flag: -1, Index: 3}, {Name: "payload", Type: "flags.0?bytes", Flag: 0, Index: 4}, {Name: "charge", Type: "PaymentCharge", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorMessageActionPaymentRefunded_41B3E202{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPollAppendAnswer", Constructor: 0x9da1cd6c, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "answer", Type: "PollAnswer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionPollAppendAnswer_9DA1CD6C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPollDeleteAnswer", Constructor: 0x399674dc, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "answer", Type: "PollAnswer", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionPollDeleteAnswer_399674DC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionPrizeStars", Constructor: 0xb00c47a2, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unclaimed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "stars", Type: "long", Flag: -1, Index: 2}, {Name: "transaction_id", Type: "string", Flag: -1, Index: 3}, {Name: "boost_peer", Type: "Peer", Flag: -1, Index: 4}, {Name: "giveaway_msg_id", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorMessageActionPrizeStars_B00C47A2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionRequestedPeerSentMe", Constructor: 0x93b31848, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "button_id", Type: "int", Flag: -1, Index: 0}, {Name: "peers", Type: "Vector<RequestedPeer>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionRequestedPeerSentMe_93B31848{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionStarGift", Constructor: 0xea2c31d3, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "name_hidden", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "saved", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "converted", Type: "flags.3?true", Flag: 3, Index: 3}, {Name: "upgraded", Type: "flags.5?true", Flag: 5, Index: 4}, {Name: "refunded", Type: "flags.9?true", Flag: 9, Index: 5}, {Name: "can_upgrade", Type: "flags.10?true", Flag: 10, Index: 6}, {Name: "prepaid_upgrade", Type: "flags.13?true", Flag: 13, Index: 7}, {Name: "upgrade_separate", Type: "flags.16?true", Flag: 16, Index: 8}, {Name: "auction_acquired", Type: "flags.17?true", Flag: 17, Index: 9}, {Name: "gift", Type: "StarGift", Flag: -1, Index: 10}, {Name: "message", Type: "flags.1?TextWithEntities", Flag: 1, Index: 11}, {Name: "convert_stars", Type: "flags.4?long", Flag: 4, Index: 12}, {Name: "upgrade_msg_id", Type: "flags.5?int", Flag: 5, Index: 13}, {Name: "upgrade_stars", Type: "flags.8?long", Flag: 8, Index: 14}, {Name: "from_id", Type: "flags.11?Peer", Flag: 11, Index: 15}, {Name: "peer", Type: "flags.12?Peer", Flag: 12, Index: 16}, {Name: "saved_id", Type: "flags.12?long", Flag: 12, Index: 17}, {Name: "prepaid_upgrade_hash", Type: "flags.14?string", Flag: 14, Index: 18}, {Name: "gift_msg_id", Type: "flags.15?int", Flag: 15, Index: 19}, {Name: "to_id", Type: "flags.18?Peer", Flag: 18, Index: 20}, {Name: "gift_num", Type: "flags.19?int", Flag: 19, Index: 21}}}, func() core.Value { return &ConstructorMessageActionStarGift_EA2C31D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionStarGiftPurchaseOffer", Constructor: 0x774278d4, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "accepted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "declined", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "gift", Type: "StarGift", Flag: -1, Index: 3}, {Name: "price", Type: "StarsAmount", Flag: -1, Index: 4}, {Name: "expires_at", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorMessageActionStarGiftPurchaseOffer_774278D4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionStarGiftPurchaseOfferDeclined", Constructor: 0x73ada76b, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "expired", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "gift", Type: "StarGift", Flag: -1, Index: 2}, {Name: "price", Type: "StarsAmount", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorMessageActionStarGiftPurchaseOfferDeclined_73ADA76B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionStarGiftUnique", Constructor: 0x7e1c1187, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "upgrade", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "transferred", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "saved", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "refunded", Type: "flags.5?true", Flag: 5, Index: 4}, {Name: "prepaid_upgrade", Type: "flags.11?true", Flag: 11, Index: 5}, {Name: "assigned", Type: "flags.13?true", Flag: 13, Index: 6}, {Name: "from_offer", Type: "flags.14?true", Flag: 14, Index: 7}, {Name: "craft", Type: "flags.16?true", Flag: 16, Index: 8}, {Name: "name_hidden", Type: "flags.17?true", Flag: 17, Index: 9}, {Name: "gift", Type: "StarGift", Flag: -1, Index: 10}, {Name: "can_export_at", Type: "flags.3?int", Flag: 3, Index: 11}, {Name: "transfer_stars", Type: "flags.4?long", Flag: 4, Index: 12}, {Name: "from_id", Type: "flags.6?Peer", Flag: 6, Index: 13}, {Name: "peer", Type: "flags.7?Peer", Flag: 7, Index: 14}, {Name: "saved_id", Type: "flags.7?long", Flag: 7, Index: 15}, {Name: "resale_amount", Type: "flags.8?StarsAmount", Flag: 8, Index: 16}, {Name: "can_transfer_at", Type: "flags.9?int", Flag: 9, Index: 17}, {Name: "can_resell_at", Type: "flags.10?int", Flag: 10, Index: 18}, {Name: "drop_original_details_stars", Type: "flags.12?long", Flag: 12, Index: 19}, {Name: "can_craft_at", Type: "flags.15?int", Flag: 15, Index: 20}, {Name: "message", Type: "flags.18?TextWithEntities", Flag: 18, Index: 21}}}, func() core.Value { return &ConstructorMessageActionStarGiftUnique_7E1C1187{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSuggestBirthday", Constructor: 0x2c8f2a25, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "birthday", Type: "Birthday", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionSuggestBirthday_2C8F2A25{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSuggestedPostApproval", Constructor: 0xee7a1596, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "rejected", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "balance_too_low", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "reject_comment", Type: "flags.2?string", Flag: 2, Index: 3}, {Name: "schedule_date", Type: "flags.3?int", Flag: 3, Index: 4}, {Name: "price", Type: "flags.4?StarsAmount", Flag: 4, Index: 5}}}, func() core.Value { return &ConstructorMessageActionSuggestedPostApproval_EE7A1596{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSuggestedPostRefund", Constructor: 0x69f916f8, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "payer_initiated", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorMessageActionSuggestedPostRefund_69F916F8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionSuggestedPostSuccess", Constructor: 0x95ddcf69, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "price", Type: "StarsAmount", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionSuggestedPostSuccess_95DDCF69{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionTodoAppendTasks", Constructor: 0xc7edbc83, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "list", Type: "Vector<TodoItem>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorMessageActionTodoAppendTasks_C7EDBC83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionTodoCompletions", Constructor: 0xcc7c5c89, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "completed", Type: "Vector<int>", Flag: -1, Index: 0}, {Name: "incompleted", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorMessageActionTodoCompletions_CC7C5C89{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "messageActionWalletTonConnectRequest", Constructor: 0x69b8c4bf, Result: "MessageAction", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "accepted", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "declined", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "session_id", Type: "long", Flag: -1, Index: 3}, {Name: "expires", Type: "int", Flag: -1, Index: 4}, {Name: "topic", Type: "flags.0?string", Flag: 0, Index: 5}, {Name: "trace_id", Type: "flags.1?string", Flag: 1, Index: 6}, {Name: "dapp_name", Type: "flags.4?string", Flag: 4, Index: 7}}}, func() core.Value { return &ConstructorMessageActionWalletTonConnectRequest_69B8C4BF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerNotifySettings", Constructor: 0x99622c0c, Result: "PeerNotifySettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "show_previews", Type: "flags.0?Bool", Flag: 0, Index: 1}, {Name: "silent", Type: "flags.1?Bool", Flag: 1, Index: 2}, {Name: "mute_until", Type: "flags.2?int", Flag: 2, Index: 3}, {Name: "ios_sound", Type: "flags.3?NotificationSound", Flag: 3, Index: 4}, {Name: "android_sound", Type: "flags.4?NotificationSound", Flag: 4, Index: 5}, {Name: "other_sound", Type: "flags.5?NotificationSound", Flag: 5, Index: 6}, {Name: "stories_muted", Type: "flags.6?Bool", Flag: 6, Index: 7}, {Name: "stories_hide_sender", Type: "flags.7?Bool", Flag: 7, Index: 8}, {Name: "stories_ios_sound", Type: "flags.8?NotificationSound", Flag: 8, Index: 9}, {Name: "stories_android_sound", Type: "flags.9?NotificationSound", Flag: 9, Index: 10}, {Name: "stories_other_sound", Type: "flags.10?NotificationSound", Flag: 10, Index: 11}}}, func() core.Value { return &ConstructorPeerNotifySettings_99622C0C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "peerSettings", Constructor: 0xf47741f7, Result: "PeerSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "report_spam", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "add_contact", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "block_contact", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "share_contact", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "need_contacts_exception", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "report_geo", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "autoarchived", Type: "flags.7?true", Flag: 7, Index: 7}, {Name: "invite_members", Type: "flags.8?true", Flag: 8, Index: 8}, {Name: "request_chat_broadcast", Type: "flags.10?true", Flag: 10, Index: 9}, {Name: "business_bot_paused", Type: "flags.11?true", Flag: 11, Index: 10}, {Name: "business_bot_can_reply", Type: "flags.12?true", Flag: 12, Index: 11}, {Name: "geo_distance", Type: "flags.6?int", Flag: 6, Index: 12}, {Name: "request_chat_title", Type: "flags.9?string", Flag: 9, Index: 13}, {Name: "request_chat_date", Type: "flags.9?int", Flag: 9, Index: 14}, {Name: "business_bot_id", Type: "flags.13?long", Flag: 13, Index: 15}, {Name: "business_bot_manage_url", Type: "flags.13?string", Flag: 13, Index: 16}, {Name: "charge_paid_message_stars", Type: "flags.14?long", Flag: 14, Index: 17}, {Name: "registration_month", Type: "flags.15?string", Flag: 15, Index: 18}, {Name: "phone_country", Type: "flags.16?string", Flag: 16, Index: 19}, {Name: "name_change_date", Type: "flags.17?int", Flag: 17, Index: 20}, {Name: "photo_change_date", Type: "flags.18?int", Flag: 18, Index: 21}}}, func() core.Value { return &ConstructorPeerSettings_F47741F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photo", Constructor: 0xfb197a65, Result: "Photo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_stickers", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "long", Flag: -1, Index: 2}, {Name: "access_hash", Type: "long", Flag: -1, Index: 3}, {Name: "file_reference", Type: "bytes", Flag: -1, Index: 4}, {Name: "date", Type: "int", Flag: -1, Index: 5}, {Name: "sizes", Type: "Vector<PhotoSize>", Flag: -1, Index: 6}, {Name: "video_sizes", Type: "flags.1?Vector<VideoSize>", Flag: 1, Index: 7}, {Name: "dc_id", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorPhoto_FB197A65{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photoCachedSize", Constructor: 0x021e1ad6, Result: "PhotoSize", Function: false, Fields: []core.Field{{Name: "type", Type: "string", Flag: -1, Index: 0}, {Name: "w", Type: "int", Flag: -1, Index: 1}, {Name: "h", Type: "int", Flag: -1, Index: 2}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPhotoCachedSize_021E1AD6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photoEmpty", Constructor: 0x2331b22d, Result: "Photo", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPhotoEmpty_2331B22D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photoPathSize", Constructor: 0xd8214d41, Result: "PhotoSize", Function: false, Fields: []core.Field{{Name: "type", Type: "string", Flag: -1, Index: 0}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPhotoPathSize_D8214D41{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photoSize", Constructor: 0x75c78e60, Result: "PhotoSize", Function: false, Fields: []core.Field{{Name: "type", Type: "string", Flag: -1, Index: 0}, {Name: "w", Type: "int", Flag: -1, Index: 1}, {Name: "h", Type: "int", Flag: -1, Index: 2}, {Name: "size", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPhotoSize_75C78E60{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photoSizeEmpty", Constructor: 0x0e17e23c, Result: "PhotoSize", Function: false, Fields: []core.Field{{Name: "type", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPhotoSizeEmpty_0E17E23C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photoSizeProgressive", Constructor: 0xfa3efb95, Result: "PhotoSize", Function: false, Fields: []core.Field{{Name: "type", Type: "string", Flag: -1, Index: 0}, {Name: "w", Type: "int", Flag: -1, Index: 1}, {Name: "h", Type: "int", Flag: -1, Index: 2}, {Name: "sizes", Type: "Vector<int>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPhotoSizeProgressive_FA3EFB95{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photoStrippedSize", Constructor: 0xe0b0bc2e, Result: "PhotoSize", Function: false, Fields: []core.Field{{Name: "type", Type: "string", Flag: -1, Index: 0}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPhotoStrippedSize_E0B0BC2E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotCallbackQuery", Constructor: 0xb9cfc48d, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "peer", Type: "Peer", Flag: -1, Index: 3}, {Name: "msg_id", Type: "int", Flag: -1, Index: 4}, {Name: "chat_instance", Type: "long", Flag: -1, Index: 5}, {Name: "data", Type: "flags.0?bytes", Flag: 0, Index: 6}, {Name: "game_short_name", Type: "flags.1?string", Flag: 1, Index: 7}}}, func() core.Value { return &ConstructorUpdateBotCallbackQuery_B9CFC48D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotInlineQuery", Constructor: 0x496f379c, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "query", Type: "string", Flag: -1, Index: 3}, {Name: "geo", Type: "flags.0?GeoPoint", Flag: 0, Index: 4}, {Name: "peer_type", Type: "flags.1?InlineQueryPeerType", Flag: 1, Index: 5}, {Name: "offset", Type: "string", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorUpdateBotInlineQuery_496F379C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotInlineSend", Constructor: 0x12f12a07, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "query", Type: "string", Flag: -1, Index: 2}, {Name: "geo", Type: "flags.0?GeoPoint", Flag: 0, Index: 3}, {Name: "id", Type: "string", Flag: -1, Index: 4}, {Name: "msg_id", Type: "flags.1?InputBotInlineMessageID", Flag: 1, Index: 5}}}, func() core.Value { return &ConstructorUpdateBotInlineSend_12F12A07{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotPrecheckoutQuery", Constructor: 0x8caa9a96, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "payload", Type: "bytes", Flag: -1, Index: 3}, {Name: "info", Type: "flags.0?PaymentRequestedInfo", Flag: 0, Index: 4}, {Name: "shipping_option_id", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "currency", Type: "string", Flag: -1, Index: 6}, {Name: "total_amount", Type: "long", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorUpdateBotPrecheckoutQuery_8CAA9A96{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotShippingQuery", Constructor: 0xb5aefd7d, Result: "Update", Function: false, Fields: []core.Field{{Name: "query_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "payload", Type: "bytes", Flag: -1, Index: 2}, {Name: "shipping_address", Type: "PostAddress", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateBotShippingQuery_B5AEFD7D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotWebhookJSON", Constructor: 0x8317c0c3, Result: "Update", Function: false, Fields: []core.Field{{Name: "data", Type: "DataJSON", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateBotWebhookJSON_8317C0C3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateBotWebhookJSONQuery", Constructor: 0x9b9240a6, Result: "Update", Function: false, Fields: []core.Field{{Name: "query_id", Type: "long", Flag: -1, Index: 0}, {Name: "data", Type: "DataJSON", Flag: -1, Index: 1}, {Name: "timeout", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateBotWebhookJSONQuery_9B9240A6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannel", Constructor: 0x635b4c09, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateChannel_635B4C09{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelAvailableMessages", Constructor: 0xb23fc698, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "available_min_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateChannelAvailableMessages_B23FC698{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelMessageViews", Constructor: 0xf226ac08, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "id", Type: "int", Flag: -1, Index: 1}, {Name: "views", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateChannelMessageViews_F226AC08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelReadMessagesContents", Constructor: 0x25f324f7, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel_id", Type: "long", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "saved_peer_id", Type: "flags.1?Peer", Flag: 1, Index: 3}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateChannelReadMessagesContents_25F324F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelTooLong", Constructor: 0x108d941f, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "channel_id", Type: "long", Flag: -1, Index: 1}, {Name: "pts", Type: "flags.0?int", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorUpdateChannelTooLong_108D941F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChannelWebPage", Constructor: 0x2f2ba99f, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "webpage", Type: "WebPage", Flag: -1, Index: 1}, {Name: "pts", Type: "int", Flag: -1, Index: 2}, {Name: "pts_count", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateChannelWebPage_2F2BA99F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatDefaultBannedRights", Constructor: 0x54c01850, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "default_banned_rights", Type: "ChatBannedRights", Flag: -1, Index: 1}, {Name: "version", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateChatDefaultBannedRights_54C01850{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatParticipantAdd", Constructor: 0x3dda5451, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "inviter_id", Type: "long", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}, {Name: "version", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateChatParticipantAdd_3DDA5451{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatParticipantAdmin", Constructor: 0xd7ca61a2, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "is_admin", Type: "Bool", Flag: -1, Index: 2}, {Name: "version", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateChatParticipantAdmin_D7CA61A2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatParticipantDelete", Constructor: 0xe32f3d77, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "version", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateChatParticipantDelete_E32F3D77{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatParticipants", Constructor: 0x07761198, Result: "Update", Function: false, Fields: []core.Field{{Name: "participants", Type: "ChatParticipants", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateChatParticipants_07761198{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateChatUserTyping", Constructor: 0x83487af0, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "long", Flag: -1, Index: 0}, {Name: "from_id", Type: "Peer", Flag: -1, Index: 1}, {Name: "action", Type: "SendMessageAction", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateChatUserTyping_83487AF0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateConfig", Constructor: 0xa229dd06, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateConfig_A229DD06{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateContactsReset", Constructor: 0x7084a7be, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateContactsReset_7084A7BE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDcOptions", Constructor: 0x8e5e9873, Result: "Update", Function: false, Fields: []core.Field{{Name: "dc_options", Type: "Vector<DcOption>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateDcOptions_8E5E9873{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDeleteChannelMessages", Constructor: 0xc32d5b12, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 1}, {Name: "pts", Type: "int", Flag: -1, Index: 2}, {Name: "pts_count", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateDeleteChannelMessages_C32D5B12{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDeleteMessages", Constructor: 0xa20db0e5, Result: "Update", Function: false, Fields: []core.Field{{Name: "messages", Type: "Vector<int>", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateDeleteMessages_A20DB0E5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDeleteScheduledMessages", Constructor: 0xf2a71983, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 2}, {Name: "sent_messages", Type: "flags.0?Vector<int>", Flag: 0, Index: 3}}}, func() core.Value { return &ConstructorUpdateDeleteScheduledMessages_F2A71983{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDialogPinned", Constructor: 0x6e6fe51c, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "pinned", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "folder_id", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "peer", Type: "DialogPeer", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateDialogPinned_6E6FE51C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDialogUnreadMark", Constructor: 0xb658f23e, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unread", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "DialogPeer", Flag: -1, Index: 2}, {Name: "saved_peer_id", Type: "flags.1?Peer", Flag: 1, Index: 3}}}, func() core.Value { return &ConstructorUpdateDialogUnreadMark_B658F23E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateDraftMessage", Constructor: 0xedfc111e, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "saved_peer_id", Type: "flags.1?Peer", Flag: 1, Index: 3}, {Name: "draft", Type: "DraftMessage", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateDraftMessage_EDFC111E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEditChannelMessage", Constructor: 0x1b3f4df7, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateEditChannelMessage_1B3F4DF7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEditMessage", Constructor: 0xe40370a3, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateEditMessage_E40370A3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEncryptedChatTyping", Constructor: 0x1710f156, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateEncryptedChatTyping_1710F156{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEncryptedMessagesRead", Constructor: 0x38fe25b7, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat_id", Type: "int", Flag: -1, Index: 0}, {Name: "max_date", Type: "int", Flag: -1, Index: 1}, {Name: "date", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateEncryptedMessagesRead_38FE25B7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateEncryption", Constructor: 0xb4a2e88d, Result: "Update", Function: false, Fields: []core.Field{{Name: "chat", Type: "EncryptedChat", Flag: -1, Index: 0}, {Name: "date", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateEncryption_B4A2E88D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateFavedStickers", Constructor: 0xe511996d, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateFavedStickers_E511996D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateFolderPeers", Constructor: 0x19360dc0, Result: "Update", Function: false, Fields: []core.Field{{Name: "folder_peers", Type: "Vector<FolderPeer>", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateFolderPeers_19360DC0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateGeoLiveViewed", Constructor: 0x871fb939, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateGeoLiveViewed_871FB939{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateInlineBotCallbackQuery", Constructor: 0x691e9052, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "query_id", Type: "long", Flag: -1, Index: 1}, {Name: "user_id", Type: "long", Flag: -1, Index: 2}, {Name: "msg_id", Type: "InputBotInlineMessageID", Flag: -1, Index: 3}, {Name: "chat_instance", Type: "long", Flag: -1, Index: 4}, {Name: "data", Type: "flags.0?bytes", Flag: 0, Index: 5}, {Name: "game_short_name", Type: "flags.1?string", Flag: 1, Index: 6}}}, func() core.Value { return &ConstructorUpdateInlineBotCallbackQuery_691E9052{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateLangPack", Constructor: 0x56022f4d, Result: "Update", Function: false, Fields: []core.Field{{Name: "difference", Type: "LangPackDifference", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateLangPack_56022F4D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateLangPackTooLong", Constructor: 0x46560264, Result: "Update", Function: false, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateLangPackTooLong_46560264{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateLoginToken", Constructor: 0x564fe691, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateLoginToken_564FE691{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMessageID", Constructor: 0x4e90bfd6, Result: "Update", Function: false, Fields: []core.Field{{Name: "id", Type: "int", Flag: -1, Index: 0}, {Name: "random_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateMessageID_4E90BFD6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMessagePoll", Constructor: 0xd64c522b, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.1?Peer", Flag: 1, Index: 1}, {Name: "msg_id", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "top_msg_id", Type: "flags.2?int", Flag: 2, Index: 3}, {Name: "poll_id", Type: "long", Flag: -1, Index: 4}, {Name: "poll", Type: "flags.0?Poll", Flag: 0, Index: 5}, {Name: "results", Type: "PollResults", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorUpdateMessagePoll_D64C522B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateMessagePollVote", Constructor: 0x7699f014, Result: "Update", Function: false, Fields: []core.Field{{Name: "poll_id", Type: "long", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "options", Type: "Vector<bytes>", Flag: -1, Index: 2}, {Name: "positions", Type: "Vector<int>", Flag: -1, Index: 3}, {Name: "qts", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUpdateMessagePollVote_7699F014{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewAuthorization", Constructor: 0x8951abef, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unconfirmed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}, {Name: "date", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "device", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "location", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorUpdateNewAuthorization_8951ABEF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewChannelMessage", Constructor: 0x62ba04d9, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateNewChannelMessage_62BA04D9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewEncryptedMessage", Constructor: 0x12bcbd9a, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "EncryptedMessage", Flag: -1, Index: 0}, {Name: "qts", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateNewEncryptedMessage_12BCBD9A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewMessage", Constructor: 0x1f2b0afd, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateNewMessage_1F2B0AFD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewScheduledMessage", Constructor: 0x39a51dfb, Result: "Update", Function: false, Fields: []core.Field{{Name: "message", Type: "Message", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateNewScheduledMessage_39A51DFB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNewStickerSet", Constructor: 0x688a30aa, Result: "Update", Function: false, Fields: []core.Field{{Name: "stickerset", Type: "messages.StickerSet", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateNewStickerSet_688A30AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateNotifySettings", Constructor: 0xbec268ef, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "NotifyPeer", Flag: -1, Index: 0}, {Name: "notify_settings", Type: "PeerNotifySettings", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateNotifySettings_BEC268EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePeerLocated", Constructor: 0xb4afcfb0, Result: "Update", Function: false, Fields: []core.Field{{Name: "peers", Type: "Vector<PeerLocated>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdatePeerLocated_B4AFCFB0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePeerSettings", Constructor: 0x6a7e7366, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "settings", Type: "PeerSettings", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdatePeerSettings_6A7E7366{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePhoneCall", Constructor: 0xab0f6b1e, Result: "Update", Function: false, Fields: []core.Field{{Name: "phone_call", Type: "PhoneCall", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdatePhoneCall_AB0F6B1E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePinnedDialogs", Constructor: 0xfa0f3ca2, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "folder_id", Type: "flags.1?int", Flag: 1, Index: 1}, {Name: "order", Type: "flags.0?Vector<DialogPeer>", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorUpdatePinnedDialogs_FA0F3CA2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePrivacy", Constructor: 0xee3b272a, Result: "Update", Function: false, Fields: []core.Field{{Name: "key", Type: "PrivacyKey", Flag: -1, Index: 0}, {Name: "rules", Type: "Vector<PrivacyRule>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdatePrivacy_EE3B272A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updatePtsChanged", Constructor: 0x3354678f, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdatePtsChanged_3354678F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadChannelInbox", Constructor: 0x922e6e10, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "folder_id", Type: "flags.0?int", Flag: 0, Index: 1}, {Name: "channel_id", Type: "long", Flag: -1, Index: 2}, {Name: "max_id", Type: "int", Flag: -1, Index: 3}, {Name: "still_unread_count", Type: "int", Flag: -1, Index: 4}, {Name: "pts", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorUpdateReadChannelInbox_922E6E10{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadChannelOutbox", Constructor: 0xb75f99a9, Result: "Update", Function: false, Fields: []core.Field{{Name: "channel_id", Type: "long", Flag: -1, Index: 0}, {Name: "max_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateReadChannelOutbox_B75F99A9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadFeaturedStickers", Constructor: 0x571d2742, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateReadFeaturedStickers_571D2742{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadHistoryInbox", Constructor: 0x9e84bc99, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "folder_id", Type: "flags.0?int", Flag: 0, Index: 1}, {Name: "peer", Type: "Peer", Flag: -1, Index: 2}, {Name: "top_msg_id", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "max_id", Type: "int", Flag: -1, Index: 4}, {Name: "still_unread_count", Type: "int", Flag: -1, Index: 5}, {Name: "pts", Type: "int", Flag: -1, Index: 6}, {Name: "pts_count", Type: "int", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorUpdateReadHistoryInbox_9E84BC99{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadHistoryOutbox", Constructor: 0x2f2f21bf, Result: "Update", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "max_id", Type: "int", Flag: -1, Index: 1}, {Name: "pts", Type: "int", Flag: -1, Index: 2}, {Name: "pts_count", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateReadHistoryOutbox_2F2F21BF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateReadMessagesContents", Constructor: 0xf8227181, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "messages", Type: "Vector<int>", Flag: -1, Index: 1}, {Name: "pts", Type: "int", Flag: -1, Index: 2}, {Name: "pts_count", Type: "int", Flag: -1, Index: 3}, {Name: "date", Type: "flags.0?int", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorUpdateReadMessagesContents_F8227181{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateRecentStickers", Constructor: 0x9a422c20, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateRecentStickers_9A422C20{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateSavedGifs", Constructor: 0x9375341e, Result: "Update", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorUpdateSavedGifs_9375341E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateServiceNotification", Constructor: 0xebe46819, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "popup", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "invert_media", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "inbox_date", Type: "flags.1?int", Flag: 1, Index: 3}, {Name: "type", Type: "string", Flag: -1, Index: 4}, {Name: "message", Type: "string", Flag: -1, Index: 5}, {Name: "media", Type: "MessageMedia", Flag: -1, Index: 6}, {Name: "entities", Type: "Vector<MessageEntity>", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorUpdateServiceNotification_EBE46819{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStickerSets", Constructor: 0x31c24808, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "masks", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojis", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorUpdateStickerSets_31C24808{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateStickerSetsOrder", Constructor: 0x0bb2d201, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "masks", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojis", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "order", Type: "Vector<long>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateStickerSetsOrder_0BB2D201{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateTheme", Constructor: 0x8216fba3, Result: "Update", Function: false, Fields: []core.Field{{Name: "theme", Type: "Theme", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUpdateTheme_8216FBA3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateUserName", Constructor: 0xa7848924, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "first_name", Type: "string", Flag: -1, Index: 1}, {Name: "last_name", Type: "string", Flag: -1, Index: 2}, {Name: "usernames", Type: "Vector<Username>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateUserName_A7848924{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateUserPhone", Constructor: 0x05492a13, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "phone", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateUserPhone_05492A13{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateUserStatus", Constructor: 0xe5bdf8de, Result: "Update", Function: false, Fields: []core.Field{{Name: "user_id", Type: "long", Flag: -1, Index: 0}, {Name: "status", Type: "UserStatus", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUpdateUserStatus_E5BDF8DE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateUserTyping", Constructor: 0x2a17bf5c, Result: "Update", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "long", Flag: -1, Index: 1}, {Name: "top_msg_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "action", Type: "SendMessageAction", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorUpdateUserTyping_2A17BF5C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "updateWebPage", Constructor: 0x7f891213, Result: "Update", Function: false, Fields: []core.Field{{Name: "webpage", Type: "WebPage", Flag: -1, Index: 0}, {Name: "pts", Type: "int", Flag: -1, Index: 1}, {Name: "pts_count", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUpdateWebPage_7F891213{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "userFull", Constructor: 0xb90c2afd, Result: "UserFull", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "blocked", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "phone_calls_available", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "phone_calls_private", Type: "flags.5?true", Flag: 5, Index: 3}, {Name: "can_pin_message", Type: "flags.7?true", Flag: 7, Index: 4}, {Name: "has_scheduled", Type: "flags.12?true", Flag: 12, Index: 5}, {Name: "video_calls_available", Type: "flags.13?true", Flag: 13, Index: 6}, {Name: "voice_messages_forbidden", Type: "flags.20?true", Flag: 20, Index: 7}, {Name: "translations_disabled", Type: "flags.23?true", Flag: 23, Index: 8}, {Name: "stories_pinned_available", Type: "flags.26?true", Flag: 26, Index: 9}, {Name: "blocked_my_stories_from", Type: "flags.27?true", Flag: 27, Index: 10}, {Name: "wallpaper_overridden", Type: "flags.28?true", Flag: 28, Index: 11}, {Name: "contact_require_premium", Type: "flags.29?true", Flag: 29, Index: 12}, {Name: "read_dates_private", Type: "flags.30?true", Flag: 30, Index: 13}, {Name: "flags2", Type: "#", Flag: -1, Index: 14}, {Name: "sponsored_enabled", Type: "flags2.7?true", Flag: 7, Index: 15}, {Name: "can_view_revenue", Type: "flags2.9?true", Flag: 9, Index: 16}, {Name: "bot_can_manage_emoji_status", Type: "flags2.10?true", Flag: 10, Index: 17}, {Name: "display_gifts_button", Type: "flags2.16?true", Flag: 16, Index: 18}, {Name: "noforwards_my_enabled", Type: "flags2.23?true", Flag: 23, Index: 19}, {Name: "noforwards_peer_enabled", Type: "flags2.24?true", Flag: 24, Index: 20}, {Name: "unofficial_security_risk", Type: "flags2.26?true", Flag: 26, Index: 21}, {Name: "id", Type: "long", Flag: -1, Index: 22}, {Name: "about", Type: "flags.1?string", Flag: 1, Index: 23}, {Name: "settings", Type: "PeerSettings", Flag: -1, Index: 24}, {Name: "personal_photo", Type: "flags.21?Photo", Flag: 21, Index: 25}, {Name: "profile_photo", Type: "flags.2?Photo", Flag: 2, Index: 26}, {Name: "fallback_photo", Type: "flags.22?Photo", Flag: 22, Index: 27}, {Name: "notify_settings", Type: "PeerNotifySettings", Flag: -1, Index: 28}, {Name: "bot_info", Type: "flags.3?BotInfo", Flag: 3, Index: 29}, {Name: "pinned_msg_id", Type: "flags.6?int", Flag: 6, Index: 30}, {Name: "common_chats_count", Type: "int", Flag: -1, Index: 31}, {Name: "folder_id", Type: "flags.11?int", Flag: 11, Index: 32}, {Name: "ttl_period", Type: "flags.14?int", Flag: 14, Index: 33}, {Name: "theme", Type: "flags.15?ChatTheme", Flag: 15, Index: 34}, {Name: "private_forward_name", Type: "flags.16?string", Flag: 16, Index: 35}, {Name: "bot_group_admin_rights", Type: "flags.17?ChatAdminRights", Flag: 17, Index: 36}, {Name: "bot_broadcast_admin_rights", Type: "flags.18?ChatAdminRights", Flag: 18, Index: 37}, {Name: "wallpaper", Type: "flags.24?WallPaper", Flag: 24, Index: 38}, {Name: "stories", Type: "flags.25?PeerStories", Flag: 25, Index: 39}, {Name: "business_work_hours", Type: "flags2.0?BusinessWorkHours", Flag: 0, Index: 40}, {Name: "business_location", Type: "flags2.1?BusinessLocation", Flag: 1, Index: 41}, {Name: "business_greeting_message", Type: "flags2.2?BusinessGreetingMessage", Flag: 2, Index: 42}, {Name: "business_away_message", Type: "flags2.3?BusinessAwayMessage", Flag: 3, Index: 43}, {Name: "business_intro", Type: "flags2.4?BusinessIntro", Flag: 4, Index: 44}, {Name: "birthday", Type: "flags2.5?Birthday", Flag: 5, Index: 45}, {Name: "personal_channel_id", Type: "flags2.6?long", Flag: 6, Index: 46}, {Name: "personal_channel_message", Type: "flags2.6?int", Flag: 6, Index: 47}, {Name: "stargifts_count", Type: "flags2.8?int", Flag: 8, Index: 48}, {Name: "starref_program", Type: "flags2.11?StarRefProgram", Flag: 11, Index: 49}, {Name: "bot_verification", Type: "flags2.12?BotVerification", Flag: 12, Index: 50}, {Name: "send_paid_messages_stars", Type: "flags2.14?long", Flag: 14, Index: 51}, {Name: "disallowed_gifts", Type: "flags2.15?DisallowedGiftsSettings", Flag: 15, Index: 52}, {Name: "stars_rating", Type: "flags2.17?StarsRating", Flag: 17, Index: 53}, {Name: "stars_my_pending_rating", Type: "flags2.18?StarsRating", Flag: 18, Index: 54}, {Name: "stars_my_pending_rating_date", Type: "flags2.18?int", Flag: 18, Index: 55}, {Name: "main_tab", Type: "flags2.20?ProfileTab", Flag: 20, Index: 56}, {Name: "saved_music", Type: "flags2.21?Document", Flag: 21, Index: 57}, {Name: "note", Type: "flags2.22?TextWithEntities", Flag: 22, Index: 58}, {Name: "bot_manager_id", Type: "flags2.25?long", Flag: 25, Index: 59}, {Name: "wallet_card", Type: "flags2.19?wallet.Card", Flag: 19, Index: 60}, {Name: "share_theme", Type: "flags2.27?ShareTheme", Flag: 27, Index: 61}}}, func() core.Value { return &ConstructorUserFull_B90C2AFD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallPaper", Constructor: 0xa437c3ed, Result: "WallPaper", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "flags", Type: "#", Flag: -1, Index: 1}, {Name: "creator", Type: "flags.0?true", Flag: 0, Index: 2}, {Name: "default", Type: "flags.1?true", Flag: 1, Index: 3}, {Name: "pattern", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "dark", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "access_hash", Type: "long", Flag: -1, Index: 6}, {Name: "slug", Type: "string", Flag: -1, Index: 7}, {Name: "document", Type: "Document", Flag: -1, Index: 8}, {Name: "settings", Type: "flags.2?WallPaperSettings", Flag: 2, Index: 9}}}, func() core.Value { return &ConstructorWallPaper_A437C3ED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallPaperNoFile", Constructor: 0xe0804116, Result: "WallPaper", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "flags", Type: "#", Flag: -1, Index: 1}, {Name: "default", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "dark", Type: "flags.4?true", Flag: 4, Index: 3}, {Name: "settings", Type: "flags.2?WallPaperSettings", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorWallPaperNoFile_E0804116{} }); err != nil {
		return err
	}
	return nil
}
