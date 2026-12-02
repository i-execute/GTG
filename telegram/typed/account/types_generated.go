package account

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedAccountAuthorizationForm interface {
	core.Value
	isBoxedAccountAuthorizationForm()
}
type BoxedAccountAuthorizations interface {
	core.Value
	isBoxedAccountAuthorizations()
}
type BoxedAccountAutoDownloadSettings interface {
	core.Value
	isBoxedAccountAutoDownloadSettings()
}
type BoxedAccountAutoSaveSettings interface {
	core.Value
	isBoxedAccountAutoSaveSettings()
}
type BoxedAccountBusinessChatLinks interface {
	core.Value
	isBoxedAccountBusinessChatLinks()
}
type BoxedAccountChatThemes interface {
	core.Value
	isBoxedAccountChatThemes()
}
type BoxedAccountConnectedBots interface {
	core.Value
	isBoxedAccountConnectedBots()
}
type BoxedAccountContentSettings interface {
	core.Value
	isBoxedAccountContentSettings()
}
type BoxedAccountEmailVerified interface {
	core.Value
	isBoxedAccountEmailVerified()
}
type BoxedAccountEmojiStatuses interface {
	core.Value
	isBoxedAccountEmojiStatuses()
}
type BoxedAccountPaidMessagesRevenue interface {
	core.Value
	isBoxedAccountPaidMessagesRevenue()
}
type BoxedAccountPasskeyRegistrationOptions interface {
	core.Value
	isBoxedAccountPasskeyRegistrationOptions()
}
type BoxedAccountPasskeys interface {
	core.Value
	isBoxedAccountPasskeys()
}
type BoxedAccountPassword interface {
	core.Value
	isBoxedAccountPassword()
}
type BoxedAccountPasswordInputSettings interface {
	core.Value
	isBoxedAccountPasswordInputSettings()
}
type BoxedAccountPasswordSettings interface {
	core.Value
	isBoxedAccountPasswordSettings()
}
type BoxedAccountPrivacyRules interface {
	core.Value
	isBoxedAccountPrivacyRules()
}
type BoxedAccountResetPasswordResult interface {
	core.Value
	isBoxedAccountResetPasswordResult()
}
type BoxedAccountResolvedBusinessChatLinks interface {
	core.Value
	isBoxedAccountResolvedBusinessChatLinks()
}
type BoxedAccountSavedMusicIds interface {
	core.Value
	isBoxedAccountSavedMusicIds()
}
type BoxedAccountSavedRingtone interface {
	core.Value
	isBoxedAccountSavedRingtone()
}
type BoxedAccountSavedRingtones interface {
	core.Value
	isBoxedAccountSavedRingtones()
}
type BoxedAccountSentEmailCode interface {
	core.Value
	isBoxedAccountSentEmailCode()
}
type BoxedAccountTakeout interface {
	core.Value
	isBoxedAccountTakeout()
}
type BoxedAccountThemes interface {
	core.Value
	isBoxedAccountThemes()
}
type BoxedAccountTmpPassword interface {
	core.Value
	isBoxedAccountTmpPassword()
}
type BoxedAccountWallPapers interface {
	core.Value
	isBoxedAccountWallPapers()
}
type BoxedAccountWebAuthorizations interface {
	core.Value
	isBoxedAccountWebAuthorizations()
}
type BoxedAccountWebBrowserSettings interface {
	core.Value
	isBoxedAccountWebBrowserSettings()
}

type MethodAccountAcceptAuthorization_F3ED4C73 struct {
	FBotId1       int64
	FScope2       core.String
	FPublicKey3   core.String
	FValueHashes4 []core.Value
	FCredentials5 core.Value
}

func (*MethodAccountAcceptAuthorization_F3ED4C73) TLID() uint32 { return 0xf3ed4c73 }
func (*MethodAccountAcceptAuthorization_F3ED4C73) TLName() string {
	return "account.acceptAuthorization"
}
func NewMethodAccountAcceptAuthorization_F3ED4C73() *MethodAccountAcceptAuthorization_F3ED4C73 {
	return &MethodAccountAcceptAuthorization_F3ED4C73{}
}

type ConstructorAccountAuthorizationForm_AD2E1CD8 struct {
	FFlags1            uint32
	FRequiredTypes2    []core.Value
	FValues3           []core.Value
	FErrors4           []core.Value
	FUsers5            []core.Value
	FPrivacyPolicyUrl6 *core.String
}

func (*ConstructorAccountAuthorizationForm_AD2E1CD8) TLID() uint32 { return 0xad2e1cd8 }
func (*ConstructorAccountAuthorizationForm_AD2E1CD8) TLName() string {
	return "account.authorizationForm"
}
func (*ConstructorAccountAuthorizationForm_AD2E1CD8) isBoxedAccountAuthorizationForm() {}
func NewConstructorAccountAuthorizationForm_AD2E1CD8() *ConstructorAccountAuthorizationForm_AD2E1CD8 {
	return &ConstructorAccountAuthorizationForm_AD2E1CD8{}
}

type ConstructorAccountAuthorizations_4BFF8EA0 struct {
	FAuthorizationTtlDays1 int32
	FAuthorizations2       []core.Value
}

func (*ConstructorAccountAuthorizations_4BFF8EA0) TLID() uint32                  { return 0x4bff8ea0 }
func (*ConstructorAccountAuthorizations_4BFF8EA0) TLName() string                { return "account.authorizations" }
func (*ConstructorAccountAuthorizations_4BFF8EA0) isBoxedAccountAuthorizations() {}
func NewConstructorAccountAuthorizations_4BFF8EA0() *ConstructorAccountAuthorizations_4BFF8EA0 {
	return &ConstructorAccountAuthorizations_4BFF8EA0{}
}

type ConstructorAccountAutoDownloadSettings_63CACF26 struct {
	FLow1    core.Value
	FMedium2 core.Value
	FHigh3   core.Value
}

func (*ConstructorAccountAutoDownloadSettings_63CACF26) TLID() uint32 { return 0x63cacf26 }
func (*ConstructorAccountAutoDownloadSettings_63CACF26) TLName() string {
	return "account.autoDownloadSettings"
}
func (*ConstructorAccountAutoDownloadSettings_63CACF26) isBoxedAccountAutoDownloadSettings() {}
func NewConstructorAccountAutoDownloadSettings_63CACF26() *ConstructorAccountAutoDownloadSettings_63CACF26 {
	return &ConstructorAccountAutoDownloadSettings_63CACF26{}
}

type ConstructorAccountAutoSaveSettings_4C3E069D struct {
	FUsersSettings1      core.Value
	FChatsSettings2      core.Value
	FBroadcastsSettings3 core.Value
	FExceptions4         []core.Value
	FChats5              []core.Value
	FUsers6              []core.Value
}

func (*ConstructorAccountAutoSaveSettings_4C3E069D) TLID() uint32 { return 0x4c3e069d }
func (*ConstructorAccountAutoSaveSettings_4C3E069D) TLName() string {
	return "account.autoSaveSettings"
}
func (*ConstructorAccountAutoSaveSettings_4C3E069D) isBoxedAccountAutoSaveSettings() {}
func NewConstructorAccountAutoSaveSettings_4C3E069D() *ConstructorAccountAutoSaveSettings_4C3E069D {
	return &ConstructorAccountAutoSaveSettings_4C3E069D{}
}

type ConstructorAccountBusinessChatLinks_EC43A2D1 struct {
	FLinks1 []core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorAccountBusinessChatLinks_EC43A2D1) TLID() uint32 { return 0xec43a2d1 }
func (*ConstructorAccountBusinessChatLinks_EC43A2D1) TLName() string {
	return "account.businessChatLinks"
}
func (*ConstructorAccountBusinessChatLinks_EC43A2D1) isBoxedAccountBusinessChatLinks() {}
func NewConstructorAccountBusinessChatLinks_EC43A2D1() *ConstructorAccountBusinessChatLinks_EC43A2D1 {
	return &ConstructorAccountBusinessChatLinks_EC43A2D1{}
}

type MethodAccountCancelPasswordEmail_C1CBD5B6 struct {
}

func (*MethodAccountCancelPasswordEmail_C1CBD5B6) TLID() uint32 { return 0xc1cbd5b6 }
func (*MethodAccountCancelPasswordEmail_C1CBD5B6) TLName() string {
	return "account.cancelPasswordEmail"
}
func NewMethodAccountCancelPasswordEmail_C1CBD5B6() *MethodAccountCancelPasswordEmail_C1CBD5B6 {
	return &MethodAccountCancelPasswordEmail_C1CBD5B6{}
}

type MethodAccountChangeAuthorizationSettings_40F48462 struct {
	FFlags1                     uint32
	FConfirmed2                 bool
	FHash3                      int64
	FEncryptedRequestsDisabled4 core.Value
	FCallRequestsDisabled5      core.Value
}

func (*MethodAccountChangeAuthorizationSettings_40F48462) TLID() uint32 { return 0x40f48462 }
func (*MethodAccountChangeAuthorizationSettings_40F48462) TLName() string {
	return "account.changeAuthorizationSettings"
}
func NewMethodAccountChangeAuthorizationSettings_40F48462() *MethodAccountChangeAuthorizationSettings_40F48462 {
	return &MethodAccountChangeAuthorizationSettings_40F48462{}
}

type MethodAccountChangePhone_70C32EDB struct {
	FPhoneNumber1   core.String
	FPhoneCodeHash2 core.String
	FPhoneCode3     core.String
}

func (*MethodAccountChangePhone_70C32EDB) TLID() uint32   { return 0x70c32edb }
func (*MethodAccountChangePhone_70C32EDB) TLName() string { return "account.changePhone" }
func NewMethodAccountChangePhone_70C32EDB() *MethodAccountChangePhone_70C32EDB {
	return &MethodAccountChangePhone_70C32EDB{}
}

type ConstructorAccountChatThemes_BE098173 struct {
	FFlags1      uint32
	FHash2       int64
	FThemes3     []core.Value
	FChats4      []core.Value
	FUsers5      []core.Value
	FNextOffset6 *core.String
}

func (*ConstructorAccountChatThemes_BE098173) TLID() uint32              { return 0xbe098173 }
func (*ConstructorAccountChatThemes_BE098173) TLName() string            { return "account.chatThemes" }
func (*ConstructorAccountChatThemes_BE098173) isBoxedAccountChatThemes() {}
func NewConstructorAccountChatThemes_BE098173() *ConstructorAccountChatThemes_BE098173 {
	return &ConstructorAccountChatThemes_BE098173{}
}

type ConstructorAccountChatThemesNotModified_E011E1C4 struct {
}

func (*ConstructorAccountChatThemesNotModified_E011E1C4) TLID() uint32 { return 0xe011e1c4 }
func (*ConstructorAccountChatThemesNotModified_E011E1C4) TLName() string {
	return "account.chatThemesNotModified"
}
func (*ConstructorAccountChatThemesNotModified_E011E1C4) isBoxedAccountChatThemes() {}
func NewConstructorAccountChatThemesNotModified_E011E1C4() *ConstructorAccountChatThemesNotModified_E011E1C4 {
	return &ConstructorAccountChatThemesNotModified_E011E1C4{}
}

type MethodAccountCheckUsername_2714D86C struct {
	FUsername1 core.String
}

func (*MethodAccountCheckUsername_2714D86C) TLID() uint32   { return 0x2714d86c }
func (*MethodAccountCheckUsername_2714D86C) TLName() string { return "account.checkUsername" }
func NewMethodAccountCheckUsername_2714D86C() *MethodAccountCheckUsername_2714D86C {
	return &MethodAccountCheckUsername_2714D86C{}
}

type MethodAccountClearRecentEmojiStatuses_18201AAE struct {
}

func (*MethodAccountClearRecentEmojiStatuses_18201AAE) TLID() uint32 { return 0x18201aae }
func (*MethodAccountClearRecentEmojiStatuses_18201AAE) TLName() string {
	return "account.clearRecentEmojiStatuses"
}
func NewMethodAccountClearRecentEmojiStatuses_18201AAE() *MethodAccountClearRecentEmojiStatuses_18201AAE {
	return &MethodAccountClearRecentEmojiStatuses_18201AAE{}
}

type MethodAccountConfirmBotConnection_67ED1F68 struct {
	FBotId1 core.Value
}

func (*MethodAccountConfirmBotConnection_67ED1F68) TLID() uint32 { return 0x67ed1f68 }
func (*MethodAccountConfirmBotConnection_67ED1F68) TLName() string {
	return "account.confirmBotConnection"
}
func NewMethodAccountConfirmBotConnection_67ED1F68() *MethodAccountConfirmBotConnection_67ED1F68 {
	return &MethodAccountConfirmBotConnection_67ED1F68{}
}

type MethodAccountConfirmPasswordEmail_8FDF1920 struct {
	FCode1 core.String
}

func (*MethodAccountConfirmPasswordEmail_8FDF1920) TLID() uint32 { return 0x8fdf1920 }
func (*MethodAccountConfirmPasswordEmail_8FDF1920) TLName() string {
	return "account.confirmPasswordEmail"
}
func NewMethodAccountConfirmPasswordEmail_8FDF1920() *MethodAccountConfirmPasswordEmail_8FDF1920 {
	return &MethodAccountConfirmPasswordEmail_8FDF1920{}
}

type MethodAccountConfirmPhone_5F2178C3 struct {
	FPhoneCodeHash1 core.String
	FPhoneCode2     core.String
}

func (*MethodAccountConfirmPhone_5F2178C3) TLID() uint32   { return 0x5f2178c3 }
func (*MethodAccountConfirmPhone_5F2178C3) TLName() string { return "account.confirmPhone" }
func NewMethodAccountConfirmPhone_5F2178C3() *MethodAccountConfirmPhone_5F2178C3 {
	return &MethodAccountConfirmPhone_5F2178C3{}
}

type ConstructorAccountConnectedBots_17D7F87B struct {
	FConnectedBots1 []core.Value
	FUsers2         []core.Value
}

func (*ConstructorAccountConnectedBots_17D7F87B) TLID() uint32                 { return 0x17d7f87b }
func (*ConstructorAccountConnectedBots_17D7F87B) TLName() string               { return "account.connectedBots" }
func (*ConstructorAccountConnectedBots_17D7F87B) isBoxedAccountConnectedBots() {}
func NewConstructorAccountConnectedBots_17D7F87B() *ConstructorAccountConnectedBots_17D7F87B {
	return &ConstructorAccountConnectedBots_17D7F87B{}
}

type ConstructorAccountContentSettings_57E28221 struct {
	FFlags1              uint32
	FSensitiveEnabled2   bool
	FSensitiveCanChange3 bool
}

func (*ConstructorAccountContentSettings_57E28221) TLID() uint32                   { return 0x57e28221 }
func (*ConstructorAccountContentSettings_57E28221) TLName() string                 { return "account.contentSettings" }
func (*ConstructorAccountContentSettings_57E28221) isBoxedAccountContentSettings() {}
func NewConstructorAccountContentSettings_57E28221() *ConstructorAccountContentSettings_57E28221 {
	return &ConstructorAccountContentSettings_57E28221{}
}

type MethodAccountCreateBusinessChatLink_8851E68E struct {
	FLink1 core.Value
}

func (*MethodAccountCreateBusinessChatLink_8851E68E) TLID() uint32 { return 0x8851e68e }
func (*MethodAccountCreateBusinessChatLink_8851E68E) TLName() string {
	return "account.createBusinessChatLink"
}
func NewMethodAccountCreateBusinessChatLink_8851E68E() *MethodAccountCreateBusinessChatLink_8851E68E {
	return &MethodAccountCreateBusinessChatLink_8851E68E{}
}

type MethodAccountCreateTheme_652E4400 struct {
	FFlags1    uint32
	FSlug2     core.String
	FTitle3    core.String
	FDocument4 core.Value
	FSettings5 *[]core.Value
}

func (*MethodAccountCreateTheme_652E4400) TLID() uint32   { return 0x652e4400 }
func (*MethodAccountCreateTheme_652E4400) TLName() string { return "account.createTheme" }
func NewMethodAccountCreateTheme_652E4400() *MethodAccountCreateTheme_652E4400 {
	return &MethodAccountCreateTheme_652E4400{}
}

type MethodAccountDeclinePasswordReset_4C9409F6 struct {
}

func (*MethodAccountDeclinePasswordReset_4C9409F6) TLID() uint32 { return 0x4c9409f6 }
func (*MethodAccountDeclinePasswordReset_4C9409F6) TLName() string {
	return "account.declinePasswordReset"
}
func NewMethodAccountDeclinePasswordReset_4C9409F6() *MethodAccountDeclinePasswordReset_4C9409F6 {
	return &MethodAccountDeclinePasswordReset_4C9409F6{}
}

type MethodAccountDeleteAccount_A2C0CF74 struct {
	FFlags1    uint32
	FReason2   core.String
	FPassword3 core.Value
}

func (*MethodAccountDeleteAccount_A2C0CF74) TLID() uint32   { return 0xa2c0cf74 }
func (*MethodAccountDeleteAccount_A2C0CF74) TLName() string { return "account.deleteAccount" }
func NewMethodAccountDeleteAccount_A2C0CF74() *MethodAccountDeleteAccount_A2C0CF74 {
	return &MethodAccountDeleteAccount_A2C0CF74{}
}

type MethodAccountDeleteAutoSaveExceptions_53BC0020 struct {
}

func (*MethodAccountDeleteAutoSaveExceptions_53BC0020) TLID() uint32 { return 0x53bc0020 }
func (*MethodAccountDeleteAutoSaveExceptions_53BC0020) TLName() string {
	return "account.deleteAutoSaveExceptions"
}
func NewMethodAccountDeleteAutoSaveExceptions_53BC0020() *MethodAccountDeleteAutoSaveExceptions_53BC0020 {
	return &MethodAccountDeleteAutoSaveExceptions_53BC0020{}
}

