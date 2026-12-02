package help

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedHelpAppConfig interface {
	core.Value
	isBoxedHelpAppConfig()
}
type BoxedHelpAppUpdate interface {
	core.Value
	isBoxedHelpAppUpdate()
}
type BoxedHelpConfigSimple interface {
	core.Value
	isBoxedHelpConfigSimple()
}
type BoxedHelpCountriesList interface {
	core.Value
	isBoxedHelpCountriesList()
}
type BoxedHelpCountry interface {
	core.Value
	isBoxedHelpCountry()
}
type BoxedHelpCountryCode interface {
	core.Value
	isBoxedHelpCountryCode()
}
type BoxedHelpDeepLinkInfo interface {
	core.Value
	isBoxedHelpDeepLinkInfo()
}
type BoxedHelpInviteText interface {
	core.Value
	isBoxedHelpInviteText()
}
type BoxedHelpPassportConfig interface {
	core.Value
	isBoxedHelpPassportConfig()
}
type BoxedHelpPeerColorOption interface {
	core.Value
	isBoxedHelpPeerColorOption()
}
type BoxedHelpPeerColorSet interface {
	core.Value
	isBoxedHelpPeerColorSet()
}
type BoxedHelpPeerColors interface {
	core.Value
	isBoxedHelpPeerColors()
}
type BoxedHelpPremiumPromo interface {
	core.Value
	isBoxedHelpPremiumPromo()
}
type BoxedHelpPromoData interface {
	core.Value
	isBoxedHelpPromoData()
}
type BoxedHelpRecentMeUrls interface {
	core.Value
	isBoxedHelpRecentMeUrls()
}
type BoxedHelpSupport interface {
	core.Value
	isBoxedHelpSupport()
}
type BoxedHelpSupportName interface {
	core.Value
	isBoxedHelpSupportName()
}
type BoxedHelpTermsOfService interface {
	core.Value
	isBoxedHelpTermsOfService()
}
type BoxedHelpTermsOfServiceUpdate interface {
	core.Value
	isBoxedHelpTermsOfServiceUpdate()
}
type BoxedHelpTimezonesList interface {
	core.Value
	isBoxedHelpTimezonesList()
}
type BoxedHelpUserInfo interface {
	core.Value
	isBoxedHelpUserInfo()
}

type MethodHelpAcceptTermsOfService_EE72F79A struct {
	FId1 core.Value
}

func (*MethodHelpAcceptTermsOfService_EE72F79A) TLID() uint32   { return 0xee72f79a }
func (*MethodHelpAcceptTermsOfService_EE72F79A) TLName() string { return "help.acceptTermsOfService" }
func NewMethodHelpAcceptTermsOfService_EE72F79A() *MethodHelpAcceptTermsOfService_EE72F79A {
	return &MethodHelpAcceptTermsOfService_EE72F79A{}
}

type ConstructorHelpAppConfig_DD18782E struct {
	FHash1   int32
	FConfig2 core.Value
}

func (*ConstructorHelpAppConfig_DD18782E) TLID() uint32          { return 0xdd18782e }
func (*ConstructorHelpAppConfig_DD18782E) TLName() string        { return "help.appConfig" }
func (*ConstructorHelpAppConfig_DD18782E) isBoxedHelpAppConfig() {}
func NewConstructorHelpAppConfig_DD18782E() *ConstructorHelpAppConfig_DD18782E {
	return &ConstructorHelpAppConfig_DD18782E{}
}

type ConstructorHelpAppConfigNotModified_7CDE641D struct {
}

func (*ConstructorHelpAppConfigNotModified_7CDE641D) TLID() uint32 { return 0x7cde641d }
func (*ConstructorHelpAppConfigNotModified_7CDE641D) TLName() string {
	return "help.appConfigNotModified"
}
func (*ConstructorHelpAppConfigNotModified_7CDE641D) isBoxedHelpAppConfig() {}
func NewConstructorHelpAppConfigNotModified_7CDE641D() *ConstructorHelpAppConfigNotModified_7CDE641D {
	return &ConstructorHelpAppConfigNotModified_7CDE641D{}
}

type ConstructorHelpAppUpdate_CCBBCE30 struct {
	FFlags1      uint32
	FCanNotSkip2 bool
	FId3         int32
	FVersion4    core.String
	FText5       core.String
	FEntities6   []core.Value
	FDocument7   core.Value
	FUrl8        *core.String
	FSticker9    core.Value
}

func (*ConstructorHelpAppUpdate_CCBBCE30) TLID() uint32          { return 0xccbbce30 }
func (*ConstructorHelpAppUpdate_CCBBCE30) TLName() string        { return "help.appUpdate" }
func (*ConstructorHelpAppUpdate_CCBBCE30) isBoxedHelpAppUpdate() {}
func NewConstructorHelpAppUpdate_CCBBCE30() *ConstructorHelpAppUpdate_CCBBCE30 {
	return &ConstructorHelpAppUpdate_CCBBCE30{}
}

type ConstructorHelpConfigSimple_5A592A6C struct {
	FDate1    int32
	FExpires2 int32
	FRules3   []core.Value
}

func (*ConstructorHelpConfigSimple_5A592A6C) TLID() uint32             { return 0x5a592a6c }
func (*ConstructorHelpConfigSimple_5A592A6C) TLName() string           { return "help.configSimple" }
func (*ConstructorHelpConfigSimple_5A592A6C) isBoxedHelpConfigSimple() {}
func NewConstructorHelpConfigSimple_5A592A6C() *ConstructorHelpConfigSimple_5A592A6C {
	return &ConstructorHelpConfigSimple_5A592A6C{}
}

type ConstructorHelpCountriesList_87D0759E struct {
	FCountries1 []core.Value
	FHash2      int32
}

func (*ConstructorHelpCountriesList_87D0759E) TLID() uint32              { return 0x87d0759e }
func (*ConstructorHelpCountriesList_87D0759E) TLName() string            { return "help.countriesList" }
func (*ConstructorHelpCountriesList_87D0759E) isBoxedHelpCountriesList() {}
func NewConstructorHelpCountriesList_87D0759E() *ConstructorHelpCountriesList_87D0759E {
	return &ConstructorHelpCountriesList_87D0759E{}
}

type ConstructorHelpCountriesListNotModified_93CC1F32 struct {
}

