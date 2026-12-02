package fragment

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedFragmentCollectibleInfo interface {
	core.Value
	isBoxedFragmentCollectibleInfo()
}

type ConstructorFragmentCollectibleInfo_6EBDFF91 struct {
	FPurchaseDate1   int32
	FCurrency2       core.String
	FAmount3         int64
	FCryptoCurrency4 core.String
	FCryptoAmount5   int64
	FUrl6            core.String
}

func (*ConstructorFragmentCollectibleInfo_6EBDFF91) TLID() uint32 { return 0x6ebdff91 }
func (*ConstructorFragmentCollectibleInfo_6EBDFF91) TLName() string {
	return "fragment.collectibleInfo"
}
func (*ConstructorFragmentCollectibleInfo_6EBDFF91) isBoxedFragmentCollectibleInfo() {}
func NewConstructorFragmentCollectibleInfo_6EBDFF91() *ConstructorFragmentCollectibleInfo_6EBDFF91 {
	return &ConstructorFragmentCollectibleInfo_6EBDFF91{}
}

type MethodFragmentGetCollectibleInfo_BE1E85BA struct {
	FCollectible1 core.Value
}

func (*MethodFragmentGetCollectibleInfo_BE1E85BA) TLID() uint32 { return 0xbe1e85ba }
func (*MethodFragmentGetCollectibleInfo_BE1E85BA) TLName() string {
	return "fragment.getCollectibleInfo"
}
func NewMethodFragmentGetCollectibleInfo_BE1E85BA() *MethodFragmentGetCollectibleInfo_BE1E85BA {
	return &MethodFragmentGetCollectibleInfo_BE1E85BA{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "fragment.collectibleInfo", Constructor: 0x6ebdff91, Result: "fragment.CollectibleInfo", Function: false, Fields: []core.Field{{Name: "purchase_date", Type: "int", Flag: -1, Index: 0}, {Name: "currency", Type: "string", Flag: -1, Index: 1}, {Name: "amount", Type: "long", Flag: -1, Index: 2}, {Name: "crypto_currency", Type: "string", Flag: -1, Index: 3}, {Name: "crypto_amount", Type: "long", Flag: -1, Index: 4}, {Name: "url", Type: "string", Flag: -1, Index: 5}}}, func() core.Value { return &ConstructorFragmentCollectibleInfo_6EBDFF91{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "fragment.getCollectibleInfo", Constructor: 0xbe1e85ba, Result: "fragment.CollectibleInfo", Function: true, Fields: []core.Field{{Name: "collectible", Type: "InputCollectible", Flag: -1, Index: 0}}}, func() core.Value { return &MethodFragmentGetCollectibleInfo_BE1E85BA{} }); err != nil {
		return err
	}
	return nil
}