type MethodAccountDeleteBusinessChatLink_60073674 struct {
	FSlug1 core.String
}

func (*MethodAccountDeleteBusinessChatLink_60073674) TLID() uint32 { return 0x60073674 }
func (*MethodAccountDeleteBusinessChatLink_60073674) TLName() string {
	return "account.deleteBusinessChatLink"
}
func NewMethodAccountDeleteBusinessChatLink_60073674() *MethodAccountDeleteBusinessChatLink_60073674 {
	return &MethodAccountDeleteBusinessChatLink_60073674{}
}

type MethodAccountDeletePasskey_F5B5563F struct {
	FId1 core.String
}

func (*MethodAccountDeletePasskey_F5B5563F) TLID() uint32   { return 0xf5b5563f }
func (*MethodAccountDeletePasskey_F5B5563F) TLName() string { return "account.deletePasskey" }
func NewMethodAccountDeletePasskey_F5B5563F() *MethodAccountDeletePasskey_F5B5563F {
	return &MethodAccountDeletePasskey_F5B5563F{}
}

type MethodAccountDeleteSecureValue_B880BC4B struct {
	FTypes1 []core.Value
}

func (*MethodAccountDeleteSecureValue_B880BC4B) TLID() uint32   { return 0xb880bc4b }
func (*MethodAccountDeleteSecureValue_B880BC4B) TLName() string { return "account.deleteSecureValue" }
func NewMethodAccountDeleteSecureValue_B880BC4B() *MethodAccountDeleteSecureValue_B880BC4B {
	return &MethodAccountDeleteSecureValue_B880BC4B{}
}

type MethodAccountDeleteWebBrowserSettingsExceptions_86A0765D struct {
}

func (*MethodAccountDeleteWebBrowserSettingsExceptions_86A0765D) TLID() uint32 { return 0x86a0765d }
func (*MethodAccountDeleteWebBrowserSettingsExceptions_86A0765D) TLName() string {
	return "account.deleteWebBrowserSettingsExceptions"
}
func NewMethodAccountDeleteWebBrowserSettingsExceptions_86A0765D() *MethodAccountDeleteWebBrowserSettingsExceptions_86A0765D {
	return &MethodAccountDeleteWebBrowserSettingsExceptions_86A0765D{}
}

type MethodAccountDisablePeerConnectedBot_5E437ED9 struct {
	FPeer1 core.Value
}

func (*MethodAccountDisablePeerConnectedBot_5E437ED9) TLID() uint32 { return 0x5e437ed9 }
func (*MethodAccountDisablePeerConnectedBot_5E437ED9) TLName() string {
	return "account.disablePeerConnectedBot"
}
func NewMethodAccountDisablePeerConnectedBot_5E437ED9() *MethodAccountDisablePeerConnectedBot_5E437ED9 {
	return &MethodAccountDisablePeerConnectedBot_5E437ED9{}
}

type MethodAccountEditBusinessChatLink_8C3410AF struct {
	FSlug1 core.String
	FLink2 core.Value
}

func (*MethodAccountEditBusinessChatLink_8C3410AF) TLID() uint32 { return 0x8c3410af }
func (*MethodAccountEditBusinessChatLink_8C3410AF) TLName() string {
	return "account.editBusinessChatLink"
}
func NewMethodAccountEditBusinessChatLink_8C3410AF() *MethodAccountEditBusinessChatLink_8C3410AF {
	return &MethodAccountEditBusinessChatLink_8C3410AF{}
}

type ConstructorAccountEmailVerified_2B96CD1B struct {
	FEmail1 core.String
}

func (*ConstructorAccountEmailVerified_2B96CD1B) TLID() uint32                 { return 0x2b96cd1b }
func (*ConstructorAccountEmailVerified_2B96CD1B) TLName() string               { return "account.emailVerified" }
func (*ConstructorAccountEmailVerified_2B96CD1B) isBoxedAccountEmailVerified() {}
func NewConstructorAccountEmailVerified_2B96CD1B() *ConstructorAccountEmailVerified_2B96CD1B {
	return &ConstructorAccountEmailVerified_2B96CD1B{}
}

type ConstructorAccountEmailVerifiedLogin_E1BB0D61 struct {
	FEmail1    core.String
	FSentCode2 core.Value
}

func (*ConstructorAccountEmailVerifiedLogin_E1BB0D61) TLID() uint32 { return 0xe1bb0d61 }
func (*ConstructorAccountEmailVerifiedLogin_E1BB0D61) TLName() string {
	return "account.emailVerifiedLogin"
}
func (*ConstructorAccountEmailVerifiedLogin_E1BB0D61) isBoxedAccountEmailVerified() {}
func NewConstructorAccountEmailVerifiedLogin_E1BB0D61() *ConstructorAccountEmailVerifiedLogin_E1BB0D61 {
	return &ConstructorAccountEmailVerifiedLogin_E1BB0D61{}
}

type ConstructorAccountEmojiStatuses_90C467D1 struct {
	FHash1     int64
	FStatuses2 []core.Value
}

func (*ConstructorAccountEmojiStatuses_90C467D1) TLID() uint32                 { return 0x90c467d1 }
func (*ConstructorAccountEmojiStatuses_90C467D1) TLName() string               { return "account.emojiStatuses" }
func (*ConstructorAccountEmojiStatuses_90C467D1) isBoxedAccountEmojiStatuses() {}
func NewConstructorAccountEmojiStatuses_90C467D1() *ConstructorAccountEmojiStatuses_90C467D1 {
	return &ConstructorAccountEmojiStatuses_90C467D1{}
}

type ConstructorAccountEmojiStatusesNotModified_D08CE645 struct {
}

func (*ConstructorAccountEmojiStatusesNotModified_D08CE645) TLID() uint32 { return 0xd08ce645 }
func (*ConstructorAccountEmojiStatusesNotModified_D08CE645) TLName() string {
	return "account.emojiStatusesNotModified"
}
func (*ConstructorAccountEmojiStatusesNotModified_D08CE645) isBoxedAccountEmojiStatuses() {}
func NewConstructorAccountEmojiStatusesNotModified_D08CE645() *ConstructorAccountEmojiStatusesNotModified_D08CE645 {
	return &ConstructorAccountEmojiStatusesNotModified_D08CE645{}
}

type MethodAccountFinishTakeoutSession_1D2652EE struct {
	FFlags1   uint32
	FSuccess2 bool
}

func (*MethodAccountFinishTakeoutSession_1D2652EE) TLID() uint32 { return 0x1d2652ee }
func (*MethodAccountFinishTakeoutSession_1D2652EE) TLName() string {
	return "account.finishTakeoutSession"
}
func NewMethodAccountFinishTakeoutSession_1D2652EE() *MethodAccountFinishTakeoutSession_1D2652EE {
	return &MethodAccountFinishTakeoutSession_1D2652EE{}
}

type MethodAccountGetAccountTTL_08FC711D struct {
}

func (*MethodAccountGetAccountTTL_08FC711D) TLID() uint32   { return 0x08fc711d }
func (*MethodAccountGetAccountTTL_08FC711D) TLName() string { return "account.getAccountTTL" }
func NewMethodAccountGetAccountTTL_08FC711D() *MethodAccountGetAccountTTL_08FC711D {
	return &MethodAccountGetAccountTTL_08FC711D{}
}

type MethodAccountGetAllSecureValues_B288BC7D struct {
}

func (*MethodAccountGetAllSecureValues_B288BC7D) TLID() uint32   { return 0xb288bc7d }
func (*MethodAccountGetAllSecureValues_B288BC7D) TLName() string { return "account.getAllSecureValues" }
func NewMethodAccountGetAllSecureValues_B288BC7D() *MethodAccountGetAllSecureValues_B288BC7D {
	return &MethodAccountGetAllSecureValues_B288BC7D{}
}

type MethodAccountGetAuthorizationForm_A929597A struct {
	FBotId1     int64
	FScope2     core.String
	FPublicKey3 core.String
}

func (*MethodAccountGetAuthorizationForm_A929597A) TLID() uint32 { return 0xa929597a }
func (*MethodAccountGetAuthorizationForm_A929597A) TLName() string {
	return "account.getAuthorizationForm"
}
func NewMethodAccountGetAuthorizationForm_A929597A() *MethodAccountGetAuthorizationForm_A929597A {
	return &MethodAccountGetAuthorizationForm_A929597A{}
}

type MethodAccountGetAuthorizations_E320C158 struct {
}

func (*MethodAccountGetAuthorizations_E320C158) TLID() uint32   { return 0xe320c158 }
func (*MethodAccountGetAuthorizations_E320C158) TLName() string { return "account.getAuthorizations" }
func NewMethodAccountGetAuthorizations_E320C158() *MethodAccountGetAuthorizations_E320C158 {
	return &MethodAccountGetAuthorizations_E320C158{}
}

type MethodAccountGetAutoDownloadSettings_56DA0B3F struct {
}

func (*MethodAccountGetAutoDownloadSettings_56DA0B3F) TLID() uint32 { return 0x56da0b3f }
func (*MethodAccountGetAutoDownloadSettings_56DA0B3F) TLName() string {
	return "account.getAutoDownloadSettings"
}
func NewMethodAccountGetAutoDownloadSettings_56DA0B3F() *MethodAccountGetAutoDownloadSettings_56DA0B3F {
	return &MethodAccountGetAutoDownloadSettings_56DA0B3F{}
}

type MethodAccountGetAutoSaveSettings_ADCBBCDA struct {
}

func (*MethodAccountGetAutoSaveSettings_ADCBBCDA) TLID() uint32 { return 0xadcbbcda }
func (*MethodAccountGetAutoSaveSettings_ADCBBCDA) TLName() string {
	return "account.getAutoSaveSettings"
}
func NewMethodAccountGetAutoSaveSettings_ADCBBCDA() *MethodAccountGetAutoSaveSettings_ADCBBCDA {
	return &MethodAccountGetAutoSaveSettings_ADCBBCDA{}
}

type MethodAccountGetBotBusinessConnection_76A86270 struct {
	FConnectionId1 core.String
}

func (*MethodAccountGetBotBusinessConnection_76A86270) TLID() uint32 { return 0x76a86270 }
func (*MethodAccountGetBotBusinessConnection_76A86270) TLName() string {
	return "account.getBotBusinessConnection"
}
func NewMethodAccountGetBotBusinessConnection_76A86270() *MethodAccountGetBotBusinessConnection_76A86270 {
	return &MethodAccountGetBotBusinessConnection_76A86270{}
}

type MethodAccountGetBusinessChatLinks_6F70DDE1 struct {
}

func (*MethodAccountGetBusinessChatLinks_6F70DDE1) TLID() uint32 { return 0x6f70dde1 }
func (*MethodAccountGetBusinessChatLinks_6F70DDE1) TLName() string {
	return "account.getBusinessChatLinks"
}
func NewMethodAccountGetBusinessChatLinks_6F70DDE1() *MethodAccountGetBusinessChatLinks_6F70DDE1 {
	return &MethodAccountGetBusinessChatLinks_6F70DDE1{}
}

type MethodAccountGetChannelDefaultEmojiStatuses_7727A7D5 struct {
	FHash1 int64
}

func (*MethodAccountGetChannelDefaultEmojiStatuses_7727A7D5) TLID() uint32 { return 0x7727a7d5 }
func (*MethodAccountGetChannelDefaultEmojiStatuses_7727A7D5) TLName() string {
	return "account.getChannelDefaultEmojiStatuses"
}
func NewMethodAccountGetChannelDefaultEmojiStatuses_7727A7D5() *MethodAccountGetChannelDefaultEmojiStatuses_7727A7D5 {
	return &MethodAccountGetChannelDefaultEmojiStatuses_7727A7D5{}
}

type MethodAccountGetChannelRestrictedStatusEmojis_35A9E0D5 struct {
	FHash1 int64
}

func (*MethodAccountGetChannelRestrictedStatusEmojis_35A9E0D5) TLID() uint32 { return 0x35a9e0d5 }
func (*MethodAccountGetChannelRestrictedStatusEmojis_35A9E0D5) TLName() string {
	return "account.getChannelRestrictedStatusEmojis"
}
func NewMethodAccountGetChannelRestrictedStatusEmojis_35A9E0D5() *MethodAccountGetChannelRestrictedStatusEmojis_35A9E0D5 {
	return &MethodAccountGetChannelRestrictedStatusEmojis_35A9E0D5{}
}

type MethodAccountGetChatThemes_D638DE89 struct {
	FHash1 int64
}

func (*MethodAccountGetChatThemes_D638DE89) TLID() uint32   { return 0xd638de89 }
func (*MethodAccountGetChatThemes_D638DE89) TLName() string { return "account.getChatThemes" }
func NewMethodAccountGetChatThemes_D638DE89() *MethodAccountGetChatThemes_D638DE89 {
	return &MethodAccountGetChatThemes_D638DE89{}
}

type MethodAccountGetCollectibleEmojiStatuses_2E7B4543 struct {
	FHash1 int64
}

func (*MethodAccountGetCollectibleEmojiStatuses_2E7B4543) TLID() uint32 { return 0x2e7b4543 }
func (*MethodAccountGetCollectibleEmojiStatuses_2E7B4543) TLName() string {
	return "account.getCollectibleEmojiStatuses"
}
func NewMethodAccountGetCollectibleEmojiStatuses_2E7B4543() *MethodAccountGetCollectibleEmojiStatuses_2E7B4543 {
	return &MethodAccountGetCollectibleEmojiStatuses_2E7B4543{}
}

type MethodAccountGetConnectedBots_4EA4C80F struct {
}

func (*MethodAccountGetConnectedBots_4EA4C80F) TLID() uint32   { return 0x4ea4c80f }
func (*MethodAccountGetConnectedBots_4EA4C80F) TLName() string { return "account.getConnectedBots" }
func NewMethodAccountGetConnectedBots_4EA4C80F() *MethodAccountGetConnectedBots_4EA4C80F {
	return &MethodAccountGetConnectedBots_4EA4C80F{}
}

type MethodAccountGetContactSignUpNotification_9F07C728 struct {
}

func (*MethodAccountGetContactSignUpNotification_9F07C728) TLID() uint32 { return 0x9f07c728 }
func (*MethodAccountGetContactSignUpNotification_9F07C728) TLName() string {
	return "account.getContactSignUpNotification"
}
func NewMethodAccountGetContactSignUpNotification_9F07C728() *MethodAccountGetContactSignUpNotification_9F07C728 {
	return &MethodAccountGetContactSignUpNotification_9F07C728{}
}

type MethodAccountGetContentSettings_8B9B4DAE struct {
}

func (*MethodAccountGetContentSettings_8B9B4DAE) TLID() uint32   { return 0x8b9b4dae }
func (*MethodAccountGetContentSettings_8B9B4DAE) TLName() string { return "account.getContentSettings" }
func NewMethodAccountGetContentSettings_8B9B4DAE() *MethodAccountGetContentSettings_8B9B4DAE {
	return &MethodAccountGetContentSettings_8B9B4DAE{}
}

type MethodAccountGetDefaultBackgroundEmojis_A60AB9CE struct {
	FHash1 int64
}

func (*MethodAccountGetDefaultBackgroundEmojis_A60AB9CE) TLID() uint32 { return 0xa60ab9ce }
func (*MethodAccountGetDefaultBackgroundEmojis_A60AB9CE) TLName() string {
	return "account.getDefaultBackgroundEmojis"
}
func NewMethodAccountGetDefaultBackgroundEmojis_A60AB9CE() *MethodAccountGetDefaultBackgroundEmojis_A60AB9CE {
	return &MethodAccountGetDefaultBackgroundEmojis_A60AB9CE{}
}

type MethodAccountGetDefaultEmojiStatuses_D6753386 struct {
	FHash1 int64
}

func (*MethodAccountGetDefaultEmojiStatuses_D6753386) TLID() uint32 { return 0xd6753386 }
func (*MethodAccountGetDefaultEmojiStatuses_D6753386) TLName() string {
	return "account.getDefaultEmojiStatuses"
}
func NewMethodAccountGetDefaultEmojiStatuses_D6753386() *MethodAccountGetDefaultEmojiStatuses_D6753386 {
	return &MethodAccountGetDefaultEmojiStatuses_D6753386{}
}

type MethodAccountGetDefaultGroupPhotoEmojis_915860AE struct {
	FHash1 int64
}

func (*MethodAccountGetDefaultGroupPhotoEmojis_915860AE) TLID() uint32 { return 0x915860ae }
func (*MethodAccountGetDefaultGroupPhotoEmojis_915860AE) TLName() string {
	return "account.getDefaultGroupPhotoEmojis"
}
func NewMethodAccountGetDefaultGroupPhotoEmojis_915860AE() *MethodAccountGetDefaultGroupPhotoEmojis_915860AE {
	return &MethodAccountGetDefaultGroupPhotoEmojis_915860AE{}
}

type MethodAccountGetDefaultProfilePhotoEmojis_E2750328 struct {
	FHash1 int64
}

func (*MethodAccountGetDefaultProfilePhotoEmojis_E2750328) TLID() uint32 { return 0xe2750328 }
func (*MethodAccountGetDefaultProfilePhotoEmojis_E2750328) TLName() string {
	return "account.getDefaultProfilePhotoEmojis"
}
func NewMethodAccountGetDefaultProfilePhotoEmojis_E2750328() *MethodAccountGetDefaultProfilePhotoEmojis_E2750328 {
	return &MethodAccountGetDefaultProfilePhotoEmojis_E2750328{}
}

type MethodAccountGetGlobalPrivacySettings_EB2B4CF6 struct {
}

