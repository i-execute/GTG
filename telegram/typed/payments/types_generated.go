package payments

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedPaymentsBankCardData interface {
	core.Value
	isBoxedPaymentsBankCardData()
}
type BoxedPaymentsCheckCanSendGiftResult interface {
	core.Value
	isBoxedPaymentsCheckCanSendGiftResult()
}
type BoxedPaymentsCheckedGiftCode interface {
	core.Value
	isBoxedPaymentsCheckedGiftCode()
}
type BoxedPaymentsConnectedStarRefBots interface {
	core.Value
	isBoxedPaymentsConnectedStarRefBots()
}
type BoxedPaymentsCurrencyRates interface {
	core.Value
	isBoxedPaymentsCurrencyRates()
}
type BoxedPaymentsExportedInvoice interface {
	core.Value
	isBoxedPaymentsExportedInvoice()
}
type BoxedPaymentsGiveawayInfo interface {
	core.Value
	isBoxedPaymentsGiveawayInfo()
}
type BoxedPaymentsPaymentForm interface {
	core.Value
	isBoxedPaymentsPaymentForm()
}
type BoxedPaymentsPaymentReceipt interface {
	core.Value
	isBoxedPaymentsPaymentReceipt()
}
type BoxedPaymentsPaymentResult interface {
	core.Value
	isBoxedPaymentsPaymentResult()
}
type BoxedPaymentsResaleStarGifts interface {
	core.Value
	isBoxedPaymentsResaleStarGifts()
}
type BoxedPaymentsSavedInfo interface {
	core.Value
	isBoxedPaymentsSavedInfo()
}
type BoxedPaymentsSavedStarGifts interface {
	core.Value
	isBoxedPaymentsSavedStarGifts()
}
type BoxedPaymentsStarGiftActiveAuctions interface {
	core.Value
	isBoxedPaymentsStarGiftActiveAuctions()
}
type BoxedPaymentsStarGiftAuctionAcquiredGifts interface {
	core.Value
	isBoxedPaymentsStarGiftAuctionAcquiredGifts()
}
type BoxedPaymentsStarGiftAuctionState interface {
	core.Value
	isBoxedPaymentsStarGiftAuctionState()
}
type BoxedPaymentsStarGiftCollections interface {
	core.Value
	isBoxedPaymentsStarGiftCollections()
}
type BoxedPaymentsStarGiftDepositPayload interface {
	core.Value
	isBoxedPaymentsStarGiftDepositPayload()
}
type BoxedPaymentsStarGiftUpgradeAttributes interface {
	core.Value
	isBoxedPaymentsStarGiftUpgradeAttributes()
}
type BoxedPaymentsStarGiftUpgradePreview interface {
	core.Value
	isBoxedPaymentsStarGiftUpgradePreview()
}
type BoxedPaymentsStarGiftWithdrawalUrl interface {
	core.Value
	isBoxedPaymentsStarGiftWithdrawalUrl()
}
type BoxedPaymentsStarGifts interface {
	core.Value
	isBoxedPaymentsStarGifts()
}
type BoxedPaymentsStarsRevenueAdsAccountUrl interface {
	core.Value
	isBoxedPaymentsStarsRevenueAdsAccountUrl()
}
type BoxedPaymentsStarsRevenueStats interface {
	core.Value
	isBoxedPaymentsStarsRevenueStats()
}
type BoxedPaymentsStarsRevenueWithdrawalUrl interface {
	core.Value
	isBoxedPaymentsStarsRevenueWithdrawalUrl()
}
type BoxedPaymentsStarsStatus interface {
	core.Value
	isBoxedPaymentsStarsStatus()
}
type BoxedPaymentsSuggestedStarRefBots interface {
	core.Value
	isBoxedPaymentsSuggestedStarRefBots()
}
type BoxedPaymentsUniqueStarGift interface {
	core.Value
	isBoxedPaymentsUniqueStarGift()
}
type BoxedPaymentsUniqueStarGiftValueInfo interface {
	core.Value
	isBoxedPaymentsUniqueStarGiftValueInfo()
}
type BoxedPaymentsValidatedRequestedInfo interface {
	core.Value
	isBoxedPaymentsValidatedRequestedInfo()
}

type MethodPaymentsApplyGiftCode_F6E26854 struct {
	FSlug1 core.String
}

func (*MethodPaymentsApplyGiftCode_F6E26854) TLID() uint32   { return 0xf6e26854 }
func (*MethodPaymentsApplyGiftCode_F6E26854) TLName() string { return "payments.applyGiftCode" }
func NewMethodPaymentsApplyGiftCode_F6E26854() *MethodPaymentsApplyGiftCode_F6E26854 {
	return &MethodPaymentsApplyGiftCode_F6E26854{}
}

type MethodPaymentsAssignAppStoreTransaction_80ED747D struct {
	FReceipt1 core.Bytes
	FPurpose2 core.Value
}

func (*MethodPaymentsAssignAppStoreTransaction_80ED747D) TLID() uint32 { return 0x80ed747d }
func (*MethodPaymentsAssignAppStoreTransaction_80ED747D) TLName() string {
	return "payments.assignAppStoreTransaction"
}
func NewMethodPaymentsAssignAppStoreTransaction_80ED747D() *MethodPaymentsAssignAppStoreTransaction_80ED747D {
	return &MethodPaymentsAssignAppStoreTransaction_80ED747D{}
}

type MethodPaymentsAssignPlayMarketTransaction_DFFD50D3 struct {
	FReceipt1 core.Value
	FPurpose2 core.Value
}

func (*MethodPaymentsAssignPlayMarketTransaction_DFFD50D3) TLID() uint32 { return 0xdffd50d3 }
func (*MethodPaymentsAssignPlayMarketTransaction_DFFD50D3) TLName() string {
	return "payments.assignPlayMarketTransaction"
}
func NewMethodPaymentsAssignPlayMarketTransaction_DFFD50D3() *MethodPaymentsAssignPlayMarketTransaction_DFFD50D3 {
	return &MethodPaymentsAssignPlayMarketTransaction_DFFD50D3{}
}

type ConstructorPaymentsBankCardData_3E24E573 struct {
	FTitle1    core.String
	FOpenUrls2 []core.Value
}

func (*ConstructorPaymentsBankCardData_3E24E573) TLID() uint32                 { return 0x3e24e573 }
func (*ConstructorPaymentsBankCardData_3E24E573) TLName() string               { return "payments.bankCardData" }
func (*ConstructorPaymentsBankCardData_3E24E573) isBoxedPaymentsBankCardData() {}
func NewConstructorPaymentsBankCardData_3E24E573() *ConstructorPaymentsBankCardData_3E24E573 {
	return &ConstructorPaymentsBankCardData_3E24E573{}
}

type MethodPaymentsBotCancelStarsSubscription_6DFA0622 struct {
	FFlags1    uint32
	FRestore2  bool
	FUserId3   core.Value
	FChargeId4 core.String
}

func (*MethodPaymentsBotCancelStarsSubscription_6DFA0622) TLID() uint32 { return 0x6dfa0622 }
func (*MethodPaymentsBotCancelStarsSubscription_6DFA0622) TLName() string {
	return "payments.botCancelStarsSubscription"
}
func NewMethodPaymentsBotCancelStarsSubscription_6DFA0622() *MethodPaymentsBotCancelStarsSubscription_6DFA0622 {
	return &MethodPaymentsBotCancelStarsSubscription_6DFA0622{}
}

type MethodPaymentsCanPurchaseStore_4FDC5EA7 struct {
	FPurpose1 core.Value
}

func (*MethodPaymentsCanPurchaseStore_4FDC5EA7) TLID() uint32   { return 0x4fdc5ea7 }
func (*MethodPaymentsCanPurchaseStore_4FDC5EA7) TLName() string { return "payments.canPurchaseStore" }
func NewMethodPaymentsCanPurchaseStore_4FDC5EA7() *MethodPaymentsCanPurchaseStore_4FDC5EA7 {
	return &MethodPaymentsCanPurchaseStore_4FDC5EA7{}
}

type MethodPaymentsChangeStarsSubscription_C7770878 struct {
	FFlags1          uint32
	FPeer2           core.Value
	FSubscriptionId3 core.String
	FCanceled4       core.Value
}

func (*MethodPaymentsChangeStarsSubscription_C7770878) TLID() uint32 { return 0xc7770878 }
func (*MethodPaymentsChangeStarsSubscription_C7770878) TLName() string {
	return "payments.changeStarsSubscription"
}
func NewMethodPaymentsChangeStarsSubscription_C7770878() *MethodPaymentsChangeStarsSubscription_C7770878 {
	return &MethodPaymentsChangeStarsSubscription_C7770878{}
}

type MethodPaymentsCheckCanSendGift_C0C4EDC9 struct {
	FGiftId1 int64
}

func (*MethodPaymentsCheckCanSendGift_C0C4EDC9) TLID() uint32   { return 0xc0c4edc9 }
func (*MethodPaymentsCheckCanSendGift_C0C4EDC9) TLName() string { return "payments.checkCanSendGift" }
func NewMethodPaymentsCheckCanSendGift_C0C4EDC9() *MethodPaymentsCheckCanSendGift_C0C4EDC9 {
	return &MethodPaymentsCheckCanSendGift_C0C4EDC9{}
}

type ConstructorPaymentsCheckCanSendGiftResultFail_D5E58274 struct {
	FReason1 core.Value
}

func (*ConstructorPaymentsCheckCanSendGiftResultFail_D5E58274) TLID() uint32 { return 0xd5e58274 }
func (*ConstructorPaymentsCheckCanSendGiftResultFail_D5E58274) TLName() string {
	return "payments.checkCanSendGiftResultFail"
}
func (*ConstructorPaymentsCheckCanSendGiftResultFail_D5E58274) isBoxedPaymentsCheckCanSendGiftResult() {
}
func NewConstructorPaymentsCheckCanSendGiftResultFail_D5E58274() *ConstructorPaymentsCheckCanSendGiftResultFail_D5E58274 {
	return &ConstructorPaymentsCheckCanSendGiftResultFail_D5E58274{}
}

type ConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD struct {
}

func (*ConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD) TLID() uint32 { return 0x374fa7ad }
func (*ConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD) TLName() string {
	return "payments.checkCanSendGiftResultOk"
}
func (*ConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD) isBoxedPaymentsCheckCanSendGiftResult() {
}
func NewConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD() *ConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD {
	return &ConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD{}
}

type MethodPaymentsCheckGiftCode_8E51B4C1 struct {
	FSlug1 core.String
}

func (*MethodPaymentsCheckGiftCode_8E51B4C1) TLID() uint32   { return 0x8e51b4c1 }
func (*MethodPaymentsCheckGiftCode_8E51B4C1) TLName() string { return "payments.checkGiftCode" }
func NewMethodPaymentsCheckGiftCode_8E51B4C1() *MethodPaymentsCheckGiftCode_8E51B4C1 {
	return &MethodPaymentsCheckGiftCode_8E51B4C1{}
}

type ConstructorPaymentsCheckedGiftCode_EB983F8F struct {
	FFlags1         uint32
	FViaGiveaway2   bool
	FFromId3        core.Value
	FGiveawayMsgId4 *int32
	FToId5          *int64
	FDate6          int32
	FDays7          int32
	FUsedDate8      *int32
	FChats9         []core.Value
	FUsers10        []core.Value
}

func (*ConstructorPaymentsCheckedGiftCode_EB983F8F) TLID() uint32 { return 0xeb983f8f }
func (*ConstructorPaymentsCheckedGiftCode_EB983F8F) TLName() string {
	return "payments.checkedGiftCode"
}
func (*ConstructorPaymentsCheckedGiftCode_EB983F8F) isBoxedPaymentsCheckedGiftCode() {}
func NewConstructorPaymentsCheckedGiftCode_EB983F8F() *ConstructorPaymentsCheckedGiftCode_EB983F8F {
	return &ConstructorPaymentsCheckedGiftCode_EB983F8F{}
}

type MethodPaymentsClearSavedInfo_D83D70C1 struct {
	FFlags1       uint32
	FCredentials2 bool
	FInfo3        bool
}

func (*MethodPaymentsClearSavedInfo_D83D70C1) TLID() uint32   { return 0xd83d70c1 }
func (*MethodPaymentsClearSavedInfo_D83D70C1) TLName() string { return "payments.clearSavedInfo" }
func NewMethodPaymentsClearSavedInfo_D83D70C1() *MethodPaymentsClearSavedInfo_D83D70C1 {
	return &MethodPaymentsClearSavedInfo_D83D70C1{}
}

type MethodPaymentsConnectStarRefBot_7ED5348A struct {
	FPeer1 core.Value
	FBot2  core.Value
}

func (*MethodPaymentsConnectStarRefBot_7ED5348A) TLID() uint32   { return 0x7ed5348a }
func (*MethodPaymentsConnectStarRefBot_7ED5348A) TLName() string { return "payments.connectStarRefBot" }
func NewMethodPaymentsConnectStarRefBot_7ED5348A() *MethodPaymentsConnectStarRefBot_7ED5348A {
	return &MethodPaymentsConnectStarRefBot_7ED5348A{}
}

type ConstructorPaymentsConnectedStarRefBots_98D5EA1D struct {
	FCount1         int32
	FConnectedBots2 []core.Value
	FUsers3         []core.Value
}

func (*ConstructorPaymentsConnectedStarRefBots_98D5EA1D) TLID() uint32 { return 0x98d5ea1d }
func (*ConstructorPaymentsConnectedStarRefBots_98D5EA1D) TLName() string {
	return "payments.connectedStarRefBots"
}
func (*ConstructorPaymentsConnectedStarRefBots_98D5EA1D) isBoxedPaymentsConnectedStarRefBots() {}
func NewConstructorPaymentsConnectedStarRefBots_98D5EA1D() *ConstructorPaymentsConnectedStarRefBots_98D5EA1D {
	return &ConstructorPaymentsConnectedStarRefBots_98D5EA1D{}
}

type MethodPaymentsConvertStarGift_74BF076B struct {
	FStargift1 core.Value
}

func (*MethodPaymentsConvertStarGift_74BF076B) TLID() uint32   { return 0x74bf076b }
func (*MethodPaymentsConvertStarGift_74BF076B) TLName() string { return "payments.convertStarGift" }
func NewMethodPaymentsConvertStarGift_74BF076B() *MethodPaymentsConvertStarGift_74BF076B {
	return &MethodPaymentsConvertStarGift_74BF076B{}
}

type MethodPaymentsCraftStarGift_B0F9684F struct {
	FStargift1 []core.Value
}

func (*MethodPaymentsCraftStarGift_B0F9684F) TLID() uint32   { return 0xb0f9684f }
func (*MethodPaymentsCraftStarGift_B0F9684F) TLName() string { return "payments.craftStarGift" }
func NewMethodPaymentsCraftStarGift_B0F9684F() *MethodPaymentsCraftStarGift_B0F9684F {
	return &MethodPaymentsCraftStarGift_B0F9684F{}
}

