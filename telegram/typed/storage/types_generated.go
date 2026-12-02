package storage

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedStorageFileType interface {
	core.Value
	isBoxedStorageFileType()
}

type ConstructorStorageFileGif_CAE1AADF struct {
}

func (*ConstructorStorageFileGif_CAE1AADF) TLID() uint32            { return 0xcae1aadf }
func (*ConstructorStorageFileGif_CAE1AADF) TLName() string          { return "storage.fileGif" }
func (*ConstructorStorageFileGif_CAE1AADF) isBoxedStorageFileType() {}
func NewConstructorStorageFileGif_CAE1AADF() *ConstructorStorageFileGif_CAE1AADF {
	return &ConstructorStorageFileGif_CAE1AADF{}
}

type ConstructorStorageFileJpeg_007EFE0E struct {
}

func (*ConstructorStorageFileJpeg_007EFE0E) TLID() uint32            { return 0x007efe0e }
func (*ConstructorStorageFileJpeg_007EFE0E) TLName() string          { return "storage.fileJpeg" }
func (*ConstructorStorageFileJpeg_007EFE0E) isBoxedStorageFileType() {}
func NewConstructorStorageFileJpeg_007EFE0E() *ConstructorStorageFileJpeg_007EFE0E {
	return &ConstructorStorageFileJpeg_007EFE0E{}
}

type ConstructorStorageFileMov_4B09EBBC struct {
}

func (*ConstructorStorageFileMov_4B09EBBC) TLID() uint32            { return 0x4b09ebbc }
func (*ConstructorStorageFileMov_4B09EBBC) TLName() string          { return "storage.fileMov" }
func (*ConstructorStorageFileMov_4B09EBBC) isBoxedStorageFileType() {}
func NewConstructorStorageFileMov_4B09EBBC() *ConstructorStorageFileMov_4B09EBBC {
	return &ConstructorStorageFileMov_4B09EBBC{}
}

type ConstructorStorageFileMp3_528A0677 struct {
}

func (*ConstructorStorageFileMp3_528A0677) TLID() uint32            { return 0x528a0677 }
func (*ConstructorStorageFileMp3_528A0677) TLName() string          { return "storage.fileMp3" }
func (*ConstructorStorageFileMp3_528A0677) isBoxedStorageFileType() {}
func NewConstructorStorageFileMp3_528A0677() *ConstructorStorageFileMp3_528A0677 {
	return &ConstructorStorageFileMp3_528A0677{}
}

type ConstructorStorageFileMp4_B3CEA0E4 struct {
}

func (*ConstructorStorageFileMp4_B3CEA0E4) TLID() uint32            { return 0xb3cea0e4 }
func (*ConstructorStorageFileMp4_B3CEA0E4) TLName() string          { return "storage.fileMp4" }
func (*ConstructorStorageFileMp4_B3CEA0E4) isBoxedStorageFileType() {}
func NewConstructorStorageFileMp4_B3CEA0E4() *ConstructorStorageFileMp4_B3CEA0E4 {
	return &ConstructorStorageFileMp4_B3CEA0E4{}
}

type ConstructorStorageFilePartial_40BC6F52 struct {
}

func (*ConstructorStorageFilePartial_40BC6F52) TLID() uint32            { return 0x40bc6f52 }
func (*ConstructorStorageFilePartial_40BC6F52) TLName() string          { return "storage.filePartial" }
func (*ConstructorStorageFilePartial_40BC6F52) isBoxedStorageFileType() {}
func NewConstructorStorageFilePartial_40BC6F52() *ConstructorStorageFilePartial_40BC6F52 {
	return &ConstructorStorageFilePartial_40BC6F52{}
}

type ConstructorStorageFilePdf_AE1E508D struct {
}

func (*ConstructorStorageFilePdf_AE1E508D) TLID() uint32            { return 0xae1e508d }
func (*ConstructorStorageFilePdf_AE1E508D) TLName() string          { return "storage.filePdf" }
func (*ConstructorStorageFilePdf_AE1E508D) isBoxedStorageFileType() {}
func NewConstructorStorageFilePdf_AE1E508D() *ConstructorStorageFilePdf_AE1E508D {
	return &ConstructorStorageFilePdf_AE1E508D{}
}

type ConstructorStorageFilePng_0A4F63C0 struct {
}

func (*ConstructorStorageFilePng_0A4F63C0) TLID() uint32            { return 0x0a4f63c0 }
func (*ConstructorStorageFilePng_0A4F63C0) TLName() string          { return "storage.filePng" }
func (*ConstructorStorageFilePng_0A4F63C0) isBoxedStorageFileType() {}
func NewConstructorStorageFilePng_0A4F63C0() *ConstructorStorageFilePng_0A4F63C0 {
	return &ConstructorStorageFilePng_0A4F63C0{}
}

type ConstructorStorageFileUnknown_AA963B05 struct {
}

func (*ConstructorStorageFileUnknown_AA963B05) TLID() uint32            { return 0xaa963b05 }
func (*ConstructorStorageFileUnknown_AA963B05) TLName() string          { return "storage.fileUnknown" }
func (*ConstructorStorageFileUnknown_AA963B05) isBoxedStorageFileType() {}
func NewConstructorStorageFileUnknown_AA963B05() *ConstructorStorageFileUnknown_AA963B05 {
	return &ConstructorStorageFileUnknown_AA963B05{}
}

type ConstructorStorageFileWebp_1081464C struct {
}

func (*ConstructorStorageFileWebp_1081464C) TLID() uint32            { return 0x1081464c }
func (*ConstructorStorageFileWebp_1081464C) TLName() string          { return "storage.fileWebp" }
func (*ConstructorStorageFileWebp_1081464C) isBoxedStorageFileType() {}
func NewConstructorStorageFileWebp_1081464C() *ConstructorStorageFileWebp_1081464C {
	return &ConstructorStorageFileWebp_1081464C{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "storage.fileGif", Constructor: 0xcae1aadf, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFileGif_CAE1AADF{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.fileJpeg", Constructor: 0x007efe0e, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFileJpeg_007EFE0E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.fileMov", Constructor: 0x4b09ebbc, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFileMov_4B09EBBC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.fileMp3", Constructor: 0x528a0677, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFileMp3_528A0677{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.fileMp4", Constructor: 0xb3cea0e4, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFileMp4_B3CEA0E4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.filePartial", Constructor: 0x40bc6f52, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFilePartial_40BC6F52{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.filePdf", Constructor: 0xae1e508d, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFilePdf_AE1E508D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.filePng", Constructor: 0x0a4f63c0, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFilePng_0A4F63C0{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.fileUnknown", Constructor: 0xaa963b05, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFileUnknown_AA963B05{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "storage.fileWebp", Constructor: 0x1081464c, Result: "storage.FileType", Function: false, Fields: []core.Field{}}, func() core.Value { return &ConstructorStorageFileWebp_1081464C{} }); err != nil {
		return err
	}
	return nil
}