func (*MethodAccountGetGlobalPrivacySettings_EB2B4CF6) TLID() uint32 { return 0xeb2b4cf6 }
func (*MethodAccountGetGlobalPrivacySettings_EB2B4CF6) TLName() string {
	return "account.getGlobalPrivacySettings"
}
func NewMethodAccountGetGlobalPrivacySettings_EB2B4CF6() *MethodAccountGetGlobalPrivacySettings_EB2B4CF6 {
	return &MethodAccountGetGlobalPrivacySettings_EB2B4CF6{}
}

type MethodAccountGetMultiWallPapers_65AD71DC struct {
	FWallpapers1 []core.Value
}

func (*MethodAccountGetMultiWallPapers_65AD71DC) TLID() uint32   { return 0x65ad71dc }
func (*MethodAccountGetMultiWallPapers_65AD71DC) TLName() string { return "account.getMultiWallPapers" }
func NewMethodAccountGetMultiWallPapers_65AD71DC() *MethodAccountGetMultiWallPapers_65AD71DC {
	return &MethodAccountGetMultiWallPapers_65AD71DC{}
}

type MethodAccountGetNotifyExceptions_53577479 struct {
	FFlags1          uint32
	FCompareSound2   bool
	FCompareStories3 bool
	FPeer4           core.Value
}

func (*MethodAccountGetNotifyExceptions_53577479) TLID() uint32 { return 0x53577479 }
func (*MethodAccountGetNotifyExceptions_53577479) TLName() string {
	return "account.getNotifyExceptions"
}
func NewMethodAccountGetNotifyExceptions_53577479() *MethodAccountGetNotifyExceptions_53577479 {
	return &MethodAccountGetNotifyExceptions_53577479{}
}

type MethodAccountGetNotifySettings_12B3AD31 struct {
	FPeer1 core.Value
}

func (*MethodAccountGetNotifySettings_12B3AD31) TLID() uint32   { return 0x12b3ad31 }
func (*MethodAccountGetNotifySettings_12B3AD31) TLName() string { return "account.getNotifySettings" }
func NewMethodAccountGetNotifySettings_12B3AD31() *MethodAccountGetNotifySettings_12B3AD31 {
	return &MethodAccountGetNotifySettings_12B3AD31{}
}

type MethodAccountGetPaidMessagesRevenue_19BA4A67 struct {
	FFlags1      uint32
	FParentPeer2 core.Value
	FUserId3     core.Value
}

func (*MethodAccountGetPaidMessagesRevenue_19BA4A67) TLID() uint32 { return 0x19ba4a67 }
func (*MethodAccountGetPaidMessagesRevenue_19BA4A67) TLName() string {
	return "account.getPaidMessagesRevenue"
}
func NewMethodAccountGetPaidMessagesRevenue_19BA4A67() *MethodAccountGetPaidMessagesRevenue_19BA4A67 {
	return &MethodAccountGetPaidMessagesRevenue_19BA4A67{}
}

type MethodAccountGetPasskeys_EA1F0C52 struct {
}

func (*MethodAccountGetPasskeys_EA1F0C52) TLID() uint32   { return 0xea1f0c52 }
func (*MethodAccountGetPasskeys_EA1F0C52) TLName() string { return "account.getPasskeys" }
func NewMethodAccountGetPasskeys_EA1F0C52() *MethodAccountGetPasskeys_EA1F0C52 {
	return &MethodAccountGetPasskeys_EA1F0C52{}
}

type MethodAccountGetPassword_548A30F5 struct {
}

func (*MethodAccountGetPassword_548A30F5) TLID() uint32   { return 0x548a30f5 }
func (*MethodAccountGetPassword_548A30F5) TLName() string { return "account.getPassword" }
func NewMethodAccountGetPassword_548A30F5() *MethodAccountGetPassword_548A30F5 {
	return &MethodAccountGetPassword_548A30F5{}
}

type MethodAccountGetPasswordSettings_9CD4EAF9 struct {
	FPassword1 core.Value
}

func (*MethodAccountGetPasswordSettings_9CD4EAF9) TLID() uint32 { return 0x9cd4eaf9 }
func (*MethodAccountGetPasswordSettings_9CD4EAF9) TLName() string {
	return "account.getPasswordSettings"
}
func NewMethodAccountGetPasswordSettings_9CD4EAF9() *MethodAccountGetPasswordSettings_9CD4EAF9 {
	return &MethodAccountGetPasswordSettings_9CD4EAF9{}
}

type MethodAccountGetPrivacy_DADBC950 struct {
	FKey1 core.Value
}

func (*MethodAccountGetPrivacy_DADBC950) TLID() uint32   { return 0xdadbc950 }
func (*MethodAccountGetPrivacy_DADBC950) TLName() string { return "account.getPrivacy" }
func NewMethodAccountGetPrivacy_DADBC950() *MethodAccountGetPrivacy_DADBC950 {
	return &MethodAccountGetPrivacy_DADBC950{}
}

type MethodAccountGetReactionsNotifySettings_06DD654C struct {
}

func (*MethodAccountGetReactionsNotifySettings_06DD654C) TLID() uint32 { return 0x06dd654c }
func (*MethodAccountGetReactionsNotifySettings_06DD654C) TLName() string {
	return "account.getReactionsNotifySettings"
}
func NewMethodAccountGetReactionsNotifySettings_06DD654C() *MethodAccountGetReactionsNotifySettings_06DD654C {
	return &MethodAccountGetReactionsNotifySettings_06DD654C{}
}

type MethodAccountGetRecentEmojiStatuses_0F578105 struct {
	FHash1 int64
}

func (*MethodAccountGetRecentEmojiStatuses_0F578105) TLID() uint32 { return 0x0f578105 }
func (*MethodAccountGetRecentEmojiStatuses_0F578105) TLName() string {
	return "account.getRecentEmojiStatuses"
}
func NewMethodAccountGetRecentEmojiStatuses_0F578105() *MethodAccountGetRecentEmojiStatuses_0F578105 {
	return &MethodAccountGetRecentEmojiStatuses_0F578105{}
}

type MethodAccountGetSavedMusicIds_E09D5FAF struct {
	FHash1 int64
}

func (*MethodAccountGetSavedMusicIds_E09D5FAF) TLID() uint32   { return 0xe09d5faf }
func (*MethodAccountGetSavedMusicIds_E09D5FAF) TLName() string { return "account.getSavedMusicIds" }
func NewMethodAccountGetSavedMusicIds_E09D5FAF() *MethodAccountGetSavedMusicIds_E09D5FAF {
	return &MethodAccountGetSavedMusicIds_E09D5FAF{}
}

type MethodAccountGetSavedRingtones_E1902288 struct {
	FHash1 int64
}

func (*MethodAccountGetSavedRingtones_E1902288) TLID() uint32   { return 0xe1902288 }
func (*MethodAccountGetSavedRingtones_E1902288) TLName() string { return "account.getSavedRingtones" }
func NewMethodAccountGetSavedRingtones_E1902288() *MethodAccountGetSavedRingtones_E1902288 {
	return &MethodAccountGetSavedRingtones_E1902288{}
}

type MethodAccountGetSecureValue_73665BC2 struct {
	FTypes1 []core.Value
}

func (*MethodAccountGetSecureValue_73665BC2) TLID() uint32   { return 0x73665bc2 }
func (*MethodAccountGetSecureValue_73665BC2) TLName() string { return "account.getSecureValue" }
func NewMethodAccountGetSecureValue_73665BC2() *MethodAccountGetSecureValue_73665BC2 {
	return &MethodAccountGetSecureValue_73665BC2{}
}

type MethodAccountGetTheme_3A5869EC struct {
	FFormat1 core.String
	FTheme2  core.Value
}

func (*MethodAccountGetTheme_3A5869EC) TLID() uint32   { return 0x3a5869ec }
func (*MethodAccountGetTheme_3A5869EC) TLName() string { return "account.getTheme" }
func NewMethodAccountGetTheme_3A5869EC() *MethodAccountGetTheme_3A5869EC {
	return &MethodAccountGetTheme_3A5869EC{}
}

type MethodAccountGetThemes_7206E458 struct {
	FFormat1 core.String
	FHash2   int64
}

func (*MethodAccountGetThemes_7206E458) TLID() uint32   { return 0x7206e458 }
func (*MethodAccountGetThemes_7206E458) TLName() string { return "account.getThemes" }
func NewMethodAccountGetThemes_7206E458() *MethodAccountGetThemes_7206E458 {
	return &MethodAccountGetThemes_7206E458{}
}

type MethodAccountGetTmpPassword_449E0B51 struct {
	FPassword1 core.Value
	FPeriod2   int32
}

func (*MethodAccountGetTmpPassword_449E0B51) TLID() uint32   { return 0x449e0b51 }
func (*MethodAccountGetTmpPassword_449E0B51) TLName() string { return "account.getTmpPassword" }
func NewMethodAccountGetTmpPassword_449E0B51() *MethodAccountGetTmpPassword_449E0B51 {
	return &MethodAccountGetTmpPassword_449E0B51{}
}

type MethodAccountGetUniqueGiftChatThemes_E42CE9C9 struct {
	FOffset1 core.String
	FLimit2  int32
	FHash3   int64
}

func (*MethodAccountGetUniqueGiftChatThemes_E42CE9C9) TLID() uint32 { return 0xe42ce9c9 }
func (*MethodAccountGetUniqueGiftChatThemes_E42CE9C9) TLName() string {
	return "account.getUniqueGiftChatThemes"
}
func NewMethodAccountGetUniqueGiftChatThemes_E42CE9C9() *MethodAccountGetUniqueGiftChatThemes_E42CE9C9 {
	return &MethodAccountGetUniqueGiftChatThemes_E42CE9C9{}
}

type MethodAccountGetWallPaper_FC8DDBEA struct {
	FWallpaper1 core.Value
}

func (*MethodAccountGetWallPaper_FC8DDBEA) TLID() uint32   { return 0xfc8ddbea }
func (*MethodAccountGetWallPaper_FC8DDBEA) TLName() string { return "account.getWallPaper" }
func NewMethodAccountGetWallPaper_FC8DDBEA() *MethodAccountGetWallPaper_FC8DDBEA {
	return &MethodAccountGetWallPaper_FC8DDBEA{}
}

type MethodAccountGetWallPapers_07967D36 struct {
	FHash1 int64
}

func (*MethodAccountGetWallPapers_07967D36) TLID() uint32   { return 0x07967d36 }
func (*MethodAccountGetWallPapers_07967D36) TLName() string { return "account.getWallPapers" }
func NewMethodAccountGetWallPapers_07967D36() *MethodAccountGetWallPapers_07967D36 {
	return &MethodAccountGetWallPapers_07967D36{}
}

type MethodAccountGetWebAuthorizations_182E6D6F struct {
}

func (*MethodAccountGetWebAuthorizations_182E6D6F) TLID() uint32 { return 0x182e6d6f }
func (*MethodAccountGetWebAuthorizations_182E6D6F) TLName() string {
	return "account.getWebAuthorizations"
}
func NewMethodAccountGetWebAuthorizations_182E6D6F() *MethodAccountGetWebAuthorizations_182E6D6F {
	return &MethodAccountGetWebAuthorizations_182E6D6F{}
}

type MethodAccountGetWebBrowserSettings_56655768 struct {
	FHash1 int64
}

func (*MethodAccountGetWebBrowserSettings_56655768) TLID() uint32 { return 0x56655768 }
func (*MethodAccountGetWebBrowserSettings_56655768) TLName() string {
	return "account.getWebBrowserSettings"
}
func NewMethodAccountGetWebBrowserSettings_56655768() *MethodAccountGetWebBrowserSettings_56655768 {
	return &MethodAccountGetWebBrowserSettings_56655768{}
}

type MethodAccountInitPasskeyRegistration_429547E8 struct {
}

func (*MethodAccountInitPasskeyRegistration_429547E8) TLID() uint32 { return 0x429547e8 }
func (*MethodAccountInitPasskeyRegistration_429547E8) TLName() string {
	return "account.initPasskeyRegistration"
}
func NewMethodAccountInitPasskeyRegistration_429547E8() *MethodAccountInitPasskeyRegistration_429547E8 {
	return &MethodAccountInitPasskeyRegistration_429547E8{}
}

type MethodAccountInitTakeoutSession_8EF3EAB0 struct {
	FFlags1             uint32
	FContacts2          bool
	FMessageUsers3      bool
	FMessageChats4      bool
	FMessageMegagroups5 bool
	FMessageChannels6   bool
	FFiles7             bool
	FFileMaxSize8       *int64
}

func (*MethodAccountInitTakeoutSession_8EF3EAB0) TLID() uint32   { return 0x8ef3eab0 }
func (*MethodAccountInitTakeoutSession_8EF3EAB0) TLName() string { return "account.initTakeoutSession" }
func NewMethodAccountInitTakeoutSession_8EF3EAB0() *MethodAccountInitTakeoutSession_8EF3EAB0 {
	return &MethodAccountInitTakeoutSession_8EF3EAB0{}
}

type MethodAccountInstallTheme_C727BB3B struct {
	FFlags1     uint32
	FDark2      bool
	FTheme3     core.Value
	FFormat4    *core.String
	FBaseTheme5 core.Value
}

func (*MethodAccountInstallTheme_C727BB3B) TLID() uint32   { return 0xc727bb3b }
func (*MethodAccountInstallTheme_C727BB3B) TLName() string { return "account.installTheme" }
func NewMethodAccountInstallTheme_C727BB3B() *MethodAccountInstallTheme_C727BB3B {
	return &MethodAccountInstallTheme_C727BB3B{}
}

type MethodAccountInstallWallPaper_FEED5769 struct {
	FWallpaper1 core.Value
	FSettings2  core.Value
}

func (*MethodAccountInstallWallPaper_FEED5769) TLID() uint32   { return 0xfeed5769 }
func (*MethodAccountInstallWallPaper_FEED5769) TLName() string { return "account.installWallPaper" }
func NewMethodAccountInstallWallPaper_FEED5769() *MethodAccountInstallWallPaper_FEED5769 {
	return &MethodAccountInstallWallPaper_FEED5769{}
}

type MethodAccountInvalidateSignInCodes_CA8AE8BA struct {
	FCodes1 []core.String
}

func (*MethodAccountInvalidateSignInCodes_CA8AE8BA) TLID() uint32 { return 0xca8ae8ba }
func (*MethodAccountInvalidateSignInCodes_CA8AE8BA) TLName() string {
	return "account.invalidateSignInCodes"
}
func NewMethodAccountInvalidateSignInCodes_CA8AE8BA() *MethodAccountInvalidateSignInCodes_CA8AE8BA {
	return &MethodAccountInvalidateSignInCodes_CA8AE8BA{}
}

type ConstructorAccountPaidMessagesRevenue_1E109708 struct {
	FStarsAmount1 int64
}

func (*ConstructorAccountPaidMessagesRevenue_1E109708) TLID() uint32 { return 0x1e109708 }
func (*ConstructorAccountPaidMessagesRevenue_1E109708) TLName() string {
	return "account.paidMessagesRevenue"
}
func (*ConstructorAccountPaidMessagesRevenue_1E109708) isBoxedAccountPaidMessagesRevenue() {}
func NewConstructorAccountPaidMessagesRevenue_1E109708() *ConstructorAccountPaidMessagesRevenue_1E109708 {
	return &ConstructorAccountPaidMessagesRevenue_1E109708{}
}

type ConstructorAccountPasskeyRegistrationOptions_E16B5CE1 struct {
	FOptions1 core.Value
}

func (*ConstructorAccountPasskeyRegistrationOptions_E16B5CE1) TLID() uint32 { return 0xe16b5ce1 }
func (*ConstructorAccountPasskeyRegistrationOptions_E16B5CE1) TLName() string {
	return "account.passkeyRegistrationOptions"
}
func (*ConstructorAccountPasskeyRegistrationOptions_E16B5CE1) isBoxedAccountPasskeyRegistrationOptions() {
}
func NewConstructorAccountPasskeyRegistrationOptions_E16B5CE1() *ConstructorAccountPasskeyRegistrationOptions_E16B5CE1 {
	return &ConstructorAccountPasskeyRegistrationOptions_E16B5CE1{}
}

type ConstructorAccountPasskeys_F8E0AA1C struct {
	FPasskeys1 []core.Value
}

func (*ConstructorAccountPasskeys_F8E0AA1C) TLID() uint32            { return 0xf8e0aa1c }
func (*ConstructorAccountPasskeys_F8E0AA1C) TLName() string          { return "account.passkeys" }
func (*ConstructorAccountPasskeys_F8E0AA1C) isBoxedAccountPasskeys() {}
func NewConstructorAccountPasskeys_F8E0AA1C() *ConstructorAccountPasskeys_F8E0AA1C {
	return &ConstructorAccountPasskeys_F8E0AA1C{}
}

type ConstructorAccountPassword_957B50FB struct {
	FFlags1                   uint32
	FHasRecovery2             bool
	FHasSecureValues3         bool
	FHasPassword4             bool
	FCurrentAlgo5             core.Value
	FSrpB6                    *core.Bytes
	FSrpId7                   *int64
	FHint8                    *core.String
	FEmailUnconfirmedPattern9 *core.String
	FNewAlgo10                core.Value
	FNewSecureAlgo11          core.Value
	FSecureRandom12           core.Bytes
	FPendingResetDate13       *int32
	FLoginEmailPattern14      *core.String
}

func (*ConstructorAccountPassword_957B50FB) TLID() uint32            { return 0x957b50fb }
func (*ConstructorAccountPassword_957B50FB) TLName() string          { return "account.password" }
func (*ConstructorAccountPassword_957B50FB) isBoxedAccountPassword() {}
func NewConstructorAccountPassword_957B50FB() *ConstructorAccountPassword_957B50FB {
	return &ConstructorAccountPassword_957B50FB{}
}

type ConstructorAccountPasswordInputSettings_C23727C9 struct {
	FFlags1             uint32
	FNewAlgo2           core.Value
	FNewPasswordHash3   *core.Bytes
	FHint4              *core.String
	FEmail5             *core.String
	FNewSecureSettings6 core.Value
}

