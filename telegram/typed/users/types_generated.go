package users

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedUsersSavedMusic interface {
	core.Value
	isBoxedUsersSavedMusic()
}
type BoxedUsersUserFull interface {
	core.Value
	isBoxedUsersUserFull()
}
type BoxedUsersUsers interface {
	core.Value
	isBoxedUsersUsers()
}

type MethodUsersGetFullUser_B60F5918 struct {
	FId1 core.Value
}

func (*MethodUsersGetFullUser_B60F5918) TLID() uint32   { return 0xb60f5918 }
func (*MethodUsersGetFullUser_B60F5918) TLName() string { return "users.getFullUser" }
func NewMethodUsersGetFullUser_B60F5918() *MethodUsersGetFullUser_B60F5918 {
	return &MethodUsersGetFullUser_B60F5918{}
}

type MethodUsersGetRequirementsToContact_D89A83A3 struct {
	FId1 []core.Value
}

func (*MethodUsersGetRequirementsToContact_D89A83A3) TLID() uint32 { return 0xd89a83a3 }
func (*MethodUsersGetRequirementsToContact_D89A83A3) TLName() string {
	return "users.getRequirementsToContact"
}
func NewMethodUsersGetRequirementsToContact_D89A83A3() *MethodUsersGetRequirementsToContact_D89A83A3 {
	return &MethodUsersGetRequirementsToContact_D89A83A3{}
}

type MethodUsersGetSavedMusic_788D7FE3 struct {
	FId1     core.Value
	FOffset2 int32
	FLimit3  int32
	FHash4   int64
}

func (*MethodUsersGetSavedMusic_788D7FE3) TLID() uint32   { return 0x788d7fe3 }
func (*MethodUsersGetSavedMusic_788D7FE3) TLName() string { return "users.getSavedMusic" }
func NewMethodUsersGetSavedMusic_788D7FE3() *MethodUsersGetSavedMusic_788D7FE3 {
	return &MethodUsersGetSavedMusic_788D7FE3{}
}

type MethodUsersGetSavedMusicByID_7573A4E9 struct {
	FId1        core.Value
	FDocuments2 []core.Value
}

func (*MethodUsersGetSavedMusicByID_7573A4E9) TLID() uint32   { return 0x7573a4e9 }
func (*MethodUsersGetSavedMusicByID_7573A4E9) TLName() string { return "users.getSavedMusicByID" }
func NewMethodUsersGetSavedMusicByID_7573A4E9() *MethodUsersGetSavedMusicByID_7573A4E9 {
	return &MethodUsersGetSavedMusicByID_7573A4E9{}
}

type MethodUsersGetUsers_0D91A548 struct {
	FId1 []core.Value
}

func (*MethodUsersGetUsers_0D91A548) TLID() uint32   { return 0x0d91a548 }
func (*MethodUsersGetUsers_0D91A548) TLName() string { return "users.getUsers" }
func NewMethodUsersGetUsers_0D91A548() *MethodUsersGetUsers_0D91A548 {
	return &MethodUsersGetUsers_0D91A548{}
}

type ConstructorUsersSavedMusic_34A2F297 struct {
	FCount1     int32
	FDocuments2 []core.Value
}

func (*ConstructorUsersSavedMusic_34A2F297) TLID() uint32            { return 0x34a2f297 }
func (*ConstructorUsersSavedMusic_34A2F297) TLName() string          { return "users.savedMusic" }
func (*ConstructorUsersSavedMusic_34A2F297) isBoxedUsersSavedMusic() {}
func NewConstructorUsersSavedMusic_34A2F297() *ConstructorUsersSavedMusic_34A2F297 {
	return &ConstructorUsersSavedMusic_34A2F297{}
}

type ConstructorUsersSavedMusicNotModified_E3878AA4 struct {
	FCount1 int32
}

func (*ConstructorUsersSavedMusicNotModified_E3878AA4) TLID() uint32 { return 0xe3878aa4 }
func (*ConstructorUsersSavedMusicNotModified_E3878AA4) TLName() string {
	return "users.savedMusicNotModified"
}
func (*ConstructorUsersSavedMusicNotModified_E3878AA4) isBoxedUsersSavedMusic() {}
func NewConstructorUsersSavedMusicNotModified_E3878AA4() *ConstructorUsersSavedMusicNotModified_E3878AA4 {
	return &ConstructorUsersSavedMusicNotModified_E3878AA4{}
}

type MethodUsersSetSecureValueErrors_90C894B5 struct {
	FId1     core.Value
	FErrors2 []core.Value
}

func (*MethodUsersSetSecureValueErrors_90C894B5) TLID() uint32   { return 0x90c894b5 }
func (*MethodUsersSetSecureValueErrors_90C894B5) TLName() string { return "users.setSecureValueErrors" }
func NewMethodUsersSetSecureValueErrors_90C894B5() *MethodUsersSetSecureValueErrors_90C894B5 {
	return &MethodUsersSetSecureValueErrors_90C894B5{}
}

type MethodUsersSuggestBirthday_FC533372 struct {
	FId1       core.Value
	FBirthday2 core.Value
}

func (*MethodUsersSuggestBirthday_FC533372) TLID() uint32   { return 0xfc533372 }
func (*MethodUsersSuggestBirthday_FC533372) TLName() string { return "users.suggestBirthday" }
func NewMethodUsersSuggestBirthday_FC533372() *MethodUsersSuggestBirthday_FC533372 {
	return &MethodUsersSuggestBirthday_FC533372{}
}