func (*ConstructorHelpCountriesListNotModified_93CC1F32) TLID() uint32 { return 0x93cc1f32 }
func (*ConstructorHelpCountriesListNotModified_93CC1F32) TLName() string {
	return "help.countriesListNotModified"
}
func (*ConstructorHelpCountriesListNotModified_93CC1F32) isBoxedHelpCountriesList() {}
func NewConstructorHelpCountriesListNotModified_93CC1F32() *ConstructorHelpCountriesListNotModified_93CC1F32 {
	return &ConstructorHelpCountriesListNotModified_93CC1F32{}
}

type ConstructorHelpCountry_C3878E23 struct {
	FFlags1        uint32
	FHidden2       bool
	FIso23         core.String
	FDefaultName4  core.String
	FName5         *core.String
	FCountryCodes6 []core.Value
}

func (*ConstructorHelpCountry_C3878E23) TLID() uint32        { return 0xc3878e23 }
func (*ConstructorHelpCountry_C3878E23) TLName() string      { return "help.country" }
func (*ConstructorHelpCountry_C3878E23) isBoxedHelpCountry() {}
func NewConstructorHelpCountry_C3878E23() *ConstructorHelpCountry_C3878E23 {
	return &ConstructorHelpCountry_C3878E23{}
}

type ConstructorHelpCountryCode_4203C5EF struct {
	FFlags1       uint32
	FCountryCode2 core.String
	FPrefixes3    *[]core.String
	FPatterns4    *[]core.String
}

func (*ConstructorHelpCountryCode_4203C5EF) TLID() uint32            { return 0x4203c5ef }
func (*ConstructorHelpCountryCode_4203C5EF) TLName() string          { return "help.countryCode" }
func (*ConstructorHelpCountryCode_4203C5EF) isBoxedHelpCountryCode() {}
func NewConstructorHelpCountryCode_4203C5EF() *ConstructorHelpCountryCode_4203C5EF {
	return &ConstructorHelpCountryCode_4203C5EF{}
}

type ConstructorHelpDeepLinkInfo_6A4EE832 struct {
	FFlags1     uint32
	FUpdateApp2 bool
	FMessage3   core.String
	FEntities4  *[]core.Value
}

func (*ConstructorHelpDeepLinkInfo_6A4EE832) TLID() uint32             { return 0x6a4ee832 }
func (*ConstructorHelpDeepLinkInfo_6A4EE832) TLName() string           { return "help.deepLinkInfo" }
func (*ConstructorHelpDeepLinkInfo_6A4EE832) isBoxedHelpDeepLinkInfo() {}
func NewConstructorHelpDeepLinkInfo_6A4EE832() *ConstructorHelpDeepLinkInfo_6A4EE832 {
	return &ConstructorHelpDeepLinkInfo_6A4EE832{}
}

type ConstructorHelpDeepLinkInfoEmpty_66AFA166 struct {
}

func (*ConstructorHelpDeepLinkInfoEmpty_66AFA166) TLID() uint32             { return 0x66afa166 }
func (*ConstructorHelpDeepLinkInfoEmpty_66AFA166) TLName() string           { return "help.deepLinkInfoEmpty" }
func (*ConstructorHelpDeepLinkInfoEmpty_66AFA166) isBoxedHelpDeepLinkInfo() {}
func NewConstructorHelpDeepLinkInfoEmpty_66AFA166() *ConstructorHelpDeepLinkInfoEmpty_66AFA166 {
	return &ConstructorHelpDeepLinkInfoEmpty_66AFA166{}
}

type MethodHelpDismissSuggestion_F50DBAA1 struct {
	FPeer1       core.Value
	FSuggestion2 core.String
}

func (*MethodHelpDismissSuggestion_F50DBAA1) TLID() uint32   { return 0xf50dbaa1 }
func (*MethodHelpDismissSuggestion_F50DBAA1) TLName() string { return "help.dismissSuggestion" }
func NewMethodHelpDismissSuggestion_F50DBAA1() *MethodHelpDismissSuggestion_F50DBAA1 {
	return &MethodHelpDismissSuggestion_F50DBAA1{}
}

type MethodHelpEditUserInfo_66B91B70 struct {
	FUserId1   core.Value
	FMessage2  core.String
	FEntities3 []core.Value
}

func (*MethodHelpEditUserInfo_66B91B70) TLID() uint32   { return 0x66b91b70 }
func (*MethodHelpEditUserInfo_66B91B70) TLName() string { return "help.editUserInfo" }
func NewMethodHelpEditUserInfo_66B91B70() *MethodHelpEditUserInfo_66B91B70 {
	return &MethodHelpEditUserInfo_66B91B70{}
}

type MethodHelpGetAppConfig_61E3F854 struct {
	FHash1 int32
}

func (*MethodHelpGetAppConfig_61E3F854) TLID() uint32   { return 0x61e3f854 }
func (*MethodHelpGetAppConfig_61E3F854) TLName() string { return "help.getAppConfig" }
func NewMethodHelpGetAppConfig_61E3F854() *MethodHelpGetAppConfig_61E3F854 {
	return &MethodHelpGetAppConfig_61E3F854{}
}

type MethodHelpGetAppUpdate_522D5A7D struct {
	FSource1 core.String
}

func (*MethodHelpGetAppUpdate_522D5A7D) TLID() uint32   { return 0x522d5a7d }
func (*MethodHelpGetAppUpdate_522D5A7D) TLName() string { return "help.getAppUpdate" }
func NewMethodHelpGetAppUpdate_522D5A7D() *MethodHelpGetAppUpdate_522D5A7D {
	return &MethodHelpGetAppUpdate_522D5A7D{}
}

type MethodHelpGetCdnConfig_52029342 struct {
}

func (*MethodHelpGetCdnConfig_52029342) TLID() uint32   { return 0x52029342 }
func (*MethodHelpGetCdnConfig_52029342) TLName() string { return "help.getCdnConfig" }
func NewMethodHelpGetCdnConfig_52029342() *MethodHelpGetCdnConfig_52029342 {
	return &MethodHelpGetCdnConfig_52029342{}
}

type MethodHelpGetConfig_C4F9186B struct {
}