func (*ConstructorAccountPasswordInputSettings_C23727C9) TLID() uint32 { return 0xc23727c9 }
func (*ConstructorAccountPasswordInputSettings_C23727C9) TLName() string {
	return "account.passwordInputSettings"
}
func (*ConstructorAccountPasswordInputSettings_C23727C9) isBoxedAccountPasswordInputSettings() {}
func NewConstructorAccountPasswordInputSettings_C23727C9() *ConstructorAccountPasswordInputSettings_C23727C9 {
	return &ConstructorAccountPasswordInputSettings_C23727C9{}
}

type ConstructorAccountPasswordSettings_9A5C33E5 struct {
	FFlags1          uint32
	FEmail2          *core.String
	FSecureSettings3 core.Value
}

func (*ConstructorAccountPasswordSettings_9A5C33E5) TLID() uint32 { return 0x9a5c33e5 }
func (*ConstructorAccountPasswordSettings_9A5C33E5) TLName() string {
	return "account.passwordSettings"
}
func (*ConstructorAccountPasswordSettings_9A5C33E5) isBoxedAccountPasswordSettings() {}
func NewConstructorAccountPasswordSettings_9A5C33E5() *ConstructorAccountPasswordSettings_9A5C33E5 {
	return &ConstructorAccountPasswordSettings_9A5C33E5{}
}

type ConstructorAccountPrivacyRules_50A04E45 struct {
	FRules1 []core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorAccountPrivacyRules_50A04E45) TLID() uint32                { return 0x50a04e45 }
func (*ConstructorAccountPrivacyRules_50A04E45) TLName() string              { return "account.privacyRules" }
func (*ConstructorAccountPrivacyRules_50A04E45) isBoxedAccountPrivacyRules() {}
func NewConstructorAccountPrivacyRules_50A04E45() *ConstructorAccountPrivacyRules_50A04E45 {
	return &ConstructorAccountPrivacyRules_50A04E45{}
}

type MethodAccountRegisterDevice_EC86017A struct {
	FFlags1      uint32
	FNoMuted2    bool
	FTokenType3  int32
	FToken4      core.String
	FAppSandbox5 core.Value
	FSecret6     core.Bytes
	FOtherUids7  []int64
}

func (*MethodAccountRegisterDevice_EC86017A) TLID() uint32   { return 0xec86017a }
func (*MethodAccountRegisterDevice_EC86017A) TLName() string { return "account.registerDevice" }
func NewMethodAccountRegisterDevice_EC86017A() *MethodAccountRegisterDevice_EC86017A {
	return &MethodAccountRegisterDevice_EC86017A{}
}

type MethodAccountRegisterPasskey_55B41FD6 struct {
	FCredential1 core.Value
}

func (*MethodAccountRegisterPasskey_55B41FD6) TLID() uint32   { return 0x55b41fd6 }
func (*MethodAccountRegisterPasskey_55B41FD6) TLName() string { return "account.registerPasskey" }
func NewMethodAccountRegisterPasskey_55B41FD6() *MethodAccountRegisterPasskey_55B41FD6 {
	return &MethodAccountRegisterPasskey_55B41FD6{}
}

type MethodAccountReorderUsernames_EF500EAB struct {
	FOrder1 []core.String
}

func (*MethodAccountReorderUsernames_EF500EAB) TLID() uint32   { return 0xef500eab }
func (*MethodAccountReorderUsernames_EF500EAB) TLName() string { return "account.reorderUsernames" }
func NewMethodAccountReorderUsernames_EF500EAB() *MethodAccountReorderUsernames_EF500EAB {
	return &MethodAccountReorderUsernames_EF500EAB{}
}

type MethodAccountReportPeer_C5BA3D86 struct {
	FPeer1    core.Value
	FReason2  core.Value
	FMessage3 core.String
}

func (*MethodAccountReportPeer_C5BA3D86) TLID() uint32   { return 0xc5ba3d86 }
func (*MethodAccountReportPeer_C5BA3D86) TLName() string { return "account.reportPeer" }
func NewMethodAccountReportPeer_C5BA3D86() *MethodAccountReportPeer_C5BA3D86 {
	return &MethodAccountReportPeer_C5BA3D86{}
}

type MethodAccountReportProfilePhoto_FA8CC6F5 struct {
	FPeer1    core.Value
	FPhotoId2 core.Value
	FReason3  core.Value
	FMessage4 core.String
}

func (*MethodAccountReportProfilePhoto_FA8CC6F5) TLID() uint32   { return 0xfa8cc6f5 }
func (*MethodAccountReportProfilePhoto_FA8CC6F5) TLName() string { return "account.reportProfilePhoto" }
func NewMethodAccountReportProfilePhoto_FA8CC6F5() *MethodAccountReportProfilePhoto_FA8CC6F5 {
	return &MethodAccountReportProfilePhoto_FA8CC6F5{}
}

type MethodAccountResendPasswordEmail_7A7F2A15 struct {
}

func (*MethodAccountResendPasswordEmail_7A7F2A15) TLID() uint32 { return 0x7a7f2a15 }
func (*MethodAccountResendPasswordEmail_7A7F2A15) TLName() string {
	return "account.resendPasswordEmail"
}
func NewMethodAccountResendPasswordEmail_7A7F2A15() *MethodAccountResendPasswordEmail_7A7F2A15 {
	return &MethodAccountResendPasswordEmail_7A7F2A15{}
}

type MethodAccountResetAuthorization_DF77F3BC struct {
	FHash1 int64
}

func (*MethodAccountResetAuthorization_DF77F3BC) TLID() uint32   { return 0xdf77f3bc }
func (*MethodAccountResetAuthorization_DF77F3BC) TLName() string { return "account.resetAuthorization" }
func NewMethodAccountResetAuthorization_DF77F3BC() *MethodAccountResetAuthorization_DF77F3BC {
	return &MethodAccountResetAuthorization_DF77F3BC{}
}

type MethodAccountResetNotifySettings_DB7E1747 struct {
}

func (*MethodAccountResetNotifySettings_DB7E1747) TLID() uint32 { return 0xdb7e1747 }
func (*MethodAccountResetNotifySettings_DB7E1747) TLName() string {
	return "account.resetNotifySettings"
}
func NewMethodAccountResetNotifySettings_DB7E1747() *MethodAccountResetNotifySettings_DB7E1747 {
	return &MethodAccountResetNotifySettings_DB7E1747{}
}

type MethodAccountResetPassword_9308CE1B struct {
}

func (*MethodAccountResetPassword_9308CE1B) TLID() uint32   { return 0x9308ce1b }
func (*MethodAccountResetPassword_9308CE1B) TLName() string { return "account.resetPassword" }
func NewMethodAccountResetPassword_9308CE1B() *MethodAccountResetPassword_9308CE1B {
	return &MethodAccountResetPassword_9308CE1B{}
}

type ConstructorAccountResetPasswordFailedWait_E3779861 struct {
	FRetryDate1 int32
}

func (*ConstructorAccountResetPasswordFailedWait_E3779861) TLID() uint32 { return 0xe3779861 }
func (*ConstructorAccountResetPasswordFailedWait_E3779861) TLName() string {
	return "account.resetPasswordFailedWait"
}
func (*ConstructorAccountResetPasswordFailedWait_E3779861) isBoxedAccountResetPasswordResult() {}
func NewConstructorAccountResetPasswordFailedWait_E3779861() *ConstructorAccountResetPasswordFailedWait_E3779861 {
	return &ConstructorAccountResetPasswordFailedWait_E3779861{}
}

type ConstructorAccountResetPasswordOk_E926D63E struct {
}

func (*ConstructorAccountResetPasswordOk_E926D63E) TLID() uint32                       { return 0xe926d63e }
func (*ConstructorAccountResetPasswordOk_E926D63E) TLName() string                     { return "account.resetPasswordOk" }
func (*ConstructorAccountResetPasswordOk_E926D63E) isBoxedAccountResetPasswordResult() {}
func NewConstructorAccountResetPasswordOk_E926D63E() *ConstructorAccountResetPasswordOk_E926D63E {
	return &ConstructorAccountResetPasswordOk_E926D63E{}
}

type ConstructorAccountResetPasswordRequestedWait_E9EFFC7D struct {
	FUntilDate1 int32
}

func (*ConstructorAccountResetPasswordRequestedWait_E9EFFC7D) TLID() uint32 { return 0xe9effc7d }
func (*ConstructorAccountResetPasswordRequestedWait_E9EFFC7D) TLName() string {
	return "account.resetPasswordRequestedWait"
}
func (*ConstructorAccountResetPasswordRequestedWait_E9EFFC7D) isBoxedAccountResetPasswordResult() {}
func NewConstructorAccountResetPasswordRequestedWait_E9EFFC7D() *ConstructorAccountResetPasswordRequestedWait_E9EFFC7D {
	return &ConstructorAccountResetPasswordRequestedWait_E9EFFC7D{}
}

type MethodAccountResetWallPapers_BB3B9804 struct {
}

func (*MethodAccountResetWallPapers_BB3B9804) TLID() uint32   { return 0xbb3b9804 }
func (*MethodAccountResetWallPapers_BB3B9804) TLName() string { return "account.resetWallPapers" }
func NewMethodAccountResetWallPapers_BB3B9804() *MethodAccountResetWallPapers_BB3B9804 {
	return &MethodAccountResetWallPapers_BB3B9804{}
}

type MethodAccountResetWebAuthorization_2D01B9EF struct {
	FHash1 int64
}

func (*MethodAccountResetWebAuthorization_2D01B9EF) TLID() uint32 { return 0x2d01b9ef }
func (*MethodAccountResetWebAuthorization_2D01B9EF) TLName() string {
	return "account.resetWebAuthorization"
}
func NewMethodAccountResetWebAuthorization_2D01B9EF() *MethodAccountResetWebAuthorization_2D01B9EF {
	return &MethodAccountResetWebAuthorization_2D01B9EF{}
}

type MethodAccountResetWebAuthorizations_682D2594 struct {
}

func (*MethodAccountResetWebAuthorizations_682D2594) TLID() uint32 { return 0x682d2594 }
func (*MethodAccountResetWebAuthorizations_682D2594) TLName() string {
	return "account.resetWebAuthorizations"
}
func NewMethodAccountResetWebAuthorizations_682D2594() *MethodAccountResetWebAuthorizations_682D2594 {
	return &MethodAccountResetWebAuthorizations_682D2594{}
}

type MethodAccountResolveBusinessChatLink_5492E5EE struct {
	FSlug1 core.String
}

func (*MethodAccountResolveBusinessChatLink_5492E5EE) TLID() uint32 { return 0x5492e5ee }
func (*MethodAccountResolveBusinessChatLink_5492E5EE) TLName() string {
	return "account.resolveBusinessChatLink"
}
func NewMethodAccountResolveBusinessChatLink_5492E5EE() *MethodAccountResolveBusinessChatLink_5492E5EE {
	return &MethodAccountResolveBusinessChatLink_5492E5EE{}
}

type ConstructorAccountResolvedBusinessChatLinks_9A23AF21 struct {
	FFlags1    uint32
	FPeer2     core.Value
	FMessage3  core.String
	FEntities4 *[]core.Value
	FChats5    []core.Value
	FUsers6    []core.Value
}

func (*ConstructorAccountResolvedBusinessChatLinks_9A23AF21) TLID() uint32 { return 0x9a23af21 }
func (*ConstructorAccountResolvedBusinessChatLinks_9A23AF21) TLName() string {
	return "account.resolvedBusinessChatLinks"
}
func (*ConstructorAccountResolvedBusinessChatLinks_9A23AF21) isBoxedAccountResolvedBusinessChatLinks() {
}
func NewConstructorAccountResolvedBusinessChatLinks_9A23AF21() *ConstructorAccountResolvedBusinessChatLinks_9A23AF21 {
	return &ConstructorAccountResolvedBusinessChatLinks_9A23AF21{}
}

type MethodAccountSaveAutoDownloadSettings_76F36233 struct {
	FFlags1    uint32
	FLow2      bool
	FHigh3     bool
	FSettings4 core.Value
}

func (*MethodAccountSaveAutoDownloadSettings_76F36233) TLID() uint32 { return 0x76f36233 }
func (*MethodAccountSaveAutoDownloadSettings_76F36233) TLName() string {
	return "account.saveAutoDownloadSettings"
}
func NewMethodAccountSaveAutoDownloadSettings_76F36233() *MethodAccountSaveAutoDownloadSettings_76F36233 {
	return &MethodAccountSaveAutoDownloadSettings_76F36233{}
}

type MethodAccountSaveAutoSaveSettings_D69B8361 struct {
	FFlags1      uint32
	FUsers2      bool
	FChats3      bool
	FBroadcasts4 bool
	FPeer5       core.Value
	FSettings6   core.Value
}

func (*MethodAccountSaveAutoSaveSettings_D69B8361) TLID() uint32 { return 0xd69b8361 }
func (*MethodAccountSaveAutoSaveSettings_D69B8361) TLName() string {
	return "account.saveAutoSaveSettings"
}
func NewMethodAccountSaveAutoSaveSettings_D69B8361() *MethodAccountSaveAutoSaveSettings_D69B8361 {
	return &MethodAccountSaveAutoSaveSettings_D69B8361{}
}

type MethodAccountSaveMusic_B26732A9 struct {
	FFlags1   uint32
	FUnsave2  bool
	FId3      core.Value
	FAfterId4 core.Value
}

func (*MethodAccountSaveMusic_B26732A9) TLID() uint32   { return 0xb26732a9 }
func (*MethodAccountSaveMusic_B26732A9) TLName() string { return "account.saveMusic" }
func NewMethodAccountSaveMusic_B26732A9() *MethodAccountSaveMusic_B26732A9 {
	return &MethodAccountSaveMusic_B26732A9{}
}

type MethodAccountSaveRingtone_3DEA5B03 struct {
	FId1     core.Value
	FUnsave2 core.Value
}

func (*MethodAccountSaveRingtone_3DEA5B03) TLID() uint32   { return 0x3dea5b03 }
func (*MethodAccountSaveRingtone_3DEA5B03) TLName() string { return "account.saveRingtone" }
func NewMethodAccountSaveRingtone_3DEA5B03() *MethodAccountSaveRingtone_3DEA5B03 {
	return &MethodAccountSaveRingtone_3DEA5B03{}
}

type MethodAccountSaveSecureValue_899FE31D struct {
	FValue1          core.Value
	FSecureSecretId2 int64
}

func (*MethodAccountSaveSecureValue_899FE31D) TLID() uint32   { return 0x899fe31d }
func (*MethodAccountSaveSecureValue_899FE31D) TLName() string { return "account.saveSecureValue" }
func NewMethodAccountSaveSecureValue_899FE31D() *MethodAccountSaveSecureValue_899FE31D {
	return &MethodAccountSaveSecureValue_899FE31D{}
}

type MethodAccountSaveTheme_F257106C struct {
	FTheme1  core.Value
	FUnsave2 core.Value
}

func (*MethodAccountSaveTheme_F257106C) TLID() uint32   { return 0xf257106c }
func (*MethodAccountSaveTheme_F257106C) TLName() string { return "account.saveTheme" }
func NewMethodAccountSaveTheme_F257106C() *MethodAccountSaveTheme_F257106C {
	return &MethodAccountSaveTheme_F257106C{}
}

type MethodAccountSaveWallPaper_6C5A5B37 struct {
	FWallpaper1 core.Value
	FUnsave2    core.Value
	FSettings3  core.Value
}

func (*MethodAccountSaveWallPaper_6C5A5B37) TLID() uint32   { return 0x6c5a5b37 }
func (*MethodAccountSaveWallPaper_6C5A5B37) TLName() string { return "account.saveWallPaper" }
func NewMethodAccountSaveWallPaper_6C5A5B37() *MethodAccountSaveWallPaper_6C5A5B37 {
	return &MethodAccountSaveWallPaper_6C5A5B37{}
}

type ConstructorAccountSavedMusicIds_998D6636 struct {
	FIds1 []int64
}

func (*ConstructorAccountSavedMusicIds_998D6636) TLID() uint32                 { return 0x998d6636 }
func (*ConstructorAccountSavedMusicIds_998D6636) TLName() string               { return "account.savedMusicIds" }
func (*ConstructorAccountSavedMusicIds_998D6636) isBoxedAccountSavedMusicIds() {}
func NewConstructorAccountSavedMusicIds_998D6636() *ConstructorAccountSavedMusicIds_998D6636 {
	return &ConstructorAccountSavedMusicIds_998D6636{}
}

type ConstructorAccountSavedMusicIdsNotModified_4FC81D6E struct {
}

func (*ConstructorAccountSavedMusicIdsNotModified_4FC81D6E) TLID() uint32 { return 0x4fc81d6e }
func (*ConstructorAccountSavedMusicIdsNotModified_4FC81D6E) TLName() string {
	return "account.savedMusicIdsNotModified"
}
func (*ConstructorAccountSavedMusicIdsNotModified_4FC81D6E) isBoxedAccountSavedMusicIds() {}
func NewConstructorAccountSavedMusicIdsNotModified_4FC81D6E() *ConstructorAccountSavedMusicIdsNotModified_4FC81D6E {
	return &ConstructorAccountSavedMusicIdsNotModified_4FC81D6E{}
}

type ConstructorAccountSavedRingtone_B7263F6D struct {
}

func (*ConstructorAccountSavedRingtone_B7263F6D) TLID() uint32                 { return 0xb7263f6d }
func (*ConstructorAccountSavedRingtone_B7263F6D) TLName() string               { return "account.savedRingtone" }
func (*ConstructorAccountSavedRingtone_B7263F6D) isBoxedAccountSavedRingtone() {}
func NewConstructorAccountSavedRingtone_B7263F6D() *ConstructorAccountSavedRingtone_B7263F6D {
	return &ConstructorAccountSavedRingtone_B7263F6D{}
}

