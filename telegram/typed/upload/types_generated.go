package upload

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedUploadCdnFile interface {
	core.Value
	isBoxedUploadCdnFile()
}
type BoxedUploadFile interface {
	core.Value
	isBoxedUploadFile()
}
type BoxedUploadWebFile interface {
	core.Value
	isBoxedUploadWebFile()
}

type ConstructorUploadCdnFile_A99FCA4F struct {
	FBytes1 core.Bytes
}

func (*ConstructorUploadCdnFile_A99FCA4F) TLID() uint32          { return 0xa99fca4f }
func (*ConstructorUploadCdnFile_A99FCA4F) TLName() string        { return "upload.cdnFile" }
func (*ConstructorUploadCdnFile_A99FCA4F) isBoxedUploadCdnFile() {}
func NewConstructorUploadCdnFile_A99FCA4F() *ConstructorUploadCdnFile_A99FCA4F {
	return &ConstructorUploadCdnFile_A99FCA4F{}
}

type ConstructorUploadCdnFileReuploadNeeded_EEA8E46E struct {
	FRequestToken1 core.Bytes
}

func (*ConstructorUploadCdnFileReuploadNeeded_EEA8E46E) TLID() uint32 { return 0xeea8e46e }
func (*ConstructorUploadCdnFileReuploadNeeded_EEA8E46E) TLName() string {
	return "upload.cdnFileReuploadNeeded"
}
func (*ConstructorUploadCdnFileReuploadNeeded_EEA8E46E) isBoxedUploadCdnFile() {}
func NewConstructorUploadCdnFileReuploadNeeded_EEA8E46E() *ConstructorUploadCdnFileReuploadNeeded_EEA8E46E {
	return &ConstructorUploadCdnFileReuploadNeeded_EEA8E46E{}
}

type ConstructorUploadFile_096A18D5 struct {
	FType1  core.Value
	FMtime2 int32
	FBytes3 core.Bytes
}

func (*ConstructorUploadFile_096A18D5) TLID() uint32       { return 0x096a18d5 }
func (*ConstructorUploadFile_096A18D5) TLName() string     { return "upload.file" }
func (*ConstructorUploadFile_096A18D5) isBoxedUploadFile() {}
func NewConstructorUploadFile_096A18D5() *ConstructorUploadFile_096A18D5 {
	return &ConstructorUploadFile_096A18D5{}
}

type ConstructorUploadFileCdnRedirect_F18CDA44 struct {
	FDcId1          int32
	FFileToken2     core.Bytes
	FEncryptionKey3 core.Bytes
	FEncryptionIv4  core.Bytes
	FFileHashes5    []core.Value
}

func (*ConstructorUploadFileCdnRedirect_F18CDA44) TLID() uint32       { return 0xf18cda44 }
func (*ConstructorUploadFileCdnRedirect_F18CDA44) TLName() string     { return "upload.fileCdnRedirect" }
func (*ConstructorUploadFileCdnRedirect_F18CDA44) isBoxedUploadFile() {}
func NewConstructorUploadFileCdnRedirect_F18CDA44() *ConstructorUploadFileCdnRedirect_F18CDA44 {
	return &ConstructorUploadFileCdnRedirect_F18CDA44{}
}

type MethodUploadGetCdnFile_395F69DA struct {
	FFileToken1 core.Bytes
	FOffset2    int64
	FLimit3     int32
}

func (*MethodUploadGetCdnFile_395F69DA) TLID() uint32   { return 0x395f69da }
func (*MethodUploadGetCdnFile_395F69DA) TLName() string { return "upload.getCdnFile" }
func NewMethodUploadGetCdnFile_395F69DA() *MethodUploadGetCdnFile_395F69DA {
	return &MethodUploadGetCdnFile_395F69DA{}
}

type MethodUploadGetCdnFileHashes_91DC3F31 struct {
	FFileToken1 core.Bytes
	FOffset2    int64
}

func (*MethodUploadGetCdnFileHashes_91DC3F31) TLID() uint32   { return 0x91dc3f31 }
func (*MethodUploadGetCdnFileHashes_91DC3F31) TLName() string { return "upload.getCdnFileHashes" }
func NewMethodUploadGetCdnFileHashes_91DC3F31() *MethodUploadGetCdnFileHashes_91DC3F31 {
	return &MethodUploadGetCdnFileHashes_91DC3F31{}
}

