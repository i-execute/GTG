package wallet

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedWalletCard interface {
	core.Value
	isBoxedWalletCard()
}
type BoxedWalletCardSticker interface {
	core.Value
	isBoxedWalletCardSticker()
}
type BoxedWalletEncryptedSecretPhrasePart interface {
	core.Value
	isBoxedWalletEncryptedSecretPhrasePart()
}
type BoxedWalletExistingBalance interface {
	core.Value
	isBoxedWalletExistingBalance()
}
type BoxedWalletHolderDc interface {
	core.Value
	isBoxedWalletHolderDc()
}
type BoxedWalletNftAttribute interface {
	core.Value
	isBoxedWalletNftAttribute()
}
type BoxedWalletNftItem interface {
	core.Value
	isBoxedWalletNftItem()
}
type BoxedWalletNftItems interface {
	core.Value
	isBoxedWalletNftItems()
}
type BoxedWalletProofChallenge interface {
	core.Value
	isBoxedWalletProofChallenge()
}
type BoxedWalletSecretPhraseParts interface {
	core.Value
	isBoxedWalletSecretPhraseParts()
}
type BoxedWalletTonConnectChallenge interface {
	core.Value
	isBoxedWalletTonConnectChallenge()
}
type BoxedWalletTonConnectPending interface {
	core.Value
	isBoxedWalletTonConnectPending()
}
type BoxedWalletTonConnectSessions interface {
	core.Value
	isBoxedWalletTonConnectSessions()
}
type BoxedWalletTransactions interface {
	core.Value
	isBoxedWalletTransactions()
}
type BoxedWalletUserAddresses interface {
	core.Value
	isBoxedWalletUserAddresses()
}

type ConstructorWalletCard_8ED043B1 struct {
	FFlags1     uint32
	FStickers2  *[]core.Value
	FBgNftItem3 core.Value
	FAddress4   core.String
	FBalance5   int64
}

func (*ConstructorWalletCard_8ED043B1) TLID() uint32       { return 0x8ed043b1 }
func (*ConstructorWalletCard_8ED043B1) TLName() string     { return "wallet.card" }
func (*ConstructorWalletCard_8ED043B1) isBoxedWalletCard() {}
func NewConstructorWalletCard_8ED043B1() *ConstructorWalletCard_8ED043B1 {
	return &ConstructorWalletCard_8ED043B1{}
}

type ConstructorWalletCardSticker_F3010CBA struct {
	FCoordinates1 core.Value
	FNft2         core.Value
}

func (*ConstructorWalletCardSticker_F3010CBA) TLID() uint32              { return 0xf3010cba }
func (*ConstructorWalletCardSticker_F3010CBA) TLName() string            { return "wallet.cardSticker" }
func (*ConstructorWalletCardSticker_F3010CBA) isBoxedWalletCardSticker() {}
func NewConstructorWalletCardSticker_F3010CBA() *ConstructorWalletCardSticker_F3010CBA {
	return &ConstructorWalletCardSticker_F3010CBA{}
}

type MethodWalletDisableBackup_0B0BF0DA struct {
	FFlags1        uint32
	FPassword2     core.Value
	FNewPublicKey3 *core.Bytes
	FProof4        core.Value
}

func (*MethodWalletDisableBackup_0B0BF0DA) TLID() uint32   { return 0x0b0bf0da }
func (*MethodWalletDisableBackup_0B0BF0DA) TLName() string { return "wallet.disableBackup" }
func NewMethodWalletDisableBackup_0B0BF0DA() *MethodWalletDisableBackup_0B0BF0DA {
	return &MethodWalletDisableBackup_0B0BF0DA{}
}

type MethodWalletEnableBackup_4500C525 struct {
	FFlags1        uint32
	FParts2        []core.Bytes
	FNewPublicKey3 *core.Bytes
	FProof4        core.Value
}

func (*MethodWalletEnableBackup_4500C525) TLID() uint32   { return 0x4500c525 }
func (*MethodWalletEnableBackup_4500C525) TLName() string { return "wallet.enableBackup" }
func NewMethodWalletEnableBackup_4500C525() *MethodWalletEnableBackup_4500C525 {
	return &MethodWalletEnableBackup_4500C525{}
}

type ConstructorWalletEncryptedSecretPhrasePart_18E82537 struct {
	FData1 core.Bytes
}

func (*ConstructorWalletEncryptedSecretPhrasePart_18E82537) TLID() uint32 { return 0x18e82537 }
func (*ConstructorWalletEncryptedSecretPhrasePart_18E82537) TLName() string {
	return "wallet.encryptedSecretPhrasePart"
}
func (*ConstructorWalletEncryptedSecretPhrasePart_18E82537) isBoxedWalletEncryptedSecretPhrasePart() {
}
func NewConstructorWalletEncryptedSecretPhrasePart_18E82537() *ConstructorWalletEncryptedSecretPhrasePart_18E82537 {
	return &ConstructorWalletEncryptedSecretPhrasePart_18E82537{}
}