type ConstructorAccountSavedRingtoneConverted_1F307EB7 struct {
	FDocument1 core.Value
}

func (*ConstructorAccountSavedRingtoneConverted_1F307EB7) TLID() uint32 { return 0x1f307eb7 }
func (*ConstructorAccountSavedRingtoneConverted_1F307EB7) TLName() string {
	return "account.savedRingtoneConverted"
}
func (*ConstructorAccountSavedRingtoneConverted_1F307EB7) isBoxedAccountSavedRingtone() {}
func NewConstructorAccountSavedRingtoneConverted_1F307EB7() *ConstructorAccountSavedRingtoneConverted_1F307EB7 {
	return &ConstructorAccountSavedRingtoneConverted_1F307EB7{}
}

type ConstructorAccountSavedRingtones_C1E92CC5 struct {
	FHash1      int64
	FRingtones2 []core.Value
}

func (*ConstructorAccountSavedRingtones_C1E92CC5) TLID() uint32                  { return 0xc1e92cc5 }
func (*ConstructorAccountSavedRingtones_C1E92CC5) TLName() string                { return "account.savedRingtones" }
func (*ConstructorAccountSavedRingtones_C1E92CC5) isBoxedAccountSavedRingtones() {}
func NewConstructorAccountSavedRingtones_C1E92CC5() *ConstructorAccountSavedRingtones_C1E92CC5 {
	return &ConstructorAccountSavedRingtones_C1E92CC5{}
}

type ConstructorAccountSavedRingtonesNotModified_FBF6E8B1 struct {
}

func (*ConstructorAccountSavedRingtonesNotModified_FBF6E8B1) TLID() uint32 { return 0xfbf6e8b1 }
func (*ConstructorAccountSavedRingtonesNotModified_FBF6E8B1) TLName() string {
	return "account.savedRingtonesNotModified"
}
func (*ConstructorAccountSavedRingtonesNotModified_FBF6E8B1) isBoxedAccountSavedRingtones() {}
func NewConstructorAccountSavedRingtonesNotModified_FBF6E8B1() *ConstructorAccountSavedRingtonesNotModified_FBF6E8B1 {
	return &ConstructorAccountSavedRingtonesNotModified_FBF6E8B1{}
}

type MethodAccountSendChangePhoneCode_82574AE5 struct {
	FPhoneNumber1 core.String
	FSettings2    core.Value
}

func (*MethodAccountSendChangePhoneCode_82574AE5) TLID() uint32 { return 0x82574ae5 }
func (*MethodAccountSendChangePhoneCode_82574AE5) TLName() string {
	return "account.sendChangePhoneCode"
}
func NewMethodAccountSendChangePhoneCode_82574AE5() *MethodAccountSendChangePhoneCode_82574AE5 {
	return &MethodAccountSendChangePhoneCode_82574AE5{}
}

type MethodAccountSendConfirmPhoneCode_1B3FAA88 struct {
	FHash1     core.String
	FSettings2 core.Value
}

func (*MethodAccountSendConfirmPhoneCode_1B3FAA88) TLID() uint32 { return 0x1b3faa88 }
func (*MethodAccountSendConfirmPhoneCode_1B3FAA88) TLName() string {
	return "account.sendConfirmPhoneCode"
}
func NewMethodAccountSendConfirmPhoneCode_1B3FAA88() *MethodAccountSendConfirmPhoneCode_1B3FAA88 {
	return &MethodAccountSendConfirmPhoneCode_1B3FAA88{}
}

type MethodAccountSendVerifyEmailCode_98E037BB struct {
	FPurpose1 core.Value
	FEmail2   core.String
}

func (*MethodAccountSendVerifyEmailCode_98E037BB) TLID() uint32 { return 0x98e037bb }
func (*MethodAccountSendVerifyEmailCode_98E037BB) TLName() string {
	return "account.sendVerifyEmailCode"
}
func NewMethodAccountSendVerifyEmailCode_98E037BB() *MethodAccountSendVerifyEmailCode_98E037BB {
	return &MethodAccountSendVerifyEmailCode_98E037BB{}
}

type MethodAccountSendVerifyPhoneCode_A5A356F9 struct {
	FPhoneNumber1 core.String
	FSettings2    core.Value
}

func (*MethodAccountSendVerifyPhoneCode_A5A356F9) TLID() uint32 { return 0xa5a356f9 }
func (*MethodAccountSendVerifyPhoneCode_A5A356F9) TLName() string {
	return "account.sendVerifyPhoneCode"
}
func NewMethodAccountSendVerifyPhoneCode_A5A356F9() *MethodAccountSendVerifyPhoneCode_A5A356F9 {
	return &MethodAccountSendVerifyPhoneCode_A5A356F9{}
}

type ConstructorAccountSentEmailCode_811F854F struct {
	FEmailPattern1 core.String
	FLength2       int32
}

func (*ConstructorAccountSentEmailCode_811F854F) TLID() uint32                 { return 0x811f854f }
func (*ConstructorAccountSentEmailCode_811F854F) TLName() string               { return "account.sentEmailCode" }
func (*ConstructorAccountSentEmailCode_811F854F) isBoxedAccountSentEmailCode() {}
func NewConstructorAccountSentEmailCode_811F854F() *ConstructorAccountSentEmailCode_811F854F {
	return &ConstructorAccountSentEmailCode_811F854F{}
}

type MethodAccountSetAccountTTL_2442485E struct {
	FTtl1 core.Value
}

func (*MethodAccountSetAccountTTL_2442485E) TLID() uint32   { return 0x2442485e }
func (*MethodAccountSetAccountTTL_2442485E) TLName() string { return "account.setAccountTTL" }
func NewMethodAccountSetAccountTTL_2442485E() *MethodAccountSetAccountTTL_2442485E {
	return &MethodAccountSetAccountTTL_2442485E{}
}

type MethodAccountSetAuthorizationTTL_BF899AA0 struct {
	FAuthorizationTtlDays1 int32
}

func (*MethodAccountSetAuthorizationTTL_BF899AA0) TLID() uint32 { return 0xbf899aa0 }
func (*MethodAccountSetAuthorizationTTL_BF899AA0) TLName() string {
	return "account.setAuthorizationTTL"
}
func NewMethodAccountSetAuthorizationTTL_BF899AA0() *MethodAccountSetAuthorizationTTL_BF899AA0 {
	return &MethodAccountSetAuthorizationTTL_BF899AA0{}
}

type MethodAccountSetContactSignUpNotification_CFF43F61 struct {
	FSilent1 core.Value
}

func (*MethodAccountSetContactSignUpNotification_CFF43F61) TLID() uint32 { return 0xcff43f61 }
func (*MethodAccountSetContactSignUpNotification_CFF43F61) TLName() string {
	return "account.setContactSignUpNotification"
}
func NewMethodAccountSetContactSignUpNotification_CFF43F61() *MethodAccountSetContactSignUpNotification_CFF43F61 {
	return &MethodAccountSetContactSignUpNotification_CFF43F61{}
}

type MethodAccountSetContentSettings_B574B16B struct {
	FFlags1            uint32
	FSensitiveEnabled2 bool
}

func (*MethodAccountSetContentSettings_B574B16B) TLID() uint32   { return 0xb574b16b }
func (*MethodAccountSetContentSettings_B574B16B) TLName() string { return "account.setContentSettings" }
func NewMethodAccountSetContentSettings_B574B16B() *MethodAccountSetContentSettings_B574B16B {
	return &MethodAccountSetContentSettings_B574B16B{}
}

type MethodAccountSetGlobalPrivacySettings_1EDAAAC2 struct {
	FSettings1 core.Value
}

func (*MethodAccountSetGlobalPrivacySettings_1EDAAAC2) TLID() uint32 { return 0x1edaaac2 }
func (*MethodAccountSetGlobalPrivacySettings_1EDAAAC2) TLName() string {
	return "account.setGlobalPrivacySettings"
}
func NewMethodAccountSetGlobalPrivacySettings_1EDAAAC2() *MethodAccountSetGlobalPrivacySettings_1EDAAAC2 {
	return &MethodAccountSetGlobalPrivacySettings_1EDAAAC2{}
}

type MethodAccountSetMainProfileTab_5DEE78B0 struct {
	FTab1 core.Value
}

func (*MethodAccountSetMainProfileTab_5DEE78B0) TLID() uint32   { return 0x5dee78b0 }
func (*MethodAccountSetMainProfileTab_5DEE78B0) TLName() string { return "account.setMainProfileTab" }
func NewMethodAccountSetMainProfileTab_5DEE78B0() *MethodAccountSetMainProfileTab_5DEE78B0 {
	return &MethodAccountSetMainProfileTab_5DEE78B0{}
}

type MethodAccountSetPrivacy_C9F81CE8 struct {
	FKey1   core.Value
	FRules2 []core.Value
}

func (*MethodAccountSetPrivacy_C9F81CE8) TLID() uint32   { return 0xc9f81ce8 }
func (*MethodAccountSetPrivacy_C9F81CE8) TLName() string { return "account.setPrivacy" }
func NewMethodAccountSetPrivacy_C9F81CE8() *MethodAccountSetPrivacy_C9F81CE8 {
	return &MethodAccountSetPrivacy_C9F81CE8{}
}

type MethodAccountSetReactionsNotifySettings_316CE548 struct {
	FSettings1 core.Value
}

func (*MethodAccountSetReactionsNotifySettings_316CE548) TLID() uint32 { return 0x316ce548 }
func (*MethodAccountSetReactionsNotifySettings_316CE548) TLName() string {
	return "account.setReactionsNotifySettings"
}
func NewMethodAccountSetReactionsNotifySettings_316CE548() *MethodAccountSetReactionsNotifySettings_316CE548 {
	return &MethodAccountSetReactionsNotifySettings_316CE548{}
}

type ConstructorAccountTakeout_4DBA4501 struct {
	FId1 int64
}

func (*ConstructorAccountTakeout_4DBA4501) TLID() uint32           { return 0x4dba4501 }
func (*ConstructorAccountTakeout_4DBA4501) TLName() string         { return "account.takeout" }
func (*ConstructorAccountTakeout_4DBA4501) isBoxedAccountTakeout() {}
func NewConstructorAccountTakeout_4DBA4501() *ConstructorAccountTakeout_4DBA4501 {
	return &ConstructorAccountTakeout_4DBA4501{}
}

type ConstructorAccountThemes_9A3D8C6D struct {
	FHash1   int64
	FThemes2 []core.Value
}

func (*ConstructorAccountThemes_9A3D8C6D) TLID() uint32          { return 0x9a3d8c6d }
func (*ConstructorAccountThemes_9A3D8C6D) TLName() string        { return "account.themes" }
func (*ConstructorAccountThemes_9A3D8C6D) isBoxedAccountThemes() {}
func NewConstructorAccountThemes_9A3D8C6D() *ConstructorAccountThemes_9A3D8C6D {
	return &ConstructorAccountThemes_9A3D8C6D{}
}

type ConstructorAccountThemesNotModified_F41EB622 struct {
}

func (*ConstructorAccountThemesNotModified_F41EB622) TLID() uint32 { return 0xf41eb622 }
func (*ConstructorAccountThemesNotModified_F41EB622) TLName() string {
	return "account.themesNotModified"
}
func (*ConstructorAccountThemesNotModified_F41EB622) isBoxedAccountThemes() {}
func NewConstructorAccountThemesNotModified_F41EB622() *ConstructorAccountThemesNotModified_F41EB622 {
	return &ConstructorAccountThemesNotModified_F41EB622{}
}

type ConstructorAccountTmpPassword_DB64FD34 struct {
	FTmpPassword1 core.Bytes
	FValidUntil2  int32
}

func (*ConstructorAccountTmpPassword_DB64FD34) TLID() uint32               { return 0xdb64fd34 }
func (*ConstructorAccountTmpPassword_DB64FD34) TLName() string             { return "account.tmpPassword" }
func (*ConstructorAccountTmpPassword_DB64FD34) isBoxedAccountTmpPassword() {}
func NewConstructorAccountTmpPassword_DB64FD34() *ConstructorAccountTmpPassword_DB64FD34 {
	return &ConstructorAccountTmpPassword_DB64FD34{}
}

type MethodAccountToggleConnectedBotPaused_646E1097 struct {
	FPeer1   core.Value
	FPaused2 core.Value
}

func (*MethodAccountToggleConnectedBotPaused_646E1097) TLID() uint32 { return 0x646e1097 }
func (*MethodAccountToggleConnectedBotPaused_646E1097) TLName() string {
	return "account.toggleConnectedBotPaused"
}
func NewMethodAccountToggleConnectedBotPaused_646E1097() *MethodAccountToggleConnectedBotPaused_646E1097 {
	return &MethodAccountToggleConnectedBotPaused_646E1097{}
}

type MethodAccountToggleNoPaidMessagesException_FE2EDA76 struct {
	FFlags1          uint32
	FRefundCharged2  bool
	FRequirePayment3 bool
	FParentPeer4     core.Value
	FUserId5         core.Value
}

func (*MethodAccountToggleNoPaidMessagesException_FE2EDA76) TLID() uint32 { return 0xfe2eda76 }
func (*MethodAccountToggleNoPaidMessagesException_FE2EDA76) TLName() string {
	return "account.toggleNoPaidMessagesException"
}
func NewMethodAccountToggleNoPaidMessagesException_FE2EDA76() *MethodAccountToggleNoPaidMessagesException_FE2EDA76 {
	return &MethodAccountToggleNoPaidMessagesException_FE2EDA76{}
}

type MethodAccountToggleSponsoredMessages_B9D9A38D struct {
	FEnabled1 core.Value
}

func (*MethodAccountToggleSponsoredMessages_B9D9A38D) TLID() uint32 { return 0xb9d9a38d }
func (*MethodAccountToggleSponsoredMessages_B9D9A38D) TLName() string {
	return "account.toggleSponsoredMessages"
}
func NewMethodAccountToggleSponsoredMessages_B9D9A38D() *MethodAccountToggleSponsoredMessages_B9D9A38D {
	return &MethodAccountToggleSponsoredMessages_B9D9A38D{}
}

type MethodAccountToggleUsername_58D6B376 struct {
	FUsername1 core.String
	FActive2   core.Value
}

func (*MethodAccountToggleUsername_58D6B376) TLID() uint32   { return 0x58d6b376 }
func (*MethodAccountToggleUsername_58D6B376) TLName() string { return "account.toggleUsername" }
func NewMethodAccountToggleUsername_58D6B376() *MethodAccountToggleUsername_58D6B376 {
	return &MethodAccountToggleUsername_58D6B376{}
}

type MethodAccountToggleWebBrowserSettingsException_60ED4229 struct {
	FFlags1               uint32
	FDelete2              bool
	FOpenExternalBrowser3 core.Value
	FUrl4                 core.String
}

func (*MethodAccountToggleWebBrowserSettingsException_60ED4229) TLID() uint32 { return 0x60ed4229 }
func (*MethodAccountToggleWebBrowserSettingsException_60ED4229) TLName() string {
	return "account.toggleWebBrowserSettingsException"
}
func NewMethodAccountToggleWebBrowserSettingsException_60ED4229() *MethodAccountToggleWebBrowserSettingsException_60ED4229 {
	return &MethodAccountToggleWebBrowserSettingsException_60ED4229{}
}

type MethodAccountUnregisterDevice_6A0D3206 struct {
	FTokenType1 int32
	FToken2     core.String
	FOtherUids3 []int64
}

func (*MethodAccountUnregisterDevice_6A0D3206) TLID() uint32   { return 0x6a0d3206 }
func (*MethodAccountUnregisterDevice_6A0D3206) TLName() string { return "account.unregisterDevice" }
func NewMethodAccountUnregisterDevice_6A0D3206() *MethodAccountUnregisterDevice_6A0D3206 {
	return &MethodAccountUnregisterDevice_6A0D3206{}
}

type MethodAccountUpdateBirthday_CC6E0C11 struct {
	FFlags1    uint32
	FBirthday2 core.Value
}

func (*MethodAccountUpdateBirthday_CC6E0C11) TLID() uint32   { return 0xcc6e0c11 }
func (*MethodAccountUpdateBirthday_CC6E0C11) TLName() string { return "account.updateBirthday" }
func NewMethodAccountUpdateBirthday_CC6E0C11() *MethodAccountUpdateBirthday_CC6E0C11 {
	return &MethodAccountUpdateBirthday_CC6E0C11{}
}

type MethodAccountUpdateBusinessAwayMessage_A26A7FA5 struct {
	FFlags1   uint32
	FMessage2 core.Value
}

func (*MethodAccountUpdateBusinessAwayMessage_A26A7FA5) TLID() uint32 { return 0xa26a7fa5 }
func (*MethodAccountUpdateBusinessAwayMessage_A26A7FA5) TLName() string {
	return "account.updateBusinessAwayMessage"
}
func NewMethodAccountUpdateBusinessAwayMessage_A26A7FA5() *MethodAccountUpdateBusinessAwayMessage_A26A7FA5 {
	return &MethodAccountUpdateBusinessAwayMessage_A26A7FA5{}
}

type MethodAccountUpdateBusinessGreetingMessage_66CDAFC4 struct {
	FFlags1   uint32
	FMessage2 core.Value
}

func (*MethodAccountUpdateBusinessGreetingMessage_66CDAFC4) TLID() uint32 { return 0x66cdafc4 }
func (*MethodAccountUpdateBusinessGreetingMessage_66CDAFC4) TLName() string {
	return "account.updateBusinessGreetingMessage"
}
func NewMethodAccountUpdateBusinessGreetingMessage_66CDAFC4() *MethodAccountUpdateBusinessGreetingMessage_66CDAFC4 {
	return &MethodAccountUpdateBusinessGreetingMessage_66CDAFC4{}
}

