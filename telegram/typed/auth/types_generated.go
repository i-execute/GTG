package auth

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedAuthAuthorization interface {
	core.Value
	isBoxedAuthAuthorization()
}
type BoxedAuthCodeType interface {
	core.Value
	isBoxedAuthCodeType()
}
type BoxedAuthExportedAuthorization interface {
	core.Value
	isBoxedAuthExportedAuthorization()
}
type BoxedAuthFirebasePnvIntent interface {
	core.Value
	isBoxedAuthFirebasePnvIntent()
}
type BoxedAuthLoggedOut interface {
	core.Value
	isBoxedAuthLoggedOut()
}
type BoxedAuthLoginToken interface {
	core.Value
	isBoxedAuthLoginToken()
}
type BoxedAuthPasskeyLoginOptions interface {
	core.Value
	isBoxedAuthPasskeyLoginOptions()
}
type BoxedAuthPasswordRecovery interface {
	core.Value
	isBoxedAuthPasswordRecovery()
}
type BoxedAuthSentCode interface {
	core.Value
	isBoxedAuthSentCode()
}
type BoxedAuthSentCodeType interface {
	core.Value
	isBoxedAuthSentCodeType()
}

type MethodAuthAcceptLoginToken_E894AD4D struct {
	FToken1 core.Bytes
}

func (*MethodAuthAcceptLoginToken_E894AD4D) TLID() uint32   { return 0xe894ad4d }
func (*MethodAuthAcceptLoginToken_E894AD4D) TLName() string { return "auth.acceptLoginToken" }
func NewMethodAuthAcceptLoginToken_E894AD4D() *MethodAuthAcceptLoginToken_E894AD4D {
	return &MethodAuthAcceptLoginToken_E894AD4D{}
}

type ConstructorAuthAuthorization_2EA2C0D4 struct {
	FFlags1                 uint32
	FSetupPasswordRequired2 bool
	FOtherwiseReloginDays3  *int32
	FTmpSessions4           *int32
	FFutureAuthToken5       *core.Bytes
	FUser6                  core.Value
}

func (*ConstructorAuthAuthorization_2EA2C0D4) TLID() uint32              { return 0x2ea2c0d4 }
func (*ConstructorAuthAuthorization_2EA2C0D4) TLName() string            { return "auth.authorization" }
func (*ConstructorAuthAuthorization_2EA2C0D4) isBoxedAuthAuthorization() {}
func NewConstructorAuthAuthorization_2EA2C0D4() *ConstructorAuthAuthorization_2EA2C0D4 {
	return &ConstructorAuthAuthorization_2EA2C0D4{}
}

type ConstructorAuthAuthorizationSignUpRequired_44747E9A struct {
	FFlags1          uint32
	FTermsOfService2 core.Value
}

func (*ConstructorAuthAuthorizationSignUpRequired_44747E9A) TLID() uint32 { return 0x44747e9a }
func (*ConstructorAuthAuthorizationSignUpRequired_44747E9A) TLName() string {
	return "auth.authorizationSignUpRequired"
}
func (*ConstructorAuthAuthorizationSignUpRequired_44747E9A) isBoxedAuthAuthorization() {}
func NewConstructorAuthAuthorizationSignUpRequired_44747E9A() *ConstructorAuthAuthorizationSignUpRequired_44747E9A {
	return &ConstructorAuthAuthorizationSignUpRequired_44747E9A{}
}

type MethodAuthBindTempAuthKey_CDD42A05 struct {
	FPermAuthKeyId1    int64
	FNonce2            int64
	FExpiresAt3        int32
	FEncryptedMessage4 core.Bytes
}

func (*MethodAuthBindTempAuthKey_CDD42A05) TLID() uint32   { return 0xcdd42a05 }
func (*MethodAuthBindTempAuthKey_CDD42A05) TLName() string { return "auth.bindTempAuthKey" }
func NewMethodAuthBindTempAuthKey_CDD42A05() *MethodAuthBindTempAuthKey_CDD42A05 {
	return &MethodAuthBindTempAuthKey_CDD42A05{}
}

type MethodAuthCancelCode_1F040578 struct {
	FPhoneNumber1   core.String
	FPhoneCodeHash2 core.String
}

func (*MethodAuthCancelCode_1F040578) TLID() uint32   { return 0x1f040578 }
func (*MethodAuthCancelCode_1F040578) TLName() string { return "auth.cancelCode" }
func NewMethodAuthCancelCode_1F040578() *MethodAuthCancelCode_1F040578 {
	return &MethodAuthCancelCode_1F040578{}
}

type MethodAuthCancelWebTokenAuthorization_490DADA1 struct {
	FWebAuthToken1 core.String
}

func (*MethodAuthCancelWebTokenAuthorization_490DADA1) TLID() uint32 { return 0x490dada1 }
func (*MethodAuthCancelWebTokenAuthorization_490DADA1) TLName() string {
	return "auth.cancelWebTokenAuthorization"
}
func NewMethodAuthCancelWebTokenAuthorization_490DADA1() *MethodAuthCancelWebTokenAuthorization_490DADA1 {
	return &MethodAuthCancelWebTokenAuthorization_490DADA1{}
}

type MethodAuthCheckPaidAuth_56E59F9C struct {
	FPhoneNumber1   core.String
	FPhoneCodeHash2 core.String
	FFormId3        int64
}

func (*MethodAuthCheckPaidAuth_56E59F9C) TLID() uint32   { return 0x56e59f9c }
func (*MethodAuthCheckPaidAuth_56E59F9C) TLName() string { return "auth.checkPaidAuth" }
func NewMethodAuthCheckPaidAuth_56E59F9C() *MethodAuthCheckPaidAuth_56E59F9C {
	return &MethodAuthCheckPaidAuth_56E59F9C{}
}

type MethodAuthCheckPassword_D18B4D16 struct {
	FPassword1 core.Value
}

func (*MethodAuthCheckPassword_D18B4D16) TLID() uint32   { return 0xd18b4d16 }
func (*MethodAuthCheckPassword_D18B4D16) TLName() string { return "auth.checkPassword" }
func NewMethodAuthCheckPassword_D18B4D16() *MethodAuthCheckPassword_D18B4D16 {
	return &MethodAuthCheckPassword_D18B4D16{}
}

type MethodAuthCheckRecoveryPassword_0D36BF79 struct {
	FCode1 core.String
}

func (*MethodAuthCheckRecoveryPassword_0D36BF79) TLID() uint32   { return 0x0d36bf79 }
func (*MethodAuthCheckRecoveryPassword_0D36BF79) TLName() string { return "auth.checkRecoveryPassword" }
func NewMethodAuthCheckRecoveryPassword_0D36BF79() *MethodAuthCheckRecoveryPassword_0D36BF79 {
	return &MethodAuthCheckRecoveryPassword_0D36BF79{}
}