type MethodPaymentsCreateOnrampSession_A2197CF6 struct {
	FFlags1             uint32
	FProvider2          core.String
	FCryptoCurrency3    core.String
	FAddress4           core.String
	FPaymentMethod5     *core.String
	FBaseCurrency6      *core.String
	FBaseAmount7        *core.String
	FMemo8              *core.String
	FTheme9             *core.String
	FSuccessReturnUrl10 *core.String
	FFailReturnUrl11    *core.String
	FCryptoAmount12     *core.String
}

func (*MethodPaymentsCreateOnrampSession_A2197CF6) TLID() uint32 { return 0xa2197cf6 }
func (*MethodPaymentsCreateOnrampSession_A2197CF6) TLName() string {
	return "payments.createOnrampSession"
}
func NewMethodPaymentsCreateOnrampSession_A2197CF6() *MethodPaymentsCreateOnrampSession_A2197CF6 {
	return &MethodPaymentsCreateOnrampSession_A2197CF6{}
}

type MethodPaymentsCreateStarGiftCollection_1F4A0E87 struct {
	FPeer1     core.Value
	FTitle2    core.String
	FStargift3 []core.Value
}

func (*MethodPaymentsCreateStarGiftCollection_1F4A0E87) TLID() uint32 { return 0x1f4a0e87 }
func (*MethodPaymentsCreateStarGiftCollection_1F4A0E87) TLName() string {
	return "payments.createStarGiftCollection"
}
func NewMethodPaymentsCreateStarGiftCollection_1F4A0E87() *MethodPaymentsCreateStarGiftCollection_1F4A0E87 {
	return &MethodPaymentsCreateStarGiftCollection_1F4A0E87{}
}

type ConstructorPaymentsCurrencyRates_BBCCE4C2 struct {
	FRates1 []core.Value
}

func (*ConstructorPaymentsCurrencyRates_BBCCE4C2) TLID() uint32                  { return 0xbbcce4c2 }
func (*ConstructorPaymentsCurrencyRates_BBCCE4C2) TLName() string                { return "payments.currencyRates" }
func (*ConstructorPaymentsCurrencyRates_BBCCE4C2) isBoxedPaymentsCurrencyRates() {}
func NewConstructorPaymentsCurrencyRates_BBCCE4C2() *ConstructorPaymentsCurrencyRates_BBCCE4C2 {
	return &ConstructorPaymentsCurrencyRates_BBCCE4C2{}
}

type MethodPaymentsDeleteStarGift_3CDAF8AA struct {
	FStargift1 core.Value
}

func (*MethodPaymentsDeleteStarGift_3CDAF8AA) TLID() uint32   { return 0x3cdaf8aa }
func (*MethodPaymentsDeleteStarGift_3CDAF8AA) TLName() string { return "payments.deleteStarGift" }
func NewMethodPaymentsDeleteStarGift_3CDAF8AA() *MethodPaymentsDeleteStarGift_3CDAF8AA {
	return &MethodPaymentsDeleteStarGift_3CDAF8AA{}
}

type MethodPaymentsDeleteStarGiftCollection_AD5648E8 struct {
	FPeer1         core.Value
	FCollectionId2 int32
}

func (*MethodPaymentsDeleteStarGiftCollection_AD5648E8) TLID() uint32 { return 0xad5648e8 }
func (*MethodPaymentsDeleteStarGiftCollection_AD5648E8) TLName() string {
	return "payments.deleteStarGiftCollection"
}
func NewMethodPaymentsDeleteStarGiftCollection_AD5648E8() *MethodPaymentsDeleteStarGiftCollection_AD5648E8 {
	return &MethodPaymentsDeleteStarGiftCollection_AD5648E8{}
}

type MethodPaymentsDepositStarGift_C0A2EA9F struct {
	FFlags1      uint32
	FHideSender2 bool
	FPeer3       core.Value
	FSlug4       core.String
}

func (*MethodPaymentsDepositStarGift_C0A2EA9F) TLID() uint32   { return 0xc0a2ea9f }
func (*MethodPaymentsDepositStarGift_C0A2EA9F) TLName() string { return "payments.depositStarGift" }
func NewMethodPaymentsDepositStarGift_C0A2EA9F() *MethodPaymentsDepositStarGift_C0A2EA9F {
	return &MethodPaymentsDepositStarGift_C0A2EA9F{}
}

type MethodPaymentsDisplayStarGift_4AA5F0FE struct {
	FFlags1 uint32
	FPeer2  core.Value
	FSlug3  core.String
}

func (*MethodPaymentsDisplayStarGift_4AA5F0FE) TLID() uint32   { return 0x4aa5f0fe }
func (*MethodPaymentsDisplayStarGift_4AA5F0FE) TLName() string { return "payments.displayStarGift" }
func NewMethodPaymentsDisplayStarGift_4AA5F0FE() *MethodPaymentsDisplayStarGift_4AA5F0FE {
	return &MethodPaymentsDisplayStarGift_4AA5F0FE{}
}

type MethodPaymentsEditConnectedStarRefBot_E4FCA4A3 struct {
	FFlags1   uint32
	FRevoked2 bool
	FPeer3    core.Value
	FLink4    core.String
}

func (*MethodPaymentsEditConnectedStarRefBot_E4FCA4A3) TLID() uint32 { return 0xe4fca4a3 }
func (*MethodPaymentsEditConnectedStarRefBot_E4FCA4A3) TLName() string {
	return "payments.editConnectedStarRefBot"
}
func NewMethodPaymentsEditConnectedStarRefBot_E4FCA4A3() *MethodPaymentsEditConnectedStarRefBot_E4FCA4A3 {
	return &MethodPaymentsEditConnectedStarRefBot_E4FCA4A3{}
}

type MethodPaymentsExportInvoice_0F91B065 struct {
	FInvoiceMedia1 core.Value
}

func (*MethodPaymentsExportInvoice_0F91B065) TLID() uint32   { return 0x0f91b065 }
func (*MethodPaymentsExportInvoice_0F91B065) TLName() string { return "payments.exportInvoice" }
func NewMethodPaymentsExportInvoice_0F91B065() *MethodPaymentsExportInvoice_0F91B065 {
	return &MethodPaymentsExportInvoice_0F91B065{}
}

type ConstructorPaymentsExportedInvoice_AED0CBD9 struct {
	FUrl1 core.String
}

func (*ConstructorPaymentsExportedInvoice_AED0CBD9) TLID() uint32 { return 0xaed0cbd9 }
func (*ConstructorPaymentsExportedInvoice_AED0CBD9) TLName() string {
	return "payments.exportedInvoice"
}
func (*ConstructorPaymentsExportedInvoice_AED0CBD9) isBoxedPaymentsExportedInvoice() {}
func NewConstructorPaymentsExportedInvoice_AED0CBD9() *ConstructorPaymentsExportedInvoice_AED0CBD9 {
	return &ConstructorPaymentsExportedInvoice_AED0CBD9{}
}

type MethodPaymentsFulfillStarsSubscription_CC5BEBB3 struct {
	FPeer1           core.Value
	FSubscriptionId2 core.String
}

func (*MethodPaymentsFulfillStarsSubscription_CC5BEBB3) TLID() uint32 { return 0xcc5bebb3 }
func (*MethodPaymentsFulfillStarsSubscription_CC5BEBB3) TLName() string {
	return "payments.fulfillStarsSubscription"
}
func NewMethodPaymentsFulfillStarsSubscription_CC5BEBB3() *MethodPaymentsFulfillStarsSubscription_CC5BEBB3 {
	return &MethodPaymentsFulfillStarsSubscription_CC5BEBB3{}
}

type MethodPaymentsGetBankCardData_2E79D779 struct {
	FNumber1 core.String
}

func (*MethodPaymentsGetBankCardData_2E79D779) TLID() uint32   { return 0x2e79d779 }
func (*MethodPaymentsGetBankCardData_2E79D779) TLName() string { return "payments.getBankCardData" }
func NewMethodPaymentsGetBankCardData_2E79D779() *MethodPaymentsGetBankCardData_2E79D779 {
	return &MethodPaymentsGetBankCardData_2E79D779{}
}

type MethodPaymentsGetConnectedStarRefBot_B7D998F0 struct {
	FPeer1 core.Value
	FBot2  core.Value
}

func (*MethodPaymentsGetConnectedStarRefBot_B7D998F0) TLID() uint32 { return 0xb7d998f0 }
func (*MethodPaymentsGetConnectedStarRefBot_B7D998F0) TLName() string {
	return "payments.getConnectedStarRefBot"
}
func NewMethodPaymentsGetConnectedStarRefBot_B7D998F0() *MethodPaymentsGetConnectedStarRefBot_B7D998F0 {
	return &MethodPaymentsGetConnectedStarRefBot_B7D998F0{}
}

type MethodPaymentsGetConnectedStarRefBots_5869A553 struct {
	FFlags1      uint32
	FPeer2       core.Value
	FOffsetDate3 *int32
	FOffsetLink4 *core.String
	FLimit5      int32
}

func (*MethodPaymentsGetConnectedStarRefBots_5869A553) TLID() uint32 { return 0x5869a553 }
func (*MethodPaymentsGetConnectedStarRefBots_5869A553) TLName() string {
	return "payments.getConnectedStarRefBots"
}
func NewMethodPaymentsGetConnectedStarRefBots_5869A553() *MethodPaymentsGetConnectedStarRefBots_5869A553 {
	return &MethodPaymentsGetConnectedStarRefBots_5869A553{}
}

type MethodPaymentsGetCraftStarGifts_FD05DD00 struct {
	FGiftId1 int64
	FOffset2 core.String
	FLimit3  int32
}

func (*MethodPaymentsGetCraftStarGifts_FD05DD00) TLID() uint32   { return 0xfd05dd00 }
func (*MethodPaymentsGetCraftStarGifts_FD05DD00) TLName() string { return "payments.getCraftStarGifts" }
func NewMethodPaymentsGetCraftStarGifts_FD05DD00() *MethodPaymentsGetCraftStarGifts_FD05DD00 {
	return &MethodPaymentsGetCraftStarGifts_FD05DD00{}
}

type MethodPaymentsGetCurrencyRates_D35983E8 struct {
}

func (*MethodPaymentsGetCurrencyRates_D35983E8) TLID() uint32   { return 0xd35983e8 }
func (*MethodPaymentsGetCurrencyRates_D35983E8) TLName() string { return "payments.getCurrencyRates" }
func NewMethodPaymentsGetCurrencyRates_D35983E8() *MethodPaymentsGetCurrencyRates_D35983E8 {
	return &MethodPaymentsGetCurrencyRates_D35983E8{}
}

type MethodPaymentsGetGiveawayInfo_F4239425 struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*MethodPaymentsGetGiveawayInfo_F4239425) TLID() uint32   { return 0xf4239425 }
func (*MethodPaymentsGetGiveawayInfo_F4239425) TLName() string { return "payments.getGiveawayInfo" }
func NewMethodPaymentsGetGiveawayInfo_F4239425() *MethodPaymentsGetGiveawayInfo_F4239425 {
	return &MethodPaymentsGetGiveawayInfo_F4239425{}
}

type MethodPaymentsGetOnrampAvailability_2EC29951 struct {
	FFlags1          uint32
	FProvider2       core.String
	FCryptoCurrency3 core.String
	FBaseCurrency4   *core.String
}

func (*MethodPaymentsGetOnrampAvailability_2EC29951) TLID() uint32 { return 0x2ec29951 }
func (*MethodPaymentsGetOnrampAvailability_2EC29951) TLName() string {
	return "payments.getOnrampAvailability"
}
func NewMethodPaymentsGetOnrampAvailability_2EC29951() *MethodPaymentsGetOnrampAvailability_2EC29951 {
	return &MethodPaymentsGetOnrampAvailability_2EC29951{}
}

type MethodPaymentsGetOnrampBaseCurrencies_1C8BEDF3 struct {
	FProvider1       core.String
	FCryptoCurrency2 core.String
}

func (*MethodPaymentsGetOnrampBaseCurrencies_1C8BEDF3) TLID() uint32 { return 0x1c8bedf3 }
func (*MethodPaymentsGetOnrampBaseCurrencies_1C8BEDF3) TLName() string {
	return "payments.getOnrampBaseCurrencies"
}
func NewMethodPaymentsGetOnrampBaseCurrencies_1C8BEDF3() *MethodPaymentsGetOnrampBaseCurrencies_1C8BEDF3 {
	return &MethodPaymentsGetOnrampBaseCurrencies_1C8BEDF3{}
}

type MethodPaymentsGetOnrampLimits_80E851FD struct {
	FFlags1          uint32
	FProvider2       core.String
	FCryptoCurrency3 core.String
	FBaseCurrency4   core.String
	FPaymentMethod5  *core.String
}

func (*MethodPaymentsGetOnrampLimits_80E851FD) TLID() uint32   { return 0x80e851fd }
func (*MethodPaymentsGetOnrampLimits_80E851FD) TLName() string { return "payments.getOnrampLimits" }
func NewMethodPaymentsGetOnrampLimits_80E851FD() *MethodPaymentsGetOnrampLimits_80E851FD {
	return &MethodPaymentsGetOnrampLimits_80E851FD{}
}

type MethodPaymentsGetOnrampProviders_3F3E00DC struct {
	FFlags1          uint32
	FCryptoCurrency2 *core.String
}

func (*MethodPaymentsGetOnrampProviders_3F3E00DC) TLID() uint32 { return 0x3f3e00dc }
func (*MethodPaymentsGetOnrampProviders_3F3E00DC) TLName() string {
	return "payments.getOnrampProviders"
}
func NewMethodPaymentsGetOnrampProviders_3F3E00DC() *MethodPaymentsGetOnrampProviders_3F3E00DC {
	return &MethodPaymentsGetOnrampProviders_3F3E00DC{}
}

type MethodPaymentsGetOnrampQuote_E06645FA struct {
	FFlags1          uint32
	FProvider2       core.String
	FCryptoCurrency3 core.String
	FBaseCurrency4   core.String
	FBaseAmount5     *core.String
	FCryptoAmount6   *core.String
	FPaymentMethod7  *core.String
}

func (*MethodPaymentsGetOnrampQuote_E06645FA) TLID() uint32   { return 0xe06645fa }
func (*MethodPaymentsGetOnrampQuote_E06645FA) TLName() string { return "payments.getOnrampQuote" }
func NewMethodPaymentsGetOnrampQuote_E06645FA() *MethodPaymentsGetOnrampQuote_E06645FA {
	return &MethodPaymentsGetOnrampQuote_E06645FA{}
}

type MethodPaymentsGetPaymentForm_37148DBB struct {
	FFlags1       uint32
	FInvoice2     core.Value
	FThemeParams3 core.Value
}

func (*MethodPaymentsGetPaymentForm_37148DBB) TLID() uint32   { return 0x37148dbb }
func (*MethodPaymentsGetPaymentForm_37148DBB) TLName() string { return "payments.getPaymentForm" }
func NewMethodPaymentsGetPaymentForm_37148DBB() *MethodPaymentsGetPaymentForm_37148DBB {
	return &MethodPaymentsGetPaymentForm_37148DBB{}
}

type MethodPaymentsGetPaymentReceipt_2478D1CC struct {
	FPeer1  core.Value
	FMsgId2 int32
}