type MethodAccountUpdateBusinessIntro_A614D034 struct {
	FFlags1 uint32
	FIntro2 core.Value
}

func (*MethodAccountUpdateBusinessIntro_A614D034) TLID() uint32 { return 0xa614d034 }
func (*MethodAccountUpdateBusinessIntro_A614D034) TLName() string {
	return "account.updateBusinessIntro"
}
func NewMethodAccountUpdateBusinessIntro_A614D034() *MethodAccountUpdateBusinessIntro_A614D034 {
	return &MethodAccountUpdateBusinessIntro_A614D034{}
}

type MethodAccountUpdateBusinessLocation_9E6B131A struct {
	FFlags1    uint32
	FGeoPoint2 core.Value
	FAddress3  *core.String
}

func (*MethodAccountUpdateBusinessLocation_9E6B131A) TLID() uint32 { return 0x9e6b131a }
func (*MethodAccountUpdateBusinessLocation_9E6B131A) TLName() string {
	return "account.updateBusinessLocation"
}
func NewMethodAccountUpdateBusinessLocation_9E6B131A() *MethodAccountUpdateBusinessLocation_9E6B131A {
	return &MethodAccountUpdateBusinessLocation_9E6B131A{}
}

type MethodAccountUpdateBusinessWorkHours_4B00E066 struct {
	FFlags1             uint32
	FBusinessWorkHours2 core.Value
}

func (*MethodAccountUpdateBusinessWorkHours_4B00E066) TLID() uint32 { return 0x4b00e066 }
func (*MethodAccountUpdateBusinessWorkHours_4B00E066) TLName() string {
	return "account.updateBusinessWorkHours"
}
func NewMethodAccountUpdateBusinessWorkHours_4B00E066() *MethodAccountUpdateBusinessWorkHours_4B00E066 {
	return &MethodAccountUpdateBusinessWorkHours_4B00E066{}
}

type MethodAccountUpdateColor_684D214E struct {
	FFlags1      uint32
	FForProfile2 bool
	FColor3      core.Value
}

func (*MethodAccountUpdateColor_684D214E) TLID() uint32   { return 0x684d214e }
func (*MethodAccountUpdateColor_684D214E) TLName() string { return "account.updateColor" }
func NewMethodAccountUpdateColor_684D214E() *MethodAccountUpdateColor_684D214E {
	return &MethodAccountUpdateColor_684D214E{}
}

type MethodAccountUpdateConnectedBot_66A08C7E struct {
	FFlags1      uint32
	FDeleted2    bool
	FRights3     core.Value
	FBot4        core.Value
	FRecipients5 core.Value
}

func (*MethodAccountUpdateConnectedBot_66A08C7E) TLID() uint32   { return 0x66a08c7e }
func (*MethodAccountUpdateConnectedBot_66A08C7E) TLName() string { return "account.updateConnectedBot" }
func NewMethodAccountUpdateConnectedBot_66A08C7E() *MethodAccountUpdateConnectedBot_66A08C7E {
	return &MethodAccountUpdateConnectedBot_66A08C7E{}
}

type MethodAccountUpdateDeviceLocked_38DF3532 struct {
	FPeriod1 int32
}

func (*MethodAccountUpdateDeviceLocked_38DF3532) TLID() uint32   { return 0x38df3532 }
func (*MethodAccountUpdateDeviceLocked_38DF3532) TLName() string { return "account.updateDeviceLocked" }
func NewMethodAccountUpdateDeviceLocked_38DF3532() *MethodAccountUpdateDeviceLocked_38DF3532 {
	return &MethodAccountUpdateDeviceLocked_38DF3532{}
}

type MethodAccountUpdateEmojiStatus_FBD3DE6B struct {
	FEmojiStatus1 core.Value
}

func (*MethodAccountUpdateEmojiStatus_FBD3DE6B) TLID() uint32   { return 0xfbd3de6b }
func (*MethodAccountUpdateEmojiStatus_FBD3DE6B) TLName() string { return "account.updateEmojiStatus" }
func NewMethodAccountUpdateEmojiStatus_FBD3DE6B() *MethodAccountUpdateEmojiStatus_FBD3DE6B {
	return &MethodAccountUpdateEmojiStatus_FBD3DE6B{}
}

type MethodAccountUpdateNotifySettings_84BE5B93 struct {
	FPeer1     core.Value
	FSettings2 core.Value
}

func (*MethodAccountUpdateNotifySettings_84BE5B93) TLID() uint32 { return 0x84be5b93 }
func (*MethodAccountUpdateNotifySettings_84BE5B93) TLName() string {
	return "account.updateNotifySettings"
}
func NewMethodAccountUpdateNotifySettings_84BE5B93() *MethodAccountUpdateNotifySettings_84BE5B93 {
	return &MethodAccountUpdateNotifySettings_84BE5B93{}
}

type MethodAccountUpdatePasswordSettings_A59B102F struct {
	FPassword1    core.Value
	FNewSettings2 core.Value
}

func (*MethodAccountUpdatePasswordSettings_A59B102F) TLID() uint32 { return 0xa59b102f }
func (*MethodAccountUpdatePasswordSettings_A59B102F) TLName() string {
	return "account.updatePasswordSettings"
}
func NewMethodAccountUpdatePasswordSettings_A59B102F() *MethodAccountUpdatePasswordSettings_A59B102F {
	return &MethodAccountUpdatePasswordSettings_A59B102F{}
}

type MethodAccountUpdatePersonalChannel_D94305E0 struct {
	FChannel1 core.Value
}

func (*MethodAccountUpdatePersonalChannel_D94305E0) TLID() uint32 { return 0xd94305e0 }
func (*MethodAccountUpdatePersonalChannel_D94305E0) TLName() string {
	return "account.updatePersonalChannel"
}
func NewMethodAccountUpdatePersonalChannel_D94305E0() *MethodAccountUpdatePersonalChannel_D94305E0 {
	return &MethodAccountUpdatePersonalChannel_D94305E0{}
}

type MethodAccountUpdateProfile_78515775 struct {
	FFlags1     uint32
	FFirstName2 *core.String
	FLastName3  *core.String
	FAbout4     *core.String
}

func (*MethodAccountUpdateProfile_78515775) TLID() uint32   { return 0x78515775 }
func (*MethodAccountUpdateProfile_78515775) TLName() string { return "account.updateProfile" }
func NewMethodAccountUpdateProfile_78515775() *MethodAccountUpdateProfile_78515775 {
	return &MethodAccountUpdateProfile_78515775{}
}

type MethodAccountUpdateStatus_6628562C struct {
	FOffline1 core.Value
}

func (*MethodAccountUpdateStatus_6628562C) TLID() uint32   { return 0x6628562c }
func (*MethodAccountUpdateStatus_6628562C) TLName() string { return "account.updateStatus" }
func NewMethodAccountUpdateStatus_6628562C() *MethodAccountUpdateStatus_6628562C {
	return &MethodAccountUpdateStatus_6628562C{}
}

type MethodAccountUpdateTheme_2BF40CCC struct {
	FFlags1    uint32
	FFormat2   core.String
	FTheme3    core.Value
	FSlug4     *core.String
	FTitle5    *core.String
	FDocument6 core.Value
	FSettings7 *[]core.Value
}

func (*MethodAccountUpdateTheme_2BF40CCC) TLID() uint32   { return 0x2bf40ccc }
func (*MethodAccountUpdateTheme_2BF40CCC) TLName() string { return "account.updateTheme" }
func NewMethodAccountUpdateTheme_2BF40CCC() *MethodAccountUpdateTheme_2BF40CCC {
	return &MethodAccountUpdateTheme_2BF40CCC{}
}

type MethodAccountUpdateUsername_3E0BDD7C struct {
	FUsername1 core.String
}

func (*MethodAccountUpdateUsername_3E0BDD7C) TLID() uint32   { return 0x3e0bdd7c }
func (*MethodAccountUpdateUsername_3E0BDD7C) TLName() string { return "account.updateUsername" }
func NewMethodAccountUpdateUsername_3E0BDD7C() *MethodAccountUpdateUsername_3E0BDD7C {
	return &MethodAccountUpdateUsername_3E0BDD7C{}
}

type MethodAccountUpdateWebBrowserSettings_9ADF82FE struct {
	FFlags1               uint32
	FOpenExternalBrowser2 bool
	FDisplayCloseButton3  bool
}

func (*MethodAccountUpdateWebBrowserSettings_9ADF82FE) TLID() uint32 { return 0x9adf82fe }
func (*MethodAccountUpdateWebBrowserSettings_9ADF82FE) TLName() string {
	return "account.updateWebBrowserSettings"
}
func NewMethodAccountUpdateWebBrowserSettings_9ADF82FE() *MethodAccountUpdateWebBrowserSettings_9ADF82FE {
	return &MethodAccountUpdateWebBrowserSettings_9ADF82FE{}
}

type MethodAccountUploadRingtone_831A83A2 struct {
	FFile1     core.Value
	FFileName2 core.String
	FMimeType3 core.String
}

func (*MethodAccountUploadRingtone_831A83A2) TLID() uint32   { return 0x831a83a2 }
func (*MethodAccountUploadRingtone_831A83A2) TLName() string { return "account.uploadRingtone" }
func NewMethodAccountUploadRingtone_831A83A2() *MethodAccountUploadRingtone_831A83A2 {
	return &MethodAccountUploadRingtone_831A83A2{}
}

type MethodAccountUploadTheme_1C3DB333 struct {
	FFlags1    uint32
	FFile2     core.Value
	FThumb3    core.Value
	FFileName4 core.String
	FMimeType5 core.String
}

func (*MethodAccountUploadTheme_1C3DB333) TLID() uint32   { return 0x1c3db333 }
func (*MethodAccountUploadTheme_1C3DB333) TLName() string { return "account.uploadTheme" }
func NewMethodAccountUploadTheme_1C3DB333() *MethodAccountUploadTheme_1C3DB333 {
	return &MethodAccountUploadTheme_1C3DB333{}
}

type MethodAccountUploadWallPaper_E39A8F03 struct {
	FFlags1    uint32
	FForChat2  bool
	FFile3     core.Value
	FMimeType4 core.String
	FSettings5 core.Value
}

func (*MethodAccountUploadWallPaper_E39A8F03) TLID() uint32   { return 0xe39a8f03 }
func (*MethodAccountUploadWallPaper_E39A8F03) TLName() string { return "account.uploadWallPaper" }
func NewMethodAccountUploadWallPaper_E39A8F03() *MethodAccountUploadWallPaper_E39A8F03 {
	return &MethodAccountUploadWallPaper_E39A8F03{}
}

type MethodAccountVerifyEmail_032DA4CF struct {
	FPurpose1      core.Value
	FVerification2 core.Value
}

func (*MethodAccountVerifyEmail_032DA4CF) TLID() uint32   { return 0x032da4cf }
func (*MethodAccountVerifyEmail_032DA4CF) TLName() string { return "account.verifyEmail" }
func NewMethodAccountVerifyEmail_032DA4CF() *MethodAccountVerifyEmail_032DA4CF {
	return &MethodAccountVerifyEmail_032DA4CF{}
}

type MethodAccountVerifyPhone_4DD3A7F6 struct {
	FPhoneNumber1   core.String
	FPhoneCodeHash2 core.String
	FPhoneCode3     core.String
}

func (*MethodAccountVerifyPhone_4DD3A7F6) TLID() uint32   { return 0x4dd3a7f6 }
func (*MethodAccountVerifyPhone_4DD3A7F6) TLName() string { return "account.verifyPhone" }
func NewMethodAccountVerifyPhone_4DD3A7F6() *MethodAccountVerifyPhone_4DD3A7F6 {
	return &MethodAccountVerifyPhone_4DD3A7F6{}
}

type ConstructorAccountWallPapers_CDC3858C struct {
	FHash1       int64
	FWallpapers2 []core.Value
}

func (*ConstructorAccountWallPapers_CDC3858C) TLID() uint32              { return 0xcdc3858c }
func (*ConstructorAccountWallPapers_CDC3858C) TLName() string            { return "account.wallPapers" }
func (*ConstructorAccountWallPapers_CDC3858C) isBoxedAccountWallPapers() {}
func NewConstructorAccountWallPapers_CDC3858C() *ConstructorAccountWallPapers_CDC3858C {
	return &ConstructorAccountWallPapers_CDC3858C{}
}

type ConstructorAccountWallPapersNotModified_1C199183 struct {
}

func (*ConstructorAccountWallPapersNotModified_1C199183) TLID() uint32 { return 0x1c199183 }
func (*ConstructorAccountWallPapersNotModified_1C199183) TLName() string {
	return "account.wallPapersNotModified"
}
func (*ConstructorAccountWallPapersNotModified_1C199183) isBoxedAccountWallPapers() {}
func NewConstructorAccountWallPapersNotModified_1C199183() *ConstructorAccountWallPapersNotModified_1C199183 {
	return &ConstructorAccountWallPapersNotModified_1C199183{}
}

type ConstructorAccountWebAuthorizations_ED56C9FC struct {
	FAuthorizations1 []core.Value
	FUsers2          []core.Value
}

func (*ConstructorAccountWebAuthorizations_ED56C9FC) TLID() uint32 { return 0xed56c9fc }
func (*ConstructorAccountWebAuthorizations_ED56C9FC) TLName() string {
	return "account.webAuthorizations"
}
func (*ConstructorAccountWebAuthorizations_ED56C9FC) isBoxedAccountWebAuthorizations() {}
func NewConstructorAccountWebAuthorizations_ED56C9FC() *ConstructorAccountWebAuthorizations_ED56C9FC {
	return &ConstructorAccountWebAuthorizations_ED56C9FC{}
}

type ConstructorAccountWebBrowserSettings_79EB8CB3 struct {
	FFlags1               uint32
	FOpenExternalBrowser2 bool
	FDisplayCloseButton3  bool
	FExternalExceptions4  []core.Value
	FInappExceptions5     []core.Value
	FHash6                int64
}

func (*ConstructorAccountWebBrowserSettings_79EB8CB3) TLID() uint32 { return 0x79eb8cb3 }
func (*ConstructorAccountWebBrowserSettings_79EB8CB3) TLName() string {
	return "account.webBrowserSettings"
}
func (*ConstructorAccountWebBrowserSettings_79EB8CB3) isBoxedAccountWebBrowserSettings() {}
func NewConstructorAccountWebBrowserSettings_79EB8CB3() *ConstructorAccountWebBrowserSettings_79EB8CB3 {
	return &ConstructorAccountWebBrowserSettings_79EB8CB3{}
}

type ConstructorAccountWebBrowserSettingsNotModified_C31C8F4E struct {
}

