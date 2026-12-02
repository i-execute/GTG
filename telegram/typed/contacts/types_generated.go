package contacts

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedContactsBlocked interface {
	core.Value
	isBoxedContactsBlocked()
}
type BoxedContactsContactBirthdays interface {
	core.Value
	isBoxedContactsContactBirthdays()
}
type BoxedContactsContacts interface {
	core.Value
	isBoxedContactsContacts()
}
type BoxedContactsFound interface {
	core.Value
	isBoxedContactsFound()
}
type BoxedContactsImportedContacts interface {
	core.Value
	isBoxedContactsImportedContacts()
}
type BoxedContactsResolvedPeer interface {
	core.Value
	isBoxedContactsResolvedPeer()
}
type BoxedContactsSponsoredPeers interface {
	core.Value
	isBoxedContactsSponsoredPeers()
}
type BoxedContactsTopPeers interface {
	core.Value
	isBoxedContactsTopPeers()
}

type MethodContactsAcceptContact_F831A20F struct {
	FId1 core.Value
}

func (*MethodContactsAcceptContact_F831A20F) TLID() uint32   { return 0xf831a20f }
func (*MethodContactsAcceptContact_F831A20F) TLName() string { return "contacts.acceptContact" }
func NewMethodContactsAcceptContact_F831A20F() *MethodContactsAcceptContact_F831A20F {
	return &MethodContactsAcceptContact_F831A20F{}
}

type MethodContactsAddContact_D9BA2E54 struct {
	FFlags1                    uint32
	FAddPhonePrivacyException2 bool
	FId3                       core.Value
	FFirstName4                core.String
	FLastName5                 core.String
	FPhone6                    core.String
	FNote7                     core.Value
}

func (*MethodContactsAddContact_D9BA2E54) TLID() uint32   { return 0xd9ba2e54 }
func (*MethodContactsAddContact_D9BA2E54) TLName() string { return "contacts.addContact" }
func NewMethodContactsAddContact_D9BA2E54() *MethodContactsAddContact_D9BA2E54 {
	return &MethodContactsAddContact_D9BA2E54{}
}

type MethodContactsBlock_2E2E8734 struct {
	FFlags1         uint32
	FMyStoriesFrom2 bool
	FId3            core.Value
}

func (*MethodContactsBlock_2E2E8734) TLID() uint32   { return 0x2e2e8734 }
func (*MethodContactsBlock_2E2E8734) TLName() string { return "contacts.block" }
func NewMethodContactsBlock_2E2E8734() *MethodContactsBlock_2E2E8734 {
	return &MethodContactsBlock_2E2E8734{}
}

type MethodContactsBlockFromReplies_29A8962C struct {
	FFlags1         uint32
	FDeleteMessage2 bool
	FDeleteHistory3 bool
	FReportSpam4    bool
	FMsgId5         int32
}

func (*MethodContactsBlockFromReplies_29A8962C) TLID() uint32   { return 0x29a8962c }
func (*MethodContactsBlockFromReplies_29A8962C) TLName() string { return "contacts.blockFromReplies" }
func NewMethodContactsBlockFromReplies_29A8962C() *MethodContactsBlockFromReplies_29A8962C {
	return &MethodContactsBlockFromReplies_29A8962C{}
}

type ConstructorContactsBlocked_0ADE1591 struct {
	FBlocked1 []core.Value
	FChats2   []core.Value
	FUsers3   []core.Value
}

func (*ConstructorContactsBlocked_0ADE1591) TLID() uint32            { return 0x0ade1591 }
func (*ConstructorContactsBlocked_0ADE1591) TLName() string          { return "contacts.blocked" }
func (*ConstructorContactsBlocked_0ADE1591) isBoxedContactsBlocked() {}
func NewConstructorContactsBlocked_0ADE1591() *ConstructorContactsBlocked_0ADE1591 {
	return &ConstructorContactsBlocked_0ADE1591{}
}

type ConstructorContactsBlockedSlice_E1664194 struct {
	FCount1   int32
	FBlocked2 []core.Value
	FChats3   []core.Value
	FUsers4   []core.Value
}

func (*ConstructorContactsBlockedSlice_E1664194) TLID() uint32            { return 0xe1664194 }
func (*ConstructorContactsBlockedSlice_E1664194) TLName() string          { return "contacts.blockedSlice" }
func (*ConstructorContactsBlockedSlice_E1664194) isBoxedContactsBlocked() {}
func NewConstructorContactsBlockedSlice_E1664194() *ConstructorContactsBlockedSlice_E1664194 {
	return &ConstructorContactsBlockedSlice_E1664194{}
}