func (*MethodPaymentsGetPaymentReceipt_2478D1CC) TLID() uint32   { return 0x2478d1cc }
func (*MethodPaymentsGetPaymentReceipt_2478D1CC) TLName() string { return "payments.getPaymentReceipt" }
func NewMethodPaymentsGetPaymentReceipt_2478D1CC() *MethodPaymentsGetPaymentReceipt_2478D1CC {
	return &MethodPaymentsGetPaymentReceipt_2478D1CC{}
}

type MethodPaymentsGetPremiumGiftCodeOptions_2757BA54 struct {
	FFlags1     uint32
	FBoostPeer2 core.Value
}

func (*MethodPaymentsGetPremiumGiftCodeOptions_2757BA54) TLID() uint32 { return 0x2757ba54 }
func (*MethodPaymentsGetPremiumGiftCodeOptions_2757BA54) TLName() string {
	return "payments.getPremiumGiftCodeOptions"
}
func NewMethodPaymentsGetPremiumGiftCodeOptions_2757BA54() *MethodPaymentsGetPremiumGiftCodeOptions_2757BA54 {
	return &MethodPaymentsGetPremiumGiftCodeOptions_2757BA54{}
}

type MethodPaymentsGetResaleStarGifts_7A5FA236 struct {
	FFlags1          uint32
	FSortByPrice2    bool
	FSortByNum3      bool
	FForCraft4       bool
	FStarsOnly5      bool
	FAttributesHash6 *int64
	FGiftId7         int64
	FAttributes8     *[]core.Value
	FOffset9         core.String
	FLimit10         int32
}

func (*MethodPaymentsGetResaleStarGifts_7A5FA236) TLID() uint32 { return 0x7a5fa236 }
func (*MethodPaymentsGetResaleStarGifts_7A5FA236) TLName() string {
	return "payments.getResaleStarGifts"
}
func NewMethodPaymentsGetResaleStarGifts_7A5FA236() *MethodPaymentsGetResaleStarGifts_7A5FA236 {
	return &MethodPaymentsGetResaleStarGifts_7A5FA236{}
}

type MethodPaymentsGetSavedInfo_227D824B struct {
}

func (*MethodPaymentsGetSavedInfo_227D824B) TLID() uint32   { return 0x227d824b }
func (*MethodPaymentsGetSavedInfo_227D824B) TLName() string { return "payments.getSavedInfo" }
func NewMethodPaymentsGetSavedInfo_227D824B() *MethodPaymentsGetSavedInfo_227D824B {
	return &MethodPaymentsGetSavedInfo_227D824B{}
}

type MethodPaymentsGetSavedStarGift_B455A106 struct {
	FStargift1 []core.Value
}

func (*MethodPaymentsGetSavedStarGift_B455A106) TLID() uint32   { return 0xb455a106 }
func (*MethodPaymentsGetSavedStarGift_B455A106) TLName() string { return "payments.getSavedStarGift" }
func NewMethodPaymentsGetSavedStarGift_B455A106() *MethodPaymentsGetSavedStarGift_B455A106 {
	return &MethodPaymentsGetSavedStarGift_B455A106{}
}

type MethodPaymentsGetSavedStarGifts_A319E569 struct {
	FFlags1               uint32
	FExcludeUnsaved2      bool
	FExcludeSaved3        bool
	FExcludeUnlimited4    bool
	FExcludeUnique5       bool
	FSortByValue6         bool
	FExcludeUpgradable7   bool
	FExcludeUnupgradable8 bool
	FPeerColorAvailable9  bool
	FExcludeHosted10      bool
	FPeer11               core.Value
	FCollectionId12       *int32
	FOffset13             core.String
	FLimit14              int32
}

func (*MethodPaymentsGetSavedStarGifts_A319E569) TLID() uint32   { return 0xa319e569 }
func (*MethodPaymentsGetSavedStarGifts_A319E569) TLName() string { return "payments.getSavedStarGifts" }
func NewMethodPaymentsGetSavedStarGifts_A319E569() *MethodPaymentsGetSavedStarGifts_A319E569 {
	return &MethodPaymentsGetSavedStarGifts_A319E569{}
}

type MethodPaymentsGetStarGiftActiveAuctions_A5D0514D struct {
	FHash1 int64
}

func (*MethodPaymentsGetStarGiftActiveAuctions_A5D0514D) TLID() uint32 { return 0xa5d0514d }
func (*MethodPaymentsGetStarGiftActiveAuctions_A5D0514D) TLName() string {
	return "payments.getStarGiftActiveAuctions"
}
func NewMethodPaymentsGetStarGiftActiveAuctions_A5D0514D() *MethodPaymentsGetStarGiftActiveAuctions_A5D0514D {
	return &MethodPaymentsGetStarGiftActiveAuctions_A5D0514D{}
}

type MethodPaymentsGetStarGiftAuctionAcquiredGifts_6BA2CBEC struct {
	FGiftId1 int64
}

func (*MethodPaymentsGetStarGiftAuctionAcquiredGifts_6BA2CBEC) TLID() uint32 { return 0x6ba2cbec }
func (*MethodPaymentsGetStarGiftAuctionAcquiredGifts_6BA2CBEC) TLName() string {
	return "payments.getStarGiftAuctionAcquiredGifts"
}
func NewMethodPaymentsGetStarGiftAuctionAcquiredGifts_6BA2CBEC() *MethodPaymentsGetStarGiftAuctionAcquiredGifts_6BA2CBEC {
	return &MethodPaymentsGetStarGiftAuctionAcquiredGifts_6BA2CBEC{}
}

type MethodPaymentsGetStarGiftAuctionState_5C9FF4D6 struct {
	FAuction1 core.Value
	FVersion2 int32
}

func (*MethodPaymentsGetStarGiftAuctionState_5C9FF4D6) TLID() uint32 { return 0x5c9ff4d6 }
func (*MethodPaymentsGetStarGiftAuctionState_5C9FF4D6) TLName() string {
	return "payments.getStarGiftAuctionState"
}
func NewMethodPaymentsGetStarGiftAuctionState_5C9FF4D6() *MethodPaymentsGetStarGiftAuctionState_5C9FF4D6 {
	return &MethodPaymentsGetStarGiftAuctionState_5C9FF4D6{}
}

type MethodPaymentsGetStarGiftCollections_981B91DD struct {
	FPeer1 core.Value
	FHash2 int64
}

func (*MethodPaymentsGetStarGiftCollections_981B91DD) TLID() uint32 { return 0x981b91dd }
func (*MethodPaymentsGetStarGiftCollections_981B91DD) TLName() string {
	return "payments.getStarGiftCollections"
}
func NewMethodPaymentsGetStarGiftCollections_981B91DD() *MethodPaymentsGetStarGiftCollections_981B91DD {
	return &MethodPaymentsGetStarGiftCollections_981B91DD{}
}

type MethodPaymentsGetStarGiftUpgradeAttributes_6D038B58 struct {
	FGiftId1 int64
}

func (*MethodPaymentsGetStarGiftUpgradeAttributes_6D038B58) TLID() uint32 { return 0x6d038b58 }
func (*MethodPaymentsGetStarGiftUpgradeAttributes_6D038B58) TLName() string {
	return "payments.getStarGiftUpgradeAttributes"
}
func NewMethodPaymentsGetStarGiftUpgradeAttributes_6D038B58() *MethodPaymentsGetStarGiftUpgradeAttributes_6D038B58 {
	return &MethodPaymentsGetStarGiftUpgradeAttributes_6D038B58{}
}

type MethodPaymentsGetStarGiftUpgradePreview_9C9ABCB1 struct {
	FGiftId1 int64
}

func (*MethodPaymentsGetStarGiftUpgradePreview_9C9ABCB1) TLID() uint32 { return 0x9c9abcb1 }
func (*MethodPaymentsGetStarGiftUpgradePreview_9C9ABCB1) TLName() string {
	return "payments.getStarGiftUpgradePreview"
}
func NewMethodPaymentsGetStarGiftUpgradePreview_9C9ABCB1() *MethodPaymentsGetStarGiftUpgradePreview_9C9ABCB1 {
	return &MethodPaymentsGetStarGiftUpgradePreview_9C9ABCB1{}
}

type MethodPaymentsGetStarGiftWithdrawalUrl_C8CA817B struct {
	FFlags1       uint32
	FStargift2    core.Value
	FTmpPassword3 core.Bytes
}

func (*MethodPaymentsGetStarGiftWithdrawalUrl_C8CA817B) TLID() uint32 { return 0xc8ca817b }
func (*MethodPaymentsGetStarGiftWithdrawalUrl_C8CA817B) TLName() string {
	return "payments.getStarGiftWithdrawalUrl"
}
func NewMethodPaymentsGetStarGiftWithdrawalUrl_C8CA817B() *MethodPaymentsGetStarGiftWithdrawalUrl_C8CA817B {
	return &MethodPaymentsGetStarGiftWithdrawalUrl_C8CA817B{}
}

type MethodPaymentsGetStarGifts_C4563590 struct {
	FHash1 int32
}

func (*MethodPaymentsGetStarGifts_C4563590) TLID() uint32   { return 0xc4563590 }
func (*MethodPaymentsGetStarGifts_C4563590) TLName() string { return "payments.getStarGifts" }
func NewMethodPaymentsGetStarGifts_C4563590() *MethodPaymentsGetStarGifts_C4563590 {
	return &MethodPaymentsGetStarGifts_C4563590{}
}

type MethodPaymentsGetStarsGiftOptions_D3C96BC8 struct {
	FFlags1  uint32
	FUserId2 core.Value
}

func (*MethodPaymentsGetStarsGiftOptions_D3C96BC8) TLID() uint32 { return 0xd3c96bc8 }
func (*MethodPaymentsGetStarsGiftOptions_D3C96BC8) TLName() string {
	return "payments.getStarsGiftOptions"
}
func NewMethodPaymentsGetStarsGiftOptions_D3C96BC8() *MethodPaymentsGetStarsGiftOptions_D3C96BC8 {
	return &MethodPaymentsGetStarsGiftOptions_D3C96BC8{}
}

type MethodPaymentsGetStarsGiveawayOptions_BD1EFD3E struct {
}

func (*MethodPaymentsGetStarsGiveawayOptions_BD1EFD3E) TLID() uint32 { return 0xbd1efd3e }
func (*MethodPaymentsGetStarsGiveawayOptions_BD1EFD3E) TLName() string {
	return "payments.getStarsGiveawayOptions"
}
func NewMethodPaymentsGetStarsGiveawayOptions_BD1EFD3E() *MethodPaymentsGetStarsGiveawayOptions_BD1EFD3E {
	return &MethodPaymentsGetStarsGiveawayOptions_BD1EFD3E{}
}

type MethodPaymentsGetStarsRevenueAdsAccountUrl_D1D7EFC5 struct {
	FPeer1 core.Value
}

func (*MethodPaymentsGetStarsRevenueAdsAccountUrl_D1D7EFC5) TLID() uint32 { return 0xd1d7efc5 }
func (*MethodPaymentsGetStarsRevenueAdsAccountUrl_D1D7EFC5) TLName() string {
	return "payments.getStarsRevenueAdsAccountUrl"
}
func NewMethodPaymentsGetStarsRevenueAdsAccountUrl_D1D7EFC5() *MethodPaymentsGetStarsRevenueAdsAccountUrl_D1D7EFC5 {
	return &MethodPaymentsGetStarsRevenueAdsAccountUrl_D1D7EFC5{}
}

type MethodPaymentsGetStarsRevenueStats_D91FFAD6 struct {
	FFlags1 uint32
	FDark2  bool
	FTon3   bool
	FPeer4  core.Value
}

func (*MethodPaymentsGetStarsRevenueStats_D91FFAD6) TLID() uint32 { return 0xd91ffad6 }
func (*MethodPaymentsGetStarsRevenueStats_D91FFAD6) TLName() string {
	return "payments.getStarsRevenueStats"
}
func NewMethodPaymentsGetStarsRevenueStats_D91FFAD6() *MethodPaymentsGetStarsRevenueStats_D91FFAD6 {
	return &MethodPaymentsGetStarsRevenueStats_D91FFAD6{}
}

type MethodPaymentsGetStarsRevenueWithdrawalUrl_2433DC92 struct {
	FFlags1    uint32
	FTon2      bool
	FPeer3     core.Value
	FAmount4   *int64
	FPassword5 core.Value
}

func (*MethodPaymentsGetStarsRevenueWithdrawalUrl_2433DC92) TLID() uint32 { return 0x2433dc92 }
func (*MethodPaymentsGetStarsRevenueWithdrawalUrl_2433DC92) TLName() string {
	return "payments.getStarsRevenueWithdrawalUrl"
}
func NewMethodPaymentsGetStarsRevenueWithdrawalUrl_2433DC92() *MethodPaymentsGetStarsRevenueWithdrawalUrl_2433DC92 {
	return &MethodPaymentsGetStarsRevenueWithdrawalUrl_2433DC92{}
}

type MethodPaymentsGetStarsStatus_4EA9B3BF struct {
	FFlags1 uint32
	FTon2   bool
	FPeer3  core.Value
}

func (*MethodPaymentsGetStarsStatus_4EA9B3BF) TLID() uint32   { return 0x4ea9b3bf }
func (*MethodPaymentsGetStarsStatus_4EA9B3BF) TLName() string { return "payments.getStarsStatus" }
func NewMethodPaymentsGetStarsStatus_4EA9B3BF() *MethodPaymentsGetStarsStatus_4EA9B3BF {
	return &MethodPaymentsGetStarsStatus_4EA9B3BF{}
}

type MethodPaymentsGetStarsSubscriptions_032512C5 struct {
	FFlags1          uint32
	FMissingBalance2 bool
	FPeer3           core.Value
	FOffset4         core.String
}

func (*MethodPaymentsGetStarsSubscriptions_032512C5) TLID() uint32 { return 0x032512c5 }
func (*MethodPaymentsGetStarsSubscriptions_032512C5) TLName() string {
	return "payments.getStarsSubscriptions"
}
func NewMethodPaymentsGetStarsSubscriptions_032512C5() *MethodPaymentsGetStarsSubscriptions_032512C5 {
	return &MethodPaymentsGetStarsSubscriptions_032512C5{}
}

type MethodPaymentsGetStarsTopupOptions_C00EC7D3 struct {
}

func (*MethodPaymentsGetStarsTopupOptions_C00EC7D3) TLID() uint32 { return 0xc00ec7d3 }
func (*MethodPaymentsGetStarsTopupOptions_C00EC7D3) TLName() string {
	return "payments.getStarsTopupOptions"
}
func NewMethodPaymentsGetStarsTopupOptions_C00EC7D3() *MethodPaymentsGetStarsTopupOptions_C00EC7D3 {
	return &MethodPaymentsGetStarsTopupOptions_C00EC7D3{}
}

type MethodPaymentsGetStarsTransactions_69DA4557 struct {
	FFlags1          uint32
	FInbound2        bool
	FOutbound3       bool
	FAscending4      bool
	FTon5            bool
	FSubscriptionId6 *core.String
	FPeer7           core.Value
	FOffset8         core.String
	FLimit9          int32
}

func (*MethodPaymentsGetStarsTransactions_69DA4557) TLID() uint32 { return 0x69da4557 }
func (*MethodPaymentsGetStarsTransactions_69DA4557) TLName() string {
	return "payments.getStarsTransactions"
}
func NewMethodPaymentsGetStarsTransactions_69DA4557() *MethodPaymentsGetStarsTransactions_69DA4557 {
	return &MethodPaymentsGetStarsTransactions_69DA4557{}
}

