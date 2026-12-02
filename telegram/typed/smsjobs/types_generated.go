package smsjobs

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedSmsjobsEligibilityToJoin interface {
	core.Value
	isBoxedSmsjobsEligibilityToJoin()
}
type BoxedSmsjobsStatus interface {
	core.Value
	isBoxedSmsjobsStatus()
}

type ConstructorSmsjobsEligibleToJoin_DC8B44CF struct {
	FTermsUrl1       core.String
	FMonthlySentSms2 int32
}

func (*ConstructorSmsjobsEligibleToJoin_DC8B44CF) TLID() uint32                     { return 0xdc8b44cf }
func (*ConstructorSmsjobsEligibleToJoin_DC8B44CF) TLName() string                   { return "smsjobs.eligibleToJoin" }
func (*ConstructorSmsjobsEligibleToJoin_DC8B44CF) isBoxedSmsjobsEligibilityToJoin() {}
func NewConstructorSmsjobsEligibleToJoin_DC8B44CF() *ConstructorSmsjobsEligibleToJoin_DC8B44CF {
	return &ConstructorSmsjobsEligibleToJoin_DC8B44CF{}
}

type MethodSmsjobsFinishJob_4F1EBF24 struct {
	FFlags1 uint32
	FJobId2 core.String
	FError3 *core.String
}

func (*MethodSmsjobsFinishJob_4F1EBF24) TLID() uint32   { return 0x4f1ebf24 }
func (*MethodSmsjobsFinishJob_4F1EBF24) TLName() string { return "smsjobs.finishJob" }
func NewMethodSmsjobsFinishJob_4F1EBF24() *MethodSmsjobsFinishJob_4F1EBF24 {
	return &MethodSmsjobsFinishJob_4F1EBF24{}
}

type MethodSmsjobsGetSmsJob_778D902F struct {
	FJobId1 core.String
}

func (*MethodSmsjobsGetSmsJob_778D902F) TLID() uint32   { return 0x778d902f }
func (*MethodSmsjobsGetSmsJob_778D902F) TLName() string { return "smsjobs.getSmsJob" }
func NewMethodSmsjobsGetSmsJob_778D902F() *MethodSmsjobsGetSmsJob_778D902F {
	return &MethodSmsjobsGetSmsJob_778D902F{}
}

type MethodSmsjobsGetStatus_10A698E8 struct {
}

func (*MethodSmsjobsGetStatus_10A698E8) TLID() uint32   { return 0x10a698e8 }
func (*MethodSmsjobsGetStatus_10A698E8) TLName() string { return "smsjobs.getStatus" }
func NewMethodSmsjobsGetStatus_10A698E8() *MethodSmsjobsGetStatus_10A698E8 {
	return &MethodSmsjobsGetStatus_10A698E8{}
}

type MethodSmsjobsIsEligibleToJoin_0EDC39D0 struct {
}

func (*MethodSmsjobsIsEligibleToJoin_0EDC39D0) TLID() uint32   { return 0x0edc39d0 }
func (*MethodSmsjobsIsEligibleToJoin_0EDC39D0) TLName() string { return "smsjobs.isEligibleToJoin" }
func NewMethodSmsjobsIsEligibleToJoin_0EDC39D0() *MethodSmsjobsIsEligibleToJoin_0EDC39D0 {
	return &MethodSmsjobsIsEligibleToJoin_0EDC39D0{}
}

type MethodSmsjobsJoin_A74ECE2D struct {
}

func (*MethodSmsjobsJoin_A74ECE2D) TLID() uint32   { return 0xa74ece2d }
func (*MethodSmsjobsJoin_A74ECE2D) TLName() string { return "smsjobs.join" }
func NewMethodSmsjobsJoin_A74ECE2D() *MethodSmsjobsJoin_A74ECE2D {
	return &MethodSmsjobsJoin_A74ECE2D{}
}

type MethodSmsjobsLeave_9898AD73 struct {
}

func (*MethodSmsjobsLeave_9898AD73) TLID() uint32   { return 0x9898ad73 }
func (*MethodSmsjobsLeave_9898AD73) TLName() string { return "smsjobs.leave" }
func NewMethodSmsjobsLeave_9898AD73() *MethodSmsjobsLeave_9898AD73 {
	return &MethodSmsjobsLeave_9898AD73{}
}