type ConstructorContactsContactBirthdays_114FF30D struct {
	FContacts1 []core.Value
	FUsers2    []core.Value
}

func (*ConstructorContactsContactBirthdays_114FF30D) TLID() uint32 { return 0x114ff30d }
func (*ConstructorContactsContactBirthdays_114FF30D) TLName() string {
	return "contacts.contactBirthdays"
}
func (*ConstructorContactsContactBirthdays_114FF30D) isBoxedContactsContactBirthdays() {}
func NewConstructorContactsContactBirthdays_114FF30D() *ConstructorContactsContactBirthdays_114FF30D {
	return &ConstructorContactsContactBirthdays_114FF30D{}
}

type ConstructorContactsContacts_EAE87E42 struct {
	FContacts1   []core.Value
	FSavedCount2 int32
	FUsers3      []core.Value
}

func (*ConstructorContactsContacts_EAE87E42) TLID() uint32             { return 0xeae87e42 }
func (*ConstructorContactsContacts_EAE87E42) TLName() string           { return "contacts.contacts" }
func (*ConstructorContactsContacts_EAE87E42) isBoxedContactsContacts() {}
func NewConstructorContactsContacts_EAE87E42() *ConstructorContactsContacts_EAE87E42 {
	return &ConstructorContactsContacts_EAE87E42{}
}

type ConstructorContactsContactsNotModified_B74BA9D2 struct {
}

func (*ConstructorContactsContactsNotModified_B74BA9D2) TLID() uint32 { return 0xb74ba9d2 }
func (*ConstructorContactsContactsNotModified_B74BA9D2) TLName() string {
	return "contacts.contactsNotModified"
}
func (*ConstructorContactsContactsNotModified_B74BA9D2) isBoxedContactsContacts() {}
func NewConstructorContactsContactsNotModified_B74BA9D2() *ConstructorContactsContactsNotModified_B74BA9D2 {
	return &ConstructorContactsContactsNotModified_B74BA9D2{}
}

type MethodContactsDeleteByPhones_1013FD9E struct {
	FPhones1 []core.String
}

func (*MethodContactsDeleteByPhones_1013FD9E) TLID() uint32   { return 0x1013fd9e }
func (*MethodContactsDeleteByPhones_1013FD9E) TLName() string { return "contacts.deleteByPhones" }
func NewMethodContactsDeleteByPhones_1013FD9E() *MethodContactsDeleteByPhones_1013FD9E {
	return &MethodContactsDeleteByPhones_1013FD9E{}
}

type MethodContactsDeleteContacts_096A0E00 struct {
	FId1 []core.Value
}

func (*MethodContactsDeleteContacts_096A0E00) TLID() uint32   { return 0x096a0e00 }
func (*MethodContactsDeleteContacts_096A0E00) TLName() string { return "contacts.deleteContacts" }
func NewMethodContactsDeleteContacts_096A0E00() *MethodContactsDeleteContacts_096A0E00 {
	return &MethodContactsDeleteContacts_096A0E00{}
}

type MethodContactsEditCloseFriends_BA6705F0 struct {
	FId1 []int64
}

func (*MethodContactsEditCloseFriends_BA6705F0) TLID() uint32   { return 0xba6705f0 }
func (*MethodContactsEditCloseFriends_BA6705F0) TLName() string { return "contacts.editCloseFriends" }
func NewMethodContactsEditCloseFriends_BA6705F0() *MethodContactsEditCloseFriends_BA6705F0 {
	return &MethodContactsEditCloseFriends_BA6705F0{}
}

type MethodContactsExportContactToken_F8654027 struct {
}

func (*MethodContactsExportContactToken_F8654027) TLID() uint32 { return 0xf8654027 }
func (*MethodContactsExportContactToken_F8654027) TLName() string {
	return "contacts.exportContactToken"
}
func NewMethodContactsExportContactToken_F8654027() *MethodContactsExportContactToken_F8654027 {
	return &MethodContactsExportContactToken_F8654027{}
}

type MethodContactsExportNoPaidMessagesToken_83C586AE struct {
	FFlags1     uint32
	FRevoke2    bool
	FTemporary3 bool
}

