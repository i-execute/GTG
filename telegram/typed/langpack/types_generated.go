package langpack

import core "github.com/i-execute/GTG/telegram/tltyped"

type MethodLangpackGetDifference_CD984AA5 struct {
	FLangPack1    core.String
	FLangCode2    core.String
	FFromVersion3 int32
}

func (*MethodLangpackGetDifference_CD984AA5) TLID() uint32   { return 0xcd984aa5 }
func (*MethodLangpackGetDifference_CD984AA5) TLName() string { return "langpack.getDifference" }
func NewMethodLangpackGetDifference_CD984AA5() *MethodLangpackGetDifference_CD984AA5 {
	return &MethodLangpackGetDifference_CD984AA5{}
}

type MethodLangpackGetLangPack_F2F2330A struct {
	FLangPack1 core.String
	FLangCode2 core.String
}

func (*MethodLangpackGetLangPack_F2F2330A) TLID() uint32   { return 0xf2f2330a }
func (*MethodLangpackGetLangPack_F2F2330A) TLName() string { return "langpack.getLangPack" }
func NewMethodLangpackGetLangPack_F2F2330A() *MethodLangpackGetLangPack_F2F2330A {
	return &MethodLangpackGetLangPack_F2F2330A{}
}

type MethodLangpackGetLanguage_6A596502 struct {
	FLangPack1 core.String
	FLangCode2 core.String
}

func (*MethodLangpackGetLanguage_6A596502) TLID() uint32   { return 0x6a596502 }
func (*MethodLangpackGetLanguage_6A596502) TLName() string { return "langpack.getLanguage" }
func NewMethodLangpackGetLanguage_6A596502() *MethodLangpackGetLanguage_6A596502 {
	return &MethodLangpackGetLanguage_6A596502{}
}

type MethodLangpackGetLanguages_42C6978F struct {
	FLangPack1 core.String
}

func (*MethodLangpackGetLanguages_42C6978F) TLID() uint32   { return 0x42c6978f }
func (*MethodLangpackGetLanguages_42C6978F) TLName() string { return "langpack.getLanguages" }
func NewMethodLangpackGetLanguages_42C6978F() *MethodLangpackGetLanguages_42C6978F {
	return &MethodLangpackGetLanguages_42C6978F{}
}

type MethodLangpackGetStrings_EFEA3803 struct {
	FLangPack1 core.String
	FLangCode2 core.String
	FKeys3     []core.String
}

func (*MethodLangpackGetStrings_EFEA3803) TLID() uint32   { return 0xefea3803 }
func (*MethodLangpackGetStrings_EFEA3803) TLName() string { return "langpack.getStrings" }
func NewMethodLangpackGetStrings_EFEA3803() *MethodLangpackGetStrings_EFEA3803 {
	return &MethodLangpackGetStrings_EFEA3803{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "langpack.getDifference", Constructor: 0xcd984aa5, Result: "LangPackDifference", Function: true, Fields: []core.Field{{Name: "lang_pack", Type: "string", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}, {Name: "from_version", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodLangpackGetDifference_CD984AA5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langpack.getLangPack", Constructor: 0xf2f2330a, Result: "LangPackDifference", Function: true, Fields: []core.Field{{Name: "lang_pack", Type: "string", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodLangpackGetLangPack_F2F2330A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langpack.getLanguage", Constructor: 0x6a596502, Result: "LangPackLanguage", Function: true, Fields: []core.Field{{Name: "lang_pack", Type: "string", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodLangpackGetLanguage_6A596502{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langpack.getLanguages", Constructor: 0x42c6978f, Result: "Vector<LangPackLanguage>", Function: true, Fields: []core.Field{{Name: "lang_pack", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodLangpackGetLanguages_42C6978F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "langpack.getStrings", Constructor: 0xefea3803, Result: "Vector<LangPackString>", Function: true, Fields: []core.Field{{Name: "lang_pack", Type: "string", Flag: -1, Index: 0}, {Name: "lang_code", Type: "string", Flag: -1, Index: 1}, {Name: "keys", Type: "Vector<string>", Flag: -1, Index: 2}}}, func() core.Value { return &MethodLangpackGetStrings_EFEA3803{} }); err != nil {
		return err
	}
	return nil
}