type ConstructorSmsjobsStatus_2AEE9191 struct {
	FFlags1              uint32
	FAllowInternational2 bool
	FRecentSent3         int32
	FRecentSince4        int32
	FRecentRemains5      int32
	FTotalSent6          int32
	FTotalSince7         int32
	FLastGiftSlug8       *core.String
	FTermsUrl9           core.String
}

func (*ConstructorSmsjobsStatus_2AEE9191) TLID() uint32          { return 0x2aee9191 }
func (*ConstructorSmsjobsStatus_2AEE9191) TLName() string        { return "smsjobs.status" }
func (*ConstructorSmsjobsStatus_2AEE9191) isBoxedSmsjobsStatus() {}
func NewConstructorSmsjobsStatus_2AEE9191() *ConstructorSmsjobsStatus_2AEE9191 {
	return &ConstructorSmsjobsStatus_2AEE9191{}
}

type MethodSmsjobsUpdateSettings_093FA0BF struct {
	FFlags1              uint32
	FAllowInternational2 bool
}

func (*MethodSmsjobsUpdateSettings_093FA0BF) TLID() uint32   { return 0x093fa0bf }
func (*MethodSmsjobsUpdateSettings_093FA0BF) TLName() string { return "smsjobs.updateSettings" }
func NewMethodSmsjobsUpdateSettings_093FA0BF() *MethodSmsjobsUpdateSettings_093FA0BF {
	return &MethodSmsjobsUpdateSettings_093FA0BF{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "smsjobs.eligibleToJoin", Constructor: 0xdc8b44cf, Result: "smsjobs.EligibilityToJoin", Function: false, Fields: []core.Field{{Name: "terms_url", Type: "string", Flag: -1, Index: 0}, {Name: "monthly_sent_sms", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorSmsjobsEligibleToJoin_DC8B44CF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.finishJob", Constructor: 0x4f1ebf24, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "job_id", Type: "string", Flag: -1, Index: 1}, {Name: "error", Type: "flags.0?string", Flag: 0, Index: 2}}}, func() core.Value { return &MethodSmsjobsFinishJob_4F1EBF24{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.getSmsJob", Constructor: 0x778d902f, Result: "SmsJob", Function: true, Fields: []core.Field{{Name: "job_id", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodSmsjobsGetSmsJob_778D902F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.getStatus", Constructor: 0x10a698e8, Result: "smsjobs.Status", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodSmsjobsGetStatus_10A698E8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.isEligibleToJoin", Constructor: 0x0edc39d0, Result: "smsjobs.EligibilityToJoin", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodSmsjobsIsEligibleToJoin_0EDC39D0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.join", Constructor: 0xa74ece2d, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodSmsjobsJoin_A74ECE2D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.leave", Constructor: 0x9898ad73, Result: "Bool", Function: true, Fields: []core.Field{}}, func() core.Value { return &MethodSmsjobsLeave_9898AD73{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.status", Constructor: 0x2aee9191, Result: "smsjobs.Status", Function: false, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "allow_international", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "recent_sent", Type: "int", Flag: -1, Index: 2}, {Name: "recent_since", Type: "int", Flag: -1, Index: 3}, {Name: "recent_remains", Type: "int", Flag: -1, Index: 4}, {Name: "total_sent", Type: "int", Flag: -1, Index: 5}, {Name: "total_since", Type: "int", Flag: -1, Index: 6}, {Name: "last_gift_slug", Type: "flags.1?string", Flag: 1, Index: 7}, {Name: "terms_url", Type: "string", Flag: -1, Index: 8}}}, func() core.Value { return &ConstructorSmsjobsStatus_2AEE9191{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "smsjobs.updateSettings", Constructor: 0x093fa0bf, Result: "Bool", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "allow_international", Type: "flags.0?true", Flag: 0, Index: 1}}}, func() core.Value { return &MethodSmsjobsUpdateSettings_093FA0BF{} }); err != nil {
		return err
	}
	return nil
}