func (*MethodContactsExportNoPaidMessagesToken_83C586AE) TLID() uint32 { return 0x83c586ae }
func (*MethodContactsExportNoPaidMessagesToken_83C586AE) TLName() string {
	return "contacts.exportNoPaidMessagesToken"
}
func NewMethodContactsExportNoPaidMessagesToken_83C586AE() *MethodContactsExportNoPaidMessagesToken_83C586AE {
	return &MethodContactsExportNoPaidMessagesToken_83C586AE{}
}

type ConstructorContactsFound_B3134D9D struct {
	FMyResults1 []core.Value
	FResults2   []core.Value
	FChats3     []core.Value
	FUsers4     []core.Value
}

func (*ConstructorContactsFound_B3134D9D) TLID() uint32          { return 0xb3134d9d }
func (*ConstructorContactsFound_B3134D9D) TLName() string        { return "contacts.found" }
func (*ConstructorContactsFound_B3134D9D) isBoxedContactsFound() {}
func NewConstructorContactsFound_B3134D9D() *ConstructorContactsFound_B3134D9D {
	return &ConstructorContactsFound_B3134D9D{}
}

type MethodContactsGetBirthdays_DAEDA864 struct {
}

func (*MethodContactsGetBirthdays_DAEDA864) TLID() uint32   { return 0xdaeda864 }
func (*MethodContactsGetBirthdays_DAEDA864) TLName() string { return "contacts.getBirthdays" }
func NewMethodContactsGetBirthdays_DAEDA864() *MethodContactsGetBirthdays_DAEDA864 {
	return &MethodContactsGetBirthdays_DAEDA864{}
}

type MethodContactsGetBlocked_9A868F80 struct {
	FFlags1         uint32
	FMyStoriesFrom2 bool
	FOffset3        int32
	FLimit4         int32
}

func (*MethodContactsGetBlocked_9A868F80) TLID() uint32   { return 0x9a868f80 }
func (*MethodContactsGetBlocked_9A868F80) TLName() string { return "contacts.getBlocked" }
func NewMethodContactsGetBlocked_9A868F80() *MethodContactsGetBlocked_9A868F80 {
	return &MethodContactsGetBlocked_9A868F80{}
}

type MethodContactsGetContactIDs_7ADC669D struct {
	FHash1 int64
}

func (*MethodContactsGetContactIDs_7ADC669D) TLID() uint32   { return 0x7adc669d }
func (*MethodContactsGetContactIDs_7ADC669D) TLName() string { return "contacts.getContactIDs" }
func NewMethodContactsGetContactIDs_7ADC669D() *MethodContactsGetContactIDs_7ADC669D {
	return &MethodContactsGetContactIDs_7ADC669D{}
}

type MethodContactsGetContacts_5DD69E12 struct {
	FHash1 int64
}

func (*MethodContactsGetContacts_5DD69E12) TLID() uint32   { return 0x5dd69e12 }
func (*MethodContactsGetContacts_5DD69E12) TLName() string { return "contacts.getContacts" }
func NewMethodContactsGetContacts_5DD69E12() *MethodContactsGetContacts_5DD69E12 {
	return &MethodContactsGetContacts_5DD69E12{}
}

type MethodContactsGetLocated_D348BC44 struct {
	FFlags1       uint32
	FBackground2  bool
	FGeoPoint3    core.Value
	FSelfExpires4 *int32
}

func (*MethodContactsGetLocated_D348BC44) TLID() uint32   { return 0xd348bc44 }
func (*MethodContactsGetLocated_D348BC44) TLName() string { return "contacts.getLocated" }
func NewMethodContactsGetLocated_D348BC44() *MethodContactsGetLocated_D348BC44 {
	return &MethodContactsGetLocated_D348BC44{}
}

type MethodContactsGetSaved_82F1E39F struct {
}

func (*MethodContactsGetSaved_82F1E39F) TLID() uint32   { return 0x82f1e39f }
func (*MethodContactsGetSaved_82F1E39F) TLName() string { return "contacts.getSaved" }
func NewMethodContactsGetSaved_82F1E39F() *MethodContactsGetSaved_82F1E39F {
	return &MethodContactsGetSaved_82F1E39F{}
}

type MethodContactsGetSponsoredPeers_B6C8C393 struct {
	FQ1 core.String
}