type ConstructorAuthCodeTypeCall_741CD3E3 struct {
}

func (*ConstructorAuthCodeTypeCall_741CD3E3) TLID() uint32         { return 0x741cd3e3 }
func (*ConstructorAuthCodeTypeCall_741CD3E3) TLName() string       { return "auth.codeTypeCall" }
func (*ConstructorAuthCodeTypeCall_741CD3E3) isBoxedAuthCodeType() {}
func NewConstructorAuthCodeTypeCall_741CD3E3() *ConstructorAuthCodeTypeCall_741CD3E3 {
	return &ConstructorAuthCodeTypeCall_741CD3E3{}
}

type ConstructorAuthCodeTypeFlashCall_226CCEFB struct {
}

func (*ConstructorAuthCodeTypeFlashCall_226CCEFB) TLID() uint32         { return 0x226ccefb }
func (*ConstructorAuthCodeTypeFlashCall_226CCEFB) TLName() string       { return "auth.codeTypeFlashCall" }
func (*ConstructorAuthCodeTypeFlashCall_226CCEFB) isBoxedAuthCodeType() {}
func NewConstructorAuthCodeTypeFlashCall_226CCEFB() *ConstructorAuthCodeTypeFlashCall_226CCEFB {
	return &ConstructorAuthCodeTypeFlashCall_226CCEFB{}
}

type ConstructorAuthCodeTypeFragmentSms_06ED998C struct {
}

func (*ConstructorAuthCodeTypeFragmentSms_06ED998C) TLID() uint32 { return 0x06ed998c }
func (*ConstructorAuthCodeTypeFragmentSms_06ED998C) TLName() string {
	return "auth.codeTypeFragmentSms"
}
func (*ConstructorAuthCodeTypeFragmentSms_06ED998C) isBoxedAuthCodeType() {}
func NewConstructorAuthCodeTypeFragmentSms_06ED998C() *ConstructorAuthCodeTypeFragmentSms_06ED998C {
	return &ConstructorAuthCodeTypeFragmentSms_06ED998C{}
}

type ConstructorAuthCodeTypeMissedCall_D61AD6EE struct {
}

func (*ConstructorAuthCodeTypeMissedCall_D61AD6EE) TLID() uint32         { return 0xd61ad6ee }
func (*ConstructorAuthCodeTypeMissedCall_D61AD6EE) TLName() string       { return "auth.codeTypeMissedCall" }
func (*ConstructorAuthCodeTypeMissedCall_D61AD6EE) isBoxedAuthCodeType() {}
func NewConstructorAuthCodeTypeMissedCall_D61AD6EE() *ConstructorAuthCodeTypeMissedCall_D61AD6EE {
	return &ConstructorAuthCodeTypeMissedCall_D61AD6EE{}
}

type ConstructorAuthCodeTypeSms_72A3158C struct {
}

func (*ConstructorAuthCodeTypeSms_72A3158C) TLID() uint32         { return 0x72a3158c }
func (*ConstructorAuthCodeTypeSms_72A3158C) TLName() string       { return "auth.codeTypeSms" }
func (*ConstructorAuthCodeTypeSms_72A3158C) isBoxedAuthCodeType() {}
func NewConstructorAuthCodeTypeSms_72A3158C() *ConstructorAuthCodeTypeSms_72A3158C {
	return &ConstructorAuthCodeTypeSms_72A3158C{}
}

type MethodAuthDropTempAuthKeys_8E48A188 struct {
	FExceptAuthKeys1 []int64
}

func (*MethodAuthDropTempAuthKeys_8E48A188) TLID() uint32   { return 0x8e48a188 }
func (*MethodAuthDropTempAuthKeys_8E48A188) TLName() string { return "auth.dropTempAuthKeys" }
func NewMethodAuthDropTempAuthKeys_8E48A188() *MethodAuthDropTempAuthKeys_8E48A188 {
	return &MethodAuthDropTempAuthKeys_8E48A188{}
}

type MethodAuthExportAuthorization_E5BFFFCD struct {
	FDcId1 int32
}

func (*MethodAuthExportAuthorization_E5BFFFCD) TLID() uint32   { return 0xe5bfffcd }
func (*MethodAuthExportAuthorization_E5BFFFCD) TLName() string { return "auth.exportAuthorization" }
func NewMethodAuthExportAuthorization_E5BFFFCD() *MethodAuthExportAuthorization_E5BFFFCD {
	return &MethodAuthExportAuthorization_E5BFFFCD{}
}

type MethodAuthExportLoginToken_B7E085FE struct {
	FApiId1     int32
	FApiHash2   core.String
	FExceptIds3 []int64
}

func (*MethodAuthExportLoginToken_B7E085FE) TLID() uint32   { return 0xb7e085fe }
func (*MethodAuthExportLoginToken_B7E085FE) TLName() string { return "auth.exportLoginToken" }
func NewMethodAuthExportLoginToken_B7E085FE() *MethodAuthExportLoginToken_B7E085FE {
	return &MethodAuthExportLoginToken_B7E085FE{}
}

type ConstructorAuthExportedAuthorization_B434E2B8 struct {
	FId1    int64
	FBytes2 core.Bytes
}

func (*ConstructorAuthExportedAuthorization_B434E2B8) TLID() uint32 { return 0xb434e2b8 }
func (*ConstructorAuthExportedAuthorization_B434E2B8) TLName() string {
	return "auth.exportedAuthorization"
}
func (*ConstructorAuthExportedAuthorization_B434E2B8) isBoxedAuthExportedAuthorization() {}
func NewConstructorAuthExportedAuthorization_B434E2B8() *ConstructorAuthExportedAuthorization_B434E2B8 {
	return &ConstructorAuthExportedAuthorization_B434E2B8{}
}

type MethodAuthFinishFirebasePnvLogin_2C85094C struct {
	FGoogleToken1 core.String
}

func (*MethodAuthFinishFirebasePnvLogin_2C85094C) TLID() uint32 { return 0x2c85094c }
func (*MethodAuthFinishFirebasePnvLogin_2C85094C) TLName() string {
	return "auth.finishFirebasePnvLogin"
}
func NewMethodAuthFinishFirebasePnvLogin_2C85094C() *MethodAuthFinishFirebasePnvLogin_2C85094C {
	return &MethodAuthFinishFirebasePnvLogin_2C85094C{}
}

type MethodAuthFinishPasskeyLogin_9857AD07 struct {
	FFlags1         uint32
	FCredential2    core.Value
	FFromDcId3      *int32
	FFromAuthKeyId4 *int64
}