type ConstructorWalletExistingBalance_BDE90A8D struct {
	FFlags1      uint32
	FHasBalance2 bool
	FUrl3        core.String
}

func (*ConstructorWalletExistingBalance_BDE90A8D) TLID() uint32                  { return 0xbde90a8d }
func (*ConstructorWalletExistingBalance_BDE90A8D) TLName() string                { return "wallet.existingBalance" }
func (*ConstructorWalletExistingBalance_BDE90A8D) isBoxedWalletExistingBalance() {}
func NewConstructorWalletExistingBalance_BDE90A8D() *ConstructorWalletExistingBalance_BDE90A8D {
	return &ConstructorWalletExistingBalance_BDE90A8D{}
}

type MethodWalletExportSecretPhrase_9077C9AC struct {
	FFlags1    uint32
	FPassword2 core.Value
}

func (*MethodWalletExportSecretPhrase_9077C9AC) TLID() uint32   { return 0x9077c9ac }
func (*MethodWalletExportSecretPhrase_9077C9AC) TLName() string { return "wallet.exportSecretPhrase" }
func NewMethodWalletExportSecretPhrase_9077C9AC() *MethodWalletExportSecretPhrase_9077C9AC {
	return &MethodWalletExportSecretPhrase_9077C9AC{}
}

type MethodWalletFetchEncryptedSecretPhrasePart_F53925CF struct {
	FToken1     core.String
	FPublicKey2 core.Bytes
}

func (*MethodWalletFetchEncryptedSecretPhrasePart_F53925CF) TLID() uint32 { return 0xf53925cf }
func (*MethodWalletFetchEncryptedSecretPhrasePart_F53925CF) TLName() string {
	return "wallet.fetchEncryptedSecretPhrasePart"
}
func NewMethodWalletFetchEncryptedSecretPhrasePart_F53925CF() *MethodWalletFetchEncryptedSecretPhrasePart_F53925CF {
	return &MethodWalletFetchEncryptedSecretPhrasePart_F53925CF{}
}

type MethodWalletGetBackupHolderDcs_D179D494 struct {
}

func (*MethodWalletGetBackupHolderDcs_D179D494) TLID() uint32   { return 0xd179d494 }
func (*MethodWalletGetBackupHolderDcs_D179D494) TLName() string { return "wallet.getBackupHolderDcs" }
func NewMethodWalletGetBackupHolderDcs_D179D494() *MethodWalletGetBackupHolderDcs_D179D494 {
	return &MethodWalletGetBackupHolderDcs_D179D494{}
}

type MethodWalletGetExistingWaltBalance_691F4360 struct {
}

func (*MethodWalletGetExistingWaltBalance_691F4360) TLID() uint32 { return 0x691f4360 }
func (*MethodWalletGetExistingWaltBalance_691F4360) TLName() string {
	return "wallet.getExistingWaltBalance"
}
func NewMethodWalletGetExistingWaltBalance_691F4360() *MethodWalletGetExistingWaltBalance_691F4360 {
	return &MethodWalletGetExistingWaltBalance_691F4360{}
}

type MethodWalletGetGaslessInfo_742DF0A1 struct {
}

func (*MethodWalletGetGaslessInfo_742DF0A1) TLID() uint32   { return 0x742df0a1 }
func (*MethodWalletGetGaslessInfo_742DF0A1) TLName() string { return "wallet.getGaslessInfo" }
func NewMethodWalletGetGaslessInfo_742DF0A1() *MethodWalletGetGaslessInfo_742DF0A1 {
	return &MethodWalletGetGaslessInfo_742DF0A1{}
}

type MethodWalletGetNfts_8C12F3A4 struct {
	FOffset1 core.String
	FLimit2  int32
}

func (*MethodWalletGetNfts_8C12F3A4) TLID() uint32   { return 0x8c12f3a4 }
func (*MethodWalletGetNfts_8C12F3A4) TLName() string { return "wallet.getNfts" }
func NewMethodWalletGetNfts_8C12F3A4() *MethodWalletGetNfts_8C12F3A4 {
	return &MethodWalletGetNfts_8C12F3A4{}
}

type MethodWalletGetProofChallenge_2025E697 struct {
}

func (*MethodWalletGetProofChallenge_2025E697) TLID() uint32   { return 0x2025e697 }
func (*MethodWalletGetProofChallenge_2025E697) TLName() string { return "wallet.getProofChallenge" }
func NewMethodWalletGetProofChallenge_2025E697() *MethodWalletGetProofChallenge_2025E697 {
	return &MethodWalletGetProofChallenge_2025E697{}
}

type MethodWalletGetState_AB83B33A struct {
}

func (*MethodWalletGetState_AB83B33A) TLID() uint32   { return 0xab83b33a }
func (*MethodWalletGetState_AB83B33A) TLName() string { return "wallet.getState" }
func NewMethodWalletGetState_AB83B33A() *MethodWalletGetState_AB83B33A {
	return &MethodWalletGetState_AB83B33A{}
}

type MethodWalletGetTransactions_A8830A83 struct {
	FFlags1    uint32
	FInbound2  bool
	FOutbound3 bool
	FOffset4   core.String
	FLimit5    int32
}