func (*MethodContactsGetSponsoredPeers_B6C8C393) TLID() uint32   { return 0xb6c8c393 }
func (*MethodContactsGetSponsoredPeers_B6C8C393) TLName() string { return "contacts.getSponsoredPeers" }
func NewMethodContactsGetSponsoredPeers_B6C8C393() *MethodContactsGetSponsoredPeers_B6C8C393 {
	return &MethodContactsGetSponsoredPeers_B6C8C393{}
}

type MethodContactsGetStatuses_C4A353EE struct {
}

func (*MethodContactsGetStatuses_C4A353EE) TLID() uint32   { return 0xc4a353ee }
func (*MethodContactsGetStatuses_C4A353EE) TLName() string { return "contacts.getStatuses" }
func NewMethodContactsGetStatuses_C4A353EE() *MethodContactsGetStatuses_C4A353EE {
	return &MethodContactsGetStatuses_C4A353EE{}
}

type MethodContactsGetTopPeers_973478B6 struct {
	FFlags1          uint32
	FCorrespondents2 bool
	FBotsPm3         bool
	FBotsInline4     bool
	FPhoneCalls5     bool
	FForwardUsers6   bool
	FForwardChats7   bool
	FGroups8         bool
	FChannels9       bool
	FBotsApp10       bool
	FBotsGuestchat11 bool
	FOffset12        int32
	FLimit13         int32
	FHash14          int64
}

func (*MethodContactsGetTopPeers_973478B6) TLID() uint32   { return 0x973478b6 }
func (*MethodContactsGetTopPeers_973478B6) TLName() string { return "contacts.getTopPeers" }
func NewMethodContactsGetTopPeers_973478B6() *MethodContactsGetTopPeers_973478B6 {
	return &MethodContactsGetTopPeers_973478B6{}
}

type MethodContactsImportContactToken_13005788 struct {
	FToken1 core.String
}

func (*MethodContactsImportContactToken_13005788) TLID() uint32 { return 0x13005788 }
func (*MethodContactsImportContactToken_13005788) TLName() string {
	return "contacts.importContactToken"
}
func NewMethodContactsImportContactToken_13005788() *MethodContactsImportContactToken_13005788 {
	return &MethodContactsImportContactToken_13005788{}
}

type MethodContactsImportContacts_2C800BE5 struct {
	FContacts1 []core.Value
}

func (*MethodContactsImportContacts_2C800BE5) TLID() uint32   { return 0x2c800be5 }
func (*MethodContactsImportContacts_2C800BE5) TLName() string { return "contacts.importContacts" }
func NewMethodContactsImportContacts_2C800BE5() *MethodContactsImportContacts_2C800BE5 {
	return &MethodContactsImportContacts_2C800BE5{}
}

type MethodContactsImportNoPaidMessagesToken_35A7C6CA struct {
	FUserId1 core.Value
	FToken2  core.String
}

func (*MethodContactsImportNoPaidMessagesToken_35A7C6CA) TLID() uint32 { return 0x35a7c6ca }
func (*MethodContactsImportNoPaidMessagesToken_35A7C6CA) TLName() string {
	return "contacts.importNoPaidMessagesToken"
}
func NewMethodContactsImportNoPaidMessagesToken_35A7C6CA() *MethodContactsImportNoPaidMessagesToken_35A7C6CA {
	return &MethodContactsImportNoPaidMessagesToken_35A7C6CA{}
}

type ConstructorContactsImportedContacts_77D01C3B struct {
	FImported1       []core.Value
	FPopularInvites2 []core.Value
	FRetryContacts3  []int64
	FUsers4          []core.Value
}

func (*ConstructorContactsImportedContacts_77D01C3B) TLID() uint32 { return 0x77d01c3b }
func (*ConstructorContactsImportedContacts_77D01C3B) TLName() string {
	return "contacts.importedContacts"
}
func (*ConstructorContactsImportedContacts_77D01C3B) isBoxedContactsImportedContacts() {}
func NewConstructorContactsImportedContacts_77D01C3B() *ConstructorContactsImportedContacts_77D01C3B {
	return &ConstructorContactsImportedContacts_77D01C3B{}
}

type MethodContactsResetSaved_879537F1 struct {
}

func (*MethodContactsResetSaved_879537F1) TLID() uint32   { return 0x879537f1 }
func (*MethodContactsResetSaved_879537F1) TLName() string { return "contacts.resetSaved" }
func NewMethodContactsResetSaved_879537F1() *MethodContactsResetSaved_879537F1 {
	return &MethodContactsResetSaved_879537F1{}
}