type MethodPaymentsGetStarsTransactionsByID_2DCA16B8 struct {
	FFlags1 uint32
	FTon2   bool
	FPeer3  core.Value
	FId4    []core.Value
}

func (*MethodPaymentsGetStarsTransactionsByID_2DCA16B8) TLID() uint32 { return 0x2dca16b8 }
func (*MethodPaymentsGetStarsTransactionsByID_2DCA16B8) TLName() string {
	return "payments.getStarsTransactionsByID"
}
func NewMethodPaymentsGetStarsTransactionsByID_2DCA16B8() *MethodPaymentsGetStarsTransactionsByID_2DCA16B8 {
	return &MethodPaymentsGetStarsTransactionsByID_2DCA16B8{}
}

type MethodPaymentsGetSuggestedStarRefBots_0D6B48F7 struct {
	FFlags1          uint32
	FOrderByRevenue2 bool
	FOrderByDate3    bool
	FPeer4           core.Value
	FOffset5         core.String
	FLimit6          int32
}

func (*MethodPaymentsGetSuggestedStarRefBots_0D6B48F7) TLID() uint32 { return 0x0d6b48f7 }
func (*MethodPaymentsGetSuggestedStarRefBots_0D6B48F7) TLName() string {
	return "payments.getSuggestedStarRefBots"
}
func NewMethodPaymentsGetSuggestedStarRefBots_0D6B48F7() *MethodPaymentsGetSuggestedStarRefBots_0D6B48F7 {
	return &MethodPaymentsGetSuggestedStarRefBots_0D6B48F7{}
}

type MethodPaymentsGetUniqueStarGift_A1974D72 struct {
	FSlug1 core.String
}

func (*MethodPaymentsGetUniqueStarGift_A1974D72) TLID() uint32   { return 0xa1974d72 }
func (*MethodPaymentsGetUniqueStarGift_A1974D72) TLName() string { return "payments.getUniqueStarGift" }
func NewMethodPaymentsGetUniqueStarGift_A1974D72() *MethodPaymentsGetUniqueStarGift_A1974D72 {
	return &MethodPaymentsGetUniqueStarGift_A1974D72{}
}

type MethodPaymentsGetUniqueStarGiftValueInfo_4365AF6B struct {
	FSlug1 core.String
}

func (*MethodPaymentsGetUniqueStarGiftValueInfo_4365AF6B) TLID() uint32 { return 0x4365af6b }
func (*MethodPaymentsGetUniqueStarGiftValueInfo_4365AF6B) TLName() string {
	return "payments.getUniqueStarGiftValueInfo"
}
func NewMethodPaymentsGetUniqueStarGiftValueInfo_4365AF6B() *MethodPaymentsGetUniqueStarGiftValueInfo_4365AF6B {
	return &MethodPaymentsGetUniqueStarGiftValueInfo_4365AF6B{}
}

type ConstructorPaymentsGiveawayInfo_4367DAA0 struct {
	FFlags1                 uint32
	FParticipating2         bool
	FPreparingResults3      bool
	FStartDate4             int32
	FJoinedTooEarlyDate5    *int32
	FAdminDisallowedChatId6 *int64
	FDisallowedCountry7     *core.String
}

func (*ConstructorPaymentsGiveawayInfo_4367DAA0) TLID() uint32                 { return 0x4367daa0 }
func (*ConstructorPaymentsGiveawayInfo_4367DAA0) TLName() string               { return "payments.giveawayInfo" }
func (*ConstructorPaymentsGiveawayInfo_4367DAA0) isBoxedPaymentsGiveawayInfo() {}
func NewConstructorPaymentsGiveawayInfo_4367DAA0() *ConstructorPaymentsGiveawayInfo_4367DAA0 {
	return &ConstructorPaymentsGiveawayInfo_4367DAA0{}
}

type ConstructorPaymentsGiveawayInfoResults_E175E66F struct {
	FFlags1          uint32
	FWinner2         bool
	FRefunded3       bool
	FStartDate4      int32
	FGiftCodeSlug5   *core.String
	FStarsPrize6     *int64
	FFinishDate7     int32
	FWinnersCount8   int32
	FActivatedCount9 *int32
}

func (*ConstructorPaymentsGiveawayInfoResults_E175E66F) TLID() uint32 { return 0xe175e66f }
func (*ConstructorPaymentsGiveawayInfoResults_E175E66F) TLName() string {
	return "payments.giveawayInfoResults"
}
func (*ConstructorPaymentsGiveawayInfoResults_E175E66F) isBoxedPaymentsGiveawayInfo() {}
func NewConstructorPaymentsGiveawayInfoResults_E175E66F() *ConstructorPaymentsGiveawayInfoResults_E175E66F {
	return &ConstructorPaymentsGiveawayInfoResults_E175E66F{}
}

type MethodPaymentsLaunchPrepaidGiveaway_5FF58F20 struct {
	FPeer1       core.Value
	FGiveawayId2 int64
	FPurpose3    core.Value
}

func (*MethodPaymentsLaunchPrepaidGiveaway_5FF58F20) TLID() uint32 { return 0x5ff58f20 }
func (*MethodPaymentsLaunchPrepaidGiveaway_5FF58F20) TLName() string {
	return "payments.launchPrepaidGiveaway"
}
func NewMethodPaymentsLaunchPrepaidGiveaway_5FF58F20() *MethodPaymentsLaunchPrepaidGiveaway_5FF58F20 {
	return &MethodPaymentsLaunchPrepaidGiveaway_5FF58F20{}
}

type ConstructorPaymentsPaymentForm_A0058751 struct {
	FFlags1              uint32
	FCanSaveCredentials2 bool
	FPasswordMissing3    bool
	FFormId4             int64
	FBotId5              int64
	FTitle6              core.String
	FDescription7        core.String
	FPhoto8              core.Value
	FInvoice9            core.Value
	FProviderId10        int64
	FUrl11               core.String
	FNativeProvider12    *core.String
	FNativeParams13      core.Value
	FAdditionalMethods14 *[]core.Value
	FSavedInfo15         core.Value
	FSavedCredentials16  *[]core.Value
	FUsers17             []core.Value
}

func (*ConstructorPaymentsPaymentForm_A0058751) TLID() uint32                { return 0xa0058751 }
func (*ConstructorPaymentsPaymentForm_A0058751) TLName() string              { return "payments.paymentForm" }
func (*ConstructorPaymentsPaymentForm_A0058751) isBoxedPaymentsPaymentForm() {}
func NewConstructorPaymentsPaymentForm_A0058751() *ConstructorPaymentsPaymentForm_A0058751 {
	return &ConstructorPaymentsPaymentForm_A0058751{}
}

type ConstructorPaymentsPaymentFormStarGift_B425CFE1 struct {
	FFormId1  int64
	FInvoice2 core.Value
}

func (*ConstructorPaymentsPaymentFormStarGift_B425CFE1) TLID() uint32 { return 0xb425cfe1 }
func (*ConstructorPaymentsPaymentFormStarGift_B425CFE1) TLName() string {
	return "payments.paymentFormStarGift"
}
func (*ConstructorPaymentsPaymentFormStarGift_B425CFE1) isBoxedPaymentsPaymentForm() {}
func NewConstructorPaymentsPaymentFormStarGift_B425CFE1() *ConstructorPaymentsPaymentFormStarGift_B425CFE1 {
	return &ConstructorPaymentsPaymentFormStarGift_B425CFE1{}
}

type ConstructorPaymentsPaymentFormStars_7BF6B15C struct {
	FFlags1       uint32
	FFormId2      int64
	FBotId3       int64
	FTitle4       core.String
	FDescription5 core.String
	FPhoto6       core.Value
	FInvoice7     core.Value
	FUsers8       []core.Value
}

func (*ConstructorPaymentsPaymentFormStars_7BF6B15C) TLID() uint32 { return 0x7bf6b15c }
func (*ConstructorPaymentsPaymentFormStars_7BF6B15C) TLName() string {
	return "payments.paymentFormStars"
}
func (*ConstructorPaymentsPaymentFormStars_7BF6B15C) isBoxedPaymentsPaymentForm() {}
func NewConstructorPaymentsPaymentFormStars_7BF6B15C() *ConstructorPaymentsPaymentFormStars_7BF6B15C {
	return &ConstructorPaymentsPaymentFormStars_7BF6B15C{}
}

type ConstructorPaymentsPaymentReceipt_70C4FE03 struct {
	FFlags1             uint32
	FDate2              int32
	FBotId3             int64
	FProviderId4        int64
	FTitle5             core.String
	FDescription6       core.String
	FPhoto7             core.Value
	FInvoice8           core.Value
	FInfo9              core.Value
	FShipping10         core.Value
	FTipAmount11        *int64
	FCurrency12         core.String
	FTotalAmount13      int64
	FCredentialsTitle14 core.String
	FUsers15            []core.Value
}

func (*ConstructorPaymentsPaymentReceipt_70C4FE03) TLID() uint32                   { return 0x70c4fe03 }
func (*ConstructorPaymentsPaymentReceipt_70C4FE03) TLName() string                 { return "payments.paymentReceipt" }
func (*ConstructorPaymentsPaymentReceipt_70C4FE03) isBoxedPaymentsPaymentReceipt() {}
func NewConstructorPaymentsPaymentReceipt_70C4FE03() *ConstructorPaymentsPaymentReceipt_70C4FE03 {
	return &ConstructorPaymentsPaymentReceipt_70C4FE03{}
}

type ConstructorPaymentsPaymentReceiptStars_DABBF83A struct {
	FFlags1          uint32
	FDate2           int32
	FBotId3          int64
	FTitle4          core.String
	FDescription5    core.String
	FPhoto6          core.Value
	FInvoice7        core.Value
	FCurrency8       core.String
	FTotalAmount9    int64
	FTransactionId10 core.String
	FUsers11         []core.Value
}

func (*ConstructorPaymentsPaymentReceiptStars_DABBF83A) TLID() uint32 { return 0xdabbf83a }
func (*ConstructorPaymentsPaymentReceiptStars_DABBF83A) TLName() string {
	return "payments.paymentReceiptStars"
}
func (*ConstructorPaymentsPaymentReceiptStars_DABBF83A) isBoxedPaymentsPaymentReceipt() {}
func NewConstructorPaymentsPaymentReceiptStars_DABBF83A() *ConstructorPaymentsPaymentReceiptStars_DABBF83A {
	return &ConstructorPaymentsPaymentReceiptStars_DABBF83A{}
}

type ConstructorPaymentsPaymentResult_4E5F810D struct {
	FUpdates1 core.Value
}

func (*ConstructorPaymentsPaymentResult_4E5F810D) TLID() uint32                  { return 0x4e5f810d }
func (*ConstructorPaymentsPaymentResult_4E5F810D) TLName() string                { return "payments.paymentResult" }
func (*ConstructorPaymentsPaymentResult_4E5F810D) isBoxedPaymentsPaymentResult() {}
func NewConstructorPaymentsPaymentResult_4E5F810D() *ConstructorPaymentsPaymentResult_4E5F810D {
	return &ConstructorPaymentsPaymentResult_4E5F810D{}
}

type ConstructorPaymentsPaymentVerificationNeeded_D8411139 struct {
	FUrl1 core.String
}

func (*ConstructorPaymentsPaymentVerificationNeeded_D8411139) TLID() uint32 { return 0xd8411139 }
func (*ConstructorPaymentsPaymentVerificationNeeded_D8411139) TLName() string {
	return "payments.paymentVerificationNeeded"
}
func (*ConstructorPaymentsPaymentVerificationNeeded_D8411139) isBoxedPaymentsPaymentResult() {}
func NewConstructorPaymentsPaymentVerificationNeeded_D8411139() *ConstructorPaymentsPaymentVerificationNeeded_D8411139 {
	return &ConstructorPaymentsPaymentVerificationNeeded_D8411139{}
}

type MethodPaymentsRefundStarsCharge_25AE8F4A struct {
	FUserId1   core.Value
	FChargeId2 core.String
}

func (*MethodPaymentsRefundStarsCharge_25AE8F4A) TLID() uint32   { return 0x25ae8f4a }
func (*MethodPaymentsRefundStarsCharge_25AE8F4A) TLName() string { return "payments.refundStarsCharge" }
func NewMethodPaymentsRefundStarsCharge_25AE8F4A() *MethodPaymentsRefundStarsCharge_25AE8F4A {
	return &MethodPaymentsRefundStarsCharge_25AE8F4A{}
}

type MethodPaymentsReorderStarGiftCollections_C32AF4CC struct {
	FPeer1  core.Value
	FOrder2 []int32
}

func (*MethodPaymentsReorderStarGiftCollections_C32AF4CC) TLID() uint32 { return 0xc32af4cc }
func (*MethodPaymentsReorderStarGiftCollections_C32AF4CC) TLName() string {
	return "payments.reorderStarGiftCollections"
}
func NewMethodPaymentsReorderStarGiftCollections_C32AF4CC() *MethodPaymentsReorderStarGiftCollections_C32AF4CC {
	return &MethodPaymentsReorderStarGiftCollections_C32AF4CC{}
}

type ConstructorPaymentsResaleStarGifts_947A12DF struct {
	FFlags1          uint32
	FCount2          int32
	FGifts3          []core.Value
	FNextOffset4     *core.String
	FAttributes5     *[]core.Value
	FAttributesHash6 *int64
	FChats7          []core.Value
	FCounters8       *[]core.Value
	FUsers9          []core.Value
}

func (*ConstructorPaymentsResaleStarGifts_947A12DF) TLID() uint32 { return 0x947a12df }
func (*ConstructorPaymentsResaleStarGifts_947A12DF) TLName() string {
	return "payments.resaleStarGifts"
}
func (*ConstructorPaymentsResaleStarGifts_947A12DF) isBoxedPaymentsResaleStarGifts() {}
func NewConstructorPaymentsResaleStarGifts_947A12DF() *ConstructorPaymentsResaleStarGifts_947A12DF {
	return &ConstructorPaymentsResaleStarGifts_947A12DF{}
}

type MethodPaymentsResolveStarGiftOffer_E9CE781C struct {
	FFlags1      uint32
	FDecline2    bool
	FOfferMsgId3 int32
}

func (*MethodPaymentsResolveStarGiftOffer_E9CE781C) TLID() uint32 { return 0xe9ce781c }
func (*MethodPaymentsResolveStarGiftOffer_E9CE781C) TLName() string {
	return "payments.resolveStarGiftOffer"
}
func NewMethodPaymentsResolveStarGiftOffer_E9CE781C() *MethodPaymentsResolveStarGiftOffer_E9CE781C {
	return &MethodPaymentsResolveStarGiftOffer_E9CE781C{}
}

type MethodPaymentsSaveStarGift_2A2A697C struct {
	FFlags1    uint32
	FUnsave2   bool
	FStargift3 core.Value
}