func (*ConstructorAccountWebBrowserSettingsNotModified_C31C8F4E) TLID() uint32 { return 0xc31c8f4e }
func (*ConstructorAccountWebBrowserSettingsNotModified_C31C8F4E) TLName() string {
	return "account.webBrowserSettingsNotModified"
}
func (*ConstructorAccountWebBrowserSettingsNotModified_C31C8F4E) isBoxedAccountWebBrowserSettings() {}
func NewConstructorAccountWebBrowserSettingsNotModified_C31C8F4E() *ConstructorAccountWebBrowserSettingsNotModified_C31C8F4E {
	return &ConstructorAccountWebBrowserSettingsNotModified_C31C8F4E{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "account.acceptAuthorization", Constructor: 0xf3ed4c73, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot_id", Type: "long", Flag: -1, Index: 0}, {Name: "scope", Type: "string", Flag: -1, Index: 1}, {Name: "public_key", Type: "string", Flag: -1, Index: 2}, {Name: "value_hashes", Type: "Vector<SecureValueHash>", Flag: -1, Index: 3}, {Name: "credentials", Type: "SecureCredentialsEncrypted", Flag: -1, Index: 4}}}, func() core.Value { return &MethodAccountAcceptAuthorization_F3ED4C73{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.authorizationForm", Constructor: 0xad2e1cd8, Result: "account.AuthorizationForm", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "required_types", Type: "Vector<SecureRequiredType>", Flag: -1, Index: 1}, {Name: "values", Type: "Vector<SecureValue>", Flag: -1, Index: 2}, {Name: "errors", Type: "Vector<SecureValueError>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "privacy_policy_url", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorAccountAuthorizationForm_AD2E1CD8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.authorizations", Constructor: 0x4bff8ea0, Result: "account.Authorizations", Function: false, Fields: []core.Field{{Name: "authorization_ttl_days", Type: "int", Flag: -1, Index: 0}, {Name: "authorizations", Type: "Vector<Authorization>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountAuthorizations_4BFF8EA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.autoDownloadSettings", Constructor: 0x63cacf26, Result: "account.AutoDownloadSettings", Function: false, Fields: []core.Field{{Name: "low", Type: "AutoDownloadSettings", Flag: -1, Index: 0}, {Name: "medium", Type: "AutoDownloadSettings", Flag: -1, Index: 1}, {Name: "high", Type: "AutoDownloadSettings", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorAccountAutoDownloadSettings_63CACF26{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.autoSaveSettings", Constructor: 0x4c3e069d, Result: "account.AutoSaveSettings", Function: false, Fields: []core.Field{{Name: "users_settings", Type: "AutoSaveSettings", Flag: -1, Index: 0}, {Name: "chats_settings", Type: "AutoSaveSettings", Flag: -1, Index: 1}, {Name: "broadcasts_settings", Type: "AutoSaveSettings", Flag: -1, Index: 2}, {Name: "exceptions", Type: "Vector<AutoSaveException>", Flag: -1, Index: 3}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorAccountAutoSaveSettings_4C3E069D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.businessChatLinks", Constructor: 0xec43a2d1, Result: "account.BusinessChatLinks", Function: false, Fields: []core.Field{{Name: "links", Type: "Vector<BusinessChatLink>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorAccountBusinessChatLinks_EC43A2D1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.cancelPasswordEmail", Constructor: 0xc1cbd5b6, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountCancelPasswordEmail_C1CBD5B6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.changeAuthorizationSettings", Constructor: 0x40f48462, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "confirmed", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}, {Name: "encrypted_requests_disabled", Type: "flags.0?Bool", Flag: 0, Index: 3}, {Name: "call_requests_disabled", Type: "flags.1?Bool", Flag: 1, Index: 4}}}, func() core.Value { return &MethodAccountChangeAuthorizationSettings_40F48462{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.changePhone", Constructor: 0x70c32edb, Result: "User", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 1}, {Name: "phone_code", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountChangePhone_70C32EDB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.chatThemes", Constructor: 0xbe098173, Result: "account.ChatThemes", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}, {Name: "themes", Type: "Vector<ChatTheme>", Flag: -1, Index: 2}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 5}}}, func() core.Value { return &ConstructorAccountChatThemes_BE098173{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.chatThemesNotModified", Constructor: 0xe011e1c4, Result: "account.ChatThemes", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountChatThemesNotModified_E011E1C4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.checkUsername", Constructor: 0x2714d86c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "username", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountCheckUsername_2714D86C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.clearRecentEmojiStatuses", Constructor: 0x18201aae, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountClearRecentEmojiStatuses_18201AAE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.confirmBotConnection", Constructor: 0x67ed1f68, Result: "Bool", Function: true, Fields: []core.Field{{Name: "bot_id", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountConfirmBotConnection_67ED1F68{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.confirmPasswordEmail", Constructor: 0x8fdf1920, Result: "Bool", Function: true, Fields: []core.Field{{Name: "code", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountConfirmPasswordEmail_8FDF1920{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.confirmPhone", Constructor: 0x5f2178c3, Result: "Bool", Function: true, Fields: []core.Field{{Name: "phone_code_hash", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountConfirmPhone_5F2178C3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.connectedBots", Constructor: 0x17d7f87b, Result: "account.ConnectedBots", Function: false, Fields: []core.Field{{Name: "connected_bots", Type: "Vector<ConnectedBot>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountConnectedBots_17D7F87B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.contentSettings", Constructor: 0x57e28221, Result: "account.ContentSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "sensitive_enabled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "sensitive_can_change", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorAccountContentSettings_57E28221{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.createBusinessChatLink", Constructor: 0x8851e68e, Result: "BusinessChatLink", Function: true, Fields: []core.Field{{Name: "link", Type: "InputBusinessChatLink", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountCreateBusinessChatLink_8851E68E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.createTheme", Constructor: 0x652e4400, Result: "Theme", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "slug", Type: "string", Flag: -1, Index: 1}, {Name: "title", Type: "string", Flag: -1, Index: 2}, {Name: "document", Type: "flags.2?InputDocument", Flag: 2, Index: 3}, {Name: "settings", Type: "flags.3?Vector<InputThemeSettings>", Flag: 3, Index: 4}}}, func() core.Value { return &MethodAccountCreateTheme_652E4400{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.declinePasswordReset", Constructor: 0x4c9409f6, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountDeclinePasswordReset_4C9409F6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.deleteAccount", Constructor: 0xa2c0cf74, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "reason", Type: "string", Flag: -1, Index: 1}, {Name: "password", Type: "flags.0?InputCheckPasswordSRP", Flag: 0, Index: 2}}}, func() core.Value { return &MethodAccountDeleteAccount_A2C0CF74{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.deleteAutoSaveExceptions", Constructor: 0x53bc0020, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountDeleteAutoSaveExceptions_53BC0020{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.deleteBusinessChatLink", Constructor: 0x60073674, Result: "Bool", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountDeleteBusinessChatLink_60073674{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.deletePasskey", Constructor: 0xf5b5563f, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountDeletePasskey_F5B5563F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.deleteSecureValue", Constructor: 0xb880bc4b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "types", Type: "Vector<SecureValueType>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountDeleteSecureValue_B880BC4B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.deleteWebBrowserSettingsExceptions", Constructor: 0x86a0765d, Result: "account.WebBrowserSettings", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountDeleteWebBrowserSettingsExceptions_86A0765D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.disablePeerConnectedBot", Constructor: 0x5e437ed9, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountDisablePeerConnectedBot_5E437ED9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.editBusinessChatLink", Constructor: 0x8c3410af, Result: "BusinessChatLink", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}, {Name: "link", Type: "InputBusinessChatLink", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountEditBusinessChatLink_8C3410AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.emailVerified", Constructor: 0x2b96cd1b, Result: "account.EmailVerified", Function: false, Fields: []core.Field{{Name: "email", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountEmailVerified_2B96CD1B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.emailVerifiedLogin", Constructor: 0xe1bb0d61, Result: "account.EmailVerified", Function: false, Fields: []core.Field{{Name: "email", Type: "string", Flag: -1, Index: 0}, {Name: "sent_code", Type: "auth.SentCode", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountEmailVerifiedLogin_E1BB0D61{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.emojiStatuses", Constructor: 0x90c467d1, Result: "account.EmojiStatuses", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "statuses", Type: "Vector<EmojiStatus>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountEmojiStatuses_90C467D1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.emojiStatusesNotModified", Constructor: 0xd08ce645, Result: "account.EmojiStatuses", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountEmojiStatusesNotModified_D08CE645{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.finishTakeoutSession", Constructor: 0x1d2652ee, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "success", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &MethodAccountFinishTakeoutSession_1D2652EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getAccountTTL", Constructor: 0x08fc711d, Result: "AccountDaysTTL", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetAccountTTL_08FC711D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getAllSecureValues", Constructor: 0xb288bc7d, Result: "Vector<SecureValue>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetAllSecureValues_B288BC7D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getAuthorizationForm", Constructor: 0xa929597a, Result: "account.AuthorizationForm", Function: true, Fields: []core.Field{{Name: "bot_id", Type: "long", Flag: -1, Index: 0}, {Name: "scope", Type: "string", Flag: -1, Index: 1}, {Name: "public_key", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountGetAuthorizationForm_A929597A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getAuthorizations", Constructor: 0xe320c158, Result: "account.Authorizations", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetAuthorizations_E320C158{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getAutoDownloadSettings", Constructor: 0x56da0b3f, Result: "account.AutoDownloadSettings", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetAutoDownloadSettings_56DA0B3F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getAutoSaveSettings", Constructor: 0xadcbbcda, Result: "account.AutoSaveSettings", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetAutoSaveSettings_ADCBBCDA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getBotBusinessConnection", Constructor: 0x76a86270, Result: "Updates", Function: true, Fields: []core.Field{{Name: "connection_id", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetBotBusinessConnection_76A86270{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getBusinessChatLinks", Constructor: 0x6f70dde1, Result: "account.BusinessChatLinks", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetBusinessChatLinks_6F70DDE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getChannelDefaultEmojiStatuses", Constructor: 0x7727a7d5, Result: "account.EmojiStatuses", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetChannelDefaultEmojiStatuses_7727A7D5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getChannelRestrictedStatusEmojis", Constructor: 0x35a9e0d5, Result: "EmojiList", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetChannelRestrictedStatusEmojis_35A9E0D5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getChatThemes", Constructor: 0xd638de89, Result: "account.Themes", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetChatThemes_D638DE89{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getCollectibleEmojiStatuses", Constructor: 0x2e7b4543, Result: "account.EmojiStatuses", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetCollectibleEmojiStatuses_2E7B4543{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getConnectedBots", Constructor: 0x4ea4c80f, Result: "account.ConnectedBots", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetConnectedBots_4EA4C80F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getContactSignUpNotification", Constructor: 0x9f07c728, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetContactSignUpNotification_9F07C728{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getContentSettings", Constructor: 0x8b9b4dae, Result: "account.ContentSettings", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetContentSettings_8B9B4DAE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getDefaultBackgroundEmojis", Constructor: 0xa60ab9ce, Result: "EmojiList", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetDefaultBackgroundEmojis_A60AB9CE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getDefaultEmojiStatuses", Constructor: 0xd6753386, Result: "account.EmojiStatuses", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetDefaultEmojiStatuses_D6753386{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getDefaultGroupPhotoEmojis", Constructor: 0x915860ae, Result: "EmojiList", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetDefaultGroupPhotoEmojis_915860AE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getDefaultProfilePhotoEmojis", Constructor: 0xe2750328, Result: "EmojiList", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetDefaultProfilePhotoEmojis_E2750328{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getGlobalPrivacySettings", Constructor: 0xeb2b4cf6, Result: "GlobalPrivacySettings", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetGlobalPrivacySettings_EB2B4CF6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getMultiWallPapers", Constructor: 0x65ad71dc, Result: "Vector<WallPaper>", Function: true, Fields: []core.Field{{Name: "wallpapers", Type: "Vector<InputWallPaper>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetMultiWallPapers_65AD71DC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getNotifyExceptions", Constructor: 0x53577479, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "compare_sound", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "compare_stories", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "peer", Type: "flags.0?InputNotifyPeer", Flag: 0, Index: 3}}}, func() core.Value { return &MethodAccountGetNotifyExceptions_53577479{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getNotifySettings", Constructor: 0x12b3ad31, Result: "PeerNotifySettings", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputNotifyPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetNotifySettings_12B3AD31{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getPaidMessagesRevenue", Constructor: 0x19ba4a67, Result: "account.PaidMessagesRevenue", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "parent_peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountGetPaidMessagesRevenue_19BA4A67{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getPasskeys", Constructor: 0xea1f0c52, Result: "account.Passkeys", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetPasskeys_EA1F0C52{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getPassword", Constructor: 0x548a30f5, Result: "account.Password", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetPassword_548A30F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getPasswordSettings", Constructor: 0x9cd4eaf9, Result: "account.PasswordSettings", Function: true, Fields: []core.Field{{Name: "password", Type: "InputCheckPasswordSRP", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetPasswordSettings_9CD4EAF9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getPrivacy", Constructor: 0xdadbc950, Result: "account.PrivacyRules", Function: true, Fields: []core.Field{{Name: "key", Type: "InputPrivacyKey", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetPrivacy_DADBC950{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getReactionsNotifySettings", Constructor: 0x06dd654c, Result: "ReactionsNotifySettings", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetReactionsNotifySettings_06DD654C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getRecentEmojiStatuses", Constructor: 0x0f578105, Result: "account.EmojiStatuses", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetRecentEmojiStatuses_0F578105{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getSavedMusicIds", Constructor: 0xe09d5faf, Result: "account.SavedMusicIds", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetSavedMusicIds_E09D5FAF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getSavedRingtones", Constructor: 0xe1902288, Result: "account.SavedRingtones", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetSavedRingtones_E1902288{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getSecureValue", Constructor: 0x73665bc2, Result: "Vector<SecureValue>", Function: true, Fields: []core.Field{{Name: "types", Type: "Vector<SecureValueType>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetSecureValue_73665BC2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getTheme", Constructor: 0x3a5869ec, Result: "Theme", Function: true, Fields: []core.Field{{Name: "format", Type: "string", Flag: -1, Index: 0}, {Name: "theme", Type: "InputTheme", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountGetTheme_3A5869EC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getThemes", Constructor: 0x7206e458, Result: "account.Themes", Function: true, Fields: []core.Field{{Name: "format", Type: "string", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountGetThemes_7206E458{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getTmpPassword", Constructor: 0x449e0b51, Result: "account.TmpPassword", Function: true, Fields: []core.Field{{Name: "password", Type: "InputCheckPasswordSRP", Flag: -1, Index: 0}, {Name: "period", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountGetTmpPassword_449E0B51{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getUniqueGiftChatThemes", Constructor: 0xe42ce9c9, Result: "account.ChatThemes", Function: true, Fields: []core.Field{{Name: "offset", Type: "string", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}, {Name: "hash", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountGetUniqueGiftChatThemes_E42CE9C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getWallPaper", Constructor: 0xfc8ddbea, Result: "WallPaper", Function: true, Fields: []core.Field{{Name: "wallpaper", Type: "InputWallPaper", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetWallPaper_FC8DDBEA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getWallPapers", Constructor: 0x07967d36, Result: "account.WallPapers", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetWallPapers_07967D36{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getWebAuthorizations", Constructor: 0x182e6d6f, Result: "account.WebAuthorizations", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountGetWebAuthorizations_182E6D6F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.getWebBrowserSettings", Constructor: 0x56655768, Result: "account.WebBrowserSettings", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountGetWebBrowserSettings_56655768{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.initPasskeyRegistration", Constructor: 0x429547e8, Result: "account.PasskeyRegistrationOptions", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountInitPasskeyRegistration_429547E8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.initTakeoutSession", Constructor: 0x8ef3eab0, Result: "account.Takeout", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "contacts", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "message_users", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "message_chats", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "message_megagroups", Type: "flags.3?true", Flag: 3, Index: 4}, {Name: "message_channels", Type: "flags.4?true", Flag: 4, Index: 5}, {Name: "files", Type: "flags.5?true", Flag: 5, Index: 6}, {Name: "file_max_size", Type: "flags.5?long", Flag: 5, Index: 7}}}, func() core.Value { return &MethodAccountInitTakeoutSession_8EF3EAB0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.installTheme", Constructor: 0xc727bb3b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "theme", Type: "flags.1?InputTheme", Flag: 1, Index: 2}, {Name: "format", Type: "flags.2?string", Flag: 2, Index: 3}, {Name: "base_theme", Type: "flags.3?BaseTheme", Flag: 3, Index: 4}}}, func() core.Value { return &MethodAccountInstallTheme_C727BB3B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.installWallPaper", Constructor: 0xfeed5769, Result: "Bool", Function: true, Fields: []core.Field{{Name: "wallpaper", Type: "InputWallPaper", Flag: -1, Index: 0}, {Name: "settings", Type: "WallPaperSettings", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountInstallWallPaper_FEED5769{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.invalidateSignInCodes", Constructor: 0xca8ae8ba, Result: "Bool", Function: true, Fields: []core.Field{{Name: "codes", Type: "Vector<string>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountInvalidateSignInCodes_CA8AE8BA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.paidMessagesRevenue", Constructor: 0x1e109708, Result: "account.PaidMessagesRevenue", Function: false, Fields: []core.Field{{Name: "stars_amount", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountPaidMessagesRevenue_1E109708{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.passkeyRegistrationOptions", Constructor: 0xe16b5ce1, Result: "account.PasskeyRegistrationOptions", Function: false, Fields: []core.Field{{Name: "options", Type: "DataJSON", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountPasskeyRegistrationOptions_E16B5CE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.passkeys", Constructor: 0xf8e0aa1c, Result: "account.Passkeys", Function: false, Fields: []core.Field{{Name: "passkeys", Type: "Vector<Passkey>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountPasskeys_F8E0AA1C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.password", Constructor: 0x957b50fb, Result: "account.Password", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_recovery", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "has_secure_values", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "has_password", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "current_algo", Type: "flags.2?PasswordKdfAlgo", Flag: 2, Index: 4}, {Name: "srp_B", Type: "flags.2?bytes", Flag: 2, Index: 5}, {Name: "srp_id", Type: "flags.2?long", Flag: 2, Index: 6}, {Name: "hint", Type: "flags.3?string", Flag: 3, Index: 7}, {Name: "email_unconfirmed_pattern", Type: "flags.4?string", Flag: 4, Index: 8}, {Name: "new_algo", Type: "PasswordKdfAlgo", Flag: -1, Index: 9}, {Name: "new_secure_algo", Type: "SecurePasswordKdfAlgo", Flag: -1, Index: 10}, {Name: "secure_random", Type: "bytes", Flag: -1, Index: 11}, {Name: "pending_reset_date", Type: "flags.5?int", Flag: 5, Index: 12}, {Name: "login_email_pattern", Type: "flags.6?string", Flag: 6, Index: 13}}}, func() core.Value { return &ConstructorAccountPassword_957B50FB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.passwordInputSettings", Constructor: 0xc23727c9, Result: "account.PasswordInputSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "new_algo", Type: "flags.0?PasswordKdfAlgo", Flag: 0, Index: 1}, {Name: "new_password_hash", Type: "flags.0?bytes", Flag: 0, Index: 2}, {Name: "hint", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "email", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "new_secure_settings", Type: "flags.2?SecureSecretSettings", Flag: 2, Index: 5}}}, func() core.Value { return &ConstructorAccountPasswordInputSettings_C23727C9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.passwordSettings", Constructor: 0x9a5c33e5, Result: "account.PasswordSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "email", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "secure_settings", Type: "flags.1?SecureSecretSettings", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorAccountPasswordSettings_9A5C33E5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.privacyRules", Constructor: 0x50a04e45, Result: "account.PrivacyRules", Function: false, Fields: []core.Field{{Name: "rules", Type: "Vector<PrivacyRule>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorAccountPrivacyRules_50A04E45{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.registerDevice", Constructor: 0xec86017a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_muted", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "token_type", Type: "int", Flag: -1, Index: 2}, {Name: "token", Type: "string", Flag: -1, Index: 3}, {Name: "app_sandbox", Type: "Bool", Flag: -1, Index: 4}, {Name: "secret", Type: "bytes", Flag: -1, Index: 5}, {Name: "other_uids", Type: "Vector<long>", Flag: -1, Index: 6}}}, func() core.Value { return &MethodAccountRegisterDevice_EC86017A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.registerPasskey", Constructor: 0x55b41fd6, Result: "Passkey", Function: true, Fields: []core.Field{{Name: "credential", Type: "InputPasskeyCredential", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountRegisterPasskey_55B41FD6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.reorderUsernames", Constructor: 0xef500eab, Result: "Bool", Function: true, Fields: []core.Field{{Name: "order", Type: "Vector<string>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountReorderUsernames_EF500EAB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.reportPeer", Constructor: 0xc5ba3d86, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "reason", Type: "ReportReason", Flag: -1, Index: 1}, {Name: "message", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountReportPeer_C5BA3D86{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.reportProfilePhoto", Constructor: 0xfa8cc6f5, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "photo_id", Type: "InputPhoto", Flag: -1, Index: 1}, {Name: "reason", Type: "ReportReason", Flag: -1, Index: 2}, {Name: "message", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAccountReportProfilePhoto_FA8CC6F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resendPasswordEmail", Constructor: 0x7a7f2a15, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountResendPasswordEmail_7A7F2A15{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetAuthorization", Constructor: 0xdf77f3bc, Result: "Bool", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountResetAuthorization_DF77F3BC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetNotifySettings", Constructor: 0xdb7e1747, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountResetNotifySettings_DB7E1747{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetPassword", Constructor: 0x9308ce1b, Result: "account.ResetPasswordResult", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountResetPassword_9308CE1B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetPasswordFailedWait", Constructor: 0xe3779861, Result: "account.ResetPasswordResult", Function: false, Fields: []core.Field{{Name: "retry_date", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountResetPasswordFailedWait_E3779861{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetPasswordOk", Constructor: 0xe926d63e, Result: "account.ResetPasswordResult", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountResetPasswordOk_E926D63E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetPasswordRequestedWait", Constructor: 0xe9effc7d, Result: "account.ResetPasswordResult", Function: false, Fields: []core.Field{{Name: "until_date", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountResetPasswordRequestedWait_E9EFFC7D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetWallPapers", Constructor: 0xbb3b9804, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountResetWallPapers_BB3B9804{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetWebAuthorization", Constructor: 0x2d01b9ef, Result: "Bool", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountResetWebAuthorization_2D01B9EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resetWebAuthorizations", Constructor: 0x682d2594, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAccountResetWebAuthorizations_682D2594{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resolveBusinessChatLink", Constructor: 0x5492e5ee, Result: "account.ResolvedBusinessChatLinks", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountResolveBusinessChatLink_5492E5EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.resolvedBusinessChatLinks", Constructor: 0x9a23af21, Result: "account.ResolvedBusinessChatLinks", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "Peer", Flag: -1, Index: 1}, {Name: "message", Type: "string", Flag: -1, Index: 2}, {Name: "entities", Type: "flags.0?Vector<MessageEntity>", Flag: 0, Index: 3}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorAccountResolvedBusinessChatLinks_9A23AF21{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.saveAutoDownloadSettings", Constructor: 0x76f36233, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "low", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "high", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "settings", Type: "AutoDownloadSettings", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAccountSaveAutoDownloadSettings_76F36233{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.saveAutoSaveSettings", Constructor: 0xd69b8361, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "users", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "chats", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "broadcasts", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "peer", Type: "flags.3?InputPeer", Flag: 3, Index: 4}, {Name: "settings", Type: "AutoSaveSettings", Flag: -1, Index: 5}}}, func() core.Value { return &MethodAccountSaveAutoSaveSettings_D69B8361{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.saveMusic", Constructor: 0xb26732a9, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unsave", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "InputDocument", Flag: -1, Index: 2}, {Name: "after_id", Type: "flags.1?InputDocument", Flag: 1, Index: 3}}}, func() core.Value { return &MethodAccountSaveMusic_B26732A9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.saveRingtone", Constructor: 0x3dea5b03, Result: "account.SavedRingtone", Function: true, Fields: []core.Field{{Name: "id", Type: "InputDocument", Flag: -1, Index: 0}, {Name: "unsave", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSaveRingtone_3DEA5B03{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.saveSecureValue", Constructor: 0x899fe31d, Result: "SecureValue", Function: true, Fields: []core.Field{{Name: "value", Type: "InputSecureValue", Flag: -1, Index: 0}, {Name: "secure_secret_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSaveSecureValue_899FE31D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.saveTheme", Constructor: 0xf257106c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "theme", Type: "InputTheme", Flag: -1, Index: 0}, {Name: "unsave", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSaveTheme_F257106C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.saveWallPaper", Constructor: 0x6c5a5b37, Result: "Bool", Function: true, Fields: []core.Field{{Name: "wallpaper", Type: "InputWallPaper", Flag: -1, Index: 0}, {Name: "unsave", Type: "Bool", Flag: -1, Index: 1}, {Name: "settings", Type: "WallPaperSettings", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountSaveWallPaper_6C5A5B37{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.savedMusicIds", Constructor: 0x998d6636, Result: "account.SavedMusicIds", Function: false, Fields: []core.Field{{Name: "ids", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountSavedMusicIds_998D6636{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.savedMusicIdsNotModified", Constructor: 0x4fc81d6e, Result: "account.SavedMusicIds", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountSavedMusicIdsNotModified_4FC81D6E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.savedRingtone", Constructor: 0xb7263f6d, Result: "account.SavedRingtone", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountSavedRingtone_B7263F6D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.savedRingtoneConverted", Constructor: 0x1f307eb7, Result: "account.SavedRingtone", Function: false, Fields: []core.Field{{Name: "document", Type: "Document", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountSavedRingtoneConverted_1F307EB7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.savedRingtones", Constructor: 0xc1e92cc5, Result: "account.SavedRingtones", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "ringtones", Type: "Vector<Document>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountSavedRingtones_C1E92CC5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.savedRingtonesNotModified", Constructor: 0xfbf6e8b1, Result: "account.SavedRingtones", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountSavedRingtonesNotModified_FBF6E8B1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.sendChangePhoneCode", Constructor: 0x82574ae5, Result: "auth.SentCode", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "settings", Type: "CodeSettings", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSendChangePhoneCode_82574AE5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.sendConfirmPhoneCode", Constructor: 0x1b3faa88, Result: "auth.SentCode", Function: true, Fields: []core.Field{{Name: "hash", Type: "string", Flag: -1, Index: 0}, {Name: "settings", Type: "CodeSettings", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSendConfirmPhoneCode_1B3FAA88{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.sendVerifyEmailCode", Constructor: 0x98e037bb, Result: "account.SentEmailCode", Function: true, Fields: []core.Field{{Name: "purpose", Type: "EmailVerifyPurpose", Flag: -1, Index: 0}, {Name: "email", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSendVerifyEmailCode_98E037BB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.sendVerifyPhoneCode", Constructor: 0xa5a356f9, Result: "auth.SentCode", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "settings", Type: "CodeSettings", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSendVerifyPhoneCode_A5A356F9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.sentEmailCode", Constructor: 0x811f854f, Result: "account.SentEmailCode", Function: false, Fields: []core.Field{{Name: "email_pattern", Type: "string", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountSentEmailCode_811F854F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setAccountTTL", Constructor: 0x2442485e, Result: "Bool", Function: true, Fields: []core.Field{{Name: "ttl", Type: "AccountDaysTTL", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountSetAccountTTL_2442485E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setAuthorizationTTL", Constructor: 0xbf899aa0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "authorization_ttl_days", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountSetAuthorizationTTL_BF899AA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setContactSignUpNotification", Constructor: 0xcff43f61, Result: "Bool", Function: true, Fields: []core.Field{{Name: "silent", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountSetContactSignUpNotification_CFF43F61{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setContentSettings", Constructor: 0xb574b16b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "sensitive_enabled", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &MethodAccountSetContentSettings_B574B16B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setGlobalPrivacySettings", Constructor: 0x1edaaac2, Result: "GlobalPrivacySettings", Function: true, Fields: []core.Field{{Name: "settings", Type: "GlobalPrivacySettings", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountSetGlobalPrivacySettings_1EDAAAC2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setMainProfileTab", Constructor: 0x5dee78b0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "tab", Type: "ProfileTab", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountSetMainProfileTab_5DEE78B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setPrivacy", Constructor: 0xc9f81ce8, Result: "account.PrivacyRules", Function: true, Fields: []core.Field{{Name: "key", Type: "InputPrivacyKey", Flag: -1, Index: 0}, {Name: "rules", Type: "Vector<InputPrivacyRule>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountSetPrivacy_C9F81CE8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.setReactionsNotifySettings", Constructor: 0x316ce548, Result: "ReactionsNotifySettings", Function: true, Fields: []core.Field{{Name: "settings", Type: "ReactionsNotifySettings", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountSetReactionsNotifySettings_316CE548{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.takeout", Constructor: 0x4dba4501, Result: "account.Takeout", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAccountTakeout_4DBA4501{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.themes", Constructor: 0x9a3d8c6d, Result: "account.Themes", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "themes", Type: "Vector<Theme>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountThemes_9A3D8C6D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.themesNotModified", Constructor: 0xf41eb622, Result: "account.Themes", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountThemesNotModified_F41EB622{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.tmpPassword", Constructor: 0xdb64fd34, Result: "account.TmpPassword", Function: false, Fields: []core.Field{{Name: "tmp_password", Type: "bytes", Flag: -1, Index: 0}, {Name: "valid_until", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountTmpPassword_DB64FD34{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.toggleConnectedBotPaused", Constructor: 0x646e1097, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "paused", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountToggleConnectedBotPaused_646E1097{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.toggleNoPaidMessagesException", Constructor: 0xfe2eda76, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "refund_charged", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "require_payment", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "parent_peer", Type: "flags.1?InputPeer", Flag: 1, Index: 3}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 4}}}, func() core.Value { return &MethodAccountToggleNoPaidMessagesException_FE2EDA76{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.toggleSponsoredMessages", Constructor: 0xb9d9a38d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "enabled", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountToggleSponsoredMessages_B9D9A38D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.toggleUsername", Constructor: 0x58d6b376, Result: "Bool", Function: true, Fields: []core.Field{{Name: "username", Type: "string", Flag: -1, Index: 0}, {Name: "active", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountToggleUsername_58D6B376{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.toggleWebBrowserSettingsException", Constructor: 0x60ed4229, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "delete", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "open_external_browser", Type: "flags.0?Bool", Flag: 0, Index: 2}, {Name: "url", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAccountToggleWebBrowserSettingsException_60ED4229{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.unregisterDevice", Constructor: 0x6a0d3206, Result: "Bool", Function: true, Fields: []core.Field{{Name: "token_type", Type: "int", Flag: -1, Index: 0}, {Name: "token", Type: "string", Flag: -1, Index: 1}, {Name: "other_uids", Type: "Vector<long>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountUnregisterDevice_6A0D3206{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateBirthday", Constructor: 0xcc6e0c11, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "birthday", Type: "flags.0?Birthday", Flag: 0, Index: 1}}}, func() core.Value { return &MethodAccountUpdateBirthday_CC6E0C11{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateBusinessAwayMessage", Constructor: 0xa26a7fa5, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "message", Type: "flags.0?InputBusinessAwayMessage", Flag: 0, Index: 1}}}, func() core.Value { return &MethodAccountUpdateBusinessAwayMessage_A26A7FA5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateBusinessGreetingMessage", Constructor: 0x66cdafc4, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "message", Type: "flags.0?InputBusinessGreetingMessage", Flag: 0, Index: 1}}}, func() core.Value { return &MethodAccountUpdateBusinessGreetingMessage_66CDAFC4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateBusinessIntro", Constructor: 0xa614d034, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "intro", Type: "flags.0?InputBusinessIntro", Flag: 0, Index: 1}}}, func() core.Value { return &MethodAccountUpdateBusinessIntro_A614D034{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateBusinessLocation", Constructor: 0x9e6b131a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "geo_point", Type: "flags.1?InputGeoPoint", Flag: 1, Index: 1}, {Name: "address", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &MethodAccountUpdateBusinessLocation_9E6B131A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateBusinessWorkHours", Constructor: 0x4b00e066, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "business_work_hours", Type: "flags.0?BusinessWorkHours", Flag: 0, Index: 1}}}, func() core.Value { return &MethodAccountUpdateBusinessWorkHours_4B00E066{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateColor", Constructor: 0x684d214e, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "for_profile", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "color", Type: "flags.2?PeerColor", Flag: 2, Index: 2}}}, func() core.Value { return &MethodAccountUpdateColor_684D214E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateConnectedBot", Constructor: 0x66a08c7e, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "deleted", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "rights", Type: "flags.0?BusinessBotRights", Flag: 0, Index: 2}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 3}, {Name: "recipients", Type: "InputBusinessBotRecipients", Flag: -1, Index: 4}}}, func() core.Value { return &MethodAccountUpdateConnectedBot_66A08C7E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateDeviceLocked", Constructor: 0x38df3532, Result: "Bool", Function: true, Fields: []core.Field{{Name: "period", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountUpdateDeviceLocked_38DF3532{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateEmojiStatus", Constructor: 0xfbd3de6b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "emoji_status", Type: "EmojiStatus", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountUpdateEmojiStatus_FBD3DE6B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateNotifySettings", Constructor: 0x84be5b93, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputNotifyPeer", Flag: -1, Index: 0}, {Name: "settings", Type: "InputPeerNotifySettings", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountUpdateNotifySettings_84BE5B93{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updatePasswordSettings", Constructor: 0xa59b102f, Result: "Bool", Function: true, Fields: []core.Field{{Name: "password", Type: "InputCheckPasswordSRP", Flag: -1, Index: 0}, {Name: "new_settings", Type: "account.PasswordInputSettings", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountUpdatePasswordSettings_A59B102F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updatePersonalChannel", Constructor: 0xd94305e0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "channel", Type: "InputChannel", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountUpdatePersonalChannel_D94305E0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateProfile", Constructor: 0x78515775, Result: "User", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "first_name", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "last_name", Type: "flags.1?string", Flag: 1, Index: 2}, {Name: "about", Type: "flags.2?string", Flag: 2, Index: 3}}}, func() core.Value { return &MethodAccountUpdateProfile_78515775{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateStatus", Constructor: 0x6628562c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "offline", Type: "Bool", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountUpdateStatus_6628562C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateTheme", Constructor: 0x2bf40ccc, Result: "Theme", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "format", Type: "string", Flag: -1, Index: 1}, {Name: "theme", Type: "InputTheme", Flag: -1, Index: 2}, {Name: "slug", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "title", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "document", Type: "flags.2?InputDocument", Flag: 2, Index: 5}, {Name: "settings", Type: "flags.3?Vector<InputThemeSettings>", Flag: 3, Index: 6}}}, func() core.Value { return &MethodAccountUpdateTheme_2BF40CCC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateUsername", Constructor: 0x3e0bdd7c, Result: "User", Function: true, Fields: []core.Field{{Name: "username", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAccountUpdateUsername_3E0BDD7C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.updateWebBrowserSettings", Constructor: 0x9adf82fe, Result: "account.WebBrowserSettings", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "open_external_browser", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "display_close_button", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &MethodAccountUpdateWebBrowserSettings_9ADF82FE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.uploadRingtone", Constructor: 0x831a83a2, Result: "Document", Function: true, Fields: []core.Field{{Name: "file", Type: "InputFile", Flag: -1, Index: 0}, {Name: "file_name", Type: "string", Flag: -1, Index: 1}, {Name: "mime_type", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountUploadRingtone_831A83A2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.uploadTheme", Constructor: 0x1c3db333, Result: "Document", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "file", Type: "InputFile", Flag: -1, Index: 1}, {Name: "thumb", Type: "flags.0?InputFile", Flag: 0, Index: 2}, {Name: "file_name", Type: "string", Flag: -1, Index: 3}, {Name: "mime_type", Type: "string", Flag: -1, Index: 4}}}, func() core.Value { return &MethodAccountUploadTheme_1C3DB333{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.uploadWallPaper", Constructor: 0xe39a8f03, Result: "WallPaper", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "for_chat", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "file", Type: "InputFile", Flag: -1, Index: 2}, {Name: "mime_type", Type: "string", Flag: -1, Index: 3}, {Name: "settings", Type: "WallPaperSettings", Flag: -1, Index: 4}}}, func() core.Value { return &MethodAccountUploadWallPaper_E39A8F03{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.verifyEmail", Constructor: 0x032da4cf, Result: "account.EmailVerified", Function: true, Fields: []core.Field{{Name: "purpose", Type: "EmailVerifyPurpose", Flag: -1, Index: 0}, {Name: "verification", Type: "EmailVerification", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAccountVerifyEmail_032DA4CF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.verifyPhone", Constructor: 0x4dd3a7f6, Result: "Bool", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 1}, {Name: "phone_code", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAccountVerifyPhone_4DD3A7F6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.wallPapers", Constructor: 0xcdc3858c, Result: "account.WallPapers", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "wallpapers", Type: "Vector<WallPaper>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountWallPapers_CDC3858C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.wallPapersNotModified", Constructor: 0x1c199183, Result: "account.WallPapers", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountWallPapersNotModified_1C199183{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.webAuthorizations", Constructor: 0xed56c9fc, Result: "account.WebAuthorizations", Function: false, Fields: []core.Field{{Name: "authorizations", Type: "Vector<WebAuthorization>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAccountWebAuthorizations_ED56C9FC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.webBrowserSettings", Constructor: 0x79eb8cb3, Result: "account.WebBrowserSettings", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "open_external_browser", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "display_close_button", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "external_exceptions", Type: "Vector<WebDomainException>", Flag: -1, Index: 3}, {Name: "inapp_exceptions", Type: "Vector<WebDomainException>", Flag: -1, Index: 4}, {Name: "hash", Type: "long", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorAccountWebBrowserSettings_79EB8CB3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "account.webBrowserSettingsNotModified", Constructor: 0xc31c8f4e, Result: "account.WebBrowserSettings", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAccountWebBrowserSettingsNotModified_C31C8F4E{} }); err != nil {
		return err
	}
	return nil
}
