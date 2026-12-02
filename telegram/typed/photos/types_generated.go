package photos

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedPhotosPhoto interface {
	core.Value
	isBoxedPhotosPhoto()
}
type BoxedPhotosPhotos interface {
	core.Value
	isBoxedPhotosPhotos()
}

type MethodPhotosDeletePhotos_87CF7F2F struct {
	FId1 []core.Value
}

func (*MethodPhotosDeletePhotos_87CF7F2F) TLID() uint32   { return 0x87cf7f2f }
func (*MethodPhotosDeletePhotos_87CF7F2F) TLName() string { return "photos.deletePhotos" }
func NewMethodPhotosDeletePhotos_87CF7F2F() *MethodPhotosDeletePhotos_87CF7F2F {
	return &MethodPhotosDeletePhotos_87CF7F2F{}
}

type MethodPhotosGetUserPhotos_91CD32A8 struct {
	FUserId1 core.Value
	FOffset2 int32
	FMaxId3  int64
	FLimit4  int32
}

func (*MethodPhotosGetUserPhotos_91CD32A8) TLID() uint32   { return 0x91cd32a8 }
func (*MethodPhotosGetUserPhotos_91CD32A8) TLName() string { return "photos.getUserPhotos" }
func NewMethodPhotosGetUserPhotos_91CD32A8() *MethodPhotosGetUserPhotos_91CD32A8 {
	return &MethodPhotosGetUserPhotos_91CD32A8{}
}

type ConstructorPhotosPhoto_20212CA8 struct {
	FPhoto1 core.Value
	FUsers2 []core.Value
}

func (*ConstructorPhotosPhoto_20212CA8) TLID() uint32        { return 0x20212ca8 }
func (*ConstructorPhotosPhoto_20212CA8) TLName() string      { return "photos.photo" }
func (*ConstructorPhotosPhoto_20212CA8) isBoxedPhotosPhoto() {}
func NewConstructorPhotosPhoto_20212CA8() *ConstructorPhotosPhoto_20212CA8 {
	return &ConstructorPhotosPhoto_20212CA8{}
}

type ConstructorPhotosPhotos_8DCA6AA5 struct {
	FPhotos1 []core.Value
	FUsers2  []core.Value
}

func (*ConstructorPhotosPhotos_8DCA6AA5) TLID() uint32         { return 0x8dca6aa5 }
func (*ConstructorPhotosPhotos_8DCA6AA5) TLName() string       { return "photos.photos" }
func (*ConstructorPhotosPhotos_8DCA6AA5) isBoxedPhotosPhotos() {}
func NewConstructorPhotosPhotos_8DCA6AA5() *ConstructorPhotosPhotos_8DCA6AA5 {
	return &ConstructorPhotosPhotos_8DCA6AA5{}
}

type ConstructorPhotosPhotosSlice_15051F54 struct {
	FCount1  int32
	FPhotos2 []core.Value
	FUsers3  []core.Value
}

func (*ConstructorPhotosPhotosSlice_15051F54) TLID() uint32         { return 0x15051f54 }
func (*ConstructorPhotosPhotosSlice_15051F54) TLName() string       { return "photos.photosSlice" }
func (*ConstructorPhotosPhotosSlice_15051F54) isBoxedPhotosPhotos() {}
func NewConstructorPhotosPhotosSlice_15051F54() *ConstructorPhotosPhotosSlice_15051F54 {
	return &ConstructorPhotosPhotosSlice_15051F54{}
}

type MethodPhotosUpdateProfilePhoto_09E82039 struct {
	FFlags1    uint32
	FFallback2 bool
	FBot3      core.Value
	FId4       core.Value
}

func (*MethodPhotosUpdateProfilePhoto_09E82039) TLID() uint32   { return 0x09e82039 }
func (*MethodPhotosUpdateProfilePhoto_09E82039) TLName() string { return "photos.updateProfilePhoto" }
func NewMethodPhotosUpdateProfilePhoto_09E82039() *MethodPhotosUpdateProfilePhoto_09E82039 {
	return &MethodPhotosUpdateProfilePhoto_09E82039{}
}

type MethodPhotosUploadContactProfilePhoto_E14C4A71 struct {
	FFlags1            uint32
	FSuggest2          bool
	FSave3             bool
	FUserId4           core.Value
	FFile5             core.Value
	FVideo6            core.Value
	FVideoStartTs7     *float64
	FVideoEmojiMarkup8 core.Value
}