func (*MethodPaymentsSaveStarGift_2A2A697C) TLID() uint32   { return 0x2a2a697c }
func (*MethodPaymentsSaveStarGift_2A2A697C) TLName() string { return "payments.saveStarGift" }
func NewMethodPaymentsSaveStarGift_2A2A697C() *MethodPaymentsSaveStarGift_2A2A697C {
	return &MethodPaymentsSaveStarGift_2A2A697C{}
}

type ConstructorPaymentsSavedInfo_FB8FE43C struct {
	FFlags1               uint32
	FHasSavedCredentials2 bool
	FSavedInfo3           core.Value
}

func (*ConstructorPaymentsSavedInfo_FB8FE43C) TLID() uint32              { return 0xfb8fe43c }
func (*ConstructorPaymentsSavedInfo_FB8FE43C) TLName() string            { return "payments.savedInfo" }
func (*ConstructorPaymentsSavedInfo_FB8FE43C) isBoxedPaymentsSavedInfo() {}
func NewConstructorPaymentsSavedInfo_FB8FE43C() *ConstructorPaymentsSavedInfo_FB8FE43C {
	return &ConstructorPaymentsSavedInfo_FB8FE43C{}
}

type ConstructorPaymentsSavedStarGifts_95F389B1 struct {
	FFlags1                    uint32
	FCount2                    int32
	FChatNotificationsEnabled3 core.Value
	FGifts4                    []core.Value
	FNextOffset5               *core.String
	FChats6                    []core.Value
	FUsers7                    []core.Value
}

func (*ConstructorPaymentsSavedStarGifts_95F389B1) TLID() uint32                   { return 0x95f389b1 }
func (*ConstructorPaymentsSavedStarGifts_95F389B1) TLName() string                 { return "payments.savedStarGifts" }
func (*ConstructorPaymentsSavedStarGifts_95F389B1) isBoxedPaymentsSavedStarGifts() {}
func NewConstructorPaymentsSavedStarGifts_95F389B1() *ConstructorPaymentsSavedStarGifts_95F389B1 {
	return &ConstructorPaymentsSavedStarGifts_95F389B1{}
}

type MethodPaymentsSendPaymentForm_2D03522F struct {
	FFlags1            uint32
	FFormId2           int64
	FInvoice3          core.Value
	FRequestedInfoId4  *core.String
	FShippingOptionId5 *core.String
	FCredentials6      core.Value
	FTipAmount7        *int64
}

func (*MethodPaymentsSendPaymentForm_2D03522F) TLID() uint32   { return 0x2d03522f }
func (*MethodPaymentsSendPaymentForm_2D03522F) TLName() string { return "payments.sendPaymentForm" }
func NewMethodPaymentsSendPaymentForm_2D03522F() *MethodPaymentsSendPaymentForm_2D03522F {
	return &MethodPaymentsSendPaymentForm_2D03522F{}
}

type MethodPaymentsSendStarGiftOffer_8FB86B41 struct {
	FFlags1          uint32
	FPeer2           core.Value
	FSlug3           core.String
	FPrice4          core.Value
	FDuration5       int32
	FRandomId6       int64
	FAllowPaidStars7 *int64
}

func (*MethodPaymentsSendStarGiftOffer_8FB86B41) TLID() uint32   { return 0x8fb86b41 }
func (*MethodPaymentsSendStarGiftOffer_8FB86B41) TLName() string { return "payments.sendStarGiftOffer" }
func NewMethodPaymentsSendStarGiftOffer_8FB86B41() *MethodPaymentsSendStarGiftOffer_8FB86B41 {
	return &MethodPaymentsSendStarGiftOffer_8FB86B41{}
}

type MethodPaymentsSendStarsForm_7998C914 struct {
	FFormId1  int64
	FInvoice2 core.Value
}

func (*MethodPaymentsSendStarsForm_7998C914) TLID() uint32   { return 0x7998c914 }
func (*MethodPaymentsSendStarsForm_7998C914) TLName() string { return "payments.sendStarsForm" }
func NewMethodPaymentsSendStarsForm_7998C914() *MethodPaymentsSendStarsForm_7998C914 {
	return &MethodPaymentsSendStarsForm_7998C914{}
}

type ConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC struct {
	FAuctions1 []core.Value
	FUsers2    []core.Value
	FChats3    []core.Value
}

func (*ConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC) TLID() uint32 { return 0xaef6abbc }
func (*ConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC) TLName() string {
	return "payments.starGiftActiveAuctions"
}
func (*ConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC) isBoxedPaymentsStarGiftActiveAuctions() {}
func NewConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC() *ConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC {
	return &ConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC{}
}

type ConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0 struct {
}

func (*ConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0) TLID() uint32 {
	return 0xdb33dad0
}
func (*ConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0) TLName() string {
	return "payments.starGiftActiveAuctionsNotModified"
}
func (*ConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0) isBoxedPaymentsStarGiftActiveAuctions() {
}
func NewConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0() *ConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0 {
	return &ConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0{}
}

type ConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0 struct {
	FGifts1 []core.Value
	FUsers2 []core.Value
	FChats3 []core.Value
}

func (*ConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0) TLID() uint32 { return 0x7d5bd1f0 }
func (*ConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0) TLName() string {
	return "payments.starGiftAuctionAcquiredGifts"
}
func (*ConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0) isBoxedPaymentsStarGiftAuctionAcquiredGifts() {
}
func NewConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0() *ConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0 {
	return &ConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0{}
}

type ConstructorPaymentsStarGiftAuctionState_6B39F4EC struct {
	FGift1      core.Value
	FState2     core.Value
	FUserState3 core.Value
	FTimeout4   int32
	FUsers5     []core.Value
	FChats6     []core.Value
}

func (*ConstructorPaymentsStarGiftAuctionState_6B39F4EC) TLID() uint32 { return 0x6b39f4ec }
func (*ConstructorPaymentsStarGiftAuctionState_6B39F4EC) TLName() string {
	return "payments.starGiftAuctionState"
}
func (*ConstructorPaymentsStarGiftAuctionState_6B39F4EC) isBoxedPaymentsStarGiftAuctionState() {}
func NewConstructorPaymentsStarGiftAuctionState_6B39F4EC() *ConstructorPaymentsStarGiftAuctionState_6B39F4EC {
	return &ConstructorPaymentsStarGiftAuctionState_6B39F4EC{}
}

type ConstructorPaymentsStarGiftCollections_8A2932F3 struct {
	FCollections1 []core.Value
}

func (*ConstructorPaymentsStarGiftCollections_8A2932F3) TLID() uint32 { return 0x8a2932f3 }
func (*ConstructorPaymentsStarGiftCollections_8A2932F3) TLName() string {
	return "payments.starGiftCollections"
}
func (*ConstructorPaymentsStarGiftCollections_8A2932F3) isBoxedPaymentsStarGiftCollections() {}
func NewConstructorPaymentsStarGiftCollections_8A2932F3() *ConstructorPaymentsStarGiftCollections_8A2932F3 {
	return &ConstructorPaymentsStarGiftCollections_8A2932F3{}
}

type ConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17 struct {
}

func (*ConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17) TLID() uint32 { return 0xa0ba4f17 }
func (*ConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17) TLName() string {
	return "payments.starGiftCollectionsNotModified"
}
func (*ConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17) isBoxedPaymentsStarGiftCollections() {
}
func NewConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17() *ConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17 {
	return &ConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17{}
}

type ConstructorPaymentsStarGiftDepositPayload_725BB4EB struct {
	FNftAddress1 core.String
	FPayload2    core.Bytes
	FAmount3     int64
}

func (*ConstructorPaymentsStarGiftDepositPayload_725BB4EB) TLID() uint32 { return 0x725bb4eb }
func (*ConstructorPaymentsStarGiftDepositPayload_725BB4EB) TLName() string {
	return "payments.starGiftDepositPayload"
}
func (*ConstructorPaymentsStarGiftDepositPayload_725BB4EB) isBoxedPaymentsStarGiftDepositPayload() {}
func NewConstructorPaymentsStarGiftDepositPayload_725BB4EB() *ConstructorPaymentsStarGiftDepositPayload_725BB4EB {
	return &ConstructorPaymentsStarGiftDepositPayload_725BB4EB{}
}

type ConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F struct {
	FAttributes1 []core.Value
}

func (*ConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F) TLID() uint32 { return 0x46c6e36f }
func (*ConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F) TLName() string {
	return "payments.starGiftUpgradeAttributes"
}
func (*ConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F) isBoxedPaymentsStarGiftUpgradeAttributes() {
}
func NewConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F() *ConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F {
	return &ConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F{}
}

type ConstructorPaymentsStarGiftUpgradePreview_3DE1DFED struct {
	FSampleAttributes1 []core.Value
	FPrices2           []core.Value
	FNextPrices3       []core.Value
}

func (*ConstructorPaymentsStarGiftUpgradePreview_3DE1DFED) TLID() uint32 { return 0x3de1dfed }
func (*ConstructorPaymentsStarGiftUpgradePreview_3DE1DFED) TLName() string {
	return "payments.starGiftUpgradePreview"
}
func (*ConstructorPaymentsStarGiftUpgradePreview_3DE1DFED) isBoxedPaymentsStarGiftUpgradePreview() {}
func NewConstructorPaymentsStarGiftUpgradePreview_3DE1DFED() *ConstructorPaymentsStarGiftUpgradePreview_3DE1DFED {
	return &ConstructorPaymentsStarGiftUpgradePreview_3DE1DFED{}
}

type ConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C struct {
	FUrl1 core.String
}

func (*ConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C) TLID() uint32 { return 0x84aa3a9c }
func (*ConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C) TLName() string {
	return "payments.starGiftWithdrawalUrl"
}
func (*ConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C) isBoxedPaymentsStarGiftWithdrawalUrl() {}
func NewConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C() *ConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C {
	return &ConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C{}
}

type ConstructorPaymentsStarGifts_2ED82995 struct {
	FHash1  int32
	FGifts2 []core.Value
	FChats3 []core.Value
	FUsers4 []core.Value
}

func (*ConstructorPaymentsStarGifts_2ED82995) TLID() uint32              { return 0x2ed82995 }
func (*ConstructorPaymentsStarGifts_2ED82995) TLName() string            { return "payments.starGifts" }
func (*ConstructorPaymentsStarGifts_2ED82995) isBoxedPaymentsStarGifts() {}
func NewConstructorPaymentsStarGifts_2ED82995() *ConstructorPaymentsStarGifts_2ED82995 {
	return &ConstructorPaymentsStarGifts_2ED82995{}
}

type ConstructorPaymentsStarGiftsNotModified_A388A368 struct {
}

func (*ConstructorPaymentsStarGiftsNotModified_A388A368) TLID() uint32 { return 0xa388a368 }
func (*ConstructorPaymentsStarGiftsNotModified_A388A368) TLName() string {
	return "payments.starGiftsNotModified"
}
func (*ConstructorPaymentsStarGiftsNotModified_A388A368) isBoxedPaymentsStarGifts() {}
func NewConstructorPaymentsStarGiftsNotModified_A388A368() *ConstructorPaymentsStarGiftsNotModified_A388A368 {
	return &ConstructorPaymentsStarGiftsNotModified_A388A368{}
}

type ConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21 struct {
	FUrl1 core.String
}

func (*ConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21) TLID() uint32 { return 0x394e7f21 }
func (*ConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21) TLName() string {
	return "payments.starsRevenueAdsAccountUrl"
}
func (*ConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21) isBoxedPaymentsStarsRevenueAdsAccountUrl() {
}
func NewConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21() *ConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21 {
	return &ConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21{}
}

type ConstructorPaymentsStarsRevenueStats_6C207376 struct {
	FFlags1         uint32
	FTopHoursGraph2 core.Value
	FRevenueGraph3  core.Value
	FStatus4        core.Value
	FUsdRate5       float64
}

func (*ConstructorPaymentsStarsRevenueStats_6C207376) TLID() uint32 { return 0x6c207376 }
func (*ConstructorPaymentsStarsRevenueStats_6C207376) TLName() string {
	return "payments.starsRevenueStats"
}
func (*ConstructorPaymentsStarsRevenueStats_6C207376) isBoxedPaymentsStarsRevenueStats() {}
func NewConstructorPaymentsStarsRevenueStats_6C207376() *ConstructorPaymentsStarsRevenueStats_6C207376 {
	return &ConstructorPaymentsStarsRevenueStats_6C207376{}
}

type ConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7 struct {
	FUrl1 core.String
}

func (*ConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7) TLID() uint32 { return 0x1dab80b7 }
func (*ConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7) TLName() string {
	return "payments.starsRevenueWithdrawalUrl"
}
func (*ConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7) isBoxedPaymentsStarsRevenueWithdrawalUrl() {
}
func NewConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7() *ConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7 {
	return &ConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7{}
}

type ConstructorPaymentsStarsStatus_6C9CE8ED struct {
	FFlags1                       uint32
	FBalance2                     core.Value
	FSubscriptions3               *[]core.Value
	FSubscriptionsNextOffset4     *core.String
	FSubscriptionsMissingBalance5 *int64
	FHistory6                     *[]core.Value
	FNextOffset7                  *core.String
	FChats8                       []core.Value
	FUsers9                       []core.Value
}

func (*ConstructorPaymentsStarsStatus_6C9CE8ED) TLID() uint32                { return 0x6c9ce8ed }
func (*ConstructorPaymentsStarsStatus_6C9CE8ED) TLName() string              { return "payments.starsStatus" }
func (*ConstructorPaymentsStarsStatus_6C9CE8ED) isBoxedPaymentsStarsStatus() {}
func NewConstructorPaymentsStarsStatus_6C9CE8ED() *ConstructorPaymentsStarsStatus_6C9CE8ED {
	return &ConstructorPaymentsStarsStatus_6C9CE8ED{}
}

type ConstructorPaymentsSuggestedStarRefBots_B4D5D859 struct {
	FFlags1         uint32
	FCount2         int32
	FSuggestedBots3 []core.Value
	FUsers4         []core.Value
	FNextOffset5    *core.String
}

func (*ConstructorPaymentsSuggestedStarRefBots_B4D5D859) TLID() uint32 { return 0xb4d5d859 }
func (*ConstructorPaymentsSuggestedStarRefBots_B4D5D859) TLName() string {
	return "payments.suggestedStarRefBots"
}
func (*ConstructorPaymentsSuggestedStarRefBots_B4D5D859) isBoxedPaymentsSuggestedStarRefBots() {}
func NewConstructorPaymentsSuggestedStarRefBots_B4D5D859() *ConstructorPaymentsSuggestedStarRefBots_B4D5D859 {
	return &ConstructorPaymentsSuggestedStarRefBots_B4D5D859{}
}

type MethodPaymentsToggleChatStarGiftNotifications_60EAEFA1 struct {
	FFlags1   uint32
	FEnabled2 bool
	FPeer3    core.Value
}

func (*MethodPaymentsToggleChatStarGiftNotifications_60EAEFA1) TLID() uint32 { return 0x60eaefa1 }
func (*MethodPaymentsToggleChatStarGiftNotifications_60EAEFA1) TLName() string {
	return "payments.toggleChatStarGiftNotifications"
}
func NewMethodPaymentsToggleChatStarGiftNotifications_60EAEFA1() *MethodPaymentsToggleChatStarGiftNotifications_60EAEFA1 {
	return &MethodPaymentsToggleChatStarGiftNotifications_60EAEFA1{}
}