func (*MethodAuthFinishPasskeyLogin_9857AD07) TLID() uint32   { return 0x9857ad07 }
func (*MethodAuthFinishPasskeyLogin_9857AD07) TLName() string { return "auth.finishPasskeyLogin" }
func NewMethodAuthFinishPasskeyLogin_9857AD07() *MethodAuthFinishPasskeyLogin_9857AD07 {
	return &MethodAuthFinishPasskeyLogin_9857AD07{}
}

type ConstructorAuthFirebasePnvIntent_DF5AC00C struct {
	FNonce1                    core.String
	FDigitalCredentialPayload2 core.String
}

func (*ConstructorAuthFirebasePnvIntent_DF5AC00C) TLID() uint32                  { return 0xdf5ac00c }
func (*ConstructorAuthFirebasePnvIntent_DF5AC00C) TLName() string                { return "auth.firebasePnvIntent" }
func (*ConstructorAuthFirebasePnvIntent_DF5AC00C) isBoxedAuthFirebasePnvIntent() {}
func NewConstructorAuthFirebasePnvIntent_DF5AC00C() *ConstructorAuthFirebasePnvIntent_DF5AC00C {
	return &ConstructorAuthFirebasePnvIntent_DF5AC00C{}
}

type MethodAuthFirebasePnvSignUp_783F6B56 struct {
	FFlags1                 uint32
	FNoJoinedNotifications2 bool
	FFirstName3             core.String
	FLastName4              core.String
}

func (*MethodAuthFirebasePnvSignUp_783F6B56) TLID() uint32   { return 0x783f6b56 }
func (*MethodAuthFirebasePnvSignUp_783F6B56) TLName() string { return "auth.firebasePnvSignUp" }
func NewMethodAuthFirebasePnvSignUp_783F6B56() *MethodAuthFirebasePnvSignUp_783F6B56 {
	return &MethodAuthFirebasePnvSignUp_783F6B56{}
}

type MethodAuthImportAuthorization_A57A7DAD struct {
	FId1    int64
	FBytes2 core.Bytes
}

func (*MethodAuthImportAuthorization_A57A7DAD) TLID() uint32   { return 0xa57a7dad }
func (*MethodAuthImportAuthorization_A57A7DAD) TLName() string { return "auth.importAuthorization" }
func NewMethodAuthImportAuthorization_A57A7DAD() *MethodAuthImportAuthorization_A57A7DAD {
	return &MethodAuthImportAuthorization_A57A7DAD{}
}

type MethodAuthImportBotAuthorization_67A3FF2C struct {
	FFlags1        int32
	FApiId2        int32
	FApiHash3      core.String
	FBotAuthToken4 core.String
}

func (*MethodAuthImportBotAuthorization_67A3FF2C) TLID() uint32 { return 0x67a3ff2c }
func (*MethodAuthImportBotAuthorization_67A3FF2C) TLName() string {
	return "auth.importBotAuthorization"
}
func NewMethodAuthImportBotAuthorization_67A3FF2C() *MethodAuthImportBotAuthorization_67A3FF2C {
	return &MethodAuthImportBotAuthorization_67A3FF2C{}
}

type MethodAuthImportLoginToken_95AC5CE4 struct {
	FToken1 core.Bytes
}

func (*MethodAuthImportLoginToken_95AC5CE4) TLID() uint32   { return 0x95ac5ce4 }
func (*MethodAuthImportLoginToken_95AC5CE4) TLName() string { return "auth.importLoginToken" }
func NewMethodAuthImportLoginToken_95AC5CE4() *MethodAuthImportLoginToken_95AC5CE4 {
	return &MethodAuthImportLoginToken_95AC5CE4{}
}

type MethodAuthImportWebTokenAuthorization_2DB873A9 struct {
	FApiId1        int32
	FApiHash2      core.String
	FWebAuthToken3 core.String
}

func (*MethodAuthImportWebTokenAuthorization_2DB873A9) TLID() uint32 { return 0x2db873a9 }
func (*MethodAuthImportWebTokenAuthorization_2DB873A9) TLName() string {
	return "auth.importWebTokenAuthorization"
}
func NewMethodAuthImportWebTokenAuthorization_2DB873A9() *MethodAuthImportWebTokenAuthorization_2DB873A9 {
	return &MethodAuthImportWebTokenAuthorization_2DB873A9{}
}

type MethodAuthInitFirebasePnvLogin_644F15C0 struct {
	FFlags1     uint32
	FExceptIds2 *[]int64
	FApiId3     int32
	FApiHash4   core.String
}

func (*MethodAuthInitFirebasePnvLogin_644F15C0) TLID() uint32   { return 0x644f15c0 }
func (*MethodAuthInitFirebasePnvLogin_644F15C0) TLName() string { return "auth.initFirebasePnvLogin" }
func NewMethodAuthInitFirebasePnvLogin_644F15C0() *MethodAuthInitFirebasePnvLogin_644F15C0 {
	return &MethodAuthInitFirebasePnvLogin_644F15C0{}
}

type MethodAuthInitPasskeyLogin_518AD0B7 struct {
	FApiId1   int32
	FApiHash2 core.String
}

func (*MethodAuthInitPasskeyLogin_518AD0B7) TLID() uint32   { return 0x518ad0b7 }
func (*MethodAuthInitPasskeyLogin_518AD0B7) TLName() string { return "auth.initPasskeyLogin" }
func NewMethodAuthInitPasskeyLogin_518AD0B7() *MethodAuthInitPasskeyLogin_518AD0B7 {
	return &MethodAuthInitPasskeyLogin_518AD0B7{}
}

type MethodAuthLogOut_3E72BA19 struct {
}

func (*MethodAuthLogOut_3E72BA19) TLID() uint32                { return 0x3e72ba19 }
func (*MethodAuthLogOut_3E72BA19) TLName() string              { return "auth.logOut" }
func NewMethodAuthLogOut_3E72BA19() *MethodAuthLogOut_3E72BA19 { return &MethodAuthLogOut_3E72BA19{} }

type ConstructorAuthLoggedOut_C3A2835F struct {
	FFlags1           uint32
	FFutureAuthToken2 *core.Bytes
}

func (*ConstructorAuthLoggedOut_C3A2835F) TLID() uint32          { return 0xc3a2835f }
func (*ConstructorAuthLoggedOut_C3A2835F) TLName() string        { return "auth.loggedOut" }
func (*ConstructorAuthLoggedOut_C3A2835F) isBoxedAuthLoggedOut() {}
func NewConstructorAuthLoggedOut_C3A2835F() *ConstructorAuthLoggedOut_C3A2835F {
	return &ConstructorAuthLoggedOut_C3A2835F{}
}

type ConstructorAuthLoginToken_629F1980 struct {
	FExpires1 int32
	FToken2   core.Bytes
}