type MethodUploadGetFile_BE5335BE struct {
	FFlags1        uint32
	FPrecise2      bool
	FCdnSupported3 bool
	FLocation4     core.Value
	FOffset5       int64
	FLimit6        int32
}

func (*MethodUploadGetFile_BE5335BE) TLID() uint32   { return 0xbe5335be }
func (*MethodUploadGetFile_BE5335BE) TLName() string { return "upload.getFile" }
func NewMethodUploadGetFile_BE5335BE() *MethodUploadGetFile_BE5335BE {
	return &MethodUploadGetFile_BE5335BE{}
}

type MethodUploadGetFileHashes_9156982A struct {
	FLocation1 core.Value
	FOffset2   int64
}

func (*MethodUploadGetFileHashes_9156982A) TLID() uint32   { return 0x9156982a }
func (*MethodUploadGetFileHashes_9156982A) TLName() string { return "upload.getFileHashes" }
func NewMethodUploadGetFileHashes_9156982A() *MethodUploadGetFileHashes_9156982A {
	return &MethodUploadGetFileHashes_9156982A{}
}

type MethodUploadGetWebFile_24E6818D struct {
	FLocation1 core.Value
	FOffset2   int32
	FLimit3    int32
}

func (*MethodUploadGetWebFile_24E6818D) TLID() uint32   { return 0x24e6818d }
func (*MethodUploadGetWebFile_24E6818D) TLName() string { return "upload.getWebFile" }
func NewMethodUploadGetWebFile_24E6818D() *MethodUploadGetWebFile_24E6818D {
	return &MethodUploadGetWebFile_24E6818D{}
}

type MethodUploadReuploadCdnFile_9B2754A8 struct {
	FFileToken1    core.Bytes
	FRequestToken2 core.Bytes
}

func (*MethodUploadReuploadCdnFile_9B2754A8) TLID() uint32   { return 0x9b2754a8 }
func (*MethodUploadReuploadCdnFile_9B2754A8) TLName() string { return "upload.reuploadCdnFile" }
func NewMethodUploadReuploadCdnFile_9B2754A8() *MethodUploadReuploadCdnFile_9B2754A8 {
	return &MethodUploadReuploadCdnFile_9B2754A8{}
}

type MethodUploadSaveBigFilePart_DE7B673D struct {
	FFileId1         int64
	FFilePart2       int32
	FFileTotalParts3 int32
	FBytes4          core.Bytes
}

func (*MethodUploadSaveBigFilePart_DE7B673D) TLID() uint32   { return 0xde7b673d }
func (*MethodUploadSaveBigFilePart_DE7B673D) TLName() string { return "upload.saveBigFilePart" }
func NewMethodUploadSaveBigFilePart_DE7B673D() *MethodUploadSaveBigFilePart_DE7B673D {
	return &MethodUploadSaveBigFilePart_DE7B673D{}
}

type MethodUploadSaveFilePart_B304A621 struct {
	FFileId1   int64
	FFilePart2 int32
	FBytes3    core.Bytes
}

func (*MethodUploadSaveFilePart_B304A621) TLID() uint32   { return 0xb304a621 }
func (*MethodUploadSaveFilePart_B304A621) TLName() string { return "upload.saveFilePart" }
func NewMethodUploadSaveFilePart_B304A621() *MethodUploadSaveFilePart_B304A621 {
	return &MethodUploadSaveFilePart_B304A621{}
}

type ConstructorUploadWebFile_21E753BC struct {
	FSize1     int32
	FMimeType2 core.String
	FFileType3 core.Value
	FMtime4    int32
	FBytes5    core.Bytes
}

