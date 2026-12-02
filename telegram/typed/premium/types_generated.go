package premium

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedPremiumBoostsList interface {
	core.Value
	isBoxedPremiumBoostsList()
}
type BoxedPremiumBoostsStatus interface {
	core.Value
	isBoxedPremiumBoostsStatus()
}
type BoxedPremiumMyBoosts interface {
	core.Value
	isBoxedPremiumMyBoosts()
}

type MethodPremiumApplyBoost_6B7DA746 struct {
	FFlags1 uint32
	FSlots2 *[]int32
	FPeer3  core.Value
}

func (*MethodPremiumApplyBoost_6B7DA746) TLID() uint32   { return 0x6b7da746 }
func (*MethodPremiumApplyBoost_6B7DA746) TLName() string { return "premium.applyBoost" }
func NewMethodPremiumApplyBoost_6B7DA746() *MethodPremiumApplyBoost_6B7DA746 {
	return &MethodPremiumApplyBoost_6B7DA746{}
}

type ConstructorPremiumBoostsList_86F8613C struct {
	FFlags1      uint32
	FCount2      int32
	FBoosts3     []core.Value
	FNextOffset4 *core.String
	FUsers5      []core.Value
}

func (*ConstructorPremiumBoostsList_86F8613C) TLID() uint32              { return 0x86f8613c }
func (*ConstructorPremiumBoostsList_86F8613C) TLName() string            { return "premium.boostsList" }
func (*ConstructorPremiumBoostsList_86F8613C) isBoxedPremiumBoostsList() {}
func NewConstructorPremiumBoostsList_86F8613C() *ConstructorPremiumBoostsList_86F8613C {
	return &ConstructorPremiumBoostsList_86F8613C{}
}

type ConstructorPremiumBoostsStatus_4959427A struct {
	FFlags1              uint32
	FMyBoost2            bool
	FLevel3              int32
	FCurrentLevelBoosts4 int32
	FBoosts5             int32
	FGiftBoosts6         *int32
	FNextLevelBoosts7    *int32
	FPremiumAudience8    core.Value
	FBoostUrl9           core.String
	FPrepaidGiveaways10  *[]core.Value
	FMyBoostSlots11      *[]int32
}

func (*ConstructorPremiumBoostsStatus_4959427A) TLID() uint32                { return 0x4959427a }
func (*ConstructorPremiumBoostsStatus_4959427A) TLName() string              { return "premium.boostsStatus" }
func (*ConstructorPremiumBoostsStatus_4959427A) isBoxedPremiumBoostsStatus() {}
func NewConstructorPremiumBoostsStatus_4959427A() *ConstructorPremiumBoostsStatus_4959427A {
	return &ConstructorPremiumBoostsStatus_4959427A{}
}

type MethodPremiumGetBoostsList_60F67660 struct {
	FFlags1  uint32
	FGifts2  bool
	FPeer3   core.Value
	FOffset4 core.String
	FLimit5  int32
}

func (*MethodPremiumGetBoostsList_60F67660) TLID() uint32   { return 0x60f67660 }
func (*MethodPremiumGetBoostsList_60F67660) TLName() string { return "premium.getBoostsList" }
func NewMethodPremiumGetBoostsList_60F67660() *MethodPremiumGetBoostsList_60F67660 {
	return &MethodPremiumGetBoostsList_60F67660{}
}

type MethodPremiumGetBoostsStatus_042F1F61 struct {
	FPeer1 core.Value
}

func (*MethodPremiumGetBoostsStatus_042F1F61) TLID() uint32   { return 0x042f1f61 }
func (*MethodPremiumGetBoostsStatus_042F1F61) TLName() string { return "premium.getBoostsStatus" }
func NewMethodPremiumGetBoostsStatus_042F1F61() *MethodPremiumGetBoostsStatus_042F1F61 {
	return &MethodPremiumGetBoostsStatus_042F1F61{}
}

type MethodPremiumGetMyBoosts_0BE77B4A struct {
}

func (*MethodPremiumGetMyBoosts_0BE77B4A) TLID() uint32   { return 0x0be77b4a }
func (*MethodPremiumGetMyBoosts_0BE77B4A) TLName() string { return "premium.getMyBoosts" }
func NewMethodPremiumGetMyBoosts_0BE77B4A() *MethodPremiumGetMyBoosts_0BE77B4A {
	return &MethodPremiumGetMyBoosts_0BE77B4A{}
}