func (*ConstructorAuthLoginToken_629F1980) TLID() uint32           { return 0x629f1980 }
func (*ConstructorAuthLoginToken_629F1980) TLName() string         { return "auth.loginToken" }
func (*ConstructorAuthLoginToken_629F1980) isBoxedAuthLoginToken() {}
func NewConstructorAuthLoginToken_629F1980() *ConstructorAuthLoginToken_629F1980 {
	return &ConstructorAuthLoginToken_629F1980{}
}

type ConstructorAuthLoginTokenMigrateTo_068E9916 struct {
	FDcId1  int32
	FToken2 core.Bytes
}

func (*ConstructorAuthLoginTokenMigrateTo_068E9916) TLID() uint32 { return 0x068e9916 }
func (*ConstructorAuthLoginTokenMigrateTo_068E9916) TLName() string {
	return "auth.loginTokenMigrateTo"
}
func (*ConstructorAuthLoginTokenMigrateTo_068E9916) isBoxedAuthLoginToken() {}
func NewConstructorAuthLoginTokenMigrateTo_068E9916() *ConstructorAuthLoginTokenMigrateTo_068E9916 {
	return &ConstructorAuthLoginTokenMigrateTo_068E9916{}
}

type ConstructorAuthLoginTokenSuccess_390D5C5E struct {
	FAuthorization1 core.Value
}

func (*ConstructorAuthLoginTokenSuccess_390D5C5E) TLID() uint32           { return 0x390d5c5e }
func (*ConstructorAuthLoginTokenSuccess_390D5C5E) TLName() string         { return "auth.loginTokenSuccess" }
func (*ConstructorAuthLoginTokenSuccess_390D5C5E) isBoxedAuthLoginToken() {}
func NewConstructorAuthLoginTokenSuccess_390D5C5E() *ConstructorAuthLoginTokenSuccess_390D5C5E {
	return &ConstructorAuthLoginTokenSuccess_390D5C5E{}
}

type ConstructorAuthPasskeyLoginOptions_E2037789 struct {
	FOptions1 core.Value
}

func (*ConstructorAuthPasskeyLoginOptions_E2037789) TLID() uint32 { return 0xe2037789 }
func (*ConstructorAuthPasskeyLoginOptions_E2037789) TLName() string {
	return "auth.passkeyLoginOptions"
}
func (*ConstructorAuthPasskeyLoginOptions_E2037789) isBoxedAuthPasskeyLoginOptions() {}
func NewConstructorAuthPasskeyLoginOptions_E2037789() *ConstructorAuthPasskeyLoginOptions_E2037789 {
	return &ConstructorAuthPasskeyLoginOptions_E2037789{}
}

type ConstructorAuthPasswordRecovery_137948A5 struct {
	FEmailPattern1 core.String
}

func (*ConstructorAuthPasswordRecovery_137948A5) TLID() uint32                 { return 0x137948a5 }
func (*ConstructorAuthPasswordRecovery_137948A5) TLName() string               { return "auth.passwordRecovery" }
func (*ConstructorAuthPasswordRecovery_137948A5) isBoxedAuthPasswordRecovery() {}
func NewConstructorAuthPasswordRecovery_137948A5() *ConstructorAuthPasswordRecovery_137948A5 {
	return &ConstructorAuthPasswordRecovery_137948A5{}
}

type MethodAuthRecoverPassword_37096C70 struct {
	FFlags1       uint32
	FCode2        core.String
	FNewSettings3 core.Value
}

func (*MethodAuthRecoverPassword_37096C70) TLID() uint32   { return 0x37096c70 }
func (*MethodAuthRecoverPassword_37096C70) TLName() string { return "auth.recoverPassword" }
func NewMethodAuthRecoverPassword_37096C70() *MethodAuthRecoverPassword_37096C70 {
	return &MethodAuthRecoverPassword_37096C70{}
}

type MethodAuthReportMissingCode_CB9DEFF6 struct {
	FPhoneNumber1   core.String
	FPhoneCodeHash2 core.String
	FMnc3           core.String
}

func (*MethodAuthReportMissingCode_CB9DEFF6) TLID() uint32   { return 0xcb9deff6 }
func (*MethodAuthReportMissingCode_CB9DEFF6) TLName() string { return "auth.reportMissingCode" }
func NewMethodAuthReportMissingCode_CB9DEFF6() *MethodAuthReportMissingCode_CB9DEFF6 {
	return &MethodAuthReportMissingCode_CB9DEFF6{}
}

type MethodAuthRequestFirebaseSms_8E39261E struct {
	FFlags1              uint32
	FPhoneNumber2        core.String
	FPhoneCodeHash3      core.String
	FSafetyNetToken4     *core.String
	FPlayIntegrityToken5 *core.String
	FIosPushSecret6      *core.String
}

func (*MethodAuthRequestFirebaseSms_8E39261E) TLID() uint32   { return 0x8e39261e }
func (*MethodAuthRequestFirebaseSms_8E39261E) TLName() string { return "auth.requestFirebaseSms" }
func NewMethodAuthRequestFirebaseSms_8E39261E() *MethodAuthRequestFirebaseSms_8E39261E {
	return &MethodAuthRequestFirebaseSms_8E39261E{}
}

type MethodAuthRequestPasswordRecovery_D897BC66 struct {
}

func (*MethodAuthRequestPasswordRecovery_D897BC66) TLID() uint32 { return 0xd897bc66 }
func (*MethodAuthRequestPasswordRecovery_D897BC66) TLName() string {
	return "auth.requestPasswordRecovery"
}
func NewMethodAuthRequestPasswordRecovery_D897BC66() *MethodAuthRequestPasswordRecovery_D897BC66 {
	return &MethodAuthRequestPasswordRecovery_D897BC66{}
}

type MethodAuthResendCode_CAE47523 struct {
	FFlags1         uint32
	FPhoneNumber2   core.String
	FPhoneCodeHash3 core.String
	FReason4        *core.String
}

func (*MethodAuthResendCode_CAE47523) TLID() uint32   { return 0xcae47523 }
func (*MethodAuthResendCode_CAE47523) TLName() string { return "auth.resendCode" }
func NewMethodAuthResendCode_CAE47523() *MethodAuthResendCode_CAE47523 {
	return &MethodAuthResendCode_CAE47523{}
}

type MethodAuthResetAuthorizations_9FAB0D1A struct {
}

func (*MethodAuthResetAuthorizations_9FAB0D1A) TLID() uint32   { return 0x9fab0d1a }
func (*MethodAuthResetAuthorizations_9FAB0D1A) TLName() string { return "auth.resetAuthorizations" }
func NewMethodAuthResetAuthorizations_9FAB0D1A() *MethodAuthResetAuthorizations_9FAB0D1A {
	return &MethodAuthResetAuthorizations_9FAB0D1A{}
}