func (*MethodWalletGetTransactions_A8830A83) TLID() uint32   { return 0xa8830a83 }
func (*MethodWalletGetTransactions_A8830A83) TLName() string { return "wallet.getTransactions" }
func NewMethodWalletGetTransactions_A8830A83() *MethodWalletGetTransactions_A8830A83 {
	return &MethodWalletGetTransactions_A8830A83{}
}

type MethodWalletGetTransactionsByIDs_811CEAB6 struct {
	FId1 []core.String
}

func (*MethodWalletGetTransactionsByIDs_811CEAB6) TLID() uint32 { return 0x811ceab6 }
func (*MethodWalletGetTransactionsByIDs_811CEAB6) TLName() string {
	return "wallet.getTransactionsByIDs"
}
func NewMethodWalletGetTransactionsByIDs_811CEAB6() *MethodWalletGetTransactionsByIDs_811CEAB6 {
	return &MethodWalletGetTransactionsByIDs_811CEAB6{}
}

type MethodWalletGetTransactionsByMsgHash_A6BB795D struct {
	FMsgHash1 []core.String
}

func (*MethodWalletGetTransactionsByMsgHash_A6BB795D) TLID() uint32 { return 0xa6bb795d }
func (*MethodWalletGetTransactionsByMsgHash_A6BB795D) TLName() string {
	return "wallet.getTransactionsByMsgHash"
}
func NewMethodWalletGetTransactionsByMsgHash_A6BB795D() *MethodWalletGetTransactionsByMsgHash_A6BB795D {
	return &MethodWalletGetTransactionsByMsgHash_A6BB795D{}
}

type MethodWalletGetUserAddresses_5275DFDD struct {
	FFlags1     uint32
	FForce2     bool
	FId3        []core.Value
	FAddresses4 []core.String
}

func (*MethodWalletGetUserAddresses_5275DFDD) TLID() uint32   { return 0x5275dfdd }
func (*MethodWalletGetUserAddresses_5275DFDD) TLName() string { return "wallet.getUserAddresses" }
func NewMethodWalletGetUserAddresses_5275DFDD() *MethodWalletGetUserAddresses_5275DFDD {
	return &MethodWalletGetUserAddresses_5275DFDD{}
}

type ConstructorWalletHolderDc_F9D612EF struct {
	FDc1        int32
	FPublicKey2 core.Bytes
}

func (*ConstructorWalletHolderDc_F9D612EF) TLID() uint32           { return 0xf9d612ef }
func (*ConstructorWalletHolderDc_F9D612EF) TLName() string         { return "wallet.holderDc" }
func (*ConstructorWalletHolderDc_F9D612EF) isBoxedWalletHolderDc() {}
func NewConstructorWalletHolderDc_F9D612EF() *ConstructorWalletHolderDc_F9D612EF {
	return &ConstructorWalletHolderDc_F9D612EF{}
}

type ConstructorWalletNftAttribute_4C1EF10E struct {
	FTraitType1 core.String
	FValue2     core.String
}

func (*ConstructorWalletNftAttribute_4C1EF10E) TLID() uint32               { return 0x4c1ef10e }
func (*ConstructorWalletNftAttribute_4C1EF10E) TLName() string             { return "wallet.nftAttribute" }
func (*ConstructorWalletNftAttribute_4C1EF10E) isBoxedWalletNftAttribute() {}
func NewConstructorWalletNftAttribute_4C1EF10E() *ConstructorWalletNftAttribute_4C1EF10E {
	return &ConstructorWalletNftAttribute_4C1EF10E{}
}

type ConstructorWalletNftItem_173DFAF3 struct {
	FFlags1             uint32
	FCollectionAddress2 *core.String
	FAddress3           core.String
	FOwnerAddress4      core.String
	FIndex5             core.String
	FName6              *core.String
	FDescription7       *core.String
	FImage8             core.Value
	FImageSmall9        core.Value
	FContentUrl10       core.Value
	FLottie11           core.Value
	FAttributes12       *[]core.Value
	FExtra13            core.Value
	FGift14             core.Value
}

func (*ConstructorWalletNftItem_173DFAF3) TLID() uint32          { return 0x173dfaf3 }
func (*ConstructorWalletNftItem_173DFAF3) TLName() string        { return "wallet.nftItem" }
func (*ConstructorWalletNftItem_173DFAF3) isBoxedWalletNftItem() {}
func NewConstructorWalletNftItem_173DFAF3() *ConstructorWalletNftItem_173DFAF3 {
	return &ConstructorWalletNftItem_173DFAF3{}
}

type ConstructorWalletNftItems_794D486F struct {
	FFlags1      uint32
	FItems2      []core.Value
	FNextOffset3 *core.String
}

func (*ConstructorWalletNftItems_794D486F) TLID() uint32           { return 0x794d486f }
func (*ConstructorWalletNftItems_794D486F) TLName() string         { return "wallet.nftItems" }
func (*ConstructorWalletNftItems_794D486F) isBoxedWalletNftItems() {}
func NewConstructorWalletNftItems_794D486F() *ConstructorWalletNftItems_794D486F {
	return &ConstructorWalletNftItems_794D486F{}
}