type MethodContactsResetTopPeerRating_1AE373AC struct {
	FCategory1 core.Value
	FPeer2     core.Value
}

func (*MethodContactsResetTopPeerRating_1AE373AC) TLID() uint32 { return 0x1ae373ac }
func (*MethodContactsResetTopPeerRating_1AE373AC) TLName() string {
	return "contacts.resetTopPeerRating"
}
func NewMethodContactsResetTopPeerRating_1AE373AC() *MethodContactsResetTopPeerRating_1AE373AC {
	return &MethodContactsResetTopPeerRating_1AE373AC{}
}

type MethodContactsResolvePhone_8AF94344 struct {
	FPhone1 core.String
}

func (*MethodContactsResolvePhone_8AF94344) TLID() uint32   { return 0x8af94344 }
func (*MethodContactsResolvePhone_8AF94344) TLName() string { return "contacts.resolvePhone" }
func NewMethodContactsResolvePhone_8AF94344() *MethodContactsResolvePhone_8AF94344 {
	return &MethodContactsResolvePhone_8AF94344{}
}

type MethodContactsResolveUsername_725AFBBC struct {
	FFlags1    uint32
	FUsername2 core.String
	FReferer3  *core.String
}

func (*MethodContactsResolveUsername_725AFBBC) TLID() uint32   { return 0x725afbbc }
func (*MethodContactsResolveUsername_725AFBBC) TLName() string { return "contacts.resolveUsername" }
func NewMethodContactsResolveUsername_725AFBBC() *MethodContactsResolveUsername_725AFBBC {
	return &MethodContactsResolveUsername_725AFBBC{}
}

type ConstructorContactsResolvedPeer_7F077AD9 struct {
	FPeer1  core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorContactsResolvedPeer_7F077AD9) TLID() uint32                 { return 0x7f077ad9 }
func (*ConstructorContactsResolvedPeer_7F077AD9) TLName() string               { return "contacts.resolvedPeer" }
func (*ConstructorContactsResolvedPeer_7F077AD9) isBoxedContactsResolvedPeer() {}
func NewConstructorContactsResolvedPeer_7F077AD9() *ConstructorContactsResolvedPeer_7F077AD9 {
	return &ConstructorContactsResolvedPeer_7F077AD9{}
}

type MethodContactsSearch_05F58D0F struct {
	FFlags1      uint32
	FBroadcasts2 bool
	FBots3       bool
	FQ4          core.String
	FLimit5      int32
}

func (*MethodContactsSearch_05F58D0F) TLID() uint32   { return 0x05f58d0f }
func (*MethodContactsSearch_05F58D0F) TLName() string { return "contacts.search" }
func NewMethodContactsSearch_05F58D0F() *MethodContactsSearch_05F58D0F {
	return &MethodContactsSearch_05F58D0F{}
}

type MethodContactsSetBlocked_94C65C76 struct {
	FFlags1         uint32
	FMyStoriesFrom2 bool
	FId3            []core.Value
	FLimit4         int32
}

func (*MethodContactsSetBlocked_94C65C76) TLID() uint32   { return 0x94c65c76 }
func (*MethodContactsSetBlocked_94C65C76) TLName() string { return "contacts.setBlocked" }
func NewMethodContactsSetBlocked_94C65C76() *MethodContactsSetBlocked_94C65C76 {
	return &MethodContactsSetBlocked_94C65C76{}
}

type ConstructorContactsSponsoredPeers_EB032884 struct {
	FPeers1 []core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorContactsSponsoredPeers_EB032884) TLID() uint32                   { return 0xeb032884 }
func (*ConstructorContactsSponsoredPeers_EB032884) TLName() string                 { return "contacts.sponsoredPeers" }
func (*ConstructorContactsSponsoredPeers_EB032884) isBoxedContactsSponsoredPeers() {}
func NewConstructorContactsSponsoredPeers_EB032884() *ConstructorContactsSponsoredPeers_EB032884 {
	return &ConstructorContactsSponsoredPeers_EB032884{}
}

type ConstructorContactsSponsoredPeersEmpty_EA32B4B1 struct {
}