type ConstructorUsersUserFull_3B6D152E struct {
	FFullUser1 core.Value
	FChats2    []core.Value
	FUsers3    []core.Value
}

func (*ConstructorUsersUserFull_3B6D152E) TLID() uint32          { return 0x3b6d152e }
func (*ConstructorUsersUserFull_3B6D152E) TLName() string        { return "users.userFull" }
func (*ConstructorUsersUserFull_3B6D152E) isBoxedUsersUserFull() {}
func NewConstructorUsersUserFull_3B6D152E() *ConstructorUsersUserFull_3B6D152E {
	return &ConstructorUsersUserFull_3B6D152E{}
}

type ConstructorUsersUsers_62D706B8 struct {
	FUsers1 []core.Value
}

func (*ConstructorUsersUsers_62D706B8) TLID() uint32       { return 0x62d706b8 }
func (*ConstructorUsersUsers_62D706B8) TLName() string     { return "users.users" }
func (*ConstructorUsersUsers_62D706B8) isBoxedUsersUsers() {}
func NewConstructorUsersUsers_62D706B8() *ConstructorUsersUsers_62D706B8 {
	return &ConstructorUsersUsers_62D706B8{}
}

type ConstructorUsersUsersSlice_315A4974 struct {
	FCount1 int32
	FUsers2 []core.Value
}

func (*ConstructorUsersUsersSlice_315A4974) TLID() uint32       { return 0x315a4974 }
func (*ConstructorUsersUsersSlice_315A4974) TLName() string     { return "users.usersSlice" }
func (*ConstructorUsersUsersSlice_315A4974) isBoxedUsersUsers() {}
func NewConstructorUsersUsersSlice_315A4974() *ConstructorUsersUsersSlice_315A4974 {
	return &ConstructorUsersUsersSlice_315A4974{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "users.getFullUser", Constructor: 0xb60f5918, Result: "users.UserFull", Function: true, Fields: []core.Field{{Name: "id", Type: "InputUser", Flag: -1, Index: 0}}}, func() core.Value { return &MethodUsersGetFullUser_B60F5918{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.getRequirementsToContact", Constructor: 0xd89a83a3, Result: "Vector<RequirementToContact>", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<InputUser>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodUsersGetRequirementsToContact_D89A83A3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.getSavedMusic", Constructor: 0x788d7fe3, Result: "users.SavedMusic", Function: true, Fields: []core.Field{{Name: "id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "offset", Type: "int", Flag: -1, Index: 1}, {Name: "limit", Type: "int", Flag: -1, Index: 2}, {Name: "hash", Type: "long", Flag: -1, Index: 3}}}, func() core.Value { return &MethodUsersGetSavedMusic_788D7FE3{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.getSavedMusicByID", Constructor: 0x7573a4e9, Result: "users.SavedMusic", Function: true, Fields: []core.Field{{Name: "id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "documents", Type: "Vector<InputDocument>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodUsersGetSavedMusicByID_7573A4E9{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.getUsers", Constructor: 0x0d91a548, Result: "Vector<User>", Function: true, Fields: []core.Field{{Name: "id", Type: "Vector<InputUser>", Flag: -1, Index: 0}}}, func() core.Value { return &MethodUsersGetUsers_0D91A548{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.savedMusic", Constructor: 0x34a2f297, Result: "users.SavedMusic", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "documents", Type: "Vector<Document>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUsersSavedMusic_34A2F297{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.savedMusicNotModified", Constructor: 0xe3878aa4, Result: "users.SavedMusic", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUsersSavedMusicNotModified_E3878AA4{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.setSecureValueErrors", Constructor: 0x90c894b5, Result: "Bool", Function: true, Fields: []core.Field{{Name: "id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "errors", Type: "Vector<SecureValueError>", Flag: -1, Index: 1}}}, func() core.Value { return &MethodUsersSetSecureValueErrors_90C894B5{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.suggestBirthday", Constructor: 0xfc533372, Result: "Updates", Function: true, Fields: []core.Field{{Name: "id", Type: "InputUser", Flag: -1, Index: 0}, {Name: "birthday", Type: "Birthday", Flag: -1, Index: 1}}}, func() core.Value { return &MethodUsersSuggestBirthday_FC533372{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.userFull", Constructor: 0x3b6d152e, Result: "users.UserFull", Function: false, Fields: []core.Field{{Name: "full_user", Type: "UserFull", Flag: -1, Index: 0}, {Name: "chats", Type: "Vector<Chat>", Flag: -1, Index: 1}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 2}}}, func() core.Value { return &ConstructorUsersUserFull_3B6D152E{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.users", Constructor: 0x62d706b8, Result: "users.Users", Function: false, Fields: []core.Field{{Name: "users", Type: "Vector<User>", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorUsersUsers_62D706B8{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "users.usersSlice", Constructor: 0x315a4974, Result: "users.Users", Function: false, Fields: []core.Field{{Name: "count", Type: "int", Flag: -1, Index: 0}, {Name: "users", Type: "Vector<User>", Flag: -1, Index: 1}}}, func() core.Value { return &ConstructorUsersUsersSlice_315A4974{} }); err != nil {
		return err
	}
	return nil
}