func (*MethodHelpGetConfig_C4F9186B) TLID() uint32   { return 0xc4f9186b }
func (*MethodHelpGetConfig_C4F9186B) TLName() string { return "help.getConfig" }
func NewMethodHelpGetConfig_C4F9186B() *MethodHelpGetConfig_C4F9186B {
	return &MethodHelpGetConfig_C4F9186B{}
}

type MethodHelpGetCountriesList_735787A8 struct {
	FLangCode1 core.String
	FHash2     int32
}

func (*MethodHelpGetCountriesList_735787A8) TLID() uint32   { return 0x735787a8 }
func (*MethodHelpGetCountriesList_735787A8) TLName() string { return "help.getCountriesList" }
func NewMethodHelpGetCountriesList_735787A8() *MethodHelpGetCountriesList_735787A8 {
	return &MethodHelpGetCountriesList_735787A8{}
}

type MethodHelpGetDeepLinkInfo_3FEDC75F struct {
	FPath1 core.String
}

func (*MethodHelpGetDeepLinkInfo_3FEDC75F) TLID() uint32   { return 0x3fedc75f }
func (*MethodHelpGetDeepLinkInfo_3FEDC75F) TLName() string { return "help.getDeepLinkInfo" }
func NewMethodHelpGetDeepLinkInfo_3FEDC75F() *MethodHelpGetDeepLinkInfo_3FEDC75F {
	return &MethodHelpGetDeepLinkInfo_3FEDC75F{}
}

type MethodHelpGetInviteText_4D392343 struct {
}

func (*MethodHelpGetInviteText_4D392343) TLID() uint32   { return 0x4d392343 }
func (*MethodHelpGetInviteText_4D392343) TLName() string { return "help.getInviteText" }
func NewMethodHelpGetInviteText_4D392343() *MethodHelpGetInviteText_4D392343 {
	return &MethodHelpGetInviteText_4D392343{}
}

type MethodHelpGetNearestDc_1FB33026 struct {
}

func (*MethodHelpGetNearestDc_1FB33026) TLID() uint32   { return 0x1fb33026 }
func (*MethodHelpGetNearestDc_1FB33026) TLName() string { return "help.getNearestDc" }
func NewMethodHelpGetNearestDc_1FB33026() *MethodHelpGetNearestDc_1FB33026 {
	return &MethodHelpGetNearestDc_1FB33026{}
}

type MethodHelpGetPassportConfig_C661AD08 struct {
	FHash1 int32
}

func (*MethodHelpGetPassportConfig_C661AD08) TLID() uint32   { return 0xc661ad08 }
func (*MethodHelpGetPassportConfig_C661AD08) TLName() string { return "help.getPassportConfig" }
func NewMethodHelpGetPassportConfig_C661AD08() *MethodHelpGetPassportConfig_C661AD08 {
	return &MethodHelpGetPassportConfig_C661AD08{}
}

type MethodHelpGetPeerColors_DA80F42F struct {
	FHash1 int32
}

func (*MethodHelpGetPeerColors_DA80F42F) TLID() uint32   { return 0xda80f42f }
func (*MethodHelpGetPeerColors_DA80F42F) TLName() string { return "help.getPeerColors" }
func NewMethodHelpGetPeerColors_DA80F42F() *MethodHelpGetPeerColors_DA80F42F {
	return &MethodHelpGetPeerColors_DA80F42F{}
}

type MethodHelpGetPeerProfileColors_ABCFA9FD struct {
	FHash1 int32
}

func (*MethodHelpGetPeerProfileColors_ABCFA9FD) TLID() uint32   { return 0xabcfa9fd }
func (*MethodHelpGetPeerProfileColors_ABCFA9FD) TLName() string { return "help.getPeerProfileColors" }
func NewMethodHelpGetPeerProfileColors_ABCFA9FD() *MethodHelpGetPeerProfileColors_ABCFA9FD {
	return &MethodHelpGetPeerProfileColors_ABCFA9FD{}
}

type MethodHelpGetPremiumPromo_B81B93D4 struct {
}

func (*MethodHelpGetPremiumPromo_B81B93D4) TLID() uint32   { return 0xb81b93d4 }
func (*MethodHelpGetPremiumPromo_B81B93D4) TLName() string { return "help.getPremiumPromo" }
func NewMethodHelpGetPremiumPromo_B81B93D4() *MethodHelpGetPremiumPromo_B81B93D4 {
	return &MethodHelpGetPremiumPromo_B81B93D4{}
}

type MethodHelpGetPromoData_C0977421 struct {
}

func (*MethodHelpGetPromoData_C0977421) TLID() uint32   { return 0xc0977421 }
func (*MethodHelpGetPromoData_C0977421) TLName() string { return "help.getPromoData" }
func NewMethodHelpGetPromoData_C0977421() *MethodHelpGetPromoData_C0977421 {
	return &MethodHelpGetPromoData_C0977421{}
}

type MethodHelpGetRecentMeUrls_3DC0F114 struct {
	FReferer1 core.String
}

func (*MethodHelpGetRecentMeUrls_3DC0F114) TLID() uint32   { return 0x3dc0f114 }
func (*MethodHelpGetRecentMeUrls_3DC0F114) TLName() string { return "help.getRecentMeUrls" }
func NewMethodHelpGetRecentMeUrls_3DC0F114() *MethodHelpGetRecentMeUrls_3DC0F114 {
	return &MethodHelpGetRecentMeUrls_3DC0F114{}
}

type MethodHelpGetSupport_9CDF08CD struct {
}

func (*MethodHelpGetSupport_9CDF08CD) TLID() uint32   { return 0x9cdf08cd }
func (*MethodHelpGetSupport_9CDF08CD) TLName() string { return "help.getSupport" }
func NewMethodHelpGetSupport_9CDF08CD() *MethodHelpGetSupport_9CDF08CD {
	return &MethodHelpGetSupport_9CDF08CD{}
}

type MethodHelpGetSupportName_D360E72C struct {
}

func (*MethodHelpGetSupportName_D360E72C) TLID() uint32   { return 0xd360e72c }
func (*MethodHelpGetSupportName_D360E72C) TLName() string { return "help.getSupportName" }
func NewMethodHelpGetSupportName_D360E72C() *MethodHelpGetSupportName_D360E72C {
	return &MethodHelpGetSupportName_D360E72C{}
}

type MethodHelpGetTermsOfServiceUpdate_2CA51FD1 struct {
}

