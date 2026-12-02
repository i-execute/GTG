package aicompose

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedAicomposeTones interface {
	core.Value
	isBoxedAicomposeTones()
}

type MethodAicomposeCreateTone_4AA83913 struct {
	FFlags1         uint32
	FDisplayAuthor2 bool
	FEmojiId3       int64
	FTitle4         core.String
	FPrompt5        core.String
}

func (*MethodAicomposeCreateTone_4AA83913) TLID() uint32   { return 0x4aa83913 }
func (*MethodAicomposeCreateTone_4AA83913) TLName() string { return "aicompose.createTone" }
func NewMethodAicomposeCreateTone_4AA83913() *MethodAicomposeCreateTone_4AA83913 {
	return &MethodAicomposeCreateTone_4AA83913{}
}

type MethodAicomposeDeleteTone_DD39316A struct {
	FTone1 core.Value
}

func (*MethodAicomposeDeleteTone_DD39316A) TLID() uint32   { return 0xdd39316a }
func (*MethodAicomposeDeleteTone_DD39316A) TLName() string { return "aicompose.deleteTone" }
func NewMethodAicomposeDeleteTone_DD39316A() *MethodAicomposeDeleteTone_DD39316A {
	return &MethodAicomposeDeleteTone_DD39316A{}
}

type MethodAicomposeGetTone_B2E8BA03 struct {
	FTone1 core.Value
}

func (*MethodAicomposeGetTone_B2E8BA03) TLID() uint32   { return 0xb2e8ba03 }
func (*MethodAicomposeGetTone_B2E8BA03) TLName() string { return "aicompose.getTone" }
func NewMethodAicomposeGetTone_B2E8BA03() *MethodAicomposeGetTone_B2E8BA03 {
	return &MethodAicomposeGetTone_B2E8BA03{}
}

type MethodAicomposeGetToneExample_D1B4AB14 struct {
	FTone1 core.Value
	FNum2  int32
}

func (*MethodAicomposeGetToneExample_D1B4AB14) TLID() uint32   { return 0xd1b4ab14 }
func (*MethodAicomposeGetToneExample_D1B4AB14) TLName() string { return "aicompose.getToneExample" }
func NewMethodAicomposeGetToneExample_D1B4AB14() *MethodAicomposeGetToneExample_D1B4AB14 {
	return &MethodAicomposeGetToneExample_D1B4AB14{}
}

type MethodAicomposeGetTones_ABD59201 struct {
	FHash1 int64
}

func (*MethodAicomposeGetTones_ABD59201) TLID() uint32   { return 0xabd59201 }
func (*MethodAicomposeGetTones_ABD59201) TLName() string { return "aicompose.getTones" }
func NewMethodAicomposeGetTones_ABD59201() *MethodAicomposeGetTones_ABD59201 {
	return &MethodAicomposeGetTones_ABD59201{}
}

type MethodAicomposeSaveTone_1782CBB1 struct {
	FTone1   core.Value
	FUnsave2 core.Value
}

func (*MethodAicomposeSaveTone_1782CBB1) TLID() uint32   { return 0x1782cbb1 }
func (*MethodAicomposeSaveTone_1782CBB1) TLName() string { return "aicompose.saveTone" }
func NewMethodAicomposeSaveTone_1782CBB1() *MethodAicomposeSaveTone_1782CBB1 {
	return &MethodAicomposeSaveTone_1782CBB1{}
}

type ConstructorAicomposeTones_6C9D0EFE struct {
	FHash1  int64
	FTones2 []core.Value
	FUsers3 []core.Value
}

func (*ConstructorAicomposeTones_6C9D0EFE) TLID() uint32           { return 0x6c9d0efe }
func (*ConstructorAicomposeTones_6C9D0EFE) TLName() string         { return "aicompose.tones" }
func (*ConstructorAicomposeTones_6C9D0EFE) isBoxedAicomposeTones() {}
func NewConstructorAicomposeTones_6C9D0EFE() *ConstructorAicomposeTones_6C9D0EFE {
	return &ConstructorAicomposeTones_6C9D0EFE{}
}