func (*MethodPhotosUploadContactProfilePhoto_E14C4A71) TLID() uint32 { return 0xe14c4a71 }
func (*MethodPhotosUploadContactProfilePhoto_E14C4A71) TLName() string {
	return "photos.uploadContactProfilePhoto"
}
func NewMethodPhotosUploadContactProfilePhoto_E14C4A71() *MethodPhotosUploadContactProfilePhoto_E14C4A71 {
	return &MethodPhotosUploadContactProfilePhoto_E14C4A71{}
}

type MethodPhotosUploadProfilePhoto_0388A3B5 struct {
	FFlags1            uint32
	FFallback2         bool
	FBot3              core.Value
	FFile4             core.Value
	FVideo5            core.Value
	FVideoStartTs6     *float64
	FVideoEmojiMarkup7 core.Value
}

func (*MethodPhotosUploadProfilePhoto_0388A3B5) TLID() uint32   { return 0x0388a3b5 }
func (*MethodPhotosUploadProfilePhoto_0388A3B5) TLName() string { return "photos.uploadProfilePhoto" }
func NewMethodPhotosUploadProfilePhoto_0388A3B5() *MethodPhotosUploadProfilePhoto_0388A3B5 {
	return &MethodPhotosUploadProfilePhoto_0388A3B5{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "photos.deletePhotos", Constructor: 0x87cf7f2f, Result: "Vector<long>", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<InputPhoto>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodPhotosDeletePhotos_87CF7F2F{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photos.getUserPhotos", Constructor: 0x91cd32a8, Result: "photos.Photos", Function: true, Fields: []core.Field{{Name: "user_id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "offset", Type: "int", Flag: -1, Index: 1}, {Name: "max_id", Type: "long", Flag: -1, Index: 2}, {Name: "limit", Type: "int", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhotosGetUserPhotos_91CD32A8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photos.photo", Constructor: 0x20212ca8, Result: "photos.Photo", Function: false, Fields: []core.Field{{Name: "photo", Type: "Photo", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPhotosPhoto_20212CA8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photos.photos", Constructor: 0x8dca6aa5, Result: "photos.Photos", Function: false, Fields: []core.Field{{Name: "photos", Type: "Vector<Photo>", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorPhotosPhotos_8DCA6AA5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photos.photosSlice", Constructor: 0x15051f54, Result: "photos.Photos", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "photos", Type: "Vector<Photo>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorPhotosPhotosSlice_15051F54{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photos.updateProfilePhoto", Constructor: 0x09e82039, Result: "photos.Photo", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "fallback", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "bot", Type: "flags.1?InputUser", Flag: 1, Index: 2}, {Name: "id", Type: "InputPhoto", Flag: -1, Index: 3}}}, func() core.Value { return &MethodPhotosUpdateProfilePhoto_09E82039{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photos.uploadContactProfilePhoto", Constructor: 0xe14c4a71, Result: "photos.Photo", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "suggest", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "save", Type: "flags.4?true", Flag: 4, Index: 2}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 3}, {Name: "file", Type: "flags.0?InputFile", Flag: 0, Index: 4}, {Name: "video", Type: "flags.1?InputFile", Flag: 1, Index: 5}, {Name: "video_start_ts", Type: "flags.2?double", Flag: 2, Index: 6}, {Name: "video_emoji_markup", Type: "flags.5?VideoSize", Flag: 5, Index: 7}}}, func() core.Value { return &MethodPhotosUploadContactProfilePhoto_E14C4A71{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "photos.uploadProfilePhoto", Constructor: 0x0388a3b5, Result: "photos.Photo", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "fallback", Type: "flags.3?true", Flag: 3, Index: 1}, {Name: "bot", Type: "flags.5?InputUser", Flag: 5, Index: 2}, {Name: "file", Type: "flags.0?InputFile", Flag: 0, Index: 3}, {Name: "video", Type: "flags.1?InputFile", Flag: 1, Index: 4}, {Name: "video_start_ts", Type: "flags.2?double", Flag: 2, Index: 5}, {Name: "video_emoji_markup", Type: "flags.4?VideoSize", Flag: 4, Index: 6}}}, func() core.Value { return &MethodPhotosUploadProfilePhoto_0388A3B5{} }); err != nil {
		return err
	}
	return nil
}