func (*MethodHelpGetTermsOfServiceUpdate_2CA51FD1) TLID() uint32 { return 0x2ca51fd1 }
func (*MethodHelpGetTermsOfServiceUpdate_2CA51FD1) TLName() string {
	return "help.getTermsOfServiceUpdate"
}
func NewMethodHelpGetTermsOfServiceUpdate_2CA51FD1() *MethodHelpGetTermsOfServiceUpdate_2CA51FD1 {
	return &MethodHelpGetTermsOfServiceUpdate_2CA51FD1{}
}

type MethodHelpGetTimezonesList_49B30240 struct {
	FHash1 int32
}

func (*MethodHelpGetTimezonesList_49B30240) TLID() uint32   { return 0x49b30240 }
func (*MethodHelpGetTimezonesList_49B30240) TLName() string { return "help.getTimezonesList" }
func NewMethodHelpGetTimezonesList_49B30240() *MethodHelpGetTimezonesList_49B30240 {
	return &MethodHelpGetTimezonesList_49B30240{}
}

type MethodHelpGetUserInfo_038A08D3 struct {
	FUserId1 core.Value
}

func (*MethodHelpGetUserInfo_038A08D3) TLID() uint32   { return 0x038a08d3 }
func (*MethodHelpGetUserInfo_038A08D3) TLName() string { return "help.getUserInfo" }
func NewMethodHelpGetUserInfo_038A08D3() *MethodHelpGetUserInfo_038A08D3 {
	return &MethodHelpGetUserInfo_038A08D3{}
}

type MethodHelpHidePromoData_1E251C95 struct {
	FPeer1 core.Value
}

func (*MethodHelpHidePromoData_1E251C95) TLID() uint32   { return 0x1e251c95 }
func (*MethodHelpHidePromoData_1E251C95) TLName() string { return "help.hidePromoData" }
func NewMethodHelpHidePromoData_1E251C95() *MethodHelpHidePromoData_1E251C95 {
	return &MethodHelpHidePromoData_1E251C95{}
}

type ConstructorHelpInviteText_18CB9F78 struct {
	FMessage1 core.String
}

func (*ConstructorHelpInviteText_18CB9F78) TLID() uint32           { return 0x18cb9f78 }
func (*ConstructorHelpInviteText_18CB9F78) TLName() string         { return "help.inviteText" }
func (*ConstructorHelpInviteText_18CB9F78) isBoxedHelpInviteText() {}
func NewConstructorHelpInviteText_18CB9F78() *ConstructorHelpInviteText_18CB9F78 {
	return &ConstructorHelpInviteText_18CB9F78{}
}

type ConstructorHelpNoAppUpdate_C45A6536 struct {
}

func (*ConstructorHelpNoAppUpdate_C45A6536) TLID() uint32          { return 0xc45a6536 }
func (*ConstructorHelpNoAppUpdate_C45A6536) TLName() string        { return "help.noAppUpdate" }
func (*ConstructorHelpNoAppUpdate_C45A6536) isBoxedHelpAppUpdate() {}
func NewConstructorHelpNoAppUpdate_C45A6536() *ConstructorHelpNoAppUpdate_C45A6536 {
	return &ConstructorHelpNoAppUpdate_C45A6536{}
}

type ConstructorHelpPassportConfig_A098D6AF struct {
	FHash1           int32
	FCountriesLangs2 core.Value
}

func (*ConstructorHelpPassportConfig_A098D6AF) TLID() uint32               { return 0xa098d6af }
func (*ConstructorHelpPassportConfig_A098D6AF) TLName() string             { return "help.passportConfig" }
func (*ConstructorHelpPassportConfig_A098D6AF) isBoxedHelpPassportConfig() {}
func NewConstructorHelpPassportConfig_A098D6AF() *ConstructorHelpPassportConfig_A098D6AF {
	return &ConstructorHelpPassportConfig_A098D6AF{}
}

type ConstructorHelpPassportConfigNotModified_BFB9F457 struct {
}

func (*ConstructorHelpPassportConfigNotModified_BFB9F457) TLID() uint32 { return 0xbfb9f457 }
func (*ConstructorHelpPassportConfigNotModified_BFB9F457) TLName() string {
	return "help.passportConfigNotModified"
}
func (*ConstructorHelpPassportConfigNotModified_BFB9F457) isBoxedHelpPassportConfig() {}
func NewConstructorHelpPassportConfigNotModified_BFB9F457() *ConstructorHelpPassportConfigNotModified_BFB9F457 {
	return &ConstructorHelpPassportConfigNotModified_BFB9F457{}
}

type ConstructorHelpPeerColorOption_ADEC6EBE struct {
	FFlags1           uint32
	FHidden2          bool
	FColorId3         int32
	FColors4          core.Value
	FDarkColors5      core.Value
	FChannelMinLevel6 *int32
	FGroupMinLevel7   *int32
}

func (*ConstructorHelpPeerColorOption_ADEC6EBE) TLID() uint32                { return 0xadec6ebe }
func (*ConstructorHelpPeerColorOption_ADEC6EBE) TLName() string              { return "help.peerColorOption" }
func (*ConstructorHelpPeerColorOption_ADEC6EBE) isBoxedHelpPeerColorOption() {}
func NewConstructorHelpPeerColorOption_ADEC6EBE() *ConstructorHelpPeerColorOption_ADEC6EBE {
	return &ConstructorHelpPeerColorOption_ADEC6EBE{}
}

type ConstructorHelpPeerColorProfileSet_767D61EB struct {
	FPaletteColors1 []int32
	FBgColors2      []int32
	FStoryColors3   []int32
}

func (*ConstructorHelpPeerColorProfileSet_767D61EB) TLID() uint32 { return 0x767d61eb }
func (*ConstructorHelpPeerColorProfileSet_767D61EB) TLName() string {
	return "help.peerColorProfileSet"
}
func (*ConstructorHelpPeerColorProfileSet_767D61EB) isBoxedHelpPeerColorSet() {}
func NewConstructorHelpPeerColorProfileSet_767D61EB() *ConstructorHelpPeerColorProfileSet_767D61EB {
	return &ConstructorHelpPeerColorProfileSet_767D61EB{}
}

type ConstructorHelpPeerColorSet_26219A58 struct {
	FColors1 []int32
}