type MethodAuthResetLoginEmail_7E960193 struct {
	FPhoneNumber1   core.String
	FPhoneCodeHash2 core.String
}

func (*MethodAuthResetLoginEmail_7E960193) TLID() uint32   { return 0x7e960193 }
func (*MethodAuthResetLoginEmail_7E960193) TLName() string { return "auth.resetLoginEmail" }
func NewMethodAuthResetLoginEmail_7E960193() *MethodAuthResetLoginEmail_7E960193 {
	return &MethodAuthResetLoginEmail_7E960193{}
}

type MethodAuthSendCode_A677244F struct {
	FPhoneNumber1 core.String
	FApiId2       int32
	FApiHash3     core.String
	FSettings4    core.Value
}

func (*MethodAuthSendCode_A677244F) TLID() uint32   { return 0xa677244f }
func (*MethodAuthSendCode_A677244F) TLName() string { return "auth.sendCode" }
func NewMethodAuthSendCode_A677244F() *MethodAuthSendCode_A677244F {
	return &MethodAuthSendCode_A677244F{}
}

type ConstructorAuthSentCode_5E002502 struct {
	FFlags1         uint32
	FType2          core.Value
	FPhoneCodeHash3 core.String
	FNextType4      core.Value
	FTimeout5       *int32
}

func (*ConstructorAuthSentCode_5E002502) TLID() uint32         { return 0x5e002502 }
func (*ConstructorAuthSentCode_5E002502) TLName() string       { return "auth.sentCode" }
func (*ConstructorAuthSentCode_5E002502) isBoxedAuthSentCode() {}
func NewConstructorAuthSentCode_5E002502() *ConstructorAuthSentCode_5E002502 {
	return &ConstructorAuthSentCode_5E002502{}
}

type ConstructorAuthSentCodePaymentRequired_F8827EBF struct {
	FStoreProduct1        core.String
	FPhoneCodeHash2       core.String
	FSupportEmailAddress3 core.String
	FSupportEmailSubject4 core.String
	FPremiumDays5         int32
	FCurrency6            core.String
	FAmount7              int64
}

func (*ConstructorAuthSentCodePaymentRequired_F8827EBF) TLID() uint32 { return 0xf8827ebf }
func (*ConstructorAuthSentCodePaymentRequired_F8827EBF) TLName() string {
	return "auth.sentCodePaymentRequired"
}
func (*ConstructorAuthSentCodePaymentRequired_F8827EBF) isBoxedAuthSentCode() {}
func NewConstructorAuthSentCodePaymentRequired_F8827EBF() *ConstructorAuthSentCodePaymentRequired_F8827EBF {
	return &ConstructorAuthSentCodePaymentRequired_F8827EBF{}
}

type ConstructorAuthSentCodeSuccess_2390FE44 struct {
	FAuthorization1 core.Value
}

func (*ConstructorAuthSentCodeSuccess_2390FE44) TLID() uint32         { return 0x2390fe44 }
func (*ConstructorAuthSentCodeSuccess_2390FE44) TLName() string       { return "auth.sentCodeSuccess" }
func (*ConstructorAuthSentCodeSuccess_2390FE44) isBoxedAuthSentCode() {}
func NewConstructorAuthSentCodeSuccess_2390FE44() *ConstructorAuthSentCodeSuccess_2390FE44 {
	return &ConstructorAuthSentCodeSuccess_2390FE44{}
}

type ConstructorAuthSentCodeTypeApp_3DBB5986 struct {
	FLength1 int32
}

func (*ConstructorAuthSentCodeTypeApp_3DBB5986) TLID() uint32             { return 0x3dbb5986 }
func (*ConstructorAuthSentCodeTypeApp_3DBB5986) TLName() string           { return "auth.sentCodeTypeApp" }
func (*ConstructorAuthSentCodeTypeApp_3DBB5986) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeApp_3DBB5986() *ConstructorAuthSentCodeTypeApp_3DBB5986 {
	return &ConstructorAuthSentCodeTypeApp_3DBB5986{}
}

type ConstructorAuthSentCodeTypeCall_5353E5A7 struct {
	FLength1 int32
}

func (*ConstructorAuthSentCodeTypeCall_5353E5A7) TLID() uint32             { return 0x5353e5a7 }
func (*ConstructorAuthSentCodeTypeCall_5353E5A7) TLName() string           { return "auth.sentCodeTypeCall" }
func (*ConstructorAuthSentCodeTypeCall_5353E5A7) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeCall_5353E5A7() *ConstructorAuthSentCodeTypeCall_5353E5A7 {
	return &ConstructorAuthSentCodeTypeCall_5353E5A7{}
}

type ConstructorAuthSentCodeTypeEmailCode_F450F59B struct {
	FFlags1                uint32
	FAppleSigninAllowed2   bool
	FGoogleSigninAllowed3  bool
	FEmailPattern4         core.String
	FLength5               int32
	FResetAvailablePeriod6 *int32
	FResetPendingDate7     *int32
}

func (*ConstructorAuthSentCodeTypeEmailCode_F450F59B) TLID() uint32 { return 0xf450f59b }
func (*ConstructorAuthSentCodeTypeEmailCode_F450F59B) TLName() string {
	return "auth.sentCodeTypeEmailCode"
}
func (*ConstructorAuthSentCodeTypeEmailCode_F450F59B) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeEmailCode_F450F59B() *ConstructorAuthSentCodeTypeEmailCode_F450F59B {
	return &ConstructorAuthSentCodeTypeEmailCode_F450F59B{}
}

type ConstructorAuthSentCodeTypeFirebaseSms_009FD736 struct {
	FFlags1                  uint32
	FNonce2                  *core.Bytes
	FPlayIntegrityProjectId3 *int64
	FPlayIntegrityNonce4     *core.Bytes
	FReceipt5                *core.String
	FPushTimeout6            *int32
	FLength7                 int32
}

func (*ConstructorAuthSentCodeTypeFirebaseSms_009FD736) TLID() uint32 { return 0x009fd736 }
func (*ConstructorAuthSentCodeTypeFirebaseSms_009FD736) TLName() string {
	return "auth.sentCodeTypeFirebaseSms"
}
func (*ConstructorAuthSentCodeTypeFirebaseSms_009FD736) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeFirebaseSms_009FD736() *ConstructorAuthSentCodeTypeFirebaseSms_009FD736 {
	return &ConstructorAuthSentCodeTypeFirebaseSms_009FD736{}
}

type ConstructorAuthSentCodeTypeFlashCall_AB03C6D9 struct {
	FPattern1 core.String
}