type MethodPremiumGetUserBoosts_39854D1F struct {
	FPeer1   core.Value
	FUserId2 core.Value
}

func (*MethodPremiumGetUserBoosts_39854D1F) TLID() uint32   { return 0x39854d1f }
func (*MethodPremiumGetUserBoosts_39854D1F) TLName() string { return "premium.getUserBoosts" }
func NewMethodPremiumGetUserBoosts_39854D1F() *MethodPremiumGetUserBoosts_39854D1F {
	return &MethodPremiumGetUserBoosts_39854D1F{}
}

type ConstructorPremiumMyBoosts_9AE228E2 struct {
	FMyBoosts1 []core.Value
	FChats2    []core.Value
	FUsers3    []core.Value
}

func (*ConstructorPremiumMyBoosts_9AE228E2) TLID() uint32            { return 0x9ae228e2 }
func (*ConstructorPremiumMyBoosts_9AE228E2) TLName() string          { return "premium.myBoosts" }
func (*ConstructorPremiumMyBoosts_9AE228E2) isBoxedPremiumMyBoosts() {}
func NewConstructorPremiumMyBoosts_9AE228E2() *ConstructorPremiumMyBoosts_9AE228E2 {
	return &ConstructorPremiumMyBoosts_9AE228E2{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "premium.applyBoost", Constructor: 0x6b7da746, Result: "premium.MyBoosts", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "slots", Type: "flags.0?Vector<int>", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}}}, func() core.Value { return &MethodPremiumApplyBoost_6B7DA746{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premium.boostsList", Constructor: 0x86f8613c, Result: "premium.BoostsList", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "count", Type: "int", Flag: -1, Index: 1}, {Name: "boosts", Type: "Vector<Boost>", Flag: -1, Index: 2}, {Name: "next_offset", Type: "flags.0?string", Flag: 0, Index: 3}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorPremiumBoostsList_86F8613C{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premium.boostsStatus", Constructor: 0x4959427a, Result: "premium.BoostsStatus", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "my_boost", Type: "flags.2?true", Flag: 2, Index: 1}, {Name: "level", Type: "int", Flag: -1, Index: 2}, {Name: "current_level_boosts", Type: "int", Flag: -1, Index: 3}, {Name: "boosts", Type: "int", Flag: -1, Index: 4}, {Name: "gift_boosts", Type: "flags.4?int", Flag: 4, Index: 5}, {Name: "next_level_boosts", Type: "flags.0?int", Flag: 0, Index: 6}, {Name: "premium_audience", Type: "flags.1?StatsPercentValue", Flag: 1, Index: 7}, {Name: "boost_url", Type: "string", Flag: -1, Index: 8}, {Name: "prepaid_giveaways", Type: "flags.3?Vector<PrepaidGiveaway>", Flag: 3, Index: 9}, {Name: "my_boost_slots", Type: "flags.2?Vector<int>", Flag: 2, Index: 10}}}, func() core.Value { return &ConstructorPremiumBoostsStatus_4959427A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premium.getBoostsList", Constructor: 0x60f67660, Result: "premium.BoostsList", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "gifts", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "peer", Type: "InputPeer", Flag: -1, Index: 2}, {Name: "offset", Type: "string", Flag: -1, Index: 3}, {Name: "limit", Type: "int", Flag: -1, Index: 4}}}, func() core.Value { return &MethodPremiumGetBoostsList_60F67660{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premium.getBoostsStatus", Constructor: 0x042f1f61, Result: "premium.BoostsStatus", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPremiumGetBoostsStatus_042F1F61{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premium.getMyBoosts", Constructor: 0x0be77b4a, Result: "premium.MyBoosts", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodPremiumGetMyBoosts_0BE77B4A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premium.getUserBoosts", Constructor: 0x39854d1f, Result: "premium.BoostsList", Function: true, Fields: []core.Field{{Name: "peer", Type: "InputPeer", Flag: -1, Index: 0}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 1}}}, func() core.Value { return &MethodPremiumGetUserBoosts_39854D1F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "premium.myBoosts", Constructor: 0x9ae228e2, Result: "premium.MyBoosts", Function: false, Fields: []core.Field{{Name: "my_boosts", Type: "Vector<MyBoost>", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPremiumMyBoosts_9AE228E2{} }); err != nil {
		return err
	}
	return nil
}