func (*ConstructorHelpPeerColorSet_26219A58) TLID() uint32             { return 0x26219a58 }
func (*ConstructorHelpPeerColorSet_26219A58) TLName() string           { return "help.peerColorSet" }
func (*ConstructorHelpPeerColorSet_26219A58) isBoxedHelpPeerColorSet() {}
func NewConstructorHelpPeerColorSet_26219A58() *ConstructorHelpPeerColorSet_26219A58 {
	return &ConstructorHelpPeerColorSet_26219A58{}
}

type ConstructorHelpPeerColors_00F8ED08 struct {
	FHash1   int32
	FColors2 []core.Value
}

func (*ConstructorHelpPeerColors_00F8ED08) TLID() uint32           { return 0x00f8ed08 }
func (*ConstructorHelpPeerColors_00F8ED08) TLName() string         { return "help.peerColors" }
func (*ConstructorHelpPeerColors_00F8ED08) isBoxedHelpPeerColors() {}
func NewConstructorHelpPeerColors_00F8ED08() *ConstructorHelpPeerColors_00F8ED08 {
	return &ConstructorHelpPeerColors_00F8ED08{}
}

type ConstructorHelpPeerColorsNotModified_2BA1F5CE struct {
}

func (*ConstructorHelpPeerColorsNotModified_2BA1F5CE) TLID() uint32 { return 0x2ba1f5ce }
func (*ConstructorHelpPeerColorsNotModified_2BA1F5CE) TLName() string {
	return "help.peerColorsNotModified"
}
func (*ConstructorHelpPeerColorsNotModified_2BA1F5CE) isBoxedHelpPeerColors() {}
func NewConstructorHelpPeerColorsNotModified_2BA1F5CE() *ConstructorHelpPeerColorsNotModified_2BA1F5CE {
	return &ConstructorHelpPeerColorsNotModified_2BA1F5CE{}
}

type ConstructorHelpPremiumPromo_5334759C struct {
	FStatusText1     core.String
	FStatusEntities2 []core.Value
	FVideoSections3  []core.String
	FVideos4         []core.Value
	FPeriodOptions5  []core.Value
	FUsers6          []core.Value
}

func (*ConstructorHelpPremiumPromo_5334759C) TLID() uint32             { return 0x5334759c }
func (*ConstructorHelpPremiumPromo_5334759C) TLName() string           { return "help.premiumPromo" }
func (*ConstructorHelpPremiumPromo_5334759C) isBoxedHelpPremiumPromo() {}
func NewConstructorHelpPremiumPromo_5334759C() *ConstructorHelpPremiumPromo_5334759C {
	return &ConstructorHelpPremiumPromo_5334759C{}
}

type ConstructorHelpPromoData_08A4D87A struct {
	FFlags1                   uint32
	FProxy2                   bool
	FExpires3                 int32
	FPeer4                    core.Value
	FPsaType5                 *core.String
	FPsaMessage6              *core.String
	FPendingSuggestions7      []core.String
	FDismissedSuggestions8    []core.String
	FCustomPendingSuggestion9 core.Value
	FChats10                  []core.Value
	FUsers11                  []core.Value
}

func (*ConstructorHelpPromoData_08A4D87A) TLID() uint32          { return 0x08a4d87a }
func (*ConstructorHelpPromoData_08A4D87A) TLName() string        { return "help.promoData" }
func (*ConstructorHelpPromoData_08A4D87A) isBoxedHelpPromoData() {}
func NewConstructorHelpPromoData_08A4D87A() *ConstructorHelpPromoData_08A4D87A {
	return &ConstructorHelpPromoData_08A4D87A{}
}

type ConstructorHelpPromoDataEmpty_98F6AC75 struct {
	FExpires1 int32
}

func (*ConstructorHelpPromoDataEmpty_98F6AC75) TLID() uint32          { return 0x98f6ac75 }
func (*ConstructorHelpPromoDataEmpty_98F6AC75) TLName() string        { return "help.promoDataEmpty" }
func (*ConstructorHelpPromoDataEmpty_98F6AC75) isBoxedHelpPromoData() {}
func NewConstructorHelpPromoDataEmpty_98F6AC75() *ConstructorHelpPromoDataEmpty_98F6AC75 {
	return &ConstructorHelpPromoDataEmpty_98F6AC75{}
}

type ConstructorHelpRecentMeUrls_0E0310D7 struct {
	FUrls1  []core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorHelpRecentMeUrls_0E0310D7) TLID() uint32             { return 0x0e0310d7 }
func (*ConstructorHelpRecentMeUrls_0E0310D7) TLName() string           { return "help.recentMeUrls" }
func (*ConstructorHelpRecentMeUrls_0E0310D7) isBoxedHelpRecentMeUrls() {}
func NewConstructorHelpRecentMeUrls_0E0310D7() *ConstructorHelpRecentMeUrls_0E0310D7 {
	return &ConstructorHelpRecentMeUrls_0E0310D7{}
}

type MethodHelpSaveAppLog_6F02F748 struct {
	FEvents1 []core.Value
}

func (*MethodHelpSaveAppLog_6F02F748) TLID() uint32   { return 0x6f02f748 }
func (*MethodHelpSaveAppLog_6F02F748) TLName() string { return "help.saveAppLog" }
func NewMethodHelpSaveAppLog_6F02F748() *MethodHelpSaveAppLog_6F02F748 {
	return &MethodHelpSaveAppLog_6F02F748{}
}

type MethodHelpSetBotUpdatesStatus_EC22CFCD struct {
	FPendingUpdatesCount1 int32
	FMessage2             core.String
}

func (*MethodHelpSetBotUpdatesStatus_EC22CFCD) TLID() uint32   { return 0xec22cfcd }
func (*MethodHelpSetBotUpdatesStatus_EC22CFCD) TLName() string { return "help.setBotUpdatesStatus" }
func NewMethodHelpSetBotUpdatesStatus_EC22CFCD() *MethodHelpSetBotUpdatesStatus_EC22CFCD {
	return &MethodHelpSetBotUpdatesStatus_EC22CFCD{}
}

type ConstructorHelpSupport_17C6B5F6 struct {
	FPhoneNumber1 core.String
	FUser2        core.Value
}