func (*ConstructorAuthSentCodeTypeFlashCall_AB03C6D9) TLID() uint32 { return 0xab03c6d9 }
func (*ConstructorAuthSentCodeTypeFlashCall_AB03C6D9) TLName() string {
	return "auth.sentCodeTypeFlashCall"
}
func (*ConstructorAuthSentCodeTypeFlashCall_AB03C6D9) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeFlashCall_AB03C6D9() *ConstructorAuthSentCodeTypeFlashCall_AB03C6D9 {
	return &ConstructorAuthSentCodeTypeFlashCall_AB03C6D9{}
}

type ConstructorAuthSentCodeTypeFragmentSms_D9565C39 struct {
	FUrl1    core.String
	FLength2 int32
}

func (*ConstructorAuthSentCodeTypeFragmentSms_D9565C39) TLID() uint32 { return 0xd9565c39 }
func (*ConstructorAuthSentCodeTypeFragmentSms_D9565C39) TLName() string {
	return "auth.sentCodeTypeFragmentSms"
}
func (*ConstructorAuthSentCodeTypeFragmentSms_D9565C39) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeFragmentSms_D9565C39() *ConstructorAuthSentCodeTypeFragmentSms_D9565C39 {
	return &ConstructorAuthSentCodeTypeFragmentSms_D9565C39{}
}

type ConstructorAuthSentCodeTypeMissedCall_82006484 struct {
	FPrefix1 core.String
	FLength2 int32
}

func (*ConstructorAuthSentCodeTypeMissedCall_82006484) TLID() uint32 { return 0x82006484 }
func (*ConstructorAuthSentCodeTypeMissedCall_82006484) TLName() string {
	return "auth.sentCodeTypeMissedCall"
}
func (*ConstructorAuthSentCodeTypeMissedCall_82006484) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeMissedCall_82006484() *ConstructorAuthSentCodeTypeMissedCall_82006484 {
	return &ConstructorAuthSentCodeTypeMissedCall_82006484{}
}

type ConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA struct {
	FFlags1               uint32
	FAppleSigninAllowed2  bool
	FGoogleSigninAllowed3 bool
}