type ConstructorAicomposeTonesNotModified_C1F46103 struct {
}

func (*ConstructorAicomposeTonesNotModified_C1F46103) TLID() uint32 { return 0xc1f46103 }
func (*ConstructorAicomposeTonesNotModified_C1F46103) TLName() string {
	return "aicompose.tonesNotModified"
}
func (*ConstructorAicomposeTonesNotModified_C1F46103) isBoxedAicomposeTones() {}
func NewConstructorAicomposeTonesNotModified_C1F46103() *ConstructorAicomposeTonesNotModified_C1F46103 {
	return &ConstructorAicomposeTonesNotModified_C1F46103{}
}

type MethodAicomposeUpdateTone_903BCF59 struct {
	FFlags1         uint32
	FTone2          core.Value
	FDisplayAuthor3 core.Value
	FEmojiId4       *int64
	FTitle5         *core.String
	FPrompt6        *core.String
}

func (*MethodAicomposeUpdateTone_903BCF59) TLID() uint32   { return 0x903bcf59 }
func (*MethodAicomposeUpdateTone_903BCF59) TLName() string { return "aicompose.updateTone" }
func NewMethodAicomposeUpdateTone_903BCF59() *MethodAicomposeUpdateTone_903BCF59 {
	return &MethodAicomposeUpdateTone_903BCF59{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "aicompose.createTone", Constructor: 0x4aa83913, Result: "AiComposeTone", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "display_author", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emoji_id", Type: "long", Flag: -1, Index: 2}, {Name: "title", Type: "string", Flag: -1, Index: 3}, {Name: "prompt", Type: "string", Flag: -1, Index: 4}}}, func() core.Value { return &MethodAicomposeCreateTone_4AA83913{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.deleteTone", Constructor: 0xdd39316a, Result: "Bool", Function: true, Fields: []core.Field{{Name: "tone", Type: "InputAiComposeTone", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAicomposeDeleteTone_DD39316A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.getTone", Constructor: 0xb2e8ba03, Result: "aicompose.Tones", Function: true, Fields: []core.Field{{Name: "tone", Type: "InputAiComposeTone", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAicomposeGetTone_B2E8BA03{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.getToneExample", Constructor: 0xd1b4ab14, Result: "AiComposeToneExample", Function: true, Fields: []core.Field{{Name: "tone", Type: "InputAiComposeTone", Flag: -1, Index: 0}, {Name: "num", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAicomposeGetToneExample_D1B4AB14{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.getTones", Constructor: 0xabd59201, Result: "aicompose.Tones", Function: true, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}}}, func() core.Value { return &MethodAicomposeGetTones_ABD59201{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.saveTone", Constructor: 0x1782cbb1, Result: "Bool", Function: true, Fields: []core.Field{{Name: "tone", Type: "InputAiComposeTone", Flag: -1, Index: 0}, {Name: "unsave", Type: "Bool", Flag: -1, Index: 1}}}, func() core.Value { return &MethodAicomposeSaveTone_1782CBB1{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.tones", Constructor: 0x6c9d0efe, Result: "aicompose.Tones", Function: false, Fields: []core.Field{{Name: "hash", Type: "long", Flag: -1, Index: 0}, {Name: "tones", Type: "Vector<AiComposeTone>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorAicomposeTones_6C9D0EFE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.tonesNotModified", Constructor: 0xc1f46103, Result: "aicompose.Tones", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorAicomposeTonesNotModified_C1F46103{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "aicompose.updateTone", Constructor: 0x903bcf59, Result: "AiComposeTone", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "tone", Type: "InputAiComposeTone", Flag: -1, Index: 1}, {Name: "display_author", Type: "flags.0?Bool", Flag: 0, Index: 2}, {Name: "emoji_id", Type: "flags.1?long", Flag: 1, Index: 3}, {Name: "title", Type: "flags.2?string", Flag: 2, Index: 4}, {Name: "prompt", Type: "flags.3?string", Flag: 3, Index: 5}}}, func() core.Value { return &MethodAicomposeUpdateTone_903BCF59{} }); err != nil {
		return err
	}
	return nil
}