type ConstructorWalletProofChallenge_99E41707 struct {
	FPayload1 core.String
	FExpires2 int32
	FDomain3  core.String
}

func (*ConstructorWalletProofChallenge_99E41707) TLID() uint32                 { return 0x99e41707 }
func (*ConstructorWalletProofChallenge_99E41707) TLName() string               { return "wallet.proofChallenge" }
func (*ConstructorWalletProofChallenge_99E41707) isBoxedWalletProofChallenge() {}
func NewConstructorWalletProofChallenge_99E41707() *ConstructorWalletProofChallenge_99E41707 {
	return &ConstructorWalletProofChallenge_99E41707{}
}

type MethodWalletReplaceWallet_D8C72EEC struct {
	FFlags1    uint32
	FWallet2   core.Value
	FPassword3 core.Value
}

func (*MethodWalletReplaceWallet_D8C72EEC) TLID() uint32   { return 0xd8c72eec }
func (*MethodWalletReplaceWallet_D8C72EEC) TLName() string { return "wallet.replaceWallet" }
func NewMethodWalletReplaceWallet_D8C72EEC() *MethodWalletReplaceWallet_D8C72EEC {
	return &MethodWalletReplaceWallet_D8C72EEC{}
}

type ConstructorWalletSecretPhraseParts_E6D0EF01 struct {
	FToken1 core.String
	FDcs2   []int32
}

func (*ConstructorWalletSecretPhraseParts_E6D0EF01) TLID() uint32 { return 0xe6d0ef01 }
func (*ConstructorWalletSecretPhraseParts_E6D0EF01) TLName() string {
	return "wallet.secretPhraseParts"
}
func (*ConstructorWalletSecretPhraseParts_E6D0EF01) isBoxedWalletSecretPhraseParts() {}
func NewConstructorWalletSecretPhraseParts_E6D0EF01() *ConstructorWalletSecretPhraseParts_E6D0EF01 {
	return &ConstructorWalletSecretPhraseParts_E6D0EF01{}
}

type MethodWalletSendTransfer_D9E5D9E2 struct {
	FFlags1       uint32
	FDataNormal2  core.Bytes
	FDataGasless3 *core.Bytes
	FUserId4      core.Value
	FRandomId5    int64
}

func (*MethodWalletSendTransfer_D9E5D9E2) TLID() uint32   { return 0xd9e5d9e2 }
func (*MethodWalletSendTransfer_D9E5D9E2) TLName() string { return "wallet.sendTransfer" }
func NewMethodWalletSendTransfer_D9E5D9E2() *MethodWalletSendTransfer_D9E5D9E2 {
	return &MethodWalletSendTransfer_D9E5D9E2{}
}

type MethodWalletSetCardStickers_068509AC struct {
	FFlags1        uint32
	FStickers2     []core.Value
	FBgNftAddress3 *core.String
}

func (*MethodWalletSetCardStickers_068509AC) TLID() uint32   { return 0x068509ac }
func (*MethodWalletSetCardStickers_068509AC) TLName() string { return "wallet.setCardStickers" }
func NewMethodWalletSetCardStickers_068509AC() *MethodWalletSetCardStickers_068509AC {
	return &MethodWalletSetCardStickers_068509AC{}
}

type ConstructorWalletTonConnectChallenge_4BC89693 struct {
	FChallenge1 core.Bytes
	FEventId2   int64
}

func (*ConstructorWalletTonConnectChallenge_4BC89693) TLID() uint32 { return 0x4bc89693 }
func (*ConstructorWalletTonConnectChallenge_4BC89693) TLName() string {
	return "wallet.tonConnectChallenge"
}
func (*ConstructorWalletTonConnectChallenge_4BC89693) isBoxedWalletTonConnectChallenge() {}
func NewConstructorWalletTonConnectChallenge_4BC89693() *ConstructorWalletTonConnectChallenge_4BC89693 {
	return &ConstructorWalletTonConnectChallenge_4BC89693{}
}

type MethodWalletTonConnectClaimRequest_66B57B41 struct {
	FFlags1           uint32
	FDeclined2        bool
	FSessionId3       int64
	FMsgId4           int32
	FAppRequestId5    core.String
	FChallengeAnswer6 *core.Bytes
}

func (*MethodWalletTonConnectClaimRequest_66B57B41) TLID() uint32 { return 0x66b57b41 }
func (*MethodWalletTonConnectClaimRequest_66B57B41) TLName() string {
	return "wallet.tonConnectClaimRequest"
}
func NewMethodWalletTonConnectClaimRequest_66B57B41() *MethodWalletTonConnectClaimRequest_66B57B41 {
	return &MethodWalletTonConnectClaimRequest_66B57B41{}
}

type MethodWalletTonConnectCloseSession_D63F61CE struct {
	FFlags1     uint32
	FSessionId2 int64
	FBody3      *core.Bytes
}

