package stickers

import core "github.com/i-execute/GTG/telegram/tltyped"

type BoxedStickersSuggestedShortName interface {
	core.Value
	isBoxedStickersSuggestedShortName()
}

type MethodStickersAddStickerToSet_8653FEBE struct {
	FStickerset1 core.Value
	FSticker2    core.Value
}

func (*MethodStickersAddStickerToSet_8653FEBE) TLID() uint32   { return 0x8653febe }
func (*MethodStickersAddStickerToSet_8653FEBE) TLName() string { return "stickers.addStickerToSet" }
func NewMethodStickersAddStickerToSet_8653FEBE() *MethodStickersAddStickerToSet_8653FEBE {
	return &MethodStickersAddStickerToSet_8653FEBE{}
}

type MethodStickersChangeSticker_F5537EBC struct {
	FFlags1      uint32
	FSticker2    core.Value
	FEmoji3      *core.String
	FMaskCoords4 core.Value
	FKeywords5   *core.String
}

func (*MethodStickersChangeSticker_F5537EBC) TLID() uint32   { return 0xf5537ebc }
func (*MethodStickersChangeSticker_F5537EBC) TLName() string { return "stickers.changeSticker" }
func NewMethodStickersChangeSticker_F5537EBC() *MethodStickersChangeSticker_F5537EBC {
	return &MethodStickersChangeSticker_F5537EBC{}
}

type MethodStickersChangeStickerPosition_FFB6D4CA struct {
	FSticker1  core.Value
	FPosition2 int32
}

func (*MethodStickersChangeStickerPosition_FFB6D4CA) TLID() uint32 { return 0xffb6d4ca }
func (*MethodStickersChangeStickerPosition_FFB6D4CA) TLName() string {
	return "stickers.changeStickerPosition"
}
func NewMethodStickersChangeStickerPosition_FFB6D4CA() *MethodStickersChangeStickerPosition_FFB6D4CA {
	return &MethodStickersChangeStickerPosition_FFB6D4CA{}
}

type MethodStickersCheckShortName_284B3639 struct {
	FShortName1 core.String
}

func (*MethodStickersCheckShortName_284B3639) TLID() uint32   { return 0x284b3639 }
func (*MethodStickersCheckShortName_284B3639) TLName() string { return "stickers.checkShortName" }
func NewMethodStickersCheckShortName_284B3639() *MethodStickersCheckShortName_284B3639 {
	return &MethodStickersCheckShortName_284B3639{}
}

type MethodStickersCreateStickerSet_9021AB67 struct {
	FFlags1     uint32
	FMasks2     bool
	FEmojis3    bool
	FTextColor4 bool
	FUserId5    core.Value
	FTitle6     core.String
	FShortName7 core.String
	FThumb8     core.Value
	FStickers9  []core.Value
	FSoftware10 *core.String
}

func (*MethodStickersCreateStickerSet_9021AB67) TLID() uint32   { return 0x9021ab67 }
func (*MethodStickersCreateStickerSet_9021AB67) TLName() string { return "stickers.createStickerSet" }
func NewMethodStickersCreateStickerSet_9021AB67() *MethodStickersCreateStickerSet_9021AB67 {
	return &MethodStickersCreateStickerSet_9021AB67{}
}

type MethodStickersDeleteStickerSet_87704394 struct {
	FStickerset1 core.Value
}

func (*MethodStickersDeleteStickerSet_87704394) TLID() uint32   { return 0x87704394 }
func (*MethodStickersDeleteStickerSet_87704394) TLName() string { return "stickers.deleteStickerSet" }
func NewMethodStickersDeleteStickerSet_87704394() *MethodStickersDeleteStickerSet_87704394 {
	return &MethodStickersDeleteStickerSet_87704394{}
}

type MethodStickersRemoveStickerFromSet_F7760F51 struct {
	FSticker1 core.Value
}

func (*MethodStickersRemoveStickerFromSet_F7760F51) TLID() uint32 { return 0xf7760f51 }
func (*MethodStickersRemoveStickerFromSet_F7760F51) TLName() string {
	return "stickers.removeStickerFromSet"
}
func NewMethodStickersRemoveStickerFromSet_F7760F51() *MethodStickersRemoveStickerFromSet_F7760F51 {
	return &MethodStickersRemoveStickerFromSet_F7760F51{}
}

type MethodStickersRenameStickerSet_124B1C00 struct {
	FStickerset1 core.Value
	FTitle2      core.String
}

func (*MethodStickersRenameStickerSet_124B1C00) TLID() uint32   { return 0x124b1c00 }
func (*MethodStickersRenameStickerSet_124B1C00) TLName() string { return "stickers.renameStickerSet" }
func NewMethodStickersRenameStickerSet_124B1C00() *MethodStickersRenameStickerSet_124B1C00 {
	return &MethodStickersRenameStickerSet_124B1C00{}
}

type MethodStickersReplaceSticker_4696459A struct {
	FSticker1    core.Value
	FNewSticker2 core.Value
}

func (*MethodStickersReplaceSticker_4696459A) TLID() uint32   { return 0x4696459a }
func (*MethodStickersReplaceSticker_4696459A) TLName() string { return "stickers.replaceSticker" }
func NewMethodStickersReplaceSticker_4696459A() *MethodStickersReplaceSticker_4696459A {
	return &MethodStickersReplaceSticker_4696459A{}
}

type MethodStickersSetStickerSetThumb_A76A5392 struct {
	FFlags1           uint32
	FStickerset2      core.Value
	FThumb3           core.Value
	FThumbDocumentId4 *int64
}