func (*ConstructorHelpSupport_17C6B5F6) TLID() uint32        { return 0x17c6b5f6 }
func (*ConstructorHelpSupport_17C6B5F6) TLName() string      { return "help.support" }
func (*ConstructorHelpSupport_17C6B5F6) isBoxedHelpSupport() {}
func NewConstructorHelpSupport_17C6B5F6() *ConstructorHelpSupport_17C6B5F6 {
	return &ConstructorHelpSupport_17C6B5F6{}
}

type ConstructorHelpSupportName_8C05F1C9 struct {
	FName1 core.String
}

func (*ConstructorHelpSupportName_8C05F1C9) TLID() uint32            { return 0x8c05f1c9 }
func (*ConstructorHelpSupportName_8C05F1C9) TLName() string          { return "help.supportName" }
func (*ConstructorHelpSupportName_8C05F1C9) isBoxedHelpSupportName() {}
func NewConstructorHelpSupportName_8C05F1C9() *ConstructorHelpSupportName_8C05F1C9 {
	return &ConstructorHelpSupportName_8C05F1C9{}
}

type ConstructorHelpTermsOfService_780A0310 struct {
	FFlags1         uint32
	FPopup2         bool
	FId3            core.Value
	FText4          core.String
	FEntities5      []core.Value
	FMinAgeConfirm6 *int32
}

func (*ConstructorHelpTermsOfService_780A0310) TLID() uint32               { return 0x780a0310 }
func (*ConstructorHelpTermsOfService_780A0310) TLName() string             { return "help.termsOfService" }
func (*ConstructorHelpTermsOfService_780A0310) isBoxedHelpTermsOfService() {}
func NewConstructorHelpTermsOfService_780A0310() *ConstructorHelpTermsOfService_780A0310 {
	return &ConstructorHelpTermsOfService_780A0310{}
}

type ConstructorHelpTermsOfServiceUpdate_28ECF961 struct {
	FExpires1        int32
	FTermsOfService2 core.Value
}

func (*ConstructorHelpTermsOfServiceUpdate_28ECF961) TLID() uint32 { return 0x28ecf961 }
func (*ConstructorHelpTermsOfServiceUpdate_28ECF961) TLName() string {
	return "help.termsOfServiceUpdate"
}
func (*ConstructorHelpTermsOfServiceUpdate_28ECF961) isBoxedHelpTermsOfServiceUpdate() {}
func NewConstructorHelpTermsOfServiceUpdate_28ECF961() *ConstructorHelpTermsOfServiceUpdate_28ECF961 {
	return &ConstructorHelpTermsOfServiceUpdate_28ECF961{}
}

type ConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F struct {
	FExpires1 int32
}

func (*ConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F) TLID() uint32 { return 0xe3309f7f }
func (*ConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F) TLName() string {
	return "help.termsOfServiceUpdateEmpty"
}
func (*ConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F) isBoxedHelpTermsOfServiceUpdate() {}
func NewConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F() *ConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F {
	return &ConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F{}
}

type ConstructorHelpTimezonesList_7B74ED71 struct {
	FTimezones1 []core.Value
	FHash2      int32
}

func (*ConstructorHelpTimezonesList_7B74ED71) TLID() uint32              { return 0x7b74ed71 }
func (*ConstructorHelpTimezonesList_7B74ED71) TLName() string            { return "help.timezonesList" }
func (*ConstructorHelpTimezonesList_7B74ED71) isBoxedHelpTimezonesList() {}
func NewConstructorHelpTimezonesList_7B74ED71() *ConstructorHelpTimezonesList_7B74ED71 {
	return &ConstructorHelpTimezonesList_7B74ED71{}
}

type ConstructorHelpTimezonesListNotModified_970708CC struct {
}

func (*ConstructorHelpTimezonesListNotModified_970708CC) TLID() uint32 { return 0x970708cc }
func (*ConstructorHelpTimezonesListNotModified_970708CC) TLName() string {
	return "help.timezonesListNotModified"
}
func (*ConstructorHelpTimezonesListNotModified_970708CC) isBoxedHelpTimezonesList() {}
func NewConstructorHelpTimezonesListNotModified_970708CC() *ConstructorHelpTimezonesListNotModified_970708CC {
	return &ConstructorHelpTimezonesListNotModified_970708CC{}
}

type ConstructorHelpUserInfo_01EB3758 struct {
	FMessage1  core.String
	FEntities2 []core.Value
	FAuthor3   core.String
	FDate4     int32
}

func (*ConstructorHelpUserInfo_01EB3758) TLID() uint32         { return 0x01eb3758 }
func (*ConstructorHelpUserInfo_01EB3758) TLName() string       { return "help.userInfo" }
func (*ConstructorHelpUserInfo_01EB3758) isBoxedHelpUserInfo() {}
func NewConstructorHelpUserInfo_01EB3758() *ConstructorHelpUserInfo_01EB3758 {
	return &ConstructorHelpUserInfo_01EB3758{}
}

type ConstructorHelpUserInfoEmpty_F3AE2EED struct {
}