func (*MethodWalletTonConnectCloseSession_D63F61CE) TLID() uint32 { return 0xd63f61ce }
func (*MethodWalletTonConnectCloseSession_D63F61CE) TLName() string {
	return "wallet.tonConnectCloseSession"
}
func NewMethodWalletTonConnectCloseSession_D63F61CE() *MethodWalletTonConnectCloseSession_D63F61CE {
	return &MethodWalletTonConnectCloseSession_D63F61CE{}
}

type MethodWalletTonConnectCreateSession_CC931046 struct {
	FDappClientId1 core.String
	FManifestUrl2  core.String
}

func (*MethodWalletTonConnectCreateSession_CC931046) TLID() uint32 { return 0xcc931046 }
func (*MethodWalletTonConnectCreateSession_CC931046) TLName() string {
	return "wallet.tonConnectCreateSession"
}
func NewMethodWalletTonConnectCreateSession_CC931046() *MethodWalletTonConnectCreateSession_CC931046 {
	return &MethodWalletTonConnectCreateSession_CC931046{}
}

type MethodWalletTonConnectGetPending_11AEE065 struct {
	FFlags1        uint32
	FDappClientId2 *core.String
	FSessionId3    *int64
}

func (*MethodWalletTonConnectGetPending_11AEE065) TLID() uint32 { return 0x11aee065 }
func (*MethodWalletTonConnectGetPending_11AEE065) TLName() string {
	return "wallet.tonConnectGetPending"
}
func NewMethodWalletTonConnectGetPending_11AEE065() *MethodWalletTonConnectGetPending_11AEE065 {
	return &MethodWalletTonConnectGetPending_11AEE065{}
}

type MethodWalletTonConnectGetSessions_A7FFB56E struct {
}

func (*MethodWalletTonConnectGetSessions_A7FFB56E) TLID() uint32 { return 0xa7ffb56e }
func (*MethodWalletTonConnectGetSessions_A7FFB56E) TLName() string {
	return "wallet.tonConnectGetSessions"
}
func NewMethodWalletTonConnectGetSessions_A7FFB56E() *MethodWalletTonConnectGetSessions_A7FFB56E {
	return &MethodWalletTonConnectGetSessions_A7FFB56E{}
}

type MethodWalletTonConnectNextEventId_775D7244 struct {
	FSessionId1 int64
}

func (*MethodWalletTonConnectNextEventId_775D7244) TLID() uint32 { return 0x775d7244 }
func (*MethodWalletTonConnectNextEventId_775D7244) TLName() string {
	return "wallet.tonConnectNextEventId"
}
func NewMethodWalletTonConnectNextEventId_775D7244() *MethodWalletTonConnectNextEventId_775D7244 {
	return &MethodWalletTonConnectNextEventId_775D7244{}
}

type ConstructorWalletTonConnectPending_85C0F124 struct {
	FSession1  core.Value
	FRequests2 []core.Value
}

func (*ConstructorWalletTonConnectPending_85C0F124) TLID() uint32 { return 0x85c0f124 }
func (*ConstructorWalletTonConnectPending_85C0F124) TLName() string {
	return "wallet.tonConnectPending"
}
func (*ConstructorWalletTonConnectPending_85C0F124) isBoxedWalletTonConnectPending() {}
func NewConstructorWalletTonConnectPending_85C0F124() *ConstructorWalletTonConnectPending_85C0F124 {
	return &ConstructorWalletTonConnectPending_85C0F124{}
}

type MethodWalletTonConnectRegisterKey_338BCF1C struct {
	FSessionId1 int64
	FClientId2  core.String
}

func (*MethodWalletTonConnectRegisterKey_338BCF1C) TLID() uint32 { return 0x338bcf1c }
func (*MethodWalletTonConnectRegisterKey_338BCF1C) TLName() string {
	return "wallet.tonConnectRegisterKey"
}
func NewMethodWalletTonConnectRegisterKey_338BCF1C() *MethodWalletTonConnectRegisterKey_338BCF1C {
	return &MethodWalletTonConnectRegisterKey_338BCF1C{}
}

type ConstructorWalletTonConnectSessions_0E1F6896 struct {
	FSessions1 []core.Value
}

func (*ConstructorWalletTonConnectSessions_0E1F6896) TLID() uint32 { return 0x0e1f6896 }
func (*ConstructorWalletTonConnectSessions_0E1F6896) TLName() string {
	return "wallet.tonConnectSessions"
}
func (*ConstructorWalletTonConnectSessions_0E1F6896) isBoxedWalletTonConnectSessions() {}
func NewConstructorWalletTonConnectSessions_0E1F6896() *ConstructorWalletTonConnectSessions_0E1F6896 {
	return &ConstructorWalletTonConnectSessions_0E1F6896{}
}

type MethodWalletTonConnectSubmitConnectResult_C2C00779 struct {
	FFlags1           uint32
	FError2           bool
	FSessionId3       int64
	FChallengeAnswer4 core.Bytes
	FBody5            core.Bytes
	FTraceId6         *core.String
}