func (*MethodStickersSetStickerSetThumb_A76A5392) TLID() uint32 { return 0xa76a5392 }
func (*MethodStickersSetStickerSetThumb_A76A5392) TLName() string {
	return "stickers.setStickerSetThumb"
}
func NewMethodStickersSetStickerSetThumb_A76A5392() *MethodStickersSetStickerSetThumb_A76A5392 {
	return &MethodStickersSetStickerSetThumb_A76A5392{}
}

type MethodStickersSuggestShortName_4DAFC503 struct {
	FTitle1 core.String
}

func (*MethodStickersSuggestShortName_4DAFC503) TLID() uint32   { return 0x4dafc503 }
func (*MethodStickersSuggestShortName_4DAFC503) TLName() string { return "stickers.suggestShortName" }
func NewMethodStickersSuggestShortName_4DAFC503() *MethodStickersSuggestShortName_4DAFC503 {
	return &MethodStickersSuggestShortName_4DAFC503{}
}

type ConstructorStickersSuggestedShortName_85FEA03F struct {
	FShortName1 core.String
}

func (*ConstructorStickersSuggestedShortName_85FEA03F) TLID() uint32 { return 0x85fea03f }
func (*ConstructorStickersSuggestedShortName_85FEA03F) TLName() string {
	return "stickers.suggestedShortName"
}
func (*ConstructorStickersSuggestedShortName_85FEA03F) isBoxedStickersSuggestedShortName() {}
func NewConstructorStickersSuggestedShortName_85FEA03F() *ConstructorStickersSuggestedShortName_85FEA03F {
	return &ConstructorStickersSuggestedShortName_85FEA03F{}
}

func Register(registry *core.Registry) error {
	if err := registry.Register(core.Descriptor{Name: "stickers.addStickerToSet", Constructor: 0x8653febe, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "sticker", Type: "InputStickerSetItem", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStickersAddStickerToSet_8653FEBE{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.changeSticker", Constructor: 0xf5537ebc, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "sticker", Type: "InputDocument", Flag: -1, Index: 1}, {Name: "emoji", Type: "flags.0?string", Flag: 0, Index: 2}, {Name: "mask_coords", Type: "flags.1?MaskCoords", Flag: 1, Index: 3}, {Name: "keywords", Type: "flags.2?string", Flag: 2, Index: 4}}}, func() core.Value { return &MethodStickersChangeSticker_F5537EBC{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.changeStickerPosition", Constructor: 0xffb6d4ca, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "sticker", Type: "InputDocument", Flag: -1, Index: 0}, {Name: "position", Type: "int", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStickersChangeStickerPosition_FFB6D4CA{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.checkShortName", Constructor: 0x284b3639, Result: "Bool", Function: true, Fields: []core.Field{{Name: "short_name", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStickersCheckShortName_284B3639{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.createStickerSet", Constructor: 0x9021ab67, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "masks", Type: "flags.0?true", Flag: 0, Index: 1}, {Name: "emojis", Type: "flags.5?true", Flag: 5, Index: 2}, {Name: "text_color", Type: "flags.6?true", Flag: 6, Index: 3}, {Name: "user_id", Type: "InputUser", Flag: -1, Index: 4}, {Name: "title", Type: "string", Flag: -1, Index: 5}, {Name: "short_name", Type: "string", Flag: -1, Index: 6}, {Name: "thumb", Type: "flags.2?InputDocument", Flag: 2, Index: 7}, {Name: "stickers", Type: "Vector<InputStickerSetItem>", Flag: -1, Index: 8}, {Name: "software", Type: "flags.3?string", Flag: 3, Index: 9}}}, func() core.Value { return &MethodStickersCreateStickerSet_9021AB67{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.deleteStickerSet", Constructor: 0x87704394, Result: "Bool", Function: true, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStickersDeleteStickerSet_87704394{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.removeStickerFromSet", Constructor: 0xf7760f51, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "sticker", Type: "InputDocument", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStickersRemoveStickerFromSet_F7760F51{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.renameStickerSet", Constructor: 0x124b1c00, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 0}, {Name: "title", Type: "string", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStickersRenameStickerSet_124B1C00{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.replaceSticker", Constructor: 0x4696459a, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "sticker", Type: "InputDocument", Flag: -1, Index: 0}, {Name: "new_sticker", Type: "InputStickerSetItem", Flag: -1, Index: 1}}}, func() core.Value { return &MethodStickersReplaceSticker_4696459A{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.setStickerSetThumb", Constructor: 0xa76a5392, Result: "messages.StickerSet", Function: true, Fields: []core.Field{{Name: "flags", Type: "#", Flag: -1, Index: 0}, {Name: "stickerset", Type: "InputStickerSet", Flag: -1, Index: 1}, {Name: "thumb", Type: "flags.0?InputDocument", Flag: 0, Index: 2}, {Name: "thumb_document_id", Type: "flags.1?long", Flag: 1, Index: 3}}}, func() core.Value { return &MethodStickersSetStickerSetThumb_A76A5392{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.suggestShortName", Constructor: 0x4dafc503, Result: "stickers.SuggestedShortName", Function: true, Fields: []core.Field{{Name: "title", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &MethodStickersSuggestShortName_4DAFC503{} }); err != nil {
		return err
	}
	if err := registry.Register(core.Descriptor{Name: "stickers.suggestedShortName", Constructor: 0x85fea03f, Result: "stickers.SuggestedShortName", Function: false, Fields: []core.Field{{Name: "short_name", Type: "string", Flag: -1, Index: 0}}}, func() core.Value { return &ConstructorStickersSuggestedShortName_85FEA03F{} }); err != nil {
		return err
	}
	return nil
}