type MethodPaymentsToggleStarGiftsPinnedToTop_1513E7B0 struct {
	FPeer1     core.Value
	FStargift2 []core.Value
}

func (*MethodPaymentsToggleStarGiftsPinnedToTop_1513E7B0) TLID() uint32 { return 0x1513e7b0 }
func (*MethodPaymentsToggleStarGiftsPinnedToTop_1513E7B0) TLName() string {
	return "payments.toggleStarGiftsPinnedToTop"
}
func NewMethodPaymentsToggleStarGiftsPinnedToTop_1513E7B0() *MethodPaymentsToggleStarGiftsPinnedToTop_1513E7B0 {
	return &MethodPaymentsToggleStarGiftsPinnedToTop_1513E7B0{}
}

type MethodPaymentsTransferStarGift_7F18176A struct {
	FStargift1 core.Value
	FToId2     core.Value
}

func (*MethodPaymentsTransferStarGift_7F18176A) TLID() uint32   { return 0x7f18176a }
func (*MethodPaymentsTransferStarGift_7F18176A) TLName() string { return "payments.transferStarGift" }
func NewMethodPaymentsTransferStarGift_7F18176A() *MethodPaymentsTransferStarGift_7F18176A {
	return &MethodPaymentsTransferStarGift_7F18176A{}
}

type ConstructorPaymentsUniqueStarGift_416C56E8 struct {
	FGift1  core.Value
	FChats2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorPaymentsUniqueStarGift_416C56E8) TLID() uint32                   { return 0x416c56e8 }
func (*ConstructorPaymentsUniqueStarGift_416C56E8) TLName() string                 { return "payments.uniqueStarGift" }
func (*ConstructorPaymentsUniqueStarGift_416C56E8) isBoxedPaymentsUniqueStarGift() {}
func NewConstructorPaymentsUniqueStarGift_416C56E8() *ConstructorPaymentsUniqueStarGift_416C56E8 {
	return &ConstructorPaymentsUniqueStarGift_416C56E8{}
}

type ConstructorPaymentsUniqueStarGiftValueInfo_512FE446 struct {
	FFlags1                uint32
	FLastSaleOnFragment2   bool
	FValueIsAverage3       bool
	FCurrency4             core.String
	FValue5                int64
	FInitialSaleDate6      int32
	FInitialSaleStars7     int64
	FInitialSalePrice8     int64
	FLastSaleDate9         *int32
	FLastSalePrice10       *int64
	FFloorPrice11          *int64
	FAveragePrice12        *int64
	FListedCount13         *int32
	FFragmentListedCount14 *int32
	FFragmentListedUrl15   *core.String
}

func (*ConstructorPaymentsUniqueStarGiftValueInfo_512FE446) TLID() uint32 { return 0x512fe446 }
func (*ConstructorPaymentsUniqueStarGiftValueInfo_512FE446) TLName() string {
	return "payments.uniqueStarGiftValueInfo"
}
func (*ConstructorPaymentsUniqueStarGiftValueInfo_512FE446) isBoxedPaymentsUniqueStarGiftValueInfo() {
}
func NewConstructorPaymentsUniqueStarGiftValueInfo_512FE446() *ConstructorPaymentsUniqueStarGiftValueInfo_512FE446 {
	return &ConstructorPaymentsUniqueStarGiftValueInfo_512FE446{}
}

type MethodPaymentsUpdateStarGiftCollection_4FDDBEE7 struct {
	FFlags1          uint32
	FPeer2           core.Value
	FCollectionId3   int32
	FTitle4          *core.String
	FDeleteStargift5 *[]core.Value
	FAddStargift6    *[]core.Value
	FOrder7          *[]core.Value
}

func (*MethodPaymentsUpdateStarGiftCollection_4FDDBEE7) TLID() uint32 { return 0x4fddbee7 }
func (*MethodPaymentsUpdateStarGiftCollection_4FDDBEE7) TLName() string {
	return "payments.updateStarGiftCollection"
}
func NewMethodPaymentsUpdateStarGiftCollection_4FDDBEE7() *MethodPaymentsUpdateStarGiftCollection_4FDDBEE7 {
	return &MethodPaymentsUpdateStarGiftCollection_4FDDBEE7{}
}

type MethodPaymentsUpdateStarGiftPrice_EDBE6CCB struct {
	FStargift1     core.Value
	FResellAmount2 core.Value
}

func (*MethodPaymentsUpdateStarGiftPrice_EDBE6CCB) TLID() uint32 { return 0xedbe6ccb }
func (*MethodPaymentsUpdateStarGiftPrice_EDBE6CCB) TLName() string {
	return "payments.updateStarGiftPrice"
}
func NewMethodPaymentsUpdateStarGiftPrice_EDBE6CCB() *MethodPaymentsUpdateStarGiftPrice_EDBE6CCB {
	return &MethodPaymentsUpdateStarGiftPrice_EDBE6CCB{}
}

type MethodPaymentsUpgradeStarGift_AED6E4F5 struct {
	FFlags1               uint32
	FKeepOriginalDetails2 bool
	FStargift3            core.Value
}

func (*MethodPaymentsUpgradeStarGift_AED6E4F5) TLID() uint32   { return 0xaed6e4f5 }
func (*MethodPaymentsUpgradeStarGift_AED6E4F5) TLName() string { return "payments.upgradeStarGift" }
func NewMethodPaymentsUpgradeStarGift_AED6E4F5() *MethodPaymentsUpgradeStarGift_AED6E4F5 {
	return &MethodPaymentsUpgradeStarGift_AED6E4F5{}
}

type MethodPaymentsValidateRequestedInfo_B6C8F12B struct {
	FFlags1   uint32
	FSave2    bool
	FInvoice3 core.Value
	FInfo4    core.Value
}

func (*MethodPaymentsValidateRequestedInfo_B6C8F12B) TLID() uint32 { return 0xb6c8f12b }
func (*MethodPaymentsValidateRequestedInfo_B6C8F12B) TLName() string {
	return "payments.validateRequestedInfo"
}
func NewMethodPaymentsValidateRequestedInfo_B6C8F12B() *MethodPaymentsValidateRequestedInfo_B6C8F12B {
	return &MethodPaymentsValidateRequestedInfo_B6C8F12B{}
}

type ConstructorPaymentsValidatedRequestedInfo_D1451883 struct {
	FFlags1           uint32
	FId2              *core.String
	FShippingOptions3 *[]core.Value
}

func (*ConstructorPaymentsValidatedRequestedInfo_D1451883) TLID() uint32 { return 0xd1451883 }
func (*ConstructorPaymentsValidatedRequestedInfo_D1451883) TLName() string {
	return "payments.validatedRequestedInfo"
}
func (*ConstructorPaymentsValidatedRequestedInfo_D1451883) isBoxedPaymentsValidatedRequestedInfo() {}
func NewConstructorPaymentsValidatedRequestedInfo_D1451883() *ConstructorPaymentsValidatedRequestedInfo_D1451883 {
	return &ConstructorPaymentsValidatedRequestedInfo_D1451883{}
}

type MethodPaymentsWithdrawStarGift_EC2030AE struct {
	FFlags1         uint32
	FKeepOnProfile2 bool
	FStargift3      core.Value
	FTmpPassword4   core.Bytes
}