func (*ConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA) TLID() uint32 { return 0xa5491dea }
func (*ConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA) TLName() string {
	return "auth.sentCodeTypeSetUpEmailRequired"
}
func (*ConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA() *ConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA {
	return &ConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA{}
}

type ConstructorAuthSentCodeTypeSms_C000BBA2 struct {
	FLength1 int32
}

func (*ConstructorAuthSentCodeTypeSms_C000BBA2) TLID() uint32             { return 0xc000bba2 }
func (*ConstructorAuthSentCodeTypeSms_C000BBA2) TLName() string           { return "auth.sentCodeTypeSms" }
func (*ConstructorAuthSentCodeTypeSms_C000BBA2) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeSms_C000BBA2() *ConstructorAuthSentCodeTypeSms_C000BBA2 {
	return &ConstructorAuthSentCodeTypeSms_C000BBA2{}
}

type ConstructorAuthSentCodeTypeSmsPhrase_B37794AF struct {
	FFlags1     uint32
	FBeginning2 *core.String
}

func (*ConstructorAuthSentCodeTypeSmsPhrase_B37794AF) TLID() uint32 { return 0xb37794af }
func (*ConstructorAuthSentCodeTypeSmsPhrase_B37794AF) TLName() string {
	return "auth.sentCodeTypeSmsPhrase"
}
func (*ConstructorAuthSentCodeTypeSmsPhrase_B37794AF) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeSmsPhrase_B37794AF() *ConstructorAuthSentCodeTypeSmsPhrase_B37794AF {
	return &ConstructorAuthSentCodeTypeSmsPhrase_B37794AF{}
}

type ConstructorAuthSentCodeTypeSmsWord_A416AC81 struct {
	FFlags1     uint32
	FBeginning2 *core.String
}

func (*ConstructorAuthSentCodeTypeSmsWord_A416AC81) TLID() uint32 { return 0xa416ac81 }
func (*ConstructorAuthSentCodeTypeSmsWord_A416AC81) TLName() string {
	return "auth.sentCodeTypeSmsWord"
}
func (*ConstructorAuthSentCodeTypeSmsWord_A416AC81) isBoxedAuthSentCodeType() {}
func NewConstructorAuthSentCodeTypeSmsWord_A416AC81() *ConstructorAuthSentCodeTypeSmsWord_A416AC81 {
	return &ConstructorAuthSentCodeTypeSmsWord_A416AC81{}
}

type MethodAuthSignIn_8D52A951 struct {
	FFlags1             uint32
	FPhoneNumber2       core.String
	FPhoneCodeHash3     core.String
	FPhoneCode4         *core.String
	FEmailVerification5 core.Value
}

func (*MethodAuthSignIn_8D52A951) TLID() uint32                { return 0x8d52a951 }
func (*MethodAuthSignIn_8D52A951) TLName() string              { return "auth.signIn" }
func NewMethodAuthSignIn_8D52A951() *MethodAuthSignIn_8D52A951 { return &MethodAuthSignIn_8D52A951{} }

type MethodAuthSignUp_AAC7B717 struct {
	FFlags1                 uint32
	FNoJoinedNotifications2 bool
	FPhoneNumber3           core.String
	FPhoneCodeHash4         core.String
	FFirstName5             core.String
	FLastName6              core.String
}

func (*MethodAuthSignUp_AAC7B717) TLID() uint32                { return 0xaac7b717 }
func (*MethodAuthSignUp_AAC7B717) TLName() string              { return "auth.signUp" }
func NewMethodAuthSignUp_AAC7B717() *MethodAuthSignUp_AAC7B717 { return &MethodAuthSignUp_AAC7B717{} }

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "auth.acceptLoginToken", Constructor: 0xe894ad4d, Result: "Authorization", Function: true, Fields: []core.Field{{Name: "token", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthAcceptLoginToken_E894AD4D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.authorization", Constructor: 0x2ea2c0d4, Result: "auth.Authorization", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "setup_password_required", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "otherwise_relogin_days", Type: "flags.1?int", Flag: 1, Index: 2}, {Name: "tmp_sessions", Type: "flags.0?int", Flag: 0, Index: 3}, {Name: "future_auth_token", Type: "flags.2?bytes", Flag: 2, Index: 4}, {Name: "user", Type: "User", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorAuthAuthorization_2EA2C0D4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.authorizationSignUpRequired", Constructor: 0x44747e9a, Result: "auth.Authorization", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "terms_of_service", Type: "flags.0?help.TermsOfService", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorAuthAuthorizationSignUpRequired_44747E9A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.bindTempAuthKey", Constructor: 0xcdd42a05, Result: "Bool", Function: true, Fields: []core.Field{{Name: "perm_auth_key_id", Type: "long", Flag: -1, Index: 0}, {Name: "nonce", Type: "long", Flag: -1, Index: 1}, {Name: "expires_at", Type: "int", Flag: -1, Index: 2}, {Name: "encrypted_message", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAuthBindTempAuthKey_CDD42A05{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.cancelCode", Constructor: 0x1f040578, Result: "Bool", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAuthCancelCode_1F040578{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.cancelWebTokenAuthorization", Constructor: 0x490dada1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "web_auth_token", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthCancelWebTokenAuthorization_490DADA1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.checkPaidAuth", Constructor: 0x56e59f9c, Result: "auth.SentCode", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 1}, {Name: "form_id", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAuthCheckPaidAuth_56E59F9C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.checkPassword", Constructor: 0xd18b4d16, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "password", Type: "InputCheckPasswordSRP", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthCheckPassword_D18B4D16{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.checkRecoveryPassword", Constructor: 0x0d36bf79, Result: "Bool", Function: true, Fields: []core.Field{{Name: "code", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthCheckRecoveryPassword_0D36BF79{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.codeTypeCall", Constructor: 0x741cd3e3, Result: "auth.CodeType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAuthCodeTypeCall_741CD3E3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.codeTypeFlashCall", Constructor: 0x226ccefb, Result: "auth.CodeType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAuthCodeTypeFlashCall_226CCEFB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.codeTypeFragmentSms", Constructor: 0x06ed998c, Result: "auth.CodeType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAuthCodeTypeFragmentSms_06ED998C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.codeTypeMissedCall", Constructor: 0xd61ad6ee, Result: "auth.CodeType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAuthCodeTypeMissedCall_D61AD6EE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.codeTypeSms", Constructor: 0x72a3158c, Result: "auth.CodeType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAuthCodeTypeSms_72A3158C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.dropTempAuthKeys", Constructor: 0x8e48a188, Result: "Bool", Function: true, Fields: []core.Field{{Name: "except_auth_keys", Type: "Vector<long>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthDropTempAuthKeys_8E48A188{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.exportAuthorization", Constructor: 0xe5bfffcd, Result: "auth.ExportedAuthorization", Function: true, Fields: []core.Field{{Name: "dc_id", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthExportAuthorization_E5BFFFCD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.exportLoginToken", Constructor: 0xb7e085fe, Result: "auth.LoginToken", Function: true, Fields: []core.Field{{Name: "api_id", Type: "int", Flag: -1, Index: 0}, {Name: "api_hash", Type: "string", Flag: -1, Index: 1}, {Name: "except_ids", Type: "Vector<long>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAuthExportLoginToken_B7E085FE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.exportedAuthorization", Constructor: 0xb434e2b8, Result: "auth.ExportedAuthorization", Function: false, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAuthExportedAuthorization_B434E2B8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.finishFirebasePnvLogin", Constructor: 0x2c85094c, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "google_token", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthFinishFirebasePnvLogin_2C85094C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.finishPasskeyLogin", Constructor: 0x9857ad07, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "credential", Type: "InputPasskeyCredential", Flag: -1, Index: 1}, {Name: "from_dc_id", Type: "flags.0?int", Flag: 0, Index: 2}, {Name: "from_auth_key_id", Type: "flags.0?long", Flag: 0, Index: 3}}}, func() core.Value { return &MethodAuthFinishPasskeyLogin_9857AD07{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.firebasePnvIntent", Constructor: 0xdf5ac00c, Result: "auth.FirebasePnvIntent", Function: false, Fields: []core.Field{{Name: "nonce", Type: "string", Flag: -1, Index: 0}, {Name: "digital_credential_payload", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAuthFirebasePnvIntent_DF5AC00C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.firebasePnvSignUp", Constructor: 0x783f6b56, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_joined_notifications", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "first_name", Type: "string", Flag: -1, Index: 2}, {Name: "last_name", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAuthFirebasePnvSignUp_783F6B56{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.importAuthorization", Constructor: 0xa57a7dad, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "id", Type: "long", Flag: -1, Index: 0}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAuthImportAuthorization_A57A7DAD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.importBotAuthorization", Constructor: 0x67a3ff2c, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "flags", Type: "int", Flag: -1, Index: 0}, {Name: "api_id", Type: "int", Flag: -1, Index: 1}, {Name: "api_hash", Type: "string", Flag: -1, Index: 2}, {Name: "bot_auth_token", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAuthImportBotAuthorization_67A3FF2C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.importLoginToken", Constructor: 0x95ac5ce4, Result: "auth.LoginToken", Function: true, Fields: []core.Field{{Name: "token", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAuthImportLoginToken_95AC5CE4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.importWebTokenAuthorization", Constructor: 0x2db873a9, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "api_id", Type: "int", Flag: -1, Index: 0}, {Name: "api_hash", Type: "string", Flag: -1, Index: 1}, {Name: "web_auth_token", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAuthImportWebTokenAuthorization_2DB873A9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.initFirebasePnvLogin", Constructor: 0x644f15c0, Result: "auth.FirebasePnvIntent", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "except_ids", Type: "flags.0?Vector<long>", Flag: 0, Index: 1}, {Name: "api_id", Type: "int", Flag: -1, Index: 2}, {Name: "api_hash", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAuthInitFirebasePnvLogin_644F15C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.initPasskeyLogin", Constructor: 0x518ad0b7, Result: "auth.PasskeyLoginOptions", Function: true, Fields: []core.Field{{Name: "api_id", Type: "int", Flag: -1, Index: 0}, {Name: "api_hash", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAuthInitPasskeyLogin_518AD0B7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.logOut", Constructor: 0x3e72ba19, Result: "auth.LoggedOut", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAuthLogOut_3E72BA19{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.loggedOut", Constructor: 0xc3a2835f, Result: "auth.LoggedOut", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "future_auth_token", Type: "flags.0?bytes", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorAuthLoggedOut_C3A2835F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.loginToken", Constructor: 0x629f1980, Result: "auth.LoginToken", Function: false, Fields: []core.Field{{Name: "expires", Type: "int", Flag: -1, Index: 0}, {Name: "token", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAuthLoginToken_629F1980{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.loginTokenMigrateTo", Constructor: 0x068e9916, Result: "auth.LoginToken", Function: false, Fields: []core.Field{{Name: "dc_id", Type: "int", Flag: -1, Index: 0}, {Name: "token", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAuthLoginTokenMigrateTo_068E9916{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.loginTokenSuccess", Constructor: 0x390d5c5e, Result: "auth.LoginToken", Function: false, Fields: []core.Field{{Name: "authorization", Type: "auth.Authorization", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthLoginTokenSuccess_390D5C5E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.passkeyLoginOptions", Constructor: 0xe2037789, Result: "auth.PasskeyLoginOptions", Function: false, Fields: []core.Field{{Name: "options", Type: "DataJSON", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthPasskeyLoginOptions_E2037789{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.passwordRecovery", Constructor: 0x137948a5, Result: "auth.PasswordRecovery", Function: false, Fields: []core.Field{{Name: "email_pattern", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthPasswordRecovery_137948A5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.recoverPassword", Constructor: 0x37096c70, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "code", Type: "string", Flag: -1, Index: 1}, {Name: "new_settings", Type: "flags.0?account.PasswordInputSettings", Flag: 0, Index: 2}}}, func() core.Value { return &MethodAuthRecoverPassword_37096C70{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.reportMissingCode", Constructor: 0xcb9deff6, Result: "Bool", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 1}, {Name: "mnc", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodAuthReportMissingCode_CB9DEFF6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.requestFirebaseSms", Constructor: 0x8e39261e, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "phone_number", Type: "string", Flag: -1, Index: 1}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 2}, {Name: "safety_net_token", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "play_integrity_token", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "ios_push_secret", Type: "flags.1?string", Flag: 1, Index: 5}}}, func() core.Value { return &MethodAuthRequestFirebaseSms_8E39261E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.requestPasswordRecovery", Constructor: 0xd897bc66, Result: "auth.PasswordRecovery", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAuthRequestPasswordRecovery_D897BC66{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.resendCode", Constructor: 0xcae47523, Result: "auth.SentCode", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "phone_number", Type: "string", Flag: -1, Index: 1}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 2}, {Name: "reason", Type: "flags.0?string", Flag: 0, Index: 3}}}, func() core.Value { return &MethodAuthResendCode_CAE47523{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.resetAuthorizations", Constructor: 0x9fab0d1a, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodAuthResetAuthorizations_9FAB0D1A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.resetLoginEmail", Constructor: 0x7e960193, Result: "auth.SentCode", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAuthResetLoginEmail_7E960193{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sendCode", Constructor: 0xa677244f, Result: "auth.SentCode", Function: true, Fields: []core.Field{{Name: "phone_number", Type: "string", Flag: -1, Index: 0}, {Name: "api_id", Type: "int", Flag: -1, Index: 1}, {Name: "api_hash", Type: "string", Flag: -1, Index: 2}, {Name: "settings", Type: "CodeSettings", Flag: -1, Index: 3}}}, func() core.Value { return &MethodAuthSendCode_A677244F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCode", Constructor: 0x5e002502, Result: "auth.SentCode", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "type", Type: "auth.SentCodeType", Flag: -1, Index: 1}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 2}, {Name: "next_type", Type: "flags.1?auth.CodeType", Flag: 1, Index: 3}, {Name: "timeout", Type: "flags.2?int", Flag: 2, Index: 4}}}, func() core.Value { return &ConstructorAuthSentCode_5E002502{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodePaymentRequired", Constructor: 0xf8827ebf, Result: "auth.SentCode", Function: false, Fields: []core.Field{{Name: "store_product", Type: "string", Flag: -1, Index: 0}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 1}, {Name: "support_email_address", Type: "string", Flag: -1, Index: 2}, {Name: "support_email_subject", Type: "string", Flag: -1, Index: 3}, {Name: "premium_days", Type: "int", Flag: -1, Index: 4}, {Name: "currency", Type: "string", Flag: -1, Index: 5}, {Name: "amount", Type: "long", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorAuthSentCodePaymentRequired_F8827EBF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeSuccess", Constructor: 0x2390fe44, Result: "auth.SentCode", Function: false, Fields: []core.Field{{Name: "authorization", Type: "auth.Authorization", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthSentCodeSuccess_2390FE44{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeApp", Constructor: 0x3dbb5986, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "length", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthSentCodeTypeApp_3DBB5986{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeCall", Constructor: 0x5353e5a7, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "length", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthSentCodeTypeCall_5353E5A7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeEmailCode", Constructor: 0xf450f59b, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "apple_signin_allowed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "google_signin_allowed", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "email_pattern", Type: "string", Flag: -1, Index: 3}, {Name: "length", Type: "int", Flag: -1, Index: 4}, {Name: "reset_available_period", Type: "flags.3?int", Flag: 3, Index: 5}, {Name: "reset_pending_date", Type: "flags.4?int", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorAuthSentCodeTypeEmailCode_F450F59B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeFirebaseSms", Constructor: 0x009fd736, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "nonce", Type: "flags.0?bytes", Flag: 0, Index: 1}, {Name: "play_integrity_project_id", Type: "flags.2?long", Flag: 2, Index: 2}, {Name: "play_integrity_nonce", Type: "flags.2?bytes", Flag: 2, Index: 3}, {Name: "receipt", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "push_timeout", Type: "flags.1?int", Flag: 1, Index: 5}, {Name: "length", Type: "int", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorAuthSentCodeTypeFirebaseSms_009FD736{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeFlashCall", Constructor: 0xab03c6d9, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "pattern", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthSentCodeTypeFlashCall_AB03C6D9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeFragmentSms", Constructor: 0xd9565c39, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAuthSentCodeTypeFragmentSms_D9565C39{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeMissedCall", Constructor: 0x82006484, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "prefix", Type: "string", Flag: -1, Index: 0}, {Name: "length", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorAuthSentCodeTypeMissedCall_82006484{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeSetUpEmailRequired", Constructor: 0xa5491dea, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "apple_signin_allowed", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "google_signin_allowed", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorAuthSentCodeTypeSetUpEmailRequired_A5491DEA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeSms", Constructor: 0xc000bba2, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "length", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorAuthSentCodeTypeSms_C000BBA2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeSmsPhrase", Constructor: 0xb37794af, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "beginning", Type: "flags.0?string", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorAuthSentCodeTypeSmsPhrase_B37794AF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.sentCodeTypeSmsWord", Constructor: 0xa416ac81, Result: "auth.SentCodeType", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "beginning", Type: "flags.0?string", Flag: 0, Index: 1}}}, func() core.Value { return &ConstructorAuthSentCodeTypeSmsWord_A416AC81{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.signIn", Constructor: 0x8d52a951, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "phone_number", Type: "string", Flag: -1, Index: 1}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 2}, {Name: "phone_code", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "email_verification", Type: "flags.1?EmailVerification", Flag: 1, Index: 4}}}, func() core.Value { return &MethodAuthSignIn_8D52A951{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "auth.signUp", Constructor: 0xaac7b717, Result: "auth.Authorization", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "no_joined_notifications", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "phone_number", Type: "string", Flag: -1, Index: 2}, {Name: "phone_code_hash", Type: "string", Flag: -1, Index: 3}, {Name: "first_name", Type: "string", Flag: -1, Index: 4}, {Name: "last_name", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &MethodAuthSignUp_AAC7B717{} }); err != nil {
		return err
	}
	return nil
}