func (*ConstructorUploadWebFile_21E753BC) TLID() uint32          { return 0x21e753bc }
func (*ConstructorUploadWebFile_21E753BC) TLName() string        { return "upload.webFile" }
func (*ConstructorUploadWebFile_21E753BC) isBoxedUploadWebFile() {}
func NewConstructorUploadWebFile_21E753BC() *ConstructorUploadWebFile_21E753BC {
	return &ConstructorUploadWebFile_21E753BC{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "upload.cdnFile", Constructor: 0xa99fca4f, Result: "upload.CdnFile", Function: false, Fields: []core.Field{{Name: "bytes", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUploadCdnFile_A99FCA4F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.cdnFileReuploadNeeded", Constructor: 0xeea8e46e, Result: "upload.CdnFile", Function: false, Fields: []core.Field{{Name: "request_token", Type: "bytes", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUploadCdnFileReuploadNeeded_EEA8E46E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.file", Constructor: 0x096a18d5, Result: "upload.File", Function: false, Fields: []core.Field{{Name: "type", Type: "storage.FileType", Flag: -1, Index: 0}, {Name: "mtime", Type: "int", Flag: -1, Index: 1}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUploadFile_096A18D5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.fileCdnRedirect", Constructor: 0xf18cda44, Result: "upload.File", Function: false, Fields: []core.Field{{Name: "dc_id", Type: "int", Flag: -1, Index: 0}, {Name: "file_token", Type: "bytes", Flag: -1, Index: 1}, {Name: "encryption_key", Type: "bytes", Flag: -1, Index: 2}, {Name: "encryption_iv", Type: "bytes", Flag: -1, Index: 3}, {Name: "file_hashes", Type: "Vector<FileHash>", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUploadFileCdnRedirect_F18CDA44{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.getCdnFile", Constructor: 0x395f69da, Result: "upload.CdnFile", Function: true, Fields: []core.Field{{Name: "file_token", Type: "bytes", Flag: -1, Index: 0}, {Name: "offset", Type: "long", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodUploadGetCdnFile_395F69DA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.getCdnFileHashes", Constructor: 0x91dc3f31, Result: "Vector<FileHash>", Function: true, Fields: []core.Field{{Name: "file_token", Type: "bytes", Flag: -1, Index: 0}, {Name: "offset", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodUploadGetCdnFileHashes_91DC3F31{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.getFile", Constructor: 0xbe5335be, Result: "upload.File", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "precise", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "cdn_supported", Type: "flags.1?true", Flag: 1, Index: 2}, {Name: "location", Type: "InputFileLocation", Flag: -1, Index: 3}, {Name: "offset", Type: "long", Flag: -1, Index: 4}, {Name: "limit", Type: "int", Flag: -1, Index: 5}}}, func() core.Value { return &MethodUploadGetFile_BE5335BE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.getFileHashes", Constructor: 0x9156982a, Result: "Vector<FileHash>", Function: true, Fields: []core.Field{{Name: "location", Type: "InputFileLocation", Flag: -1, Index: 0}, {Name: "offset", Type: "long", Flag: -1, Index: 1}}}, func() core.Value { return &MethodUploadGetFileHashes_9156982A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.getWebFile", Constructor: 0x24e6818d, Result: "upload.WebFile", Function: true, Fields: []core.Field{{Name: "location", Type: "InputWebFileLocation", Flag: -1, Index: 0}, {Name: "offset", Type: "int", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}}}, func() core.Value { return &MethodUploadGetWebFile_24E6818D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.reuploadCdnFile", Constructor: 0x9b2754a8, Result: "Vector<FileHash>", Function: true, Fields: []core.Field{{Name: "file_token", Type: "bytes", Flag: -1, Index: 0}, {Name: "request_token", Type: "bytes", Flag: -1, Index: 1}}}, func() core.Value { return &MethodUploadReuploadCdnFile_9B2754A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.saveBigFilePart", Constructor: 0xde7b673d, Result: "Bool", Function: true, Fields: []core.Field{{Name: "file_id", Type: "long", Flag: -1, Index: 0}, {Name: "file_part", Type: "int", Flag: -1, Index: 1}, {Name: "file_total_parts", Type: "int", Flag: -1, Index: 2}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 3}}}, func() core.Value { return &MethodUploadSaveBigFilePart_DE7B673D{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.saveFilePart", Constructor: 0xb304a621, Result: "Bool", Function: true, Fields: []core.Field{{Name: "file_id", Type: "long", Flag: -1, Index: 0}, {Name: "file_part", Type: "int", Flag: -1, Index: 1}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 2}}}, func() core.Value { return &MethodUploadSaveFilePart_B304A621{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "upload.webFile", Constructor: 0x21e753bc, Result: "upload.WebFile", Function: false, Fields: []core.Field{{Name: "size", Type: "int", Flag: -1, Index: 0}, {Name: "mime_type", Type: "string", Flag: -1, Index: 1}, {Name: "file_type", Type: "storage.FileType", Flag: -1, Index: 2}, {Name: "mtime", Type: "int", Flag: -1, Index: 3}, {Name: "bytes", Type: "bytes", Flag: -1, Index: 4}}}, func() core.Value { return &ConstructorUploadWebFile_21E753BC{} }); err != nil {
		return err
	}
	return nil
}