func (*ConstructorContactsSponsoredPeersEmpty_EA32B4B1) TLID() uint32 { return 0xea32b4b1 }
func (*ConstructorContactsSponsoredPeersEmpty_EA32B4B1) TLName() string {
	return "contacts.sponsoredPeersEmpty"
}
func (*ConstructorContactsSponsoredPeersEmpty_EA32B4B1) isBoxedContactsSponsoredPeers() {}
func NewConstructorContactsSponsoredPeersEmpty_EA32B4B1() *ConstructorContactsSponsoredPeersEmpty_EA32B4B1 {
	return &ConstructorContactsSponsoredPeersEmpty_EA32B4B1{}
}

type MethodContactsToggleTopPeers_8514BDDA struct {
	FEnabled1 core.Value
}

func (*MethodContactsToggleTopPeers_8514BDDA) TLID() uint32   { return 0x8514bdda }
func (*MethodContactsToggleTopPeers_8514BDDA) TLName() string { return "contacts.toggleTopPeers" }
func NewMethodContactsToggleTopPeers_8514BDDA() *MethodContactsToggleTopPeers_8514BDDA {
	return &MethodContactsToggleTopPeers_8514BDDA{}
}

type ConstructorContactsTopPeers_70B772A8 struct {
	FCategories1 []core.Value
	FChats2      []core.Value
	FUsers3      []core.Value
}

func (*ConstructorContactsTopPeers_70B772A8) TLID() uint32             { return 0x70b772a8 }
func (*ConstructorContactsTopPeers_70B772A8) TLName() string           { return "contacts.topPeers" }
func (*ConstructorContactsTopPeers_70B772A8) isBoxedContactsTopPeers() {}
func NewConstructorContactsTopPeers_70B772A8() *ConstructorContactsTopPeers_70B772A8 {
	return &ConstructorContactsTopPeers_70B772A8{}
}

type ConstructorContactsTopPeersDisabled_B52C939D struct {
}

func (*ConstructorContactsTopPeersDisabled_B52C939D) TLID() uint32 { return 0xb52c939d }
func (*ConstructorContactsTopPeersDisabled_B52C939D) TLName() string {
	return "contacts.topPeersDisabled"
}
func (*ConstructorContactsTopPeersDisabled_B52C939D) isBoxedContactsTopPeers() {}
func NewConstructorContactsTopPeersDisabled_B52C939D() *ConstructorContactsTopPeersDisabled_B52C939D {
	return &ConstructorContactsTopPeersDisabled_B52C939D{}
}

type ConstructorContactsTopPeersNotModified_DE266EF5 struct {
}

func (*ConstructorContactsTopPeersNotModified_DE266EF5) TLID() uint32 { return 0xde266ef5 }
func (*ConstructorContactsTopPeersNotModified_DE266EF5) TLName() string {
	return "contacts.topPeersNotModified"
}
func (*ConstructorContactsTopPeersNotModified_DE266EF5) isBoxedContactsTopPeers() {}
func NewConstructorContactsTopPeersNotModified_DE266EF5() *ConstructorContactsTopPeersNotModified_DE266EF5 {
	return &ConstructorContactsTopPeersNotModified_DE266EF5{}
}

type MethodContactsUnblock_B550D328 struct {
	FFlags1         uint32
	FMyStoriesFrom2 bool
	FId3            core.Value
}

func (*MethodContactsUnblock_B550D328) TLID() uint32   { return 0xb550d328 }
func (*MethodContactsUnblock_B550D328) TLName() string { return "contacts.unblock" }
func NewMethodContactsUnblock_B550D328() *MethodContactsUnblock_B550D328 {
	return &MethodContactsUnblock_B550D328{}
}

type MethodContactsUpdateContactNote_139F63FB struct {
	FId1   core.Value
	FNote2 core.Value
}