func (*MethodWalletTonConnectSubmitConnectResult_C2C00779) TLID() uint32 { return 0xc2c00779 }
func (*MethodWalletTonConnectSubmitConnectResult_C2C00779) TLName() string {
	return "wallet.tonConnectSubmitConnectResult"
}
func NewMethodWalletTonConnectSubmitConnectResult_C2C00779() *MethodWalletTonConnectSubmitConnectResult_C2C00779 {
	return &MethodWalletTonConnectSubmitConnectResult_C2C00779{}
}

type MethodWalletTonConnectSubmitResponse_FAC67D3C struct {
	FFlags1     uint32
	FSessionId2 int64
	FMsgId3     int32
	FBody4      core.Bytes
	FTraceId5   *core.String
}

func (*MethodWalletTonConnectSubmitResponse_FAC67D3C) TLID() uint32 { return 0xfac67d3c }
func (*MethodWalletTonConnectSubmitResponse_FAC67D3C) TLName() string {
	return "wallet.tonConnectSubmitResponse"
}
func NewMethodWalletTonConnectSubmitResponse_FAC67D3C() *MethodWalletTonConnectSubmitResponse_FAC67D3C {
	return &MethodWalletTonConnectSubmitResponse_FAC67D3C{}
}

type ConstructorWalletTransactions_4322D5A5 struct {
	FFlags1        uint32
	FBalance2      int64
	FTransactions3 []core.Value
	FNextOffset4   *core.String
	FChats5        []core.Value
	FUsers6        []core.Value
}

func (*ConstructorWalletTransactions_4322D5A5) TLID() uint32               { return 0x4322d5a5 }
func (*ConstructorWalletTransactions_4322D5A5) TLName() string             { return "wallet.transactions" }
func (*ConstructorWalletTransactions_4322D5A5) isBoxedWalletTransactions() {}
func NewConstructorWalletTransactions_4322D5A5() *ConstructorWalletTransactions_4322D5A5 {
	return &ConstructorWalletTransactions_4322D5A5{}
}

type ConstructorWalletUserAddresses_928E7B55 struct {
	FAddresses1 []core.Value
	FUsers2     []core.Value
}