func (*ConstructorHelpUserInfoEmpty_F3AE2EED) TLID() uint32         { return 0xf3ae2eed }
func (*ConstructorHelpUserInfoEmpty_F3AE2EED) TLName() string       { return "help.userInfoEmpty" }
func (*ConstructorHelpUserInfoEmpty_F3AE2EED) isBoxedHelpUserInfo() {}
func NewConstructorHelpUserInfoEmpty_F3AE2EED() *ConstructorHelpUserInfoEmpty_F3AE2EED {
	return &ConstructorHelpUserInfoEmpty_F3AE2EED{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "help.acceptTermsOfService", Constructor: 0xee72f79a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "DataJSON", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpAcceptTermsOfService_EE72F79A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.appConfig", Constructor: 0xdd18782e, Result: "help.AppConfig", Function: false, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}, {Name: "config", Type: "JSONValue", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorHelpAppConfig_DD18782E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.appConfigNotModified", Constructor: 0x7cde641d, Result: "help.AppConfig", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpAppConfigNotModified_7CDE641D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.appUpdate", Constructor: 0xccbbce30, Result: "help.AppUpdate", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_not_skip", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "int", Flag: -1, Index: 2}, {Name: "version", Type: "string", Flag: -1, Index: 3}, {Name: "text", Type: "string", Flag: -1, Index: 4}, {Name: "entities", Type: "Vector<MessageEntity>", Flag: -1, Index: 5}, {Name: "document", Type: "flags.1?Document", Flag: 1, Index: 6}, {Name: "url", Type: "flags.2?string", Flag: 2, Index: 7}, {Name: "sticker", Type: "flags.3?Document", Flag: 3, Index: 8}}}, func() core.Value { return &ConstructorHelpAppUpdate_CCBBCE30{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.configSimple", Constructor: 0x5a592a6c, Result: "help.ConfigSimple", Function: false, Fields: []core.Field{{Name: "date", Type: "int", Flag: -1, Index: 0}, {Name: "expires", Type: "int", Flag: -1, Index: 1}, {Name: "rules", Type: "vector<AccessPointRule>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorHelpConfigSimple_5A592A6C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.countriesList", Constructor: 0x87d0759e, Result: "help.CountriesList", Function: false, Fields: []core.Field{{Name: "countries", Type: "Vector<help.Country>", Flag: -1, Index: 0}, {Name: "hash", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorHelpCountriesList_87D0759E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.countriesListNotModified", Constructor: 0x93cc1f32, Result: "help.CountriesList", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpCountriesListNotModified_93CC1F32{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.country", Constructor: 0xc3878e23, Result: "help.Country", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "hidden", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "iso2", Type: "string", Flag: -1, Index: 2}, {Name: "default_name", Type: "string", Flag: -1, Index: 3}, {Name: "name", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "country_codes", Type: "Vector<help.CountryCode>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorHelpCountry_C3878E23{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.countryCode", Constructor: 0x4203c5ef, Result: "help.CountryCode", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "country_code", Type: "string", Flag: -1, Index: 1}, {Name: "prefixes", Type: "flags.0?Vector<string>", Flag: 0, Index: 2}, {Name: "patterns", Type: "flags.1?Vector<string>", Flag: 1, Index: 3}}}, func() core.Value { return &ConstructorHelpCountryCode_4203C5EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.deepLinkInfo", Constructor: 0x6a4ee832, Result: "help.DeepLinkInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "update_app", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "message", Type: "string", Flag: -1, Index: 2}, {Name: "entities", Type: "flags.1?Vector<MessageEntity>", Flag: 1, Index: 3}}}, func() core.Value { return &ConstructorHelpDeepLinkInfo_6A4EE832{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.deepLinkInfoEmpty", Constructor: 0x66afa166, Result: "help.DeepLinkInfo", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpDeepLinkInfoEmpty_66AFA166{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.dismissSuggestion", Constructor: 0xf50dbaa1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "suggestion", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodHelpDismissSuggestion_F50DBAA1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.editUserInfo", Constructor: 0x66b91b70, Result: "help.UserInfo", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "message", Type: "string", Flag: -1, Index: 1}, {Name: "entities", Type: "Vector<MessageEntity>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodHelpEditUserInfo_66B91B70{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getAppConfig", Constructor: 0x61e3f854, Result: "help.AppConfig", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetAppConfig_61E3F854{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getAppUpdate", Constructor: 0x522d5a7d, Result: "help.AppUpdate", Function: true, Fields: []core.Field{{Name: "source", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetAppUpdate_522D5A7D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getCdnConfig", Constructor: 0x52029342, Result: "CdnConfig", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetCdnConfig_52029342{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getConfig", Constructor: 0xc4f9186b, Result: "Config", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetConfig_C4F9186B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getCountriesList", Constructor: 0x735787a8, Result: "help.CountriesList", Function: true, Fields: []core.Field{{Name: "lang_code", Type: "string", Flag: -1, Index: 0}, {Name: "hash", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodHelpGetCountriesList_735787A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getDeepLinkInfo", Constructor: 0x3fedc75f, Result: "help.DeepLinkInfo", Function: true, Fields: []core.Field{{Name: "path", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetDeepLinkInfo_3FEDC75F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getInviteText", Constructor: 0x4d392343, Result: "help.InviteText", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetInviteText_4D392343{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getNearestDc", Constructor: 0x1fb33026, Result: "NearestDc", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetNearestDc_1FB33026{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getPassportConfig", Constructor: 0xc661ad08, Result: "help.PassportConfig", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetPassportConfig_C661AD08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getPeerColors", Constructor: 0xda80f42f, Result: "help.PeerColors", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetPeerColors_DA80F42F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getPeerProfileColors", Constructor: 0xabcfa9fd, Result: "help.PeerColors", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetPeerProfileColors_ABCFA9FD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getPremiumPromo", Constructor: 0xb81b93d4, Result: "help.PremiumPromo", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetPremiumPromo_B81B93D4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getPromoData", Constructor: 0xc0977421, Result: "help.PromoData", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetPromoData_C0977421{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getRecentMeUrls", Constructor: 0x3dc0f114, Result: "help.RecentMeUrls", Function: true, Fields: []core.Field{{Name: "referer", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetRecentMeUrls_3DC0F114{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getSupport", Constructor: 0x9cdf08cd, Result: "help.Support", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetSupport_9CDF08CD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getSupportName", Constructor: 0xd360e72c, Result: "help.SupportName", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetSupportName_D360E72C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getTermsOfServiceUpdate", Constructor: 0x2ca51fd1, Result: "help.TermsOfServiceUpdate", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodHelpGetTermsOfServiceUpdate_2CA51FD1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getTimezonesList", Constructor: 0x49b30240, Result: "help.TimezonesList", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetTimezonesList_49B30240{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.getUserInfo", Constructor: 0x038a08d3, Result: "help.UserInfo", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpGetUserInfo_038A08D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.hidePromoData", Constructor: 0x1e251c95, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpHidePromoData_1E251C95{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.inviteText", Constructor: 0x18cb9f78, Result: "help.InviteText", Function: false, Fields: []core.Field{{Name: "message", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorHelpInviteText_18CB9F78{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.noAppUpdate", Constructor: 0xc45a6536, Result: "help.AppUpdate", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpNoAppUpdate_C45A6536{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.passportConfig", Constructor: 0xa098d6af, Result: "help.PassportConfig", Function: false, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}, {Name: "countries_langs", Type: "DataJSON", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorHelpPassportConfig_A098D6AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.passportConfigNotModified", Constructor: 0xbfb9f457, Result: "help.PassportConfig", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpPassportConfigNotModified_BFB9F457{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.peerColorOption", Constructor: 0xadec6ebe, Result: "help.PeerColorOption", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "hidden", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "color_id", Type: "int", Flag: -1, Index: 2}, {Name: "colors", Type: "flags.1?help.PeerColorSet", Flag: 1, Index: 3}, {Name: "dark_colors", Type: "flags.2?help.PeerColorSet", Flag: 2, Index: 4}, {Name: "channel_min_level", Type: "flags.3?int", Flag: 3, Index: 5}, {Name: "group_min_level", Type: "flags.4?int", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorHelpPeerColorOption_ADEC6EBE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.peerColorProfileSet", Constructor: 0x767d61eb, Result: "help.PeerColorSet", Function: false, Fields: []core.Field{{Name: "palette_colors", Type: "Vector<int>", Flag: -1, Index: 0}, {Name: "bg_colors", Type: "Vector<int>", Flag: -1, Index: 1}, {Name: "story_colors", Type: "Vector<int>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorHelpPeerColorProfileSet_767D61EB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.peerColorSet", Constructor: 0x26219a58, Result: "help.PeerColorSet", Function: false, Fields: []core.Field{{Name: "colors", Type: "Vector<int>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorHelpPeerColorSet_26219A58{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.peerColors", Constructor: 0x00f8ed08, Result: "help.PeerColors", Function: false, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}, {Name: "colors", Type: "Vector<help.PeerColorOption>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorHelpPeerColors_00F8ED08{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.peerColorsNotModified", Constructor: 0x2ba1f5ce, Result: "help.PeerColors", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpPeerColorsNotModified_2BA1F5CE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.premiumPromo", Constructor: 0x5334759c, Result: "help.PremiumPromo", Function: false, Fields: []core.Field{{Name: "status_text", Type: "string", Flag: -1, Index: 0}, {Name: "status_entities", Type: "Vector<MessageEntity>", Flag: -1, Index: 1}, {Name: "video_sections", Type: "Vector<string>", Flag: -1, Index: 2}, {Name: "videos", Type: "Vector<Document>", Flag: -1, Index: 3}, {Name: "period_options", Type: "Vector<PremiumSubscriptionOption>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorHelpPremiumPromo_5334759C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.promoData", Constructor: 0x08a4d87a, Result: "help.PromoData", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "proxy", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "expires", Type: "int", Flag: -1, Index: 2}, {Name: "peer", Type: "flags.3?Peer", Flag: 3, Index: 3}, {Name: "psa_type", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "psa_message", Type: "flags.2?string", Flag: 2, Index: 5}, {Name: "pending_suggestions", Type: "Vector<string>", Flag: -1, Index: 6}, {Name: "dismissed_suggestions", Type: "Vector<string>", Flag: -1, Index: 7}, {Name: "custom_pending_suggestion", Type: "flags.4?PendingSuggestion", Flag: 4, Index: 8}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 9}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 10}}}, func() core.Value { return &ConstructorHelpPromoData_08A4D87A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.promoDataEmpty", Constructor: 0x98f6ac75, Result: "help.PromoData", Function: false, Fields: []core.Field{{Name: "expires", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorHelpPromoDataEmpty_98F6AC75{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.recentMeUrls", Constructor: 0x0e0310d7, Result: "help.RecentMeUrls", Function: false, Fields: []core.Field{{Name: "urls", Type: "Vector<RecentMeUrl>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorHelpRecentMeUrls_0E0310D7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.saveAppLog", Constructor: 0x6f02f748, Result: "Bool", Function: true, Fields: []core.Field{{Name: "events", Type: "Vector<InputAppEvent>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodHelpSaveAppLog_6F02F748{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.setBotUpdatesStatus", Constructor: 0xec22cfcd, Result: "Bool", Function: true, Fields: []core.Field{{Name: "pending_updates_count", Type: "int", Flag: -1, Index: 0}, {Name: "message", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodHelpSetBotUpdatesStatus_EC22CFCD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.support", Constructor: 0x17c6b5f6, Result: "help.Support", Function: false, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "user", Type: "User", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorHelpSupport_17C6B5F6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.supportName", Constructor: 0x8c05f1c9, Result: "help.SupportName", Function: false, Fields: []core.Field{{Name: "name", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorHelpSupportName_8C05F1C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.termsOfService", Constructor: 0x780a0310, Result: "help.TermsOfService", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "popup", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "DataJSON", Flag: -1, Index: 2}, {Name: "text", Type: "string", Flag: -1, Index: 3}, {Name: "entities", Type: "Vector<MessageEntity>", Flag: -1, Index: 4}, {Name: "min_age_confirm", Type: "flags.1?int", Flag: 1, Index: 5}}}, func() core.Value { return &ConstructorHelpTermsOfService_780A0310{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.termsOfServiceUpdate", Constructor: 0x28ecf961, Result: "help.TermsOfServiceUpdate", Function: false, Fields: []core.Field{{Name: "expires", Type: "int", Flag: -1, Index: 0}, {Name: "terms_of_service", Type: "help.TermsOfService", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorHelpTermsOfServiceUpdate_28ECF961{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.termsOfServiceUpdateEmpty", Constructor: 0xe3309f7f, Result: "help.TermsOfServiceUpdate", Function: false, Fields: []core.Field{{Name: "expires", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorHelpTermsOfServiceUpdateEmpty_E3309F7F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.timezonesList", Constructor: 0x7b74ed71, Result: "help.TimezonesList", Function: false, Fields: []core.Field{{Name: "timezones", Type: "Vector<Timezone>", Flag: -1, Index: 0}, {Name: "hash", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorHelpTimezonesList_7B74ED71{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.timezonesListNotModified", Constructor: 0x970708cc, Result: "help.TimezonesList", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpTimezonesListNotModified_970708CC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.userInfo", Constructor: 0x01eb3758, Result: "help.UserInfo", Function: false, Fields: []core.Field{{Name: "message", Type: "string", Flag: -1, Index: 0}, {Name: "entities", Type: "Vector<MessageEntity>", Flag: -1, Index: 1}, {Name: "author", Type: "string", Flag: -1, Index: 2}, {Name: "date", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorHelpUserInfo_01EB3758{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "help.userInfoEmpty", Constructor: 0xf3ae2eed, Result: "help.UserInfo", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorHelpUserInfoEmpty_F3AE2EED{} }); err != nil {
		return err
	}
	return nil
}