func (*MethodContactsUpdateContactNote_139F63FB) TLID() uint32   { return 0x139f63fb }
func (*MethodContactsUpdateContactNote_139F63FB) TLName() string { return "contacts.updateContactNote" }
func NewMethodContactsUpdateContactNote_139F63FB() *MethodContactsUpdateContactNote_139F63FB {
	return &MethodContactsUpdateContactNote_139F63FB{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "contacts.acceptContact", Constructor: 0xf831a20f, Result: "Updates", Function: true, Fields: []core.Field{{Name: "id", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsAcceptContact_F831A20F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.addContact", Constructor: 0xd9ba2e54, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "add_phone_privacy_exception", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "InputUser", Flag: -1, Index: 2}, {Name: "first_name", Type: "string", Flag: -1, Index: 3}, {Name: "last_name", Type: "string", Flag: -1, Index: 4}, {Name: "phone", Type: "string", Flag: -1, Index: 5}, {Name: "note", Type: "flags.1?TextWithEntities", Flag: 1, Index: 6}}}, func() core.Value { return &MethodContactsAddContact_D9BA2E54{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.block", Constructor: 0x2e2e8734, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "my_stories_from", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodContactsBlock_2E2E8734{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.blockFromReplies", Constructor: 0x29a8962c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "delete_message", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "delete_history", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "report_spam", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "msg_id", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodContactsBlockFromReplies_29A8962C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.blocked", Constructor: 0x0ade1591, Result: "contacts.Blocked", Function: false, Fields: []core.Field{{Name: "blocked", Type: "Vector<PeerBlocked>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorContactsBlocked_0ADE1591{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.blockedSlice", Constructor: 0xe1664194, Result: "contacts.Blocked", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "blocked", Type: "Vector<PeerBlocked>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorContactsBlockedSlice_E1664194{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.contactBirthdays", Constructor: 0x114ff30d, Result: "contacts.ContactBirthdays", Function: false, Fields: []core.Field{{Name: "contacts", Type: "Vector<ContactBirthday>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorContactsContactBirthdays_114FF30D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.contacts", Constructor: 0xeae87e42, Result: "contacts.Contacts", Function: false, Fields: []core.Field{{Name: "contacts", Type: "Vector<Contact>", Flag: -1, Index: 0}, {Name: "saved_count", Type: "int", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorContactsContacts_EAE87E42{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.contactsNotModified", Constructor: 0xb74ba9d2, Result: "contacts.Contacts", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorContactsContactsNotModified_B74BA9D2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.deleteByPhones", Constructor: 0x1013fd9e, Result: "Bool", Function: true, Fields: []core.Field{{Name: "phones", Type: "Vector<string>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsDeleteByPhones_1013FD9E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.deleteContacts", Constructor: 0x096a0e00, Result: "Updates", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<InputUser>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsDeleteContacts_096A0E00{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.editCloseFriends", Constructor: 0xba6705f0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsEditCloseFriends_BA6705F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.exportContactToken", Constructor: 0xf8654027, Result: "ExportedContactToken", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodContactsExportContactToken_F8654027{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.exportNoPaidMessagesToken", Constructor: 0x83c586ae, Result: "ExportedNoPaidMessagesToken", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoke", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "temporary", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &MethodContactsExportNoPaidMessagesToken_83C586AE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.found", Constructor: 0xb3134d9d, Result: "contacts.Found", Function: false, Fields: []core.Field{{Name: "my_results", Type: "Vector<Peer>", Flag: -1, Index: 0}, {Name: "results", Type: "Vector<Peer>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorContactsFound_B3134D9D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getBirthdays", Constructor: 0xdaeda864, Result: "contacts.ContactBirthdays", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodContactsGetBirthdays_DAEDA864{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getBlocked", Constructor: 0x9a868f80, Result: "contacts.Blocked", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "my_stories_from", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "offset", Type: "int", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodContactsGetBlocked_9A868F80{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getContactIDs", Constructor: 0x7adc669d, Result: "Vector<int>", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsGetContactIDs_7ADC669D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getContacts", Constructor: 0x5dd69e12, Result: "contacts.Contacts", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsGetContacts_5DD69E12{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getLocated", Constructor: 0xd348bc44, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "background", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "geo_point", Type: "InputGeoPoint", Flag: -1, Index: 2}, {Name: "self_expires", Type: "flags.0?int", Flag: 0, Index: 3}}}, func() core.Value { return &MethodContactsGetLocated_D348BC44{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getSaved", Constructor: 0x82f1e39f, Result: "Vector<SavedContact>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodContactsGetSaved_82F1E39F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getSponsoredPeers", Constructor: 0xb6c8c393, Result: "contacts.SponsoredPeers", Function: true, Fields: []core.Field{{Name: "q", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsGetSponsoredPeers_B6C8C393{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getStatuses", Constructor: 0xc4a353ee, Result: "Vector<ContactStatus>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodContactsGetStatuses_C4A353EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.getTopPeers", Constructor: 0x973478b6, Result: "contacts.TopPeers", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "correspondents", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "bots_pm", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "bots_inline", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "phone_calls", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "forward_users", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "forward_chats", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "groups", Type: "flags.10?true", Flag: 10, Index: 7}, {Name: "channels", Type: "flags.15?true", Flag: 15, Index: 8}, {Name: "bots_app", Type: "flags.16?true", Flag: 16, Index: 9}, {Name: "bots_guestchat", Type: "flags.17?true", Flag: 17, Index: 10}, {Name: "offset", Type: "int", Flag: -1, Index: 11}, {Name: "limit", Type: "int", Flag: -1, Index: 12}, {Name: "hash", Type: "long", Flag: -1, Index: 13}}}, func() core.Value { return &MethodContactsGetTopPeers_973478B6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.importContactToken", Constructor: 0x13005788, Result: "User", Function: true, Fields: []core.Field{{Name: "token", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsImportContactToken_13005788{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.importContacts", Constructor: 0x2c800be5, Result: "contacts.ImportedContacts", Function: true, Fields: []core.Field{{Name: "contacts", Type: "Vector<InputContact>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsImportContacts_2C800BE5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.importNoPaidMessagesToken", Constructor: 0x35a7c6ca, Result: "User", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "token", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodContactsImportNoPaidMessagesToken_35A7C6CA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.importedContacts", Constructor: 0x77d01c3b, Result: "contacts.ImportedContacts", Function: false, Fields: []core.Field{{Name: "imported", Type: "Vector<ImportedContact>", Flag: -1, Index: 0}, {Name: "popular_invites", Type: "Vector<PopularContact>", Flag: -1, Index: 1}, {Name: "retry_contacts", Type: "Vector<long>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorContactsImportedContacts_77D01C3B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.resetSaved", Constructor: 0x879537f1, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodContactsResetSaved_879537F1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.resetTopPeerRating", Constructor: 0x1ae373ac, Result: "Bool", Function: true, Fields: []core.Field{{Name: "category", Type: "TopPeerCategory", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodContactsResetTopPeerRating_1AE373AC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.resolvePhone", Constructor: 0x8af94344, Result: "contacts.ResolvedPeer", Function: true, Fields: []core.Field{{Name: "phone", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsResolvePhone_8AF94344{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.resolveUsername", Constructor: 0x725afbbc, Result: "contacts.ResolvedPeer", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "username", Type: "string", Flag: -1, Index: 1}, {Name: "referer", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &MethodContactsResolveUsername_725AFBBC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.resolvedPeer", Constructor: 0x7f077ad9, Result: "contacts.ResolvedPeer", Function: false, Fields: []core.Field{{Name: "peer", Type: "Peer", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorContactsResolvedPeer_7F077AD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.search", Constructor: 0x05f58d0f, Result: "contacts.Found", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "broadcasts", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "bots", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "q", Type: "string", Flag: -1, Index: 3}, {Name: "limit", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodContactsSearch_05F58D0F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.setBlocked", Constructor: 0x94c65c76, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "my_stories_from", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "Vector<InputPeer>", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodContactsSetBlocked_94C65C76{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.sponsoredPeers", Constructor: 0xeb032884, Result: "contacts.SponsoredPeers", Function: false, Fields: []core.Field{{Name: "peers", Type: "Vector<SponsoredPeer>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorContactsSponsoredPeers_EB032884{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.sponsoredPeersEmpty", Constructor: 0xea32b4b1, Result: "contacts.SponsoredPeers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorContactsSponsoredPeersEmpty_EA32B4B1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.toggleTopPeers", Constructor: 0x8514bdda, Result: "Bool", Function: true, Fields: []core.Field{{Name: "enabled", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &MethodContactsToggleTopPeers_8514BDDA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.topPeers", Constructor: 0x70b772a8, Result: "contacts.TopPeers", Function: false, Fields: []core.Field{{Name: "categories", Type: "Vector<TopPeerCategoryPeers>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorContactsTopPeers_70B772A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.topPeersDisabled", Constructor: 0xb52c939d, Result: "contacts.TopPeers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorContactsTopPeersDisabled_B52C939D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.topPeersNotModified", Constructor: 0xde266ef5, Result: "contacts.TopPeers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorContactsTopPeersNotModified_DE266EF5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.unblock", Constructor: 0xb550d328, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "my_stories_from", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodContactsUnblock_B550D328{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "contacts.updateContactNote", Constructor: 0x139f63fb, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "note", Type: "TextWithEntities", Flag: -1, Index: 1}}}, func() core.Value { return &MethodContactsUpdateContactNote_139F63FB{} }); err != nil {
		return err
	}
	return nil
}