func (*MethodPaymentsWithdrawStarGift_EC2030AE) TLID() uint32   { return 0xec2030ae }
func (*MethodPaymentsWithdrawStarGift_EC2030AE) TLName() string { return "payments.withdrawStarGift" }
func NewMethodPaymentsWithdrawStarGift_EC2030AE() *MethodPaymentsWithdrawStarGift_EC2030AE {
	return &MethodPaymentsWithdrawStarGift_EC2030AE{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "payments.applyGiftCode", Constructor: 0xf6e26854, Result: "Updates", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsApplyGiftCode_F6E26854{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.assignAppStoreTransaction", Constructor: 0x80ed747d, Result: "Updates", Function: true, Fields: []core.Field{{Name: "receipt", Type: "bytes", Flag: -1, Index: 0}, {Name: "purpose", Type: "InputStorePaymentPurpose", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsAssignAppStoreTransaction_80ED747D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.assignPlayMarketTransaction", Constructor: 0xdffd50d3, Result: "Updates", Function: true, Fields: []core.Field{{Name: "receipt", Type: "DataJSON", Flag: -1, Index: 0}, {Name: "purpose", Type: "InputStorePaymentPurpose", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsAssignPlayMarketTransaction_DFFD50D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.bankCardData", Constructor: 0x3e24e573, Result: "payments.BankCardData", Function: false, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}, {Name: "open_urls", Type: "Vector<BankCardOpenUrl>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPaymentsBankCardData_3E24E573{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.botCancelStarsSubscription", Constructor: 0x6dfa0622, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "restore", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 2}, {Name: "charge_id", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsBotCancelStarsSubscription_6DFA0622{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.canPurchaseStore", Constructor: 0x4fdc5ea7, Result: "Bool", Function: true, Fields: []core.Field{{Name: "purpose", Type: "InputStorePaymentPurpose", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsCanPurchaseStore_4FDC5EA7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.changeStarsSubscription", Constructor: 0xc7770878, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "subscription_id", Type: "string", Flag: -1, Index: 2}, {Name: "canceled", Type: "flags.0?Bool", Flag: 0, Index: 3}}}, func() core.Value { return &MethodPaymentsChangeStarsSubscription_C7770878{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.checkCanSendGift", Constructor: 0xc0c4edc9, Result: "payments.CheckCanSendGiftResult", Function: true, Fields: []core.Field{{Name: "gift_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsCheckCanSendGift_C0C4EDC9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.checkCanSendGiftResultFail", Constructor: 0xd5e58274, Result: "payments.CheckCanSendGiftResult", Function: false, Fields: []core.Field{{Name: "reason", Type: "TextWithEntities", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsCheckCanSendGiftResultFail_D5E58274{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.checkCanSendGiftResultOk", Constructor: 0x374fa7ad, Result: "payments.CheckCanSendGiftResult", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPaymentsCheckCanSendGiftResultOk_374FA7AD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.checkGiftCode", Constructor: 0x8e51b4c1, Result: "payments.CheckedGiftCode", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsCheckGiftCode_8E51B4C1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.checkedGiftCode", Constructor: 0xeb983f8f, Result: "payments.CheckedGiftCode", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "via_giveaway", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "from_id", Type: "flags.4?Peer", Flag: 4, Index: 2}, {Name: "giveaway_msg_id", Type: "flags.3?int", Flag: 3, Index: 3}, {Name: "to_id", Type: "flags.0?long", Flag: 0, Index: 4}, {Name: "date", Type: "int", Flag: -1, Index: 5}, {Name: "days", Type: "int", Flag: -1, Index: 6}, {Name: "used_date", Type: "flags.1?int", Flag: 1, Index: 7}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 8}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 9}}}, func() core.Value { return &ConstructorPaymentsCheckedGiftCode_EB983F8F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.clearSavedInfo", Constructor: 0xd83d70c1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "credentials", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "info", Type: "flags.1?true", Flag: 1, Index: 2}}}, func() core.Value { return &MethodPaymentsClearSavedInfo_D83D70C1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.connectStarRefBot", Constructor: 0x7ed5348a, Result: "payments.ConnectedStarRefBots", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsConnectStarRefBot_7ED5348A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.connectedStarRefBots", Constructor: 0x98d5ea1d, Result: "payments.ConnectedStarRefBots", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "connected_bots", Type: "Vector<ConnectedBotStarRef>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPaymentsConnectedStarRefBots_98D5EA1D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.convertStarGift", Constructor: 0x74bf076b, Result: "Bool", Function: true, Fields: []core.Field{{Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsConvertStarGift_74BF076B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.craftStarGift", Constructor: 0xb0f9684f, Result: "Updates", Function: true, Fields: []core.Field{{Name: "stargift", Type: "Vector<InputSavedStarGift>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsCraftStarGift_B0F9684F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.createOnrampSession", Constructor: 0xa2197cf6, Result: "OnrampSession", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "provider", Type: "string", Flag: -1, Index: 1}, {Name: "crypto_currency", Type: "string", Flag: -1, Index: 2}, {Name: "address", Type: "string", Flag: -1, Index: 3}, {Name: "payment_method", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "base_currency", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "base_amount", Type: "flags.2?string", Flag: 2, Index: 6}, {Name: "memo", Type: "flags.3?string", Flag: 3, Index: 7}, {Name: "theme", Type: "flags.4?string", Flag: 4, Index: 8}, {Name: "success_return_url", Type: "flags.5?string", Flag: 5, Index: 9}, {Name: "fail_return_url", Type: "flags.6?string", Flag: 6, Index: 10}, {Name: "crypto_amount", Type: "flags.7?string", Flag: 7, Index: 11}}}, func() core.Value { return &MethodPaymentsCreateOnrampSession_A2197CF6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.createStarGiftCollection", Constructor: 0x1f4a0e87, Result: "StarGiftCollection", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}, {Name: "stargift", Type: "Vector<InputSavedStarGift>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsCreateStarGiftCollection_1F4A0E87{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.currencyRates", Constructor: 0xbbcce4c2, Result: "payments.CurrencyRates", Function: false, Fields: []core.Field{{Name: "rates", Type: "Vector<CurrencyRate>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsCurrencyRates_BBCCE4C2{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.deleteStarGift", Constructor: 0x3cdaf8aa, Result: "Bool", Function: true, Fields: []core.Field{{Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsDeleteStarGift_3CDAF8AA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.deleteStarGiftCollection", Constructor: 0xad5648e8, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "collection_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsDeleteStarGiftCollection_AD5648E8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.depositStarGift", Constructor: 0xc0a2ea9f, Result: "payments.StarGiftDepositPayload", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "hide_sender", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "slug", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsDepositStarGift_C0A2EA9F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.displayStarGift", Constructor: 0x4aa5f0fe, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}, {Name: "slug", Type: "string", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsDisplayStarGift_4AA5F0FE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.editConnectedStarRefBot", Constructor: 0xe4fca4a3, Result: "payments.ConnectedStarRefBots", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "revoked", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "link", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsEditConnectedStarRefBot_E4FCA4A3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.exportInvoice", Constructor: 0x0f91b065, Result: "payments.ExportedInvoice", Function: true, Fields: []core.Field{{Name: "invoice_media", Type: "InputMedia", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsExportInvoice_0F91B065{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.exportedInvoice", Constructor: 0xaed0cbd9, Result: "payments.ExportedInvoice", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsExportedInvoice_AED0CBD9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.fulfillStarsSubscription", Constructor: 0xcc5bebb3, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "subscription_id", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsFulfillStarsSubscription_CC5BEBB3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getBankCardData", Constructor: 0x2e79d779, Result: "payments.BankCardData", Function: true, Fields: []core.Field{{Name: "number", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetBankCardData_2E79D779{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getConnectedStarRefBot", Constructor: 0xb7d998f0, Result: "payments.ConnectedStarRefBots", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "bot", Type: "InputUser", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsGetConnectedStarRefBot_B7D998F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getConnectedStarRefBots", Constructor: 0x5869a553, Result: "payments.ConnectedStarRefBots", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "offset_date", Type: "flags.2?int", Flag: 2, Index: 2}, {Name: "offset_link", Type: "flags.2?string", Flag: 2, Index: 3}, {Name: "limit", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodPaymentsGetConnectedStarRefBots_5869A553{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getCraftStarGifts", Constructor: 0xfd05dd00, Result: "payments.SavedStarGifts", Function: true, Fields: []core.Field{{Name: "gift_id", Type: "long", Flag: -1, Index: 0}, {Name: "offset", Type: "string", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsGetCraftStarGifts_FD05DD00{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getCurrencyRates", Constructor: 0xd35983e8, Result: "payments.CurrencyRates", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodPaymentsGetCurrencyRates_D35983E8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getGiveawayInfo", Constructor: 0xf4239425, Result: "payments.GiveawayInfo", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsGetGiveawayInfo_F4239425{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getOnrampAvailability", Constructor: 0x2ec29951, Result: "OnrampAvailability", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "provider", Type: "string", Flag: -1, Index: 1}, {Name: "crypto_currency", Type: "string", Flag: -1, Index: 2}, {Name: "base_currency", Type: "flags.0?string", Flag: 0, Index: 3}}}, func() core.Value { return &MethodPaymentsGetOnrampAvailability_2EC29951{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getOnrampBaseCurrencies", Constructor: 0x1c8bedf3, Result: "Vector<string>", Function: true, Fields: []core.Field{{Name: "provider", Type: "string", Flag: -1, Index: 0}, {Name: "crypto_currency", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsGetOnrampBaseCurrencies_1C8BEDF3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getOnrampLimits", Constructor: 0x80e851fd, Result: "OnrampLimits", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "provider", Type: "string", Flag: -1, Index: 1}, {Name: "crypto_currency", Type: "string", Flag: -1, Index: 2}, {Name: "base_currency", Type: "string", Flag: -1, Index: 3}, {Name: "payment_method", Type: "flags.0?string", Flag: 0, Index: 4}}}, func() core.Value { return &MethodPaymentsGetOnrampLimits_80E851FD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getOnrampProviders", Constructor: 0x3f3e00dc, Result: "Vector<OnrampProviderInfo>", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "crypto_currency", Type: "flags.0?string", Flag: 0, Index: 1}}}, func() core.Value { return &MethodPaymentsGetOnrampProviders_3F3E00DC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getOnrampQuote", Constructor: 0xe06645fa, Result: "OnrampQuote", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "provider", Type: "string", Flag: -1, Index: 1}, {Name: "crypto_currency", Type: "string", Flag: -1, Index: 2}, {Name: "base_currency", Type: "string", Flag: -1, Index: 3}, {Name: "base_amount", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "crypto_amount", Type: "flags.1?string", Flag: 1, Index: 5}, {Name: "payment_method", Type: "flags.2?string", Flag: 2, Index: 6}}}, func() core.Value { return &MethodPaymentsGetOnrampQuote_E06645FA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getPaymentForm", Constructor: 0x37148dbb, Result: "payments.PaymentForm", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "invoice", Type: "InputInvoice", Flag: -1, Index: 1}, {Name: "theme_params", Type: "flags.0?DataJSON", Flag: 0, Index: 2}}}, func() core.Value { return &MethodPaymentsGetPaymentForm_37148DBB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getPaymentReceipt", Constructor: 0x2478d1cc, Result: "payments.PaymentReceipt", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "msg_id", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsGetPaymentReceipt_2478D1CC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getPremiumGiftCodeOptions", Constructor: 0x2757ba54, Result: "Vector<PremiumGiftCodeOption>", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "boost_peer", Type: "flags.0?InputPeer", Flag: 0, Index: 1}}}, func() core.Value { return &MethodPaymentsGetPremiumGiftCodeOptions_2757BA54{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getResaleStarGifts", Constructor: 0x7a5fa236, Result: "payments.ResaleStarGifts", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "sort_by_price", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "sort_by_num", Type: "flags.2?true", Flag: 2, Index: 2}, {Name: "for_craft", Type: "flags.4?true", Flag: 4, Index: 3}, {Name: "stars_only", Type: "flags.5?true", Flag: 5, Index: 4}, {Name: "attributes_hash", Type: "flags.0?long", Flag: 0, Index: 5}, {Name: "gift_id", Type: "long", Flag: -1, Index: 6}, {Name: "attributes", Type: "flags.3?Vector<StarGiftAttributeId>", Flag: 3, Index: 7}, {Name: "offset", Type: "string", Flag: -1, Index: 8}, {Name: "limit", Type: "int", Flag: -1, Index: 9}}}, func() core.Value { return &MethodPaymentsGetResaleStarGifts_7A5FA236{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getSavedInfo", Constructor: 0x227d824b, Result: "payments.SavedInfo", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodPaymentsGetSavedInfo_227D824B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getSavedStarGift", Constructor: 0xb455a106, Result: "payments.SavedStarGifts", Function: true, Fields: []core.Field{{Name: "stargift", Type: "Vector<InputSavedStarGift>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetSavedStarGift_B455A106{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getSavedStarGifts", Constructor: 0xa319e569, Result: "payments.SavedStarGifts", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "exclude_unsaved", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "exclude_saved", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "exclude_unlimited", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "exclude_unique", Type: "flags.4?true", Flag: 4, Index: 4}, {Name: "sort_by_value", Type: "flags.5?true", Flag: 5, Index: 5}, {Name: "exclude_upgradable", Type: "flags.7?true", Flag: 7, Index: 6}, {Name: "exclude_unupgradable", Type: "flags.8?true", Flag: 8, Index: 7}, {Name: "peer_color_available", Type: "flags.9?true", Flag: 9, Index: 8}, {Name: "exclude_hosted", Type: "flags.10?true", Flag: 10, Index: 9}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 10}, {Name: "collection_id", Type: "flags.6?int", Flag: 6, Index: 11}, {Name: "offset", Type: "string", Flag: -1, Index: 12}, {Name: "limit", Type: "int", Flag: -1, Index: 13}}}, func() core.Value { return &MethodPaymentsGetSavedStarGifts_A319E569{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGiftActiveAuctions", Constructor: 0xa5d0514d, Result: "payments.StarGiftActiveAuctions", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetStarGiftActiveAuctions_A5D0514D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGiftAuctionAcquiredGifts", Constructor: 0x6ba2cbec, Result: "payments.StarGiftAuctionAcquiredGifts", Function: true, Fields: []core.Field{{Name: "gift_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetStarGiftAuctionAcquiredGifts_6BA2CBEC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGiftAuctionState", Constructor: 0x5c9ff4d6, Result: "payments.StarGiftAuctionState", Function: true, Fields: []core.Field{{Name: "auction", Type: "InputStarGiftAuction", Flag: -1, Index: 0}, {Name: "version", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsGetStarGiftAuctionState_5C9FF4D6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGiftCollections", Constructor: 0x981b91dd, Result: "payments.StarGiftCollections", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "hash", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsGetStarGiftCollections_981B91DD{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGiftUpgradeAttributes", Constructor: 0x6d038b58, Result: "payments.StarGiftUpgradeAttributes", Function: true, Fields: []core.Field{{Name: "gift_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetStarGiftUpgradeAttributes_6D038B58{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGiftUpgradePreview", Constructor: 0x9c9abcb1, Result: "payments.StarGiftUpgradePreview", Function: true, Fields: []core.Field{{Name: "gift_id", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetStarGiftUpgradePreview_9C9ABCB1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGiftWithdrawalUrl", Constructor: 0xc8ca817b, Result: "payments.StarGiftWithdrawalUrl", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 1}, {Name: "tmp_password", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsGetStarGiftWithdrawalUrl_C8CA817B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarGifts", Constructor: 0xc4563590, Result: "payments.StarGifts", Function: true, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetStarGifts_C4563590{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsGiftOptions", Constructor: 0xd3c96bc8, Result: "Vector<StarsGiftOption>", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "user_id", Type: "flags.0?InputUser", Flag: 0, Index: 1}}}, func() core.Value { return &MethodPaymentsGetStarsGiftOptions_D3C96BC8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsGiveawayOptions", Constructor: 0xbd1efd3e, Result: "Vector<StarsGiveawayOption>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodPaymentsGetStarsGiveawayOptions_BD1EFD3E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsRevenueAdsAccountUrl", Constructor: 0xd1d7efc5, Result: "payments.StarsRevenueAdsAccountUrl", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetStarsRevenueAdsAccountUrl_D1D7EFC5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsRevenueStats", Constructor: 0xd91ffad6, Result: "payments.StarsRevenueStats", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "dark", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "ton", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsGetStarsRevenueStats_D91FFAD6{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsRevenueWithdrawalUrl", Constructor: 0x2433dc92, Result: "payments.StarsRevenueWithdrawalUrl", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "ton", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "amount", Type: "flags.1?long", Flag: 1, Index: 3}, {Name: "password", Type: "InputCheckPasswordSRP", Flag: -1, Index: 4}}}, func() core.Value { return &MethodPaymentsGetStarsRevenueWithdrawalUrl_2433DC92{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsStatus", Constructor: 0x4ea9b3bf, Result: "payments.StarsStatus", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "ton", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsGetStarsStatus_4EA9B3BF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsSubscriptions", Constructor: 0x032512c5, Result: "payments.StarsStatus", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "missing_balance", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "offset", Type: "string", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsGetStarsSubscriptions_032512C5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsTopupOptions", Constructor: 0xc00ec7d3, Result: "Vector<StarsTopupOption>", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodPaymentsGetStarsTopupOptions_C00EC7D3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsTransactions", Constructor: 0x69da4557, Result: "payments.StarsStatus", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "inbound", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "outbound", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "ascending", Type: "flags.2?true", Flag: 2, Index: 3}, {Name: "ton", Type: "flags.4?true", Flag: 4, Index: 4}, {Name: "subscription_id", Type: "flags.3?string", Flag: 3, Index: 5}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 6}, {Name: "offset", Type: "string", Flag: -1, Index: 7}, {Name: "limit", Type: "int", Flag: -1, Index: 8}}}, func() core.Value { return &MethodPaymentsGetStarsTransactions_69DA4557{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getStarsTransactionsByID", Constructor: 0x2dca16b8, Result: "payments.StarsStatus", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "ton", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "id", Type: "Vector<InputStarsTransaction>", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsGetStarsTransactionsByID_2DCA16B8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getSuggestedStarRefBots", Constructor: 0x0d6b48f7, Result: "payments.SuggestedStarRefBots", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "order_by_revenue", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "order_by_date", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 3}, {Name: "offset", Type: "string", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodPaymentsGetSuggestedStarRefBots_0D6B48F7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getUniqueStarGift", Constructor: 0xa1974d72, Result: "payments.UniqueStarGift", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetUniqueStarGift_A1974D72{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.getUniqueStarGiftValueInfo", Constructor: 0x4365af6b, Result: "payments.UniqueStarGiftValueInfo", Function: true, Fields: []core.Field{{Name: "slug", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPaymentsGetUniqueStarGiftValueInfo_4365AF6B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.giveawayInfo", Constructor: 0x4367daa0, Result: "payments.GiveawayInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "participating", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "preparing_results", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "start_date", Type: "int", Flag: -1, Index: 3}, {Name: "joined_too_early_date", Type: "flags.1?int", Flag: 1, Index: 4}, {Name: "admin_disallowed_chat_id", Type: "flags.2?long", Flag: 2, Index: 5}, {Name: "disallowed_country", Type: "flags.4?string", Flag: 4, Index: 6}}}, func() core.Value { return &ConstructorPaymentsGiveawayInfo_4367DAA0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.giveawayInfoResults", Constructor: 0xe175e66f, Result: "payments.GiveawayInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "winner", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "refunded", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "start_date", Type: "int", Flag: -1, Index: 3}, {Name: "gift_code_slug", Type: "flags.3?string", Flag: 3, Index: 4}, {Name: "stars_prize", Type: "flags.4?long", Flag: 4, Index: 5}, {Name: "finish_date", Type: "int", Flag: -1, Index: 6}, {Name: "winners_count", Type: "int", Flag: -1, Index: 7}, {Name: "activated_count", Type: "flags.2?int", Flag: 2, Index: 8}}}, func() core.Value { return &ConstructorPaymentsGiveawayInfoResults_E175E66F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.launchPrepaidGiveaway", Constructor: 0x5ff58f20, Result: "Updates", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "giveaway_id", Type: "long", Flag: -1, Index: 1}, {Name: "purpose", Type: "InputStorePaymentPurpose", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsLaunchPrepaidGiveaway_5FF58F20{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.paymentForm", Constructor: 0xa0058751, Result: "payments.PaymentForm", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "can_save_credentials", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "password_missing", Type: "flags.3?true", Flag: 3, Index: 2}, {Name: "form_id", Type: "long", Flag: -1, Index: 3}, {Name: "bot_id", Type: "long", Flag: -1, Index: 4}, {Name: "title", Type: "string", Flag: -1, Index: 5}, {Name: "description", Type: "string", Flag: -1, Index: 6}, {Name: "photo", Type: "flags.5?WebDocument", Flag: 5, Index: 7}, {Name: "invoice", Type: "Invoice", Flag: -1, Index: 8}, {Name: "provider_id", Type: "long", Flag: -1, Index: 9}, {Name: "url", Type: "string", Flag: -1, Index: 10}, {Name: "native_provider", Type: "flags.4?string", Flag: 4, Index: 11}, {Name: "native_params", Type: "flags.4?DataJSON", Flag: 4, Index: 12}, {Name: "additional_methods", Type: "flags.6?Vector<PaymentFormMethod>", Flag: 6, Index: 13}, {Name: "saved_info", Type: "flags.0?PaymentRequestedInfo", Flag: 0, Index: 14}, {Name: "saved_credentials", Type: "flags.1?Vector<PaymentSavedCredentials>", Flag: 1, Index: 15}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 16}}}, func() core.Value { return &ConstructorPaymentsPaymentForm_A0058751{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.paymentFormStarGift", Constructor: 0xb425cfe1, Result: "payments.PaymentForm", Function: false, Fields: []core.Field{{Name: "form_id", Type: "long", Flag: -1, Index: 0}, {Name: "invoice", Type: "Invoice", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPaymentsPaymentFormStarGift_B425CFE1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.paymentFormStars", Constructor: 0x7bf6b15c, Result: "payments.PaymentForm", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "form_id", Type: "long", Flag: -1, Index: 1}, {Name: "bot_id", Type: "long", Flag: -1, Index: 2}, {Name: "title", Type: "string", Flag: -1, Index: 3}, {Name: "description", Type: "string", Flag: -1, Index: 4}, {Name: "photo", Type: "flags.5?WebDocument", Flag: 5, Index: 5}, {Name: "invoice", Type: "Invoice", Flag: -1, Index: 6}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 7}}}, func() core.Value { return &ConstructorPaymentsPaymentFormStars_7BF6B15C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.paymentReceipt", Constructor: 0x70c4fe03, Result: "payments.PaymentReceipt", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "date", Type: "int", Flag: -1, Index: 1}, {Name: "bot_id", Type: "long", Flag: -1, Index: 2}, {Name: "provider_id", Type: "long", Flag: -1, Index: 3}, {Name: "title", Type: "string", Flag: -1, Index: 4}, {Name: "description", Type: "string", Flag: -1, Index: 5}, {Name: "photo", Type: "flags.2?WebDocument", Flag: 2, Index: 6}, {Name: "invoice", Type: "Invoice", Flag: -1, Index: 7}, {Name: "info", Type: "flags.0?PaymentRequestedInfo", Flag: 0, Index: 8}, {Name: "shipping", Type: "flags.1?ShippingOption", Flag: 1, Index: 9}, {Name: "tip_amount", Type: "flags.3?long", Flag: 3, Index: 10}, {Name: "currency", Type: "string", Flag: -1, Index: 11}, {Name: "total_amount", Type: "long", Flag: -1, Index: 12}, {Name: "credentials_title", Type: "string", Flag: -1, Index: 13}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 14}}}, func() core.Value { return &ConstructorPaymentsPaymentReceipt_70C4FE03{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.paymentReceiptStars", Constructor: 0xdabbf83a, Result: "payments.PaymentReceipt", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "date", Type: "int", Flag: -1, Index: 1}, {Name: "bot_id", Type: "long", Flag: -1, Index: 2}, {Name: "title", Type: "string", Flag: -1, Index: 3}, {Name: "description", Type: "string", Flag: -1, Index: 4}, {Name: "photo", Type: "flags.2?WebDocument", Flag: 2, Index: 5}, {Name: "invoice", Type: "Invoice", Flag: -1, Index: 6}, {Name: "currency", Type: "string", Flag: -1, Index: 7}, {Name: "total_amount", Type: "long", Flag: -1, Index: 8}, {Name: "transaction_id", Type: "string", Flag: -1, Index: 9}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 10}}}, func() core.Value { return &ConstructorPaymentsPaymentReceiptStars_DABBF83A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.paymentResult", Constructor: 0x4e5f810d, Result: "payments.PaymentResult", Function: false, Fields: []core.Field{{Name: "updates", Type: "Updates", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsPaymentResult_4E5F810D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.paymentVerificationNeeded", Constructor: 0xd8411139, Result: "payments.PaymentResult", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsPaymentVerificationNeeded_D8411139{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.refundStarsCharge", Constructor: 0x25ae8f4a, Result: "Updates", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "charge_id", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsRefundStarsCharge_25AE8F4A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.reorderStarGiftCollections", Constructor: 0xc32af4cc, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "order", Type: "Vector<int>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsReorderStarGiftCollections_C32AF4CC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.resaleStarGifts", Constructor: 0x947a12df, Result: "payments.ResaleStarGifts", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "gifts", Type: "Vector<StarGift>", Flag: -1, Index: 2}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "attributes", Type: "flags.1?Vector<StarGiftAttribute>", Flag: 1, Index: 4}, {Name: "attributes_hash", Type: "flags.1?long", Flag: 1, Index: 5}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 6}, {Name: "counters", Type: "flags.2?Vector<StarGiftAttributeCounter>", Flag: 2, Index: 7}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorPaymentsResaleStarGifts_947A12DF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.resolveStarGiftOffer", Constructor: 0xe9ce781c, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "decline", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "offer_msg_id", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsResolveStarGiftOffer_E9CE781C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.saveStarGift", Constructor: 0x2a2a697c, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "unsave", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsSaveStarGift_2A2A697C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.savedInfo", Constructor: 0xfb8fe43c, Result: "payments.SavedInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "has_saved_credentials", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "saved_info", Type: "flags.0?PaymentRequestedInfo", Flag: 0, Index: 2}}}, func() core.Value { return &ConstructorPaymentsSavedInfo_FB8FE43C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.savedStarGifts", Constructor: 0x95f389b1, Result: "payments.SavedStarGifts", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "chat_notifications_enabled", Type: "flags.1?Bool", Flag: 1, Index: 2}, {Name: "gifts", Type: "Vector<SavedStarGift>", Flag: -1, Index: 3}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 4}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 5}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 6}}}, func() core.Value { return &ConstructorPaymentsSavedStarGifts_95F389B1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.sendPaymentForm", Constructor: 0x2d03522f, Result: "payments.PaymentResult", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "form_id", Type: "long", Flag: -1, Index: 1}, {Name: "invoice", Type: "InputInvoice", Flag: -1, Index: 2}, {Name: "requested_info_id", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "shipping_option_id", Type: "flags.1?string", Flag: 1, Index: 4}, {Name: "credentials", Type: "InputPaymentCredentials", Flag: -1, Index: 5}, {Name: "tip_amount", Type: "flags.2?long", Flag: 2, Index: 6}}}, func() core.Value { return &MethodPaymentsSendPaymentForm_2D03522F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.sendStarGiftOffer", Constructor: 0x8fb86b41, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "slug", Type: "string", Flag: -1, Index: 2}, {Name: "price", Type: "StarsAmount", Flag: -1, Index: 3}, {Name: "duration", Type: "int", Flag: -1, Index: 4}, {Name: "random_id", Type: "long", Flag: -1, Index: 5}, {Name: "allow_paid_stars", Type: "flags.0?long", Flag: 0, Index: 6}}}, func() core.Value { return &MethodPaymentsSendStarGiftOffer_8FB86B41{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.sendStarsForm", Constructor: 0x7998c914, Result: "payments.PaymentResult", Function: true, Fields: []core.Field{{Name: "form_id", Type: "long", Flag: -1, Index: 0}, {Name: "invoice", Type: "InputInvoice", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsSendStarsForm_7998C914{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftActiveAuctions", Constructor: 0xaef6abbc, Result: "payments.StarGiftActiveAuctions", Function: false, Fields: []core.Field{{Name: "auctions", Type: "Vector<StarGiftActiveAuctionState>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPaymentsStarGiftActiveAuctions_AEF6ABBC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftActiveAuctionsNotModified", Constructor: 0xdb33dad0, Result: "payments.StarGiftActiveAuctions", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPaymentsStarGiftActiveAuctionsNotModified_DB33DAD0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftAuctionAcquiredGifts", Constructor: 0x7d5bd1f0, Result: "payments.StarGiftAuctionAcquiredGifts", Function: false, Fields: []core.Field{{Name: "gifts", Type: "Vector<StarGiftAuctionAcquiredGift>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPaymentsStarGiftAuctionAcquiredGifts_7D5BD1F0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftAuctionState", Constructor: 0x6b39f4ec, Result: "payments.StarGiftAuctionState", Function: false, Fields: []core.Field{{Name: "gift", Type: "StarGift", Flag: -1, Index: 0}, {Name: "state", Type: "StarGiftAuctionState", Flag: -1, Index: 1}, {Name: "user_state", Type: "StarGiftAuctionUserState", Flag: -1, Index: 2}, {Name: "timeout", Type: "int", Flag: -1, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorPaymentsStarGiftAuctionState_6B39F4EC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftCollections", Constructor: 0x8a2932f3, Result: "payments.StarGiftCollections", Function: false, Fields: []core.Field{{Name: "collections", Type: "Vector<StarGiftCollection>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsStarGiftCollections_8A2932F3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftCollectionsNotModified", Constructor: 0xa0ba4f17, Result: "payments.StarGiftCollections", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPaymentsStarGiftCollectionsNotModified_A0BA4F17{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftDepositPayload", Constructor: 0x725bb4eb, Result: "payments.StarGiftDepositPayload", Function: false, Fields: []core.Field{{Name: "nft_address", Type: "string", Flag: -1, Index: 0}, {Name: "payload", Type: "bytes", Flag: -1, Index: 1}, {Name: "amount", Type: "long", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPaymentsStarGiftDepositPayload_725BB4EB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftUpgradeAttributes", Constructor: 0x46c6e36f, Result: "payments.StarGiftUpgradeAttributes", Function: false, Fields: []core.Field{{Name: "attributes", Type: "Vector<StarGiftAttribute>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsStarGiftUpgradeAttributes_46C6E36F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftUpgradePreview", Constructor: 0x3de1dfed, Result: "payments.StarGiftUpgradePreview", Function: false, Fields: []core.Field{{Name: "sample_attributes", Type: "Vector<StarGiftAttribute>", Flag: -1, Index: 0}, {Name: "prices", Type: "Vector<StarGiftUpgradePrice>", Flag: -1, Index: 1}, {Name: "next_prices", Type: "Vector<StarGiftUpgradePrice>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPaymentsStarGiftUpgradePreview_3DE1DFED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftWithdrawalUrl", Constructor: 0x84aa3a9c, Result: "payments.StarGiftWithdrawalUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsStarGiftWithdrawalUrl_84AA3A9C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGifts", Constructor: 0x2ed82995, Result: "payments.StarGifts", Function: false, Fields: []core.Field{{Name: "hash", Type: "int", Flag: -1, Index: 0}, {Name: "gifts", Type: "Vector<StarGift>", Flag: -1, Index: 1}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}}}, func() core.Value { return &ConstructorPaymentsStarGifts_2ED82995{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starGiftsNotModified", Constructor: 0xa388a368, Result: "payments.StarGifts", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorPaymentsStarGiftsNotModified_A388A368{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starsRevenueAdsAccountUrl", Constructor: 0x394e7f21, Result: "payments.StarsRevenueAdsAccountUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsStarsRevenueAdsAccountUrl_394E7F21{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starsRevenueStats", Constructor: 0x6c207376, Result: "payments.StarsRevenueStats", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "top_hours_graph", Type: "flags.0?StatsGraph", Flag: 0, Index: 1}, {Name: "revenue_graph", Type: "StatsGraph", Flag: -1, Index: 2}, {Name: "status", Type: "StarsRevenueStatus", Flag: -1, Index: 3}, {Name: "usd_rate", Type: "double", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorPaymentsStarsRevenueStats_6C207376{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starsRevenueWithdrawalUrl", Constructor: 0x1dab80b7, Result: "payments.StarsRevenueWithdrawalUrl", Function: false, Fields: []core.Field{{Name: "url", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorPaymentsStarsRevenueWithdrawalUrl_1DAB80B7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.starsStatus", Constructor: 0x6c9ce8ed, Result: "payments.StarsStatus", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "balance", Type: "StarsAmount", Flag: -1, Index: 1}, {Name: "subscriptions", Type: "flags.1?Vector<StarsSubscription>", Flag: 1, Index: 2}, {Name: "subscriptions_next_offset", Type: "flags.2?string", Flag: 2, Index: 3}, {Name: "subscriptions_missing_balance", Type: "flags.4?long", Flag: 4, Index: 4}, {Name: "history", Type: "flags.3?Vector<StarsTransaction>", Flag: 3, Index: 5}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 6}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 7}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorPaymentsStarsStatus_6C9CE8ED{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.suggestedStarRefBots", Constructor: 0xb4d5d859, Result: "payments.SuggestedStarRefBots", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "suggested_bots", Type: "Vector<StarRefProgram>", Flag: -1, Index: 2}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 3}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 4}}}, func() core.Value { return &ConstructorPaymentsSuggestedStarRefBots_B4D5D859{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.toggleChatStarGiftNotifications", Constructor: 0x60eaefa1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "enabled", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsToggleChatStarGiftNotifications_60EAEFA1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.toggleStarGiftsPinnedToTop", Constructor: 0x1513e7b0, Result: "Bool", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "stargift", Type: "Vector<InputSavedStarGift>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsToggleStarGiftsPinnedToTop_1513E7B0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.transferStarGift", Constructor: 0x7f18176a, Result: "Updates", Function: true, Fields: []core.Field{{Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 0}, {Name: "to_id", Type: "InputPeer", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsTransferStarGift_7F18176A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.uniqueStarGift", Constructor: 0x416c56e8, Result: "payments.UniqueStarGift", Function: false, Fields: []core.Field{{Name: "gift", Type: "StarGift", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPaymentsUniqueStarGift_416C56E8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.uniqueStarGiftValueInfo", Constructor: 0x512fe446, Result: "payments.UniqueStarGiftValueInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "last_sale_on_fragment", Type: "flags.1?true", Flag: 1, Index: 1}, {Name: "value_is_average", Type: "flags.6?true", Flag: 6, Index: 2}, {Name: "currency", Type: "string", Flag: -1, Index: 3}, {Name: "value", Type: "long", Flag: -1, Index: 4}, {Name: "initial_sale_date", Type: "int", Flag: -1, Index: 5}, {Name: "initial_sale_stars", Type: "long", Flag: -1, Index: 6}, {Name: "initial_sale_price", Type: "long", Flag: -1, Index: 7}, {Name: "last_sale_date", Type: "flags.0?int", Flag: 0, Index: 8}, {Name: "last_sale_price", Type: "flags.0?long", Flag: 0, Index: 9}, {Name: "floor_price", Type: "flags.2?long", Flag: 2, Index: 10}, {Name: "average_price", Type: "flags.3?long", Flag: 3, Index: 11}, {Name: "listed_count", Type: "flags.4?int", Flag: 4, Index: 12}, {Name: "fragment_listed_count", Type: "flags.5?int", Flag: 5, Index: 13}, {Name: "fragment_listed_url", Type: "flags.5?string", Flag: 5, Index: 14}}}, func() core.Value { return &ConstructorPaymentsUniqueStarGiftValueInfo_512FE446{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.updateStarGiftCollection", Constructor: 0x4fddbee7, Result: "StarGiftCollection", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 1}, {Name: "collection_id", Type: "int", Flag: -1, Index: 2}, {Name: "title", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "delete_stargift", Type: "flags.1?Vector<InputSavedStarGift>", Flag: 1, Index: 4}, {Name: "add_stargift", Type: "flags.2?Vector<InputSavedStarGift>", Flag: 2, Index: 5}, {Name: "order", Type: "flags.3?Vector<InputSavedStarGift>", Flag: 3, Index: 6}}}, func() core.Value { return &MethodPaymentsUpdateStarGiftCollection_4FDDBEE7{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.updateStarGiftPrice", Constructor: 0xedbe6ccb, Result: "Updates", Function: true, Fields: []core.Field{{Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 0}, {Name: "resell_amount", Type: "StarsAmount", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPaymentsUpdateStarGiftPrice_EDBE6CCB{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.upgradeStarGift", Constructor: 0xaed6e4f5, Result: "Updates", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "keep_original_details", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPaymentsUpgradeStarGift_AED6E4F5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.validateRequestedInfo", Constructor: 0xb6c8f12b, Result: "payments.ValidatedRequestedInfo", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "save", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "invoice", Type: "InputInvoice", Flag: -1, Index: 2}, {Name: "info", Type: "PaymentRequestedInfo", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsValidateRequestedInfo_B6C8F12B{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.validatedRequestedInfo", Constructor: 0xd1451883, Result: "payments.ValidatedRequestedInfo", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "id", Type: "flags.0?string", Flag: 0, Index: 1}, {Name: "shipping_options", Type: "flags.1?Vector<ShippingOption>", Flag: 1, Index: 2}}}, func() core.Value { return &ConstructorPaymentsValidatedRequestedInfo_D1451883{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "payments.withdrawStarGift", Constructor: 0xec2030ae, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "keep_on_profile", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "stargift", Type: "InputSavedStarGift", Flag: -1, Index: 2}, {Name: "tmp_password", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPaymentsWithdrawStarGift_EC2030AE{} }); err != nil {
		return err
	}
	return nil
}