func (*ConstructorWalletUserAddresses_928E7B55) TLID() uint32                { return 0x928e7b55 }
func (*ConstructorWalletUserAddresses_928E7B55) TLName() string              { return "wallet.userAddresses" }
func (*ConstructorWalletUserAddresses_928E7B55) isBoxedWalletUserAddresses() {}
func NewConstructorWalletUserAddresses_928E7B55() *ConstructorWalletUserAddresses_928E7B55 {
	return &ConstructorWalletUserAddresses_928E7B55{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "wallet.card", Constructor: 0x8ed043b1, Result: "wallet.Card", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stickers", Type: "flags.0?Vector<wallet.CardSticker>", Flag: 0, Index: 1}, {Name: "bg_nft_item", Type: "flags.1?wallet.NftItem", Flag: 1, Index: 2}, {Name: "address", Type: "string", Flag: -1, Index: 3}, {Name: "balance", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorWalletCard_8ED043B1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.cardSticker", Constructor: 0xf3010cba, Result: "wallet.CardSticker", Function: false, Fields: []core.Field{{Name: "coordinates", Type: "MediaAreaCoordinates", Flag: -1, Index: 0}, {Name: "nft", Type: "wallet.NftItem", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorWalletCardSticker_F3010CBA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.disableBackup", Constructor: 0x0b0bf0da, Result: "WalletState", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "password", Type: "flags.0?InputCheckPasswordSRP", Flag: 0, Index: 1}, {Name: "new_public_key", Type: "flags.1?bytes", Flag: 1, Index: 2}, {Name: "proof", Type: "flags.2?WalletOwnershipProof", Flag: 2, Index: 3}}}, func() core.Value { return &MethodWalletDisableBackup_0B0BF0DA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.enableBackup", Constructor: 0x4500c525, Result: "WalletState", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "parts", Type: "Vector<bytes>", Flag: -1, Index: 1}, {Name: "new_public_key", Type: "flags.1?bytes", Flag: 1, Index: 2}, {Name: "proof", Type: "flags.2?WalletOwnershipProof", Flag: 2, Index: 3}}}, func() core.Value { return &MethodWalletEnableBackup_4500C525{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.encryptedSecretPhrasePart", Constructor: 0x18e82537, Result: "wallet.EncryptedSecretPhrasePart", Function: false, Fields: []core.Field{{Name: "data", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorWalletEncryptedSecretPhrasePart_18E82537{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.existingBalance", Constructor: 0xbde90a8d, Result: "wallet.ExistingBalance", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_balance", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "url", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorWalletExistingBalance_BDE90A8D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.exportSecretPhrase", Constructor: 0x9077c9ac, Result: "wallet.SecretPhraseParts", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "password", Type: "flags.0?InputCheckPasswordSRP", Flag: 0, Index: 1}}}, func() core.Value { return &MethodWalletExportSecretPhrase_9077C9AC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.fetchEncryptedSecretPhrasePart", Constructor: 0xf53925cf, Result: "wallet.EncryptedSecretPhrasePart", Function: true, Fields: []core.Field{{Name: "token", Type: "string", Flag: -1, Index: 0}, {Name: "public_key", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &MethodWalletFetchEncryptedSecretPhrasePart_F53925CF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getBackupHolderDcs", Constructor: 0xd179d494, Result: "Vector<wallet.HolderDc>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodWalletGetBackupHolderDcs_D179D494{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getExistingWaltBalance", Constructor: 0x691f4360, Result: "wallet.ExistingBalance", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodWalletGetExistingWaltBalance_691F4360{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getGaslessInfo", Constructor: 0x742df0a1, Result: "Updates", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodWalletGetGaslessInfo_742DF0A1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getNfts", Constructor: 0x8c12f3a4, Result: "wallet.NftItems", Function: true, Fields: []core.Field{{Name: "offset", Type: "string", Flag: -1, Index: 0}, {Name: "limit", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodWalletGetNfts_8C12F3A4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getProofChallenge", Constructor: 0x2025e697, Result: "wallet.ProofChallenge", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodWalletGetProofChallenge_2025E697{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getState", Constructor: 0xab83b33a, Result: "WalletState", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodWalletGetState_AB83B33A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getTransactions", Constructor: 0xa8830a83, Result: "wallet.Transactions", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "inbound", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "outbound", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "offset", Type: "string", Flag: -1, Index: 3}, {Name: "limit", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodWalletGetTransactions_A8830A83{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getTransactionsByIDs", Constructor: 0x811ceab6, Result: "wallet.Transactions", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<string>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodWalletGetTransactionsByIDs_811CEAB6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getTransactionsByMsgHash", Constructor: 0xa6bb795d, Result: "wallet.Transactions", Function: true, Fields: []core.Field{{Name: "msg_hash", Type: "Vector<string>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodWalletGetTransactionsByMsgHash_A6BB795D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.getUserAddresses", Constructor: 0x5275dfdd, Result: "wallet.UserAddresses", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "force", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "id", Type: "Vector<InputUser>", Flag: -1, Index: 2}, {Name: "addresses", Type: "Vector<string>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodWalletGetUserAddresses_5275DFDD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.holderDc", Constructor: 0xf9d612ef, Result: "wallet.HolderDc", Function: false, Fields: []core.Field{{Name: "dc", Type: "int", Flag: -1, Index: 0}, {Name: "public_key", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorWalletHolderDc_F9D612EF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.nftAttribute", Constructor: 0x4c1ef10e, Result: "wallet.NftAttribute", Function: false, Fields: []core.Field{{Name: "trait_type", Type: "string", Flag: -1, Index: 0}, {Name: "value", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorWalletNftAttribute_4C1EF10E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.nftItem", Constructor: 0x173dfaf3, Result: "wallet.NftItem", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "collection_address", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "address", Type: "string", Flag: -1, Index: 2}, {Name: "owner_address", Type: "string", Flag: -1, Index: 3}, {Name: "index", Type: "string", Flag: -1, Index: 4}, {Name: "name", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "description", Type: "flags.2?string", Flag: 2, Index: 6}, {Name: "image", Type: "flags.3?WebDocument", Flag: 3, Index: 7}, {Name: "image_small", Type: "flags.4?WebDocument", Flag: 4, Index: 8}, {Name: "content_url", Type: "flags.5?WebDocument", Flag: 5, Index: 9}, {Name: "lottie", Type: "flags.6?WebDocument", Flag: 6, Index: 10}, {Name: "attributes", Type: "flags.7?Vector<wallet.NftAttribute>", Flag: 7, Index: 11}, {Name: "extra", Type: "flags.8?DataJSON", Flag: 8, Index: 12}, {Name: "gift", Type: "flags.9?StarGift", Flag: 9, Index: 13}}}, func() core.Value { return &ConstructorWalletNftItem_173DFAF3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.nftItems", Constructor: 0x794d486f, Result: "wallet.NftItems", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "items", Type: "Vector<wallet.NftItem>", Flag: -1, Index: 1}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorWalletNftItems_794D486F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.proofChallenge", Constructor: 0x99e41707, Result: "wallet.ProofChallenge", Function: false, Fields: []core.Field{{Name: "payload", Type: "string", Flag: -1, Index: 0}, {Name: "expires", Type: "int", Flag: -1, Index: 1}, {Name: "domain", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorWalletProofChallenge_99E41707{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.replaceWallet", Constructor: 0xd8c72eec, Result: "WalletState", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "wallet", Type: "InputWalletReplacement", Flag: -1, Index: 1}, {Name: "password", Type: "flags.0?InputCheckPasswordSRP", Flag: 0, Index: 2}}}, func() core.Value { return &MethodWalletReplaceWallet_D8C72EEC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.secretPhraseParts", Constructor: 0xe6d0ef01, Result: "wallet.SecretPhraseParts", Function: false, Fields: []core.Field{{Name: "token", Type: "string", Flag: -1, Index: 0}, {Name: "dcs", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorWalletSecretPhraseParts_E6D0EF01{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.sendTransfer", Constructor: 0xd9e5d9e2, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "data_normal", Type: "bytes", Flag: -1, Index: 1}, {Name: "data_gasless", Type: "flags.0?bytes", Flag: 0, Index: 2}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 3}, {Name: "random_id", Type: "long", Flag: -1, Index: 4}}}, func() core.Value { return &MethodWalletSendTransfer_D9E5D9E2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.setCardStickers", Constructor: 0x068509ac, Result: "wallet.Card", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stickers", Type: "Vector<InputWalletCardSticker>", Flag: -1, Index: 1}, {Name: "bg_nft_address", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &MethodWalletSetCardStickers_068509AC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectChallenge", Constructor: 0x4bc89693, Result: "wallet.TonConnectChallenge", Function: false, Fields: []core.Field{{Name: "challenge", Type: "bytes", Flag: -1, Index: 0}, {Name: "event_id", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorWalletTonConnectChallenge_4BC89693{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectClaimRequest", Constructor: 0x66b57b41, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "declined", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "session_id", Type: "long", Flag: -1, Index: 2}, {Name: "msg_id", Type: "int", Flag: -1, Index: 3}, {Name: "app_request_id", Type: "string", Flag: -1, Index: 4}, {Name: "challenge_answer", Type: "flags.0?bytes", Flag: 0, Index: 5}}}, func() core.Value { return &MethodWalletTonConnectClaimRequest_66B57B41{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectCloseSession", Constructor: 0xd63f61ce, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "session_id", Type: "long", Flag: -1, Index: 1}, {Name: "body", Type: "flags.0?bytes", Flag: 0, Index: 2}}}, func() core.Value { return &MethodWalletTonConnectCloseSession_D63F61CE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectCreateSession", Constructor: 0xcc931046, Result: "TonConnectSession", Function: true, Fields: []core.Field{{Name: "dapp_client_id", Type: "string", Flag: -1, Index: 0}, {Name: "manifest_url", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodWalletTonConnectCreateSession_CC931046{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectGetPending", Constructor: 0x11aee065, Result: "wallet.TonConnectPending", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dapp_client_id", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "session_id", Type: "flags.1?long", Flag: 1, Index: 2}}}, func() core.Value { return &MethodWalletTonConnectGetPending_11AEE065{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectGetSessions", Constructor: 0xa7ffb56e, Result: "wallet.TonConnectSessions", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodWalletTonConnectGetSessions_A7FFB56E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectNextEventId", Constructor: 0x775d7244, Result: "TonConnectNextEventId", Function: true, Fields: []core.Field{{Name: "session_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodWalletTonConnectNextEventId_775D7244{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectPending", Constructor: 0x85c0f124, Result: "wallet.TonConnectPending", Function: false, Fields: []core.Field{{Name: "session", Type: "TonConnectSession", Flag: -1, Index: 0}, {Name: "requests", Type: "Vector<TonConnectRequest>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorWalletTonConnectPending_85C0F124{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectRegisterKey", Constructor: 0x338bcf1c, Result: "wallet.TonConnectChallenge", Function: true, Fields: []core.Field{{Name: "session_id", Type: "long", Flag: -1, Index: 0}, {Name: "client_id", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodWalletTonConnectRegisterKey_338BCF1C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectSessions", Constructor: 0x0e1f6896, Result: "wallet.TonConnectSessions", Function: false, Fields: []core.Field{{Name: "sessions", Type: "Vector<TonConnectSession>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorWalletTonConnectSessions_0E1F6896{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectSubmitConnectResult", Constructor: 0xc2c00779, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "error", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "session_id", Type: "long", Flag: -1, Index: 2}, {Name: "challenge_answer", Type: "bytes", Flag: -1, Index: 3}, {Name: "body", Type: "bytes", Flag: -1, Index: 4}, {Name: "trace_id", Type: "flags.1?string", Flag: 1, Index: 5}}}, func() core.Value { return &MethodWalletTonConnectSubmitConnectResult_C2C00779{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.tonConnectSubmitResponse", Constructor: 0xfac67d3c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "session_id", Type: "long", Flag: -1, Index: 1}, {Name: "msg_id", Type: "int", Flag: -1, Index: 2}, {Name: "body", Type: "bytes", Flag: -1, Index: 3}, {Name: "trace_id", Type: "flags.0?string", Flag: 0, Index: 4}}}, func() core.Value { return &MethodWalletTonConnectSubmitResponse_FAC67D3C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.transactions", Constructor: 0x4322d5a5, Result: "wallet.Transactions", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "balance", Type: "long", Flag: -1, Index: 1}, {Name: "transactions", Type: "Vector<WalletTransaction>", Flag: -1, Index: 2}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 4}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorWalletTransactions_4322D5A5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "wallet.userAddresses", Constructor: 0x928e7b55, Result: "wallet.UserAddresses", Function: false, Fields: []core.Field{{Name: "addresses", Type: "Vector<WalletUserAddress>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorWalletUserAddresses_928E7B55{} }); err != nil {
		return err
	}
	return nil
}
