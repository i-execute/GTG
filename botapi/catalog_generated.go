package botapi

import (
	"context"
	"encoding/json"
)

const GeneratedSchemaDigest = "28c6b1296b82adeb3b7e9bc49bfe1e1773abb1e997dc1af479b081db62bad41d"

const GeneratedSchemaRevision = "November 22, 2026"

type AcceptedGiftTypes struct {
	GiftsFromChannels   bool `json:"gifts_from_channels"`
	LimitedGifts        bool `json:"limited_gifts"`
	PremiumSubscription bool `json:"premium_subscription"`
	UniqueGifts         bool `json:"unique_gifts"`
	UnlimitedGifts      bool `json:"unlimited_gifts"`
}

type AffiliateInfo struct {
	AffiliateChat      *Chat  `json:"affiliate_chat,omitempty"`
	AffiliateUser      *User  `json:"affiliate_user,omitempty"`
	Amount             int64  `json:"amount"`
	CommissionPerMille int64  `json:"commission_per_mille"`
	NanostarAmount     *int64 `json:"nanostar_amount,omitempty"`
}

type Animation struct {
	Duration     int64      `json:"duration"`
	FileID       string     `json:"file_id"`
	FileName     *string    `json:"file_name,omitempty"`
	FileSize     *int64     `json:"file_size,omitempty"`
	FileUniqueID string     `json:"file_unique_id"`
	Height       int64      `json:"height"`
	MimeType     *string    `json:"mime_type,omitempty"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
	Width        int64      `json:"width"`
}

type AreaPosition struct {
	CornerRadiusPercentage float64 `json:"corner_radius_percentage"`
	HeightPercentage       float64 `json:"height_percentage"`
	RotationAngle          float64 `json:"rotation_angle"`
	WidthPercentage        float64 `json:"width_percentage"`
	XPercentage            float64 `json:"x_percentage"`
	YPercentage            float64 `json:"y_percentage"`
}

type Audio struct {
	Duration     int64      `json:"duration"`
	FileID       string     `json:"file_id"`
	FileName     *string    `json:"file_name,omitempty"`
	FileSize     *int64     `json:"file_size,omitempty"`
	FileUniqueID string     `json:"file_unique_id"`
	MimeType     *string    `json:"mime_type,omitempty"`
	Performer    *string    `json:"performer,omitempty"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
	Title        *string    `json:"title,omitempty"`
}

type BackgroundFillFreeformGradient struct {
	Colors []int64 `json:"colors"`
	Type   string  `json:"type"`
}

type BackgroundFillGradient struct {
	BottomColor   int64  `json:"bottom_color"`
	RotationAngle int64  `json:"rotation_angle"`
	TopColor      int64  `json:"top_color"`
	Type          string `json:"type"`
}

type BackgroundFillSolid struct {
	Color int64  `json:"color"`
	Type  string `json:"type"`
}

type BackgroundTypeChatTheme struct {
	ThemeName string `json:"theme_name"`
	Type      string `json:"type"`
}

type BackgroundTypeFill struct {
	DarkThemeDimming int64          `json:"dark_theme_dimming"`
	Fill             BackgroundFill `json:"fill"`
	Type             string         `json:"type"`
}

func (v *BackgroundTypeFill) UnmarshalJSON(data []byte) error {
	type plain BackgroundTypeFill
	in := struct {
		*plain
		Fill json.RawMessage `json:"fill"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Fill) > 0 {
		decoded, err := decodeObjectUnion(in.Fill, DecodeBackgroundFill)
		if err != nil {
			return err
		}
		v.Fill = decoded
	}
	return nil
}

type BackgroundTypePattern struct {
	Document   Document       `json:"document"`
	Fill       BackgroundFill `json:"fill"`
	Intensity  int64          `json:"intensity"`
	IsInverted *bool          `json:"is_inverted,omitempty"`
	IsMoving   *bool          `json:"is_moving,omitempty"`
	Type       string         `json:"type"`
}

func (v *BackgroundTypePattern) UnmarshalJSON(data []byte) error {
	type plain BackgroundTypePattern
	in := struct {
		*plain
		Fill json.RawMessage `json:"fill"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Fill) > 0 {
		decoded, err := decodeObjectUnion(in.Fill, DecodeBackgroundFill)
		if err != nil {
			return err
		}
		v.Fill = decoded
	}
	return nil
}

type BackgroundTypeWallpaper struct {
	DarkThemeDimming int64    `json:"dark_theme_dimming"`
	Document         Document `json:"document"`
	IsBlurred        *bool    `json:"is_blurred,omitempty"`
	IsMoving         *bool    `json:"is_moving,omitempty"`
	Type             string   `json:"type"`
}

type Birthdate struct {
	Day   int64  `json:"day"`
	Month int64  `json:"month"`
	Year  *int64 `json:"year,omitempty"`
}

type BotAccessSettings struct {
	AddedUsers         *[]User `json:"added_users,omitempty"`
	IsAccessRestricted bool    `json:"is_access_restricted"`
}

type BotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
	IsEphemeral *bool  `json:"is_ephemeral,omitempty"`
}

type BotCommandScopeAllChatAdministrators struct {
	Type string `json:"type"`
}

type BotCommandScopeAllGroupChats struct {
	Type string `json:"type"`
}

type BotCommandScopeAllPrivateChats struct {
	Type string `json:"type"`
}

type BotCommandScopeChat struct {
	ChatID json.RawMessage `json:"chat_id"`
	Type   string          `json:"type"`
}

type BotCommandScopeChatAdministrators struct {
	ChatID json.RawMessage `json:"chat_id"`
	Type   string          `json:"type"`
}

type BotCommandScopeChatMember struct {
	ChatID json.RawMessage `json:"chat_id"`
	Type   string          `json:"type"`
	UserID int64           `json:"user_id"`
}

type BotCommandScopeDefault struct {
	Type string `json:"type"`
}

type BotDescription struct {
	Description string `json:"description"`
}

type BotFullInfo struct {
	ActiveUsernames            *[]string `json:"active_usernames,omitempty"`
	AllowsUsersToCreateTopics  bool      `json:"allows_users_to_create_topics"`
	CanConnectToBusiness       bool      `json:"can_connect_to_business"`
	CanJoinGroups              bool      `json:"can_join_groups"`
	CanManageBots              bool      `json:"can_manage_bots"`
	CanReadAllGroupMessages    bool      `json:"can_read_all_group_messages"`
	FirstName                  string    `json:"first_name"`
	HasMainWebApp              bool      `json:"has_main_web_app"`
	HasTopicSidebar            bool      `json:"has_topic_sidebar"`
	HasTopicsEnabled           bool      `json:"has_topics_enabled"`
	ID                         int64     `json:"id"`
	InlineQueryPlaceholder     *string   `json:"inline_query_placeholder,omitempty"`
	IsBot                      bool      `json:"is_bot"`
	NeedsInlineQueryLocation   bool      `json:"needs_inline_query_location"`
	SupportsGuestQueries       bool      `json:"supports_guest_queries"`
	SupportsInlineQueries      bool      `json:"supports_inline_queries"`
	SupportsJoinRequestQueries bool      `json:"supports_join_request_queries"`
	Username                   *string   `json:"username,omitempty"`
}

type BotName struct {
	Name string `json:"name"`
}

type BotShortDescription struct {
	ShortDescription string `json:"short_description"`
}

type BotSubscriptionUpdated struct {
	InvoicePayload string `json:"invoice_payload"`
	State          string `json:"state"`
	User           User   `json:"user"`
}

type BusinessBotRights struct {
	CanChangeGiftSettings      *bool `json:"can_change_gift_settings,omitempty"`
	CanConvertGiftsToStars     *bool `json:"can_convert_gifts_to_stars,omitempty"`
	CanDeleteAllMessages       *bool `json:"can_delete_all_messages,omitempty"`
	CanDeleteSentMessages      *bool `json:"can_delete_sent_messages,omitempty"`
	CanEditBio                 *bool `json:"can_edit_bio,omitempty"`
	CanEditName                *bool `json:"can_edit_name,omitempty"`
	CanEditProfilePhoto        *bool `json:"can_edit_profile_photo,omitempty"`
	CanEditUsername            *bool `json:"can_edit_username,omitempty"`
	CanManageStories           *bool `json:"can_manage_stories,omitempty"`
	CanReadMessages            *bool `json:"can_read_messages,omitempty"`
	CanReply                   *bool `json:"can_reply,omitempty"`
	CanTransferAndUpgradeGifts *bool `json:"can_transfer_and_upgrade_gifts,omitempty"`
	CanTransferStars           *bool `json:"can_transfer_stars,omitempty"`
	CanViewGiftsAndStars       *bool `json:"can_view_gifts_and_stars,omitempty"`
}

type BusinessConnection struct {
	Date       int64              `json:"date"`
	ID         string             `json:"id"`
	IsEnabled  bool               `json:"is_enabled"`
	Rights     *BusinessBotRights `json:"rights,omitempty"`
	User       User               `json:"user"`
	UserChatID int64              `json:"user_chat_id"`
}

type BusinessIntro struct {
	Message *string  `json:"message,omitempty"`
	Sticker *Sticker `json:"sticker,omitempty"`
	Title   *string  `json:"title,omitempty"`
}

type BusinessLocation struct {
	Address  string    `json:"address"`
	Location *Location `json:"location,omitempty"`
}

type BusinessMessagesDeleted struct {
	BusinessConnectionID string  `json:"business_connection_id"`
	Chat                 Chat    `json:"chat"`
	MessageIds           []int64 `json:"message_ids"`
}

type BusinessOpeningHours struct {
	OpeningHours []BusinessOpeningHoursInterval `json:"opening_hours"`
	TimeZoneName string                         `json:"time_zone_name"`
}

type BusinessOpeningHoursInterval struct {
	ClosingMinute int64 `json:"closing_minute"`
	OpeningMinute int64 `json:"opening_minute"`
}

type CallbackGame struct {
}

type CallbackQuery struct {
	ChatInstance    string                   `json:"chat_instance"`
	Data            *string                  `json:"data,omitempty"`
	From            User                     `json:"from"`
	GameShortName   *string                  `json:"game_short_name,omitempty"`
	ID              string                   `json:"id"`
	InlineMessageID *string                  `json:"inline_message_id,omitempty"`
	Message         MaybeInaccessibleMessage `json:"message,omitempty"`
}

func (v *CallbackQuery) UnmarshalJSON(data []byte) error {
	type plain CallbackQuery
	in := struct {
		*plain
		Message json.RawMessage `json:"message"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Message) > 0 {
		decoded, err := decodeObjectUnion(in.Message, DecodeMaybeInaccessibleMessage)
		if err != nil {
			return err
		}
		v.Message = decoded
	}
	return nil
}

type Chat struct {
	FirstName        *string `json:"first_name,omitempty"`
	ID               int64   `json:"id"`
	IsDirectMessages *bool   `json:"is_direct_messages,omitempty"`
	IsForum          *bool   `json:"is_forum,omitempty"`
	LastName         *string `json:"last_name,omitempty"`
	Title            *string `json:"title,omitempty"`
	Type             string  `json:"type"`
	Username         *string `json:"username,omitempty"`
}

type ChatAdministratorRights struct {
	CanChangeInfo           bool  `json:"can_change_info"`
	CanDeleteMessages       bool  `json:"can_delete_messages"`
	CanDeleteStories        bool  `json:"can_delete_stories"`
	CanEditMessages         *bool `json:"can_edit_messages,omitempty"`
	CanEditStories          bool  `json:"can_edit_stories"`
	CanInviteUsers          bool  `json:"can_invite_users"`
	CanManageChat           bool  `json:"can_manage_chat"`
	CanManageDirectMessages *bool `json:"can_manage_direct_messages,omitempty"`
	CanManageTags           *bool `json:"can_manage_tags,omitempty"`
	CanManageTopics         *bool `json:"can_manage_topics,omitempty"`
	CanManageVideoChats     bool  `json:"can_manage_video_chats"`
	CanPinMessages          *bool `json:"can_pin_messages,omitempty"`
	CanPostMessages         *bool `json:"can_post_messages,omitempty"`
	CanPostStories          bool  `json:"can_post_stories"`
	CanPromoteMembers       bool  `json:"can_promote_members"`
	CanRestrictMembers      bool  `json:"can_restrict_members"`
	CanSendWelcomeMessages  bool  `json:"can_send_welcome_messages"`
	IsAnonymous             bool  `json:"is_anonymous"`
}

type ChatBackground struct {
	Type BackgroundType `json:"type"`
}

func (v *ChatBackground) UnmarshalJSON(data []byte) error {
	type plain ChatBackground
	in := struct {
		*plain
		Type json.RawMessage `json:"type"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Type) > 0 {
		decoded, err := decodeObjectUnion(in.Type, DecodeBackgroundType)
		if err != nil {
			return err
		}
		v.Type = decoded
	}
	return nil
}

type ChatBoost struct {
	AddDate        int64           `json:"add_date"`
	BoostID        string          `json:"boost_id"`
	ExpirationDate int64           `json:"expiration_date"`
	Source         ChatBoostSource `json:"source"`
}

func (v *ChatBoost) UnmarshalJSON(data []byte) error {
	type plain ChatBoost
	in := struct {
		*plain
		Source json.RawMessage `json:"source"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Source) > 0 {
		decoded, err := decodeObjectUnion(in.Source, DecodeChatBoostSource)
		if err != nil {
			return err
		}
		v.Source = decoded
	}
	return nil
}

type ChatBoostAdded struct {
	BoostCount int64 `json:"boost_count"`
}

type ChatBoostRemoved struct {
	BoostID    string          `json:"boost_id"`
	Chat       Chat            `json:"chat"`
	RemoveDate int64           `json:"remove_date"`
	Source     ChatBoostSource `json:"source"`
}

func (v *ChatBoostRemoved) UnmarshalJSON(data []byte) error {
	type plain ChatBoostRemoved
	in := struct {
		*plain
		Source json.RawMessage `json:"source"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Source) > 0 {
		decoded, err := decodeObjectUnion(in.Source, DecodeChatBoostSource)
		if err != nil {
			return err
		}
		v.Source = decoded
	}
	return nil
}

type ChatBoostSourceGiftCode struct {
	Source string `json:"source"`
	User   User   `json:"user"`
}

type ChatBoostSourceGiveaway struct {
	GiveawayMessageID int64  `json:"giveaway_message_id"`
	IsUnclaimed       *bool  `json:"is_unclaimed,omitempty"`
	PrizeStarCount    *int64 `json:"prize_star_count,omitempty"`
	Source            string `json:"source"`
	User              *User  `json:"user,omitempty"`
}

type ChatBoostSourcePremium struct {
	Source string `json:"source"`
	User   User   `json:"user"`
}

type ChatBoostUpdated struct {
	Boost ChatBoost `json:"boost"`
	Chat  Chat      `json:"chat"`
}

type ChatFullInfo struct {
	AccentColorID                      int64                 `json:"accent_color_id"`
	AcceptedGiftTypes                  AcceptedGiftTypes     `json:"accepted_gift_types"`
	ActiveUsernames                    *[]string             `json:"active_usernames,omitempty"`
	AvailableReactions                 []ReactionType        `json:"available_reactions,omitempty"`
	BackgroundCustomEmojiID            *string               `json:"background_custom_emoji_id,omitempty"`
	Bio                                *string               `json:"bio,omitempty"`
	Birthdate                          *Birthdate            `json:"birthdate,omitempty"`
	BusinessIntro                      *BusinessIntro        `json:"business_intro,omitempty"`
	BusinessLocation                   *BusinessLocation     `json:"business_location,omitempty"`
	BusinessOpeningHours               *BusinessOpeningHours `json:"business_opening_hours,omitempty"`
	CanSendPaidMedia                   *bool                 `json:"can_send_paid_media,omitempty"`
	CanSetStickerSet                   *bool                 `json:"can_set_sticker_set,omitempty"`
	Community                          *Community            `json:"community,omitempty"`
	CustomEmojiStickerSetName          *string               `json:"custom_emoji_sticker_set_name,omitempty"`
	Description                        *string               `json:"description,omitempty"`
	EmojiStatusCustomEmojiID           *string               `json:"emoji_status_custom_emoji_id,omitempty"`
	EmojiStatusExpirationDate          *int64                `json:"emoji_status_expiration_date,omitempty"`
	FirstName                          *string               `json:"first_name,omitempty"`
	FirstProfileAudio                  *Audio                `json:"first_profile_audio,omitempty"`
	GuardBot                           *User                 `json:"guard_bot,omitempty"`
	HasAggressiveAntiSpamEnabled       *bool                 `json:"has_aggressive_anti_spam_enabled,omitempty"`
	HasHiddenMembers                   *bool                 `json:"has_hidden_members,omitempty"`
	HasPrivateForwards                 *bool                 `json:"has_private_forwards,omitempty"`
	HasProtectedContent                *bool                 `json:"has_protected_content,omitempty"`
	HasRestrictedVoiceAndVideoMessages *bool                 `json:"has_restricted_voice_and_video_messages,omitempty"`
	HasVisibleHistory                  *bool                 `json:"has_visible_history,omitempty"`
	ID                                 int64                 `json:"id"`
	InviteLink                         *string               `json:"invite_link,omitempty"`
	IsDirectMessages                   *bool                 `json:"is_direct_messages,omitempty"`
	IsForum                            *bool                 `json:"is_forum,omitempty"`
	JoinByRequest                      *bool                 `json:"join_by_request,omitempty"`
	JoinToSendMessages                 *bool                 `json:"join_to_send_messages,omitempty"`
	LastName                           *string               `json:"last_name,omitempty"`
	LinkedChatID                       *int64                `json:"linked_chat_id,omitempty"`
	Location                           *ChatLocation         `json:"location,omitempty"`
	MaxReactionCount                   int64                 `json:"max_reaction_count"`
	MessageAutoDeleteTime              *int64                `json:"message_auto_delete_time,omitempty"`
	PaidMessageStarCount               *int64                `json:"paid_message_star_count,omitempty"`
	ParentChat                         *Chat                 `json:"parent_chat,omitempty"`
	Permissions                        *ChatPermissions      `json:"permissions,omitempty"`
	PersonalChat                       *Chat                 `json:"personal_chat,omitempty"`
	Photo                              *ChatPhoto            `json:"photo,omitempty"`
	PinnedMessage                      *Message              `json:"pinned_message,omitempty"`
	ProfileAccentColorID               *int64                `json:"profile_accent_color_id,omitempty"`
	ProfileBackgroundCustomEmojiID     *string               `json:"profile_background_custom_emoji_id,omitempty"`
	Rating                             *UserRating           `json:"rating,omitempty"`
	ShareTheme                         ChatShareTheme        `json:"share_theme,omitempty"`
	SlowModeDelay                      *int64                `json:"slow_mode_delay,omitempty"`
	StickerSetName                     *string               `json:"sticker_set_name,omitempty"`
	Title                              *string               `json:"title,omitempty"`
	TonWalletCard                      *TonWalletCard        `json:"ton_wallet_card,omitempty"`
	Type                               string                `json:"type"`
	UniqueGiftColors                   *UniqueGiftColors     `json:"unique_gift_colors,omitempty"`
	UnrestrictBoostCount               *int64                `json:"unrestrict_boost_count,omitempty"`
	Username                           *string               `json:"username,omitempty"`
}

func (v *ChatFullInfo) UnmarshalJSON(data []byte) error {
	type plain ChatFullInfo
	in := struct {
		*plain
		AvailableReactions json.RawMessage `json:"available_reactions"`
		ShareTheme         json.RawMessage `json:"share_theme"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.AvailableReactions) > 0 {
		decoded, err := decodeObjectUnions(in.AvailableReactions, DecodeReactionType)
		if err != nil {
			return err
		}
		v.AvailableReactions = decoded
	}
	if len(in.ShareTheme) > 0 {
		decoded, err := decodeObjectUnion(in.ShareTheme, DecodeChatShareTheme)
		if err != nil {
			return err
		}
		v.ShareTheme = decoded
	}
	return nil
}

type ChatInviteLink struct {
	CreatesJoinRequest      bool    `json:"creates_join_request"`
	Creator                 User    `json:"creator"`
	ExpireDate              *int64  `json:"expire_date,omitempty"`
	InviteLink              string  `json:"invite_link"`
	IsPrimary               bool    `json:"is_primary"`
	IsRevoked               bool    `json:"is_revoked"`
	MemberLimit             *int64  `json:"member_limit,omitempty"`
	Name                    *string `json:"name,omitempty"`
	PendingJoinRequestCount *int64  `json:"pending_join_request_count,omitempty"`
	SubscriptionPeriod      *int64  `json:"subscription_period,omitempty"`
	SubscriptionPrice       *int64  `json:"subscription_price,omitempty"`
}

type ChatJoinRequest struct {
	Bio        *string         `json:"bio,omitempty"`
	Chat       Chat            `json:"chat"`
	Date       int64           `json:"date"`
	From       User            `json:"from"`
	InviteLink *ChatInviteLink `json:"invite_link,omitempty"`
	QueryID    *string         `json:"query_id,omitempty"`
	UserChatID int64           `json:"user_chat_id"`
}

type ChatLocation struct {
	Address  string   `json:"address"`
	Location Location `json:"location"`
}

type ChatMemberAdministrator struct {
	CanBeEdited             bool    `json:"can_be_edited"`
	CanChangeInfo           bool    `json:"can_change_info"`
	CanDeleteMessages       bool    `json:"can_delete_messages"`
	CanDeleteStories        bool    `json:"can_delete_stories"`
	CanEditMessages         *bool   `json:"can_edit_messages,omitempty"`
	CanEditStories          bool    `json:"can_edit_stories"`
	CanInviteUsers          bool    `json:"can_invite_users"`
	CanManageChat           bool    `json:"can_manage_chat"`
	CanManageDirectMessages *bool   `json:"can_manage_direct_messages,omitempty"`
	CanManageTags           *bool   `json:"can_manage_tags,omitempty"`
	CanManageTopics         *bool   `json:"can_manage_topics,omitempty"`
	CanManageVideoChats     bool    `json:"can_manage_video_chats"`
	CanPinMessages          *bool   `json:"can_pin_messages,omitempty"`
	CanPostMessages         *bool   `json:"can_post_messages,omitempty"`
	CanPostStories          bool    `json:"can_post_stories"`
	CanPromoteMembers       bool    `json:"can_promote_members"`
	CanRestrictMembers      bool    `json:"can_restrict_members"`
	CanSendWelcomeMessages  bool    `json:"can_send_welcome_messages"`
	CustomTitle             *string `json:"custom_title,omitempty"`
	IsAnonymous             bool    `json:"is_anonymous"`
	Status                  string  `json:"status"`
	User                    User    `json:"user"`
}

type ChatMemberBanned struct {
	Status    string `json:"status"`
	UntilDate int64  `json:"until_date"`
	User      User   `json:"user"`
}

type ChatMemberLeft struct {
	Status string `json:"status"`
	User   User   `json:"user"`
}

type ChatMemberMember struct {
	Status    string  `json:"status"`
	Tag       *string `json:"tag,omitempty"`
	UntilDate *int64  `json:"until_date,omitempty"`
	User      User    `json:"user"`
}

type ChatMemberOwner struct {
	CustomTitle *string `json:"custom_title,omitempty"`
	IsAnonymous bool    `json:"is_anonymous"`
	Status      string  `json:"status"`
	User        User    `json:"user"`
}

type ChatMemberRestricted struct {
	CanAddWebPagePreviews bool    `json:"can_add_web_page_previews"`
	CanChangeInfo         bool    `json:"can_change_info"`
	CanEditTag            bool    `json:"can_edit_tag"`
	CanInviteUsers        bool    `json:"can_invite_users"`
	CanManageTopics       bool    `json:"can_manage_topics"`
	CanPinMessages        bool    `json:"can_pin_messages"`
	CanReactToMessages    bool    `json:"can_react_to_messages"`
	CanSendAudios         bool    `json:"can_send_audios"`
	CanSendDocuments      bool    `json:"can_send_documents"`
	CanSendMessages       bool    `json:"can_send_messages"`
	CanSendOtherMessages  bool    `json:"can_send_other_messages"`
	CanSendPhotos         bool    `json:"can_send_photos"`
	CanSendPolls          bool    `json:"can_send_polls"`
	CanSendVideoNotes     bool    `json:"can_send_video_notes"`
	CanSendVideos         bool    `json:"can_send_videos"`
	CanSendVoiceNotes     bool    `json:"can_send_voice_notes"`
	IsMember              bool    `json:"is_member"`
	Status                string  `json:"status"`
	Tag                   *string `json:"tag,omitempty"`
	UntilDate             int64   `json:"until_date"`
	User                  User    `json:"user"`
}

type ChatMemberUpdated struct {
	Chat                    Chat            `json:"chat"`
	Date                    int64           `json:"date"`
	From                    User            `json:"from"`
	InviteLink              *ChatInviteLink `json:"invite_link,omitempty"`
	NewChatMember           ChatMember      `json:"new_chat_member"`
	OldChatMember           ChatMember      `json:"old_chat_member"`
	ViaChatFolderInviteLink *bool           `json:"via_chat_folder_invite_link,omitempty"`
	ViaJoinRequest          *bool           `json:"via_join_request,omitempty"`
}

func (v *ChatMemberUpdated) UnmarshalJSON(data []byte) error {
	type plain ChatMemberUpdated
	in := struct {
		*plain
		NewChatMember json.RawMessage `json:"new_chat_member"`
		OldChatMember json.RawMessage `json:"old_chat_member"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.NewChatMember) > 0 {
		decoded, err := decodeObjectUnion(in.NewChatMember, DecodeChatMember)
		if err != nil {
			return err
		}
		v.NewChatMember = decoded
	}
	if len(in.OldChatMember) > 0 {
		decoded, err := decodeObjectUnion(in.OldChatMember, DecodeChatMember)
		if err != nil {
			return err
		}
		v.OldChatMember = decoded
	}
	return nil
}

type ChatOwnerChanged struct {
	NewOwner User `json:"new_owner"`
}

type ChatOwnerLeft struct {
	NewOwner *User `json:"new_owner,omitempty"`
}

type ChatPermissions struct {
	CanAddWebPagePreviews *bool `json:"can_add_web_page_previews,omitempty"`
	CanChangeInfo         *bool `json:"can_change_info,omitempty"`
	CanEditTag            *bool `json:"can_edit_tag,omitempty"`
	CanInviteUsers        *bool `json:"can_invite_users,omitempty"`
	CanManageTopics       *bool `json:"can_manage_topics,omitempty"`
	CanPinMessages        *bool `json:"can_pin_messages,omitempty"`
	CanReactToMessages    *bool `json:"can_react_to_messages,omitempty"`
	CanSendAudios         *bool `json:"can_send_audios,omitempty"`
	CanSendDocuments      *bool `json:"can_send_documents,omitempty"`
	CanSendMessages       *bool `json:"can_send_messages,omitempty"`
	CanSendOtherMessages  *bool `json:"can_send_other_messages,omitempty"`
	CanSendPhotos         *bool `json:"can_send_photos,omitempty"`
	CanSendPolls          *bool `json:"can_send_polls,omitempty"`
	CanSendVideoNotes     *bool `json:"can_send_video_notes,omitempty"`
	CanSendVideos         *bool `json:"can_send_videos,omitempty"`
	CanSendVoiceNotes     *bool `json:"can_send_voice_notes,omitempty"`
}

type ChatPhoto struct {
	BigFileID         string `json:"big_file_id"`
	BigFileUniqueID   string `json:"big_file_unique_id"`
	SmallFileID       string `json:"small_file_id"`
	SmallFileUniqueID string `json:"small_file_unique_id"`
}

type ChatShareThemeBackdrop struct {
	Colors UniqueGiftBackdropColors `json:"colors"`
	ID     int64                    `json:"id"`
	Name   string                   `json:"name"`
}

type ChatShareThemeBackdrops struct {
	Backdrops []ChatShareThemeBackdrop `json:"backdrops"`
}

type ChatShareThemeEmoji struct {
	BackgroundBackdropID *int64      `json:"background_backdrop_id,omitempty"`
	Emojis               []EmojiType `json:"emojis"`
	Type                 string      `json:"type"`
}

func (v *ChatShareThemeEmoji) UnmarshalJSON(data []byte) error {
	type plain ChatShareThemeEmoji
	in := struct {
		*plain
		Emojis json.RawMessage `json:"emojis"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Emojis) > 0 {
		decoded, err := decodeObjectUnions(in.Emojis, DecodeEmojiType)
		if err != nil {
			return err
		}
		v.Emojis = decoded
	}
	return nil
}

type ChatShareThemeUniqueGift struct {
	Gift UniqueGift `json:"gift"`
	Type string     `json:"type"`
}

type ChatShared struct {
	ChatID    int64        `json:"chat_id"`
	Photo     *[]PhotoSize `json:"photo,omitempty"`
	RequestID int64        `json:"request_id"`
	Title     *string      `json:"title,omitempty"`
	Username  *string      `json:"username,omitempty"`
}

type Checklist struct {
	OthersCanAddTasks        *bool            `json:"others_can_add_tasks,omitempty"`
	OthersCanMarkTasksAsDone *bool            `json:"others_can_mark_tasks_as_done,omitempty"`
	Tasks                    []ChecklistTask  `json:"tasks"`
	Title                    string           `json:"title"`
	TitleEntities            *[]MessageEntity `json:"title_entities,omitempty"`
}

type ChecklistTask struct {
	CompletedByChat *Chat            `json:"completed_by_chat,omitempty"`
	CompletedByUser *User            `json:"completed_by_user,omitempty"`
	CompletionDate  *int64           `json:"completion_date,omitempty"`
	ID              int64            `json:"id"`
	Text            string           `json:"text"`
	TextEntities    *[]MessageEntity `json:"text_entities,omitempty"`
}

type ChecklistTasksAdded struct {
	ChecklistMessage *Message        `json:"checklist_message,omitempty"`
	Tasks            []ChecklistTask `json:"tasks"`
}

type ChecklistTasksDone struct {
	ChecklistMessage       *Message `json:"checklist_message,omitempty"`
	MarkedAsDoneTaskIds    *[]int64 `json:"marked_as_done_task_ids,omitempty"`
	MarkedAsNotDoneTaskIds *[]int64 `json:"marked_as_not_done_task_ids,omitempty"`
}

type ChosenInlineResult struct {
	From            User      `json:"from"`
	InlineMessageID *string   `json:"inline_message_id,omitempty"`
	Location        *Location `json:"location,omitempty"`
	Query           string    `json:"query"`
	ResultID        string    `json:"result_id"`
}

type Community struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type CommunityChatAdded struct {
	Community Community `json:"community"`
}

type CommunityChatJoined struct {
	Community Community `json:"community"`
}

type CommunityChatRemoved struct {
}

type Contact struct {
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name,omitempty"`
	PhoneNumber string  `json:"phone_number"`
	UserID      *int64  `json:"user_id,omitempty"`
	Vcard       *string `json:"vcard,omitempty"`
}

type CopyTextButton struct {
	Text string `json:"text"`
}

type Dice struct {
	Emoji string `json:"emoji"`
	Value int64  `json:"value"`
}

type DirectMessagePriceChanged struct {
	AreDirectMessagesEnabled bool   `json:"are_direct_messages_enabled"`
	DirectMessageStarCount   *int64 `json:"direct_message_star_count,omitempty"`
}

type DirectMessagesTopic struct {
	TopicID int64 `json:"topic_id"`
	User    *User `json:"user,omitempty"`
}

type DisabledButton struct {
}

type Document struct {
	FileID       string     `json:"file_id"`
	FileName     *string    `json:"file_name,omitempty"`
	FileSize     *int64     `json:"file_size,omitempty"`
	FileUniqueID string     `json:"file_unique_id"`
	MimeType     *string    `json:"mime_type,omitempty"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
}

type EmojiTypeCustomEmoji struct {
	CustomEmojiID string `json:"custom_emoji_id"`
	Type          string `json:"type"`
}

type EmojiTypeEmoji struct {
	Emoji string `json:"emoji"`
	Type  string `json:"type"`
}

type EncryptedCredentials struct {
	Data   string `json:"data"`
	Hash   string `json:"hash"`
	Secret string `json:"secret"`
}

type EncryptedPassportElement struct {
	Data        *string         `json:"data,omitempty"`
	Email       *string         `json:"email,omitempty"`
	Files       *[]PassportFile `json:"files,omitempty"`
	FrontSide   *PassportFile   `json:"front_side,omitempty"`
	Hash        string          `json:"hash"`
	PhoneNumber *string         `json:"phone_number,omitempty"`
	ReverseSide *PassportFile   `json:"reverse_side,omitempty"`
	Selfie      *PassportFile   `json:"selfie,omitempty"`
	Translation *[]PassportFile `json:"translation,omitempty"`
	Type        string          `json:"type"`
}

type EphemeralMessageParameters struct {
	CallbackQueryID             *string `json:"callback_query_id,omitempty"`
	ReceiverUserID              *int64  `json:"receiver_user_id,omitempty"`
	ReplaceCallbackQueryMessage *bool   `json:"replace_callback_query_message,omitempty"`
}

type ExternalReplyInfo struct {
	Animation          *Animation          `json:"animation,omitempty"`
	Audio              *Audio              `json:"audio,omitempty"`
	Chat               *Chat               `json:"chat,omitempty"`
	Checklist          *Checklist          `json:"checklist,omitempty"`
	Contact            *Contact            `json:"contact,omitempty"`
	Dice               *Dice               `json:"dice,omitempty"`
	Document           *Document           `json:"document,omitempty"`
	Game               *Game               `json:"game,omitempty"`
	Giveaway           *Giveaway           `json:"giveaway,omitempty"`
	GiveawayWinners    *GiveawayWinners    `json:"giveaway_winners,omitempty"`
	HasMediaSpoiler    *bool               `json:"has_media_spoiler,omitempty"`
	Invoice            *Invoice            `json:"invoice,omitempty"`
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	LivePhoto          *LivePhoto          `json:"live_photo,omitempty"`
	Location           *Location           `json:"location,omitempty"`
	MessageID          *int64              `json:"message_id,omitempty"`
	Origin             MessageOrigin       `json:"origin"`
	PaidMedia          *PaidMediaInfo      `json:"paid_media,omitempty"`
	Photo              *[]PhotoSize        `json:"photo,omitempty"`
	Poll               *Poll               `json:"poll,omitempty"`
	Sticker            *Sticker            `json:"sticker,omitempty"`
	Story              *Story              `json:"story,omitempty"`
	Venue              *Venue              `json:"venue,omitempty"`
	Video              *Video              `json:"video,omitempty"`
	VideoNote          *VideoNote          `json:"video_note,omitempty"`
	Voice              *Voice              `json:"voice,omitempty"`
	Widget             *Widget             `json:"widget,omitempty"`
}

func (v *ExternalReplyInfo) UnmarshalJSON(data []byte) error {
	type plain ExternalReplyInfo
	in := struct {
		*plain
		Origin json.RawMessage `json:"origin"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Origin) > 0 {
		decoded, err := decodeObjectUnion(in.Origin, DecodeMessageOrigin)
		if err != nil {
			return err
		}
		v.Origin = decoded
	}
	return nil
}

type File struct {
	FileID       string  `json:"file_id"`
	FilePath     *string `json:"file_path,omitempty"`
	FileSize     *int64  `json:"file_size,omitempty"`
	FileUniqueID string  `json:"file_unique_id"`
}

type ForceReply struct {
	ForceReply            bool    `json:"force_reply"`
	InputFieldPlaceholder *string `json:"input_field_placeholder,omitempty"`
	Selective             *bool   `json:"selective,omitempty"`
}

type ForumTopic struct {
	IconColor         int64   `json:"icon_color"`
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	IsNameImplicit    *bool   `json:"is_name_implicit,omitempty"`
	MessageThreadID   int64   `json:"message_thread_id"`
	Name              string  `json:"name"`
}

type ForumTopicClosed struct {
}

type ForumTopicCreated struct {
	IconColor         int64   `json:"icon_color"`
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	IsNameImplicit    *bool   `json:"is_name_implicit,omitempty"`
	Name              string  `json:"name"`
}

type ForumTopicEdited struct {
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	Name              *string `json:"name,omitempty"`
}

type ForumTopicReopened struct {
}

type Game struct {
	Animation    *Animation       `json:"animation,omitempty"`
	Description  string           `json:"description"`
	Photo        []PhotoSize      `json:"photo"`
	Text         *string          `json:"text,omitempty"`
	TextEntities *[]MessageEntity `json:"text_entities,omitempty"`
	Title        string           `json:"title"`
}

type GameHighScore struct {
	Position int64 `json:"position"`
	Score    int64 `json:"score"`
	User     User  `json:"user"`
}

type GeneralForumTopicHidden struct {
}

type GeneralForumTopicUnhidden struct {
}

type Gift struct {
	Background             *GiftBackground `json:"background,omitempty"`
	HasColors              *bool           `json:"has_colors,omitempty"`
	ID                     string          `json:"id"`
	IsPremium              *bool           `json:"is_premium,omitempty"`
	PersonalRemainingCount *int64          `json:"personal_remaining_count,omitempty"`
	PersonalTotalCount     *int64          `json:"personal_total_count,omitempty"`
	PublisherChat          *Chat           `json:"publisher_chat,omitempty"`
	RemainingCount         *int64          `json:"remaining_count,omitempty"`
	StarCount              int64           `json:"star_count"`
	Sticker                Sticker         `json:"sticker"`
	TotalCount             *int64          `json:"total_count,omitempty"`
	UniqueGiftVariantCount *int64          `json:"unique_gift_variant_count,omitempty"`
	UpgradeStarCount       *int64          `json:"upgrade_star_count,omitempty"`
}

type GiftBackground struct {
	CenterColor int64 `json:"center_color"`
	EdgeColor   int64 `json:"edge_color"`
	TextColor   int64 `json:"text_color"`
}

type GiftInfo struct {
	CanBeUpgraded           *bool            `json:"can_be_upgraded,omitempty"`
	ConvertStarCount        *int64           `json:"convert_star_count,omitempty"`
	Entities                *[]MessageEntity `json:"entities,omitempty"`
	Gift                    Gift             `json:"gift"`
	IsPrivate               *bool            `json:"is_private,omitempty"`
	IsUpgradeSeparate       *bool            `json:"is_upgrade_separate,omitempty"`
	OwnedGiftID             *string          `json:"owned_gift_id,omitempty"`
	PrepaidUpgradeStarCount *int64           `json:"prepaid_upgrade_star_count,omitempty"`
	Text                    *string          `json:"text,omitempty"`
	UniqueGiftNumber        *int64           `json:"unique_gift_number,omitempty"`
}

type Gifts struct {
	Gifts []Gift `json:"gifts"`
}

type Giveaway struct {
	Chats                         []Chat    `json:"chats"`
	CountryCodes                  *[]string `json:"country_codes,omitempty"`
	HasPublicWinners              *bool     `json:"has_public_winners,omitempty"`
	OnlyNewMembers                *bool     `json:"only_new_members,omitempty"`
	PremiumSubscriptionMonthCount *int64    `json:"premium_subscription_month_count,omitempty"`
	PrizeDescription              *string   `json:"prize_description,omitempty"`
	PrizeStarCount                *int64    `json:"prize_star_count,omitempty"`
	WinnerCount                   int64     `json:"winner_count"`
	WinnersSelectionDate          int64     `json:"winners_selection_date"`
}

type GiveawayCompleted struct {
	GiveawayMessage     *Message `json:"giveaway_message,omitempty"`
	IsStarGiveaway      *bool    `json:"is_star_giveaway,omitempty"`
	UnclaimedPrizeCount *int64   `json:"unclaimed_prize_count,omitempty"`
	WinnerCount         int64    `json:"winner_count"`
}

type GiveawayCreated struct {
	PrizeStarCount *int64 `json:"prize_star_count,omitempty"`
}

type GiveawayWinners struct {
	AdditionalChatCount           *int64  `json:"additional_chat_count,omitempty"`
	Chat                          Chat    `json:"chat"`
	GiveawayMessageID             int64   `json:"giveaway_message_id"`
	OnlyNewMembers                *bool   `json:"only_new_members,omitempty"`
	PremiumSubscriptionMonthCount *int64  `json:"premium_subscription_month_count,omitempty"`
	PrizeDescription              *string `json:"prize_description,omitempty"`
	PrizeStarCount                *int64  `json:"prize_star_count,omitempty"`
	UnclaimedPrizeCount           *int64  `json:"unclaimed_prize_count,omitempty"`
	WasRefunded                   *bool   `json:"was_refunded,omitempty"`
	WinnerCount                   int64   `json:"winner_count"`
	Winners                       []User  `json:"winners"`
	WinnersSelectionDate          int64   `json:"winners_selection_date"`
}

type InaccessibleMessage struct {
	Chat      Chat  `json:"chat"`
	Date      int64 `json:"date"`
	MessageID int64 `json:"message_id"`
}

type InlineKeyboardButton struct {
	CallbackData                 *string                      `json:"callback_data,omitempty"`
	CallbackGame                 json.RawMessage              `json:"callback_game,omitempty"`
	CopyText                     *CopyTextButton              `json:"copy_text,omitempty"`
	Disabled                     json.RawMessage              `json:"disabled,omitempty"`
	IconCustomEmojiID            *string                      `json:"icon_custom_emoji_id,omitempty"`
	LoginURL                     *LoginUrl                    `json:"login_url,omitempty"`
	Pay                          *bool                        `json:"pay,omitempty"`
	Style                        *string                      `json:"style,omitempty"`
	SwitchInlineQuery            *string                      `json:"switch_inline_query,omitempty"`
	SwitchInlineQueryChosenChat  *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	SwitchInlineQueryCurrentChat *string                      `json:"switch_inline_query_current_chat,omitempty"`
	Text                         string                       `json:"text"`
	URL                          *string                      `json:"url,omitempty"`
	WebApp                       *WebAppInfo                  `json:"web_app,omitempty"`
}

type InlineKeyboardMarkup struct {
	ForceReply     *bool                    `json:"force_reply,omitempty"`
	InlineKeyboard [][]InlineKeyboardButton `json:"inline_keyboard"`
}

type InlineQuery struct {
	ChatType *string   `json:"chat_type,omitempty"`
	From     User      `json:"from"`
	ID       string    `json:"id"`
	Location *Location `json:"location,omitempty"`
	Offset   string    `json:"offset"`
	Query    string    `json:"query"`
}

type InlineQueryResultArticle struct {
	Description         *string               `json:"description,omitempty"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ThumbnailHeight     *int64                `json:"thumbnail_height,omitempty"`
	ThumbnailURL        *string               `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      *int64                `json:"thumbnail_width,omitempty"`
	Title               string                `json:"title"`
	Type                string                `json:"type"`
	URL                 *string               `json:"url,omitempty"`
}

func (v *InlineQueryResultArticle) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultArticle
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultAudio struct {
	AudioDuration       *int64                `json:"audio_duration,omitempty"`
	AudioURL            string                `json:"audio_url"`
	Caption             *string               `json:"caption,omitempty"`
	CaptionEntities     *[]MessageEntity      `json:"caption_entities,omitempty"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode           *string               `json:"parse_mode,omitempty"`
	Performer           *string               `json:"performer,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Title               string                `json:"title"`
	Type                string                `json:"type"`
}

func (v *InlineQueryResultAudio) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultAudio
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedAudio struct {
	AudioFileID         string                `json:"audio_file_id"`
	Caption             *string               `json:"caption,omitempty"`
	CaptionEntities     *[]MessageEntity      `json:"caption_entities,omitempty"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode           *string               `json:"parse_mode,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Type                string                `json:"type"`
}

func (v *InlineQueryResultCachedAudio) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedAudio
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedDocument struct {
	Caption             *string               `json:"caption,omitempty"`
	CaptionEntities     *[]MessageEntity      `json:"caption_entities,omitempty"`
	Description         *string               `json:"description,omitempty"`
	DocumentFileID      string                `json:"document_file_id"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode           *string               `json:"parse_mode,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Title               string                `json:"title"`
	Type                string                `json:"type"`
}

func (v *InlineQueryResultCachedDocument) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedDocument
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedGif struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	GifFileID             string                `json:"gif_file_id"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	Title                 *string               `json:"title,omitempty"`
	Type                  string                `json:"type"`
}

func (v *InlineQueryResultCachedGif) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedGif
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedMpeg4Gif struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	Mpeg4FileID           string                `json:"mpeg4_file_id"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	Title                 *string               `json:"title,omitempty"`
	Type                  string                `json:"type"`
}

func (v *InlineQueryResultCachedMpeg4Gif) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedMpeg4Gif
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedPhoto struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	Description           *string               `json:"description,omitempty"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	PhotoFileID           string                `json:"photo_file_id"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	Title                 *string               `json:"title,omitempty"`
	Type                  string                `json:"type"`
}

func (v *InlineQueryResultCachedPhoto) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedPhoto
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedSticker struct {
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	StickerFileID       string                `json:"sticker_file_id"`
	Type                string                `json:"type"`
}

func (v *InlineQueryResultCachedSticker) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedSticker
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedVideo struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	Description           *string               `json:"description,omitempty"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	Title                 string                `json:"title"`
	Type                  string                `json:"type"`
	VideoFileID           string                `json:"video_file_id"`
}

func (v *InlineQueryResultCachedVideo) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedVideo
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultCachedVoice struct {
	Caption             *string               `json:"caption,omitempty"`
	CaptionEntities     *[]MessageEntity      `json:"caption_entities,omitempty"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode           *string               `json:"parse_mode,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Title               string                `json:"title"`
	Type                string                `json:"type"`
	VoiceFileID         string                `json:"voice_file_id"`
}

func (v *InlineQueryResultCachedVoice) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultCachedVoice
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultContact struct {
	FirstName           string                `json:"first_name"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	LastName            *string               `json:"last_name,omitempty"`
	PhoneNumber         string                `json:"phone_number"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ThumbnailHeight     *int64                `json:"thumbnail_height,omitempty"`
	ThumbnailURL        *string               `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      *int64                `json:"thumbnail_width,omitempty"`
	Type                string                `json:"type"`
	Vcard               *string               `json:"vcard,omitempty"`
}

func (v *InlineQueryResultContact) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultContact
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultDocument struct {
	Caption             *string               `json:"caption,omitempty"`
	CaptionEntities     *[]MessageEntity      `json:"caption_entities,omitempty"`
	Description         *string               `json:"description,omitempty"`
	DocumentURL         string                `json:"document_url"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	MimeType            string                `json:"mime_type"`
	ParseMode           *string               `json:"parse_mode,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ThumbnailHeight     *int64                `json:"thumbnail_height,omitempty"`
	ThumbnailURL        *string               `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      *int64                `json:"thumbnail_width,omitempty"`
	Title               string                `json:"title"`
	Type                string                `json:"type"`
}

func (v *InlineQueryResultDocument) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultDocument
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultGame struct {
	GameShortName string                `json:"game_short_name"`
	ID            string                `json:"id"`
	ReplyMarkup   *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Type          string                `json:"type"`
}

type InlineQueryResultGif struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	GifDuration           *int64                `json:"gif_duration,omitempty"`
	GifHeight             *int64                `json:"gif_height,omitempty"`
	GifURL                string                `json:"gif_url"`
	GifWidth              *int64                `json:"gif_width,omitempty"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	ThumbnailMimeType     *string               `json:"thumbnail_mime_type,omitempty"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	Title                 *string               `json:"title,omitempty"`
	Type                  string                `json:"type"`
}

func (v *InlineQueryResultGif) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultGif
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultLocation struct {
	Heading              *int64                `json:"heading,omitempty"`
	HorizontalAccuracy   *float64              `json:"horizontal_accuracy,omitempty"`
	ID                   string                `json:"id"`
	InputMessageContent  InputMessageContent   `json:"input_message_content,omitempty"`
	Latitude             float64               `json:"latitude"`
	LivePeriod           *int64                `json:"live_period,omitempty"`
	Longitude            float64               `json:"longitude"`
	ProximityAlertRadius *int64                `json:"proximity_alert_radius,omitempty"`
	ReplyMarkup          *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ThumbnailHeight      *int64                `json:"thumbnail_height,omitempty"`
	ThumbnailURL         *string               `json:"thumbnail_url,omitempty"`
	ThumbnailWidth       *int64                `json:"thumbnail_width,omitempty"`
	Title                string                `json:"title"`
	Type                 string                `json:"type"`
}

func (v *InlineQueryResultLocation) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultLocation
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultMpeg4Gif struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	Mpeg4Duration         *int64                `json:"mpeg4_duration,omitempty"`
	Mpeg4Height           *int64                `json:"mpeg4_height,omitempty"`
	Mpeg4URL              string                `json:"mpeg4_url"`
	Mpeg4Width            *int64                `json:"mpeg4_width,omitempty"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	ThumbnailMimeType     *string               `json:"thumbnail_mime_type,omitempty"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	Title                 *string               `json:"title,omitempty"`
	Type                  string                `json:"type"`
}

func (v *InlineQueryResultMpeg4Gif) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultMpeg4Gif
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultPhoto struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	Description           *string               `json:"description,omitempty"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	PhotoHeight           *int64                `json:"photo_height,omitempty"`
	PhotoURL              string                `json:"photo_url"`
	PhotoWidth            *int64                `json:"photo_width,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	Title                 *string               `json:"title,omitempty"`
	Type                  string                `json:"type"`
}

func (v *InlineQueryResultPhoto) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultPhoto
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultVenue struct {
	Address             string                `json:"address"`
	FoursquareID        *string               `json:"foursquare_id,omitempty"`
	FoursquareType      *string               `json:"foursquare_type,omitempty"`
	GooglePlaceID       *string               `json:"google_place_id,omitempty"`
	GooglePlaceType     *string               `json:"google_place_type,omitempty"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	Latitude            float64               `json:"latitude"`
	Longitude           float64               `json:"longitude"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ThumbnailHeight     *int64                `json:"thumbnail_height,omitempty"`
	ThumbnailURL        *string               `json:"thumbnail_url,omitempty"`
	ThumbnailWidth      *int64                `json:"thumbnail_width,omitempty"`
	Title               string                `json:"title"`
	Type                string                `json:"type"`
}

func (v *InlineQueryResultVenue) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultVenue
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultVideo struct {
	Caption               *string               `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity      `json:"caption_entities,omitempty"`
	Description           *string               `json:"description,omitempty"`
	ID                    string                `json:"id"`
	InputMessageContent   InputMessageContent   `json:"input_message_content,omitempty"`
	MimeType              string                `json:"mime_type"`
	ParseMode             *string               `json:"parse_mode,omitempty"`
	ReplyMarkup           *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool                 `json:"show_caption_above_media,omitempty"`
	ThumbnailURL          string                `json:"thumbnail_url"`
	Title                 string                `json:"title"`
	Type                  string                `json:"type"`
	VideoDuration         *int64                `json:"video_duration,omitempty"`
	VideoHeight           *int64                `json:"video_height,omitempty"`
	VideoURL              string                `json:"video_url"`
	VideoWidth            *int64                `json:"video_width,omitempty"`
}

func (v *InlineQueryResultVideo) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultVideo
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultVoice struct {
	Caption             *string               `json:"caption,omitempty"`
	CaptionEntities     *[]MessageEntity      `json:"caption_entities,omitempty"`
	ID                  string                `json:"id"`
	InputMessageContent InputMessageContent   `json:"input_message_content,omitempty"`
	ParseMode           *string               `json:"parse_mode,omitempty"`
	ReplyMarkup         *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
	Title               string                `json:"title"`
	Type                string                `json:"type"`
	VoiceDuration       *int64                `json:"voice_duration,omitempty"`
	VoiceURL            string                `json:"voice_url"`
}

func (v *InlineQueryResultVoice) UnmarshalJSON(data []byte) error {
	type plain InlineQueryResultVoice
	in := struct {
		*plain
		InputMessageContent json.RawMessage `json:"input_message_content"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.InputMessageContent) > 0 {
		decoded, err := decodeObjectUnion(in.InputMessageContent, DecodeInputMessageContent)
		if err != nil {
			return err
		}
		v.InputMessageContent = decoded
	}
	return nil
}

type InlineQueryResultsButton struct {
	StartParameter *string     `json:"start_parameter,omitempty"`
	Text           string      `json:"text"`
	WebApp         *WebAppInfo `json:"web_app,omitempty"`
}

type InputChecklist struct {
	OthersCanAddTasks        *bool                `json:"others_can_add_tasks,omitempty"`
	OthersCanMarkTasksAsDone *bool                `json:"others_can_mark_tasks_as_done,omitempty"`
	ParseMode                *string              `json:"parse_mode,omitempty"`
	Tasks                    []InputChecklistTask `json:"tasks"`
	Title                    string               `json:"title"`
	TitleEntities            *[]MessageEntity     `json:"title_entities,omitempty"`
}

type InputChecklistTask struct {
	ID           int64            `json:"id"`
	ParseMode    *string          `json:"parse_mode,omitempty"`
	Text         string           `json:"text"`
	TextEntities *[]MessageEntity `json:"text_entities,omitempty"`
}

type InputContactMessageContent struct {
	FirstName   string  `json:"first_name"`
	LastName    *string `json:"last_name,omitempty"`
	PhoneNumber string  `json:"phone_number"`
	Vcard       *string `json:"vcard,omitempty"`
}

type InputFile = Upload

type InputInvoiceMessageContent struct {
	Currency                  string         `json:"currency"`
	Description               string         `json:"description"`
	IsFlexible                *bool          `json:"is_flexible,omitempty"`
	MaxTipAmount              *int64         `json:"max_tip_amount,omitempty"`
	NeedEmail                 *bool          `json:"need_email,omitempty"`
	NeedName                  *bool          `json:"need_name,omitempty"`
	NeedPhoneNumber           *bool          `json:"need_phone_number,omitempty"`
	NeedShippingAddress       *bool          `json:"need_shipping_address,omitempty"`
	Payload                   string         `json:"payload"`
	PhotoHeight               *int64         `json:"photo_height,omitempty"`
	PhotoSize                 *int64         `json:"photo_size,omitempty"`
	PhotoURL                  *string        `json:"photo_url,omitempty"`
	PhotoWidth                *int64         `json:"photo_width,omitempty"`
	Prices                    []LabeledPrice `json:"prices"`
	ProviderData              *string        `json:"provider_data,omitempty"`
	ProviderToken             *string        `json:"provider_token,omitempty"`
	SendEmailToProvider       *bool          `json:"send_email_to_provider,omitempty"`
	SendPhoneNumberToProvider *bool          `json:"send_phone_number_to_provider,omitempty"`
	SuggestedTipAmounts       *[]int64       `json:"suggested_tip_amounts,omitempty"`
	Title                     string         `json:"title"`
}

type InputLocationMessageContent struct {
	Heading              *int64   `json:"heading,omitempty"`
	HorizontalAccuracy   *float64 `json:"horizontal_accuracy,omitempty"`
	Latitude             float64  `json:"latitude"`
	LivePeriod           *int64   `json:"live_period,omitempty"`
	Longitude            float64  `json:"longitude"`
	ProximityAlertRadius *int64   `json:"proximity_alert_radius,omitempty"`
}

type InputMediaAnimation struct {
	Caption               *string          `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity `json:"caption_entities,omitempty"`
	Duration              *int64           `json:"duration,omitempty"`
	HasSpoiler            *bool            `json:"has_spoiler,omitempty"`
	Height                *int64           `json:"height,omitempty"`
	Media                 string           `json:"media"`
	ParseMode             *string          `json:"parse_mode,omitempty"`
	ShowCaptionAboveMedia *bool            `json:"show_caption_above_media,omitempty"`
	Thumbnail             *string          `json:"thumbnail,omitempty"`
	Type                  string           `json:"type"`
	Width                 *int64           `json:"width,omitempty"`
}

type InputMediaAudio struct {
	Caption         *string          `json:"caption,omitempty"`
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	Duration        *int64           `json:"duration,omitempty"`
	Media           string           `json:"media"`
	ParseMode       *string          `json:"parse_mode,omitempty"`
	Performer       *string          `json:"performer,omitempty"`
	Thumbnail       *string          `json:"thumbnail,omitempty"`
	Title           *string          `json:"title,omitempty"`
	Type            string           `json:"type"`
}

type InputMediaDocument struct {
	Caption                     *string          `json:"caption,omitempty"`
	CaptionEntities             *[]MessageEntity `json:"caption_entities,omitempty"`
	DisableContentTypeDetection *bool            `json:"disable_content_type_detection,omitempty"`
	Media                       string           `json:"media"`
	ParseMode                   *string          `json:"parse_mode,omitempty"`
	Thumbnail                   *string          `json:"thumbnail,omitempty"`
	Type                        string           `json:"type"`
}

type InputMediaLink struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type InputMediaLivePhoto struct {
	Caption               *string          `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity `json:"caption_entities,omitempty"`
	HasSpoiler            *bool            `json:"has_spoiler,omitempty"`
	Media                 string           `json:"media"`
	ParseMode             *string          `json:"parse_mode,omitempty"`
	Photo                 string           `json:"photo"`
	ShowCaptionAboveMedia *bool            `json:"show_caption_above_media,omitempty"`
	Type                  string           `json:"type"`
}

type InputMediaLocation struct {
	HorizontalAccuracy *float64 `json:"horizontal_accuracy,omitempty"`
	Latitude           float64  `json:"latitude"`
	Longitude          float64  `json:"longitude"`
	Type               string   `json:"type"`
}

type InputMediaPhoto struct {
	Caption               *string          `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity `json:"caption_entities,omitempty"`
	HasSpoiler            *bool            `json:"has_spoiler,omitempty"`
	Media                 string           `json:"media"`
	ParseMode             *string          `json:"parse_mode,omitempty"`
	ShowCaptionAboveMedia *bool            `json:"show_caption_above_media,omitempty"`
	Type                  string           `json:"type"`
}

type InputMediaSticker struct {
	Emoji *string `json:"emoji,omitempty"`
	Media string  `json:"media"`
	Type  string  `json:"type"`
}

type InputMediaVenue struct {
	Address         string  `json:"address"`
	FoursquareID    *string `json:"foursquare_id,omitempty"`
	FoursquareType  *string `json:"foursquare_type,omitempty"`
	GooglePlaceID   *string `json:"google_place_id,omitempty"`
	GooglePlaceType *string `json:"google_place_type,omitempty"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	Title           string  `json:"title"`
	Type            string  `json:"type"`
}

type InputMediaVideo struct {
	Caption               *string          `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity `json:"caption_entities,omitempty"`
	Cover                 *string          `json:"cover,omitempty"`
	Duration              *int64           `json:"duration,omitempty"`
	HasSpoiler            *bool            `json:"has_spoiler,omitempty"`
	Height                *int64           `json:"height,omitempty"`
	Media                 string           `json:"media"`
	ParseMode             *string          `json:"parse_mode,omitempty"`
	ShowCaptionAboveMedia *bool            `json:"show_caption_above_media,omitempty"`
	StartTimestamp        *int64           `json:"start_timestamp,omitempty"`
	SupportsStreaming     *bool            `json:"supports_streaming,omitempty"`
	Thumbnail             *string          `json:"thumbnail,omitempty"`
	Type                  string           `json:"type"`
	Width                 *int64           `json:"width,omitempty"`
}

type InputMediaVoiceNote struct {
	Caption         *string          `json:"caption,omitempty"`
	CaptionEntities *[]MessageEntity `json:"caption_entities,omitempty"`
	Duration        *int64           `json:"duration,omitempty"`
	Media           string           `json:"media"`
	ParseMode       *string          `json:"parse_mode,omitempty"`
	Type            string           `json:"type"`
}

type InputPaidMediaLivePhoto struct {
	Media string `json:"media"`
	Photo string `json:"photo"`
	Type  string `json:"type"`
}

type InputPaidMediaPhoto struct {
	Media string `json:"media"`
	Type  string `json:"type"`
}

type InputPaidMediaVideo struct {
	Cover             *string `json:"cover,omitempty"`
	Duration          *int64  `json:"duration,omitempty"`
	Height            *int64  `json:"height,omitempty"`
	Media             string  `json:"media"`
	StartTimestamp    *int64  `json:"start_timestamp,omitempty"`
	SupportsStreaming *bool   `json:"supports_streaming,omitempty"`
	Thumbnail         *string `json:"thumbnail,omitempty"`
	Type              string  `json:"type"`
	Width             *int64  `json:"width,omitempty"`
}

type InputPollOption struct {
	Media         InputPollOptionMedia `json:"media,omitempty"`
	Text          string               `json:"text"`
	TextEntities  *[]MessageEntity     `json:"text_entities,omitempty"`
	TextParseMode *string              `json:"text_parse_mode,omitempty"`
}

func (v *InputPollOption) UnmarshalJSON(data []byte) error {
	type plain InputPollOption
	in := struct {
		*plain
		Media json.RawMessage `json:"media"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Media) > 0 {
		decoded, err := decodeObjectUnion(in.Media, DecodeInputPollOptionMedia)
		if err != nil {
			return err
		}
		v.Media = decoded
	}
	return nil
}

type InputProfilePhotoAnimated struct {
	Animation          string   `json:"animation"`
	MainFrameTimestamp *float64 `json:"main_frame_timestamp,omitempty"`
	Type               string   `json:"type"`
}

type InputProfilePhotoStatic struct {
	Photo string `json:"photo"`
	Type  string `json:"type"`
}

type InputRichBlockAnchor struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type InputRichBlockAnimation struct {
	Animation InputMediaAnimation `json:"animation"`
	Caption   *RichBlockCaption   `json:"caption,omitempty"`
	Type      string              `json:"type"`
}

type InputRichBlockAudio struct {
	Audio   InputMediaAudio   `json:"audio"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Type    string            `json:"type"`
}

type InputRichBlockBlockQuotation struct {
	Blocks []InputRichBlock `json:"blocks"`
	Credit RichText         `json:"credit,omitempty"`
	Type   string           `json:"type"`
}

func (v *InputRichBlockBlockQuotation) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockBlockQuotation
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
		Credit json.RawMessage `json:"credit"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeInputRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	if len(in.Credit) > 0 {
		decoded, err := DecodeRichTextJSON(in.Credit)
		if err != nil {
			return err
		}
		v.Credit = decoded
	}
	return nil
}

type InputRichBlockButtons struct {
	Align   *string             `json:"align,omitempty"`
	Buttons []RichMessageButton `json:"buttons"`
	Type    string              `json:"type"`
}

type InputRichBlockCollage struct {
	Blocks  []InputRichBlock  `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Type    string            `json:"type"`
}

func (v *InputRichBlockCollage) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockCollage
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeInputRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type InputRichBlockDetails struct {
	Blocks  []InputRichBlock `json:"blocks"`
	IsOpen  *bool            `json:"is_open,omitempty"`
	Summary RichText         `json:"summary"`
	Type    string           `json:"type"`
}

func (v *InputRichBlockDetails) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockDetails
	in := struct {
		*plain
		Blocks  json.RawMessage `json:"blocks"`
		Summary json.RawMessage `json:"summary"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeInputRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	if len(in.Summary) > 0 {
		decoded, err := DecodeRichTextJSON(in.Summary)
		if err != nil {
			return err
		}
		v.Summary = decoded
	}
	return nil
}

type InputRichBlockDivider struct {
	Type string `json:"type"`
}

type InputRichBlockDocument struct {
	Caption  *RichBlockCaption  `json:"caption,omitempty"`
	Document InputMediaDocument `json:"document"`
	Type     string             `json:"type"`
}

type InputRichBlockExpandableBlockQuotation struct {
	Blocks []InputRichBlock `json:"blocks"`
	Credit RichText         `json:"credit,omitempty"`
	Type   string           `json:"type"`
}

func (v *InputRichBlockExpandableBlockQuotation) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockExpandableBlockQuotation
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
		Credit json.RawMessage `json:"credit"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeInputRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	if len(in.Credit) > 0 {
		decoded, err := DecodeRichTextJSON(in.Credit)
		if err != nil {
			return err
		}
		v.Credit = decoded
	}
	return nil
}

type InputRichBlockFooter struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *InputRichBlockFooter) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockFooter
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type InputRichBlockList struct {
	Items []InputRichBlockListItem `json:"items"`
	Type  string                   `json:"type"`
}

type InputRichBlockListItem struct {
	Blocks      []InputRichBlock `json:"blocks"`
	HasCheckbox *bool            `json:"has_checkbox,omitempty"`
	IsChecked   *bool            `json:"is_checked,omitempty"`
	Type        *string          `json:"type,omitempty"`
	Value       *int64           `json:"value,omitempty"`
}

func (v *InputRichBlockListItem) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockListItem
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeInputRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type InputRichBlockMap struct {
	Caption  *RichBlockCaption `json:"caption,omitempty"`
	Height   *int64            `json:"height,omitempty"`
	Location Location          `json:"location"`
	Type     string            `json:"type"`
	Width    *int64            `json:"width,omitempty"`
	Zoom     *int64            `json:"zoom,omitempty"`
}

type InputRichBlockMathematicalExpression struct {
	Expression string `json:"expression"`
	Type       string `json:"type"`
}

type InputRichBlockParagraph struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *InputRichBlockParagraph) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockParagraph
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type InputRichBlockPhoto struct {
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Photo   InputMediaPhoto   `json:"photo"`
	Type    string            `json:"type"`
}

type InputRichBlockPreformatted struct {
	Language *string  `json:"language,omitempty"`
	Text     RichText `json:"text"`
	Type     string   `json:"type"`
}

func (v *InputRichBlockPreformatted) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockPreformatted
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type InputRichBlockPullQuotation struct {
	Credit RichText `json:"credit,omitempty"`
	Text   RichText `json:"text"`
	Type   string   `json:"type"`
}

func (v *InputRichBlockPullQuotation) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockPullQuotation
	in := struct {
		*plain
		Credit json.RawMessage `json:"credit"`
		Text   json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Credit) > 0 {
		decoded, err := DecodeRichTextJSON(in.Credit)
		if err != nil {
			return err
		}
		v.Credit = decoded
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type InputRichBlockSectionHeading struct {
	Size int64    `json:"size"`
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *InputRichBlockSectionHeading) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockSectionHeading
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type InputRichBlockSlideshow struct {
	Blocks  []InputRichBlock  `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Type    string            `json:"type"`
}

func (v *InputRichBlockSlideshow) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockSlideshow
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeInputRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type InputRichBlockTable struct {
	Caption    RichText               `json:"caption,omitempty"`
	Cells      [][]RichBlockTableCell `json:"cells"`
	IsBordered *bool                  `json:"is_bordered,omitempty"`
	IsCompact  *bool                  `json:"is_compact,omitempty"`
	IsStriped  *bool                  `json:"is_striped,omitempty"`
	Type       string                 `json:"type"`
}

func (v *InputRichBlockTable) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockTable
	in := struct {
		*plain
		Caption json.RawMessage `json:"caption"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Caption) > 0 {
		decoded, err := DecodeRichTextJSON(in.Caption)
		if err != nil {
			return err
		}
		v.Caption = decoded
	}
	return nil
}

type InputRichBlockThinking struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *InputRichBlockThinking) UnmarshalJSON(data []byte) error {
	type plain InputRichBlockThinking
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type InputRichBlockVideo struct {
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Type    string            `json:"type"`
	Video   InputMediaVideo   `json:"video"`
}

type InputRichBlockVoiceNote struct {
	Caption   *RichBlockCaption   `json:"caption,omitempty"`
	Type      string              `json:"type"`
	VoiceNote InputMediaVoiceNote `json:"voice_note"`
}

type InputRichMessage struct {
	Blocks              []InputRichBlock         `json:"blocks,omitempty"`
	Html                *string                  `json:"html,omitempty"`
	IsRtl               *bool                    `json:"is_rtl,omitempty"`
	Markdown            *string                  `json:"markdown,omitempty"`
	Media               *[]InputRichMessageMedia `json:"media,omitempty"`
	SkipEntityDetection *bool                    `json:"skip_entity_detection,omitempty"`
}

func (v *InputRichMessage) UnmarshalJSON(data []byte) error {
	type plain InputRichMessage
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeInputRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type InputRichMessageContent struct {
	RichMessage InputRichMessage `json:"rich_message"`
}

type InputRichMessageMedia struct {
	ID    string     `json:"id"`
	Media InputMedia `json:"media"`
}

func (v *InputRichMessageMedia) UnmarshalJSON(data []byte) error {
	type plain InputRichMessageMedia
	in := struct {
		*plain
		Media json.RawMessage `json:"media"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Media) > 0 {
		decoded, err := decodeObjectUnion(in.Media, DecodeInputMedia)
		if err != nil {
			return err
		}
		v.Media = decoded
	}
	return nil
}

type InputSharedWidgetMessageContent struct {
	Caption               *string          `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity `json:"caption_entities,omitempty"`
	ChatData              *string          `json:"chat_data,omitempty"`
	ParseMode             *string          `json:"parse_mode,omitempty"`
	ShowCaptionAboveMedia *bool            `json:"show_caption_above_media,omitempty"`
	WidgetID              string           `json:"widget_id"`
}

type InputSticker struct {
	EmojiList    []string      `json:"emoji_list"`
	Format       string        `json:"format"`
	Keywords     *[]string     `json:"keywords,omitempty"`
	MaskPosition *MaskPosition `json:"mask_position,omitempty"`
	Sticker      string        `json:"sticker"`
}

type InputStoryContentPhoto struct {
	Photo string `json:"photo"`
	Type  string `json:"type"`
}

type InputStoryContentVideo struct {
	CoverFrameTimestamp *float64 `json:"cover_frame_timestamp,omitempty"`
	Duration            *float64 `json:"duration,omitempty"`
	IsAnimation         *bool    `json:"is_animation,omitempty"`
	Type                string   `json:"type"`
	Video               string   `json:"video"`
}

type InputTextMessageContent struct {
	Entities           *[]MessageEntity    `json:"entities,omitempty"`
	LinkPreviewOptions *LinkPreviewOptions `json:"link_preview_options,omitempty"`
	MessageText        string              `json:"message_text"`
	ParseMode          *string             `json:"parse_mode,omitempty"`
}

type InputVenueMessageContent struct {
	Address         string  `json:"address"`
	FoursquareID    *string `json:"foursquare_id,omitempty"`
	FoursquareType  *string `json:"foursquare_type,omitempty"`
	GooglePlaceID   *string `json:"google_place_id,omitempty"`
	GooglePlaceType *string `json:"google_place_type,omitempty"`
	Latitude        float64 `json:"latitude"`
	Longitude       float64 `json:"longitude"`
	Title           string  `json:"title"`
}

type InputWidgetMessageContent struct {
	AllowQueries          *bool            `json:"allow_queries,omitempty"`
	Caption               *string          `json:"caption,omitempty"`
	CaptionEntities       *[]MessageEntity `json:"caption_entities,omitempty"`
	ChatData              *string          `json:"chat_data,omitempty"`
	Height                *int64           `json:"height,omitempty"`
	Html                  string           `json:"html"`
	IsShared              *bool            `json:"is_shared,omitempty"`
	ParseMode             *string          `json:"parse_mode,omitempty"`
	PublicData            *string          `json:"public_data,omitempty"`
	ShowCaptionAboveMedia *bool            `json:"show_caption_above_media,omitempty"`
	Width                 *int64           `json:"width,omitempty"`
}

type Invoice struct {
	Currency       string `json:"currency"`
	Description    string `json:"description"`
	StartParameter string `json:"start_parameter"`
	Title          string `json:"title"`
	TotalAmount    int64  `json:"total_amount"`
}

type KeyboardButton struct {
	IconCustomEmojiID *string                          `json:"icon_custom_emoji_id,omitempty"`
	RequestChat       *KeyboardButtonRequestChat       `json:"request_chat,omitempty"`
	RequestContact    *bool                            `json:"request_contact,omitempty"`
	RequestLocation   *bool                            `json:"request_location,omitempty"`
	RequestManagedBot *KeyboardButtonRequestManagedBot `json:"request_managed_bot,omitempty"`
	RequestPoll       *KeyboardButtonPollType          `json:"request_poll,omitempty"`
	RequestUsers      *KeyboardButtonRequestUsers      `json:"request_users,omitempty"`
	Style             *string                          `json:"style,omitempty"`
	Text              string                           `json:"text"`
	WebApp            *WebAppInfo                      `json:"web_app,omitempty"`
}

type KeyboardButtonPollType struct {
	Type *string `json:"type,omitempty"`
}

type KeyboardButtonRequestChat struct {
	BotAdministratorRights  *ChatAdministratorRights `json:"bot_administrator_rights,omitempty"`
	BotIsMember             *bool                    `json:"bot_is_member,omitempty"`
	ChatHasUsername         *bool                    `json:"chat_has_username,omitempty"`
	ChatIsChannel           bool                     `json:"chat_is_channel"`
	ChatIsCreated           *bool                    `json:"chat_is_created,omitempty"`
	ChatIsForum             *bool                    `json:"chat_is_forum,omitempty"`
	RequestID               int64                    `json:"request_id"`
	RequestPhoto            *bool                    `json:"request_photo,omitempty"`
	RequestTitle            *bool                    `json:"request_title,omitempty"`
	RequestUsername         *bool                    `json:"request_username,omitempty"`
	UserAdministratorRights *ChatAdministratorRights `json:"user_administrator_rights,omitempty"`
}

type KeyboardButtonRequestManagedBot struct {
	RequestID         int64   `json:"request_id"`
	SuggestedName     *string `json:"suggested_name,omitempty"`
	SuggestedUsername *string `json:"suggested_username,omitempty"`
}

type KeyboardButtonRequestUsers struct {
	MaxQuantity     *int64 `json:"max_quantity,omitempty"`
	RequestID       int64  `json:"request_id"`
	RequestName     *bool  `json:"request_name,omitempty"`
	RequestPhoto    *bool  `json:"request_photo,omitempty"`
	RequestUsername *bool  `json:"request_username,omitempty"`
	UserIsBot       *bool  `json:"user_is_bot,omitempty"`
	UserIsPremium   *bool  `json:"user_is_premium,omitempty"`
}

type LabeledPrice struct {
	Amount int64  `json:"amount"`
	Label  string `json:"label"`
}

type Link struct {
	URL string `json:"url"`
}

type LinkPreviewOptions struct {
	IsDisabled       *bool   `json:"is_disabled,omitempty"`
	PreferLargeMedia *bool   `json:"prefer_large_media,omitempty"`
	PreferSmallMedia *bool   `json:"prefer_small_media,omitempty"`
	ShowAboveText    *bool   `json:"show_above_text,omitempty"`
	URL              *string `json:"url,omitempty"`
}

type LivePhoto struct {
	Duration     int64        `json:"duration"`
	FileID       string       `json:"file_id"`
	FileSize     *int64       `json:"file_size,omitempty"`
	FileUniqueID string       `json:"file_unique_id"`
	Height       int64        `json:"height"`
	MimeType     *string      `json:"mime_type,omitempty"`
	Photo        *[]PhotoSize `json:"photo,omitempty"`
	Width        int64        `json:"width"`
}

type Location struct {
	Heading              *int64   `json:"heading,omitempty"`
	HorizontalAccuracy   *float64 `json:"horizontal_accuracy,omitempty"`
	Latitude             float64  `json:"latitude"`
	LivePeriod           *int64   `json:"live_period,omitempty"`
	Longitude            float64  `json:"longitude"`
	ProximityAlertRadius *int64   `json:"proximity_alert_radius,omitempty"`
}

type LocationAddress struct {
	City        *string `json:"city,omitempty"`
	CountryCode string  `json:"country_code"`
	State       *string `json:"state,omitempty"`
	Street      *string `json:"street,omitempty"`
}

type LoginUrl struct {
	BotUsername        *string `json:"bot_username,omitempty"`
	ForwardText        *string `json:"forward_text,omitempty"`
	RequestWriteAccess *bool   `json:"request_write_access,omitempty"`
	URL                string  `json:"url"`
}

type ManagedBotCreated struct {
	Bot User `json:"bot"`
}

type ManagedBotUpdated struct {
	Bot  User `json:"bot"`
	User User `json:"user"`
}

type MaskPosition struct {
	Point  string  `json:"point"`
	Scale  float64 `json:"scale"`
	XShift float64 `json:"x_shift"`
	YShift float64 `json:"y_shift"`
}

type MenuButtonCommands struct {
	Type string `json:"type"`
}

type MenuButtonDefault struct {
	Type string `json:"type"`
}

type MenuButtonWebApp struct {
	Text   string     `json:"text"`
	Type   string     `json:"type"`
	WebApp WebAppInfo `json:"web_app"`
}

type Message struct {
	Animation                     *Animation                     `json:"animation,omitempty"`
	Audio                         *Audio                         `json:"audio,omitempty"`
	AuthorSignature               *string                        `json:"author_signature,omitempty"`
	BoostAdded                    *ChatBoostAdded                `json:"boost_added,omitempty"`
	BusinessConnectionID          *string                        `json:"business_connection_id,omitempty"`
	Caption                       *string                        `json:"caption,omitempty"`
	CaptionEntities               *[]MessageEntity               `json:"caption_entities,omitempty"`
	ChannelChatCreated            *bool                          `json:"channel_chat_created,omitempty"`
	Chat                          Chat                           `json:"chat"`
	ChatBackgroundSet             *ChatBackground                `json:"chat_background_set,omitempty"`
	ChatOwnerChanged              *ChatOwnerChanged              `json:"chat_owner_changed,omitempty"`
	ChatOwnerLeft                 *ChatOwnerLeft                 `json:"chat_owner_left,omitempty"`
	ChatShared                    *ChatShared                    `json:"chat_shared,omitempty"`
	Checklist                     *Checklist                     `json:"checklist,omitempty"`
	ChecklistTasksAdded           *ChecklistTasksAdded           `json:"checklist_tasks_added,omitempty"`
	ChecklistTasksDone            *ChecklistTasksDone            `json:"checklist_tasks_done,omitempty"`
	CommunityChatAdded            *CommunityChatAdded            `json:"community_chat_added,omitempty"`
	CommunityChatJoined           *CommunityChatJoined           `json:"community_chat_joined,omitempty"`
	CommunityChatRemoved          json.RawMessage                `json:"community_chat_removed,omitempty"`
	ConnectedWebsite              *string                        `json:"connected_website,omitempty"`
	Contact                       *Contact                       `json:"contact,omitempty"`
	Date                          int64                          `json:"date"`
	DeleteChatPhoto               *bool                          `json:"delete_chat_photo,omitempty"`
	Dice                          *Dice                          `json:"dice,omitempty"`
	DirectMessagePriceChanged     *DirectMessagePriceChanged     `json:"direct_message_price_changed,omitempty"`
	DirectMessagesTopic           *DirectMessagesTopic           `json:"direct_messages_topic,omitempty"`
	Document                      *Document                      `json:"document,omitempty"`
	EditDate                      *int64                         `json:"edit_date,omitempty"`
	EffectID                      *string                        `json:"effect_id,omitempty"`
	Entities                      *[]MessageEntity               `json:"entities,omitempty"`
	EphemeralMessageID            *int64                         `json:"ephemeral_message_id,omitempty"`
	ExternalReply                 *ExternalReplyInfo             `json:"external_reply,omitempty"`
	ForumTopicClosed              json.RawMessage                `json:"forum_topic_closed,omitempty"`
	ForumTopicCreated             *ForumTopicCreated             `json:"forum_topic_created,omitempty"`
	ForumTopicEdited              *ForumTopicEdited              `json:"forum_topic_edited,omitempty"`
	ForumTopicReopened            json.RawMessage                `json:"forum_topic_reopened,omitempty"`
	ForwardOrigin                 MessageOrigin                  `json:"forward_origin,omitempty"`
	From                          *User                          `json:"from,omitempty"`
	Game                          *Game                          `json:"game,omitempty"`
	GeneralForumTopicHidden       json.RawMessage                `json:"general_forum_topic_hidden,omitempty"`
	GeneralForumTopicUnhidden     json.RawMessage                `json:"general_forum_topic_unhidden,omitempty"`
	Gift                          *GiftInfo                      `json:"gift,omitempty"`
	GiftUpgradeSent               *GiftInfo                      `json:"gift_upgrade_sent,omitempty"`
	Giveaway                      *Giveaway                      `json:"giveaway,omitempty"`
	GiveawayCompleted             *GiveawayCompleted             `json:"giveaway_completed,omitempty"`
	GiveawayCreated               *GiveawayCreated               `json:"giveaway_created,omitempty"`
	GiveawayWinners               *GiveawayWinners               `json:"giveaway_winners,omitempty"`
	GroupChatCreated              *bool                          `json:"group_chat_created,omitempty"`
	GuestBotCallerChat            *Chat                          `json:"guest_bot_caller_chat,omitempty"`
	GuestBotCallerUser            *User                          `json:"guest_bot_caller_user,omitempty"`
	GuestQueryID                  *string                        `json:"guest_query_id,omitempty"`
	HasMediaSpoiler               *bool                          `json:"has_media_spoiler,omitempty"`
	HasProtectedContent           *bool                          `json:"has_protected_content,omitempty"`
	Invoice                       *Invoice                       `json:"invoice,omitempty"`
	IsAutomaticForward            *bool                          `json:"is_automatic_forward,omitempty"`
	IsFromOffline                 *bool                          `json:"is_from_offline,omitempty"`
	IsPaidPost                    *bool                          `json:"is_paid_post,omitempty"`
	IsTopicMessage                *bool                          `json:"is_topic_message,omitempty"`
	LeftChatMember                *User                          `json:"left_chat_member,omitempty"`
	LinkPreviewOptions            *LinkPreviewOptions            `json:"link_preview_options,omitempty"`
	LivePhoto                     *LivePhoto                     `json:"live_photo,omitempty"`
	Location                      *Location                      `json:"location,omitempty"`
	ManagedBotCreated             *ManagedBotCreated             `json:"managed_bot_created,omitempty"`
	MediaGroupID                  *string                        `json:"media_group_id,omitempty"`
	MessageAutoDeleteTimerChanged *MessageAutoDeleteTimerChanged `json:"message_auto_delete_timer_changed,omitempty"`
	MessageID                     int64                          `json:"message_id"`
	MessageThreadID               *int64                         `json:"message_thread_id,omitempty"`
	MigrateFromChatID             *int64                         `json:"migrate_from_chat_id,omitempty"`
	MigrateToChatID               *int64                         `json:"migrate_to_chat_id,omitempty"`
	NewChatMembers                *[]User                        `json:"new_chat_members,omitempty"`
	NewChatPhoto                  *[]PhotoSize                   `json:"new_chat_photo,omitempty"`
	NewChatTitle                  *string                        `json:"new_chat_title,omitempty"`
	PaidMedia                     *PaidMediaInfo                 `json:"paid_media,omitempty"`
	PaidMessagePriceChanged       *PaidMessagePriceChanged       `json:"paid_message_price_changed,omitempty"`
	PaidMessagesWaived            json.RawMessage                `json:"paid_messages_waived,omitempty"`
	PaidStarCount                 *int64                         `json:"paid_star_count,omitempty"`
	PassportData                  *PassportData                  `json:"passport_data,omitempty"`
	Photo                         *[]PhotoSize                   `json:"photo,omitempty"`
	PinnedMessage                 MaybeInaccessibleMessage       `json:"pinned_message,omitempty"`
	Poll                          *Poll                          `json:"poll,omitempty"`
	PollOptionAdded               *PollOptionAdded               `json:"poll_option_added,omitempty"`
	PollOptionDeleted             *PollOptionDeleted             `json:"poll_option_deleted,omitempty"`
	ProximityAlertTriggered       *ProximityAlertTriggered       `json:"proximity_alert_triggered,omitempty"`
	Quote                         *TextQuote                     `json:"quote,omitempty"`
	ReceiverUser                  *User                          `json:"receiver_user,omitempty"`
	RefundedPayment               *RefundedPayment               `json:"refunded_payment,omitempty"`
	ReplyMarkup                   *InlineKeyboardMarkup          `json:"reply_markup,omitempty"`
	ReplyToChecklistTaskID        *int64                         `json:"reply_to_checklist_task_id,omitempty"`
	ReplyToMessage                *Message                       `json:"reply_to_message,omitempty"`
	ReplyToPollOptionID           *string                        `json:"reply_to_poll_option_id,omitempty"`
	ReplyToStory                  *Story                         `json:"reply_to_story,omitempty"`
	RichMessage                   *RichMessage                   `json:"rich_message,omitempty"`
	SenderBoostCount              *int64                         `json:"sender_boost_count,omitempty"`
	SenderBusinessBot             *User                          `json:"sender_business_bot,omitempty"`
	SenderChat                    *Chat                          `json:"sender_chat,omitempty"`
	SenderTag                     *string                        `json:"sender_tag,omitempty"`
	ShowCaptionAboveMedia         *bool                          `json:"show_caption_above_media,omitempty"`
	Sticker                       *Sticker                       `json:"sticker,omitempty"`
	Story                         *Story                         `json:"story,omitempty"`
	SuccessfulPayment             *SuccessfulPayment             `json:"successful_payment,omitempty"`
	SuggestedPostApprovalFailed   *SuggestedPostApprovalFailed   `json:"suggested_post_approval_failed,omitempty"`
	SuggestedPostApproved         *SuggestedPostApproved         `json:"suggested_post_approved,omitempty"`
	SuggestedPostDeclined         *SuggestedPostDeclined         `json:"suggested_post_declined,omitempty"`
	SuggestedPostInfo             *SuggestedPostInfo             `json:"suggested_post_info,omitempty"`
	SuggestedPostPaid             *SuggestedPostPaid             `json:"suggested_post_paid,omitempty"`
	SuggestedPostRefunded         *SuggestedPostRefunded         `json:"suggested_post_refunded,omitempty"`
	SupergroupChatCreated         *bool                          `json:"supergroup_chat_created,omitempty"`
	Text                          *string                        `json:"text,omitempty"`
	TonWalletTransfer             *TonWalletTransfer             `json:"ton_wallet_transfer,omitempty"`
	UniqueGift                    *UniqueGiftInfo                `json:"unique_gift,omitempty"`
	UsersShared                   *UsersShared                   `json:"users_shared,omitempty"`
	Venue                         *Venue                         `json:"venue,omitempty"`
	ViaBot                        *User                          `json:"via_bot,omitempty"`
	Video                         *Video                         `json:"video,omitempty"`
	VideoChatEnded                *VideoChatEnded                `json:"video_chat_ended,omitempty"`
	VideoChatParticipantsInvited  *VideoChatParticipantsInvited  `json:"video_chat_participants_invited,omitempty"`
	VideoChatScheduled            *VideoChatScheduled            `json:"video_chat_scheduled,omitempty"`
	VideoChatStarted              json.RawMessage                `json:"video_chat_started,omitempty"`
	VideoNote                     *VideoNote                     `json:"video_note,omitempty"`
	Voice                         *Voice                         `json:"voice,omitempty"`
	WebAppData                    *WebAppData                    `json:"web_app_data,omitempty"`
	Widget                        *Widget                        `json:"widget,omitempty"`
	WriteAccessAllowed            *WriteAccessAllowed            `json:"write_access_allowed,omitempty"`
}

func (v *Message) UnmarshalJSON(data []byte) error {
	type plain Message
	in := struct {
		*plain
		ForwardOrigin json.RawMessage `json:"forward_origin"`
		PinnedMessage json.RawMessage `json:"pinned_message"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.ForwardOrigin) > 0 {
		decoded, err := decodeObjectUnion(in.ForwardOrigin, DecodeMessageOrigin)
		if err != nil {
			return err
		}
		v.ForwardOrigin = decoded
	}
	if len(in.PinnedMessage) > 0 {
		decoded, err := decodeObjectUnion(in.PinnedMessage, DecodeMaybeInaccessibleMessage)
		if err != nil {
			return err
		}
		v.PinnedMessage = decoded
	}
	return nil
}

type MessageAutoDeleteTimerChanged struct {
	MessageAutoDeleteTime int64 `json:"message_auto_delete_time"`
}

type MessageEntity struct {
	CustomEmojiID  *string `json:"custom_emoji_id,omitempty"`
	DateTimeFormat *string `json:"date_time_format,omitempty"`
	Language       *string `json:"language,omitempty"`
	Length         int64   `json:"length"`
	Offset         int64   `json:"offset"`
	Type           string  `json:"type"`
	UnixTime       *int64  `json:"unix_time,omitempty"`
	URL            *string `json:"url,omitempty"`
	User           *User   `json:"user,omitempty"`
}

type MessageGenerationStopped struct {
	Chat            Chat   `json:"chat"`
	DraftID         int64  `json:"draft_id"`
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
}

type MessageId struct {
	MessageID int64 `json:"message_id"`
}

type MessageOriginChannel struct {
	AuthorSignature *string `json:"author_signature,omitempty"`
	Chat            Chat    `json:"chat"`
	Date            int64   `json:"date"`
	MessageID       int64   `json:"message_id"`
	Type            string  `json:"type"`
}

type MessageOriginChat struct {
	AuthorSignature *string `json:"author_signature,omitempty"`
	Date            int64   `json:"date"`
	SenderChat      Chat    `json:"sender_chat"`
	Type            string  `json:"type"`
}

type MessageOriginHiddenUser struct {
	Date           int64  `json:"date"`
	SenderUserName string `json:"sender_user_name"`
	Type           string `json:"type"`
}

type MessageOriginUser struct {
	Date       int64  `json:"date"`
	SenderUser User   `json:"sender_user"`
	Type       string `json:"type"`
}

type MessageReactionCountUpdated struct {
	Chat      Chat            `json:"chat"`
	Date      int64           `json:"date"`
	MessageID int64           `json:"message_id"`
	Reactions []ReactionCount `json:"reactions"`
}

type MessageReactionUpdated struct {
	ActorChat   *Chat          `json:"actor_chat,omitempty"`
	Chat        Chat           `json:"chat"`
	Date        int64          `json:"date"`
	MessageID   int64          `json:"message_id"`
	NewReaction []ReactionType `json:"new_reaction"`
	OldReaction []ReactionType `json:"old_reaction"`
	User        *User          `json:"user,omitempty"`
}

func (v *MessageReactionUpdated) UnmarshalJSON(data []byte) error {
	type plain MessageReactionUpdated
	in := struct {
		*plain
		NewReaction json.RawMessage `json:"new_reaction"`
		OldReaction json.RawMessage `json:"old_reaction"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.NewReaction) > 0 {
		decoded, err := decodeObjectUnions(in.NewReaction, DecodeReactionType)
		if err != nil {
			return err
		}
		v.NewReaction = decoded
	}
	if len(in.OldReaction) > 0 {
		decoded, err := decodeObjectUnions(in.OldReaction, DecodeReactionType)
		if err != nil {
			return err
		}
		v.OldReaction = decoded
	}
	return nil
}

type OrderInfo struct {
	Email           *string          `json:"email,omitempty"`
	Name            *string          `json:"name,omitempty"`
	PhoneNumber     *string          `json:"phone_number,omitempty"`
	ShippingAddress *ShippingAddress `json:"shipping_address,omitempty"`
}

type OwnedGiftRegular struct {
	CanBeUpgraded           *bool            `json:"can_be_upgraded,omitempty"`
	ConvertStarCount        *int64           `json:"convert_star_count,omitempty"`
	Entities                *[]MessageEntity `json:"entities,omitempty"`
	Gift                    Gift             `json:"gift"`
	IsPrivate               *bool            `json:"is_private,omitempty"`
	IsSaved                 *bool            `json:"is_saved,omitempty"`
	IsUpgradeSeparate       *bool            `json:"is_upgrade_separate,omitempty"`
	OwnedGiftID             *string          `json:"owned_gift_id,omitempty"`
	PrepaidUpgradeStarCount *int64           `json:"prepaid_upgrade_star_count,omitempty"`
	SendDate                int64            `json:"send_date"`
	SenderUser              *User            `json:"sender_user,omitempty"`
	Text                    *string          `json:"text,omitempty"`
	Type                    string           `json:"type"`
	UniqueGiftNumber        *int64           `json:"unique_gift_number,omitempty"`
	WasRefunded             *bool            `json:"was_refunded,omitempty"`
}

type OwnedGiftUnique struct {
	CanBeTransferred  *bool      `json:"can_be_transferred,omitempty"`
	Gift              UniqueGift `json:"gift"`
	IsSaved           *bool      `json:"is_saved,omitempty"`
	NextTransferDate  *int64     `json:"next_transfer_date,omitempty"`
	OwnedGiftID       *string    `json:"owned_gift_id,omitempty"`
	SendDate          int64      `json:"send_date"`
	SenderUser        *User      `json:"sender_user,omitempty"`
	TransferStarCount *int64     `json:"transfer_star_count,omitempty"`
	Type              string     `json:"type"`
}

type OwnedGifts struct {
	Gifts      []OwnedGift `json:"gifts"`
	NextOffset *string     `json:"next_offset,omitempty"`
	TotalCount int64       `json:"total_count"`
}

func (v *OwnedGifts) UnmarshalJSON(data []byte) error {
	type plain OwnedGifts
	in := struct {
		*plain
		Gifts json.RawMessage `json:"gifts"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Gifts) > 0 {
		decoded, err := decodeObjectUnions(in.Gifts, DecodeOwnedGift)
		if err != nil {
			return err
		}
		v.Gifts = decoded
	}
	return nil
}

type PaidMediaInfo struct {
	PaidMedia []PaidMedia `json:"paid_media"`
	StarCount int64       `json:"star_count"`
}

func (v *PaidMediaInfo) UnmarshalJSON(data []byte) error {
	type plain PaidMediaInfo
	in := struct {
		*plain
		PaidMedia json.RawMessage `json:"paid_media"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.PaidMedia) > 0 {
		decoded, err := decodeObjectUnions(in.PaidMedia, DecodePaidMedia)
		if err != nil {
			return err
		}
		v.PaidMedia = decoded
	}
	return nil
}

type PaidMediaLivePhoto struct {
	LivePhoto LivePhoto `json:"live_photo"`
	Type      string    `json:"type"`
}

type PaidMediaPhoto struct {
	Photo []PhotoSize `json:"photo"`
	Type  string      `json:"type"`
}

type PaidMediaPreview struct {
	Duration *int64 `json:"duration,omitempty"`
	Height   *int64 `json:"height,omitempty"`
	Type     string `json:"type"`
	Width    *int64 `json:"width,omitempty"`
}

type PaidMediaPurchased struct {
	From             User   `json:"from"`
	PaidMediaPayload string `json:"paid_media_payload"`
}

type PaidMediaVideo struct {
	Type  string `json:"type"`
	Video Video  `json:"video"`
}

type PaidMessagePriceChanged struct {
	PaidMessageStarCount int64 `json:"paid_message_star_count"`
}

type PaidMessagesWaived struct {
}

type PassportData struct {
	Credentials EncryptedCredentials       `json:"credentials"`
	Data        []EncryptedPassportElement `json:"data"`
}

type PassportElementErrorDataField struct {
	DataHash  string `json:"data_hash"`
	FieldName string `json:"field_name"`
	Message   string `json:"message"`
	Source    string `json:"source"`
	Type      string `json:"type"`
}

type PassportElementErrorFile struct {
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
	Source   string `json:"source"`
	Type     string `json:"type"`
}

type PassportElementErrorFiles struct {
	FileHashes []string `json:"file_hashes"`
	Message    string   `json:"message"`
	Source     string   `json:"source"`
	Type       string   `json:"type"`
}

type PassportElementErrorFrontSide struct {
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
	Source   string `json:"source"`
	Type     string `json:"type"`
}

type PassportElementErrorReverseSide struct {
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
	Source   string `json:"source"`
	Type     string `json:"type"`
}

type PassportElementErrorSelfie struct {
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
	Source   string `json:"source"`
	Type     string `json:"type"`
}

type PassportElementErrorTranslationFile struct {
	FileHash string `json:"file_hash"`
	Message  string `json:"message"`
	Source   string `json:"source"`
	Type     string `json:"type"`
}

type PassportElementErrorTranslationFiles struct {
	FileHashes []string `json:"file_hashes"`
	Message    string   `json:"message"`
	Source     string   `json:"source"`
	Type       string   `json:"type"`
}

type PassportElementErrorUnspecified struct {
	ElementHash string `json:"element_hash"`
	Message     string `json:"message"`
	Source      string `json:"source"`
	Type        string `json:"type"`
}

type PassportFile struct {
	FileDate     int64  `json:"file_date"`
	FileID       string `json:"file_id"`
	FileSize     int64  `json:"file_size"`
	FileUniqueID string `json:"file_unique_id"`
}

type PhotoSize struct {
	FileID       string `json:"file_id"`
	FileSize     *int64 `json:"file_size,omitempty"`
	FileUniqueID string `json:"file_unique_id"`
	Height       int64  `json:"height"`
	Width        int64  `json:"width"`
}

type Poll struct {
	AllowsMultipleAnswers bool             `json:"allows_multiple_answers"`
	AllowsRevoting        bool             `json:"allows_revoting"`
	CloseDate             *int64           `json:"close_date,omitempty"`
	CorrectOptionIds      *[]int64         `json:"correct_option_ids,omitempty"`
	CountryCodes          *[]string        `json:"country_codes,omitempty"`
	Description           *string          `json:"description,omitempty"`
	DescriptionEntities   *[]MessageEntity `json:"description_entities,omitempty"`
	Explanation           *string          `json:"explanation,omitempty"`
	ExplanationEntities   *[]MessageEntity `json:"explanation_entities,omitempty"`
	ExplanationMedia      *PollMedia       `json:"explanation_media,omitempty"`
	ID                    string           `json:"id"`
	IsAnonymous           bool             `json:"is_anonymous"`
	IsClosed              bool             `json:"is_closed"`
	Media                 *PollMedia       `json:"media,omitempty"`
	MembersOnly           bool             `json:"members_only"`
	OpenPeriod            *int64           `json:"open_period,omitempty"`
	Options               []PollOption     `json:"options"`
	Question              string           `json:"question"`
	QuestionEntities      *[]MessageEntity `json:"question_entities,omitempty"`
	TotalVoterCount       int64            `json:"total_voter_count"`
	Type                  string           `json:"type"`
}

type PollAnswer struct {
	OptionIds           []int64  `json:"option_ids"`
	OptionPersistentIds []string `json:"option_persistent_ids"`
	PollID              string   `json:"poll_id"`
	User                *User    `json:"user,omitempty"`
	VoterChat           *Chat    `json:"voter_chat,omitempty"`
}

type PollMedia struct {
	Animation *Animation   `json:"animation,omitempty"`
	Audio     *Audio       `json:"audio,omitempty"`
	Document  *Document    `json:"document,omitempty"`
	Link      *Link        `json:"link,omitempty"`
	LivePhoto *LivePhoto   `json:"live_photo,omitempty"`
	Location  *Location    `json:"location,omitempty"`
	Photo     *[]PhotoSize `json:"photo,omitempty"`
	Sticker   *Sticker     `json:"sticker,omitempty"`
	Venue     *Venue       `json:"venue,omitempty"`
	Video     *Video       `json:"video,omitempty"`
}

type PollOption struct {
	AddedByChat  *Chat            `json:"added_by_chat,omitempty"`
	AddedByUser  *User            `json:"added_by_user,omitempty"`
	AdditionDate *int64           `json:"addition_date,omitempty"`
	Media        *PollMedia       `json:"media,omitempty"`
	PersistentID string           `json:"persistent_id"`
	Text         string           `json:"text"`
	TextEntities *[]MessageEntity `json:"text_entities,omitempty"`
	VoterCount   int64            `json:"voter_count"`
}

type PollOptionAdded struct {
	OptionPersistentID string                   `json:"option_persistent_id"`
	OptionText         string                   `json:"option_text"`
	OptionTextEntities *[]MessageEntity         `json:"option_text_entities,omitempty"`
	PollMessage        MaybeInaccessibleMessage `json:"poll_message,omitempty"`
}

func (v *PollOptionAdded) UnmarshalJSON(data []byte) error {
	type plain PollOptionAdded
	in := struct {
		*plain
		PollMessage json.RawMessage `json:"poll_message"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.PollMessage) > 0 {
		decoded, err := decodeObjectUnion(in.PollMessage, DecodeMaybeInaccessibleMessage)
		if err != nil {
			return err
		}
		v.PollMessage = decoded
	}
	return nil
}

type PollOptionDeleted struct {
	OptionPersistentID string                   `json:"option_persistent_id"`
	OptionText         string                   `json:"option_text"`
	OptionTextEntities *[]MessageEntity         `json:"option_text_entities,omitempty"`
	PollMessage        MaybeInaccessibleMessage `json:"poll_message,omitempty"`
}

func (v *PollOptionDeleted) UnmarshalJSON(data []byte) error {
	type plain PollOptionDeleted
	in := struct {
		*plain
		PollMessage json.RawMessage `json:"poll_message"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.PollMessage) > 0 {
		decoded, err := decodeObjectUnion(in.PollMessage, DecodeMaybeInaccessibleMessage)
		if err != nil {
			return err
		}
		v.PollMessage = decoded
	}
	return nil
}

type PreCheckoutQuery struct {
	Currency         string     `json:"currency"`
	From             User       `json:"from"`
	ID               string     `json:"id"`
	InvoicePayload   string     `json:"invoice_payload"`
	OrderInfo        *OrderInfo `json:"order_info,omitempty"`
	ShippingOptionID *string    `json:"shipping_option_id,omitempty"`
	TotalAmount      int64      `json:"total_amount"`
}

type PreparedInlineMessage struct {
	ExpirationDate int64  `json:"expiration_date"`
	ID             string `json:"id"`
}

type PreparedKeyboardButton struct {
	ID string `json:"id"`
}

type ProximityAlertTriggered struct {
	Distance int64 `json:"distance"`
	Traveler User  `json:"traveler"`
	Watcher  User  `json:"watcher"`
}

type ReactionCount struct {
	TotalCount int64        `json:"total_count"`
	Type       ReactionType `json:"type"`
}

func (v *ReactionCount) UnmarshalJSON(data []byte) error {
	type plain ReactionCount
	in := struct {
		*plain
		Type json.RawMessage `json:"type"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Type) > 0 {
		decoded, err := decodeObjectUnion(in.Type, DecodeReactionType)
		if err != nil {
			return err
		}
		v.Type = decoded
	}
	return nil
}

type ReactionTypeCustomEmoji struct {
	CustomEmojiID string `json:"custom_emoji_id"`
	Type          string `json:"type"`
}

type ReactionTypeEmoji struct {
	Emoji string `json:"emoji"`
	Type  string `json:"type"`
}

type ReactionTypePaid struct {
	Type string `json:"type"`
}

type RefundedPayment struct {
	Currency                string  `json:"currency"`
	InvoicePayload          string  `json:"invoice_payload"`
	ProviderPaymentChargeID *string `json:"provider_payment_charge_id,omitempty"`
	TelegramPaymentChargeID string  `json:"telegram_payment_charge_id"`
	TotalAmount             int64   `json:"total_amount"`
}

type ReplyKeyboardMarkup struct {
	ForceReply            *bool              `json:"force_reply,omitempty"`
	InputFieldPlaceholder *string            `json:"input_field_placeholder,omitempty"`
	IsPersistent          *bool              `json:"is_persistent,omitempty"`
	Keyboard              [][]KeyboardButton `json:"keyboard"`
	OneTimeKeyboard       *bool              `json:"one_time_keyboard,omitempty"`
	ResizeKeyboard        *bool              `json:"resize_keyboard,omitempty"`
	Selective             *bool              `json:"selective,omitempty"`
}

type ReplyKeyboardRemove struct {
	RemoveKeyboard bool  `json:"remove_keyboard"`
	Selective      *bool `json:"selective,omitempty"`
}

type ReplyParameters struct {
	AllowSendingWithoutReply *bool            `json:"allow_sending_without_reply,omitempty"`
	ChatID                   json.RawMessage  `json:"chat_id,omitempty"`
	ChecklistTaskID          *int64           `json:"checklist_task_id,omitempty"`
	EphemeralMessageID       *int64           `json:"ephemeral_message_id,omitempty"`
	MessageID                *int64           `json:"message_id,omitempty"`
	PollOptionID             *string          `json:"poll_option_id,omitempty"`
	Quote                    *string          `json:"quote,omitempty"`
	QuoteEntities            *[]MessageEntity `json:"quote_entities,omitempty"`
	QuoteParseMode           *string          `json:"quote_parse_mode,omitempty"`
	QuotePosition            *int64           `json:"quote_position,omitempty"`
	QuoteRichTexts           []RichText       `json:"quote_rich_texts,omitempty"`
}

func (v *ReplyParameters) UnmarshalJSON(data []byte) error {
	type plain ReplyParameters
	in := struct {
		*plain
		QuoteRichTexts json.RawMessage `json:"quote_rich_texts"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.QuoteRichTexts) > 0 {
		decoded, err := decodeRichTextSequence(in.QuoteRichTexts)
		if err != nil {
			return err
		}
		v.QuoteRichTexts = decoded
	}
	return nil
}

type ResponseParameters struct {
	MigrateToChatID *int64 `json:"migrate_to_chat_id,omitempty"`
	RetryAfter      *int64 `json:"retry_after,omitempty"`
}

type RevenueWithdrawalStateFailed struct {
	Type string `json:"type"`
}

type RevenueWithdrawalStatePending struct {
	Type string `json:"type"`
}

type RevenueWithdrawalStateSucceeded struct {
	Date int64  `json:"date"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

type RichBlockAnchor struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type RichBlockAnimation struct {
	Animation  Animation         `json:"animation"`
	Caption    *RichBlockCaption `json:"caption,omitempty"`
	HasSpoiler *bool             `json:"has_spoiler,omitempty"`
	Type       string            `json:"type"`
}

type RichBlockAudio struct {
	Audio   Audio             `json:"audio"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Type    string            `json:"type"`
}

type RichBlockBlockQuotation struct {
	Blocks []RichBlock `json:"blocks"`
	Credit RichText    `json:"credit,omitempty"`
	Type   string      `json:"type"`
}

func (v *RichBlockBlockQuotation) UnmarshalJSON(data []byte) error {
	type plain RichBlockBlockQuotation
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
		Credit json.RawMessage `json:"credit"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	if len(in.Credit) > 0 {
		decoded, err := DecodeRichTextJSON(in.Credit)
		if err != nil {
			return err
		}
		v.Credit = decoded
	}
	return nil
}

type RichBlockButtons struct {
	Align   *string             `json:"align,omitempty"`
	Buttons []RichMessageButton `json:"buttons"`
	Type    string              `json:"type"`
}

type RichBlockCaption struct {
	Credit RichText `json:"credit,omitempty"`
	Text   RichText `json:"text"`
}

func (v *RichBlockCaption) UnmarshalJSON(data []byte) error {
	type plain RichBlockCaption
	in := struct {
		*plain
		Credit json.RawMessage `json:"credit"`
		Text   json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Credit) > 0 {
		decoded, err := DecodeRichTextJSON(in.Credit)
		if err != nil {
			return err
		}
		v.Credit = decoded
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockCollage struct {
	Blocks  []RichBlock       `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Type    string            `json:"type"`
}

func (v *RichBlockCollage) UnmarshalJSON(data []byte) error {
	type plain RichBlockCollage
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type RichBlockDetails struct {
	Blocks  []RichBlock `json:"blocks"`
	IsOpen  *bool       `json:"is_open,omitempty"`
	Summary RichText    `json:"summary"`
	Type    string      `json:"type"`
}

func (v *RichBlockDetails) UnmarshalJSON(data []byte) error {
	type plain RichBlockDetails
	in := struct {
		*plain
		Blocks  json.RawMessage `json:"blocks"`
		Summary json.RawMessage `json:"summary"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	if len(in.Summary) > 0 {
		decoded, err := DecodeRichTextJSON(in.Summary)
		if err != nil {
			return err
		}
		v.Summary = decoded
	}
	return nil
}

type RichBlockDivider struct {
	Type string `json:"type"`
}

type RichBlockDocument struct {
	Caption  *RichBlockCaption `json:"caption,omitempty"`
	Document Document          `json:"document"`
	Type     string            `json:"type"`
}

type RichBlockExpandableBlockQuotation struct {
	Blocks []RichBlock `json:"blocks"`
	Credit RichText    `json:"credit,omitempty"`
	Type   string      `json:"type"`
}

func (v *RichBlockExpandableBlockQuotation) UnmarshalJSON(data []byte) error {
	type plain RichBlockExpandableBlockQuotation
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
		Credit json.RawMessage `json:"credit"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	if len(in.Credit) > 0 {
		decoded, err := DecodeRichTextJSON(in.Credit)
		if err != nil {
			return err
		}
		v.Credit = decoded
	}
	return nil
}

type RichBlockFooter struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichBlockFooter) UnmarshalJSON(data []byte) error {
	type plain RichBlockFooter
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockList struct {
	Items []RichBlockListItem `json:"items"`
	Type  string              `json:"type"`
}

type RichBlockListItem struct {
	Blocks      []RichBlock `json:"blocks"`
	HasCheckbox *bool       `json:"has_checkbox,omitempty"`
	IsChecked   *bool       `json:"is_checked,omitempty"`
	Label       string      `json:"label"`
	Type        *string     `json:"type,omitempty"`
	Value       *int64      `json:"value,omitempty"`
}

func (v *RichBlockListItem) UnmarshalJSON(data []byte) error {
	type plain RichBlockListItem
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type RichBlockMap struct {
	Caption  *RichBlockCaption `json:"caption,omitempty"`
	Height   int64             `json:"height"`
	Location Location          `json:"location"`
	Type     string            `json:"type"`
	Width    int64             `json:"width"`
	Zoom     int64             `json:"zoom"`
}

type RichBlockMathematicalExpression struct {
	Expression string `json:"expression"`
	Type       string `json:"type"`
}

type RichBlockParagraph struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichBlockParagraph) UnmarshalJSON(data []byte) error {
	type plain RichBlockParagraph
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockPhoto struct {
	Caption    *RichBlockCaption `json:"caption,omitempty"`
	HasSpoiler *bool             `json:"has_spoiler,omitempty"`
	Photo      []PhotoSize       `json:"photo"`
	Type       string            `json:"type"`
}

type RichBlockPreformatted struct {
	Language *string  `json:"language,omitempty"`
	Text     RichText `json:"text"`
	Type     string   `json:"type"`
}

func (v *RichBlockPreformatted) UnmarshalJSON(data []byte) error {
	type plain RichBlockPreformatted
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockPullQuotation struct {
	Credit RichText `json:"credit,omitempty"`
	Text   RichText `json:"text"`
	Type   string   `json:"type"`
}

func (v *RichBlockPullQuotation) UnmarshalJSON(data []byte) error {
	type plain RichBlockPullQuotation
	in := struct {
		*plain
		Credit json.RawMessage `json:"credit"`
		Text   json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Credit) > 0 {
		decoded, err := DecodeRichTextJSON(in.Credit)
		if err != nil {
			return err
		}
		v.Credit = decoded
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockSectionHeading struct {
	Size int64    `json:"size"`
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichBlockSectionHeading) UnmarshalJSON(data []byte) error {
	type plain RichBlockSectionHeading
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockSlideshow struct {
	Blocks  []RichBlock       `json:"blocks"`
	Caption *RichBlockCaption `json:"caption,omitempty"`
	Type    string            `json:"type"`
}

func (v *RichBlockSlideshow) UnmarshalJSON(data []byte) error {
	type plain RichBlockSlideshow
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type RichBlockTable struct {
	Caption    RichText               `json:"caption,omitempty"`
	Cells      [][]RichBlockTableCell `json:"cells"`
	IsBordered *bool                  `json:"is_bordered,omitempty"`
	IsCompact  *bool                  `json:"is_compact,omitempty"`
	IsStriped  *bool                  `json:"is_striped,omitempty"`
	Type       string                 `json:"type"`
}

func (v *RichBlockTable) UnmarshalJSON(data []byte) error {
	type plain RichBlockTable
	in := struct {
		*plain
		Caption json.RawMessage `json:"caption"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Caption) > 0 {
		decoded, err := DecodeRichTextJSON(in.Caption)
		if err != nil {
			return err
		}
		v.Caption = decoded
	}
	return nil
}

type RichBlockTableCell struct {
	Align    string   `json:"align"`
	Colspan  *int64   `json:"colspan,omitempty"`
	IsHeader *bool    `json:"is_header,omitempty"`
	Rowspan  *int64   `json:"rowspan,omitempty"`
	Text     RichText `json:"text,omitempty"`
	Valign   string   `json:"valign"`
}

func (v *RichBlockTableCell) UnmarshalJSON(data []byte) error {
	type plain RichBlockTableCell
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockThinking struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichBlockThinking) UnmarshalJSON(data []byte) error {
	type plain RichBlockThinking
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichBlockVideo struct {
	Caption    *RichBlockCaption `json:"caption,omitempty"`
	HasSpoiler *bool             `json:"has_spoiler,omitempty"`
	Type       string            `json:"type"`
	Video      Video             `json:"video"`
}

type RichBlockVoiceNote struct {
	Caption   *RichBlockCaption `json:"caption,omitempty"`
	Type      string            `json:"type"`
	VoiceNote Voice             `json:"voice_note"`
}

type RichMessage struct {
	Blocks []RichBlock `json:"blocks"`
	IsRtl  *bool       `json:"is_rtl,omitempty"`
}

func (v *RichMessage) UnmarshalJSON(data []byte) error {
	type plain RichMessage
	in := struct {
		*plain
		Blocks json.RawMessage `json:"blocks"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Blocks) > 0 {
		decoded, err := decodeObjectUnions(in.Blocks, DecodeRichBlock)
		if err != nil {
			return err
		}
		v.Blocks = decoded
	}
	return nil
}

type RichMessageButton struct {
	CallbackData                 *string                      `json:"callback_data,omitempty"`
	CopyText                     *CopyTextButton              `json:"copy_text,omitempty"`
	Disabled                     json.RawMessage              `json:"disabled,omitempty"`
	LoginURL                     *LoginUrl                    `json:"login_url,omitempty"`
	Style                        *string                      `json:"style,omitempty"`
	SwitchInlineQuery            *string                      `json:"switch_inline_query,omitempty"`
	SwitchInlineQueryChosenChat  *SwitchInlineQueryChosenChat `json:"switch_inline_query_chosen_chat,omitempty"`
	SwitchInlineQueryCurrentChat *string                      `json:"switch_inline_query_current_chat,omitempty"`
	Text                         RichText                     `json:"text"`
	URL                          *string                      `json:"url,omitempty"`
	WebApp                       *WebAppInfo                  `json:"web_app,omitempty"`
}

func (v *RichMessageButton) UnmarshalJSON(data []byte) error {
	type plain RichMessageButton
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextAnchor struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type RichTextAnchorLink struct {
	AnchorName string   `json:"anchor_name"`
	Text       RichText `json:"text"`
	Type       string   `json:"type"`
}

func (v *RichTextAnchorLink) UnmarshalJSON(data []byte) error {
	type plain RichTextAnchorLink
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextBankCardNumber struct {
	BankCardNumber string   `json:"bank_card_number"`
	Text           RichText `json:"text"`
	Type           string   `json:"type"`
}

func (v *RichTextBankCardNumber) UnmarshalJSON(data []byte) error {
	type plain RichTextBankCardNumber
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextBold struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextBold) UnmarshalJSON(data []byte) error {
	type plain RichTextBold
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextBotCommand struct {
	BotCommand string   `json:"bot_command"`
	Text       RichText `json:"text"`
	Type       string   `json:"type"`
}

func (v *RichTextBotCommand) UnmarshalJSON(data []byte) error {
	type plain RichTextBotCommand
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextButton struct {
	Button RichMessageButton `json:"button"`
	Type   string            `json:"type"`
}

type RichTextCashtag struct {
	Cashtag string   `json:"cashtag"`
	Text    RichText `json:"text"`
	Type    string   `json:"type"`
}

func (v *RichTextCashtag) UnmarshalJSON(data []byte) error {
	type plain RichTextCashtag
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextCode struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextCode) UnmarshalJSON(data []byte) error {
	type plain RichTextCode
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextCustomEmoji struct {
	AlternativeText string `json:"alternative_text"`
	CustomEmojiID   string `json:"custom_emoji_id"`
	Type            string `json:"type"`
}

type RichTextDateTime struct {
	DateTimeFormat string   `json:"date_time_format"`
	Text           RichText `json:"text"`
	Type           string   `json:"type"`
	UnixTime       int64    `json:"unix_time"`
}

func (v *RichTextDateTime) UnmarshalJSON(data []byte) error {
	type plain RichTextDateTime
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextEmailAddress struct {
	EmailAddress string   `json:"email_address"`
	Text         RichText `json:"text"`
	Type         string   `json:"type"`
}

func (v *RichTextEmailAddress) UnmarshalJSON(data []byte) error {
	type plain RichTextEmailAddress
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextHashtag struct {
	Hashtag string   `json:"hashtag"`
	Text    RichText `json:"text"`
	Type    string   `json:"type"`
}

func (v *RichTextHashtag) UnmarshalJSON(data []byte) error {
	type plain RichTextHashtag
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextItalic struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextItalic) UnmarshalJSON(data []byte) error {
	type plain RichTextItalic
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextMarked struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextMarked) UnmarshalJSON(data []byte) error {
	type plain RichTextMarked
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextMathematicalExpression struct {
	Expression string `json:"expression"`
	Type       string `json:"type"`
}

type RichTextMention struct {
	Text     RichText `json:"text"`
	Type     string   `json:"type"`
	Username string   `json:"username"`
}

func (v *RichTextMention) UnmarshalJSON(data []byte) error {
	type plain RichTextMention
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextPhoneNumber struct {
	PhoneNumber string   `json:"phone_number"`
	Text        RichText `json:"text"`
	Type        string   `json:"type"`
}

func (v *RichTextPhoneNumber) UnmarshalJSON(data []byte) error {
	type plain RichTextPhoneNumber
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextReference struct {
	Name string   `json:"name"`
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextReference) UnmarshalJSON(data []byte) error {
	type plain RichTextReference
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextReferenceLink struct {
	ReferenceName string   `json:"reference_name"`
	Text          RichText `json:"text"`
	Type          string   `json:"type"`
}

func (v *RichTextReferenceLink) UnmarshalJSON(data []byte) error {
	type plain RichTextReferenceLink
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextSpoiler struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextSpoiler) UnmarshalJSON(data []byte) error {
	type plain RichTextSpoiler
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextStrikethrough struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextStrikethrough) UnmarshalJSON(data []byte) error {
	type plain RichTextStrikethrough
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextSubscript struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextSubscript) UnmarshalJSON(data []byte) error {
	type plain RichTextSubscript
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextSuperscript struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextSuperscript) UnmarshalJSON(data []byte) error {
	type plain RichTextSuperscript
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextTextMention struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
	User User     `json:"user"`
}

func (v *RichTextTextMention) UnmarshalJSON(data []byte) error {
	type plain RichTextTextMention
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextTonAddress struct {
	Address string   `json:"address"`
	Text    RichText `json:"text"`
	Type    string   `json:"type"`
}

func (v *RichTextTonAddress) UnmarshalJSON(data []byte) error {
	type plain RichTextTonAddress
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextUnderline struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
}

func (v *RichTextUnderline) UnmarshalJSON(data []byte) error {
	type plain RichTextUnderline
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type RichTextUrl struct {
	Text RichText `json:"text"`
	Type string   `json:"type"`
	URL  string   `json:"url"`
}

func (v *RichTextUrl) UnmarshalJSON(data []byte) error {
	type plain RichTextUrl
	in := struct {
		*plain
		Text json.RawMessage `json:"text"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Text) > 0 {
		decoded, err := DecodeRichTextJSON(in.Text)
		if err != nil {
			return err
		}
		v.Text = decoded
	}
	return nil
}

type SentGuestMessage struct {
	InlineMessageID string `json:"inline_message_id"`
}

type SentWebAppMessage struct {
	InlineMessageID *string `json:"inline_message_id,omitempty"`
}

type SharedUser struct {
	FirstName *string      `json:"first_name,omitempty"`
	LastName  *string      `json:"last_name,omitempty"`
	Photo     *[]PhotoSize `json:"photo,omitempty"`
	UserID    int64        `json:"user_id"`
	Username  *string      `json:"username,omitempty"`
}

type SharedWidgetQuery struct {
	Data     string          `json:"data"`
	From     User            `json:"from"`
	ID       string          `json:"id"`
	Type     WidgetQueryType `json:"type"`
	WidgetID string          `json:"widget_id"`
}

func (v *SharedWidgetQuery) UnmarshalJSON(data []byte) error {
	type plain SharedWidgetQuery
	in := struct {
		*plain
		Type json.RawMessage `json:"type"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Type) > 0 {
		decoded, err := decodeObjectUnion(in.Type, DecodeWidgetQueryType)
		if err != nil {
			return err
		}
		v.Type = decoded
	}
	return nil
}

type ShippingAddress struct {
	City        string `json:"city"`
	CountryCode string `json:"country_code"`
	PostCode    string `json:"post_code"`
	State       string `json:"state"`
	StreetLine1 string `json:"street_line1"`
	StreetLine2 string `json:"street_line2"`
}

type ShippingOption struct {
	ID     string         `json:"id"`
	Prices []LabeledPrice `json:"prices"`
	Title  string         `json:"title"`
}

type ShippingQuery struct {
	From            User            `json:"from"`
	ID              string          `json:"id"`
	InvoicePayload  string          `json:"invoice_payload"`
	ShippingAddress ShippingAddress `json:"shipping_address"`
}

type StarAmount struct {
	Amount         int64  `json:"amount"`
	NanostarAmount *int64 `json:"nanostar_amount,omitempty"`
}

type StarTransaction struct {
	Amount         int64              `json:"amount"`
	Date           int64              `json:"date"`
	ID             string             `json:"id"`
	NanostarAmount *int64             `json:"nanostar_amount,omitempty"`
	Receiver       TransactionPartner `json:"receiver,omitempty"`
	Source         TransactionPartner `json:"source,omitempty"`
}

func (v *StarTransaction) UnmarshalJSON(data []byte) error {
	type plain StarTransaction
	in := struct {
		*plain
		Receiver json.RawMessage `json:"receiver"`
		Source   json.RawMessage `json:"source"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Receiver) > 0 {
		decoded, err := decodeObjectUnion(in.Receiver, DecodeTransactionPartner)
		if err != nil {
			return err
		}
		v.Receiver = decoded
	}
	if len(in.Source) > 0 {
		decoded, err := decodeObjectUnion(in.Source, DecodeTransactionPartner)
		if err != nil {
			return err
		}
		v.Source = decoded
	}
	return nil
}

type StarTransactions struct {
	Transactions []StarTransaction `json:"transactions"`
}

type Sticker struct {
	CustomEmojiID    *string       `json:"custom_emoji_id,omitempty"`
	Emoji            *string       `json:"emoji,omitempty"`
	FileID           string        `json:"file_id"`
	FileSize         *int64        `json:"file_size,omitempty"`
	FileUniqueID     string        `json:"file_unique_id"`
	Height           int64         `json:"height"`
	IsAnimated       bool          `json:"is_animated"`
	IsVideo          bool          `json:"is_video"`
	MaskPosition     *MaskPosition `json:"mask_position,omitempty"`
	NeedsRepainting  *bool         `json:"needs_repainting,omitempty"`
	PremiumAnimation *File         `json:"premium_animation,omitempty"`
	SetName          *string       `json:"set_name,omitempty"`
	Thumbnail        *PhotoSize    `json:"thumbnail,omitempty"`
	Type             string        `json:"type"`
	Width            int64         `json:"width"`
}

type StickerSet struct {
	Name        string     `json:"name"`
	StickerType string     `json:"sticker_type"`
	Stickers    []Sticker  `json:"stickers"`
	Thumbnail   *PhotoSize `json:"thumbnail,omitempty"`
	Title       string     `json:"title"`
}

type Story struct {
	Chat Chat  `json:"chat"`
	ID   int64 `json:"id"`
}

type StoryArea struct {
	Position AreaPosition  `json:"position"`
	Type     StoryAreaType `json:"type"`
}

func (v *StoryArea) UnmarshalJSON(data []byte) error {
	type plain StoryArea
	in := struct {
		*plain
		Type json.RawMessage `json:"type"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Type) > 0 {
		decoded, err := decodeObjectUnion(in.Type, DecodeStoryAreaType)
		if err != nil {
			return err
		}
		v.Type = decoded
	}
	return nil
}

type StoryAreaTypeLink struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type StoryAreaTypeLocation struct {
	Address   *LocationAddress `json:"address,omitempty"`
	Latitude  float64          `json:"latitude"`
	Longitude float64          `json:"longitude"`
	Type      string           `json:"type"`
}

type StoryAreaTypeSuggestedReaction struct {
	IsDark       *bool        `json:"is_dark,omitempty"`
	IsFlipped    *bool        `json:"is_flipped,omitempty"`
	ReactionType ReactionType `json:"reaction_type"`
	Type         string       `json:"type"`
}

func (v *StoryAreaTypeSuggestedReaction) UnmarshalJSON(data []byte) error {
	type plain StoryAreaTypeSuggestedReaction
	in := struct {
		*plain
		ReactionType json.RawMessage `json:"reaction_type"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.ReactionType) > 0 {
		decoded, err := decodeObjectUnion(in.ReactionType, DecodeReactionType)
		if err != nil {
			return err
		}
		v.ReactionType = decoded
	}
	return nil
}

type StoryAreaTypeUniqueGift struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type StoryAreaTypeWeather struct {
	BackgroundColor int64   `json:"background_color"`
	Emoji           string  `json:"emoji"`
	Temperature     float64 `json:"temperature"`
	Type            string  `json:"type"`
}

type SuccessfulPayment struct {
	Currency                   string     `json:"currency"`
	InvoicePayload             string     `json:"invoice_payload"`
	IsFirstRecurring           *bool      `json:"is_first_recurring,omitempty"`
	IsRecurring                *bool      `json:"is_recurring,omitempty"`
	OrderInfo                  *OrderInfo `json:"order_info,omitempty"`
	ProviderPaymentChargeID    string     `json:"provider_payment_charge_id"`
	ShippingOptionID           *string    `json:"shipping_option_id,omitempty"`
	SubscriptionExpirationDate *int64     `json:"subscription_expiration_date,omitempty"`
	TelegramPaymentChargeID    string     `json:"telegram_payment_charge_id"`
	TotalAmount                int64      `json:"total_amount"`
}

type SuggestedPostApprovalFailed struct {
	Price                SuggestedPostPrice `json:"price"`
	SuggestedPostMessage *Message           `json:"suggested_post_message,omitempty"`
}

type SuggestedPostApproved struct {
	Price                *SuggestedPostPrice `json:"price,omitempty"`
	SendDate             int64               `json:"send_date"`
	SuggestedPostMessage *Message            `json:"suggested_post_message,omitempty"`
}

type SuggestedPostDeclined struct {
	Comment              *string  `json:"comment,omitempty"`
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
}

type SuggestedPostInfo struct {
	Price    *SuggestedPostPrice `json:"price,omitempty"`
	SendDate *int64              `json:"send_date,omitempty"`
	State    string              `json:"state"`
}

type SuggestedPostPaid struct {
	Amount               *int64      `json:"amount,omitempty"`
	Currency             string      `json:"currency"`
	StarAmount           *StarAmount `json:"star_amount,omitempty"`
	SuggestedPostMessage *Message    `json:"suggested_post_message,omitempty"`
}

type SuggestedPostParameters struct {
	Price    *SuggestedPostPrice `json:"price,omitempty"`
	SendDate *int64              `json:"send_date,omitempty"`
}

type SuggestedPostPrice struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type SuggestedPostRefunded struct {
	Reason               string   `json:"reason"`
	SuggestedPostMessage *Message `json:"suggested_post_message,omitempty"`
}

type SwitchInlineQueryChosenChat struct {
	AllowBotChats     *bool   `json:"allow_bot_chats,omitempty"`
	AllowChannelChats *bool   `json:"allow_channel_chats,omitempty"`
	AllowGroupChats   *bool   `json:"allow_group_chats,omitempty"`
	AllowUserChats    *bool   `json:"allow_user_chats,omitempty"`
	Query             *string `json:"query,omitempty"`
}

type TextQuote struct {
	Entities  *[]MessageEntity `json:"entities,omitempty"`
	IsManual  *bool            `json:"is_manual,omitempty"`
	Position  int64            `json:"position"`
	RichTexts []RichText       `json:"rich_texts,omitempty"`
	Text      string           `json:"text"`
}

func (v *TextQuote) UnmarshalJSON(data []byte) error {
	type plain TextQuote
	in := struct {
		*plain
		RichTexts json.RawMessage `json:"rich_texts"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.RichTexts) > 0 {
		decoded, err := decodeRichTextSequence(in.RichTexts)
		if err != nil {
			return err
		}
		v.RichTexts = decoded
	}
	return nil
}

type TonNft struct {
	Address           string             `json:"address"`
	Attributes        *[]TonNftAttribute `json:"attributes,omitempty"`
	CollectionAddress *string            `json:"collection_address,omitempty"`
	Description       string             `json:"description"`
	Gift              *UniqueGift        `json:"gift,omitempty"`
	Index             string             `json:"index"`
	Name              string             `json:"name"`
}

type TonNftAttribute struct {
	TraitType string `json:"trait_type"`
	Value     string `json:"value"`
}

type TonWalletCard struct {
	Address              string                 `json:"address"`
	Amount               string                 `json:"amount"`
	BackgroundNftAddress *string                `json:"background_nft_address,omitempty"`
	Stickers             []TonWalletCardSticker `json:"stickers"`
}

type TonWalletCardSticker struct {
	Nft      TonNft       `json:"nft"`
	Position AreaPosition `json:"position"`
}

type TonWalletTransfer struct {
	Amount        string  `json:"amount"`
	Comment       *string `json:"comment,omitempty"`
	PeerAddress   string  `json:"peer_address"`
	TransactionID string  `json:"transaction_id"`
}

type TransactionPartnerAffiliateProgram struct {
	CommissionPerMille int64  `json:"commission_per_mille"`
	SponsorUser        *User  `json:"sponsor_user,omitempty"`
	Type               string `json:"type"`
}

type TransactionPartnerChat struct {
	Chat Chat   `json:"chat"`
	Gift *Gift  `json:"gift,omitempty"`
	Type string `json:"type"`
}

type TransactionPartnerFragment struct {
	Type            string                 `json:"type"`
	WithdrawalState RevenueWithdrawalState `json:"withdrawal_state,omitempty"`
}

func (v *TransactionPartnerFragment) UnmarshalJSON(data []byte) error {
	type plain TransactionPartnerFragment
	in := struct {
		*plain
		WithdrawalState json.RawMessage `json:"withdrawal_state"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.WithdrawalState) > 0 {
		decoded, err := decodeObjectUnion(in.WithdrawalState, DecodeRevenueWithdrawalState)
		if err != nil {
			return err
		}
		v.WithdrawalState = decoded
	}
	return nil
}

type TransactionPartnerOther struct {
	Type string `json:"type"`
}

type TransactionPartnerTelegramAds struct {
	Type string `json:"type"`
}

type TransactionPartnerTelegramApi struct {
	RequestCount int64  `json:"request_count"`
	Type         string `json:"type"`
}

type TransactionPartnerUser struct {
	Affiliate                   *AffiliateInfo `json:"affiliate,omitempty"`
	Gift                        *Gift          `json:"gift,omitempty"`
	InvoicePayload              *string        `json:"invoice_payload,omitempty"`
	PaidMedia                   []PaidMedia    `json:"paid_media,omitempty"`
	PaidMediaPayload            *string        `json:"paid_media_payload,omitempty"`
	PremiumSubscriptionDuration *int64         `json:"premium_subscription_duration,omitempty"`
	SubscriptionPeriod          *int64         `json:"subscription_period,omitempty"`
	TransactionType             string         `json:"transaction_type"`
	Type                        string         `json:"type"`
	User                        User           `json:"user"`
}

func (v *TransactionPartnerUser) UnmarshalJSON(data []byte) error {
	type plain TransactionPartnerUser
	in := struct {
		*plain
		PaidMedia json.RawMessage `json:"paid_media"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.PaidMedia) > 0 {
		decoded, err := decodeObjectUnions(in.PaidMedia, DecodePaidMedia)
		if err != nil {
			return err
		}
		v.PaidMedia = decoded
	}
	return nil
}

type UniqueGift struct {
	Backdrop         UniqueGiftBackdrop `json:"backdrop"`
	BaseName         string             `json:"base_name"`
	Colors           *UniqueGiftColors  `json:"colors,omitempty"`
	GiftID           string             `json:"gift_id"`
	IsBurned         *bool              `json:"is_burned,omitempty"`
	IsFromBlockchain *bool              `json:"is_from_blockchain,omitempty"`
	IsPremium        *bool              `json:"is_premium,omitempty"`
	Model            UniqueGiftModel    `json:"model"`
	Name             string             `json:"name"`
	Number           int64              `json:"number"`
	PublisherChat    *Chat              `json:"publisher_chat,omitempty"`
	Symbol           UniqueGiftSymbol   `json:"symbol"`
}

type UniqueGiftBackdrop struct {
	Colors         UniqueGiftBackdropColors `json:"colors"`
	Name           string                   `json:"name"`
	RarityPerMille int64                    `json:"rarity_per_mille"`
}

type UniqueGiftBackdropColors struct {
	CenterColor int64 `json:"center_color"`
	EdgeColor   int64 `json:"edge_color"`
	SymbolColor int64 `json:"symbol_color"`
	TextColor   int64 `json:"text_color"`
}

type UniqueGiftColors struct {
	DarkThemeMainColor    int64   `json:"dark_theme_main_color"`
	DarkThemeOtherColors  []int64 `json:"dark_theme_other_colors"`
	LightThemeMainColor   int64   `json:"light_theme_main_color"`
	LightThemeOtherColors []int64 `json:"light_theme_other_colors"`
	ModelCustomEmojiID    string  `json:"model_custom_emoji_id"`
	SymbolCustomEmojiID   string  `json:"symbol_custom_emoji_id"`
}

type UniqueGiftInfo struct {
	Entities           *[]MessageEntity `json:"entities,omitempty"`
	Gift               UniqueGift       `json:"gift"`
	IsPrivate          *bool            `json:"is_private,omitempty"`
	LastResaleAmount   *int64           `json:"last_resale_amount,omitempty"`
	LastResaleCurrency *string          `json:"last_resale_currency,omitempty"`
	NextTransferDate   *int64           `json:"next_transfer_date,omitempty"`
	Origin             string           `json:"origin"`
	OwnedGiftID        *string          `json:"owned_gift_id,omitempty"`
	Text               *string          `json:"text,omitempty"`
	TransferStarCount  *int64           `json:"transfer_star_count,omitempty"`
}

type UniqueGiftModel struct {
	Name           string  `json:"name"`
	Rarity         *string `json:"rarity,omitempty"`
	RarityPerMille int64   `json:"rarity_per_mille"`
	Sticker        Sticker `json:"sticker"`
}

type UniqueGiftSymbol struct {
	Name           string  `json:"name"`
	RarityPerMille int64   `json:"rarity_per_mille"`
	Sticker        Sticker `json:"sticker"`
}

type Update struct {
	BusinessConnection       *BusinessConnection          `json:"business_connection,omitempty"`
	BusinessMessage          *Message                     `json:"business_message,omitempty"`
	CallbackQuery            *CallbackQuery               `json:"callback_query,omitempty"`
	ChannelPost              *Message                     `json:"channel_post,omitempty"`
	ChatBoost                *ChatBoostUpdated            `json:"chat_boost,omitempty"`
	ChatJoinRequest          *ChatJoinRequest             `json:"chat_join_request,omitempty"`
	ChatMember               *ChatMemberUpdated           `json:"chat_member,omitempty"`
	ChosenInlineResult       *ChosenInlineResult          `json:"chosen_inline_result,omitempty"`
	DeletedBusinessMessages  *BusinessMessagesDeleted     `json:"deleted_business_messages,omitempty"`
	EditedBusinessMessage    *Message                     `json:"edited_business_message,omitempty"`
	EditedChannelPost        *Message                     `json:"edited_channel_post,omitempty"`
	EditedMessage            *Message                     `json:"edited_message,omitempty"`
	GuestMessage             *Message                     `json:"guest_message,omitempty"`
	InlineQuery              *InlineQuery                 `json:"inline_query,omitempty"`
	ManagedBot               *ManagedBotUpdated           `json:"managed_bot,omitempty"`
	Message                  *Message                     `json:"message,omitempty"`
	MessageReaction          *MessageReactionUpdated      `json:"message_reaction,omitempty"`
	MessageReactionCount     *MessageReactionCountUpdated `json:"message_reaction_count,omitempty"`
	MyChatMember             *ChatMemberUpdated           `json:"my_chat_member,omitempty"`
	Poll                     *Poll                        `json:"poll,omitempty"`
	PollAnswer               *PollAnswer                  `json:"poll_answer,omitempty"`
	PreCheckoutQuery         *PreCheckoutQuery            `json:"pre_checkout_query,omitempty"`
	PurchasedPaidMedia       *PaidMediaPurchased          `json:"purchased_paid_media,omitempty"`
	RemovedChatBoost         *ChatBoostRemoved            `json:"removed_chat_boost,omitempty"`
	SharedWidgetQuery        *SharedWidgetQuery           `json:"shared_widget_query,omitempty"`
	ShippingQuery            *ShippingQuery               `json:"shipping_query,omitempty"`
	StoppedMessageGeneration *MessageGenerationStopped    `json:"stopped_message_generation,omitempty"`
	Subscription             *BotSubscriptionUpdated      `json:"subscription,omitempty"`
	UpdateID                 int64                        `json:"update_id"`
	WidgetQuery              *WidgetQuery                 `json:"widget_query,omitempty"`
}

type User struct {
	AddedToAttachmentMenu *bool   `json:"added_to_attachment_menu,omitempty"`
	FirstName             string  `json:"first_name"`
	ID                    int64   `json:"id"`
	IsBot                 bool    `json:"is_bot"`
	IsPremium             *bool   `json:"is_premium,omitempty"`
	LanguageCode          *string `json:"language_code,omitempty"`
	LastName              *string `json:"last_name,omitempty"`
	Username              *string `json:"username,omitempty"`
}

type UserChatBoosts struct {
	Boosts []ChatBoost `json:"boosts"`
}

type UserProfileAudios struct {
	Audios     []Audio `json:"audios"`
	TotalCount int64   `json:"total_count"`
}

type UserProfilePhotos struct {
	Photos     [][]PhotoSize `json:"photos"`
	TotalCount int64         `json:"total_count"`
}

type UserRating struct {
	CurrentLevelRating int64  `json:"current_level_rating"`
	Level              int64  `json:"level"`
	NextLevelRating    *int64 `json:"next_level_rating,omitempty"`
	Rating             int64  `json:"rating"`
}

type UsersShared struct {
	RequestID int64        `json:"request_id"`
	Users     []SharedUser `json:"users"`
}

type Venue struct {
	Address         string   `json:"address"`
	FoursquareID    *string  `json:"foursquare_id,omitempty"`
	FoursquareType  *string  `json:"foursquare_type,omitempty"`
	GooglePlaceID   *string  `json:"google_place_id,omitempty"`
	GooglePlaceType *string  `json:"google_place_type,omitempty"`
	Location        Location `json:"location"`
	Title           string   `json:"title"`
}

type Video struct {
	Cover          *[]PhotoSize    `json:"cover,omitempty"`
	Duration       int64           `json:"duration"`
	FileID         string          `json:"file_id"`
	FileName       *string         `json:"file_name,omitempty"`
	FileSize       *int64          `json:"file_size,omitempty"`
	FileUniqueID   string          `json:"file_unique_id"`
	Height         int64           `json:"height"`
	MimeType       *string         `json:"mime_type,omitempty"`
	Qualities      *[]VideoQuality `json:"qualities,omitempty"`
	StartTimestamp *int64          `json:"start_timestamp,omitempty"`
	Thumbnail      *PhotoSize      `json:"thumbnail,omitempty"`
	Width          int64           `json:"width"`
}

type VideoChatEnded struct {
	Duration int64 `json:"duration"`
}

type VideoChatParticipantsInvited struct {
	Users []User `json:"users"`
}

type VideoChatScheduled struct {
	StartDate int64 `json:"start_date"`
}

type VideoChatStarted struct {
}

type VideoNote struct {
	Duration     int64      `json:"duration"`
	FileID       string     `json:"file_id"`
	FileSize     *int64     `json:"file_size,omitempty"`
	FileUniqueID string     `json:"file_unique_id"`
	Length       int64      `json:"length"`
	Thumbnail    *PhotoSize `json:"thumbnail,omitempty"`
}

type VideoQuality struct {
	Codec        string `json:"codec"`
	FileID       string `json:"file_id"`
	FileSize     *int64 `json:"file_size,omitempty"`
	FileUniqueID string `json:"file_unique_id"`
	Height       int64  `json:"height"`
	Width        int64  `json:"width"`
}

type Voice struct {
	Duration     int64   `json:"duration"`
	FileID       string  `json:"file_id"`
	FileSize     *int64  `json:"file_size,omitempty"`
	FileUniqueID string  `json:"file_unique_id"`
	MimeType     *string `json:"mime_type,omitempty"`
}

type WebAppData struct {
	ButtonText string `json:"button_text"`
	Data       string `json:"data"`
}

type WebAppInfo struct {
	URL string `json:"url"`
}

type WebhookInfo struct {
	AllowedUpdates               *[]string `json:"allowed_updates,omitempty"`
	HasCustomCertificate         bool      `json:"has_custom_certificate"`
	IpAddress                    *string   `json:"ip_address,omitempty"`
	LastErrorDate                *int64    `json:"last_error_date,omitempty"`
	LastErrorMessage             *string   `json:"last_error_message,omitempty"`
	LastSynchronizationErrorDate *int64    `json:"last_synchronization_error_date,omitempty"`
	MaxConnections               *int64    `json:"max_connections,omitempty"`
	PendingUpdateCount           int64     `json:"pending_update_count"`
	URL                          string    `json:"url"`
}

type Widget struct {
	ChatData   *string `json:"chat_data,omitempty"`
	Height     *int64  `json:"height,omitempty"`
	Html       string  `json:"html"`
	ID         *string `json:"id,omitempty"`
	PublicData *string `json:"public_data,omitempty"`
	Width      *int64  `json:"width,omitempty"`
}

type WidgetQuery struct {
	Chat            *Chat           `json:"chat,omitempty"`
	ChatInstance    string          `json:"chat_instance"`
	ChatType        *string         `json:"chat_type,omitempty"`
	Data            string          `json:"data"`
	From            User            `json:"from"`
	ID              string          `json:"id"`
	InlineMessageID *string         `json:"inline_message_id,omitempty"`
	MessageID       *int64          `json:"message_id,omitempty"`
	Type            WidgetQueryType `json:"type"`
	WidgetID        *string         `json:"widget_id,omitempty"`
}

func (v *WidgetQuery) UnmarshalJSON(data []byte) error {
	type plain WidgetQuery
	in := struct {
		*plain
		Type json.RawMessage `json:"type"`
	}{plain: (*plain)(v)}
	if err := json.Unmarshal(data, &in); err != nil {
		return err
	}
	if len(in.Type) > 0 {
		decoded, err := decodeObjectUnion(in.Type, DecodeWidgetQueryType)
		if err != nil {
			return err
		}
		v.Type = decoded
	}
	return nil
}

type WidgetQueryTypeData struct {
	Type       string         `json:"type"`
	WalletCard *TonWalletCard `json:"wallet_card,omitempty"`
}

type WidgetQueryTypeSentTransaction struct {
	MsgHash string            `json:"msg_hash"`
	Type    string            `json:"type"`
	Wallet  WidgetQueryWallet `json:"wallet"`
}

type WidgetQueryTypeSignData struct {
	SignData string            `json:"sign_data"`
	Type     string            `json:"type"`
	Wallet   WidgetQueryWallet `json:"wallet"`
}

type WidgetQueryWallet struct {
	Address   string  `json:"address"`
	Amount    string  `json:"amount"`
	PublicKey *string `json:"public_key,omitempty"`
	StateInit *string `json:"state_init,omitempty"`
}

type WriteAccessAllowed struct {
	FromAttachmentMenu *bool   `json:"from_attachment_menu,omitempty"`
	FromRequest        *bool   `json:"from_request,omitempty"`
	Inviter            *User   `json:"inviter,omitempty"`
	WebAppName         *string `json:"web_app_name,omitempty"`
}

type BackgroundFill interface{ backgroundFill() }
type UnknownBackgroundFill struct{ Object Object }

func (v UnknownBackgroundFill) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownBackgroundFill) backgroundFill()                {}
func (BackgroundFillFreeformGradient) backgroundFill()       {}
func (BackgroundFillGradient) backgroundFill()               {}
func (BackgroundFillSolid) backgroundFill()                  {}
func DecodeBackgroundFill(value Object) BackgroundFill {
	if token, ok := value.String("type"); ok && token == "freeform_gradient" {
		return decodeBackgroundFillBackgroundFillFreeformGradient(value)
	}
	if token, ok := value.String("type"); ok && token == "gradient" {
		return decodeBackgroundFillBackgroundFillGradient(value)
	}
	if token, ok := value.String("type"); ok && token == "solid" {
		return decodeBackgroundFillBackgroundFillSolid(value)
	}
	return UnknownBackgroundFill{Object: value.Clone()}
}
func decodeBackgroundFillBackgroundFillFreeformGradient(value Object) BackgroundFill {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBackgroundFill{Object: value.Clone()}
	}
	var result BackgroundFillFreeformGradient
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBackgroundFill{Object: value.Clone()}
	}
	return result
}
func decodeBackgroundFillBackgroundFillGradient(value Object) BackgroundFill {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBackgroundFill{Object: value.Clone()}
	}
	var result BackgroundFillGradient
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBackgroundFill{Object: value.Clone()}
	}
	return result
}
func decodeBackgroundFillBackgroundFillSolid(value Object) BackgroundFill {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBackgroundFill{Object: value.Clone()}
	}
	var result BackgroundFillSolid
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBackgroundFill{Object: value.Clone()}
	}
	return result
}

type BackgroundType interface{ backgroundType() }
type UnknownBackgroundType struct{ Object Object }

func (v UnknownBackgroundType) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownBackgroundType) backgroundType()                {}
func (BackgroundTypeChatTheme) backgroundType()              {}
func (BackgroundTypeFill) backgroundType()                   {}
func (BackgroundTypePattern) backgroundType()                {}
func (BackgroundTypeWallpaper) backgroundType()              {}
func DecodeBackgroundType(value Object) BackgroundType {
	if token, ok := value.String("type"); ok && token == "chat_theme" {
		return decodeBackgroundTypeBackgroundTypeChatTheme(value)
	}
	if token, ok := value.String("type"); ok && token == "fill" {
		return decodeBackgroundTypeBackgroundTypeFill(value)
	}
	if token, ok := value.String("type"); ok && token == "pattern" {
		return decodeBackgroundTypeBackgroundTypePattern(value)
	}
	if token, ok := value.String("type"); ok && token == "wallpaper" {
		return decodeBackgroundTypeBackgroundTypeWallpaper(value)
	}
	return UnknownBackgroundType{Object: value.Clone()}
}
func decodeBackgroundTypeBackgroundTypeChatTheme(value Object) BackgroundType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	var result BackgroundTypeChatTheme
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	return result
}
func decodeBackgroundTypeBackgroundTypeFill(value Object) BackgroundType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	var result BackgroundTypeFill
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	return result
}
func decodeBackgroundTypeBackgroundTypePattern(value Object) BackgroundType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	var result BackgroundTypePattern
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	return result
}
func decodeBackgroundTypeBackgroundTypeWallpaper(value Object) BackgroundType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	var result BackgroundTypeWallpaper
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBackgroundType{Object: value.Clone()}
	}
	return result
}

type BotCommandScope interface{ botCommandScope() }
type UnknownBotCommandScope struct{ Object Object }

func (v UnknownBotCommandScope) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownBotCommandScope) botCommandScope()               {}
func (BotCommandScopeAllChatAdministrators) botCommandScope() {}
func (BotCommandScopeAllGroupChats) botCommandScope()         {}
func (BotCommandScopeAllPrivateChats) botCommandScope()       {}
func (BotCommandScopeChat) botCommandScope()                  {}
func (BotCommandScopeChatAdministrators) botCommandScope()    {}
func (BotCommandScopeChatMember) botCommandScope()            {}
func (BotCommandScopeDefault) botCommandScope()               {}
func DecodeBotCommandScope(value Object) BotCommandScope {
	if token, ok := value.String("type"); ok && token == "all_chat_administrators" {
		return decodeBotCommandScopeBotCommandScopeAllChatAdministrators(value)
	}
	if token, ok := value.String("type"); ok && token == "all_group_chats" {
		return decodeBotCommandScopeBotCommandScopeAllGroupChats(value)
	}
	if token, ok := value.String("type"); ok && token == "all_private_chats" {
		return decodeBotCommandScopeBotCommandScopeAllPrivateChats(value)
	}
	if token, ok := value.String("type"); ok && token == "chat" {
		return decodeBotCommandScopeBotCommandScopeChat(value)
	}
	if token, ok := value.String("type"); ok && token == "chat_administrators" {
		return decodeBotCommandScopeBotCommandScopeChatAdministrators(value)
	}
	if token, ok := value.String("type"); ok && token == "chat_member" {
		return decodeBotCommandScopeBotCommandScopeChatMember(value)
	}
	if token, ok := value.String("type"); ok && token == "default" {
		return decodeBotCommandScopeBotCommandScopeDefault(value)
	}
	return UnknownBotCommandScope{Object: value.Clone()}
}
func decodeBotCommandScopeBotCommandScopeAllChatAdministrators(value Object) BotCommandScope {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	var result BotCommandScopeAllChatAdministrators
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	return result
}
func decodeBotCommandScopeBotCommandScopeAllGroupChats(value Object) BotCommandScope {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	var result BotCommandScopeAllGroupChats
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	return result
}
func decodeBotCommandScopeBotCommandScopeAllPrivateChats(value Object) BotCommandScope {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	var result BotCommandScopeAllPrivateChats
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	return result
}
func decodeBotCommandScopeBotCommandScopeChat(value Object) BotCommandScope {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	var result BotCommandScopeChat
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	return result
}
func decodeBotCommandScopeBotCommandScopeChatAdministrators(value Object) BotCommandScope {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	var result BotCommandScopeChatAdministrators
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	return result
}
func decodeBotCommandScopeBotCommandScopeChatMember(value Object) BotCommandScope {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	var result BotCommandScopeChatMember
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	return result
}
func decodeBotCommandScopeBotCommandScopeDefault(value Object) BotCommandScope {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	var result BotCommandScopeDefault
	if json.Unmarshal(raw, &result) != nil {
		return UnknownBotCommandScope{Object: value.Clone()}
	}
	return result
}

type ChatBoostSource interface{ chatBoostSource() }
type UnknownChatBoostSource struct{ Object Object }

func (v UnknownChatBoostSource) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownChatBoostSource) chatBoostSource()               {}
func (ChatBoostSourceGiftCode) chatBoostSource()              {}
func (ChatBoostSourceGiveaway) chatBoostSource()              {}
func (ChatBoostSourcePremium) chatBoostSource()               {}
func DecodeChatBoostSource(value Object) ChatBoostSource {
	if token, ok := value.String("source"); ok && token == "gift_code" {
		return decodeChatBoostSourceChatBoostSourceGiftCode(value)
	}
	if token, ok := value.String("source"); ok && token == "giveaway" {
		return decodeChatBoostSourceChatBoostSourceGiveaway(value)
	}
	if token, ok := value.String("source"); ok && token == "premium" {
		return decodeChatBoostSourceChatBoostSourcePremium(value)
	}
	return UnknownChatBoostSource{Object: value.Clone()}
}
func decodeChatBoostSourceChatBoostSourceGiftCode(value Object) ChatBoostSource {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatBoostSource{Object: value.Clone()}
	}
	var result ChatBoostSourceGiftCode
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatBoostSource{Object: value.Clone()}
	}
	return result
}
func decodeChatBoostSourceChatBoostSourceGiveaway(value Object) ChatBoostSource {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatBoostSource{Object: value.Clone()}
	}
	var result ChatBoostSourceGiveaway
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatBoostSource{Object: value.Clone()}
	}
	return result
}
func decodeChatBoostSourceChatBoostSourcePremium(value Object) ChatBoostSource {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatBoostSource{Object: value.Clone()}
	}
	var result ChatBoostSourcePremium
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatBoostSource{Object: value.Clone()}
	}
	return result
}

type ChatMember interface{ chatMember() }
type UnknownChatMember struct{ Object Object }

func (v UnknownChatMember) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownChatMember) chatMember()                    {}
func (ChatMemberAdministrator) chatMember()              {}
func (ChatMemberBanned) chatMember()                     {}
func (ChatMemberLeft) chatMember()                       {}
func (ChatMemberMember) chatMember()                     {}
func (ChatMemberOwner) chatMember()                      {}
func (ChatMemberRestricted) chatMember()                 {}
func DecodeChatMember(value Object) ChatMember {
	if token, ok := value.String("status"); ok && token == "administrator" {
		return decodeChatMemberChatMemberAdministrator(value)
	}
	if token, ok := value.String("status"); ok && token == "kicked" {
		return decodeChatMemberChatMemberBanned(value)
	}
	if token, ok := value.String("status"); ok && token == "left" {
		return decodeChatMemberChatMemberLeft(value)
	}
	if token, ok := value.String("status"); ok && token == "member" {
		return decodeChatMemberChatMemberMember(value)
	}
	if token, ok := value.String("status"); ok && token == "creator" {
		return decodeChatMemberChatMemberOwner(value)
	}
	if token, ok := value.String("status"); ok && token == "restricted" {
		return decodeChatMemberChatMemberRestricted(value)
	}
	return UnknownChatMember{Object: value.Clone()}
}
func decodeChatMemberChatMemberAdministrator(value Object) ChatMember {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	var result ChatMemberAdministrator
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	return result
}
func decodeChatMemberChatMemberBanned(value Object) ChatMember {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	var result ChatMemberBanned
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	return result
}
func decodeChatMemberChatMemberLeft(value Object) ChatMember {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	var result ChatMemberLeft
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	return result
}
func decodeChatMemberChatMemberMember(value Object) ChatMember {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	var result ChatMemberMember
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	return result
}
func decodeChatMemberChatMemberOwner(value Object) ChatMember {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	var result ChatMemberOwner
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	return result
}
func decodeChatMemberChatMemberRestricted(value Object) ChatMember {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	var result ChatMemberRestricted
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatMember{Object: value.Clone()}
	}
	return result
}

type ChatShareTheme interface{ chatShareTheme() }
type UnknownChatShareTheme struct{ Object Object }

func (v UnknownChatShareTheme) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownChatShareTheme) chatShareTheme()                {}
func (ChatShareThemeEmoji) chatShareTheme()                  {}
func (ChatShareThemeUniqueGift) chatShareTheme()             {}
func DecodeChatShareTheme(value Object) ChatShareTheme {
	if token, ok := value.String("type"); ok && token == "emoji" {
		return decodeChatShareThemeChatShareThemeEmoji(value)
	}
	if token, ok := value.String("type"); ok && token == "unique_gift" {
		return decodeChatShareThemeChatShareThemeUniqueGift(value)
	}
	return UnknownChatShareTheme{Object: value.Clone()}
}
func decodeChatShareThemeChatShareThemeEmoji(value Object) ChatShareTheme {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatShareTheme{Object: value.Clone()}
	}
	var result ChatShareThemeEmoji
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatShareTheme{Object: value.Clone()}
	}
	return result
}
func decodeChatShareThemeChatShareThemeUniqueGift(value Object) ChatShareTheme {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownChatShareTheme{Object: value.Clone()}
	}
	var result ChatShareThemeUniqueGift
	if json.Unmarshal(raw, &result) != nil {
		return UnknownChatShareTheme{Object: value.Clone()}
	}
	return result
}

type EmojiType interface{ emojiType() }
type UnknownEmojiType struct{ Object Object }

func (v UnknownEmojiType) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownEmojiType) emojiType()                     {}
func (EmojiTypeCustomEmoji) emojiType()                 {}
func (EmojiTypeEmoji) emojiType()                       {}
func DecodeEmojiType(value Object) EmojiType {
	if token, ok := value.String("type"); ok && token == "custom_emoji" {
		return decodeEmojiTypeEmojiTypeCustomEmoji(value)
	}
	if token, ok := value.String("type"); ok && token == "emoji" {
		return decodeEmojiTypeEmojiTypeEmoji(value)
	}
	return UnknownEmojiType{Object: value.Clone()}
}
func decodeEmojiTypeEmojiTypeCustomEmoji(value Object) EmojiType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownEmojiType{Object: value.Clone()}
	}
	var result EmojiTypeCustomEmoji
	if json.Unmarshal(raw, &result) != nil {
		return UnknownEmojiType{Object: value.Clone()}
	}
	return result
}
func decodeEmojiTypeEmojiTypeEmoji(value Object) EmojiType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownEmojiType{Object: value.Clone()}
	}
	var result EmojiTypeEmoji
	if json.Unmarshal(raw, &result) != nil {
		return UnknownEmojiType{Object: value.Clone()}
	}
	return result
}

type InlineQueryResult interface{ inlineQueryResult() }
type UnknownInlineQueryResult struct{ Object Object }

func (v UnknownInlineQueryResult) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInlineQueryResult) inlineQueryResult()             {}
func (InlineQueryResultArticle) inlineQueryResult()             {}
func (InlineQueryResultAudio) inlineQueryResult()               {}
func (InlineQueryResultCachedAudio) inlineQueryResult()         {}
func (InlineQueryResultCachedDocument) inlineQueryResult()      {}
func (InlineQueryResultCachedGif) inlineQueryResult()           {}
func (InlineQueryResultCachedMpeg4Gif) inlineQueryResult()      {}
func (InlineQueryResultCachedPhoto) inlineQueryResult()         {}
func (InlineQueryResultCachedSticker) inlineQueryResult()       {}
func (InlineQueryResultCachedVideo) inlineQueryResult()         {}
func (InlineQueryResultCachedVoice) inlineQueryResult()         {}
func (InlineQueryResultContact) inlineQueryResult()             {}
func (InlineQueryResultDocument) inlineQueryResult()            {}
func (InlineQueryResultGame) inlineQueryResult()                {}
func (InlineQueryResultGif) inlineQueryResult()                 {}
func (InlineQueryResultLocation) inlineQueryResult()            {}
func (InlineQueryResultMpeg4Gif) inlineQueryResult()            {}
func (InlineQueryResultPhoto) inlineQueryResult()               {}
func (InlineQueryResultVenue) inlineQueryResult()               {}
func (InlineQueryResultVideo) inlineQueryResult()               {}
func (InlineQueryResultVoice) inlineQueryResult()               {}
func DecodeInlineQueryResult(value Object) InlineQueryResult {
	if token, ok := value.String("type"); ok && token == "article" {
		return decodeInlineQueryResultInlineQueryResultArticle(value)
	}
	if token, ok := value.String("type"); ok && token == "audio" {
		switch selectUnionShape(value, unionShape{[]string{"audio_url", "id", "title"}, []string{"audio_file_id"}, []string{}}, unionShape{[]string{"audio_file_id", "id"}, []string{"audio_url", "title"}, []string{}}) {
		case 0:
			return decodeInlineQueryResultInlineQueryResultAudio(value)
		case 1:
			return decodeInlineQueryResultInlineQueryResultCachedAudio(value)
		}
	}
	if token, ok := value.String("type"); ok && token == "document" {
		switch selectUnionShape(value, unionShape{[]string{"document_file_id", "id", "title"}, []string{"document_url", "mime_type"}, []string{}}, unionShape{[]string{"document_url", "id", "mime_type", "title"}, []string{"document_file_id"}, []string{}}) {
		case 0:
			return decodeInlineQueryResultInlineQueryResultCachedDocument(value)
		case 1:
			return decodeInlineQueryResultInlineQueryResultDocument(value)
		}
	}
	if token, ok := value.String("type"); ok && token == "gif" {
		switch selectUnionShape(value, unionShape{[]string{"gif_file_id", "id"}, []string{"gif_url", "thumbnail_url"}, []string{}}, unionShape{[]string{"gif_url", "id", "thumbnail_url"}, []string{"gif_file_id"}, []string{}}) {
		case 0:
			return decodeInlineQueryResultInlineQueryResultCachedGif(value)
		case 1:
			return decodeInlineQueryResultInlineQueryResultGif(value)
		}
	}
	if token, ok := value.String("type"); ok && token == "mpeg4_gif" {
		switch selectUnionShape(value, unionShape{[]string{"id", "mpeg4_file_id"}, []string{"mpeg4_url", "thumbnail_url"}, []string{}}, unionShape{[]string{"id", "mpeg4_url", "thumbnail_url"}, []string{"mpeg4_file_id"}, []string{}}) {
		case 0:
			return decodeInlineQueryResultInlineQueryResultCachedMpeg4Gif(value)
		case 1:
			return decodeInlineQueryResultInlineQueryResultMpeg4Gif(value)
		}
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		switch selectUnionShape(value, unionShape{[]string{"id", "photo_file_id"}, []string{"photo_url", "thumbnail_url"}, []string{}}, unionShape{[]string{"id", "photo_url", "thumbnail_url"}, []string{"photo_file_id"}, []string{}}) {
		case 0:
			return decodeInlineQueryResultInlineQueryResultCachedPhoto(value)
		case 1:
			return decodeInlineQueryResultInlineQueryResultPhoto(value)
		}
	}
	if token, ok := value.String("type"); ok && token == "sticker" {
		return decodeInlineQueryResultInlineQueryResultCachedSticker(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		switch selectUnionShape(value, unionShape{[]string{"id", "title", "video_file_id"}, []string{"mime_type", "thumbnail_url", "video_url"}, []string{}}, unionShape{[]string{"id", "mime_type", "thumbnail_url", "title", "video_url"}, []string{"video_file_id"}, []string{}}) {
		case 0:
			return decodeInlineQueryResultInlineQueryResultCachedVideo(value)
		case 1:
			return decodeInlineQueryResultInlineQueryResultVideo(value)
		}
	}
	if token, ok := value.String("type"); ok && token == "voice" {
		switch selectUnionShape(value, unionShape{[]string{"id", "title", "voice_file_id"}, []string{"voice_url"}, []string{}}, unionShape{[]string{"id", "title", "voice_url"}, []string{"voice_file_id"}, []string{}}) {
		case 0:
			return decodeInlineQueryResultInlineQueryResultCachedVoice(value)
		case 1:
			return decodeInlineQueryResultInlineQueryResultVoice(value)
		}
	}
	if token, ok := value.String("type"); ok && token == "contact" {
		return decodeInlineQueryResultInlineQueryResultContact(value)
	}
	if token, ok := value.String("type"); ok && token == "game" {
		return decodeInlineQueryResultInlineQueryResultGame(value)
	}
	if token, ok := value.String("type"); ok && token == "location" {
		return decodeInlineQueryResultInlineQueryResultLocation(value)
	}
	if token, ok := value.String("type"); ok && token == "venue" {
		return decodeInlineQueryResultInlineQueryResultVenue(value)
	}
	return UnknownInlineQueryResult{Object: value.Clone()}
}
func decodeInlineQueryResultInlineQueryResultArticle(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultArticle
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultAudio(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultAudio
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedAudio(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedAudio
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedDocument(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedDocument
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedGif(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedGif
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedMpeg4Gif(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedMpeg4Gif
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedPhoto(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedSticker(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedSticker
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedVideo(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultCachedVoice(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultCachedVoice
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultContact(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultContact
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultDocument(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultDocument
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultGame(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultGame
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultGif(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultGif
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultLocation(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultLocation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultMpeg4Gif(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultMpeg4Gif
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultPhoto(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultVenue(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultVenue
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultVideo(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}
func decodeInlineQueryResultInlineQueryResultVoice(value Object) InlineQueryResult {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	var result InlineQueryResultVoice
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInlineQueryResult{Object: value.Clone()}
	}
	return result
}

type InputMedia interface{ inputMedia() }
type UnknownInputMedia struct{ Object Object }

func (v UnknownInputMedia) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInputMedia) inputMedia()                    {}
func (InputMediaAnimation) inputMedia()                  {}
func (InputMediaAudio) inputMedia()                      {}
func (InputMediaDocument) inputMedia()                   {}
func (InputMediaLivePhoto) inputMedia()                  {}
func (InputMediaPhoto) inputMedia()                      {}
func (InputMediaVideo) inputMedia()                      {}
func DecodeInputMedia(value Object) InputMedia {
	if token, ok := value.String("type"); ok && token == "animation" {
		return decodeInputMediaInputMediaAnimation(value)
	}
	if token, ok := value.String("type"); ok && token == "audio" {
		return decodeInputMediaInputMediaAudio(value)
	}
	if token, ok := value.String("type"); ok && token == "document" {
		return decodeInputMediaInputMediaDocument(value)
	}
	if token, ok := value.String("type"); ok && token == "live_photo" {
		return decodeInputMediaInputMediaLivePhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodeInputMediaInputMediaPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodeInputMediaInputMediaVideo(value)
	}
	return UnknownInputMedia{Object: value.Clone()}
}
func decodeInputMediaInputMediaAnimation(value Object) InputMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	var result InputMediaAnimation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputMediaInputMediaAudio(value Object) InputMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	var result InputMediaAudio
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputMediaInputMediaDocument(value Object) InputMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	var result InputMediaDocument
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputMediaInputMediaLivePhoto(value Object) InputMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	var result InputMediaLivePhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputMediaInputMediaPhoto(value Object) InputMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	var result InputMediaPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputMediaInputMediaVideo(value Object) InputMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	var result InputMediaVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMedia{Object: value.Clone()}
	}
	return result
}

type InputMessageContent interface{ inputMessageContent() }
type UnknownInputMessageContent struct{ Object Object }

func (v UnknownInputMessageContent) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInputMessageContent) inputMessageContent()           {}
func (InputContactMessageContent) inputMessageContent()           {}
func (InputInvoiceMessageContent) inputMessageContent()           {}
func (InputLocationMessageContent) inputMessageContent()          {}
func (InputRichMessageContent) inputMessageContent()              {}
func (InputSharedWidgetMessageContent) inputMessageContent()      {}
func (InputTextMessageContent) inputMessageContent()              {}
func (InputVenueMessageContent) inputMessageContent()             {}
func (InputWidgetMessageContent) inputMessageContent()            {}
func DecodeInputMessageContent(value Object) InputMessageContent {
	switch selectUnionShape(value, unionShape{[]string{"first_name", "phone_number"}, []string{"address", "currency", "description", "html", "latitude", "longitude", "message_text", "payload", "prices", "rich_message", "title", "widget_id"}, []string{}}, unionShape{[]string{"currency", "description", "payload", "prices", "title"}, []string{"address", "first_name", "html", "latitude", "longitude", "message_text", "phone_number", "rich_message", "widget_id"}, []string{}}, unionShape{[]string{"latitude", "longitude"}, []string{"address", "currency", "description", "first_name", "html", "message_text", "payload", "phone_number", "prices", "rich_message", "title", "widget_id"}, []string{}}, unionShape{[]string{"rich_message"}, []string{"address", "currency", "description", "first_name", "html", "latitude", "longitude", "message_text", "payload", "phone_number", "prices", "title", "widget_id"}, []string{}}, unionShape{[]string{"widget_id"}, []string{"address", "currency", "description", "first_name", "html", "latitude", "longitude", "message_text", "payload", "phone_number", "prices", "rich_message", "title"}, []string{}}, unionShape{[]string{"message_text"}, []string{"address", "currency", "description", "first_name", "html", "latitude", "longitude", "payload", "phone_number", "prices", "rich_message", "title", "widget_id"}, []string{}}, unionShape{[]string{"address", "latitude", "longitude", "title"}, []string{"currency", "description", "first_name", "html", "message_text", "payload", "phone_number", "prices", "rich_message", "widget_id"}, []string{}}, unionShape{[]string{"html"}, []string{"address", "currency", "description", "first_name", "latitude", "longitude", "message_text", "payload", "phone_number", "prices", "rich_message", "title", "widget_id"}, []string{}}) {
	case 0:
		return decodeInputMessageContentInputContactMessageContent(value)
	case 1:
		return decodeInputMessageContentInputInvoiceMessageContent(value)
	case 2:
		return decodeInputMessageContentInputLocationMessageContent(value)
	case 3:
		return decodeInputMessageContentInputRichMessageContent(value)
	case 4:
		return decodeInputMessageContentInputSharedWidgetMessageContent(value)
	case 5:
		return decodeInputMessageContentInputTextMessageContent(value)
	case 6:
		return decodeInputMessageContentInputVenueMessageContent(value)
	case 7:
		return decodeInputMessageContentInputWidgetMessageContent(value)
	}
	return UnknownInputMessageContent{Object: value.Clone()}
}
func decodeInputMessageContentInputContactMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputContactMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}
func decodeInputMessageContentInputInvoiceMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputInvoiceMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}
func decodeInputMessageContentInputLocationMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputLocationMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}
func decodeInputMessageContentInputRichMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputRichMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}
func decodeInputMessageContentInputSharedWidgetMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputSharedWidgetMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}
func decodeInputMessageContentInputTextMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputTextMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}
func decodeInputMessageContentInputVenueMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputVenueMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}
func decodeInputMessageContentInputWidgetMessageContent(value Object) InputMessageContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	var result InputWidgetMessageContent
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputMessageContent{Object: value.Clone()}
	}
	return result
}

type InputPaidMedia interface{ inputPaidMedia() }
type UnknownInputPaidMedia struct{ Object Object }

func (v UnknownInputPaidMedia) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInputPaidMedia) inputPaidMedia()                {}
func (InputPaidMediaLivePhoto) inputPaidMedia()              {}
func (InputPaidMediaPhoto) inputPaidMedia()                  {}
func (InputPaidMediaVideo) inputPaidMedia()                  {}
func DecodeInputPaidMedia(value Object) InputPaidMedia {
	if token, ok := value.String("type"); ok && token == "live_photo" {
		return decodeInputPaidMediaInputPaidMediaLivePhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodeInputPaidMediaInputPaidMediaPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodeInputPaidMediaInputPaidMediaVideo(value)
	}
	return UnknownInputPaidMedia{Object: value.Clone()}
}
func decodeInputPaidMediaInputPaidMediaLivePhoto(value Object) InputPaidMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPaidMedia{Object: value.Clone()}
	}
	var result InputPaidMediaLivePhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPaidMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPaidMediaInputPaidMediaPhoto(value Object) InputPaidMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPaidMedia{Object: value.Clone()}
	}
	var result InputPaidMediaPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPaidMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPaidMediaInputPaidMediaVideo(value Object) InputPaidMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPaidMedia{Object: value.Clone()}
	}
	var result InputPaidMediaVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPaidMedia{Object: value.Clone()}
	}
	return result
}

type InputPollMedia interface{ inputPollMedia() }
type UnknownInputPollMedia struct{ Object Object }

func (v UnknownInputPollMedia) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInputPollMedia) inputPollMedia()                {}
func (InputMediaAnimation) inputPollMedia()                  {}
func (InputMediaAudio) inputPollMedia()                      {}
func (InputMediaDocument) inputPollMedia()                   {}
func (InputMediaLivePhoto) inputPollMedia()                  {}
func (InputMediaLocation) inputPollMedia()                   {}
func (InputMediaPhoto) inputPollMedia()                      {}
func (InputMediaVenue) inputPollMedia()                      {}
func (InputMediaVideo) inputPollMedia()                      {}
func DecodeInputPollMedia(value Object) InputPollMedia {
	if token, ok := value.String("type"); ok && token == "animation" {
		return decodeInputPollMediaInputMediaAnimation(value)
	}
	if token, ok := value.String("type"); ok && token == "audio" {
		return decodeInputPollMediaInputMediaAudio(value)
	}
	if token, ok := value.String("type"); ok && token == "document" {
		return decodeInputPollMediaInputMediaDocument(value)
	}
	if token, ok := value.String("type"); ok && token == "live_photo" {
		return decodeInputPollMediaInputMediaLivePhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "location" {
		return decodeInputPollMediaInputMediaLocation(value)
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodeInputPollMediaInputMediaPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "venue" {
		return decodeInputPollMediaInputMediaVenue(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodeInputPollMediaInputMediaVideo(value)
	}
	return UnknownInputPollMedia{Object: value.Clone()}
}
func decodeInputPollMediaInputMediaAnimation(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaAnimation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollMediaInputMediaAudio(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaAudio
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollMediaInputMediaDocument(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaDocument
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollMediaInputMediaLivePhoto(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaLivePhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollMediaInputMediaLocation(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaLocation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollMediaInputMediaPhoto(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollMediaInputMediaVenue(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaVenue
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollMediaInputMediaVideo(value Object) InputPollMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	var result InputMediaVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollMedia{Object: value.Clone()}
	}
	return result
}

type InputPollOptionMedia interface{ inputPollOptionMedia() }
type UnknownInputPollOptionMedia struct{ Object Object }

func (v UnknownInputPollOptionMedia) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInputPollOptionMedia) inputPollOptionMedia()          {}
func (InputMediaAnimation) inputPollOptionMedia()                  {}
func (InputMediaLink) inputPollOptionMedia()                       {}
func (InputMediaLivePhoto) inputPollOptionMedia()                  {}
func (InputMediaLocation) inputPollOptionMedia()                   {}
func (InputMediaPhoto) inputPollOptionMedia()                      {}
func (InputMediaSticker) inputPollOptionMedia()                    {}
func (InputMediaVenue) inputPollOptionMedia()                      {}
func (InputMediaVideo) inputPollOptionMedia()                      {}
func DecodeInputPollOptionMedia(value Object) InputPollOptionMedia {
	if token, ok := value.String("type"); ok && token == "animation" {
		return decodeInputPollOptionMediaInputMediaAnimation(value)
	}
	if token, ok := value.String("type"); ok && token == "link" {
		return decodeInputPollOptionMediaInputMediaLink(value)
	}
	if token, ok := value.String("type"); ok && token == "live_photo" {
		return decodeInputPollOptionMediaInputMediaLivePhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "location" {
		return decodeInputPollOptionMediaInputMediaLocation(value)
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodeInputPollOptionMediaInputMediaPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "sticker" {
		return decodeInputPollOptionMediaInputMediaSticker(value)
	}
	if token, ok := value.String("type"); ok && token == "venue" {
		return decodeInputPollOptionMediaInputMediaVenue(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodeInputPollOptionMediaInputMediaVideo(value)
	}
	return UnknownInputPollOptionMedia{Object: value.Clone()}
}
func decodeInputPollOptionMediaInputMediaAnimation(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaAnimation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollOptionMediaInputMediaLink(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaLink
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollOptionMediaInputMediaLivePhoto(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaLivePhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollOptionMediaInputMediaLocation(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaLocation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollOptionMediaInputMediaPhoto(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollOptionMediaInputMediaSticker(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaSticker
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollOptionMediaInputMediaVenue(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaVenue
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}
func decodeInputPollOptionMediaInputMediaVideo(value Object) InputPollOptionMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	var result InputMediaVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputPollOptionMedia{Object: value.Clone()}
	}
	return result
}

type InputProfilePhoto interface{ inputProfilePhoto() }
type UnknownInputProfilePhoto struct{ Object Object }

func (v UnknownInputProfilePhoto) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInputProfilePhoto) inputProfilePhoto()             {}
func (InputProfilePhotoAnimated) inputProfilePhoto()            {}
func (InputProfilePhotoStatic) inputProfilePhoto()              {}
func DecodeInputProfilePhoto(value Object) InputProfilePhoto {
	if token, ok := value.String("type"); ok && token == "animated" {
		return decodeInputProfilePhotoInputProfilePhotoAnimated(value)
	}
	if token, ok := value.String("type"); ok && token == "static" {
		return decodeInputProfilePhotoInputProfilePhotoStatic(value)
	}
	return UnknownInputProfilePhoto{Object: value.Clone()}
}
func decodeInputProfilePhotoInputProfilePhotoAnimated(value Object) InputProfilePhoto {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputProfilePhoto{Object: value.Clone()}
	}
	var result InputProfilePhotoAnimated
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputProfilePhoto{Object: value.Clone()}
	}
	return result
}
func decodeInputProfilePhotoInputProfilePhotoStatic(value Object) InputProfilePhoto {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputProfilePhoto{Object: value.Clone()}
	}
	var result InputProfilePhotoStatic
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputProfilePhoto{Object: value.Clone()}
	}
	return result
}

type InputRichBlock interface{ inputRichBlock() }
type UnknownInputRichBlock struct{ Object Object }

func (v UnknownInputRichBlock) MarshalJSON() ([]byte, error)   { return json.Marshal(v.Object) }
func (UnknownInputRichBlock) inputRichBlock()                  {}
func (InputRichBlockAnchor) inputRichBlock()                   {}
func (InputRichBlockAnimation) inputRichBlock()                {}
func (InputRichBlockAudio) inputRichBlock()                    {}
func (InputRichBlockBlockQuotation) inputRichBlock()           {}
func (InputRichBlockButtons) inputRichBlock()                  {}
func (InputRichBlockCollage) inputRichBlock()                  {}
func (InputRichBlockDetails) inputRichBlock()                  {}
func (InputRichBlockDivider) inputRichBlock()                  {}
func (InputRichBlockDocument) inputRichBlock()                 {}
func (InputRichBlockExpandableBlockQuotation) inputRichBlock() {}
func (InputRichBlockFooter) inputRichBlock()                   {}
func (InputRichBlockList) inputRichBlock()                     {}
func (InputRichBlockMap) inputRichBlock()                      {}
func (InputRichBlockMathematicalExpression) inputRichBlock()   {}
func (InputRichBlockParagraph) inputRichBlock()                {}
func (InputRichBlockPhoto) inputRichBlock()                    {}
func (InputRichBlockPreformatted) inputRichBlock()             {}
func (InputRichBlockPullQuotation) inputRichBlock()            {}
func (InputRichBlockSectionHeading) inputRichBlock()           {}
func (InputRichBlockSlideshow) inputRichBlock()                {}
func (InputRichBlockTable) inputRichBlock()                    {}
func (InputRichBlockThinking) inputRichBlock()                 {}
func (InputRichBlockVideo) inputRichBlock()                    {}
func (InputRichBlockVoiceNote) inputRichBlock()                {}
func DecodeInputRichBlock(value Object) InputRichBlock {
	if token, ok := value.String("type"); ok && token == "anchor" {
		return decodeInputRichBlockInputRichBlockAnchor(value)
	}
	if token, ok := value.String("type"); ok && token == "animation" {
		return decodeInputRichBlockInputRichBlockAnimation(value)
	}
	if token, ok := value.String("type"); ok && token == "audio" {
		return decodeInputRichBlockInputRichBlockAudio(value)
	}
	if token, ok := value.String("type"); ok && token == "blockquote" {
		return decodeInputRichBlockInputRichBlockBlockQuotation(value)
	}
	if token, ok := value.String("type"); ok && token == "buttons" {
		return decodeInputRichBlockInputRichBlockButtons(value)
	}
	if token, ok := value.String("type"); ok && token == "collage" {
		return decodeInputRichBlockInputRichBlockCollage(value)
	}
	if token, ok := value.String("type"); ok && token == "details" {
		return decodeInputRichBlockInputRichBlockDetails(value)
	}
	if token, ok := value.String("type"); ok && token == "divider" {
		return decodeInputRichBlockInputRichBlockDivider(value)
	}
	if token, ok := value.String("type"); ok && token == "document" {
		return decodeInputRichBlockInputRichBlockDocument(value)
	}
	if token, ok := value.String("type"); ok && token == "expandable_blockquote" {
		return decodeInputRichBlockInputRichBlockExpandableBlockQuotation(value)
	}
	if token, ok := value.String("type"); ok && token == "footer" {
		return decodeInputRichBlockInputRichBlockFooter(value)
	}
	if token, ok := value.String("type"); ok && token == "list" {
		return decodeInputRichBlockInputRichBlockList(value)
	}
	if token, ok := value.String("type"); ok && token == "map" {
		return decodeInputRichBlockInputRichBlockMap(value)
	}
	if token, ok := value.String("type"); ok && token == "mathematical_expression" {
		return decodeInputRichBlockInputRichBlockMathematicalExpression(value)
	}
	if token, ok := value.String("type"); ok && token == "paragraph" {
		return decodeInputRichBlockInputRichBlockParagraph(value)
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodeInputRichBlockInputRichBlockPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "pre" {
		return decodeInputRichBlockInputRichBlockPreformatted(value)
	}
	if token, ok := value.String("type"); ok && token == "pullquote" {
		return decodeInputRichBlockInputRichBlockPullQuotation(value)
	}
	if token, ok := value.String("type"); ok && token == "heading" {
		return decodeInputRichBlockInputRichBlockSectionHeading(value)
	}
	if token, ok := value.String("type"); ok && token == "slideshow" {
		return decodeInputRichBlockInputRichBlockSlideshow(value)
	}
	if token, ok := value.String("type"); ok && token == "table" {
		return decodeInputRichBlockInputRichBlockTable(value)
	}
	if token, ok := value.String("type"); ok && token == "thinking" {
		return decodeInputRichBlockInputRichBlockThinking(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodeInputRichBlockInputRichBlockVideo(value)
	}
	if token, ok := value.String("type"); ok && token == "voice_note" {
		return decodeInputRichBlockInputRichBlockVoiceNote(value)
	}
	return UnknownInputRichBlock{Object: value.Clone()}
}
func decodeInputRichBlockInputRichBlockAnchor(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockAnchor
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockAnimation(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockAnimation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockAudio(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockAudio
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockBlockQuotation(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockBlockQuotation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockButtons(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockButtons
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockCollage(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockCollage
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockDetails(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockDetails
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockDivider(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockDivider
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockDocument(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockDocument
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockExpandableBlockQuotation(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockExpandableBlockQuotation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockFooter(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockFooter
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockList(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockList
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockMap(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockMap
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockMathematicalExpression(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockMathematicalExpression
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockParagraph(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockParagraph
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockPhoto(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockPreformatted(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockPreformatted
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockPullQuotation(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockPullQuotation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockSectionHeading(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockSectionHeading
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockSlideshow(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockSlideshow
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockTable(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockTable
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockThinking(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockThinking
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockVideo(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeInputRichBlockInputRichBlockVoiceNote(value Object) InputRichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	var result InputRichBlockVoiceNote
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputRichBlock{Object: value.Clone()}
	}
	return result
}

type InputStoryContent interface{ inputStoryContent() }
type UnknownInputStoryContent struct{ Object Object }

func (v UnknownInputStoryContent) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownInputStoryContent) inputStoryContent()             {}
func (InputStoryContentPhoto) inputStoryContent()               {}
func (InputStoryContentVideo) inputStoryContent()               {}
func DecodeInputStoryContent(value Object) InputStoryContent {
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodeInputStoryContentInputStoryContentPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodeInputStoryContentInputStoryContentVideo(value)
	}
	return UnknownInputStoryContent{Object: value.Clone()}
}
func decodeInputStoryContentInputStoryContentPhoto(value Object) InputStoryContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputStoryContent{Object: value.Clone()}
	}
	var result InputStoryContentPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputStoryContent{Object: value.Clone()}
	}
	return result
}
func decodeInputStoryContentInputStoryContentVideo(value Object) InputStoryContent {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownInputStoryContent{Object: value.Clone()}
	}
	var result InputStoryContentVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownInputStoryContent{Object: value.Clone()}
	}
	return result
}

type MaybeInaccessibleMessage interface{ maybeInaccessibleMessage() }
type UnknownMaybeInaccessibleMessage struct{ Object Object }

func (v UnknownMaybeInaccessibleMessage) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownMaybeInaccessibleMessage) maybeInaccessibleMessage()      {}
func (InaccessibleMessage) maybeInaccessibleMessage()                  {}
func (Message) maybeInaccessibleMessage()                              {}
func DecodeMaybeInaccessibleMessage(value Object) MaybeInaccessibleMessage {
	if token, ok := value.Int64("date"); ok && token == 0 {
		return decodeMaybeInaccessibleMessageInaccessibleMessage(value)
	}
	if token, ok := value.Int64("date"); ok && token > 0 {
		return decodeMaybeInaccessibleMessageMessage(value)
	}
	return UnknownMaybeInaccessibleMessage{Object: value.Clone()}
}
func decodeMaybeInaccessibleMessageInaccessibleMessage(value Object) MaybeInaccessibleMessage {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMaybeInaccessibleMessage{Object: value.Clone()}
	}
	var result InaccessibleMessage
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMaybeInaccessibleMessage{Object: value.Clone()}
	}
	return result
}
func decodeMaybeInaccessibleMessageMessage(value Object) MaybeInaccessibleMessage {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMaybeInaccessibleMessage{Object: value.Clone()}
	}
	var result Message
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMaybeInaccessibleMessage{Object: value.Clone()}
	}
	return result
}

type MenuButton interface{ menuButton() }
type UnknownMenuButton struct{ Object Object }

func (v UnknownMenuButton) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownMenuButton) menuButton()                    {}
func (MenuButtonCommands) menuButton()                   {}
func (MenuButtonDefault) menuButton()                    {}
func (MenuButtonWebApp) menuButton()                     {}
func DecodeMenuButton(value Object) MenuButton {
	if token, ok := value.String("type"); ok && token == "commands" {
		return decodeMenuButtonMenuButtonCommands(value)
	}
	if token, ok := value.String("type"); ok && token == "default" {
		return decodeMenuButtonMenuButtonDefault(value)
	}
	if token, ok := value.String("type"); ok && token == "web_app" {
		return decodeMenuButtonMenuButtonWebApp(value)
	}
	return UnknownMenuButton{Object: value.Clone()}
}
func decodeMenuButtonMenuButtonCommands(value Object) MenuButton {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMenuButton{Object: value.Clone()}
	}
	var result MenuButtonCommands
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMenuButton{Object: value.Clone()}
	}
	return result
}
func decodeMenuButtonMenuButtonDefault(value Object) MenuButton {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMenuButton{Object: value.Clone()}
	}
	var result MenuButtonDefault
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMenuButton{Object: value.Clone()}
	}
	return result
}
func decodeMenuButtonMenuButtonWebApp(value Object) MenuButton {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMenuButton{Object: value.Clone()}
	}
	var result MenuButtonWebApp
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMenuButton{Object: value.Clone()}
	}
	return result
}

type MessageOrigin interface{ messageOrigin() }
type UnknownMessageOrigin struct{ Object Object }

func (v UnknownMessageOrigin) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownMessageOrigin) messageOrigin()                 {}
func (MessageOriginChannel) messageOrigin()                 {}
func (MessageOriginChat) messageOrigin()                    {}
func (MessageOriginHiddenUser) messageOrigin()              {}
func (MessageOriginUser) messageOrigin()                    {}
func DecodeMessageOrigin(value Object) MessageOrigin {
	if token, ok := value.String("type"); ok && token == "channel" {
		return decodeMessageOriginMessageOriginChannel(value)
	}
	if token, ok := value.String("type"); ok && token == "chat" {
		return decodeMessageOriginMessageOriginChat(value)
	}
	if token, ok := value.String("type"); ok && token == "hidden_user" {
		return decodeMessageOriginMessageOriginHiddenUser(value)
	}
	if token, ok := value.String("type"); ok && token == "user" {
		return decodeMessageOriginMessageOriginUser(value)
	}
	return UnknownMessageOrigin{Object: value.Clone()}
}
func decodeMessageOriginMessageOriginChannel(value Object) MessageOrigin {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	var result MessageOriginChannel
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	return result
}
func decodeMessageOriginMessageOriginChat(value Object) MessageOrigin {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	var result MessageOriginChat
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	return result
}
func decodeMessageOriginMessageOriginHiddenUser(value Object) MessageOrigin {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	var result MessageOriginHiddenUser
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	return result
}
func decodeMessageOriginMessageOriginUser(value Object) MessageOrigin {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	var result MessageOriginUser
	if json.Unmarshal(raw, &result) != nil {
		return UnknownMessageOrigin{Object: value.Clone()}
	}
	return result
}

type OwnedGift interface{ ownedGift() }
type UnknownOwnedGift struct{ Object Object }

func (v UnknownOwnedGift) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownOwnedGift) ownedGift()                     {}
func (OwnedGiftRegular) ownedGift()                     {}
func (OwnedGiftUnique) ownedGift()                      {}
func DecodeOwnedGift(value Object) OwnedGift {
	if token, ok := value.String("type"); ok && token == "regular" {
		return decodeOwnedGiftOwnedGiftRegular(value)
	}
	if token, ok := value.String("type"); ok && token == "unique" {
		return decodeOwnedGiftOwnedGiftUnique(value)
	}
	return UnknownOwnedGift{Object: value.Clone()}
}
func decodeOwnedGiftOwnedGiftRegular(value Object) OwnedGift {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownOwnedGift{Object: value.Clone()}
	}
	var result OwnedGiftRegular
	if json.Unmarshal(raw, &result) != nil {
		return UnknownOwnedGift{Object: value.Clone()}
	}
	return result
}
func decodeOwnedGiftOwnedGiftUnique(value Object) OwnedGift {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownOwnedGift{Object: value.Clone()}
	}
	var result OwnedGiftUnique
	if json.Unmarshal(raw, &result) != nil {
		return UnknownOwnedGift{Object: value.Clone()}
	}
	return result
}

type PaidMedia interface{ paidMedia() }
type UnknownPaidMedia struct{ Object Object }

func (v UnknownPaidMedia) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownPaidMedia) paidMedia()                     {}
func (PaidMediaLivePhoto) paidMedia()                   {}
func (PaidMediaPhoto) paidMedia()                       {}
func (PaidMediaPreview) paidMedia()                     {}
func (PaidMediaVideo) paidMedia()                       {}
func DecodePaidMedia(value Object) PaidMedia {
	if token, ok := value.String("type"); ok && token == "live_photo" {
		return decodePaidMediaPaidMediaLivePhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodePaidMediaPaidMediaPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "preview" {
		return decodePaidMediaPaidMediaPreview(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodePaidMediaPaidMediaVideo(value)
	}
	return UnknownPaidMedia{Object: value.Clone()}
}
func decodePaidMediaPaidMediaLivePhoto(value Object) PaidMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	var result PaidMediaLivePhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	return result
}
func decodePaidMediaPaidMediaPhoto(value Object) PaidMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	var result PaidMediaPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	return result
}
func decodePaidMediaPaidMediaPreview(value Object) PaidMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	var result PaidMediaPreview
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	return result
}
func decodePaidMediaPaidMediaVideo(value Object) PaidMedia {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	var result PaidMediaVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPaidMedia{Object: value.Clone()}
	}
	return result
}

type PassportElementError interface{ passportElementError() }
type UnknownPassportElementError struct{ Object Object }

func (v UnknownPassportElementError) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownPassportElementError) passportElementError()          {}
func (PassportElementErrorDataField) passportElementError()        {}
func (PassportElementErrorFile) passportElementError()             {}
func (PassportElementErrorFiles) passportElementError()            {}
func (PassportElementErrorFrontSide) passportElementError()        {}
func (PassportElementErrorReverseSide) passportElementError()      {}
func (PassportElementErrorSelfie) passportElementError()           {}
func (PassportElementErrorTranslationFile) passportElementError()  {}
func (PassportElementErrorTranslationFiles) passportElementError() {}
func (PassportElementErrorUnspecified) passportElementError()      {}
func DecodePassportElementError(value Object) PassportElementError {
	if token, ok := value.String("source"); ok && token == "data" {
		return decodePassportElementErrorPassportElementErrorDataField(value)
	}
	if token, ok := value.String("source"); ok && token == "file" {
		return decodePassportElementErrorPassportElementErrorFile(value)
	}
	if token, ok := value.String("source"); ok && token == "files" {
		return decodePassportElementErrorPassportElementErrorFiles(value)
	}
	if token, ok := value.String("source"); ok && token == "front_side" {
		return decodePassportElementErrorPassportElementErrorFrontSide(value)
	}
	if token, ok := value.String("source"); ok && token == "reverse_side" {
		return decodePassportElementErrorPassportElementErrorReverseSide(value)
	}
	if token, ok := value.String("source"); ok && token == "selfie" {
		return decodePassportElementErrorPassportElementErrorSelfie(value)
	}
	if token, ok := value.String("source"); ok && token == "translation_file" {
		return decodePassportElementErrorPassportElementErrorTranslationFile(value)
	}
	if token, ok := value.String("source"); ok && token == "translation_files" {
		return decodePassportElementErrorPassportElementErrorTranslationFiles(value)
	}
	if token, ok := value.String("source"); ok && token == "unspecified" {
		return decodePassportElementErrorPassportElementErrorUnspecified(value)
	}
	return UnknownPassportElementError{Object: value.Clone()}
}
func decodePassportElementErrorPassportElementErrorDataField(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorDataField
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorFile(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorFile
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorFiles(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorFiles
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorFrontSide(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorFrontSide
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorReverseSide(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorReverseSide
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorSelfie(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorSelfie
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorTranslationFile(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorTranslationFile
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorTranslationFiles(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorTranslationFiles
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}
func decodePassportElementErrorPassportElementErrorUnspecified(value Object) PassportElementError {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	var result PassportElementErrorUnspecified
	if json.Unmarshal(raw, &result) != nil {
		return UnknownPassportElementError{Object: value.Clone()}
	}
	return result
}

type ReactionType interface{ reactionType() }
type UnknownReactionType struct{ Object Object }

func (v UnknownReactionType) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownReactionType) reactionType()                  {}
func (ReactionTypeCustomEmoji) reactionType()              {}
func (ReactionTypeEmoji) reactionType()                    {}
func (ReactionTypePaid) reactionType()                     {}
func DecodeReactionType(value Object) ReactionType {
	if token, ok := value.String("type"); ok && token == "custom_emoji" {
		return decodeReactionTypeReactionTypeCustomEmoji(value)
	}
	if token, ok := value.String("type"); ok && token == "emoji" {
		return decodeReactionTypeReactionTypeEmoji(value)
	}
	if token, ok := value.String("type"); ok && token == "paid" {
		return decodeReactionTypeReactionTypePaid(value)
	}
	return UnknownReactionType{Object: value.Clone()}
}
func decodeReactionTypeReactionTypeCustomEmoji(value Object) ReactionType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownReactionType{Object: value.Clone()}
	}
	var result ReactionTypeCustomEmoji
	if json.Unmarshal(raw, &result) != nil {
		return UnknownReactionType{Object: value.Clone()}
	}
	return result
}
func decodeReactionTypeReactionTypeEmoji(value Object) ReactionType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownReactionType{Object: value.Clone()}
	}
	var result ReactionTypeEmoji
	if json.Unmarshal(raw, &result) != nil {
		return UnknownReactionType{Object: value.Clone()}
	}
	return result
}
func decodeReactionTypeReactionTypePaid(value Object) ReactionType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownReactionType{Object: value.Clone()}
	}
	var result ReactionTypePaid
	if json.Unmarshal(raw, &result) != nil {
		return UnknownReactionType{Object: value.Clone()}
	}
	return result
}

type ReplyMarkup interface{ replyMarkup() }
type UnknownReplyMarkup struct{ Object Object }

func (v UnknownReplyMarkup) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownReplyMarkup) replyMarkup()                   {}
func (ForceReply) replyMarkup()                           {}
func (InlineKeyboardMarkup) replyMarkup()                 {}
func (ReplyKeyboardMarkup) replyMarkup()                  {}
func (ReplyKeyboardRemove) replyMarkup()                  {}
func DecodeReplyMarkup(value Object) ReplyMarkup {
	switch selectUnionShape(value, unionShape{[]string{"force_reply"}, []string{"inline_keyboard", "keyboard", "remove_keyboard"}, []string{"force_reply"}}, unionShape{[]string{"inline_keyboard"}, []string{"keyboard", "remove_keyboard"}, []string{}}, unionShape{[]string{"keyboard"}, []string{"inline_keyboard", "remove_keyboard"}, []string{}}, unionShape{[]string{"remove_keyboard"}, []string{"force_reply", "inline_keyboard", "keyboard"}, []string{"remove_keyboard"}}) {
	case 0:
		return decodeReplyMarkupForceReply(value)
	case 1:
		return decodeReplyMarkupInlineKeyboardMarkup(value)
	case 2:
		return decodeReplyMarkupReplyKeyboardMarkup(value)
	case 3:
		return decodeReplyMarkupReplyKeyboardRemove(value)
	}
	return UnknownReplyMarkup{Object: value.Clone()}
}
func decodeReplyMarkupForceReply(value Object) ReplyMarkup {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	var result ForceReply
	if json.Unmarshal(raw, &result) != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	return result
}
func decodeReplyMarkupInlineKeyboardMarkup(value Object) ReplyMarkup {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	var result InlineKeyboardMarkup
	if json.Unmarshal(raw, &result) != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	return result
}
func decodeReplyMarkupReplyKeyboardMarkup(value Object) ReplyMarkup {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	var result ReplyKeyboardMarkup
	if json.Unmarshal(raw, &result) != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	return result
}
func decodeReplyMarkupReplyKeyboardRemove(value Object) ReplyMarkup {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	var result ReplyKeyboardRemove
	if json.Unmarshal(raw, &result) != nil {
		return UnknownReplyMarkup{Object: value.Clone()}
	}
	return result
}

type RevenueWithdrawalState interface{ revenueWithdrawalState() }
type UnknownRevenueWithdrawalState struct{ Object Object }

func (v UnknownRevenueWithdrawalState) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownRevenueWithdrawalState) revenueWithdrawalState()        {}
func (RevenueWithdrawalStateFailed) revenueWithdrawalState()         {}
func (RevenueWithdrawalStatePending) revenueWithdrawalState()        {}
func (RevenueWithdrawalStateSucceeded) revenueWithdrawalState()      {}
func DecodeRevenueWithdrawalState(value Object) RevenueWithdrawalState {
	if token, ok := value.String("type"); ok && token == "failed" {
		return decodeRevenueWithdrawalStateRevenueWithdrawalStateFailed(value)
	}
	if token, ok := value.String("type"); ok && token == "pending" {
		return decodeRevenueWithdrawalStateRevenueWithdrawalStatePending(value)
	}
	if token, ok := value.String("type"); ok && token == "succeeded" {
		return decodeRevenueWithdrawalStateRevenueWithdrawalStateSucceeded(value)
	}
	return UnknownRevenueWithdrawalState{Object: value.Clone()}
}
func decodeRevenueWithdrawalStateRevenueWithdrawalStateFailed(value Object) RevenueWithdrawalState {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRevenueWithdrawalState{Object: value.Clone()}
	}
	var result RevenueWithdrawalStateFailed
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRevenueWithdrawalState{Object: value.Clone()}
	}
	return result
}
func decodeRevenueWithdrawalStateRevenueWithdrawalStatePending(value Object) RevenueWithdrawalState {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRevenueWithdrawalState{Object: value.Clone()}
	}
	var result RevenueWithdrawalStatePending
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRevenueWithdrawalState{Object: value.Clone()}
	}
	return result
}
func decodeRevenueWithdrawalStateRevenueWithdrawalStateSucceeded(value Object) RevenueWithdrawalState {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRevenueWithdrawalState{Object: value.Clone()}
	}
	var result RevenueWithdrawalStateSucceeded
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRevenueWithdrawalState{Object: value.Clone()}
	}
	return result
}

type RichBlock interface{ richBlock() }
type UnknownRichBlock struct{ Object Object }

func (v UnknownRichBlock) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownRichBlock) richBlock()                     {}
func (RichBlockAnchor) richBlock()                      {}
func (RichBlockAnimation) richBlock()                   {}
func (RichBlockAudio) richBlock()                       {}
func (RichBlockBlockQuotation) richBlock()              {}
func (RichBlockButtons) richBlock()                     {}
func (RichBlockCollage) richBlock()                     {}
func (RichBlockDetails) richBlock()                     {}
func (RichBlockDivider) richBlock()                     {}
func (RichBlockDocument) richBlock()                    {}
func (RichBlockExpandableBlockQuotation) richBlock()    {}
func (RichBlockFooter) richBlock()                      {}
func (RichBlockList) richBlock()                        {}
func (RichBlockMap) richBlock()                         {}
func (RichBlockMathematicalExpression) richBlock()      {}
func (RichBlockParagraph) richBlock()                   {}
func (RichBlockPhoto) richBlock()                       {}
func (RichBlockPreformatted) richBlock()                {}
func (RichBlockPullQuotation) richBlock()               {}
func (RichBlockSectionHeading) richBlock()              {}
func (RichBlockSlideshow) richBlock()                   {}
func (RichBlockTable) richBlock()                       {}
func (RichBlockThinking) richBlock()                    {}
func (RichBlockVideo) richBlock()                       {}
func (RichBlockVoiceNote) richBlock()                   {}
func DecodeRichBlock(value Object) RichBlock {
	if token, ok := value.String("type"); ok && token == "anchor" {
		return decodeRichBlockRichBlockAnchor(value)
	}
	if token, ok := value.String("type"); ok && token == "animation" {
		return decodeRichBlockRichBlockAnimation(value)
	}
	if token, ok := value.String("type"); ok && token == "audio" {
		return decodeRichBlockRichBlockAudio(value)
	}
	if token, ok := value.String("type"); ok && token == "blockquote" {
		return decodeRichBlockRichBlockBlockQuotation(value)
	}
	if token, ok := value.String("type"); ok && token == "buttons" {
		return decodeRichBlockRichBlockButtons(value)
	}
	if token, ok := value.String("type"); ok && token == "collage" {
		return decodeRichBlockRichBlockCollage(value)
	}
	if token, ok := value.String("type"); ok && token == "details" {
		return decodeRichBlockRichBlockDetails(value)
	}
	if token, ok := value.String("type"); ok && token == "divider" {
		return decodeRichBlockRichBlockDivider(value)
	}
	if token, ok := value.String("type"); ok && token == "document" {
		return decodeRichBlockRichBlockDocument(value)
	}
	if token, ok := value.String("type"); ok && token == "expandable_blockquote" {
		return decodeRichBlockRichBlockExpandableBlockQuotation(value)
	}
	if token, ok := value.String("type"); ok && token == "footer" {
		return decodeRichBlockRichBlockFooter(value)
	}
	if token, ok := value.String("type"); ok && token == "list" {
		return decodeRichBlockRichBlockList(value)
	}
	if token, ok := value.String("type"); ok && token == "map" {
		return decodeRichBlockRichBlockMap(value)
	}
	if token, ok := value.String("type"); ok && token == "mathematical_expression" {
		return decodeRichBlockRichBlockMathematicalExpression(value)
	}
	if token, ok := value.String("type"); ok && token == "paragraph" {
		return decodeRichBlockRichBlockParagraph(value)
	}
	if token, ok := value.String("type"); ok && token == "photo" {
		return decodeRichBlockRichBlockPhoto(value)
	}
	if token, ok := value.String("type"); ok && token == "pre" {
		return decodeRichBlockRichBlockPreformatted(value)
	}
	if token, ok := value.String("type"); ok && token == "pullquote" {
		return decodeRichBlockRichBlockPullQuotation(value)
	}
	if token, ok := value.String("type"); ok && token == "heading" {
		return decodeRichBlockRichBlockSectionHeading(value)
	}
	if token, ok := value.String("type"); ok && token == "slideshow" {
		return decodeRichBlockRichBlockSlideshow(value)
	}
	if token, ok := value.String("type"); ok && token == "table" {
		return decodeRichBlockRichBlockTable(value)
	}
	if token, ok := value.String("type"); ok && token == "thinking" {
		return decodeRichBlockRichBlockThinking(value)
	}
	if token, ok := value.String("type"); ok && token == "video" {
		return decodeRichBlockRichBlockVideo(value)
	}
	if token, ok := value.String("type"); ok && token == "voice_note" {
		return decodeRichBlockRichBlockVoiceNote(value)
	}
	return UnknownRichBlock{Object: value.Clone()}
}
func decodeRichBlockRichBlockAnchor(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockAnchor
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockAnimation(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockAnimation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockAudio(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockAudio
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockBlockQuotation(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockBlockQuotation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockButtons(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockButtons
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockCollage(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockCollage
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockDetails(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockDetails
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockDivider(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockDivider
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockDocument(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockDocument
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockExpandableBlockQuotation(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockExpandableBlockQuotation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockFooter(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockFooter
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockList(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockList
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockMap(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockMap
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockMathematicalExpression(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockMathematicalExpression
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockParagraph(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockParagraph
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockPhoto(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockPhoto
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockPreformatted(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockPreformatted
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockPullQuotation(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockPullQuotation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockSectionHeading(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockSectionHeading
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockSlideshow(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockSlideshow
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockTable(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockTable
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockThinking(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockThinking
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockVideo(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockVideo
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}
func decodeRichBlockRichBlockVoiceNote(value Object) RichBlock {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	var result RichBlockVoiceNote
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichBlock{Object: value.Clone()}
	}
	return result
}

type RichText interface{ richText() }
type UnknownRichText struct{ Object Object }

func (v UnknownRichText) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownRichText) richText()                      {}
func (RichTextAnchor) richText()                       {}
func (RichTextAnchorLink) richText()                   {}
func (RichTextBankCardNumber) richText()               {}
func (RichTextBold) richText()                         {}
func (RichTextBotCommand) richText()                   {}
func (RichTextButton) richText()                       {}
func (RichTextCashtag) richText()                      {}
func (RichTextCode) richText()                         {}
func (RichTextCustomEmoji) richText()                  {}
func (RichTextDateTime) richText()                     {}
func (RichTextEmailAddress) richText()                 {}
func (RichTextHashtag) richText()                      {}
func (RichTextItalic) richText()                       {}
func (RichTextMarked) richText()                       {}
func (RichTextMathematicalExpression) richText()       {}
func (RichTextMention) richText()                      {}
func (RichTextPhoneNumber) richText()                  {}
func (RichTextReference) richText()                    {}
func (RichTextReferenceLink) richText()                {}
func (RichTextSpoiler) richText()                      {}
func (RichTextStrikethrough) richText()                {}
func (RichTextSubscript) richText()                    {}
func (RichTextSuperscript) richText()                  {}
func (RichTextTextMention) richText()                  {}
func (RichTextTonAddress) richText()                   {}
func (RichTextUnderline) richText()                    {}
func (RichTextUrl) richText()                          {}
func DecodeRichText(value Object) RichText {
	if token, ok := value.String("type"); ok && token == "anchor" {
		return decodeRichTextRichTextAnchor(value)
	}
	if token, ok := value.String("type"); ok && token == "anchor_link" {
		return decodeRichTextRichTextAnchorLink(value)
	}
	if token, ok := value.String("type"); ok && token == "bank_card_number" {
		return decodeRichTextRichTextBankCardNumber(value)
	}
	if token, ok := value.String("type"); ok && token == "bold" {
		return decodeRichTextRichTextBold(value)
	}
	if token, ok := value.String("type"); ok && token == "bot_command" {
		return decodeRichTextRichTextBotCommand(value)
	}
	if token, ok := value.String("type"); ok && token == "button" {
		return decodeRichTextRichTextButton(value)
	}
	if token, ok := value.String("type"); ok && token == "cashtag" {
		return decodeRichTextRichTextCashtag(value)
	}
	if token, ok := value.String("type"); ok && token == "code" {
		return decodeRichTextRichTextCode(value)
	}
	if token, ok := value.String("type"); ok && token == "custom_emoji" {
		return decodeRichTextRichTextCustomEmoji(value)
	}
	if token, ok := value.String("type"); ok && token == "date_time" {
		return decodeRichTextRichTextDateTime(value)
	}
	if token, ok := value.String("type"); ok && token == "email_address" {
		return decodeRichTextRichTextEmailAddress(value)
	}
	if token, ok := value.String("type"); ok && token == "hashtag" {
		return decodeRichTextRichTextHashtag(value)
	}
	if token, ok := value.String("type"); ok && token == "italic" {
		return decodeRichTextRichTextItalic(value)
	}
	if token, ok := value.String("type"); ok && token == "marked" {
		return decodeRichTextRichTextMarked(value)
	}
	if token, ok := value.String("type"); ok && token == "mathematical_expression" {
		return decodeRichTextRichTextMathematicalExpression(value)
	}
	if token, ok := value.String("type"); ok && token == "mention" {
		return decodeRichTextRichTextMention(value)
	}
	if token, ok := value.String("type"); ok && token == "phone_number" {
		return decodeRichTextRichTextPhoneNumber(value)
	}
	if token, ok := value.String("type"); ok && token == "reference" {
		return decodeRichTextRichTextReference(value)
	}
	if token, ok := value.String("type"); ok && token == "reference_link" {
		return decodeRichTextRichTextReferenceLink(value)
	}
	if token, ok := value.String("type"); ok && token == "spoiler" {
		return decodeRichTextRichTextSpoiler(value)
	}
	if token, ok := value.String("type"); ok && token == "strikethrough" {
		return decodeRichTextRichTextStrikethrough(value)
	}
	if token, ok := value.String("type"); ok && token == "subscript" {
		return decodeRichTextRichTextSubscript(value)
	}
	if token, ok := value.String("type"); ok && token == "superscript" {
		return decodeRichTextRichTextSuperscript(value)
	}
	if token, ok := value.String("type"); ok && token == "text_mention" {
		return decodeRichTextRichTextTextMention(value)
	}
	if token, ok := value.String("type"); ok && token == "ton_address" {
		return decodeRichTextRichTextTonAddress(value)
	}
	if token, ok := value.String("type"); ok && token == "underline" {
		return decodeRichTextRichTextUnderline(value)
	}
	if token, ok := value.String("type"); ok && token == "url" {
		return decodeRichTextRichTextUrl(value)
	}
	return UnknownRichText{Object: value.Clone()}
}
func decodeRichTextRichTextAnchor(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextAnchor
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextAnchorLink(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextAnchorLink
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextBankCardNumber(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextBankCardNumber
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextBold(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextBold
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextBotCommand(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextBotCommand
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextButton(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextButton
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextCashtag(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextCashtag
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextCode(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextCode
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextCustomEmoji(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextCustomEmoji
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextDateTime(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextDateTime
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextEmailAddress(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextEmailAddress
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextHashtag(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextHashtag
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextItalic(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextItalic
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextMarked(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextMarked
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextMathematicalExpression(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextMathematicalExpression
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextMention(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextMention
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextPhoneNumber(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextPhoneNumber
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextReference(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextReference
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextReferenceLink(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextReferenceLink
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextSpoiler(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextSpoiler
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextStrikethrough(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextStrikethrough
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextSubscript(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextSubscript
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextSuperscript(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextSuperscript
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextTextMention(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextTextMention
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextTonAddress(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextTonAddress
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextUnderline(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextUnderline
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}
func decodeRichTextRichTextUrl(value Object) RichText {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	var result RichTextUrl
	if json.Unmarshal(raw, &result) != nil {
		return UnknownRichText{Object: value.Clone()}
	}
	return result
}

type StoryAreaType interface{ storyAreaType() }
type UnknownStoryAreaType struct{ Object Object }

func (v UnknownStoryAreaType) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownStoryAreaType) storyAreaType()                 {}
func (StoryAreaTypeLink) storyAreaType()                    {}
func (StoryAreaTypeLocation) storyAreaType()                {}
func (StoryAreaTypeSuggestedReaction) storyAreaType()       {}
func (StoryAreaTypeUniqueGift) storyAreaType()              {}
func (StoryAreaTypeWeather) storyAreaType()                 {}
func DecodeStoryAreaType(value Object) StoryAreaType {
	if token, ok := value.String("type"); ok && token == "link" {
		return decodeStoryAreaTypeStoryAreaTypeLink(value)
	}
	if token, ok := value.String("type"); ok && token == "location" {
		return decodeStoryAreaTypeStoryAreaTypeLocation(value)
	}
	if token, ok := value.String("type"); ok && token == "suggested_reaction" {
		return decodeStoryAreaTypeStoryAreaTypeSuggestedReaction(value)
	}
	if token, ok := value.String("type"); ok && token == "unique_gift" {
		return decodeStoryAreaTypeStoryAreaTypeUniqueGift(value)
	}
	if token, ok := value.String("type"); ok && token == "weather" {
		return decodeStoryAreaTypeStoryAreaTypeWeather(value)
	}
	return UnknownStoryAreaType{Object: value.Clone()}
}
func decodeStoryAreaTypeStoryAreaTypeLink(value Object) StoryAreaType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	var result StoryAreaTypeLink
	if json.Unmarshal(raw, &result) != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	return result
}
func decodeStoryAreaTypeStoryAreaTypeLocation(value Object) StoryAreaType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	var result StoryAreaTypeLocation
	if json.Unmarshal(raw, &result) != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	return result
}
func decodeStoryAreaTypeStoryAreaTypeSuggestedReaction(value Object) StoryAreaType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	var result StoryAreaTypeSuggestedReaction
	if json.Unmarshal(raw, &result) != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	return result
}
func decodeStoryAreaTypeStoryAreaTypeUniqueGift(value Object) StoryAreaType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	var result StoryAreaTypeUniqueGift
	if json.Unmarshal(raw, &result) != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	return result
}
func decodeStoryAreaTypeStoryAreaTypeWeather(value Object) StoryAreaType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	var result StoryAreaTypeWeather
	if json.Unmarshal(raw, &result) != nil {
		return UnknownStoryAreaType{Object: value.Clone()}
	}
	return result
}

type TransactionPartner interface{ transactionPartner() }
type UnknownTransactionPartner struct{ Object Object }

func (v UnknownTransactionPartner) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownTransactionPartner) transactionPartner()            {}
func (TransactionPartnerAffiliateProgram) transactionPartner()   {}
func (TransactionPartnerChat) transactionPartner()               {}
func (TransactionPartnerFragment) transactionPartner()           {}
func (TransactionPartnerOther) transactionPartner()              {}
func (TransactionPartnerTelegramAds) transactionPartner()        {}
func (TransactionPartnerTelegramApi) transactionPartner()        {}
func (TransactionPartnerUser) transactionPartner()               {}
func DecodeTransactionPartner(value Object) TransactionPartner {
	if token, ok := value.String("type"); ok && token == "affiliate_program" {
		return decodeTransactionPartnerTransactionPartnerAffiliateProgram(value)
	}
	if token, ok := value.String("type"); ok && token == "chat" {
		return decodeTransactionPartnerTransactionPartnerChat(value)
	}
	if token, ok := value.String("type"); ok && token == "fragment" {
		return decodeTransactionPartnerTransactionPartnerFragment(value)
	}
	if token, ok := value.String("type"); ok && token == "other" {
		return decodeTransactionPartnerTransactionPartnerOther(value)
	}
	if token, ok := value.String("type"); ok && token == "telegram_ads" {
		return decodeTransactionPartnerTransactionPartnerTelegramAds(value)
	}
	if token, ok := value.String("type"); ok && token == "telegram_api" {
		return decodeTransactionPartnerTransactionPartnerTelegramApi(value)
	}
	if token, ok := value.String("type"); ok && token == "user" {
		return decodeTransactionPartnerTransactionPartnerUser(value)
	}
	return UnknownTransactionPartner{Object: value.Clone()}
}
func decodeTransactionPartnerTransactionPartnerAffiliateProgram(value Object) TransactionPartner {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	var result TransactionPartnerAffiliateProgram
	if json.Unmarshal(raw, &result) != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	return result
}
func decodeTransactionPartnerTransactionPartnerChat(value Object) TransactionPartner {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	var result TransactionPartnerChat
	if json.Unmarshal(raw, &result) != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	return result
}
func decodeTransactionPartnerTransactionPartnerFragment(value Object) TransactionPartner {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	var result TransactionPartnerFragment
	if json.Unmarshal(raw, &result) != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	return result
}
func decodeTransactionPartnerTransactionPartnerOther(value Object) TransactionPartner {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	var result TransactionPartnerOther
	if json.Unmarshal(raw, &result) != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	return result
}
func decodeTransactionPartnerTransactionPartnerTelegramAds(value Object) TransactionPartner {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	var result TransactionPartnerTelegramAds
	if json.Unmarshal(raw, &result) != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	return result
}
func decodeTransactionPartnerTransactionPartnerTelegramApi(value Object) TransactionPartner {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	var result TransactionPartnerTelegramApi
	if json.Unmarshal(raw, &result) != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	return result
}
func decodeTransactionPartnerTransactionPartnerUser(value Object) TransactionPartner {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	var result TransactionPartnerUser
	if json.Unmarshal(raw, &result) != nil {
		return UnknownTransactionPartner{Object: value.Clone()}
	}
	return result
}

type WidgetQueryType interface{ widgetQueryType() }
type UnknownWidgetQueryType struct{ Object Object }

func (v UnknownWidgetQueryType) MarshalJSON() ([]byte, error) { return json.Marshal(v.Object) }
func (UnknownWidgetQueryType) widgetQueryType()               {}
func (WidgetQueryTypeData) widgetQueryType()                  {}
func (WidgetQueryTypeSentTransaction) widgetQueryType()       {}
func (WidgetQueryTypeSignData) widgetQueryType()              {}
func DecodeWidgetQueryType(value Object) WidgetQueryType {
	if token, ok := value.String("type"); ok && token == "data" {
		return decodeWidgetQueryTypeWidgetQueryTypeData(value)
	}
	if token, ok := value.String("type"); ok && token == "sent_transaction" {
		return decodeWidgetQueryTypeWidgetQueryTypeSentTransaction(value)
	}
	if token, ok := value.String("type"); ok && token == "sign_data" {
		return decodeWidgetQueryTypeWidgetQueryTypeSignData(value)
	}
	return UnknownWidgetQueryType{Object: value.Clone()}
}
func decodeWidgetQueryTypeWidgetQueryTypeData(value Object) WidgetQueryType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownWidgetQueryType{Object: value.Clone()}
	}
	var result WidgetQueryTypeData
	if json.Unmarshal(raw, &result) != nil {
		return UnknownWidgetQueryType{Object: value.Clone()}
	}
	return result
}
func decodeWidgetQueryTypeWidgetQueryTypeSentTransaction(value Object) WidgetQueryType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownWidgetQueryType{Object: value.Clone()}
	}
	var result WidgetQueryTypeSentTransaction
	if json.Unmarshal(raw, &result) != nil {
		return UnknownWidgetQueryType{Object: value.Clone()}
	}
	return result
}
func decodeWidgetQueryTypeWidgetQueryTypeSignData(value Object) WidgetQueryType {
	raw, err := json.Marshal(value)
	if err != nil {
		return UnknownWidgetQueryType{Object: value.Clone()}
	}
	var result WidgetQueryTypeSignData
	if json.Unmarshal(raw, &result) != nil {
		return UnknownWidgetQueryType{Object: value.Clone()}
	}
	return result
}

var generatedTypes = []TypeInfo{
	{Name: "AcceptedGiftTypes", Fields: []FieldInfo{{Name: "gifts_from_channels", Type: "Boolean", Optional: false}, {Name: "limited_gifts", Type: "Boolean", Optional: false}, {Name: "premium_subscription", Type: "Boolean", Optional: false}, {Name: "unique_gifts", Type: "Boolean", Optional: false}, {Name: "unlimited_gifts", Type: "Boolean", Optional: false}}, Variants: []string{}},
	{Name: "AffiliateInfo", Fields: []FieldInfo{{Name: "affiliate_chat", Type: "Chat", Optional: true}, {Name: "affiliate_user", Type: "User", Optional: true}, {Name: "amount", Type: "Integer", Optional: false}, {Name: "commission_per_mille", Type: "Integer", Optional: false}, {Name: "nanostar_amount", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "Animation", Fields: []FieldInfo{{Name: "duration", Type: "Integer", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_name", Type: "String", Optional: true}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "height", Type: "Integer", Optional: false}, {Name: "mime_type", Type: "String", Optional: true}, {Name: "thumbnail", Type: "PhotoSize", Optional: true}, {Name: "width", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "AreaPosition", Fields: []FieldInfo{{Name: "corner_radius_percentage", Type: "Float", Optional: false}, {Name: "height_percentage", Type: "Float", Optional: false}, {Name: "rotation_angle", Type: "Float", Optional: false}, {Name: "width_percentage", Type: "Float", Optional: false}, {Name: "x_percentage", Type: "Float", Optional: false}, {Name: "y_percentage", Type: "Float", Optional: false}}, Variants: []string{}},
	{Name: "Audio", Fields: []FieldInfo{{Name: "duration", Type: "Integer", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_name", Type: "String", Optional: true}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "mime_type", Type: "String", Optional: true}, {Name: "performer", Type: "String", Optional: true}, {Name: "thumbnail", Type: "PhotoSize", Optional: true}, {Name: "title", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "BackgroundFill", Fields: []FieldInfo{}, Variants: []string{"BackgroundFillFreeformGradient", "BackgroundFillGradient", "BackgroundFillSolid"}},
	{Name: "BackgroundFillFreeformGradient", Fields: []FieldInfo{{Name: "colors", Type: "Array of Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BackgroundFillGradient", Fields: []FieldInfo{{Name: "bottom_color", Type: "Integer", Optional: false}, {Name: "rotation_angle", Type: "Integer", Optional: false}, {Name: "top_color", Type: "Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BackgroundFillSolid", Fields: []FieldInfo{{Name: "color", Type: "Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BackgroundType", Fields: []FieldInfo{}, Variants: []string{"BackgroundTypeChatTheme", "BackgroundTypeFill", "BackgroundTypePattern", "BackgroundTypeWallpaper"}},
	{Name: "BackgroundTypeChatTheme", Fields: []FieldInfo{{Name: "theme_name", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BackgroundTypeFill", Fields: []FieldInfo{{Name: "dark_theme_dimming", Type: "Integer", Optional: false}, {Name: "fill", Type: "BackgroundFill", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BackgroundTypePattern", Fields: []FieldInfo{{Name: "document", Type: "Document", Optional: false}, {Name: "fill", Type: "BackgroundFill", Optional: false}, {Name: "intensity", Type: "Integer", Optional: false}, {Name: "is_inverted", Type: "True", Optional: true}, {Name: "is_moving", Type: "True", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BackgroundTypeWallpaper", Fields: []FieldInfo{{Name: "dark_theme_dimming", Type: "Integer", Optional: false}, {Name: "document", Type: "Document", Optional: false}, {Name: "is_blurred", Type: "True", Optional: true}, {Name: "is_moving", Type: "True", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "Birthdate", Fields: []FieldInfo{{Name: "day", Type: "Integer", Optional: false}, {Name: "month", Type: "Integer", Optional: false}, {Name: "year", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "BotAccessSettings", Fields: []FieldInfo{{Name: "added_users", Type: "Array of User", Optional: true}, {Name: "is_access_restricted", Type: "Boolean", Optional: false}}, Variants: []string{}},
	{Name: "BotCommand", Fields: []FieldInfo{{Name: "command", Type: "String", Optional: false}, {Name: "description", Type: "String", Optional: false}, {Name: "is_ephemeral", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "BotCommandScope", Fields: []FieldInfo{}, Variants: []string{"BotCommandScopeAllChatAdministrators", "BotCommandScopeAllGroupChats", "BotCommandScopeAllPrivateChats", "BotCommandScopeChat", "BotCommandScopeChatAdministrators", "BotCommandScopeChatMember", "BotCommandScopeDefault"}},
	{Name: "BotCommandScopeAllChatAdministrators", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotCommandScopeAllGroupChats", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotCommandScopeAllPrivateChats", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotCommandScopeChat", Fields: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotCommandScopeChatAdministrators", Fields: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotCommandScopeChatMember", Fields: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "BotCommandScopeDefault", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotDescription", Fields: []FieldInfo{{Name: "description", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotFullInfo", Fields: []FieldInfo{{Name: "active_usernames", Type: "Array of String", Optional: true}, {Name: "allows_users_to_create_topics", Type: "Boolean", Optional: false}, {Name: "can_connect_to_business", Type: "Boolean", Optional: false}, {Name: "can_join_groups", Type: "Boolean", Optional: false}, {Name: "can_manage_bots", Type: "Boolean", Optional: false}, {Name: "can_read_all_group_messages", Type: "Boolean", Optional: false}, {Name: "first_name", Type: "String", Optional: false}, {Name: "has_main_web_app", Type: "Boolean", Optional: false}, {Name: "has_topic_sidebar", Type: "Boolean", Optional: false}, {Name: "has_topics_enabled", Type: "Boolean", Optional: false}, {Name: "id", Type: "Integer", Optional: false}, {Name: "inline_query_placeholder", Type: "String", Optional: true}, {Name: "is_bot", Type: "True", Optional: false}, {Name: "needs_inline_query_location", Type: "Boolean", Optional: false}, {Name: "supports_guest_queries", Type: "Boolean", Optional: false}, {Name: "supports_inline_queries", Type: "Boolean", Optional: false}, {Name: "supports_join_request_queries", Type: "Boolean", Optional: false}, {Name: "username", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "BotName", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotShortDescription", Fields: []FieldInfo{{Name: "short_description", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BotSubscriptionUpdated", Fields: []FieldInfo{{Name: "invoice_payload", Type: "String", Optional: false}, {Name: "state", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "BusinessBotRights", Fields: []FieldInfo{{Name: "can_change_gift_settings", Type: "True", Optional: true}, {Name: "can_convert_gifts_to_stars", Type: "True", Optional: true}, {Name: "can_delete_all_messages", Type: "True", Optional: true}, {Name: "can_delete_sent_messages", Type: "True", Optional: true}, {Name: "can_edit_bio", Type: "True", Optional: true}, {Name: "can_edit_name", Type: "True", Optional: true}, {Name: "can_edit_profile_photo", Type: "True", Optional: true}, {Name: "can_edit_username", Type: "True", Optional: true}, {Name: "can_manage_stories", Type: "True", Optional: true}, {Name: "can_read_messages", Type: "True", Optional: true}, {Name: "can_reply", Type: "True", Optional: true}, {Name: "can_transfer_and_upgrade_gifts", Type: "True", Optional: true}, {Name: "can_transfer_stars", Type: "True", Optional: true}, {Name: "can_view_gifts_and_stars", Type: "True", Optional: true}}, Variants: []string{}},
	{Name: "BusinessConnection", Fields: []FieldInfo{{Name: "date", Type: "Integer", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "is_enabled", Type: "Boolean", Optional: false}, {Name: "rights", Type: "BusinessBotRights", Optional: true}, {Name: "user", Type: "User", Optional: false}, {Name: "user_chat_id", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "BusinessIntro", Fields: []FieldInfo{{Name: "message", Type: "String", Optional: true}, {Name: "sticker", Type: "Sticker", Optional: true}, {Name: "title", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "BusinessLocation", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "location", Type: "Location", Optional: true}}, Variants: []string{}},
	{Name: "BusinessMessagesDeleted", Fields: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "chat", Type: "Chat", Optional: false}, {Name: "message_ids", Type: "Array of Integer", Optional: false}}, Variants: []string{}},
	{Name: "BusinessOpeningHours", Fields: []FieldInfo{{Name: "opening_hours", Type: "Array of BusinessOpeningHoursInterval", Optional: false}, {Name: "time_zone_name", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "BusinessOpeningHoursInterval", Fields: []FieldInfo{{Name: "closing_minute", Type: "Integer", Optional: false}, {Name: "opening_minute", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "CallbackGame", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "CallbackQuery", Fields: []FieldInfo{{Name: "chat_instance", Type: "String", Optional: false}, {Name: "data", Type: "String", Optional: true}, {Name: "from", Type: "User", Optional: false}, {Name: "game_short_name", Type: "String", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message", Type: "MaybeInaccessibleMessage", Optional: true}}, Variants: []string{}},
	{Name: "Chat", Fields: []FieldInfo{{Name: "first_name", Type: "String", Optional: true}, {Name: "id", Type: "Integer", Optional: false}, {Name: "is_direct_messages", Type: "True", Optional: true}, {Name: "is_forum", Type: "True", Optional: true}, {Name: "last_name", Type: "String", Optional: true}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "username", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "ChatAdministratorRights", Fields: []FieldInfo{{Name: "can_change_info", Type: "Boolean", Optional: false}, {Name: "can_delete_messages", Type: "Boolean", Optional: false}, {Name: "can_delete_stories", Type: "Boolean", Optional: false}, {Name: "can_edit_messages", Type: "Boolean", Optional: true}, {Name: "can_edit_stories", Type: "Boolean", Optional: false}, {Name: "can_invite_users", Type: "Boolean", Optional: false}, {Name: "can_manage_chat", Type: "Boolean", Optional: false}, {Name: "can_manage_direct_messages", Type: "Boolean", Optional: true}, {Name: "can_manage_tags", Type: "Boolean", Optional: true}, {Name: "can_manage_topics", Type: "Boolean", Optional: true}, {Name: "can_manage_video_chats", Type: "Boolean", Optional: false}, {Name: "can_pin_messages", Type: "Boolean", Optional: true}, {Name: "can_post_messages", Type: "Boolean", Optional: true}, {Name: "can_post_stories", Type: "Boolean", Optional: false}, {Name: "can_promote_members", Type: "Boolean", Optional: false}, {Name: "can_restrict_members", Type: "Boolean", Optional: false}, {Name: "can_send_welcome_messages", Type: "Boolean", Optional: false}, {Name: "is_anonymous", Type: "Boolean", Optional: false}}, Variants: []string{}},
	{Name: "ChatBackground", Fields: []FieldInfo{{Name: "type", Type: "BackgroundType", Optional: false}}, Variants: []string{}},
	{Name: "ChatBoost", Fields: []FieldInfo{{Name: "add_date", Type: "Integer", Optional: false}, {Name: "boost_id", Type: "String", Optional: false}, {Name: "expiration_date", Type: "Integer", Optional: false}, {Name: "source", Type: "ChatBoostSource", Optional: false}}, Variants: []string{}},
	{Name: "ChatBoostAdded", Fields: []FieldInfo{{Name: "boost_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "ChatBoostRemoved", Fields: []FieldInfo{{Name: "boost_id", Type: "String", Optional: false}, {Name: "chat", Type: "Chat", Optional: false}, {Name: "remove_date", Type: "Integer", Optional: false}, {Name: "source", Type: "ChatBoostSource", Optional: false}}, Variants: []string{}},
	{Name: "ChatBoostSource", Fields: []FieldInfo{}, Variants: []string{"ChatBoostSourceGiftCode", "ChatBoostSourceGiveaway", "ChatBoostSourcePremium"}},
	{Name: "ChatBoostSourceGiftCode", Fields: []FieldInfo{{Name: "source", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatBoostSourceGiveaway", Fields: []FieldInfo{{Name: "giveaway_message_id", Type: "Integer", Optional: false}, {Name: "is_unclaimed", Type: "True", Optional: true}, {Name: "prize_star_count", Type: "Integer", Optional: true}, {Name: "source", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: true}}, Variants: []string{}},
	{Name: "ChatBoostSourcePremium", Fields: []FieldInfo{{Name: "source", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatBoostUpdated", Fields: []FieldInfo{{Name: "boost", Type: "ChatBoost", Optional: false}, {Name: "chat", Type: "Chat", Optional: false}}, Variants: []string{}},
	{Name: "ChatFullInfo", Fields: []FieldInfo{{Name: "accent_color_id", Type: "Integer", Optional: false}, {Name: "accepted_gift_types", Type: "AcceptedGiftTypes", Optional: false}, {Name: "active_usernames", Type: "Array of String", Optional: true}, {Name: "available_reactions", Type: "Array of ReactionType", Optional: true}, {Name: "background_custom_emoji_id", Type: "String", Optional: true}, {Name: "bio", Type: "String", Optional: true}, {Name: "birthdate", Type: "Birthdate", Optional: true}, {Name: "business_intro", Type: "BusinessIntro", Optional: true}, {Name: "business_location", Type: "BusinessLocation", Optional: true}, {Name: "business_opening_hours", Type: "BusinessOpeningHours", Optional: true}, {Name: "can_send_paid_media", Type: "True", Optional: true}, {Name: "can_set_sticker_set", Type: "True", Optional: true}, {Name: "community", Type: "Community", Optional: true}, {Name: "custom_emoji_sticker_set_name", Type: "String", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "emoji_status_custom_emoji_id", Type: "String", Optional: true}, {Name: "emoji_status_expiration_date", Type: "Integer", Optional: true}, {Name: "first_name", Type: "String", Optional: true}, {Name: "first_profile_audio", Type: "Audio", Optional: true}, {Name: "guard_bot", Type: "User", Optional: true}, {Name: "has_aggressive_anti_spam_enabled", Type: "True", Optional: true}, {Name: "has_hidden_members", Type: "True", Optional: true}, {Name: "has_private_forwards", Type: "True", Optional: true}, {Name: "has_protected_content", Type: "True", Optional: true}, {Name: "has_restricted_voice_and_video_messages", Type: "True", Optional: true}, {Name: "has_visible_history", Type: "True", Optional: true}, {Name: "id", Type: "Integer", Optional: false}, {Name: "invite_link", Type: "String", Optional: true}, {Name: "is_direct_messages", Type: "True", Optional: true}, {Name: "is_forum", Type: "True", Optional: true}, {Name: "join_by_request", Type: "True", Optional: true}, {Name: "join_to_send_messages", Type: "True", Optional: true}, {Name: "last_name", Type: "String", Optional: true}, {Name: "linked_chat_id", Type: "Integer", Optional: true}, {Name: "location", Type: "ChatLocation", Optional: true}, {Name: "max_reaction_count", Type: "Integer", Optional: false}, {Name: "message_auto_delete_time", Type: "Integer", Optional: true}, {Name: "paid_message_star_count", Type: "Integer", Optional: true}, {Name: "parent_chat", Type: "Chat", Optional: true}, {Name: "permissions", Type: "ChatPermissions", Optional: true}, {Name: "personal_chat", Type: "Chat", Optional: true}, {Name: "photo", Type: "ChatPhoto", Optional: true}, {Name: "pinned_message", Type: "Message", Optional: true}, {Name: "profile_accent_color_id", Type: "Integer", Optional: true}, {Name: "profile_background_custom_emoji_id", Type: "String", Optional: true}, {Name: "rating", Type: "UserRating", Optional: true}, {Name: "share_theme", Type: "ChatShareTheme", Optional: true}, {Name: "slow_mode_delay", Type: "Integer", Optional: true}, {Name: "sticker_set_name", Type: "String", Optional: true}, {Name: "title", Type: "String", Optional: true}, {Name: "ton_wallet_card", Type: "TonWalletCard", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "unique_gift_colors", Type: "UniqueGiftColors", Optional: true}, {Name: "unrestrict_boost_count", Type: "Integer", Optional: true}, {Name: "username", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "ChatInviteLink", Fields: []FieldInfo{{Name: "creates_join_request", Type: "Boolean", Optional: false}, {Name: "creator", Type: "User", Optional: false}, {Name: "expire_date", Type: "Integer", Optional: true}, {Name: "invite_link", Type: "String", Optional: false}, {Name: "is_primary", Type: "Boolean", Optional: false}, {Name: "is_revoked", Type: "Boolean", Optional: false}, {Name: "member_limit", Type: "Integer", Optional: true}, {Name: "name", Type: "String", Optional: true}, {Name: "pending_join_request_count", Type: "Integer", Optional: true}, {Name: "subscription_period", Type: "Integer", Optional: true}, {Name: "subscription_price", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "ChatJoinRequest", Fields: []FieldInfo{{Name: "bio", Type: "String", Optional: true}, {Name: "chat", Type: "Chat", Optional: false}, {Name: "date", Type: "Integer", Optional: false}, {Name: "from", Type: "User", Optional: false}, {Name: "invite_link", Type: "ChatInviteLink", Optional: true}, {Name: "query_id", Type: "String", Optional: true}, {Name: "user_chat_id", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "ChatLocation", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "location", Type: "Location", Optional: false}}, Variants: []string{}},
	{Name: "ChatMember", Fields: []FieldInfo{}, Variants: []string{"ChatMemberAdministrator", "ChatMemberBanned", "ChatMemberLeft", "ChatMemberMember", "ChatMemberOwner", "ChatMemberRestricted"}},
	{Name: "ChatMemberAdministrator", Fields: []FieldInfo{{Name: "can_be_edited", Type: "Boolean", Optional: false}, {Name: "can_change_info", Type: "Boolean", Optional: false}, {Name: "can_delete_messages", Type: "Boolean", Optional: false}, {Name: "can_delete_stories", Type: "Boolean", Optional: false}, {Name: "can_edit_messages", Type: "Boolean", Optional: true}, {Name: "can_edit_stories", Type: "Boolean", Optional: false}, {Name: "can_invite_users", Type: "Boolean", Optional: false}, {Name: "can_manage_chat", Type: "Boolean", Optional: false}, {Name: "can_manage_direct_messages", Type: "Boolean", Optional: true}, {Name: "can_manage_tags", Type: "Boolean", Optional: true}, {Name: "can_manage_topics", Type: "Boolean", Optional: true}, {Name: "can_manage_video_chats", Type: "Boolean", Optional: false}, {Name: "can_pin_messages", Type: "Boolean", Optional: true}, {Name: "can_post_messages", Type: "Boolean", Optional: true}, {Name: "can_post_stories", Type: "Boolean", Optional: false}, {Name: "can_promote_members", Type: "Boolean", Optional: false}, {Name: "can_restrict_members", Type: "Boolean", Optional: false}, {Name: "can_send_welcome_messages", Type: "Boolean", Optional: false}, {Name: "custom_title", Type: "String", Optional: true}, {Name: "is_anonymous", Type: "Boolean", Optional: false}, {Name: "status", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatMemberBanned", Fields: []FieldInfo{{Name: "status", Type: "String", Optional: false}, {Name: "until_date", Type: "Integer", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatMemberLeft", Fields: []FieldInfo{{Name: "status", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatMemberMember", Fields: []FieldInfo{{Name: "status", Type: "String", Optional: false}, {Name: "tag", Type: "String", Optional: true}, {Name: "until_date", Type: "Integer", Optional: true}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatMemberOwner", Fields: []FieldInfo{{Name: "custom_title", Type: "String", Optional: true}, {Name: "is_anonymous", Type: "Boolean", Optional: false}, {Name: "status", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatMemberRestricted", Fields: []FieldInfo{{Name: "can_add_web_page_previews", Type: "Boolean", Optional: false}, {Name: "can_change_info", Type: "Boolean", Optional: false}, {Name: "can_edit_tag", Type: "Boolean", Optional: false}, {Name: "can_invite_users", Type: "Boolean", Optional: false}, {Name: "can_manage_topics", Type: "Boolean", Optional: false}, {Name: "can_pin_messages", Type: "Boolean", Optional: false}, {Name: "can_react_to_messages", Type: "Boolean", Optional: false}, {Name: "can_send_audios", Type: "Boolean", Optional: false}, {Name: "can_send_documents", Type: "Boolean", Optional: false}, {Name: "can_send_messages", Type: "Boolean", Optional: false}, {Name: "can_send_other_messages", Type: "Boolean", Optional: false}, {Name: "can_send_photos", Type: "Boolean", Optional: false}, {Name: "can_send_polls", Type: "Boolean", Optional: false}, {Name: "can_send_video_notes", Type: "Boolean", Optional: false}, {Name: "can_send_videos", Type: "Boolean", Optional: false}, {Name: "can_send_voice_notes", Type: "Boolean", Optional: false}, {Name: "is_member", Type: "Boolean", Optional: false}, {Name: "status", Type: "String", Optional: false}, {Name: "tag", Type: "String", Optional: true}, {Name: "until_date", Type: "Integer", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatMemberUpdated", Fields: []FieldInfo{{Name: "chat", Type: "Chat", Optional: false}, {Name: "date", Type: "Integer", Optional: false}, {Name: "from", Type: "User", Optional: false}, {Name: "invite_link", Type: "ChatInviteLink", Optional: true}, {Name: "new_chat_member", Type: "ChatMember", Optional: false}, {Name: "old_chat_member", Type: "ChatMember", Optional: false}, {Name: "via_chat_folder_invite_link", Type: "Boolean", Optional: true}, {Name: "via_join_request", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "ChatOwnerChanged", Fields: []FieldInfo{{Name: "new_owner", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ChatOwnerLeft", Fields: []FieldInfo{{Name: "new_owner", Type: "User", Optional: true}}, Variants: []string{}},
	{Name: "ChatPermissions", Fields: []FieldInfo{{Name: "can_add_web_page_previews", Type: "Boolean", Optional: true}, {Name: "can_change_info", Type: "Boolean", Optional: true}, {Name: "can_edit_tag", Type: "Boolean", Optional: true}, {Name: "can_invite_users", Type: "Boolean", Optional: true}, {Name: "can_manage_topics", Type: "Boolean", Optional: true}, {Name: "can_pin_messages", Type: "Boolean", Optional: true}, {Name: "can_react_to_messages", Type: "Boolean", Optional: true}, {Name: "can_send_audios", Type: "Boolean", Optional: true}, {Name: "can_send_documents", Type: "Boolean", Optional: true}, {Name: "can_send_messages", Type: "Boolean", Optional: true}, {Name: "can_send_other_messages", Type: "Boolean", Optional: true}, {Name: "can_send_photos", Type: "Boolean", Optional: true}, {Name: "can_send_polls", Type: "Boolean", Optional: true}, {Name: "can_send_video_notes", Type: "Boolean", Optional: true}, {Name: "can_send_videos", Type: "Boolean", Optional: true}, {Name: "can_send_voice_notes", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "ChatPhoto", Fields: []FieldInfo{{Name: "big_file_id", Type: "String", Optional: false}, {Name: "big_file_unique_id", Type: "String", Optional: false}, {Name: "small_file_id", Type: "String", Optional: false}, {Name: "small_file_unique_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ChatShareTheme", Fields: []FieldInfo{}, Variants: []string{"ChatShareThemeEmoji", "ChatShareThemeUniqueGift"}},
	{Name: "ChatShareThemeBackdrop", Fields: []FieldInfo{{Name: "colors", Type: "UniqueGiftBackdropColors", Optional: false}, {Name: "id", Type: "Integer", Optional: false}, {Name: "name", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ChatShareThemeBackdrops", Fields: []FieldInfo{{Name: "backdrops", Type: "Array of ChatShareThemeBackdrop", Optional: false}}, Variants: []string{}},
	{Name: "ChatShareThemeEmoji", Fields: []FieldInfo{{Name: "background_backdrop_id", Type: "Integer", Optional: true}, {Name: "emojis", Type: "Array of EmojiType", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ChatShareThemeUniqueGift", Fields: []FieldInfo{{Name: "gift", Type: "UniqueGift", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ChatShared", Fields: []FieldInfo{{Name: "chat_id", Type: "Integer", Optional: false}, {Name: "photo", Type: "Array of PhotoSize", Optional: true}, {Name: "request_id", Type: "Integer", Optional: false}, {Name: "title", Type: "String", Optional: true}, {Name: "username", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "Checklist", Fields: []FieldInfo{{Name: "others_can_add_tasks", Type: "True", Optional: true}, {Name: "others_can_mark_tasks_as_done", Type: "True", Optional: true}, {Name: "tasks", Type: "Array of ChecklistTask", Optional: false}, {Name: "title", Type: "String", Optional: false}, {Name: "title_entities", Type: "Array of MessageEntity", Optional: true}}, Variants: []string{}},
	{Name: "ChecklistTask", Fields: []FieldInfo{{Name: "completed_by_chat", Type: "Chat", Optional: true}, {Name: "completed_by_user", Type: "User", Optional: true}, {Name: "completion_date", Type: "Integer", Optional: true}, {Name: "id", Type: "Integer", Optional: false}, {Name: "text", Type: "String", Optional: false}, {Name: "text_entities", Type: "Array of MessageEntity", Optional: true}}, Variants: []string{}},
	{Name: "ChecklistTasksAdded", Fields: []FieldInfo{{Name: "checklist_message", Type: "Message", Optional: true}, {Name: "tasks", Type: "Array of ChecklistTask", Optional: false}}, Variants: []string{}},
	{Name: "ChecklistTasksDone", Fields: []FieldInfo{{Name: "checklist_message", Type: "Message", Optional: true}, {Name: "marked_as_done_task_ids", Type: "Array of Integer", Optional: true}, {Name: "marked_as_not_done_task_ids", Type: "Array of Integer", Optional: true}}, Variants: []string{}},
	{Name: "ChosenInlineResult", Fields: []FieldInfo{{Name: "from", Type: "User", Optional: false}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "location", Type: "Location", Optional: true}, {Name: "query", Type: "String", Optional: false}, {Name: "result_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "Community", Fields: []FieldInfo{{Name: "id", Type: "Integer", Optional: false}, {Name: "name", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "CommunityChatAdded", Fields: []FieldInfo{{Name: "community", Type: "Community", Optional: false}}, Variants: []string{}},
	{Name: "CommunityChatJoined", Fields: []FieldInfo{{Name: "community", Type: "Community", Optional: false}}, Variants: []string{}},
	{Name: "CommunityChatRemoved", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "Contact", Fields: []FieldInfo{{Name: "first_name", Type: "String", Optional: false}, {Name: "last_name", Type: "String", Optional: true}, {Name: "phone_number", Type: "String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: true}, {Name: "vcard", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "CopyTextButton", Fields: []FieldInfo{{Name: "text", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "Dice", Fields: []FieldInfo{{Name: "emoji", Type: "String", Optional: false}, {Name: "value", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "DirectMessagePriceChanged", Fields: []FieldInfo{{Name: "are_direct_messages_enabled", Type: "Boolean", Optional: false}, {Name: "direct_message_star_count", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "DirectMessagesTopic", Fields: []FieldInfo{{Name: "topic_id", Type: "Integer", Optional: false}, {Name: "user", Type: "User", Optional: true}}, Variants: []string{}},
	{Name: "DisabledButton", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "Document", Fields: []FieldInfo{{Name: "file_id", Type: "String", Optional: false}, {Name: "file_name", Type: "String", Optional: true}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "mime_type", Type: "String", Optional: true}, {Name: "thumbnail", Type: "PhotoSize", Optional: true}}, Variants: []string{}},
	{Name: "EmojiType", Fields: []FieldInfo{}, Variants: []string{"EmojiTypeCustomEmoji", "EmojiTypeEmoji"}},
	{Name: "EmojiTypeCustomEmoji", Fields: []FieldInfo{{Name: "custom_emoji_id", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "EmojiTypeEmoji", Fields: []FieldInfo{{Name: "emoji", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "EncryptedCredentials", Fields: []FieldInfo{{Name: "data", Type: "String", Optional: false}, {Name: "hash", Type: "String", Optional: false}, {Name: "secret", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "EncryptedPassportElement", Fields: []FieldInfo{{Name: "data", Type: "String", Optional: true}, {Name: "email", Type: "String", Optional: true}, {Name: "files", Type: "Array of PassportFile", Optional: true}, {Name: "front_side", Type: "PassportFile", Optional: true}, {Name: "hash", Type: "String", Optional: false}, {Name: "phone_number", Type: "String", Optional: true}, {Name: "reverse_side", Type: "PassportFile", Optional: true}, {Name: "selfie", Type: "PassportFile", Optional: true}, {Name: "translation", Type: "Array of PassportFile", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "EphemeralMessageParameters", Fields: []FieldInfo{{Name: "callback_query_id", Type: "String", Optional: true}, {Name: "receiver_user_id", Type: "Integer", Optional: true}, {Name: "replace_callback_query_message", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "ExternalReplyInfo", Fields: []FieldInfo{{Name: "animation", Type: "Animation", Optional: true}, {Name: "audio", Type: "Audio", Optional: true}, {Name: "chat", Type: "Chat", Optional: true}, {Name: "checklist", Type: "Checklist", Optional: true}, {Name: "contact", Type: "Contact", Optional: true}, {Name: "dice", Type: "Dice", Optional: true}, {Name: "document", Type: "Document", Optional: true}, {Name: "game", Type: "Game", Optional: true}, {Name: "giveaway", Type: "Giveaway", Optional: true}, {Name: "giveaway_winners", Type: "GiveawayWinners", Optional: true}, {Name: "has_media_spoiler", Type: "True", Optional: true}, {Name: "invoice", Type: "Invoice", Optional: true}, {Name: "link_preview_options", Type: "LinkPreviewOptions", Optional: true}, {Name: "live_photo", Type: "LivePhoto", Optional: true}, {Name: "location", Type: "Location", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "origin", Type: "MessageOrigin", Optional: false}, {Name: "paid_media", Type: "PaidMediaInfo", Optional: true}, {Name: "photo", Type: "Array of PhotoSize", Optional: true}, {Name: "poll", Type: "Poll", Optional: true}, {Name: "sticker", Type: "Sticker", Optional: true}, {Name: "story", Type: "Story", Optional: true}, {Name: "venue", Type: "Venue", Optional: true}, {Name: "video", Type: "Video", Optional: true}, {Name: "video_note", Type: "VideoNote", Optional: true}, {Name: "voice", Type: "Voice", Optional: true}, {Name: "widget", Type: "Widget", Optional: true}}, Variants: []string{}},
	{Name: "File", Fields: []FieldInfo{{Name: "file_id", Type: "String", Optional: false}, {Name: "file_path", Type: "String", Optional: true}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ForceReply", Fields: []FieldInfo{{Name: "force_reply", Type: "True", Optional: false}, {Name: "input_field_placeholder", Type: "String", Optional: true}, {Name: "selective", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "ForumTopic", Fields: []FieldInfo{{Name: "icon_color", Type: "Integer", Optional: false}, {Name: "icon_custom_emoji_id", Type: "String", Optional: true}, {Name: "is_name_implicit", Type: "True", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: false}, {Name: "name", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ForumTopicClosed", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "ForumTopicCreated", Fields: []FieldInfo{{Name: "icon_color", Type: "Integer", Optional: false}, {Name: "icon_custom_emoji_id", Type: "String", Optional: true}, {Name: "is_name_implicit", Type: "True", Optional: true}, {Name: "name", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ForumTopicEdited", Fields: []FieldInfo{{Name: "icon_custom_emoji_id", Type: "String", Optional: true}, {Name: "name", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "ForumTopicReopened", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "Game", Fields: []FieldInfo{{Name: "animation", Type: "Animation", Optional: true}, {Name: "description", Type: "String", Optional: false}, {Name: "photo", Type: "Array of PhotoSize", Optional: false}, {Name: "text", Type: "String", Optional: true}, {Name: "text_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "title", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "GameHighScore", Fields: []FieldInfo{{Name: "position", Type: "Integer", Optional: false}, {Name: "score", Type: "Integer", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "GeneralForumTopicHidden", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "GeneralForumTopicUnhidden", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "Gift", Fields: []FieldInfo{{Name: "background", Type: "GiftBackground", Optional: true}, {Name: "has_colors", Type: "True", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "is_premium", Type: "True", Optional: true}, {Name: "personal_remaining_count", Type: "Integer", Optional: true}, {Name: "personal_total_count", Type: "Integer", Optional: true}, {Name: "publisher_chat", Type: "Chat", Optional: true}, {Name: "remaining_count", Type: "Integer", Optional: true}, {Name: "star_count", Type: "Integer", Optional: false}, {Name: "sticker", Type: "Sticker", Optional: false}, {Name: "total_count", Type: "Integer", Optional: true}, {Name: "unique_gift_variant_count", Type: "Integer", Optional: true}, {Name: "upgrade_star_count", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "GiftBackground", Fields: []FieldInfo{{Name: "center_color", Type: "Integer", Optional: false}, {Name: "edge_color", Type: "Integer", Optional: false}, {Name: "text_color", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "GiftInfo", Fields: []FieldInfo{{Name: "can_be_upgraded", Type: "True", Optional: true}, {Name: "convert_star_count", Type: "Integer", Optional: true}, {Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "gift", Type: "Gift", Optional: false}, {Name: "is_private", Type: "True", Optional: true}, {Name: "is_upgrade_separate", Type: "True", Optional: true}, {Name: "owned_gift_id", Type: "String", Optional: true}, {Name: "prepaid_upgrade_star_count", Type: "Integer", Optional: true}, {Name: "text", Type: "String", Optional: true}, {Name: "unique_gift_number", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "Gifts", Fields: []FieldInfo{{Name: "gifts", Type: "Array of Gift", Optional: false}}, Variants: []string{}},
	{Name: "Giveaway", Fields: []FieldInfo{{Name: "chats", Type: "Array of Chat", Optional: false}, {Name: "country_codes", Type: "Array of String", Optional: true}, {Name: "has_public_winners", Type: "True", Optional: true}, {Name: "only_new_members", Type: "True", Optional: true}, {Name: "premium_subscription_month_count", Type: "Integer", Optional: true}, {Name: "prize_description", Type: "String", Optional: true}, {Name: "prize_star_count", Type: "Integer", Optional: true}, {Name: "winner_count", Type: "Integer", Optional: false}, {Name: "winners_selection_date", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "GiveawayCompleted", Fields: []FieldInfo{{Name: "giveaway_message", Type: "Message", Optional: true}, {Name: "is_star_giveaway", Type: "True", Optional: true}, {Name: "unclaimed_prize_count", Type: "Integer", Optional: true}, {Name: "winner_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "GiveawayCreated", Fields: []FieldInfo{{Name: "prize_star_count", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "GiveawayWinners", Fields: []FieldInfo{{Name: "additional_chat_count", Type: "Integer", Optional: true}, {Name: "chat", Type: "Chat", Optional: false}, {Name: "giveaway_message_id", Type: "Integer", Optional: false}, {Name: "only_new_members", Type: "True", Optional: true}, {Name: "premium_subscription_month_count", Type: "Integer", Optional: true}, {Name: "prize_description", Type: "String", Optional: true}, {Name: "prize_star_count", Type: "Integer", Optional: true}, {Name: "unclaimed_prize_count", Type: "Integer", Optional: true}, {Name: "was_refunded", Type: "True", Optional: true}, {Name: "winner_count", Type: "Integer", Optional: false}, {Name: "winners", Type: "Array of User", Optional: false}, {Name: "winners_selection_date", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "InaccessibleMessage", Fields: []FieldInfo{{Name: "chat", Type: "Chat", Optional: false}, {Name: "date", Type: "Integer", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "InlineKeyboardButton", Fields: []FieldInfo{{Name: "callback_data", Type: "String", Optional: true}, {Name: "callback_game", Type: "CallbackGame", Optional: true}, {Name: "copy_text", Type: "CopyTextButton", Optional: true}, {Name: "disabled", Type: "DisabledButton", Optional: true}, {Name: "icon_custom_emoji_id", Type: "String", Optional: true}, {Name: "login_url", Type: "LoginUrl", Optional: true}, {Name: "pay", Type: "Boolean", Optional: true}, {Name: "style", Type: "String", Optional: true}, {Name: "switch_inline_query", Type: "String", Optional: true}, {Name: "switch_inline_query_chosen_chat", Type: "SwitchInlineQueryChosenChat", Optional: true}, {Name: "switch_inline_query_current_chat", Type: "String", Optional: true}, {Name: "text", Type: "String", Optional: false}, {Name: "url", Type: "String", Optional: true}, {Name: "web_app", Type: "WebAppInfo", Optional: true}}, Variants: []string{}},
	{Name: "InlineKeyboardMarkup", Fields: []FieldInfo{{Name: "force_reply", Type: "Boolean", Optional: true}, {Name: "inline_keyboard", Type: "Array of Array of InlineKeyboardButton", Optional: false}}, Variants: []string{}},
	{Name: "InlineQuery", Fields: []FieldInfo{{Name: "chat_type", Type: "String", Optional: true}, {Name: "from", Type: "User", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "location", Type: "Location", Optional: true}, {Name: "offset", Type: "String", Optional: false}, {Name: "query", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResult", Fields: []FieldInfo{}, Variants: []string{"InlineQueryResultArticle", "InlineQueryResultAudio", "InlineQueryResultCachedAudio", "InlineQueryResultCachedDocument", "InlineQueryResultCachedGif", "InlineQueryResultCachedMpeg4Gif", "InlineQueryResultCachedPhoto", "InlineQueryResultCachedSticker", "InlineQueryResultCachedVideo", "InlineQueryResultCachedVoice", "InlineQueryResultContact", "InlineQueryResultDocument", "InlineQueryResultGame", "InlineQueryResultGif", "InlineQueryResultLocation", "InlineQueryResultMpeg4Gif", "InlineQueryResultPhoto", "InlineQueryResultVenue", "InlineQueryResultVideo", "InlineQueryResultVoice"}},
	{Name: "InlineQueryResultArticle", Fields: []FieldInfo{{Name: "description", Type: "String", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "thumbnail_height", Type: "Integer", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: true}, {Name: "thumbnail_width", Type: "Integer", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "url", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "InlineQueryResultAudio", Fields: []FieldInfo{{Name: "audio_duration", Type: "Integer", Optional: true}, {Name: "audio_url", Type: "String", Optional: false}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "performer", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedAudio", Fields: []FieldInfo{{Name: "audio_file_id", Type: "String", Optional: false}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedDocument", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "document_file_id", Type: "String", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedGif", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "gif_file_id", Type: "String", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedMpeg4Gif", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "mpeg4_file_id", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedPhoto", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "photo_file_id", Type: "String", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedSticker", Fields: []FieldInfo{{Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "sticker_file_id", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedVideo", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "video_file_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultCachedVoice", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "voice_file_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultContact", Fields: []FieldInfo{{Name: "first_name", Type: "String", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "last_name", Type: "String", Optional: true}, {Name: "phone_number", Type: "String", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "thumbnail_height", Type: "Integer", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: true}, {Name: "thumbnail_width", Type: "Integer", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "vcard", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "InlineQueryResultDocument", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "document_url", Type: "String", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "mime_type", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "thumbnail_height", Type: "Integer", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: true}, {Name: "thumbnail_width", Type: "Integer", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultGame", Fields: []FieldInfo{{Name: "game_short_name", Type: "String", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultGif", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "gif_duration", Type: "Integer", Optional: true}, {Name: "gif_height", Type: "Integer", Optional: true}, {Name: "gif_url", Type: "String", Optional: false}, {Name: "gif_width", Type: "Integer", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "thumbnail_mime_type", Type: "String", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: false}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultLocation", Fields: []FieldInfo{{Name: "heading", Type: "Integer", Optional: true}, {Name: "horizontal_accuracy", Type: "Float", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "live_period", Type: "Integer", Optional: true}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "proximity_alert_radius", Type: "Integer", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "thumbnail_height", Type: "Integer", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: true}, {Name: "thumbnail_width", Type: "Integer", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultMpeg4Gif", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "mpeg4_duration", Type: "Integer", Optional: true}, {Name: "mpeg4_height", Type: "Integer", Optional: true}, {Name: "mpeg4_url", Type: "String", Optional: false}, {Name: "mpeg4_width", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "thumbnail_mime_type", Type: "String", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: false}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultPhoto", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "photo_height", Type: "Integer", Optional: true}, {Name: "photo_url", Type: "String", Optional: false}, {Name: "photo_width", Type: "Integer", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: false}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultVenue", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "foursquare_id", Type: "String", Optional: true}, {Name: "foursquare_type", Type: "String", Optional: true}, {Name: "google_place_id", Type: "String", Optional: true}, {Name: "google_place_type", Type: "String", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "thumbnail_height", Type: "Integer", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: true}, {Name: "thumbnail_width", Type: "Integer", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultVideo", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "mime_type", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "thumbnail_url", Type: "String", Optional: false}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "video_duration", Type: "Integer", Optional: true}, {Name: "video_height", Type: "Integer", Optional: true}, {Name: "video_url", Type: "String", Optional: false}, {Name: "video_width", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "InlineQueryResultVoice", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "input_message_content", Type: "InputMessageContent", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "voice_duration", Type: "Integer", Optional: true}, {Name: "voice_url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InlineQueryResultsButton", Fields: []FieldInfo{{Name: "start_parameter", Type: "String", Optional: true}, {Name: "text", Type: "String", Optional: false}, {Name: "web_app", Type: "WebAppInfo", Optional: true}}, Variants: []string{}},
	{Name: "InputChecklist", Fields: []FieldInfo{{Name: "others_can_add_tasks", Type: "Boolean", Optional: true}, {Name: "others_can_mark_tasks_as_done", Type: "Boolean", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "tasks", Type: "Array of InputChecklistTask", Optional: false}, {Name: "title", Type: "String", Optional: false}, {Name: "title_entities", Type: "Array of MessageEntity", Optional: true}}, Variants: []string{}},
	{Name: "InputChecklistTask", Fields: []FieldInfo{{Name: "id", Type: "Integer", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "text", Type: "String", Optional: false}, {Name: "text_entities", Type: "Array of MessageEntity", Optional: true}}, Variants: []string{}},
	{Name: "InputContactMessageContent", Fields: []FieldInfo{{Name: "first_name", Type: "String", Optional: false}, {Name: "last_name", Type: "String", Optional: true}, {Name: "phone_number", Type: "String", Optional: false}, {Name: "vcard", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "InputFile", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "InputInvoiceMessageContent", Fields: []FieldInfo{{Name: "currency", Type: "String", Optional: false}, {Name: "description", Type: "String", Optional: false}, {Name: "is_flexible", Type: "Boolean", Optional: true}, {Name: "max_tip_amount", Type: "Integer", Optional: true}, {Name: "need_email", Type: "Boolean", Optional: true}, {Name: "need_name", Type: "Boolean", Optional: true}, {Name: "need_phone_number", Type: "Boolean", Optional: true}, {Name: "need_shipping_address", Type: "Boolean", Optional: true}, {Name: "payload", Type: "String", Optional: false}, {Name: "photo_height", Type: "Integer", Optional: true}, {Name: "photo_size", Type: "Integer", Optional: true}, {Name: "photo_url", Type: "String", Optional: true}, {Name: "photo_width", Type: "Integer", Optional: true}, {Name: "prices", Type: "Array of LabeledPrice", Optional: false}, {Name: "provider_data", Type: "String", Optional: true}, {Name: "provider_token", Type: "String", Optional: true}, {Name: "send_email_to_provider", Type: "Boolean", Optional: true}, {Name: "send_phone_number_to_provider", Type: "Boolean", Optional: true}, {Name: "suggested_tip_amounts", Type: "Array of Integer", Optional: true}, {Name: "title", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputLocationMessageContent", Fields: []FieldInfo{{Name: "heading", Type: "Integer", Optional: true}, {Name: "horizontal_accuracy", Type: "Float", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "live_period", Type: "Integer", Optional: true}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "proximity_alert_radius", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "InputMedia", Fields: []FieldInfo{}, Variants: []string{"InputMediaAnimation", "InputMediaAudio", "InputMediaDocument", "InputMediaLivePhoto", "InputMediaPhoto", "InputMediaVideo"}},
	{Name: "InputMediaAnimation", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "thumbnail", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "width", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "InputMediaAudio", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "performer", Type: "String", Optional: true}, {Name: "thumbnail", Type: "String", Optional: true}, {Name: "title", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaDocument", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "disable_content_type_detection", Type: "Boolean", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "thumbnail", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaLink", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}, {Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaLivePhoto", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "photo", Type: "String", Optional: false}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaLocation", Fields: []FieldInfo{{Name: "horizontal_accuracy", Type: "Float", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaPhoto", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaSticker", Fields: []FieldInfo{{Name: "emoji", Type: "String", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaVenue", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "foursquare_id", Type: "String", Optional: true}, {Name: "foursquare_type", Type: "String", Optional: true}, {Name: "google_place_id", Type: "String", Optional: true}, {Name: "google_place_type", Type: "String", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "title", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMediaVideo", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "cover", Type: "String", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "start_timestamp", Type: "Integer", Optional: true}, {Name: "supports_streaming", Type: "Boolean", Optional: true}, {Name: "thumbnail", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "width", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "InputMediaVoiceNote", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputMessageContent", Fields: []FieldInfo{}, Variants: []string{"InputContactMessageContent", "InputInvoiceMessageContent", "InputLocationMessageContent", "InputRichMessageContent", "InputSharedWidgetMessageContent", "InputTextMessageContent", "InputVenueMessageContent", "InputWidgetMessageContent"}},
	{Name: "InputPaidMedia", Fields: []FieldInfo{}, Variants: []string{"InputPaidMediaLivePhoto", "InputPaidMediaPhoto", "InputPaidMediaVideo"}},
	{Name: "InputPaidMediaLivePhoto", Fields: []FieldInfo{{Name: "media", Type: "String", Optional: false}, {Name: "photo", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputPaidMediaPhoto", Fields: []FieldInfo{{Name: "media", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputPaidMediaVideo", Fields: []FieldInfo{{Name: "cover", Type: "String", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "media", Type: "String", Optional: false}, {Name: "start_timestamp", Type: "Integer", Optional: true}, {Name: "supports_streaming", Type: "Boolean", Optional: true}, {Name: "thumbnail", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "width", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "InputPollMedia", Fields: []FieldInfo{}, Variants: []string{"InputMediaAnimation", "InputMediaAudio", "InputMediaDocument", "InputMediaLivePhoto", "InputMediaLocation", "InputMediaPhoto", "InputMediaVenue", "InputMediaVideo"}},
	{Name: "InputPollOption", Fields: []FieldInfo{{Name: "media", Type: "InputPollOptionMedia", Optional: true}, {Name: "text", Type: "String", Optional: false}, {Name: "text_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "text_parse_mode", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "InputPollOptionMedia", Fields: []FieldInfo{}, Variants: []string{"InputMediaAnimation", "InputMediaLink", "InputMediaLivePhoto", "InputMediaLocation", "InputMediaPhoto", "InputMediaSticker", "InputMediaVenue", "InputMediaVideo"}},
	{Name: "InputProfilePhoto", Fields: []FieldInfo{}, Variants: []string{"InputProfilePhotoAnimated", "InputProfilePhotoStatic"}},
	{Name: "InputProfilePhotoAnimated", Fields: []FieldInfo{{Name: "animation", Type: "String", Optional: false}, {Name: "main_frame_timestamp", Type: "Float", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputProfilePhotoStatic", Fields: []FieldInfo{{Name: "photo", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlock", Fields: []FieldInfo{}, Variants: []string{"InputRichBlockAnchor", "InputRichBlockAnimation", "InputRichBlockAudio", "InputRichBlockBlockQuotation", "InputRichBlockButtons", "InputRichBlockCollage", "InputRichBlockDetails", "InputRichBlockDivider", "InputRichBlockDocument", "InputRichBlockExpandableBlockQuotation", "InputRichBlockFooter", "InputRichBlockList", "InputRichBlockMap", "InputRichBlockMathematicalExpression", "InputRichBlockParagraph", "InputRichBlockPhoto", "InputRichBlockPreformatted", "InputRichBlockPullQuotation", "InputRichBlockSectionHeading", "InputRichBlockSlideshow", "InputRichBlockTable", "InputRichBlockThinking", "InputRichBlockVideo", "InputRichBlockVoiceNote"}},
	{Name: "InputRichBlockAnchor", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockAnimation", Fields: []FieldInfo{{Name: "animation", Type: "InputMediaAnimation", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockAudio", Fields: []FieldInfo{{Name: "audio", Type: "InputMediaAudio", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockBlockQuotation", Fields: []FieldInfo{{Name: "blocks", Type: "Array of InputRichBlock", Optional: false}, {Name: "credit", Type: "RichText", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockButtons", Fields: []FieldInfo{{Name: "align", Type: "String", Optional: true}, {Name: "buttons", Type: "Array of RichMessageButton", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockCollage", Fields: []FieldInfo{{Name: "blocks", Type: "Array of InputRichBlock", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockDetails", Fields: []FieldInfo{{Name: "blocks", Type: "Array of InputRichBlock", Optional: false}, {Name: "is_open", Type: "True", Optional: true}, {Name: "summary", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockDivider", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockDocument", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "document", Type: "InputMediaDocument", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockExpandableBlockQuotation", Fields: []FieldInfo{{Name: "blocks", Type: "Array of InputRichBlock", Optional: false}, {Name: "credit", Type: "RichText", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockFooter", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockList", Fields: []FieldInfo{{Name: "items", Type: "Array of InputRichBlockListItem", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockListItem", Fields: []FieldInfo{{Name: "blocks", Type: "Array of InputRichBlock", Optional: false}, {Name: "has_checkbox", Type: "True", Optional: true}, {Name: "is_checked", Type: "True", Optional: true}, {Name: "type", Type: "String", Optional: true}, {Name: "value", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "InputRichBlockMap", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "location", Type: "Location", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "width", Type: "Integer", Optional: true}, {Name: "zoom", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "InputRichBlockMathematicalExpression", Fields: []FieldInfo{{Name: "expression", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockParagraph", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockPhoto", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "photo", Type: "InputMediaPhoto", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockPreformatted", Fields: []FieldInfo{{Name: "language", Type: "String", Optional: true}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockPullQuotation", Fields: []FieldInfo{{Name: "credit", Type: "RichText", Optional: true}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockSectionHeading", Fields: []FieldInfo{{Name: "size", Type: "Integer", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockSlideshow", Fields: []FieldInfo{{Name: "blocks", Type: "Array of InputRichBlock", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockTable", Fields: []FieldInfo{{Name: "caption", Type: "RichText", Optional: true}, {Name: "cells", Type: "Array of Array of RichBlockTableCell", Optional: false}, {Name: "is_bordered", Type: "True", Optional: true}, {Name: "is_compact", Type: "True", Optional: true}, {Name: "is_striped", Type: "True", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockThinking", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockVideo", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "video", Type: "InputMediaVideo", Optional: false}}, Variants: []string{}},
	{Name: "InputRichBlockVoiceNote", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "voice_note", Type: "InputMediaVoiceNote", Optional: false}}, Variants: []string{}},
	{Name: "InputRichMessage", Fields: []FieldInfo{{Name: "blocks", Type: "Array of InputRichBlock", Optional: true}, {Name: "html", Type: "String", Optional: true}, {Name: "is_rtl", Type: "Boolean", Optional: true}, {Name: "markdown", Type: "String", Optional: true}, {Name: "media", Type: "Array of InputRichMessageMedia", Optional: true}, {Name: "skip_entity_detection", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "InputRichMessageContent", Fields: []FieldInfo{{Name: "rich_message", Type: "InputRichMessage", Optional: false}}, Variants: []string{}},
	{Name: "InputRichMessageMedia", Fields: []FieldInfo{{Name: "id", Type: "String", Optional: false}, {Name: "media", Type: "InputMediaAnimation or InputMediaAudio or InputMediaDocument or InputMediaPhoto or InputMediaVideo or InputMediaVoiceNote", Optional: false}}, Variants: []string{}},
	{Name: "InputSharedWidgetMessageContent", Fields: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_data", Type: "String", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "widget_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputSticker", Fields: []FieldInfo{{Name: "emoji_list", Type: "Array of String", Optional: false}, {Name: "format", Type: "String", Optional: false}, {Name: "keywords", Type: "Array of String", Optional: true}, {Name: "mask_position", Type: "MaskPosition", Optional: true}, {Name: "sticker", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputStoryContent", Fields: []FieldInfo{}, Variants: []string{"InputStoryContentPhoto", "InputStoryContentVideo"}},
	{Name: "InputStoryContentPhoto", Fields: []FieldInfo{{Name: "photo", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputStoryContentVideo", Fields: []FieldInfo{{Name: "cover_frame_timestamp", Type: "Float", Optional: true}, {Name: "duration", Type: "Float", Optional: true}, {Name: "is_animation", Type: "Boolean", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "video", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputTextMessageContent", Fields: []FieldInfo{{Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "link_preview_options", Type: "LinkPreviewOptions", Optional: true}, {Name: "message_text", Type: "String", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "InputVenueMessageContent", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "foursquare_id", Type: "String", Optional: true}, {Name: "foursquare_type", Type: "String", Optional: true}, {Name: "google_place_id", Type: "String", Optional: true}, {Name: "google_place_type", Type: "String", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "title", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "InputWidgetMessageContent", Fields: []FieldInfo{{Name: "allow_queries", Type: "Boolean", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_data", Type: "String", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "html", Type: "String", Optional: false}, {Name: "is_shared", Type: "Boolean", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "public_data", Type: "String", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "width", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "Invoice", Fields: []FieldInfo{{Name: "currency", Type: "String", Optional: false}, {Name: "description", Type: "String", Optional: false}, {Name: "start_parameter", Type: "String", Optional: false}, {Name: "title", Type: "String", Optional: false}, {Name: "total_amount", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "KeyboardButton", Fields: []FieldInfo{{Name: "icon_custom_emoji_id", Type: "String", Optional: true}, {Name: "request_chat", Type: "KeyboardButtonRequestChat", Optional: true}, {Name: "request_contact", Type: "Boolean", Optional: true}, {Name: "request_location", Type: "Boolean", Optional: true}, {Name: "request_managed_bot", Type: "KeyboardButtonRequestManagedBot", Optional: true}, {Name: "request_poll", Type: "KeyboardButtonPollType", Optional: true}, {Name: "request_users", Type: "KeyboardButtonRequestUsers", Optional: true}, {Name: "style", Type: "String", Optional: true}, {Name: "text", Type: "String", Optional: false}, {Name: "web_app", Type: "WebAppInfo", Optional: true}}, Variants: []string{}},
	{Name: "KeyboardButtonPollType", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "KeyboardButtonRequestChat", Fields: []FieldInfo{{Name: "bot_administrator_rights", Type: "ChatAdministratorRights", Optional: true}, {Name: "bot_is_member", Type: "Boolean", Optional: true}, {Name: "chat_has_username", Type: "Boolean", Optional: true}, {Name: "chat_is_channel", Type: "Boolean", Optional: false}, {Name: "chat_is_created", Type: "Boolean", Optional: true}, {Name: "chat_is_forum", Type: "Boolean", Optional: true}, {Name: "request_id", Type: "Integer", Optional: false}, {Name: "request_photo", Type: "Boolean", Optional: true}, {Name: "request_title", Type: "Boolean", Optional: true}, {Name: "request_username", Type: "Boolean", Optional: true}, {Name: "user_administrator_rights", Type: "ChatAdministratorRights", Optional: true}}, Variants: []string{}},
	{Name: "KeyboardButtonRequestManagedBot", Fields: []FieldInfo{{Name: "request_id", Type: "Integer", Optional: false}, {Name: "suggested_name", Type: "String", Optional: true}, {Name: "suggested_username", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "KeyboardButtonRequestUsers", Fields: []FieldInfo{{Name: "max_quantity", Type: "Integer", Optional: true}, {Name: "request_id", Type: "Integer", Optional: false}, {Name: "request_name", Type: "Boolean", Optional: true}, {Name: "request_photo", Type: "Boolean", Optional: true}, {Name: "request_username", Type: "Boolean", Optional: true}, {Name: "user_is_bot", Type: "Boolean", Optional: true}, {Name: "user_is_premium", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "LabeledPrice", Fields: []FieldInfo{{Name: "amount", Type: "Integer", Optional: false}, {Name: "label", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "Link", Fields: []FieldInfo{{Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "LinkPreviewOptions", Fields: []FieldInfo{{Name: "is_disabled", Type: "Boolean", Optional: true}, {Name: "prefer_large_media", Type: "Boolean", Optional: true}, {Name: "prefer_small_media", Type: "Boolean", Optional: true}, {Name: "show_above_text", Type: "Boolean", Optional: true}, {Name: "url", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "LivePhoto", Fields: []FieldInfo{{Name: "duration", Type: "Integer", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "height", Type: "Integer", Optional: false}, {Name: "mime_type", Type: "String", Optional: true}, {Name: "photo", Type: "Array of PhotoSize", Optional: true}, {Name: "width", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "Location", Fields: []FieldInfo{{Name: "heading", Type: "Integer", Optional: true}, {Name: "horizontal_accuracy", Type: "Float", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "live_period", Type: "Integer", Optional: true}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "proximity_alert_radius", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "LocationAddress", Fields: []FieldInfo{{Name: "city", Type: "String", Optional: true}, {Name: "country_code", Type: "String", Optional: false}, {Name: "state", Type: "String", Optional: true}, {Name: "street", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "LoginUrl", Fields: []FieldInfo{{Name: "bot_username", Type: "String", Optional: true}, {Name: "forward_text", Type: "String", Optional: true}, {Name: "request_write_access", Type: "Boolean", Optional: true}, {Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ManagedBotCreated", Fields: []FieldInfo{{Name: "bot", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ManagedBotUpdated", Fields: []FieldInfo{{Name: "bot", Type: "User", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "MaskPosition", Fields: []FieldInfo{{Name: "point", Type: "String", Optional: false}, {Name: "scale", Type: "Float", Optional: false}, {Name: "x_shift", Type: "Float", Optional: false}, {Name: "y_shift", Type: "Float", Optional: false}}, Variants: []string{}},
	{Name: "MaybeInaccessibleMessage", Fields: []FieldInfo{}, Variants: []string{"InaccessibleMessage", "Message"}},
	{Name: "MenuButton", Fields: []FieldInfo{}, Variants: []string{"MenuButtonCommands", "MenuButtonDefault", "MenuButtonWebApp"}},
	{Name: "MenuButtonCommands", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "MenuButtonDefault", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "MenuButtonWebApp", Fields: []FieldInfo{{Name: "text", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "web_app", Type: "WebAppInfo", Optional: false}}, Variants: []string{}},
	{Name: "Message", Fields: []FieldInfo{{Name: "animation", Type: "Animation", Optional: true}, {Name: "audio", Type: "Audio", Optional: true}, {Name: "author_signature", Type: "String", Optional: true}, {Name: "boost_added", Type: "ChatBoostAdded", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "channel_chat_created", Type: "True", Optional: true}, {Name: "chat", Type: "Chat", Optional: false}, {Name: "chat_background_set", Type: "ChatBackground", Optional: true}, {Name: "chat_owner_changed", Type: "ChatOwnerChanged", Optional: true}, {Name: "chat_owner_left", Type: "ChatOwnerLeft", Optional: true}, {Name: "chat_shared", Type: "ChatShared", Optional: true}, {Name: "checklist", Type: "Checklist", Optional: true}, {Name: "checklist_tasks_added", Type: "ChecklistTasksAdded", Optional: true}, {Name: "checklist_tasks_done", Type: "ChecklistTasksDone", Optional: true}, {Name: "community_chat_added", Type: "CommunityChatAdded", Optional: true}, {Name: "community_chat_joined", Type: "CommunityChatJoined", Optional: true}, {Name: "community_chat_removed", Type: "CommunityChatRemoved", Optional: true}, {Name: "connected_website", Type: "String", Optional: true}, {Name: "contact", Type: "Contact", Optional: true}, {Name: "date", Type: "Integer", Optional: false}, {Name: "delete_chat_photo", Type: "True", Optional: true}, {Name: "dice", Type: "Dice", Optional: true}, {Name: "direct_message_price_changed", Type: "DirectMessagePriceChanged", Optional: true}, {Name: "direct_messages_topic", Type: "DirectMessagesTopic", Optional: true}, {Name: "document", Type: "Document", Optional: true}, {Name: "edit_date", Type: "Integer", Optional: true}, {Name: "effect_id", Type: "String", Optional: true}, {Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "ephemeral_message_id", Type: "Integer", Optional: true}, {Name: "external_reply", Type: "ExternalReplyInfo", Optional: true}, {Name: "forum_topic_closed", Type: "ForumTopicClosed", Optional: true}, {Name: "forum_topic_created", Type: "ForumTopicCreated", Optional: true}, {Name: "forum_topic_edited", Type: "ForumTopicEdited", Optional: true}, {Name: "forum_topic_reopened", Type: "ForumTopicReopened", Optional: true}, {Name: "forward_origin", Type: "MessageOrigin", Optional: true}, {Name: "from", Type: "User", Optional: true}, {Name: "game", Type: "Game", Optional: true}, {Name: "general_forum_topic_hidden", Type: "GeneralForumTopicHidden", Optional: true}, {Name: "general_forum_topic_unhidden", Type: "GeneralForumTopicUnhidden", Optional: true}, {Name: "gift", Type: "GiftInfo", Optional: true}, {Name: "gift_upgrade_sent", Type: "GiftInfo", Optional: true}, {Name: "giveaway", Type: "Giveaway", Optional: true}, {Name: "giveaway_completed", Type: "GiveawayCompleted", Optional: true}, {Name: "giveaway_created", Type: "GiveawayCreated", Optional: true}, {Name: "giveaway_winners", Type: "GiveawayWinners", Optional: true}, {Name: "group_chat_created", Type: "True", Optional: true}, {Name: "guest_bot_caller_chat", Type: "Chat", Optional: true}, {Name: "guest_bot_caller_user", Type: "User", Optional: true}, {Name: "guest_query_id", Type: "String", Optional: true}, {Name: "has_media_spoiler", Type: "True", Optional: true}, {Name: "has_protected_content", Type: "True", Optional: true}, {Name: "invoice", Type: "Invoice", Optional: true}, {Name: "is_automatic_forward", Type: "True", Optional: true}, {Name: "is_from_offline", Type: "True", Optional: true}, {Name: "is_paid_post", Type: "True", Optional: true}, {Name: "is_topic_message", Type: "True", Optional: true}, {Name: "left_chat_member", Type: "User", Optional: true}, {Name: "link_preview_options", Type: "LinkPreviewOptions", Optional: true}, {Name: "live_photo", Type: "LivePhoto", Optional: true}, {Name: "location", Type: "Location", Optional: true}, {Name: "managed_bot_created", Type: "ManagedBotCreated", Optional: true}, {Name: "media_group_id", Type: "String", Optional: true}, {Name: "message_auto_delete_timer_changed", Type: "MessageAutoDeleteTimerChanged", Optional: true}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "migrate_from_chat_id", Type: "Integer", Optional: true}, {Name: "migrate_to_chat_id", Type: "Integer", Optional: true}, {Name: "new_chat_members", Type: "Array of User", Optional: true}, {Name: "new_chat_photo", Type: "Array of PhotoSize", Optional: true}, {Name: "new_chat_title", Type: "String", Optional: true}, {Name: "paid_media", Type: "PaidMediaInfo", Optional: true}, {Name: "paid_message_price_changed", Type: "PaidMessagePriceChanged", Optional: true}, {Name: "paid_messages_waived", Type: "PaidMessagesWaived", Optional: true}, {Name: "paid_star_count", Type: "Integer", Optional: true}, {Name: "passport_data", Type: "PassportData", Optional: true}, {Name: "photo", Type: "Array of PhotoSize", Optional: true}, {Name: "pinned_message", Type: "MaybeInaccessibleMessage", Optional: true}, {Name: "poll", Type: "Poll", Optional: true}, {Name: "poll_option_added", Type: "PollOptionAdded", Optional: true}, {Name: "poll_option_deleted", Type: "PollOptionDeleted", Optional: true}, {Name: "proximity_alert_triggered", Type: "ProximityAlertTriggered", Optional: true}, {Name: "quote", Type: "TextQuote", Optional: true}, {Name: "receiver_user", Type: "User", Optional: true}, {Name: "refunded_payment", Type: "RefundedPayment", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "reply_to_checklist_task_id", Type: "Integer", Optional: true}, {Name: "reply_to_message", Type: "Message", Optional: true}, {Name: "reply_to_poll_option_id", Type: "String", Optional: true}, {Name: "reply_to_story", Type: "Story", Optional: true}, {Name: "rich_message", Type: "RichMessage", Optional: true}, {Name: "sender_boost_count", Type: "Integer", Optional: true}, {Name: "sender_business_bot", Type: "User", Optional: true}, {Name: "sender_chat", Type: "Chat", Optional: true}, {Name: "sender_tag", Type: "String", Optional: true}, {Name: "show_caption_above_media", Type: "True", Optional: true}, {Name: "sticker", Type: "Sticker", Optional: true}, {Name: "story", Type: "Story", Optional: true}, {Name: "successful_payment", Type: "SuccessfulPayment", Optional: true}, {Name: "suggested_post_approval_failed", Type: "SuggestedPostApprovalFailed", Optional: true}, {Name: "suggested_post_approved", Type: "SuggestedPostApproved", Optional: true}, {Name: "suggested_post_declined", Type: "SuggestedPostDeclined", Optional: true}, {Name: "suggested_post_info", Type: "SuggestedPostInfo", Optional: true}, {Name: "suggested_post_paid", Type: "SuggestedPostPaid", Optional: true}, {Name: "suggested_post_refunded", Type: "SuggestedPostRefunded", Optional: true}, {Name: "supergroup_chat_created", Type: "True", Optional: true}, {Name: "text", Type: "String", Optional: true}, {Name: "ton_wallet_transfer", Type: "TonWalletTransfer", Optional: true}, {Name: "unique_gift", Type: "UniqueGiftInfo", Optional: true}, {Name: "users_shared", Type: "UsersShared", Optional: true}, {Name: "venue", Type: "Venue", Optional: true}, {Name: "via_bot", Type: "User", Optional: true}, {Name: "video", Type: "Video", Optional: true}, {Name: "video_chat_ended", Type: "VideoChatEnded", Optional: true}, {Name: "video_chat_participants_invited", Type: "VideoChatParticipantsInvited", Optional: true}, {Name: "video_chat_scheduled", Type: "VideoChatScheduled", Optional: true}, {Name: "video_chat_started", Type: "VideoChatStarted", Optional: true}, {Name: "video_note", Type: "VideoNote", Optional: true}, {Name: "voice", Type: "Voice", Optional: true}, {Name: "web_app_data", Type: "WebAppData", Optional: true}, {Name: "widget", Type: "Widget", Optional: true}, {Name: "write_access_allowed", Type: "WriteAccessAllowed", Optional: true}}, Variants: []string{}},
	{Name: "MessageAutoDeleteTimerChanged", Fields: []FieldInfo{{Name: "message_auto_delete_time", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "MessageEntity", Fields: []FieldInfo{{Name: "custom_emoji_id", Type: "String", Optional: true}, {Name: "date_time_format", Type: "String", Optional: true}, {Name: "language", Type: "String", Optional: true}, {Name: "length", Type: "Integer", Optional: false}, {Name: "offset", Type: "Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "unix_time", Type: "Integer", Optional: true}, {Name: "url", Type: "String", Optional: true}, {Name: "user", Type: "User", Optional: true}}, Variants: []string{}},
	{Name: "MessageGenerationStopped", Fields: []FieldInfo{{Name: "chat", Type: "Chat", Optional: false}, {Name: "draft_id", Type: "Integer", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "MessageId", Fields: []FieldInfo{{Name: "message_id", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "MessageOrigin", Fields: []FieldInfo{}, Variants: []string{"MessageOriginChannel", "MessageOriginChat", "MessageOriginHiddenUser", "MessageOriginUser"}},
	{Name: "MessageOriginChannel", Fields: []FieldInfo{{Name: "author_signature", Type: "String", Optional: true}, {Name: "chat", Type: "Chat", Optional: false}, {Name: "date", Type: "Integer", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "MessageOriginChat", Fields: []FieldInfo{{Name: "author_signature", Type: "String", Optional: true}, {Name: "date", Type: "Integer", Optional: false}, {Name: "sender_chat", Type: "Chat", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "MessageOriginHiddenUser", Fields: []FieldInfo{{Name: "date", Type: "Integer", Optional: false}, {Name: "sender_user_name", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "MessageOriginUser", Fields: []FieldInfo{{Name: "date", Type: "Integer", Optional: false}, {Name: "sender_user", Type: "User", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "MessageReactionCountUpdated", Fields: []FieldInfo{{Name: "chat", Type: "Chat", Optional: false}, {Name: "date", Type: "Integer", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "reactions", Type: "Array of ReactionCount", Optional: false}}, Variants: []string{}},
	{Name: "MessageReactionUpdated", Fields: []FieldInfo{{Name: "actor_chat", Type: "Chat", Optional: true}, {Name: "chat", Type: "Chat", Optional: false}, {Name: "date", Type: "Integer", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "new_reaction", Type: "Array of ReactionType", Optional: false}, {Name: "old_reaction", Type: "Array of ReactionType", Optional: false}, {Name: "user", Type: "User", Optional: true}}, Variants: []string{}},
	{Name: "OrderInfo", Fields: []FieldInfo{{Name: "email", Type: "String", Optional: true}, {Name: "name", Type: "String", Optional: true}, {Name: "phone_number", Type: "String", Optional: true}, {Name: "shipping_address", Type: "ShippingAddress", Optional: true}}, Variants: []string{}},
	{Name: "OwnedGift", Fields: []FieldInfo{}, Variants: []string{"OwnedGiftRegular", "OwnedGiftUnique"}},
	{Name: "OwnedGiftRegular", Fields: []FieldInfo{{Name: "can_be_upgraded", Type: "True", Optional: true}, {Name: "convert_star_count", Type: "Integer", Optional: true}, {Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "gift", Type: "Gift", Optional: false}, {Name: "is_private", Type: "True", Optional: true}, {Name: "is_saved", Type: "True", Optional: true}, {Name: "is_upgrade_separate", Type: "True", Optional: true}, {Name: "owned_gift_id", Type: "String", Optional: true}, {Name: "prepaid_upgrade_star_count", Type: "Integer", Optional: true}, {Name: "send_date", Type: "Integer", Optional: false}, {Name: "sender_user", Type: "User", Optional: true}, {Name: "text", Type: "String", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "unique_gift_number", Type: "Integer", Optional: true}, {Name: "was_refunded", Type: "True", Optional: true}}, Variants: []string{}},
	{Name: "OwnedGiftUnique", Fields: []FieldInfo{{Name: "can_be_transferred", Type: "True", Optional: true}, {Name: "gift", Type: "UniqueGift", Optional: false}, {Name: "is_saved", Type: "True", Optional: true}, {Name: "next_transfer_date", Type: "Integer", Optional: true}, {Name: "owned_gift_id", Type: "String", Optional: true}, {Name: "send_date", Type: "Integer", Optional: false}, {Name: "sender_user", Type: "User", Optional: true}, {Name: "transfer_star_count", Type: "Integer", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "OwnedGifts", Fields: []FieldInfo{{Name: "gifts", Type: "Array of OwnedGift", Optional: false}, {Name: "next_offset", Type: "String", Optional: true}, {Name: "total_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "PaidMedia", Fields: []FieldInfo{}, Variants: []string{"PaidMediaLivePhoto", "PaidMediaPhoto", "PaidMediaPreview", "PaidMediaVideo"}},
	{Name: "PaidMediaInfo", Fields: []FieldInfo{{Name: "paid_media", Type: "Array of PaidMedia", Optional: false}, {Name: "star_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "PaidMediaLivePhoto", Fields: []FieldInfo{{Name: "live_photo", Type: "LivePhoto", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PaidMediaPhoto", Fields: []FieldInfo{{Name: "photo", Type: "Array of PhotoSize", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PaidMediaPreview", Fields: []FieldInfo{{Name: "duration", Type: "Integer", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "width", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "PaidMediaPurchased", Fields: []FieldInfo{{Name: "from", Type: "User", Optional: false}, {Name: "paid_media_payload", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PaidMediaVideo", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}, {Name: "video", Type: "Video", Optional: false}}, Variants: []string{}},
	{Name: "PaidMessagePriceChanged", Fields: []FieldInfo{{Name: "paid_message_star_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "PaidMessagesWaived", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "PassportData", Fields: []FieldInfo{{Name: "credentials", Type: "EncryptedCredentials", Optional: false}, {Name: "data", Type: "Array of EncryptedPassportElement", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementError", Fields: []FieldInfo{}, Variants: []string{"PassportElementErrorDataField", "PassportElementErrorFile", "PassportElementErrorFiles", "PassportElementErrorFrontSide", "PassportElementErrorReverseSide", "PassportElementErrorSelfie", "PassportElementErrorTranslationFile", "PassportElementErrorTranslationFiles", "PassportElementErrorUnspecified"}},
	{Name: "PassportElementErrorDataField", Fields: []FieldInfo{{Name: "data_hash", Type: "String", Optional: false}, {Name: "field_name", Type: "String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorFile", Fields: []FieldInfo{{Name: "file_hash", Type: "String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorFiles", Fields: []FieldInfo{{Name: "file_hashes", Type: "Array of String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorFrontSide", Fields: []FieldInfo{{Name: "file_hash", Type: "String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorReverseSide", Fields: []FieldInfo{{Name: "file_hash", Type: "String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorSelfie", Fields: []FieldInfo{{Name: "file_hash", Type: "String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorTranslationFile", Fields: []FieldInfo{{Name: "file_hash", Type: "String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorTranslationFiles", Fields: []FieldInfo{{Name: "file_hashes", Type: "Array of String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportElementErrorUnspecified", Fields: []FieldInfo{{Name: "element_hash", Type: "String", Optional: false}, {Name: "message", Type: "String", Optional: false}, {Name: "source", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PassportFile", Fields: []FieldInfo{{Name: "file_date", Type: "Integer", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_size", Type: "Integer", Optional: false}, {Name: "file_unique_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PhotoSize", Fields: []FieldInfo{{Name: "file_id", Type: "String", Optional: false}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "height", Type: "Integer", Optional: false}, {Name: "width", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "Poll", Fields: []FieldInfo{{Name: "allows_multiple_answers", Type: "Boolean", Optional: false}, {Name: "allows_revoting", Type: "Boolean", Optional: false}, {Name: "close_date", Type: "Integer", Optional: true}, {Name: "correct_option_ids", Type: "Array of Integer", Optional: true}, {Name: "country_codes", Type: "Array of String", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "description_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "explanation", Type: "String", Optional: true}, {Name: "explanation_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "explanation_media", Type: "PollMedia", Optional: true}, {Name: "id", Type: "String", Optional: false}, {Name: "is_anonymous", Type: "Boolean", Optional: false}, {Name: "is_closed", Type: "Boolean", Optional: false}, {Name: "media", Type: "PollMedia", Optional: true}, {Name: "members_only", Type: "Boolean", Optional: false}, {Name: "open_period", Type: "Integer", Optional: true}, {Name: "options", Type: "Array of PollOption", Optional: false}, {Name: "question", Type: "String", Optional: false}, {Name: "question_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "total_voter_count", Type: "Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PollAnswer", Fields: []FieldInfo{{Name: "option_ids", Type: "Array of Integer", Optional: false}, {Name: "option_persistent_ids", Type: "Array of String", Optional: false}, {Name: "poll_id", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: true}, {Name: "voter_chat", Type: "Chat", Optional: true}}, Variants: []string{}},
	{Name: "PollMedia", Fields: []FieldInfo{{Name: "animation", Type: "Animation", Optional: true}, {Name: "audio", Type: "Audio", Optional: true}, {Name: "document", Type: "Document", Optional: true}, {Name: "link", Type: "Link", Optional: true}, {Name: "live_photo", Type: "LivePhoto", Optional: true}, {Name: "location", Type: "Location", Optional: true}, {Name: "photo", Type: "Array of PhotoSize", Optional: true}, {Name: "sticker", Type: "Sticker", Optional: true}, {Name: "venue", Type: "Venue", Optional: true}, {Name: "video", Type: "Video", Optional: true}}, Variants: []string{}},
	{Name: "PollOption", Fields: []FieldInfo{{Name: "added_by_chat", Type: "Chat", Optional: true}, {Name: "added_by_user", Type: "User", Optional: true}, {Name: "addition_date", Type: "Integer", Optional: true}, {Name: "media", Type: "PollMedia", Optional: true}, {Name: "persistent_id", Type: "String", Optional: false}, {Name: "text", Type: "String", Optional: false}, {Name: "text_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "voter_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "PollOptionAdded", Fields: []FieldInfo{{Name: "option_persistent_id", Type: "String", Optional: false}, {Name: "option_text", Type: "String", Optional: false}, {Name: "option_text_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "poll_message", Type: "MaybeInaccessibleMessage", Optional: true}}, Variants: []string{}},
	{Name: "PollOptionDeleted", Fields: []FieldInfo{{Name: "option_persistent_id", Type: "String", Optional: false}, {Name: "option_text", Type: "String", Optional: false}, {Name: "option_text_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "poll_message", Type: "MaybeInaccessibleMessage", Optional: true}}, Variants: []string{}},
	{Name: "PreCheckoutQuery", Fields: []FieldInfo{{Name: "currency", Type: "String", Optional: false}, {Name: "from", Type: "User", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "invoice_payload", Type: "String", Optional: false}, {Name: "order_info", Type: "OrderInfo", Optional: true}, {Name: "shipping_option_id", Type: "String", Optional: true}, {Name: "total_amount", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "PreparedInlineMessage", Fields: []FieldInfo{{Name: "expiration_date", Type: "Integer", Optional: false}, {Name: "id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "PreparedKeyboardButton", Fields: []FieldInfo{{Name: "id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ProximityAlertTriggered", Fields: []FieldInfo{{Name: "distance", Type: "Integer", Optional: false}, {Name: "traveler", Type: "User", Optional: false}, {Name: "watcher", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "ReactionCount", Fields: []FieldInfo{{Name: "total_count", Type: "Integer", Optional: false}, {Name: "type", Type: "ReactionType", Optional: false}}, Variants: []string{}},
	{Name: "ReactionType", Fields: []FieldInfo{}, Variants: []string{"ReactionTypeCustomEmoji", "ReactionTypeEmoji", "ReactionTypePaid"}},
	{Name: "ReactionTypeCustomEmoji", Fields: []FieldInfo{{Name: "custom_emoji_id", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ReactionTypeEmoji", Fields: []FieldInfo{{Name: "emoji", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ReactionTypePaid", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RefundedPayment", Fields: []FieldInfo{{Name: "currency", Type: "String", Optional: false}, {Name: "invoice_payload", Type: "String", Optional: false}, {Name: "provider_payment_charge_id", Type: "String", Optional: true}, {Name: "telegram_payment_charge_id", Type: "String", Optional: false}, {Name: "total_amount", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "ReplyKeyboardMarkup", Fields: []FieldInfo{{Name: "force_reply", Type: "Boolean", Optional: true}, {Name: "input_field_placeholder", Type: "String", Optional: true}, {Name: "is_persistent", Type: "Boolean", Optional: true}, {Name: "keyboard", Type: "Array of Array of KeyboardButton", Optional: false}, {Name: "one_time_keyboard", Type: "Boolean", Optional: true}, {Name: "resize_keyboard", Type: "Boolean", Optional: true}, {Name: "selective", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "ReplyKeyboardRemove", Fields: []FieldInfo{{Name: "remove_keyboard", Type: "True", Optional: false}, {Name: "selective", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "ReplyParameters", Fields: []FieldInfo{{Name: "allow_sending_without_reply", Type: "Boolean", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "checklist_task_id", Type: "Integer", Optional: true}, {Name: "ephemeral_message_id", Type: "Integer", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "poll_option_id", Type: "String", Optional: true}, {Name: "quote", Type: "String", Optional: true}, {Name: "quote_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "quote_parse_mode", Type: "String", Optional: true}, {Name: "quote_position", Type: "Integer", Optional: true}, {Name: "quote_rich_texts", Type: "Array of RichText", Optional: true}}, Variants: []string{}},
	{Name: "ResponseParameters", Fields: []FieldInfo{{Name: "migrate_to_chat_id", Type: "Integer", Optional: true}, {Name: "retry_after", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "RevenueWithdrawalState", Fields: []FieldInfo{}, Variants: []string{"RevenueWithdrawalStateFailed", "RevenueWithdrawalStatePending", "RevenueWithdrawalStateSucceeded"}},
	{Name: "RevenueWithdrawalStateFailed", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RevenueWithdrawalStatePending", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RevenueWithdrawalStateSucceeded", Fields: []FieldInfo{{Name: "date", Type: "Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlock", Fields: []FieldInfo{}, Variants: []string{"RichBlockAnchor", "RichBlockAnimation", "RichBlockAudio", "RichBlockBlockQuotation", "RichBlockButtons", "RichBlockCollage", "RichBlockDetails", "RichBlockDivider", "RichBlockDocument", "RichBlockExpandableBlockQuotation", "RichBlockFooter", "RichBlockList", "RichBlockMap", "RichBlockMathematicalExpression", "RichBlockParagraph", "RichBlockPhoto", "RichBlockPreformatted", "RichBlockPullQuotation", "RichBlockSectionHeading", "RichBlockSlideshow", "RichBlockTable", "RichBlockThinking", "RichBlockVideo", "RichBlockVoiceNote"}},
	{Name: "RichBlockAnchor", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockAnimation", Fields: []FieldInfo{{Name: "animation", Type: "Animation", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "has_spoiler", Type: "True", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockAudio", Fields: []FieldInfo{{Name: "audio", Type: "Audio", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockBlockQuotation", Fields: []FieldInfo{{Name: "blocks", Type: "Array of RichBlock", Optional: false}, {Name: "credit", Type: "RichText", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockButtons", Fields: []FieldInfo{{Name: "align", Type: "String", Optional: true}, {Name: "buttons", Type: "Array of RichMessageButton", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockCaption", Fields: []FieldInfo{{Name: "credit", Type: "RichText", Optional: true}, {Name: "text", Type: "RichText", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockCollage", Fields: []FieldInfo{{Name: "blocks", Type: "Array of RichBlock", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockDetails", Fields: []FieldInfo{{Name: "blocks", Type: "Array of RichBlock", Optional: false}, {Name: "is_open", Type: "True", Optional: true}, {Name: "summary", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockDivider", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockDocument", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "document", Type: "Document", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockExpandableBlockQuotation", Fields: []FieldInfo{{Name: "blocks", Type: "Array of RichBlock", Optional: false}, {Name: "credit", Type: "RichText", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockFooter", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockList", Fields: []FieldInfo{{Name: "items", Type: "Array of RichBlockListItem", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockListItem", Fields: []FieldInfo{{Name: "blocks", Type: "Array of RichBlock", Optional: false}, {Name: "has_checkbox", Type: "True", Optional: true}, {Name: "is_checked", Type: "True", Optional: true}, {Name: "label", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: true}, {Name: "value", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "RichBlockMap", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "height", Type: "Integer", Optional: false}, {Name: "location", Type: "Location", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "width", Type: "Integer", Optional: false}, {Name: "zoom", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockMathematicalExpression", Fields: []FieldInfo{{Name: "expression", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockParagraph", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockPhoto", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "has_spoiler", Type: "True", Optional: true}, {Name: "photo", Type: "Array of PhotoSize", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockPreformatted", Fields: []FieldInfo{{Name: "language", Type: "String", Optional: true}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockPullQuotation", Fields: []FieldInfo{{Name: "credit", Type: "RichText", Optional: true}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockSectionHeading", Fields: []FieldInfo{{Name: "size", Type: "Integer", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockSlideshow", Fields: []FieldInfo{{Name: "blocks", Type: "Array of RichBlock", Optional: false}, {Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockTable", Fields: []FieldInfo{{Name: "caption", Type: "RichText", Optional: true}, {Name: "cells", Type: "Array of Array of RichBlockTableCell", Optional: false}, {Name: "is_bordered", Type: "True", Optional: true}, {Name: "is_compact", Type: "True", Optional: true}, {Name: "is_striped", Type: "True", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockTableCell", Fields: []FieldInfo{{Name: "align", Type: "String", Optional: false}, {Name: "colspan", Type: "Integer", Optional: true}, {Name: "is_header", Type: "True", Optional: true}, {Name: "rowspan", Type: "Integer", Optional: true}, {Name: "text", Type: "RichText", Optional: true}, {Name: "valign", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockThinking", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockVideo", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "has_spoiler", Type: "True", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "video", Type: "Video", Optional: false}}, Variants: []string{}},
	{Name: "RichBlockVoiceNote", Fields: []FieldInfo{{Name: "caption", Type: "RichBlockCaption", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "voice_note", Type: "Voice", Optional: false}}, Variants: []string{}},
	{Name: "RichMessage", Fields: []FieldInfo{{Name: "blocks", Type: "Array of RichBlock", Optional: false}, {Name: "is_rtl", Type: "Boolean", Optional: true}}, Variants: []string{}},
	{Name: "RichMessageButton", Fields: []FieldInfo{{Name: "callback_data", Type: "String", Optional: true}, {Name: "copy_text", Type: "CopyTextButton", Optional: true}, {Name: "disabled", Type: "DisabledButton", Optional: true}, {Name: "login_url", Type: "LoginUrl", Optional: true}, {Name: "style", Type: "String", Optional: true}, {Name: "switch_inline_query", Type: "String", Optional: true}, {Name: "switch_inline_query_chosen_chat", Type: "SwitchInlineQueryChosenChat", Optional: true}, {Name: "switch_inline_query_current_chat", Type: "String", Optional: true}, {Name: "text", Type: "RichText", Optional: false}, {Name: "url", Type: "String", Optional: true}, {Name: "web_app", Type: "WebAppInfo", Optional: true}}, Variants: []string{}},
	{Name: "RichText", Fields: []FieldInfo{}, Variants: []string{"RichTextAnchor", "RichTextAnchorLink", "RichTextBankCardNumber", "RichTextBold", "RichTextBotCommand", "RichTextButton", "RichTextCashtag", "RichTextCode", "RichTextCustomEmoji", "RichTextDateTime", "RichTextEmailAddress", "RichTextHashtag", "RichTextItalic", "RichTextMarked", "RichTextMathematicalExpression", "RichTextMention", "RichTextPhoneNumber", "RichTextReference", "RichTextReferenceLink", "RichTextSpoiler", "RichTextStrikethrough", "RichTextSubscript", "RichTextSuperscript", "RichTextTextMention", "RichTextTonAddress", "RichTextUnderline", "RichTextUrl"}},
	{Name: "RichTextAnchor", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextAnchorLink", Fields: []FieldInfo{{Name: "anchor_name", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextBankCardNumber", Fields: []FieldInfo{{Name: "bank_card_number", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextBold", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextBotCommand", Fields: []FieldInfo{{Name: "bot_command", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextButton", Fields: []FieldInfo{{Name: "button", Type: "RichMessageButton", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextCashtag", Fields: []FieldInfo{{Name: "cashtag", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextCode", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextCustomEmoji", Fields: []FieldInfo{{Name: "alternative_text", Type: "String", Optional: false}, {Name: "custom_emoji_id", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextDateTime", Fields: []FieldInfo{{Name: "date_time_format", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "unix_time", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "RichTextEmailAddress", Fields: []FieldInfo{{Name: "email_address", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextHashtag", Fields: []FieldInfo{{Name: "hashtag", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextItalic", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextMarked", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextMathematicalExpression", Fields: []FieldInfo{{Name: "expression", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextMention", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "username", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextPhoneNumber", Fields: []FieldInfo{{Name: "phone_number", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextReference", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextReferenceLink", Fields: []FieldInfo{{Name: "reference_name", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextSpoiler", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextStrikethrough", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextSubscript", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextSuperscript", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextTextMention", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "RichTextTonAddress", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextUnderline", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "RichTextUrl", Fields: []FieldInfo{{Name: "text", Type: "RichText", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "SentGuestMessage", Fields: []FieldInfo{{Name: "inline_message_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "SentWebAppMessage", Fields: []FieldInfo{{Name: "inline_message_id", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "SharedUser", Fields: []FieldInfo{{Name: "first_name", Type: "String", Optional: true}, {Name: "last_name", Type: "String", Optional: true}, {Name: "photo", Type: "Array of PhotoSize", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}, {Name: "username", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "SharedWidgetQuery", Fields: []FieldInfo{{Name: "data", Type: "String", Optional: false}, {Name: "from", Type: "User", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "type", Type: "WidgetQueryType", Optional: false}, {Name: "widget_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ShippingAddress", Fields: []FieldInfo{{Name: "city", Type: "String", Optional: false}, {Name: "country_code", Type: "String", Optional: false}, {Name: "post_code", Type: "String", Optional: false}, {Name: "state", Type: "String", Optional: false}, {Name: "street_line1", Type: "String", Optional: false}, {Name: "street_line2", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ShippingOption", Fields: []FieldInfo{{Name: "id", Type: "String", Optional: false}, {Name: "prices", Type: "Array of LabeledPrice", Optional: false}, {Name: "title", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "ShippingQuery", Fields: []FieldInfo{{Name: "from", Type: "User", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "invoice_payload", Type: "String", Optional: false}, {Name: "shipping_address", Type: "ShippingAddress", Optional: false}}, Variants: []string{}},
	{Name: "StarAmount", Fields: []FieldInfo{{Name: "amount", Type: "Integer", Optional: false}, {Name: "nanostar_amount", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "StarTransaction", Fields: []FieldInfo{{Name: "amount", Type: "Integer", Optional: false}, {Name: "date", Type: "Integer", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "nanostar_amount", Type: "Integer", Optional: true}, {Name: "receiver", Type: "TransactionPartner", Optional: true}, {Name: "source", Type: "TransactionPartner", Optional: true}}, Variants: []string{}},
	{Name: "StarTransactions", Fields: []FieldInfo{{Name: "transactions", Type: "Array of StarTransaction", Optional: false}}, Variants: []string{}},
	{Name: "Sticker", Fields: []FieldInfo{{Name: "custom_emoji_id", Type: "String", Optional: true}, {Name: "emoji", Type: "String", Optional: true}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "height", Type: "Integer", Optional: false}, {Name: "is_animated", Type: "Boolean", Optional: false}, {Name: "is_video", Type: "Boolean", Optional: false}, {Name: "mask_position", Type: "MaskPosition", Optional: true}, {Name: "needs_repainting", Type: "True", Optional: true}, {Name: "premium_animation", Type: "File", Optional: true}, {Name: "set_name", Type: "String", Optional: true}, {Name: "thumbnail", Type: "PhotoSize", Optional: true}, {Name: "type", Type: "String", Optional: false}, {Name: "width", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "StickerSet", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "sticker_type", Type: "String", Optional: false}, {Name: "stickers", Type: "Array of Sticker", Optional: false}, {Name: "thumbnail", Type: "PhotoSize", Optional: true}, {Name: "title", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "Story", Fields: []FieldInfo{{Name: "chat", Type: "Chat", Optional: false}, {Name: "id", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "StoryArea", Fields: []FieldInfo{{Name: "position", Type: "AreaPosition", Optional: false}, {Name: "type", Type: "StoryAreaType", Optional: false}}, Variants: []string{}},
	{Name: "StoryAreaType", Fields: []FieldInfo{}, Variants: []string{"StoryAreaTypeLink", "StoryAreaTypeLocation", "StoryAreaTypeSuggestedReaction", "StoryAreaTypeUniqueGift", "StoryAreaTypeWeather"}},
	{Name: "StoryAreaTypeLink", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}, {Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "StoryAreaTypeLocation", Fields: []FieldInfo{{Name: "address", Type: "LocationAddress", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "StoryAreaTypeSuggestedReaction", Fields: []FieldInfo{{Name: "is_dark", Type: "Boolean", Optional: true}, {Name: "is_flipped", Type: "Boolean", Optional: true}, {Name: "reaction_type", Type: "ReactionType", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "StoryAreaTypeUniqueGift", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "StoryAreaTypeWeather", Fields: []FieldInfo{{Name: "background_color", Type: "Integer", Optional: false}, {Name: "emoji", Type: "String", Optional: false}, {Name: "temperature", Type: "Float", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "SuccessfulPayment", Fields: []FieldInfo{{Name: "currency", Type: "String", Optional: false}, {Name: "invoice_payload", Type: "String", Optional: false}, {Name: "is_first_recurring", Type: "True", Optional: true}, {Name: "is_recurring", Type: "True", Optional: true}, {Name: "order_info", Type: "OrderInfo", Optional: true}, {Name: "provider_payment_charge_id", Type: "String", Optional: false}, {Name: "shipping_option_id", Type: "String", Optional: true}, {Name: "subscription_expiration_date", Type: "Integer", Optional: true}, {Name: "telegram_payment_charge_id", Type: "String", Optional: false}, {Name: "total_amount", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "SuggestedPostApprovalFailed", Fields: []FieldInfo{{Name: "price", Type: "SuggestedPostPrice", Optional: false}, {Name: "suggested_post_message", Type: "Message", Optional: true}}, Variants: []string{}},
	{Name: "SuggestedPostApproved", Fields: []FieldInfo{{Name: "price", Type: "SuggestedPostPrice", Optional: true}, {Name: "send_date", Type: "Integer", Optional: false}, {Name: "suggested_post_message", Type: "Message", Optional: true}}, Variants: []string{}},
	{Name: "SuggestedPostDeclined", Fields: []FieldInfo{{Name: "comment", Type: "String", Optional: true}, {Name: "suggested_post_message", Type: "Message", Optional: true}}, Variants: []string{}},
	{Name: "SuggestedPostInfo", Fields: []FieldInfo{{Name: "price", Type: "SuggestedPostPrice", Optional: true}, {Name: "send_date", Type: "Integer", Optional: true}, {Name: "state", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "SuggestedPostPaid", Fields: []FieldInfo{{Name: "amount", Type: "Integer", Optional: true}, {Name: "currency", Type: "String", Optional: false}, {Name: "star_amount", Type: "StarAmount", Optional: true}, {Name: "suggested_post_message", Type: "Message", Optional: true}}, Variants: []string{}},
	{Name: "SuggestedPostParameters", Fields: []FieldInfo{{Name: "price", Type: "SuggestedPostPrice", Optional: true}, {Name: "send_date", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "SuggestedPostPrice", Fields: []FieldInfo{{Name: "amount", Type: "Integer", Optional: false}, {Name: "currency", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "SuggestedPostRefunded", Fields: []FieldInfo{{Name: "reason", Type: "String", Optional: false}, {Name: "suggested_post_message", Type: "Message", Optional: true}}, Variants: []string{}},
	{Name: "SwitchInlineQueryChosenChat", Fields: []FieldInfo{{Name: "allow_bot_chats", Type: "Boolean", Optional: true}, {Name: "allow_channel_chats", Type: "Boolean", Optional: true}, {Name: "allow_group_chats", Type: "Boolean", Optional: true}, {Name: "allow_user_chats", Type: "Boolean", Optional: true}, {Name: "query", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "TextQuote", Fields: []FieldInfo{{Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "is_manual", Type: "True", Optional: true}, {Name: "position", Type: "Integer", Optional: false}, {Name: "rich_texts", Type: "Array of RichText", Optional: true}, {Name: "text", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TonNft", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "attributes", Type: "Array of TonNftAttribute", Optional: true}, {Name: "collection_address", Type: "String", Optional: true}, {Name: "description", Type: "String", Optional: false}, {Name: "gift", Type: "UniqueGift", Optional: true}, {Name: "index", Type: "String", Optional: false}, {Name: "name", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TonNftAttribute", Fields: []FieldInfo{{Name: "trait_type", Type: "String", Optional: false}, {Name: "value", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TonWalletCard", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "amount", Type: "String", Optional: false}, {Name: "background_nft_address", Type: "String", Optional: true}, {Name: "stickers", Type: "Array of TonWalletCardSticker", Optional: false}}, Variants: []string{}},
	{Name: "TonWalletCardSticker", Fields: []FieldInfo{{Name: "nft", Type: "TonNft", Optional: false}, {Name: "position", Type: "AreaPosition", Optional: false}}, Variants: []string{}},
	{Name: "TonWalletTransfer", Fields: []FieldInfo{{Name: "amount", Type: "String", Optional: false}, {Name: "comment", Type: "String", Optional: true}, {Name: "peer_address", Type: "String", Optional: false}, {Name: "transaction_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TransactionPartner", Fields: []FieldInfo{}, Variants: []string{"TransactionPartnerAffiliateProgram", "TransactionPartnerChat", "TransactionPartnerFragment", "TransactionPartnerOther", "TransactionPartnerTelegramAds", "TransactionPartnerTelegramApi", "TransactionPartnerUser"}},
	{Name: "TransactionPartnerAffiliateProgram", Fields: []FieldInfo{{Name: "commission_per_mille", Type: "Integer", Optional: false}, {Name: "sponsor_user", Type: "User", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TransactionPartnerChat", Fields: []FieldInfo{{Name: "chat", Type: "Chat", Optional: false}, {Name: "gift", Type: "Gift", Optional: true}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TransactionPartnerFragment", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}, {Name: "withdrawal_state", Type: "RevenueWithdrawalState", Optional: true}}, Variants: []string{}},
	{Name: "TransactionPartnerOther", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TransactionPartnerTelegramAds", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TransactionPartnerTelegramApi", Fields: []FieldInfo{{Name: "request_count", Type: "Integer", Optional: false}, {Name: "type", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "TransactionPartnerUser", Fields: []FieldInfo{{Name: "affiliate", Type: "AffiliateInfo", Optional: true}, {Name: "gift", Type: "Gift", Optional: true}, {Name: "invoice_payload", Type: "String", Optional: true}, {Name: "paid_media", Type: "Array of PaidMedia", Optional: true}, {Name: "paid_media_payload", Type: "String", Optional: true}, {Name: "premium_subscription_duration", Type: "Integer", Optional: true}, {Name: "subscription_period", Type: "Integer", Optional: true}, {Name: "transaction_type", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "user", Type: "User", Optional: false}}, Variants: []string{}},
	{Name: "UniqueGift", Fields: []FieldInfo{{Name: "backdrop", Type: "UniqueGiftBackdrop", Optional: false}, {Name: "base_name", Type: "String", Optional: false}, {Name: "colors", Type: "UniqueGiftColors", Optional: true}, {Name: "gift_id", Type: "String", Optional: false}, {Name: "is_burned", Type: "True", Optional: true}, {Name: "is_from_blockchain", Type: "True", Optional: true}, {Name: "is_premium", Type: "True", Optional: true}, {Name: "model", Type: "UniqueGiftModel", Optional: false}, {Name: "name", Type: "String", Optional: false}, {Name: "number", Type: "Integer", Optional: false}, {Name: "publisher_chat", Type: "Chat", Optional: true}, {Name: "symbol", Type: "UniqueGiftSymbol", Optional: false}}, Variants: []string{}},
	{Name: "UniqueGiftBackdrop", Fields: []FieldInfo{{Name: "colors", Type: "UniqueGiftBackdropColors", Optional: false}, {Name: "name", Type: "String", Optional: false}, {Name: "rarity_per_mille", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "UniqueGiftBackdropColors", Fields: []FieldInfo{{Name: "center_color", Type: "Integer", Optional: false}, {Name: "edge_color", Type: "Integer", Optional: false}, {Name: "symbol_color", Type: "Integer", Optional: false}, {Name: "text_color", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "UniqueGiftColors", Fields: []FieldInfo{{Name: "dark_theme_main_color", Type: "Integer", Optional: false}, {Name: "dark_theme_other_colors", Type: "Array of Integer", Optional: false}, {Name: "light_theme_main_color", Type: "Integer", Optional: false}, {Name: "light_theme_other_colors", Type: "Array of Integer", Optional: false}, {Name: "model_custom_emoji_id", Type: "String", Optional: false}, {Name: "symbol_custom_emoji_id", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "UniqueGiftInfo", Fields: []FieldInfo{{Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "gift", Type: "UniqueGift", Optional: false}, {Name: "is_private", Type: "True", Optional: true}, {Name: "last_resale_amount", Type: "Integer", Optional: true}, {Name: "last_resale_currency", Type: "String", Optional: true}, {Name: "next_transfer_date", Type: "Integer", Optional: true}, {Name: "origin", Type: "String", Optional: false}, {Name: "owned_gift_id", Type: "String", Optional: true}, {Name: "text", Type: "String", Optional: true}, {Name: "transfer_star_count", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "UniqueGiftModel", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "rarity", Type: "String", Optional: true}, {Name: "rarity_per_mille", Type: "Integer", Optional: false}, {Name: "sticker", Type: "Sticker", Optional: false}}, Variants: []string{}},
	{Name: "UniqueGiftSymbol", Fields: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "rarity_per_mille", Type: "Integer", Optional: false}, {Name: "sticker", Type: "Sticker", Optional: false}}, Variants: []string{}},
	{Name: "Update", Fields: []FieldInfo{{Name: "business_connection", Type: "BusinessConnection", Optional: true}, {Name: "business_message", Type: "Message", Optional: true}, {Name: "callback_query", Type: "CallbackQuery", Optional: true}, {Name: "channel_post", Type: "Message", Optional: true}, {Name: "chat_boost", Type: "ChatBoostUpdated", Optional: true}, {Name: "chat_join_request", Type: "ChatJoinRequest", Optional: true}, {Name: "chat_member", Type: "ChatMemberUpdated", Optional: true}, {Name: "chosen_inline_result", Type: "ChosenInlineResult", Optional: true}, {Name: "deleted_business_messages", Type: "BusinessMessagesDeleted", Optional: true}, {Name: "edited_business_message", Type: "Message", Optional: true}, {Name: "edited_channel_post", Type: "Message", Optional: true}, {Name: "edited_message", Type: "Message", Optional: true}, {Name: "guest_message", Type: "Message", Optional: true}, {Name: "inline_query", Type: "InlineQuery", Optional: true}, {Name: "managed_bot", Type: "ManagedBotUpdated", Optional: true}, {Name: "message", Type: "Message", Optional: true}, {Name: "message_reaction", Type: "MessageReactionUpdated", Optional: true}, {Name: "message_reaction_count", Type: "MessageReactionCountUpdated", Optional: true}, {Name: "my_chat_member", Type: "ChatMemberUpdated", Optional: true}, {Name: "poll", Type: "Poll", Optional: true}, {Name: "poll_answer", Type: "PollAnswer", Optional: true}, {Name: "pre_checkout_query", Type: "PreCheckoutQuery", Optional: true}, {Name: "purchased_paid_media", Type: "PaidMediaPurchased", Optional: true}, {Name: "removed_chat_boost", Type: "ChatBoostRemoved", Optional: true}, {Name: "shared_widget_query", Type: "SharedWidgetQuery", Optional: true}, {Name: "shipping_query", Type: "ShippingQuery", Optional: true}, {Name: "stopped_message_generation", Type: "MessageGenerationStopped", Optional: true}, {Name: "subscription", Type: "BotSubscriptionUpdated", Optional: true}, {Name: "update_id", Type: "Integer", Optional: false}, {Name: "widget_query", Type: "WidgetQuery", Optional: true}}, Variants: []string{}},
	{Name: "User", Fields: []FieldInfo{{Name: "added_to_attachment_menu", Type: "True", Optional: true}, {Name: "first_name", Type: "String", Optional: false}, {Name: "id", Type: "Integer", Optional: false}, {Name: "is_bot", Type: "Boolean", Optional: false}, {Name: "is_premium", Type: "True", Optional: true}, {Name: "language_code", Type: "String", Optional: true}, {Name: "last_name", Type: "String", Optional: true}, {Name: "username", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "UserChatBoosts", Fields: []FieldInfo{{Name: "boosts", Type: "Array of ChatBoost", Optional: false}}, Variants: []string{}},
	{Name: "UserProfileAudios", Fields: []FieldInfo{{Name: "audios", Type: "Array of Audio", Optional: false}, {Name: "total_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "UserProfilePhotos", Fields: []FieldInfo{{Name: "photos", Type: "Array of Array of PhotoSize", Optional: false}, {Name: "total_count", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "UserRating", Fields: []FieldInfo{{Name: "current_level_rating", Type: "Integer", Optional: false}, {Name: "level", Type: "Integer", Optional: false}, {Name: "next_level_rating", Type: "Integer", Optional: true}, {Name: "rating", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "UsersShared", Fields: []FieldInfo{{Name: "request_id", Type: "Integer", Optional: false}, {Name: "users", Type: "Array of SharedUser", Optional: false}}, Variants: []string{}},
	{Name: "Venue", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "foursquare_id", Type: "String", Optional: true}, {Name: "foursquare_type", Type: "String", Optional: true}, {Name: "google_place_id", Type: "String", Optional: true}, {Name: "google_place_type", Type: "String", Optional: true}, {Name: "location", Type: "Location", Optional: false}, {Name: "title", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "Video", Fields: []FieldInfo{{Name: "cover", Type: "Array of PhotoSize", Optional: true}, {Name: "duration", Type: "Integer", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_name", Type: "String", Optional: true}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "height", Type: "Integer", Optional: false}, {Name: "mime_type", Type: "String", Optional: true}, {Name: "qualities", Type: "Array of VideoQuality", Optional: true}, {Name: "start_timestamp", Type: "Integer", Optional: true}, {Name: "thumbnail", Type: "PhotoSize", Optional: true}, {Name: "width", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "VideoChatEnded", Fields: []FieldInfo{{Name: "duration", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "VideoChatParticipantsInvited", Fields: []FieldInfo{{Name: "users", Type: "Array of User", Optional: false}}, Variants: []string{}},
	{Name: "VideoChatScheduled", Fields: []FieldInfo{{Name: "start_date", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "VideoChatStarted", Fields: []FieldInfo{}, Variants: []string{}},
	{Name: "VideoNote", Fields: []FieldInfo{{Name: "duration", Type: "Integer", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "length", Type: "Integer", Optional: false}, {Name: "thumbnail", Type: "PhotoSize", Optional: true}}, Variants: []string{}},
	{Name: "VideoQuality", Fields: []FieldInfo{{Name: "codec", Type: "String", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "height", Type: "Integer", Optional: false}, {Name: "width", Type: "Integer", Optional: false}}, Variants: []string{}},
	{Name: "Voice", Fields: []FieldInfo{{Name: "duration", Type: "Integer", Optional: false}, {Name: "file_id", Type: "String", Optional: false}, {Name: "file_size", Type: "Integer", Optional: true}, {Name: "file_unique_id", Type: "String", Optional: false}, {Name: "mime_type", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "WebAppData", Fields: []FieldInfo{{Name: "button_text", Type: "String", Optional: false}, {Name: "data", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "WebAppInfo", Fields: []FieldInfo{{Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "WebhookInfo", Fields: []FieldInfo{{Name: "allowed_updates", Type: "Array of String", Optional: true}, {Name: "has_custom_certificate", Type: "Boolean", Optional: false}, {Name: "ip_address", Type: "String", Optional: true}, {Name: "last_error_date", Type: "Integer", Optional: true}, {Name: "last_error_message", Type: "String", Optional: true}, {Name: "last_synchronization_error_date", Type: "Integer", Optional: true}, {Name: "max_connections", Type: "Integer", Optional: true}, {Name: "pending_update_count", Type: "Integer", Optional: false}, {Name: "url", Type: "String", Optional: false}}, Variants: []string{}},
	{Name: "Widget", Fields: []FieldInfo{{Name: "chat_data", Type: "String", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "html", Type: "String", Optional: false}, {Name: "id", Type: "String", Optional: true}, {Name: "public_data", Type: "String", Optional: true}, {Name: "width", Type: "Integer", Optional: true}}, Variants: []string{}},
	{Name: "WidgetQuery", Fields: []FieldInfo{{Name: "chat", Type: "Chat", Optional: true}, {Name: "chat_instance", Type: "String", Optional: false}, {Name: "chat_type", Type: "String", Optional: true}, {Name: "data", Type: "String", Optional: false}, {Name: "from", Type: "User", Optional: false}, {Name: "id", Type: "String", Optional: false}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "type", Type: "WidgetQueryType", Optional: false}, {Name: "widget_id", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "WidgetQueryType", Fields: []FieldInfo{}, Variants: []string{"WidgetQueryTypeData", "WidgetQueryTypeSentTransaction", "WidgetQueryTypeSignData"}},
	{Name: "WidgetQueryTypeData", Fields: []FieldInfo{{Name: "type", Type: "String", Optional: false}, {Name: "wallet_card", Type: "TonWalletCard", Optional: true}}, Variants: []string{}},
	{Name: "WidgetQueryTypeSentTransaction", Fields: []FieldInfo{{Name: "msg_hash", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "wallet", Type: "WidgetQueryWallet", Optional: false}}, Variants: []string{}},
	{Name: "WidgetQueryTypeSignData", Fields: []FieldInfo{{Name: "sign_data", Type: "String", Optional: false}, {Name: "type", Type: "String", Optional: false}, {Name: "wallet", Type: "WidgetQueryWallet", Optional: false}}, Variants: []string{}},
	{Name: "WidgetQueryWallet", Fields: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "amount", Type: "String", Optional: false}, {Name: "public_key", Type: "String", Optional: true}, {Name: "state_init", Type: "String", Optional: true}}, Variants: []string{}},
	{Name: "WriteAccessAllowed", Fields: []FieldInfo{{Name: "from_attachment_menu", Type: "Boolean", Optional: true}, {Name: "from_request", Type: "Boolean", Optional: true}, {Name: "inviter", Type: "User", Optional: true}, {Name: "web_app_name", Type: "String", Optional: true}}, Variants: []string{}},
}

var generatedMethods = []MethodInfo{
	{Name: "addStickerToSet", Parameters: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "sticker", Type: "InputSticker", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "answerCallbackQuery", Parameters: []FieldInfo{{Name: "cache_time", Type: "Integer", Optional: true}, {Name: "callback_query_id", Type: "String", Optional: false}, {Name: "show_alert", Type: "Boolean", Optional: true}, {Name: "text", Type: "String", Optional: true}, {Name: "url", Type: "String", Optional: true}}},
	{Name: "answerChatJoinRequestQuery", Parameters: []FieldInfo{{Name: "chat_join_request_query_id", Type: "String", Optional: false}, {Name: "result", Type: "String", Optional: false}}},
	{Name: "answerGuestQuery", Parameters: []FieldInfo{{Name: "guest_query_id", Type: "String", Optional: false}, {Name: "result", Type: "InlineQueryResult", Optional: false}}},
	{Name: "answerInlineQuery", Parameters: []FieldInfo{{Name: "button", Type: "InlineQueryResultsButton", Optional: true}, {Name: "cache_time", Type: "Integer", Optional: true}, {Name: "inline_query_id", Type: "String", Optional: false}, {Name: "is_personal", Type: "Boolean", Optional: true}, {Name: "next_offset", Type: "String", Optional: true}, {Name: "results", Type: "Array of InlineQueryResult", Optional: false}}},
	{Name: "answerPreCheckoutQuery", Parameters: []FieldInfo{{Name: "error_message", Type: "String", Optional: true}, {Name: "ok", Type: "Boolean", Optional: false}, {Name: "pre_checkout_query_id", Type: "String", Optional: false}}},
	{Name: "answerShippingQuery", Parameters: []FieldInfo{{Name: "error_message", Type: "String", Optional: true}, {Name: "ok", Type: "Boolean", Optional: false}, {Name: "shipping_options", Type: "Array of ShippingOption", Optional: true}, {Name: "shipping_query_id", Type: "String", Optional: false}}},
	{Name: "answerWebAppQuery", Parameters: []FieldInfo{{Name: "result", Type: "InlineQueryResult", Optional: false}, {Name: "web_app_query_id", Type: "String", Optional: false}}},
	{Name: "answerWidgetQuery", Parameters: []FieldInfo{{Name: "data", Type: "String", Optional: true}, {Name: "widget_query_id", Type: "String", Optional: false}}},
	{Name: "approveChatJoinRequest", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "approveSuggestedPost", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "send_date", Type: "Integer", Optional: true}}},
	{Name: "banChatMember", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "revoke_messages", Type: "Boolean", Optional: true}, {Name: "until_date", Type: "Integer", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "banChatSenderChat", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "sender_chat_id", Type: "Integer", Optional: false}}},
	{Name: "close", Parameters: []FieldInfo{}},
	{Name: "closeForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: false}}},
	{Name: "closeGeneralForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "convertGiftToStars", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "owned_gift_id", Type: "String", Optional: false}}},
	{Name: "copyMessage", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "from_chat_id", Type: "Integer or String", Optional: false}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "video_start_timestamp", Type: "Integer", Optional: true}}},
	{Name: "copyMessages", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "from_chat_id", Type: "Integer or String", Optional: false}, {Name: "message_ids", Type: "Array of Integer", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "remove_caption", Type: "Boolean", Optional: true}}},
	{Name: "createChatInviteLink", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "creates_join_request", Type: "Boolean", Optional: true}, {Name: "expire_date", Type: "Integer", Optional: true}, {Name: "member_limit", Type: "Integer", Optional: true}, {Name: "name", Type: "String", Optional: true}}},
	{Name: "createChatSubscriptionInviteLink", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "name", Type: "String", Optional: true}, {Name: "subscription_period", Type: "Integer", Optional: false}, {Name: "subscription_price", Type: "Integer", Optional: false}}},
	{Name: "createForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "icon_color", Type: "Integer", Optional: true}, {Name: "icon_custom_emoji_id", Type: "String", Optional: true}, {Name: "name", Type: "String", Optional: false}}},
	{Name: "createInvoiceLink", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "currency", Type: "String", Optional: false}, {Name: "description", Type: "String", Optional: false}, {Name: "is_flexible", Type: "Boolean", Optional: true}, {Name: "max_tip_amount", Type: "Integer", Optional: true}, {Name: "need_email", Type: "Boolean", Optional: true}, {Name: "need_name", Type: "Boolean", Optional: true}, {Name: "need_phone_number", Type: "Boolean", Optional: true}, {Name: "need_shipping_address", Type: "Boolean", Optional: true}, {Name: "payload", Type: "String", Optional: false}, {Name: "photo_height", Type: "Integer", Optional: true}, {Name: "photo_size", Type: "Integer", Optional: true}, {Name: "photo_url", Type: "String", Optional: true}, {Name: "photo_width", Type: "Integer", Optional: true}, {Name: "prices", Type: "Array of LabeledPrice", Optional: false}, {Name: "provider_data", Type: "String", Optional: true}, {Name: "provider_token", Type: "String", Optional: true}, {Name: "send_email_to_provider", Type: "Boolean", Optional: true}, {Name: "send_phone_number_to_provider", Type: "Boolean", Optional: true}, {Name: "subscription_period", Type: "Integer", Optional: true}, {Name: "suggested_tip_amounts", Type: "Array of Integer", Optional: true}, {Name: "title", Type: "String", Optional: false}}},
	{Name: "createNewStickerSet", Parameters: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "needs_repainting", Type: "Boolean", Optional: true}, {Name: "sticker_type", Type: "String", Optional: true}, {Name: "stickers", Type: "Array of InputSticker", Optional: false}, {Name: "title", Type: "String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "declineChatJoinRequest", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "declineSuggestedPost", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer", Optional: false}, {Name: "comment", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: false}}},
	{Name: "deleteAllMessageReactions", Parameters: []FieldInfo{{Name: "actor_chat_id", Type: "Integer", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: true}}},
	{Name: "deleteBusinessAccountGift", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "owned_gift_id", Type: "String", Optional: false}}},
	{Name: "deleteBusinessMessages", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "message_ids", Type: "Array of Integer", Optional: false}}},
	{Name: "deleteChatPhoto", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "deleteChatStickerSet", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "deleteEphemeralMessage", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "ephemeral_message_id", Type: "Integer", Optional: false}, {Name: "receiver_user_id", Type: "Integer", Optional: false}}},
	{Name: "deleteForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: false}}},
	{Name: "deleteMessage", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}}},
	{Name: "deleteMessageReaction", Parameters: []FieldInfo{{Name: "actor_chat_id", Type: "Integer", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "user_id", Type: "Integer", Optional: true}}},
	{Name: "deleteMessages", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_ids", Type: "Array of Integer", Optional: false}}},
	{Name: "deleteMyCommands", Parameters: []FieldInfo{{Name: "language_code", Type: "String", Optional: true}, {Name: "scope", Type: "BotCommandScope", Optional: true}}},
	{Name: "deleteStickerFromSet", Parameters: []FieldInfo{{Name: "sticker", Type: "String", Optional: false}}},
	{Name: "deleteStickerSet", Parameters: []FieldInfo{{Name: "name", Type: "String", Optional: false}}},
	{Name: "deleteStory", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "story_id", Type: "Integer", Optional: false}}},
	{Name: "deleteWebhook", Parameters: []FieldInfo{{Name: "drop_pending_updates", Type: "Boolean", Optional: true}}},
	{Name: "editChatInviteLink", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "creates_join_request", Type: "Boolean", Optional: true}, {Name: "expire_date", Type: "Integer", Optional: true}, {Name: "invite_link", Type: "String", Optional: false}, {Name: "member_limit", Type: "Integer", Optional: true}, {Name: "name", Type: "String", Optional: true}}},
	{Name: "editChatSubscriptionInviteLink", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "invite_link", Type: "String", Optional: false}, {Name: "name", Type: "String", Optional: true}}},
	{Name: "editEphemeralMessageCaption", Parameters: []FieldInfo{{Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "ephemeral_message_id", Type: "Integer", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "receiver_user_id", Type: "Integer", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}}},
	{Name: "editEphemeralMessageMedia", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "ephemeral_message_id", Type: "Integer", Optional: false}, {Name: "media", Type: "InputMedia", Optional: false}, {Name: "receiver_user_id", Type: "Integer", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "editEphemeralMessageReplyMarkup", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "ephemeral_message_id", Type: "Integer", Optional: false}, {Name: "receiver_user_id", Type: "Integer", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "editEphemeralMessageText", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "ephemeral_message_id", Type: "Integer", Optional: false}, {Name: "link_preview_options", Type: "LinkPreviewOptions", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "receiver_user_id", Type: "Integer", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "rich_message", Type: "InputRichMessage", Optional: true}, {Name: "text", Type: "String", Optional: true}}},
	{Name: "editForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "icon_custom_emoji_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: false}, {Name: "name", Type: "String", Optional: true}}},
	{Name: "editGeneralForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "name", Type: "String", Optional: false}}},
	{Name: "editMessageCaption", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}}},
	{Name: "editMessageChecklist", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "checklist", Type: "InputChecklist", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "editMessageLiveLocation", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "heading", Type: "Integer", Optional: true}, {Name: "horizontal_accuracy", Type: "Float", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "live_period", Type: "Integer", Optional: true}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "proximity_alert_radius", Type: "Integer", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "editMessageMedia", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "media", Type: "InputMedia", Optional: false}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "editMessageReplyMarkup", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "editMessageText", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "link_preview_options", Type: "LinkPreviewOptions", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "rich_message", Type: "InputRichMessage", Optional: true}, {Name: "text", Type: "String", Optional: true}}},
	{Name: "editMessageWidgetData", Parameters: []FieldInfo{{Name: "chat_data", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "public_data", Type: "String", Optional: true}}},
	{Name: "editSharedWidgetData", Parameters: []FieldInfo{{Name: "cache_time", Type: "Integer", Optional: true}, {Name: "public_data", Type: "String", Optional: false}, {Name: "widget_id", Type: "String", Optional: false}}},
	{Name: "editStory", Parameters: []FieldInfo{{Name: "areas", Type: "Array of StoryArea", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: false}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "content", Type: "InputStoryContent", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "story_id", Type: "Integer", Optional: false}}},
	{Name: "editUserStarSubscription", Parameters: []FieldInfo{{Name: "is_canceled", Type: "Boolean", Optional: false}, {Name: "telegram_payment_charge_id", Type: "String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "exportChatInviteLink", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "forwardMessage", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "from_chat_id", Type: "Integer or String", Optional: false}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "video_start_timestamp", Type: "Integer", Optional: true}}},
	{Name: "forwardMessages", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "from_chat_id", Type: "Integer or String", Optional: false}, {Name: "message_ids", Type: "Array of Integer", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}}},
	{Name: "getAvailableGifts", Parameters: []FieldInfo{}},
	{Name: "getBusinessAccountGifts", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "exclude_from_blockchain", Type: "Boolean", Optional: true}, {Name: "exclude_limited_non_upgradable", Type: "Boolean", Optional: true}, {Name: "exclude_limited_upgradable", Type: "Boolean", Optional: true}, {Name: "exclude_saved", Type: "Boolean", Optional: true}, {Name: "exclude_unique", Type: "Boolean", Optional: true}, {Name: "exclude_unlimited", Type: "Boolean", Optional: true}, {Name: "exclude_unsaved", Type: "Boolean", Optional: true}, {Name: "limit", Type: "Integer", Optional: true}, {Name: "offset", Type: "String", Optional: true}, {Name: "sort_by_price", Type: "Boolean", Optional: true}}},
	{Name: "getBusinessAccountStarBalance", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}}},
	{Name: "getBusinessConnection", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}}},
	{Name: "getChat", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "getChatAdministrators", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "return_bots", Type: "Boolean", Optional: true}}},
	{Name: "getChatGifts", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "exclude_from_blockchain", Type: "Boolean", Optional: true}, {Name: "exclude_limited_non_upgradable", Type: "Boolean", Optional: true}, {Name: "exclude_limited_upgradable", Type: "Boolean", Optional: true}, {Name: "exclude_saved", Type: "Boolean", Optional: true}, {Name: "exclude_unique", Type: "Boolean", Optional: true}, {Name: "exclude_unlimited", Type: "Boolean", Optional: true}, {Name: "exclude_unsaved", Type: "Boolean", Optional: true}, {Name: "limit", Type: "Integer", Optional: true}, {Name: "offset", Type: "String", Optional: true}, {Name: "sort_by_price", Type: "Boolean", Optional: true}}},
	{Name: "getChatMember", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getChatMemberCount", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "getChatMenuButton", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer", Optional: true}}},
	{Name: "getChatShareThemeBackdrops", Parameters: []FieldInfo{}},
	{Name: "getCustomEmojiStickers", Parameters: []FieldInfo{{Name: "custom_emoji_ids", Type: "Array of String", Optional: false}}},
	{Name: "getFile", Parameters: []FieldInfo{{Name: "file_id", Type: "String", Optional: false}}},
	{Name: "getForumTopicIconStickers", Parameters: []FieldInfo{}},
	{Name: "getGameHighScores", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getManagedBotAccessSettings", Parameters: []FieldInfo{{Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getManagedBotToken", Parameters: []FieldInfo{{Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getMe", Parameters: []FieldInfo{}},
	{Name: "getMyCommands", Parameters: []FieldInfo{{Name: "language_code", Type: "String", Optional: true}, {Name: "scope", Type: "BotCommandScope", Optional: true}}},
	{Name: "getMyDefaultAdministratorRights", Parameters: []FieldInfo{{Name: "for_channels", Type: "Boolean", Optional: true}}},
	{Name: "getMyDescription", Parameters: []FieldInfo{{Name: "language_code", Type: "String", Optional: true}}},
	{Name: "getMyName", Parameters: []FieldInfo{{Name: "language_code", Type: "String", Optional: true}}},
	{Name: "getMyShortDescription", Parameters: []FieldInfo{{Name: "language_code", Type: "String", Optional: true}}},
	{Name: "getMyStarBalance", Parameters: []FieldInfo{}},
	{Name: "getStarTransactions", Parameters: []FieldInfo{{Name: "limit", Type: "Integer", Optional: true}, {Name: "offset", Type: "Integer", Optional: true}}},
	{Name: "getStickerSet", Parameters: []FieldInfo{{Name: "name", Type: "String", Optional: false}}},
	{Name: "getUniqueGift", Parameters: []FieldInfo{{Name: "name", Type: "String", Optional: false}}},
	{Name: "getUpdates", Parameters: []FieldInfo{{Name: "allowed_updates", Type: "Array of String", Optional: true}, {Name: "limit", Type: "Integer", Optional: true}, {Name: "offset", Type: "Integer", Optional: true}, {Name: "timeout", Type: "Integer", Optional: true}}},
	{Name: "getUserChatBoosts", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getUserGifts", Parameters: []FieldInfo{{Name: "exclude_from_blockchain", Type: "Boolean", Optional: true}, {Name: "exclude_limited_non_upgradable", Type: "Boolean", Optional: true}, {Name: "exclude_limited_upgradable", Type: "Boolean", Optional: true}, {Name: "exclude_unique", Type: "Boolean", Optional: true}, {Name: "exclude_unlimited", Type: "Boolean", Optional: true}, {Name: "limit", Type: "Integer", Optional: true}, {Name: "offset", Type: "String", Optional: true}, {Name: "sort_by_price", Type: "Boolean", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getUserPersonalChatMessages", Parameters: []FieldInfo{{Name: "limit", Type: "Integer", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getUserProfileAudios", Parameters: []FieldInfo{{Name: "limit", Type: "Integer", Optional: true}, {Name: "offset", Type: "Integer", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getUserProfilePhotos", Parameters: []FieldInfo{{Name: "limit", Type: "Integer", Optional: true}, {Name: "offset", Type: "Integer", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "getWebhookInfo", Parameters: []FieldInfo{}},
	{Name: "giftPremiumSubscription", Parameters: []FieldInfo{{Name: "month_count", Type: "Integer", Optional: false}, {Name: "star_count", Type: "Integer", Optional: false}, {Name: "text", Type: "String", Optional: true}, {Name: "text_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "text_parse_mode", Type: "String", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "hideGeneralForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "leaveChat", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "logOut", Parameters: []FieldInfo{}},
	{Name: "pinChatMessage", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "message_id", Type: "Integer", Optional: false}}},
	{Name: "postStory", Parameters: []FieldInfo{{Name: "active_period", Type: "Integer", Optional: false}, {Name: "areas", Type: "Array of StoryArea", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: false}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "content", Type: "InputStoryContent", Optional: false}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "post_to_chat_page", Type: "Boolean", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}}},
	{Name: "promoteChatMember", Parameters: []FieldInfo{{Name: "can_change_info", Type: "Boolean", Optional: true}, {Name: "can_delete_messages", Type: "Boolean", Optional: true}, {Name: "can_delete_stories", Type: "Boolean", Optional: true}, {Name: "can_edit_messages", Type: "Boolean", Optional: true}, {Name: "can_edit_stories", Type: "Boolean", Optional: true}, {Name: "can_invite_users", Type: "Boolean", Optional: true}, {Name: "can_manage_chat", Type: "Boolean", Optional: true}, {Name: "can_manage_direct_messages", Type: "Boolean", Optional: true}, {Name: "can_manage_tags", Type: "Boolean", Optional: true}, {Name: "can_manage_topics", Type: "Boolean", Optional: true}, {Name: "can_manage_video_chats", Type: "Boolean", Optional: true}, {Name: "can_pin_messages", Type: "Boolean", Optional: true}, {Name: "can_post_messages", Type: "Boolean", Optional: true}, {Name: "can_post_stories", Type: "Boolean", Optional: true}, {Name: "can_promote_members", Type: "Boolean", Optional: true}, {Name: "can_restrict_members", Type: "Boolean", Optional: true}, {Name: "can_send_welcome_messages", Type: "Boolean", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "is_anonymous", Type: "Boolean", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "readBusinessMessage", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "chat_id", Type: "Integer", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}}},
	{Name: "refundStarPayment", Parameters: []FieldInfo{{Name: "telegram_payment_charge_id", Type: "String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "removeBusinessAccountProfilePhoto", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "is_public", Type: "Boolean", Optional: true}}},
	{Name: "removeChatVerification", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "removeMyProfilePhoto", Parameters: []FieldInfo{}},
	{Name: "removeUserVerification", Parameters: []FieldInfo{{Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "reopenForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: false}}},
	{Name: "reopenGeneralForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "replaceManagedBotToken", Parameters: []FieldInfo{{Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "replaceStickerInSet", Parameters: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "old_sticker", Type: "String", Optional: false}, {Name: "sticker", Type: "InputSticker", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "repostStory", Parameters: []FieldInfo{{Name: "active_period", Type: "Integer", Optional: false}, {Name: "business_connection_id", Type: "String", Optional: false}, {Name: "from_chat_id", Type: "Integer", Optional: false}, {Name: "from_story_id", Type: "Integer", Optional: false}, {Name: "post_to_chat_page", Type: "Boolean", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}}},
	{Name: "restrictChatMember", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "permissions", Type: "ChatPermissions", Optional: false}, {Name: "until_date", Type: "Integer", Optional: true}, {Name: "use_independent_chat_permissions", Type: "Boolean", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "revokeChatInviteLink", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "invite_link", Type: "String", Optional: false}}},
	{Name: "savePreparedInlineMessage", Parameters: []FieldInfo{{Name: "allow_bot_chats", Type: "Boolean", Optional: true}, {Name: "allow_channel_chats", Type: "Boolean", Optional: true}, {Name: "allow_group_chats", Type: "Boolean", Optional: true}, {Name: "allow_user_chats", Type: "Boolean", Optional: true}, {Name: "result", Type: "InlineQueryResult", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "savePreparedKeyboardButton", Parameters: []FieldInfo{{Name: "button", Type: "KeyboardButton", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "sendAnimation", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "animation", Type: "InputFile or String", Optional: false}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "thumbnail", Type: "InputFile or String", Optional: true}, {Name: "width", Type: "Integer", Optional: true}}},
	{Name: "sendAudio", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "audio", Type: "InputFile or String", Optional: false}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "performer", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "thumbnail", Type: "InputFile or String", Optional: true}, {Name: "title", Type: "String", Optional: true}}},
	{Name: "sendChatAction", Parameters: []FieldInfo{{Name: "action", Type: "String", Optional: false}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}}},
	{Name: "sendChatJoinRequestWebApp", Parameters: []FieldInfo{{Name: "chat_join_request_query_id", Type: "String", Optional: false}, {Name: "web_app_url", Type: "String", Optional: false}}},
	{Name: "sendChecklist", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "checklist", Type: "InputChecklist", Optional: false}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}}},
	{Name: "sendContact", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "first_name", Type: "String", Optional: false}, {Name: "last_name", Type: "String", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "phone_number", Type: "String", Optional: false}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "vcard", Type: "String", Optional: true}}},
	{Name: "sendDice", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "emoji", Type: "String", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}}},
	{Name: "sendDocument", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_content_type_detection", Type: "Boolean", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "document", Type: "InputFile or String", Optional: false}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "thumbnail", Type: "InputFile or String", Optional: true}}},
	{Name: "sendGame", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "game_short_name", Type: "String", Optional: false}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}}},
	{Name: "sendGift", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "gift_id", Type: "String", Optional: false}, {Name: "pay_for_upgrade", Type: "Boolean", Optional: true}, {Name: "text", Type: "String", Optional: true}, {Name: "text_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "text_parse_mode", Type: "String", Optional: true}, {Name: "user_id", Type: "Integer", Optional: true}}},
	{Name: "sendInvoice", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "currency", Type: "String", Optional: false}, {Name: "description", Type: "String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "is_flexible", Type: "Boolean", Optional: true}, {Name: "max_tip_amount", Type: "Integer", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "need_email", Type: "Boolean", Optional: true}, {Name: "need_name", Type: "Boolean", Optional: true}, {Name: "need_phone_number", Type: "Boolean", Optional: true}, {Name: "need_shipping_address", Type: "Boolean", Optional: true}, {Name: "payload", Type: "String", Optional: false}, {Name: "photo_height", Type: "Integer", Optional: true}, {Name: "photo_size", Type: "Integer", Optional: true}, {Name: "photo_url", Type: "String", Optional: true}, {Name: "photo_width", Type: "Integer", Optional: true}, {Name: "prices", Type: "Array of LabeledPrice", Optional: false}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "provider_data", Type: "String", Optional: true}, {Name: "provider_token", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "send_email_to_provider", Type: "Boolean", Optional: true}, {Name: "send_phone_number_to_provider", Type: "Boolean", Optional: true}, {Name: "start_parameter", Type: "String", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "suggested_tip_amounts", Type: "Array of Integer", Optional: true}, {Name: "title", Type: "String", Optional: false}}},
	{Name: "sendLivePhoto", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "live_photo", Type: "InputFile or String", Optional: false}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "photo", Type: "InputFile or String", Optional: false}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}}},
	{Name: "sendLocation", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "heading", Type: "Integer", Optional: true}, {Name: "horizontal_accuracy", Type: "Float", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "live_period", Type: "Integer", Optional: true}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "proximity_alert_radius", Type: "Integer", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}}},
	{Name: "sendMediaGroup", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "media", Type: "Array of InputMediaAudio, InputMediaDocument, InputMediaLivePhoto, InputMediaPhoto and InputMediaVideo", Optional: false}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}}},
	{Name: "sendMessage", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "link_preview_options", Type: "LinkPreviewOptions", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "text", Type: "String", Optional: false}}},
	{Name: "sendMessageDraft", Parameters: []FieldInfo{{Name: "can_stop", Type: "Boolean", Optional: true}, {Name: "chat_id", Type: "Integer", Optional: false}, {Name: "draft_id", Type: "Integer", Optional: false}, {Name: "entities", Type: "Array of MessageEntity", Optional: true}, {Name: "keep_on_stop", Type: "Boolean", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "text", Type: "String", Optional: true}}},
	{Name: "sendPaidMedia", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "media", Type: "Array of InputPaidMedia", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "payload", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "star_count", Type: "Integer", Optional: false}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}}},
	{Name: "sendPhoto", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "photo", Type: "InputFile or String", Optional: false}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}}},
	{Name: "sendPoll", Parameters: []FieldInfo{{Name: "allow_adding_options", Type: "Boolean", Optional: true}, {Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "allows_multiple_answers", Type: "Boolean", Optional: true}, {Name: "allows_revoting", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "close_date", Type: "Integer", Optional: true}, {Name: "correct_option_ids", Type: "Array of Integer", Optional: true}, {Name: "country_codes", Type: "Array of String", Optional: true}, {Name: "description", Type: "String", Optional: true}, {Name: "description_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "description_parse_mode", Type: "String", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "explanation", Type: "String", Optional: true}, {Name: "explanation_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "explanation_media", Type: "InputPollMedia", Optional: true}, {Name: "explanation_parse_mode", Type: "String", Optional: true}, {Name: "hide_results_until_closes", Type: "Boolean", Optional: true}, {Name: "is_anonymous", Type: "Boolean", Optional: true}, {Name: "is_closed", Type: "Boolean", Optional: true}, {Name: "media", Type: "InputPollMedia", Optional: true}, {Name: "members_only", Type: "Boolean", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "open_period", Type: "Integer", Optional: true}, {Name: "options", Type: "Array of InputPollOption", Optional: false}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "question", Type: "String", Optional: false}, {Name: "question_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "question_parse_mode", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "shuffle_options", Type: "Boolean", Optional: true}, {Name: "type", Type: "String", Optional: true}}},
	{Name: "sendRichMessage", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "rich_message", Type: "InputRichMessage", Optional: false}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}}},
	{Name: "sendRichMessageDraft", Parameters: []FieldInfo{{Name: "can_stop", Type: "Boolean", Optional: true}, {Name: "chat_id", Type: "Integer", Optional: false}, {Name: "draft_id", Type: "Integer", Optional: false}, {Name: "keep_on_stop", Type: "Boolean", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "rich_message", Type: "InputRichMessage", Optional: false}}},
	{Name: "sendSharedWidget", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_data", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "widget_id", Type: "String", Optional: false}}},
	{Name: "sendSticker", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "emoji", Type: "String", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "sticker", Type: "InputFile or String", Optional: false}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}}},
	{Name: "sendVenue", Parameters: []FieldInfo{{Name: "address", Type: "String", Optional: false}, {Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "foursquare_id", Type: "String", Optional: true}, {Name: "foursquare_type", Type: "String", Optional: true}, {Name: "google_place_id", Type: "String", Optional: true}, {Name: "google_place_type", Type: "String", Optional: true}, {Name: "latitude", Type: "Float", Optional: false}, {Name: "longitude", Type: "Float", Optional: false}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "title", Type: "String", Optional: false}}},
	{Name: "sendVideo", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "cover", Type: "InputFile or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "has_spoiler", Type: "Boolean", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "start_timestamp", Type: "Integer", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "supports_streaming", Type: "Boolean", Optional: true}, {Name: "thumbnail", Type: "InputFile or String", Optional: true}, {Name: "video", Type: "InputFile or String", Optional: false}, {Name: "width", Type: "Integer", Optional: true}}},
	{Name: "sendVideoNote", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "length", Type: "Integer", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "thumbnail", Type: "InputFile or String", Optional: true}, {Name: "video_note", Type: "InputFile or String", Optional: false}}},
	{Name: "sendVoice", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "direct_messages_topic_id", Type: "Integer", Optional: true}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "duration", Type: "Integer", Optional: true}, {Name: "ephemeral_message_parameters", Type: "EphemeralMessageParameters", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "suggested_post_parameters", Type: "SuggestedPostParameters", Optional: true}, {Name: "voice", Type: "InputFile or String", Optional: false}}},
	{Name: "sendWidget", Parameters: []FieldInfo{{Name: "allow_paid_broadcast", Type: "Boolean", Optional: true}, {Name: "allow_queries", Type: "Boolean", Optional: true}, {Name: "caption", Type: "String", Optional: true}, {Name: "caption_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "chat_data", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "disable_notification", Type: "Boolean", Optional: true}, {Name: "height", Type: "Integer", Optional: true}, {Name: "html", Type: "String", Optional: false}, {Name: "is_shared", Type: "Boolean", Optional: true}, {Name: "message_effect_id", Type: "String", Optional: true}, {Name: "message_thread_id", Type: "Integer", Optional: true}, {Name: "parse_mode", Type: "String", Optional: true}, {Name: "protect_content", Type: "Boolean", Optional: true}, {Name: "public_data", Type: "String", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup or ReplyKeyboardMarkup or ReplyKeyboardRemove or ForceReply", Optional: true}, {Name: "reply_parameters", Type: "ReplyParameters", Optional: true}, {Name: "show_caption_above_media", Type: "Boolean", Optional: true}, {Name: "width", Type: "Integer", Optional: true}}},
	{Name: "setBusinessAccountBio", Parameters: []FieldInfo{{Name: "bio", Type: "String", Optional: true}, {Name: "business_connection_id", Type: "String", Optional: false}}},
	{Name: "setBusinessAccountGiftSettings", Parameters: []FieldInfo{{Name: "accepted_gift_types", Type: "AcceptedGiftTypes", Optional: false}, {Name: "business_connection_id", Type: "String", Optional: false}, {Name: "show_gift_button", Type: "Boolean", Optional: false}}},
	{Name: "setBusinessAccountName", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "first_name", Type: "String", Optional: false}, {Name: "last_name", Type: "String", Optional: true}}},
	{Name: "setBusinessAccountProfilePhoto", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "is_public", Type: "Boolean", Optional: true}, {Name: "photo", Type: "InputProfilePhoto", Optional: false}}},
	{Name: "setBusinessAccountUsername", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "username", Type: "String", Optional: true}}},
	{Name: "setChatAdministratorCustomTitle", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "custom_title", Type: "String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "setChatDescription", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "description", Type: "String", Optional: true}}},
	{Name: "setChatMemberTag", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "tag", Type: "String", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "setChatMenuButton", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer", Optional: true}, {Name: "menu_button", Type: "MenuButton", Optional: true}}},
	{Name: "setChatPermissions", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "permissions", Type: "ChatPermissions", Optional: false}, {Name: "use_independent_chat_permissions", Type: "Boolean", Optional: true}}},
	{Name: "setChatPhoto", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "photo", Type: "InputFile", Optional: false}}},
	{Name: "setChatStickerSet", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "sticker_set_name", Type: "String", Optional: false}}},
	{Name: "setChatTitle", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "title", Type: "String", Optional: false}}},
	{Name: "setCustomEmojiStickerSetThumbnail", Parameters: []FieldInfo{{Name: "custom_emoji_id", Type: "String", Optional: true}, {Name: "name", Type: "String", Optional: false}}},
	{Name: "setGameScore", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer", Optional: true}, {Name: "disable_edit_message", Type: "Boolean", Optional: true}, {Name: "force", Type: "Boolean", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "score", Type: "Integer", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "setManagedBotAccessSettings", Parameters: []FieldInfo{{Name: "added_user_ids", Type: "Array of Integer", Optional: true}, {Name: "is_access_restricted", Type: "Boolean", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "setMessageReaction", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "is_big", Type: "Boolean", Optional: true}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "reaction", Type: "Array of ReactionType", Optional: true}}},
	{Name: "setMyCommands", Parameters: []FieldInfo{{Name: "commands", Type: "Array of BotCommand", Optional: false}, {Name: "language_code", Type: "String", Optional: true}, {Name: "scope", Type: "BotCommandScope", Optional: true}}},
	{Name: "setMyDefaultAdministratorRights", Parameters: []FieldInfo{{Name: "for_channels", Type: "Boolean", Optional: true}, {Name: "rights", Type: "ChatAdministratorRights", Optional: true}}},
	{Name: "setMyDescription", Parameters: []FieldInfo{{Name: "description", Type: "String", Optional: true}, {Name: "language_code", Type: "String", Optional: true}}},
	{Name: "setMyName", Parameters: []FieldInfo{{Name: "language_code", Type: "String", Optional: true}, {Name: "name", Type: "String", Optional: true}}},
	{Name: "setMyProfilePhoto", Parameters: []FieldInfo{{Name: "photo", Type: "InputProfilePhoto", Optional: false}}},
	{Name: "setMySettings", Parameters: []FieldInfo{{Name: "allows_users_to_create_topics", Type: "Boolean", Optional: true}, {Name: "callback_query_mode", Type: "String", Optional: true}, {Name: "can_communicate_with_bots", Type: "Boolean", Optional: true}, {Name: "can_connect_to_business", Type: "Boolean", Optional: true}, {Name: "can_join_groups", Type: "Boolean", Optional: true}, {Name: "can_manage_bots", Type: "Boolean", Optional: true}, {Name: "can_read_all_group_messages", Type: "Boolean", Optional: true}, {Name: "has_topic_sidebar", Type: "Boolean", Optional: true}, {Name: "has_topics_enabled", Type: "Boolean", Optional: true}, {Name: "inline_feedback_share_denominator", Type: "Integer", Optional: true}, {Name: "inline_query_placeholder", Type: "String", Optional: true}, {Name: "needs_inline_query_location", Type: "Boolean", Optional: true}, {Name: "supports_guest_queries", Type: "Boolean", Optional: true}, {Name: "supports_inline_queries", Type: "Boolean", Optional: true}, {Name: "supports_join_request_queries", Type: "Boolean", Optional: true}}},
	{Name: "setMyShortDescription", Parameters: []FieldInfo{{Name: "language_code", Type: "String", Optional: true}, {Name: "short_description", Type: "String", Optional: true}}},
	{Name: "setPassportDataErrors", Parameters: []FieldInfo{{Name: "errors", Type: "Array of PassportElementError", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "setStickerEmojiList", Parameters: []FieldInfo{{Name: "emoji_list", Type: "Array of String", Optional: false}, {Name: "sticker", Type: "String", Optional: false}}},
	{Name: "setStickerKeywords", Parameters: []FieldInfo{{Name: "keywords", Type: "Array of String", Optional: true}, {Name: "sticker", Type: "String", Optional: false}}},
	{Name: "setStickerMaskPosition", Parameters: []FieldInfo{{Name: "mask_position", Type: "MaskPosition", Optional: true}, {Name: "sticker", Type: "String", Optional: false}}},
	{Name: "setStickerPositionInSet", Parameters: []FieldInfo{{Name: "position", Type: "Integer", Optional: false}, {Name: "sticker", Type: "String", Optional: false}}},
	{Name: "setStickerSetThumbnail", Parameters: []FieldInfo{{Name: "format", Type: "String", Optional: false}, {Name: "name", Type: "String", Optional: false}, {Name: "thumbnail", Type: "InputFile or String", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "setStickerSetTitle", Parameters: []FieldInfo{{Name: "name", Type: "String", Optional: false}, {Name: "title", Type: "String", Optional: false}}},
	{Name: "setUserEmojiStatus", Parameters: []FieldInfo{{Name: "emoji_status_custom_emoji_id", Type: "String", Optional: true}, {Name: "emoji_status_expiration_date", Type: "Integer", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "setWebhook", Parameters: []FieldInfo{{Name: "allowed_updates", Type: "Array of String", Optional: true}, {Name: "certificate", Type: "InputFile", Optional: true}, {Name: "drop_pending_updates", Type: "Boolean", Optional: true}, {Name: "ip_address", Type: "String", Optional: true}, {Name: "max_connections", Type: "Integer", Optional: true}, {Name: "secret_token", Type: "String", Optional: true}, {Name: "url", Type: "String", Optional: false}}},
	{Name: "stopMessageLiveLocation", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: true}, {Name: "inline_message_id", Type: "String", Optional: true}, {Name: "message_id", Type: "Integer", Optional: true}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "stopPoll", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_id", Type: "Integer", Optional: false}, {Name: "reply_markup", Type: "InlineKeyboardMarkup", Optional: true}}},
	{Name: "transferBusinessAccountStars", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "star_count", Type: "Integer", Optional: false}}},
	{Name: "transferGift", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "new_owner_chat_id", Type: "Integer", Optional: false}, {Name: "owned_gift_id", Type: "String", Optional: false}, {Name: "star_count", Type: "Integer", Optional: true}}},
	{Name: "unbanChatMember", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "only_if_banned", Type: "Boolean", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "unbanChatSenderChat", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "sender_chat_id", Type: "Integer", Optional: false}}},
	{Name: "unhideGeneralForumTopic", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "unpinAllChatMessages", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "unpinAllForumTopicMessages", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_thread_id", Type: "Integer", Optional: false}}},
	{Name: "unpinAllGeneralForumTopicMessages", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}}},
	{Name: "unpinChatMessage", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: true}, {Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "message_id", Type: "Integer", Optional: true}}},
	{Name: "upgradeGift", Parameters: []FieldInfo{{Name: "business_connection_id", Type: "String", Optional: false}, {Name: "keep_original_details", Type: "Boolean", Optional: true}, {Name: "owned_gift_id", Type: "String", Optional: false}, {Name: "star_count", Type: "Integer", Optional: true}}},
	{Name: "uploadStickerFile", Parameters: []FieldInfo{{Name: "sticker", Type: "InputFile", Optional: false}, {Name: "sticker_format", Type: "String", Optional: false}, {Name: "user_id", Type: "Integer", Optional: false}}},
	{Name: "verifyChat", Parameters: []FieldInfo{{Name: "chat_id", Type: "Integer or String", Optional: false}, {Name: "custom_description", Type: "String", Optional: true}, {Name: "custom_description_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "custom_description_parse_mode", Type: "String", Optional: true}}},
	{Name: "verifyUser", Parameters: []FieldInfo{{Name: "custom_description", Type: "String", Optional: true}, {Name: "custom_description_entities", Type: "Array of MessageEntity", Optional: true}, {Name: "custom_description_parse_mode", Type: "String", Optional: true}, {Name: "user_id", Type: "Integer", Optional: false}}},
}

var generatedMemberVariants = map[catalogMember]string{
	{false, "BackgroundFillFreeformGradient", "type"}:         "freeform_gradient",
	{false, "BackgroundFillGradient", "type"}:                 "gradient",
	{false, "BackgroundFillSolid", "type"}:                    "solid",
	{false, "BackgroundTypeChatTheme", "type"}:                "chat_theme",
	{false, "BackgroundTypeFill", "type"}:                     "fill",
	{false, "BackgroundTypePattern", "type"}:                  "pattern",
	{false, "BackgroundTypeWallpaper", "type"}:                "wallpaper",
	{false, "BotCommandScopeAllChatAdministrators", "type"}:   "all_chat_administrators",
	{false, "BotCommandScopeAllGroupChats", "type"}:           "all_group_chats",
	{false, "BotCommandScopeAllPrivateChats", "type"}:         "all_private_chats",
	{false, "BotCommandScopeChat", "type"}:                    "chat",
	{false, "BotCommandScopeChatAdministrators", "type"}:      "chat_administrators",
	{false, "BotCommandScopeChatMember", "type"}:              "chat_member",
	{false, "BotCommandScopeDefault", "type"}:                 "default",
	{false, "ChatBoostSourceGiftCode", "source"}:              "gift_code",
	{false, "ChatBoostSourceGiveaway", "source"}:              "giveaway",
	{false, "ChatBoostSourcePremium", "source"}:               "premium",
	{false, "ChatMemberAdministrator", "status"}:              "administrator",
	{false, "ChatMemberBanned", "status"}:                     "kicked",
	{false, "ChatMemberLeft", "status"}:                       "left",
	{false, "ChatMemberMember", "status"}:                     "member",
	{false, "ChatMemberOwner", "status"}:                      "creator",
	{false, "ChatMemberRestricted", "status"}:                 "restricted",
	{false, "ChatShareThemeEmoji", "type"}:                    "emoji",
	{false, "ChatShareThemeUniqueGift", "type"}:               "unique_gift",
	{false, "EmojiTypeCustomEmoji", "type"}:                   "custom_emoji",
	{false, "EmojiTypeEmoji", "type"}:                         "emoji",
	{false, "InaccessibleMessage", "date"}:                    "0",
	{false, "InlineQueryResultArticle", "type"}:               "article",
	{false, "InlineQueryResultAudio", "type"}:                 "audio",
	{false, "InlineQueryResultCachedAudio", "type"}:           "audio",
	{false, "InlineQueryResultCachedDocument", "type"}:        "document",
	{false, "InlineQueryResultCachedGif", "type"}:             "gif",
	{false, "InlineQueryResultCachedMpeg4Gif", "type"}:        "mpeg4_gif",
	{false, "InlineQueryResultCachedPhoto", "type"}:           "photo",
	{false, "InlineQueryResultCachedSticker", "type"}:         "sticker",
	{false, "InlineQueryResultCachedVideo", "type"}:           "video",
	{false, "InlineQueryResultCachedVoice", "type"}:           "voice",
	{false, "InlineQueryResultContact", "type"}:               "contact",
	{false, "InlineQueryResultDocument", "type"}:              "document",
	{false, "InlineQueryResultGame", "type"}:                  "game",
	{false, "InlineQueryResultGif", "type"}:                   "gif",
	{false, "InlineQueryResultLocation", "type"}:              "location",
	{false, "InlineQueryResultMpeg4Gif", "type"}:              "mpeg4_gif",
	{false, "InlineQueryResultPhoto", "type"}:                 "photo",
	{false, "InlineQueryResultVenue", "type"}:                 "venue",
	{false, "InlineQueryResultVideo", "type"}:                 "video",
	{false, "InlineQueryResultVoice", "type"}:                 "voice",
	{false, "InputMediaAnimation", "type"}:                    "animation",
	{false, "InputMediaAudio", "type"}:                        "audio",
	{false, "InputMediaDocument", "type"}:                     "document",
	{false, "InputMediaLink", "type"}:                         "link",
	{false, "InputMediaLivePhoto", "type"}:                    "live_photo",
	{false, "InputMediaLocation", "type"}:                     "location",
	{false, "InputMediaPhoto", "type"}:                        "photo",
	{false, "InputMediaSticker", "type"}:                      "sticker",
	{false, "InputMediaVenue", "type"}:                        "venue",
	{false, "InputMediaVideo", "type"}:                        "video",
	{false, "InputMediaVoiceNote", "type"}:                    "voice_note",
	{false, "InputPaidMediaLivePhoto", "type"}:                "live_photo",
	{false, "InputPaidMediaPhoto", "type"}:                    "photo",
	{false, "InputPaidMediaVideo", "type"}:                    "video",
	{false, "InputProfilePhotoAnimated", "type"}:              "animated",
	{false, "InputProfilePhotoStatic", "type"}:                "static",
	{false, "InputRichBlockAnchor", "type"}:                   "anchor",
	{false, "InputRichBlockAnimation", "type"}:                "animation",
	{false, "InputRichBlockAudio", "type"}:                    "audio",
	{false, "InputRichBlockBlockQuotation", "type"}:           "blockquote",
	{false, "InputRichBlockButtons", "type"}:                  "buttons",
	{false, "InputRichBlockCollage", "type"}:                  "collage",
	{false, "InputRichBlockDetails", "type"}:                  "details",
	{false, "InputRichBlockDivider", "type"}:                  "divider",
	{false, "InputRichBlockDocument", "type"}:                 "document",
	{false, "InputRichBlockExpandableBlockQuotation", "type"}: "expandable_blockquote",
	{false, "InputRichBlockFooter", "type"}:                   "footer",
	{false, "InputRichBlockList", "type"}:                     "list",
	{false, "InputRichBlockMap", "type"}:                      "map",
	{false, "InputRichBlockMathematicalExpression", "type"}:   "mathematical_expression",
	{false, "InputRichBlockParagraph", "type"}:                "paragraph",
	{false, "InputRichBlockPhoto", "type"}:                    "photo",
	{false, "InputRichBlockPreformatted", "type"}:             "pre",
	{false, "InputRichBlockPullQuotation", "type"}:            "pullquote",
	{false, "InputRichBlockSectionHeading", "type"}:           "heading",
	{false, "InputRichBlockSlideshow", "type"}:                "slideshow",
	{false, "InputRichBlockTable", "type"}:                    "table",
	{false, "InputRichBlockThinking", "type"}:                 "thinking",
	{false, "InputRichBlockVideo", "type"}:                    "video",
	{false, "InputRichBlockVoiceNote", "type"}:                "voice_note",
	{false, "InputStoryContentPhoto", "type"}:                 "photo",
	{false, "InputStoryContentVideo", "type"}:                 "video",
	{false, "MenuButtonCommands", "type"}:                     "commands",
	{false, "MenuButtonDefault", "type"}:                      "default",
	{false, "MenuButtonWebApp", "type"}:                       "web_app",
	{false, "Message", "date"}:                                ">0",
	{false, "MessageOriginChannel", "type"}:                   "channel",
	{false, "MessageOriginChat", "type"}:                      "chat",
	{false, "MessageOriginHiddenUser", "type"}:                "hidden_user",
	{false, "MessageOriginUser", "type"}:                      "user",
	{false, "OwnedGiftRegular", "type"}:                       "regular",
	{false, "OwnedGiftUnique", "type"}:                        "unique",
	{false, "PaidMediaLivePhoto", "type"}:                     "live_photo",
	{false, "PaidMediaPhoto", "type"}:                         "photo",
	{false, "PaidMediaPreview", "type"}:                       "preview",
	{false, "PaidMediaVideo", "type"}:                         "video",
	{false, "PassportElementErrorDataField", "source"}:        "data",
	{false, "PassportElementErrorFile", "source"}:             "file",
	{false, "PassportElementErrorFiles", "source"}:            "files",
	{false, "PassportElementErrorFrontSide", "source"}:        "front_side",
	{false, "PassportElementErrorReverseSide", "source"}:      "reverse_side",
	{false, "PassportElementErrorSelfie", "source"}:           "selfie",
	{false, "PassportElementErrorTranslationFile", "source"}:  "translation_file",
	{false, "PassportElementErrorTranslationFiles", "source"}: "translation_files",
	{false, "PassportElementErrorUnspecified", "source"}:      "unspecified",
	{false, "ReactionTypeCustomEmoji", "type"}:                "custom_emoji",
	{false, "ReactionTypeEmoji", "type"}:                      "emoji",
	{false, "ReactionTypePaid", "type"}:                       "paid",
	{false, "RevenueWithdrawalStateFailed", "type"}:           "failed",
	{false, "RevenueWithdrawalStatePending", "type"}:          "pending",
	{false, "RevenueWithdrawalStateSucceeded", "type"}:        "succeeded",
	{false, "RichBlockAnchor", "type"}:                        "anchor",
	{false, "RichBlockAnimation", "type"}:                     "animation",
	{false, "RichBlockAudio", "type"}:                         "audio",
	{false, "RichBlockBlockQuotation", "type"}:                "blockquote",
	{false, "RichBlockButtons", "type"}:                       "buttons",
	{false, "RichBlockCollage", "type"}:                       "collage",
	{false, "RichBlockDetails", "type"}:                       "details",
	{false, "RichBlockDivider", "type"}:                       "divider",
	{false, "RichBlockDocument", "type"}:                      "document",
	{false, "RichBlockExpandableBlockQuotation", "type"}:      "expandable_blockquote",
	{false, "RichBlockFooter", "type"}:                        "footer",
	{false, "RichBlockList", "type"}:                          "list",
	{false, "RichBlockMap", "type"}:                           "map",
	{false, "RichBlockMathematicalExpression", "type"}:        "mathematical_expression",
	{false, "RichBlockParagraph", "type"}:                     "paragraph",
	{false, "RichBlockPhoto", "type"}:                         "photo",
	{false, "RichBlockPreformatted", "type"}:                  "pre",
	{false, "RichBlockPullQuotation", "type"}:                 "pullquote",
	{false, "RichBlockSectionHeading", "type"}:                "heading",
	{false, "RichBlockSlideshow", "type"}:                     "slideshow",
	{false, "RichBlockTable", "type"}:                         "table",
	{false, "RichBlockThinking", "type"}:                      "thinking",
	{false, "RichBlockVideo", "type"}:                         "video",
	{false, "RichBlockVoiceNote", "type"}:                     "voice_note",
	{false, "RichTextAnchor", "type"}:                         "anchor",
	{false, "RichTextAnchorLink", "type"}:                     "anchor_link",
	{false, "RichTextBankCardNumber", "type"}:                 "bank_card_number",
	{false, "RichTextBold", "type"}:                           "bold",
	{false, "RichTextBotCommand", "type"}:                     "bot_command",
	{false, "RichTextButton", "type"}:                         "button",
	{false, "RichTextCashtag", "type"}:                        "cashtag",
	{false, "RichTextCode", "type"}:                           "code",
	{false, "RichTextCustomEmoji", "type"}:                    "custom_emoji",
	{false, "RichTextDateTime", "type"}:                       "date_time",
	{false, "RichTextEmailAddress", "type"}:                   "email_address",
	{false, "RichTextHashtag", "type"}:                        "hashtag",
	{false, "RichTextItalic", "type"}:                         "italic",
	{false, "RichTextMarked", "type"}:                         "marked",
	{false, "RichTextMathematicalExpression", "type"}:         "mathematical_expression",
	{false, "RichTextMention", "type"}:                        "mention",
	{false, "RichTextPhoneNumber", "type"}:                    "phone_number",
	{false, "RichTextReference", "type"}:                      "reference",
	{false, "RichTextReferenceLink", "type"}:                  "reference_link",
	{false, "RichTextSpoiler", "type"}:                        "spoiler",
	{false, "RichTextStrikethrough", "type"}:                  "strikethrough",
	{false, "RichTextSubscript", "type"}:                      "subscript",
	{false, "RichTextSuperscript", "type"}:                    "superscript",
	{false, "RichTextTextMention", "type"}:                    "text_mention",
	{false, "RichTextTonAddress", "type"}:                     "ton_address",
	{false, "RichTextUnderline", "type"}:                      "underline",
	{false, "RichTextUrl", "type"}:                            "url",
	{false, "StoryAreaTypeLink", "type"}:                      "link",
	{false, "StoryAreaTypeLocation", "type"}:                  "location",
	{false, "StoryAreaTypeSuggestedReaction", "type"}:         "suggested_reaction",
	{false, "StoryAreaTypeUniqueGift", "type"}:                "unique_gift",
	{false, "StoryAreaTypeWeather", "type"}:                   "weather",
	{false, "TransactionPartnerAffiliateProgram", "type"}:     "affiliate_program",
	{false, "TransactionPartnerChat", "type"}:                 "chat",
	{false, "TransactionPartnerFragment", "type"}:             "fragment",
	{false, "TransactionPartnerOther", "type"}:                "other",
	{false, "TransactionPartnerTelegramAds", "type"}:          "telegram_ads",
	{false, "TransactionPartnerTelegramApi", "type"}:          "telegram_api",
	{false, "TransactionPartnerUser", "type"}:                 "user",
	{false, "WidgetQueryTypeData", "type"}:                    "data",
	{false, "WidgetQueryTypeSentTransaction", "type"}:         "sent_transaction",
	{false, "WidgetQueryTypeSignData", "type"}:                "sign_data",
}

type GeneratedClient struct{ Client *Client }

func (x GeneratedClient) call(ctx context.Context, method string, params Params) (Result, error) {
	if x.Client == nil {
		return Result{}, ErrConfig
	}
	return x.Client.Call(ctx, method, params)
}

type GeneratedAcceptedGiftTypes struct{ Object }

func DecodeGeneratedAcceptedGiftTypes(value Object) GeneratedAcceptedGiftTypes {
	return GeneratedAcceptedGiftTypes{Object: value.Clone()}
}

type GeneratedAffiliateInfo struct{ Object }

func DecodeGeneratedAffiliateInfo(value Object) GeneratedAffiliateInfo {
	return GeneratedAffiliateInfo{Object: value.Clone()}
}

type GeneratedAnimation struct{ Object }

func DecodeGeneratedAnimation(value Object) GeneratedAnimation {
	return GeneratedAnimation{Object: value.Clone()}
}

type GeneratedAreaPosition struct{ Object }

func DecodeGeneratedAreaPosition(value Object) GeneratedAreaPosition {
	return GeneratedAreaPosition{Object: value.Clone()}
}

type GeneratedAudio struct{ Object }

func DecodeGeneratedAudio(value Object) GeneratedAudio { return GeneratedAudio{Object: value.Clone()} }

type GeneratedBackgroundFill struct{ Object }

func DecodeGeneratedBackgroundFill(value Object) GeneratedBackgroundFill {
	return GeneratedBackgroundFill{Object: value.Clone()}
}

type GeneratedBackgroundFillFreeformGradient struct{ Object }

func DecodeGeneratedBackgroundFillFreeformGradient(value Object) GeneratedBackgroundFillFreeformGradient {
	return GeneratedBackgroundFillFreeformGradient{Object: value.Clone()}
}

type GeneratedBackgroundFillGradient struct{ Object }

func DecodeGeneratedBackgroundFillGradient(value Object) GeneratedBackgroundFillGradient {
	return GeneratedBackgroundFillGradient{Object: value.Clone()}
}

type GeneratedBackgroundFillSolid struct{ Object }

func DecodeGeneratedBackgroundFillSolid(value Object) GeneratedBackgroundFillSolid {
	return GeneratedBackgroundFillSolid{Object: value.Clone()}
}

type GeneratedBackgroundType struct{ Object }

func DecodeGeneratedBackgroundType(value Object) GeneratedBackgroundType {
	return GeneratedBackgroundType{Object: value.Clone()}
}

type GeneratedBackgroundTypeChatTheme struct{ Object }

func DecodeGeneratedBackgroundTypeChatTheme(value Object) GeneratedBackgroundTypeChatTheme {
	return GeneratedBackgroundTypeChatTheme{Object: value.Clone()}
}

type GeneratedBackgroundTypeFill struct{ Object }

func DecodeGeneratedBackgroundTypeFill(value Object) GeneratedBackgroundTypeFill {
	return GeneratedBackgroundTypeFill{Object: value.Clone()}
}

type GeneratedBackgroundTypePattern struct{ Object }

func DecodeGeneratedBackgroundTypePattern(value Object) GeneratedBackgroundTypePattern {
	return GeneratedBackgroundTypePattern{Object: value.Clone()}
}

type GeneratedBackgroundTypeWallpaper struct{ Object }

func DecodeGeneratedBackgroundTypeWallpaper(value Object) GeneratedBackgroundTypeWallpaper {
	return GeneratedBackgroundTypeWallpaper{Object: value.Clone()}
}

type GeneratedBirthdate struct{ Object }

func DecodeGeneratedBirthdate(value Object) GeneratedBirthdate {
	return GeneratedBirthdate{Object: value.Clone()}
}

type GeneratedBotAccessSettings struct{ Object }

func DecodeGeneratedBotAccessSettings(value Object) GeneratedBotAccessSettings {
	return GeneratedBotAccessSettings{Object: value.Clone()}
}

type GeneratedBotCommand struct{ Object }

func DecodeGeneratedBotCommand(value Object) GeneratedBotCommand {
	return GeneratedBotCommand{Object: value.Clone()}
}

type GeneratedBotCommandScope struct{ Object }

func DecodeGeneratedBotCommandScope(value Object) GeneratedBotCommandScope {
	return GeneratedBotCommandScope{Object: value.Clone()}
}

type GeneratedBotCommandScopeAllChatAdministrators struct{ Object }

func DecodeGeneratedBotCommandScopeAllChatAdministrators(value Object) GeneratedBotCommandScopeAllChatAdministrators {
	return GeneratedBotCommandScopeAllChatAdministrators{Object: value.Clone()}
}

type GeneratedBotCommandScopeAllGroupChats struct{ Object }

func DecodeGeneratedBotCommandScopeAllGroupChats(value Object) GeneratedBotCommandScopeAllGroupChats {
	return GeneratedBotCommandScopeAllGroupChats{Object: value.Clone()}
}

type GeneratedBotCommandScopeAllPrivateChats struct{ Object }

func DecodeGeneratedBotCommandScopeAllPrivateChats(value Object) GeneratedBotCommandScopeAllPrivateChats {
	return GeneratedBotCommandScopeAllPrivateChats{Object: value.Clone()}
}

type GeneratedBotCommandScopeChat struct{ Object }

func DecodeGeneratedBotCommandScopeChat(value Object) GeneratedBotCommandScopeChat {
	return GeneratedBotCommandScopeChat{Object: value.Clone()}
}

type GeneratedBotCommandScopeChatAdministrators struct{ Object }

func DecodeGeneratedBotCommandScopeChatAdministrators(value Object) GeneratedBotCommandScopeChatAdministrators {
	return GeneratedBotCommandScopeChatAdministrators{Object: value.Clone()}
}

type GeneratedBotCommandScopeChatMember struct{ Object }

func DecodeGeneratedBotCommandScopeChatMember(value Object) GeneratedBotCommandScopeChatMember {
	return GeneratedBotCommandScopeChatMember{Object: value.Clone()}
}

type GeneratedBotCommandScopeDefault struct{ Object }

func DecodeGeneratedBotCommandScopeDefault(value Object) GeneratedBotCommandScopeDefault {
	return GeneratedBotCommandScopeDefault{Object: value.Clone()}
}

type GeneratedBotDescription struct{ Object }

func DecodeGeneratedBotDescription(value Object) GeneratedBotDescription {
	return GeneratedBotDescription{Object: value.Clone()}
}

type GeneratedBotFullInfo struct{ Object }

func DecodeGeneratedBotFullInfo(value Object) GeneratedBotFullInfo {
	return GeneratedBotFullInfo{Object: value.Clone()}
}

type GeneratedBotName struct{ Object }

func DecodeGeneratedBotName(value Object) GeneratedBotName {
	return GeneratedBotName{Object: value.Clone()}
}

type GeneratedBotShortDescription struct{ Object }

func DecodeGeneratedBotShortDescription(value Object) GeneratedBotShortDescription {
	return GeneratedBotShortDescription{Object: value.Clone()}
}

type GeneratedBotSubscriptionUpdated struct{ Object }

func DecodeGeneratedBotSubscriptionUpdated(value Object) GeneratedBotSubscriptionUpdated {
	return GeneratedBotSubscriptionUpdated{Object: value.Clone()}
}

type GeneratedBusinessBotRights struct{ Object }

func DecodeGeneratedBusinessBotRights(value Object) GeneratedBusinessBotRights {
	return GeneratedBusinessBotRights{Object: value.Clone()}
}

type GeneratedBusinessConnection struct{ Object }

func DecodeGeneratedBusinessConnection(value Object) GeneratedBusinessConnection {
	return GeneratedBusinessConnection{Object: value.Clone()}
}

type GeneratedBusinessIntro struct{ Object }

func DecodeGeneratedBusinessIntro(value Object) GeneratedBusinessIntro {
	return GeneratedBusinessIntro{Object: value.Clone()}
}

type GeneratedBusinessLocation struct{ Object }

func DecodeGeneratedBusinessLocation(value Object) GeneratedBusinessLocation {
	return GeneratedBusinessLocation{Object: value.Clone()}
}

type GeneratedBusinessMessagesDeleted struct{ Object }

func DecodeGeneratedBusinessMessagesDeleted(value Object) GeneratedBusinessMessagesDeleted {
	return GeneratedBusinessMessagesDeleted{Object: value.Clone()}
}

type GeneratedBusinessOpeningHours struct{ Object }

func DecodeGeneratedBusinessOpeningHours(value Object) GeneratedBusinessOpeningHours {
	return GeneratedBusinessOpeningHours{Object: value.Clone()}
}

type GeneratedBusinessOpeningHoursInterval struct{ Object }

func DecodeGeneratedBusinessOpeningHoursInterval(value Object) GeneratedBusinessOpeningHoursInterval {
	return GeneratedBusinessOpeningHoursInterval{Object: value.Clone()}
}

type GeneratedCallbackGame struct{ Object }

func DecodeGeneratedCallbackGame(value Object) GeneratedCallbackGame {
	return GeneratedCallbackGame{Object: value.Clone()}
}

type GeneratedCallbackQuery struct{ Object }

func DecodeGeneratedCallbackQuery(value Object) GeneratedCallbackQuery {
	return GeneratedCallbackQuery{Object: value.Clone()}
}

type GeneratedChat struct{ Object }

func DecodeGeneratedChat(value Object) GeneratedChat { return GeneratedChat{Object: value.Clone()} }

type GeneratedChatAdministratorRights struct{ Object }

func DecodeGeneratedChatAdministratorRights(value Object) GeneratedChatAdministratorRights {
	return GeneratedChatAdministratorRights{Object: value.Clone()}
}

type GeneratedChatBackground struct{ Object }

func DecodeGeneratedChatBackground(value Object) GeneratedChatBackground {
	return GeneratedChatBackground{Object: value.Clone()}
}

type GeneratedChatBoost struct{ Object }

func DecodeGeneratedChatBoost(value Object) GeneratedChatBoost {
	return GeneratedChatBoost{Object: value.Clone()}
}

type GeneratedChatBoostAdded struct{ Object }

func DecodeGeneratedChatBoostAdded(value Object) GeneratedChatBoostAdded {
	return GeneratedChatBoostAdded{Object: value.Clone()}
}

type GeneratedChatBoostRemoved struct{ Object }

func DecodeGeneratedChatBoostRemoved(value Object) GeneratedChatBoostRemoved {
	return GeneratedChatBoostRemoved{Object: value.Clone()}
}

type GeneratedChatBoostSource struct{ Object }

func DecodeGeneratedChatBoostSource(value Object) GeneratedChatBoostSource {
	return GeneratedChatBoostSource{Object: value.Clone()}
}

type GeneratedChatBoostSourceGiftCode struct{ Object }

func DecodeGeneratedChatBoostSourceGiftCode(value Object) GeneratedChatBoostSourceGiftCode {
	return GeneratedChatBoostSourceGiftCode{Object: value.Clone()}
}

type GeneratedChatBoostSourceGiveaway struct{ Object }

func DecodeGeneratedChatBoostSourceGiveaway(value Object) GeneratedChatBoostSourceGiveaway {
	return GeneratedChatBoostSourceGiveaway{Object: value.Clone()}
}

type GeneratedChatBoostSourcePremium struct{ Object }

func DecodeGeneratedChatBoostSourcePremium(value Object) GeneratedChatBoostSourcePremium {
	return GeneratedChatBoostSourcePremium{Object: value.Clone()}
}

type GeneratedChatBoostUpdated struct{ Object }

func DecodeGeneratedChatBoostUpdated(value Object) GeneratedChatBoostUpdated {
	return GeneratedChatBoostUpdated{Object: value.Clone()}
}

type GeneratedChatFullInfo struct{ Object }

func DecodeGeneratedChatFullInfo(value Object) GeneratedChatFullInfo {
	return GeneratedChatFullInfo{Object: value.Clone()}
}

type GeneratedChatInviteLink struct{ Object }

func DecodeGeneratedChatInviteLink(value Object) GeneratedChatInviteLink {
	return GeneratedChatInviteLink{Object: value.Clone()}
}

type GeneratedChatJoinRequest struct{ Object }

func DecodeGeneratedChatJoinRequest(value Object) GeneratedChatJoinRequest {
	return GeneratedChatJoinRequest{Object: value.Clone()}
}

type GeneratedChatLocation struct{ Object }

func DecodeGeneratedChatLocation(value Object) GeneratedChatLocation {
	return GeneratedChatLocation{Object: value.Clone()}
}

type GeneratedChatMember struct{ Object }

func DecodeGeneratedChatMember(value Object) GeneratedChatMember {
	return GeneratedChatMember{Object: value.Clone()}
}

type GeneratedChatMemberAdministrator struct{ Object }

func DecodeGeneratedChatMemberAdministrator(value Object) GeneratedChatMemberAdministrator {
	return GeneratedChatMemberAdministrator{Object: value.Clone()}
}

type GeneratedChatMemberBanned struct{ Object }

func DecodeGeneratedChatMemberBanned(value Object) GeneratedChatMemberBanned {
	return GeneratedChatMemberBanned{Object: value.Clone()}
}

type GeneratedChatMemberLeft struct{ Object }

func DecodeGeneratedChatMemberLeft(value Object) GeneratedChatMemberLeft {
	return GeneratedChatMemberLeft{Object: value.Clone()}
}

type GeneratedChatMemberMember struct{ Object }

func DecodeGeneratedChatMemberMember(value Object) GeneratedChatMemberMember {
	return GeneratedChatMemberMember{Object: value.Clone()}
}

type GeneratedChatMemberOwner struct{ Object }

func DecodeGeneratedChatMemberOwner(value Object) GeneratedChatMemberOwner {
	return GeneratedChatMemberOwner{Object: value.Clone()}
}

type GeneratedChatMemberRestricted struct{ Object }

func DecodeGeneratedChatMemberRestricted(value Object) GeneratedChatMemberRestricted {
	return GeneratedChatMemberRestricted{Object: value.Clone()}
}

type GeneratedChatMemberUpdated struct{ Object }

func DecodeGeneratedChatMemberUpdated(value Object) GeneratedChatMemberUpdated {
	return GeneratedChatMemberUpdated{Object: value.Clone()}
}

type GeneratedChatOwnerChanged struct{ Object }

func DecodeGeneratedChatOwnerChanged(value Object) GeneratedChatOwnerChanged {
	return GeneratedChatOwnerChanged{Object: value.Clone()}
}

type GeneratedChatOwnerLeft struct{ Object }

func DecodeGeneratedChatOwnerLeft(value Object) GeneratedChatOwnerLeft {
	return GeneratedChatOwnerLeft{Object: value.Clone()}
}

type GeneratedChatPermissions struct{ Object }

func DecodeGeneratedChatPermissions(value Object) GeneratedChatPermissions {
	return GeneratedChatPermissions{Object: value.Clone()}
}

type GeneratedChatPhoto struct{ Object }

func DecodeGeneratedChatPhoto(value Object) GeneratedChatPhoto {
	return GeneratedChatPhoto{Object: value.Clone()}
}

type GeneratedChatShareTheme struct{ Object }

func DecodeGeneratedChatShareTheme(value Object) GeneratedChatShareTheme {
	return GeneratedChatShareTheme{Object: value.Clone()}
}

type GeneratedChatShareThemeBackdrop struct{ Object }

func DecodeGeneratedChatShareThemeBackdrop(value Object) GeneratedChatShareThemeBackdrop {
	return GeneratedChatShareThemeBackdrop{Object: value.Clone()}
}

type GeneratedChatShareThemeBackdrops struct{ Object }

func DecodeGeneratedChatShareThemeBackdrops(value Object) GeneratedChatShareThemeBackdrops {
	return GeneratedChatShareThemeBackdrops{Object: value.Clone()}
}

type GeneratedChatShareThemeEmoji struct{ Object }

func DecodeGeneratedChatShareThemeEmoji(value Object) GeneratedChatShareThemeEmoji {
	return GeneratedChatShareThemeEmoji{Object: value.Clone()}
}

type GeneratedChatShareThemeUniqueGift struct{ Object }

func DecodeGeneratedChatShareThemeUniqueGift(value Object) GeneratedChatShareThemeUniqueGift {
	return GeneratedChatShareThemeUniqueGift{Object: value.Clone()}
}

type GeneratedChatShared struct{ Object }

func DecodeGeneratedChatShared(value Object) GeneratedChatShared {
	return GeneratedChatShared{Object: value.Clone()}
}

type GeneratedChecklist struct{ Object }

func DecodeGeneratedChecklist(value Object) GeneratedChecklist {
	return GeneratedChecklist{Object: value.Clone()}
}

type GeneratedChecklistTask struct{ Object }

func DecodeGeneratedChecklistTask(value Object) GeneratedChecklistTask {
	return GeneratedChecklistTask{Object: value.Clone()}
}

type GeneratedChecklistTasksAdded struct{ Object }

func DecodeGeneratedChecklistTasksAdded(value Object) GeneratedChecklistTasksAdded {
	return GeneratedChecklistTasksAdded{Object: value.Clone()}
}

type GeneratedChecklistTasksDone struct{ Object }

func DecodeGeneratedChecklistTasksDone(value Object) GeneratedChecklistTasksDone {
	return GeneratedChecklistTasksDone{Object: value.Clone()}
}

type GeneratedChosenInlineResult struct{ Object }

func DecodeGeneratedChosenInlineResult(value Object) GeneratedChosenInlineResult {
	return GeneratedChosenInlineResult{Object: value.Clone()}
}

type GeneratedCommunity struct{ Object }

func DecodeGeneratedCommunity(value Object) GeneratedCommunity {
	return GeneratedCommunity{Object: value.Clone()}
}

type GeneratedCommunityChatAdded struct{ Object }

func DecodeGeneratedCommunityChatAdded(value Object) GeneratedCommunityChatAdded {
	return GeneratedCommunityChatAdded{Object: value.Clone()}
}

type GeneratedCommunityChatJoined struct{ Object }

func DecodeGeneratedCommunityChatJoined(value Object) GeneratedCommunityChatJoined {
	return GeneratedCommunityChatJoined{Object: value.Clone()}
}

type GeneratedCommunityChatRemoved struct{ Object }

func DecodeGeneratedCommunityChatRemoved(value Object) GeneratedCommunityChatRemoved {
	return GeneratedCommunityChatRemoved{Object: value.Clone()}
}

type GeneratedContact struct{ Object }

func DecodeGeneratedContact(value Object) GeneratedContact {
	return GeneratedContact{Object: value.Clone()}
}

type GeneratedCopyTextButton struct{ Object }

func DecodeGeneratedCopyTextButton(value Object) GeneratedCopyTextButton {
	return GeneratedCopyTextButton{Object: value.Clone()}
}

type GeneratedDice struct{ Object }

func DecodeGeneratedDice(value Object) GeneratedDice { return GeneratedDice{Object: value.Clone()} }

type GeneratedDirectMessagePriceChanged struct{ Object }

func DecodeGeneratedDirectMessagePriceChanged(value Object) GeneratedDirectMessagePriceChanged {
	return GeneratedDirectMessagePriceChanged{Object: value.Clone()}
}

type GeneratedDirectMessagesTopic struct{ Object }

func DecodeGeneratedDirectMessagesTopic(value Object) GeneratedDirectMessagesTopic {
	return GeneratedDirectMessagesTopic{Object: value.Clone()}
}

type GeneratedDisabledButton struct{ Object }

func DecodeGeneratedDisabledButton(value Object) GeneratedDisabledButton {
	return GeneratedDisabledButton{Object: value.Clone()}
}

type GeneratedDocument struct{ Object }

func DecodeGeneratedDocument(value Object) GeneratedDocument {
	return GeneratedDocument{Object: value.Clone()}
}

type GeneratedEmojiType struct{ Object }

func DecodeGeneratedEmojiType(value Object) GeneratedEmojiType {
	return GeneratedEmojiType{Object: value.Clone()}
}

type GeneratedEmojiTypeCustomEmoji struct{ Object }

func DecodeGeneratedEmojiTypeCustomEmoji(value Object) GeneratedEmojiTypeCustomEmoji {
	return GeneratedEmojiTypeCustomEmoji{Object: value.Clone()}
}

type GeneratedEmojiTypeEmoji struct{ Object }

func DecodeGeneratedEmojiTypeEmoji(value Object) GeneratedEmojiTypeEmoji {
	return GeneratedEmojiTypeEmoji{Object: value.Clone()}
}

type GeneratedEncryptedCredentials struct{ Object }

func DecodeGeneratedEncryptedCredentials(value Object) GeneratedEncryptedCredentials {
	return GeneratedEncryptedCredentials{Object: value.Clone()}
}

type GeneratedEncryptedPassportElement struct{ Object }

func DecodeGeneratedEncryptedPassportElement(value Object) GeneratedEncryptedPassportElement {
	return GeneratedEncryptedPassportElement{Object: value.Clone()}
}

type GeneratedEphemeralMessageParameters struct{ Object }

func DecodeGeneratedEphemeralMessageParameters(value Object) GeneratedEphemeralMessageParameters {
	return GeneratedEphemeralMessageParameters{Object: value.Clone()}
}

type GeneratedExternalReplyInfo struct{ Object }

func DecodeGeneratedExternalReplyInfo(value Object) GeneratedExternalReplyInfo {
	return GeneratedExternalReplyInfo{Object: value.Clone()}
}

type GeneratedFile struct{ Object }

func DecodeGeneratedFile(value Object) GeneratedFile { return GeneratedFile{Object: value.Clone()} }

type GeneratedForceReply struct{ Object }

func DecodeGeneratedForceReply(value Object) GeneratedForceReply {
	return GeneratedForceReply{Object: value.Clone()}
}

type GeneratedForumTopic struct{ Object }

func DecodeGeneratedForumTopic(value Object) GeneratedForumTopic {
	return GeneratedForumTopic{Object: value.Clone()}
}

type GeneratedForumTopicClosed struct{ Object }

func DecodeGeneratedForumTopicClosed(value Object) GeneratedForumTopicClosed {
	return GeneratedForumTopicClosed{Object: value.Clone()}
}

type GeneratedForumTopicCreated struct{ Object }

func DecodeGeneratedForumTopicCreated(value Object) GeneratedForumTopicCreated {
	return GeneratedForumTopicCreated{Object: value.Clone()}
}

type GeneratedForumTopicEdited struct{ Object }

func DecodeGeneratedForumTopicEdited(value Object) GeneratedForumTopicEdited {
	return GeneratedForumTopicEdited{Object: value.Clone()}
}

type GeneratedForumTopicReopened struct{ Object }

func DecodeGeneratedForumTopicReopened(value Object) GeneratedForumTopicReopened {
	return GeneratedForumTopicReopened{Object: value.Clone()}
}

type GeneratedGame struct{ Object }

func DecodeGeneratedGame(value Object) GeneratedGame { return GeneratedGame{Object: value.Clone()} }

type GeneratedGameHighScore struct{ Object }

func DecodeGeneratedGameHighScore(value Object) GeneratedGameHighScore {
	return GeneratedGameHighScore{Object: value.Clone()}
}

type GeneratedGeneralForumTopicHidden struct{ Object }

func DecodeGeneratedGeneralForumTopicHidden(value Object) GeneratedGeneralForumTopicHidden {
	return GeneratedGeneralForumTopicHidden{Object: value.Clone()}
}

type GeneratedGeneralForumTopicUnhidden struct{ Object }

func DecodeGeneratedGeneralForumTopicUnhidden(value Object) GeneratedGeneralForumTopicUnhidden {
	return GeneratedGeneralForumTopicUnhidden{Object: value.Clone()}
}

type GeneratedGift struct{ Object }

func DecodeGeneratedGift(value Object) GeneratedGift { return GeneratedGift{Object: value.Clone()} }

type GeneratedGiftBackground struct{ Object }

func DecodeGeneratedGiftBackground(value Object) GeneratedGiftBackground {
	return GeneratedGiftBackground{Object: value.Clone()}
}

type GeneratedGiftInfo struct{ Object }

func DecodeGeneratedGiftInfo(value Object) GeneratedGiftInfo {
	return GeneratedGiftInfo{Object: value.Clone()}
}

type GeneratedGifts struct{ Object }

func DecodeGeneratedGifts(value Object) GeneratedGifts { return GeneratedGifts{Object: value.Clone()} }

type GeneratedGiveaway struct{ Object }

func DecodeGeneratedGiveaway(value Object) GeneratedGiveaway {
	return GeneratedGiveaway{Object: value.Clone()}
}

type GeneratedGiveawayCompleted struct{ Object }

func DecodeGeneratedGiveawayCompleted(value Object) GeneratedGiveawayCompleted {
	return GeneratedGiveawayCompleted{Object: value.Clone()}
}

type GeneratedGiveawayCreated struct{ Object }

func DecodeGeneratedGiveawayCreated(value Object) GeneratedGiveawayCreated {
	return GeneratedGiveawayCreated{Object: value.Clone()}
}

type GeneratedGiveawayWinners struct{ Object }

func DecodeGeneratedGiveawayWinners(value Object) GeneratedGiveawayWinners {
	return GeneratedGiveawayWinners{Object: value.Clone()}
}

type GeneratedInaccessibleMessage struct{ Object }

func DecodeGeneratedInaccessibleMessage(value Object) GeneratedInaccessibleMessage {
	return GeneratedInaccessibleMessage{Object: value.Clone()}
}

type GeneratedInlineKeyboardButton struct{ Object }

func DecodeGeneratedInlineKeyboardButton(value Object) GeneratedInlineKeyboardButton {
	return GeneratedInlineKeyboardButton{Object: value.Clone()}
}

type GeneratedInlineKeyboardMarkup struct{ Object }

func DecodeGeneratedInlineKeyboardMarkup(value Object) GeneratedInlineKeyboardMarkup {
	return GeneratedInlineKeyboardMarkup{Object: value.Clone()}
}

type GeneratedInlineQuery struct{ Object }

func DecodeGeneratedInlineQuery(value Object) GeneratedInlineQuery {
	return GeneratedInlineQuery{Object: value.Clone()}
}

type GeneratedInlineQueryResult struct{ Object }

func DecodeGeneratedInlineQueryResult(value Object) GeneratedInlineQueryResult {
	return GeneratedInlineQueryResult{Object: value.Clone()}
}

type GeneratedInlineQueryResultArticle struct{ Object }

func DecodeGeneratedInlineQueryResultArticle(value Object) GeneratedInlineQueryResultArticle {
	return GeneratedInlineQueryResultArticle{Object: value.Clone()}
}

type GeneratedInlineQueryResultAudio struct{ Object }

func DecodeGeneratedInlineQueryResultAudio(value Object) GeneratedInlineQueryResultAudio {
	return GeneratedInlineQueryResultAudio{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedAudio struct{ Object }

func DecodeGeneratedInlineQueryResultCachedAudio(value Object) GeneratedInlineQueryResultCachedAudio {
	return GeneratedInlineQueryResultCachedAudio{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedDocument struct{ Object }

func DecodeGeneratedInlineQueryResultCachedDocument(value Object) GeneratedInlineQueryResultCachedDocument {
	return GeneratedInlineQueryResultCachedDocument{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedGif struct{ Object }

func DecodeGeneratedInlineQueryResultCachedGif(value Object) GeneratedInlineQueryResultCachedGif {
	return GeneratedInlineQueryResultCachedGif{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedMpeg4Gif struct{ Object }

func DecodeGeneratedInlineQueryResultCachedMpeg4Gif(value Object) GeneratedInlineQueryResultCachedMpeg4Gif {
	return GeneratedInlineQueryResultCachedMpeg4Gif{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedPhoto struct{ Object }

func DecodeGeneratedInlineQueryResultCachedPhoto(value Object) GeneratedInlineQueryResultCachedPhoto {
	return GeneratedInlineQueryResultCachedPhoto{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedSticker struct{ Object }

func DecodeGeneratedInlineQueryResultCachedSticker(value Object) GeneratedInlineQueryResultCachedSticker {
	return GeneratedInlineQueryResultCachedSticker{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedVideo struct{ Object }

func DecodeGeneratedInlineQueryResultCachedVideo(value Object) GeneratedInlineQueryResultCachedVideo {
	return GeneratedInlineQueryResultCachedVideo{Object: value.Clone()}
}

type GeneratedInlineQueryResultCachedVoice struct{ Object }

func DecodeGeneratedInlineQueryResultCachedVoice(value Object) GeneratedInlineQueryResultCachedVoice {
	return GeneratedInlineQueryResultCachedVoice{Object: value.Clone()}
}

type GeneratedInlineQueryResultContact struct{ Object }

func DecodeGeneratedInlineQueryResultContact(value Object) GeneratedInlineQueryResultContact {
	return GeneratedInlineQueryResultContact{Object: value.Clone()}
}

type GeneratedInlineQueryResultDocument struct{ Object }

func DecodeGeneratedInlineQueryResultDocument(value Object) GeneratedInlineQueryResultDocument {
	return GeneratedInlineQueryResultDocument{Object: value.Clone()}
}

type GeneratedInlineQueryResultGame struct{ Object }

func DecodeGeneratedInlineQueryResultGame(value Object) GeneratedInlineQueryResultGame {
	return GeneratedInlineQueryResultGame{Object: value.Clone()}
}

type GeneratedInlineQueryResultGif struct{ Object }

func DecodeGeneratedInlineQueryResultGif(value Object) GeneratedInlineQueryResultGif {
	return GeneratedInlineQueryResultGif{Object: value.Clone()}
}

type GeneratedInlineQueryResultLocation struct{ Object }

func DecodeGeneratedInlineQueryResultLocation(value Object) GeneratedInlineQueryResultLocation {
	return GeneratedInlineQueryResultLocation{Object: value.Clone()}
}

type GeneratedInlineQueryResultMpeg4Gif struct{ Object }

func DecodeGeneratedInlineQueryResultMpeg4Gif(value Object) GeneratedInlineQueryResultMpeg4Gif {
	return GeneratedInlineQueryResultMpeg4Gif{Object: value.Clone()}
}

type GeneratedInlineQueryResultPhoto struct{ Object }

func DecodeGeneratedInlineQueryResultPhoto(value Object) GeneratedInlineQueryResultPhoto {
	return GeneratedInlineQueryResultPhoto{Object: value.Clone()}
}

type GeneratedInlineQueryResultVenue struct{ Object }

func DecodeGeneratedInlineQueryResultVenue(value Object) GeneratedInlineQueryResultVenue {
	return GeneratedInlineQueryResultVenue{Object: value.Clone()}
}

type GeneratedInlineQueryResultVideo struct{ Object }

func DecodeGeneratedInlineQueryResultVideo(value Object) GeneratedInlineQueryResultVideo {
	return GeneratedInlineQueryResultVideo{Object: value.Clone()}
}

type GeneratedInlineQueryResultVoice struct{ Object }

func DecodeGeneratedInlineQueryResultVoice(value Object) GeneratedInlineQueryResultVoice {
	return GeneratedInlineQueryResultVoice{Object: value.Clone()}
}

type GeneratedInlineQueryResultsButton struct{ Object }

func DecodeGeneratedInlineQueryResultsButton(value Object) GeneratedInlineQueryResultsButton {
	return GeneratedInlineQueryResultsButton{Object: value.Clone()}
}

type GeneratedInputChecklist struct{ Object }

func DecodeGeneratedInputChecklist(value Object) GeneratedInputChecklist {
	return GeneratedInputChecklist{Object: value.Clone()}
}

type GeneratedInputChecklistTask struct{ Object }

func DecodeGeneratedInputChecklistTask(value Object) GeneratedInputChecklistTask {
	return GeneratedInputChecklistTask{Object: value.Clone()}
}

type GeneratedInputContactMessageContent struct{ Object }

func DecodeGeneratedInputContactMessageContent(value Object) GeneratedInputContactMessageContent {
	return GeneratedInputContactMessageContent{Object: value.Clone()}
}

type GeneratedInputFile struct{ Object }

func DecodeGeneratedInputFile(value Object) GeneratedInputFile {
	return GeneratedInputFile{Object: value.Clone()}
}

type GeneratedInputInvoiceMessageContent struct{ Object }

func DecodeGeneratedInputInvoiceMessageContent(value Object) GeneratedInputInvoiceMessageContent {
	return GeneratedInputInvoiceMessageContent{Object: value.Clone()}
}

type GeneratedInputLocationMessageContent struct{ Object }

func DecodeGeneratedInputLocationMessageContent(value Object) GeneratedInputLocationMessageContent {
	return GeneratedInputLocationMessageContent{Object: value.Clone()}
}

type GeneratedInputMedia struct{ Object }

func DecodeGeneratedInputMedia(value Object) GeneratedInputMedia {
	return GeneratedInputMedia{Object: value.Clone()}
}

type GeneratedInputMediaAnimation struct{ Object }

func DecodeGeneratedInputMediaAnimation(value Object) GeneratedInputMediaAnimation {
	return GeneratedInputMediaAnimation{Object: value.Clone()}
}

type GeneratedInputMediaAudio struct{ Object }

func DecodeGeneratedInputMediaAudio(value Object) GeneratedInputMediaAudio {
	return GeneratedInputMediaAudio{Object: value.Clone()}
}

type GeneratedInputMediaDocument struct{ Object }

func DecodeGeneratedInputMediaDocument(value Object) GeneratedInputMediaDocument {
	return GeneratedInputMediaDocument{Object: value.Clone()}
}

type GeneratedInputMediaLink struct{ Object }

func DecodeGeneratedInputMediaLink(value Object) GeneratedInputMediaLink {
	return GeneratedInputMediaLink{Object: value.Clone()}
}

type GeneratedInputMediaLivePhoto struct{ Object }

func DecodeGeneratedInputMediaLivePhoto(value Object) GeneratedInputMediaLivePhoto {
	return GeneratedInputMediaLivePhoto{Object: value.Clone()}
}

type GeneratedInputMediaLocation struct{ Object }

func DecodeGeneratedInputMediaLocation(value Object) GeneratedInputMediaLocation {
	return GeneratedInputMediaLocation{Object: value.Clone()}
}

type GeneratedInputMediaPhoto struct{ Object }

func DecodeGeneratedInputMediaPhoto(value Object) GeneratedInputMediaPhoto {
	return GeneratedInputMediaPhoto{Object: value.Clone()}
}

type GeneratedInputMediaSticker struct{ Object }

func DecodeGeneratedInputMediaSticker(value Object) GeneratedInputMediaSticker {
	return GeneratedInputMediaSticker{Object: value.Clone()}
}

type GeneratedInputMediaVenue struct{ Object }

func DecodeGeneratedInputMediaVenue(value Object) GeneratedInputMediaVenue {
	return GeneratedInputMediaVenue{Object: value.Clone()}
}

type GeneratedInputMediaVideo struct{ Object }

func DecodeGeneratedInputMediaVideo(value Object) GeneratedInputMediaVideo {
	return GeneratedInputMediaVideo{Object: value.Clone()}
}

type GeneratedInputMediaVoiceNote struct{ Object }

func DecodeGeneratedInputMediaVoiceNote(value Object) GeneratedInputMediaVoiceNote {
	return GeneratedInputMediaVoiceNote{Object: value.Clone()}
}

type GeneratedInputMessageContent struct{ Object }

func DecodeGeneratedInputMessageContent(value Object) GeneratedInputMessageContent {
	return GeneratedInputMessageContent{Object: value.Clone()}
}

type GeneratedInputPaidMedia struct{ Object }

func DecodeGeneratedInputPaidMedia(value Object) GeneratedInputPaidMedia {
	return GeneratedInputPaidMedia{Object: value.Clone()}
}

type GeneratedInputPaidMediaLivePhoto struct{ Object }

func DecodeGeneratedInputPaidMediaLivePhoto(value Object) GeneratedInputPaidMediaLivePhoto {
	return GeneratedInputPaidMediaLivePhoto{Object: value.Clone()}
}

type GeneratedInputPaidMediaPhoto struct{ Object }

func DecodeGeneratedInputPaidMediaPhoto(value Object) GeneratedInputPaidMediaPhoto {
	return GeneratedInputPaidMediaPhoto{Object: value.Clone()}
}

type GeneratedInputPaidMediaVideo struct{ Object }

func DecodeGeneratedInputPaidMediaVideo(value Object) GeneratedInputPaidMediaVideo {
	return GeneratedInputPaidMediaVideo{Object: value.Clone()}
}

type GeneratedInputPollMedia struct{ Object }

func DecodeGeneratedInputPollMedia(value Object) GeneratedInputPollMedia {
	return GeneratedInputPollMedia{Object: value.Clone()}
}

type GeneratedInputPollOption struct{ Object }

func DecodeGeneratedInputPollOption(value Object) GeneratedInputPollOption {
	return GeneratedInputPollOption{Object: value.Clone()}
}

type GeneratedInputPollOptionMedia struct{ Object }

func DecodeGeneratedInputPollOptionMedia(value Object) GeneratedInputPollOptionMedia {
	return GeneratedInputPollOptionMedia{Object: value.Clone()}
}

type GeneratedInputProfilePhoto struct{ Object }

func DecodeGeneratedInputProfilePhoto(value Object) GeneratedInputProfilePhoto {
	return GeneratedInputProfilePhoto{Object: value.Clone()}
}

type GeneratedInputProfilePhotoAnimated struct{ Object }

func DecodeGeneratedInputProfilePhotoAnimated(value Object) GeneratedInputProfilePhotoAnimated {
	return GeneratedInputProfilePhotoAnimated{Object: value.Clone()}
}

type GeneratedInputProfilePhotoStatic struct{ Object }

func DecodeGeneratedInputProfilePhotoStatic(value Object) GeneratedInputProfilePhotoStatic {
	return GeneratedInputProfilePhotoStatic{Object: value.Clone()}
}

type GeneratedInputRichBlock struct{ Object }

func DecodeGeneratedInputRichBlock(value Object) GeneratedInputRichBlock {
	return GeneratedInputRichBlock{Object: value.Clone()}
}

type GeneratedInputRichBlockAnchor struct{ Object }

func DecodeGeneratedInputRichBlockAnchor(value Object) GeneratedInputRichBlockAnchor {
	return GeneratedInputRichBlockAnchor{Object: value.Clone()}
}

type GeneratedInputRichBlockAnimation struct{ Object }

func DecodeGeneratedInputRichBlockAnimation(value Object) GeneratedInputRichBlockAnimation {
	return GeneratedInputRichBlockAnimation{Object: value.Clone()}
}

type GeneratedInputRichBlockAudio struct{ Object }

func DecodeGeneratedInputRichBlockAudio(value Object) GeneratedInputRichBlockAudio {
	return GeneratedInputRichBlockAudio{Object: value.Clone()}
}

type GeneratedInputRichBlockBlockQuotation struct{ Object }

func DecodeGeneratedInputRichBlockBlockQuotation(value Object) GeneratedInputRichBlockBlockQuotation {
	return GeneratedInputRichBlockBlockQuotation{Object: value.Clone()}
}

type GeneratedInputRichBlockButtons struct{ Object }

func DecodeGeneratedInputRichBlockButtons(value Object) GeneratedInputRichBlockButtons {
	return GeneratedInputRichBlockButtons{Object: value.Clone()}
}

type GeneratedInputRichBlockCollage struct{ Object }

func DecodeGeneratedInputRichBlockCollage(value Object) GeneratedInputRichBlockCollage {
	return GeneratedInputRichBlockCollage{Object: value.Clone()}
}

type GeneratedInputRichBlockDetails struct{ Object }

func DecodeGeneratedInputRichBlockDetails(value Object) GeneratedInputRichBlockDetails {
	return GeneratedInputRichBlockDetails{Object: value.Clone()}
}

type GeneratedInputRichBlockDivider struct{ Object }

func DecodeGeneratedInputRichBlockDivider(value Object) GeneratedInputRichBlockDivider {
	return GeneratedInputRichBlockDivider{Object: value.Clone()}
}

type GeneratedInputRichBlockDocument struct{ Object }

func DecodeGeneratedInputRichBlockDocument(value Object) GeneratedInputRichBlockDocument {
	return GeneratedInputRichBlockDocument{Object: value.Clone()}
}

type GeneratedInputRichBlockExpandableBlockQuotation struct{ Object }

func DecodeGeneratedInputRichBlockExpandableBlockQuotation(value Object) GeneratedInputRichBlockExpandableBlockQuotation {
	return GeneratedInputRichBlockExpandableBlockQuotation{Object: value.Clone()}
}

type GeneratedInputRichBlockFooter struct{ Object }

func DecodeGeneratedInputRichBlockFooter(value Object) GeneratedInputRichBlockFooter {
	return GeneratedInputRichBlockFooter{Object: value.Clone()}
}

type GeneratedInputRichBlockList struct{ Object }

func DecodeGeneratedInputRichBlockList(value Object) GeneratedInputRichBlockList {
	return GeneratedInputRichBlockList{Object: value.Clone()}
}

type GeneratedInputRichBlockListItem struct{ Object }

func DecodeGeneratedInputRichBlockListItem(value Object) GeneratedInputRichBlockListItem {
	return GeneratedInputRichBlockListItem{Object: value.Clone()}
}

type GeneratedInputRichBlockMap struct{ Object }

func DecodeGeneratedInputRichBlockMap(value Object) GeneratedInputRichBlockMap {
	return GeneratedInputRichBlockMap{Object: value.Clone()}
}

type GeneratedInputRichBlockMathematicalExpression struct{ Object }

func DecodeGeneratedInputRichBlockMathematicalExpression(value Object) GeneratedInputRichBlockMathematicalExpression {
	return GeneratedInputRichBlockMathematicalExpression{Object: value.Clone()}
}

type GeneratedInputRichBlockParagraph struct{ Object }

func DecodeGeneratedInputRichBlockParagraph(value Object) GeneratedInputRichBlockParagraph {
	return GeneratedInputRichBlockParagraph{Object: value.Clone()}
}

type GeneratedInputRichBlockPhoto struct{ Object }

func DecodeGeneratedInputRichBlockPhoto(value Object) GeneratedInputRichBlockPhoto {
	return GeneratedInputRichBlockPhoto{Object: value.Clone()}
}

type GeneratedInputRichBlockPreformatted struct{ Object }

func DecodeGeneratedInputRichBlockPreformatted(value Object) GeneratedInputRichBlockPreformatted {
	return GeneratedInputRichBlockPreformatted{Object: value.Clone()}
}

type GeneratedInputRichBlockPullQuotation struct{ Object }

func DecodeGeneratedInputRichBlockPullQuotation(value Object) GeneratedInputRichBlockPullQuotation {
	return GeneratedInputRichBlockPullQuotation{Object: value.Clone()}
}

type GeneratedInputRichBlockSectionHeading struct{ Object }

func DecodeGeneratedInputRichBlockSectionHeading(value Object) GeneratedInputRichBlockSectionHeading {
	return GeneratedInputRichBlockSectionHeading{Object: value.Clone()}
}

type GeneratedInputRichBlockSlideshow struct{ Object }

func DecodeGeneratedInputRichBlockSlideshow(value Object) GeneratedInputRichBlockSlideshow {
	return GeneratedInputRichBlockSlideshow{Object: value.Clone()}
}

type GeneratedInputRichBlockTable struct{ Object }

func DecodeGeneratedInputRichBlockTable(value Object) GeneratedInputRichBlockTable {
	return GeneratedInputRichBlockTable{Object: value.Clone()}
}

type GeneratedInputRichBlockThinking struct{ Object }

func DecodeGeneratedInputRichBlockThinking(value Object) GeneratedInputRichBlockThinking {
	return GeneratedInputRichBlockThinking{Object: value.Clone()}
}

type GeneratedInputRichBlockVideo struct{ Object }

func DecodeGeneratedInputRichBlockVideo(value Object) GeneratedInputRichBlockVideo {
	return GeneratedInputRichBlockVideo{Object: value.Clone()}
}

type GeneratedInputRichBlockVoiceNote struct{ Object }

func DecodeGeneratedInputRichBlockVoiceNote(value Object) GeneratedInputRichBlockVoiceNote {
	return GeneratedInputRichBlockVoiceNote{Object: value.Clone()}
}

type GeneratedInputRichMessage struct{ Object }

func DecodeGeneratedInputRichMessage(value Object) GeneratedInputRichMessage {
	return GeneratedInputRichMessage{Object: value.Clone()}
}

type GeneratedInputRichMessageContent struct{ Object }

func DecodeGeneratedInputRichMessageContent(value Object) GeneratedInputRichMessageContent {
	return GeneratedInputRichMessageContent{Object: value.Clone()}
}

type GeneratedInputRichMessageMedia struct{ Object }

func DecodeGeneratedInputRichMessageMedia(value Object) GeneratedInputRichMessageMedia {
	return GeneratedInputRichMessageMedia{Object: value.Clone()}
}

type GeneratedInputSharedWidgetMessageContent struct{ Object }

func DecodeGeneratedInputSharedWidgetMessageContent(value Object) GeneratedInputSharedWidgetMessageContent {
	return GeneratedInputSharedWidgetMessageContent{Object: value.Clone()}
}

type GeneratedInputSticker struct{ Object }

func DecodeGeneratedInputSticker(value Object) GeneratedInputSticker {
	return GeneratedInputSticker{Object: value.Clone()}
}

type GeneratedInputStoryContent struct{ Object }

func DecodeGeneratedInputStoryContent(value Object) GeneratedInputStoryContent {
	return GeneratedInputStoryContent{Object: value.Clone()}
}

type GeneratedInputStoryContentPhoto struct{ Object }

func DecodeGeneratedInputStoryContentPhoto(value Object) GeneratedInputStoryContentPhoto {
	return GeneratedInputStoryContentPhoto{Object: value.Clone()}
}

type GeneratedInputStoryContentVideo struct{ Object }

func DecodeGeneratedInputStoryContentVideo(value Object) GeneratedInputStoryContentVideo {
	return GeneratedInputStoryContentVideo{Object: value.Clone()}
}

type GeneratedInputTextMessageContent struct{ Object }

func DecodeGeneratedInputTextMessageContent(value Object) GeneratedInputTextMessageContent {
	return GeneratedInputTextMessageContent{Object: value.Clone()}
}

type GeneratedInputVenueMessageContent struct{ Object }

func DecodeGeneratedInputVenueMessageContent(value Object) GeneratedInputVenueMessageContent {
	return GeneratedInputVenueMessageContent{Object: value.Clone()}
}

type GeneratedInputWidgetMessageContent struct{ Object }

func DecodeGeneratedInputWidgetMessageContent(value Object) GeneratedInputWidgetMessageContent {
	return GeneratedInputWidgetMessageContent{Object: value.Clone()}
}

type GeneratedInvoice struct{ Object }

func DecodeGeneratedInvoice(value Object) GeneratedInvoice {
	return GeneratedInvoice{Object: value.Clone()}
}

type GeneratedKeyboardButton struct{ Object }

func DecodeGeneratedKeyboardButton(value Object) GeneratedKeyboardButton {
	return GeneratedKeyboardButton{Object: value.Clone()}
}

type GeneratedKeyboardButtonPollType struct{ Object }

func DecodeGeneratedKeyboardButtonPollType(value Object) GeneratedKeyboardButtonPollType {
	return GeneratedKeyboardButtonPollType{Object: value.Clone()}
}

type GeneratedKeyboardButtonRequestChat struct{ Object }

func DecodeGeneratedKeyboardButtonRequestChat(value Object) GeneratedKeyboardButtonRequestChat {
	return GeneratedKeyboardButtonRequestChat{Object: value.Clone()}
}

type GeneratedKeyboardButtonRequestManagedBot struct{ Object }

func DecodeGeneratedKeyboardButtonRequestManagedBot(value Object) GeneratedKeyboardButtonRequestManagedBot {
	return GeneratedKeyboardButtonRequestManagedBot{Object: value.Clone()}
}

type GeneratedKeyboardButtonRequestUsers struct{ Object }

func DecodeGeneratedKeyboardButtonRequestUsers(value Object) GeneratedKeyboardButtonRequestUsers {
	return GeneratedKeyboardButtonRequestUsers{Object: value.Clone()}
}

type GeneratedLabeledPrice struct{ Object }

func DecodeGeneratedLabeledPrice(value Object) GeneratedLabeledPrice {
	return GeneratedLabeledPrice{Object: value.Clone()}
}

type GeneratedLink struct{ Object }

func DecodeGeneratedLink(value Object) GeneratedLink { return GeneratedLink{Object: value.Clone()} }

type GeneratedLinkPreviewOptions struct{ Object }

func DecodeGeneratedLinkPreviewOptions(value Object) GeneratedLinkPreviewOptions {
	return GeneratedLinkPreviewOptions{Object: value.Clone()}
}

type GeneratedLivePhoto struct{ Object }

func DecodeGeneratedLivePhoto(value Object) GeneratedLivePhoto {
	return GeneratedLivePhoto{Object: value.Clone()}
}

type GeneratedLocation struct{ Object }

func DecodeGeneratedLocation(value Object) GeneratedLocation {
	return GeneratedLocation{Object: value.Clone()}
}

type GeneratedLocationAddress struct{ Object }

func DecodeGeneratedLocationAddress(value Object) GeneratedLocationAddress {
	return GeneratedLocationAddress{Object: value.Clone()}
}

type GeneratedLoginUrl struct{ Object }

func DecodeGeneratedLoginUrl(value Object) GeneratedLoginUrl {
	return GeneratedLoginUrl{Object: value.Clone()}
}

type GeneratedManagedBotCreated struct{ Object }

func DecodeGeneratedManagedBotCreated(value Object) GeneratedManagedBotCreated {
	return GeneratedManagedBotCreated{Object: value.Clone()}
}

type GeneratedManagedBotUpdated struct{ Object }

func DecodeGeneratedManagedBotUpdated(value Object) GeneratedManagedBotUpdated {
	return GeneratedManagedBotUpdated{Object: value.Clone()}
}

type GeneratedMaskPosition struct{ Object }

func DecodeGeneratedMaskPosition(value Object) GeneratedMaskPosition {
	return GeneratedMaskPosition{Object: value.Clone()}
}

type GeneratedMaybeInaccessibleMessage struct{ Object }

func DecodeGeneratedMaybeInaccessibleMessage(value Object) GeneratedMaybeInaccessibleMessage {
	return GeneratedMaybeInaccessibleMessage{Object: value.Clone()}
}

type GeneratedMenuButton struct{ Object }

func DecodeGeneratedMenuButton(value Object) GeneratedMenuButton {
	return GeneratedMenuButton{Object: value.Clone()}
}

type GeneratedMenuButtonCommands struct{ Object }

func DecodeGeneratedMenuButtonCommands(value Object) GeneratedMenuButtonCommands {
	return GeneratedMenuButtonCommands{Object: value.Clone()}
}

type GeneratedMenuButtonDefault struct{ Object }

func DecodeGeneratedMenuButtonDefault(value Object) GeneratedMenuButtonDefault {
	return GeneratedMenuButtonDefault{Object: value.Clone()}
}

type GeneratedMenuButtonWebApp struct{ Object }

func DecodeGeneratedMenuButtonWebApp(value Object) GeneratedMenuButtonWebApp {
	return GeneratedMenuButtonWebApp{Object: value.Clone()}
}

type GeneratedMessage struct{ Object }

func DecodeGeneratedMessage(value Object) GeneratedMessage {
	return GeneratedMessage{Object: value.Clone()}
}

type GeneratedMessageAutoDeleteTimerChanged struct{ Object }

func DecodeGeneratedMessageAutoDeleteTimerChanged(value Object) GeneratedMessageAutoDeleteTimerChanged {
	return GeneratedMessageAutoDeleteTimerChanged{Object: value.Clone()}
}

type GeneratedMessageEntity struct{ Object }

func DecodeGeneratedMessageEntity(value Object) GeneratedMessageEntity {
	return GeneratedMessageEntity{Object: value.Clone()}
}

type GeneratedMessageGenerationStopped struct{ Object }

func DecodeGeneratedMessageGenerationStopped(value Object) GeneratedMessageGenerationStopped {
	return GeneratedMessageGenerationStopped{Object: value.Clone()}
}

type GeneratedMessageId struct{ Object }

func DecodeGeneratedMessageId(value Object) GeneratedMessageId {
	return GeneratedMessageId{Object: value.Clone()}
}

type GeneratedMessageOrigin struct{ Object }

func DecodeGeneratedMessageOrigin(value Object) GeneratedMessageOrigin {
	return GeneratedMessageOrigin{Object: value.Clone()}
}

type GeneratedMessageOriginChannel struct{ Object }

func DecodeGeneratedMessageOriginChannel(value Object) GeneratedMessageOriginChannel {
	return GeneratedMessageOriginChannel{Object: value.Clone()}
}

type GeneratedMessageOriginChat struct{ Object }

func DecodeGeneratedMessageOriginChat(value Object) GeneratedMessageOriginChat {
	return GeneratedMessageOriginChat{Object: value.Clone()}
}

type GeneratedMessageOriginHiddenUser struct{ Object }

func DecodeGeneratedMessageOriginHiddenUser(value Object) GeneratedMessageOriginHiddenUser {
	return GeneratedMessageOriginHiddenUser{Object: value.Clone()}
}

type GeneratedMessageOriginUser struct{ Object }

func DecodeGeneratedMessageOriginUser(value Object) GeneratedMessageOriginUser {
	return GeneratedMessageOriginUser{Object: value.Clone()}
}

type GeneratedMessageReactionCountUpdated struct{ Object }

func DecodeGeneratedMessageReactionCountUpdated(value Object) GeneratedMessageReactionCountUpdated {
	return GeneratedMessageReactionCountUpdated{Object: value.Clone()}
}

type GeneratedMessageReactionUpdated struct{ Object }

func DecodeGeneratedMessageReactionUpdated(value Object) GeneratedMessageReactionUpdated {
	return GeneratedMessageReactionUpdated{Object: value.Clone()}
}

type GeneratedOrderInfo struct{ Object }

func DecodeGeneratedOrderInfo(value Object) GeneratedOrderInfo {
	return GeneratedOrderInfo{Object: value.Clone()}
}

type GeneratedOwnedGift struct{ Object }

func DecodeGeneratedOwnedGift(value Object) GeneratedOwnedGift {
	return GeneratedOwnedGift{Object: value.Clone()}
}

type GeneratedOwnedGiftRegular struct{ Object }

func DecodeGeneratedOwnedGiftRegular(value Object) GeneratedOwnedGiftRegular {
	return GeneratedOwnedGiftRegular{Object: value.Clone()}
}

type GeneratedOwnedGiftUnique struct{ Object }

func DecodeGeneratedOwnedGiftUnique(value Object) GeneratedOwnedGiftUnique {
	return GeneratedOwnedGiftUnique{Object: value.Clone()}
}

type GeneratedOwnedGifts struct{ Object }

func DecodeGeneratedOwnedGifts(value Object) GeneratedOwnedGifts {
	return GeneratedOwnedGifts{Object: value.Clone()}
}

type GeneratedPaidMedia struct{ Object }

func DecodeGeneratedPaidMedia(value Object) GeneratedPaidMedia {
	return GeneratedPaidMedia{Object: value.Clone()}
}

type GeneratedPaidMediaInfo struct{ Object }

func DecodeGeneratedPaidMediaInfo(value Object) GeneratedPaidMediaInfo {
	return GeneratedPaidMediaInfo{Object: value.Clone()}
}

type GeneratedPaidMediaLivePhoto struct{ Object }

func DecodeGeneratedPaidMediaLivePhoto(value Object) GeneratedPaidMediaLivePhoto {
	return GeneratedPaidMediaLivePhoto{Object: value.Clone()}
}

type GeneratedPaidMediaPhoto struct{ Object }

func DecodeGeneratedPaidMediaPhoto(value Object) GeneratedPaidMediaPhoto {
	return GeneratedPaidMediaPhoto{Object: value.Clone()}
}

type GeneratedPaidMediaPreview struct{ Object }

func DecodeGeneratedPaidMediaPreview(value Object) GeneratedPaidMediaPreview {
	return GeneratedPaidMediaPreview{Object: value.Clone()}
}

type GeneratedPaidMediaPurchased struct{ Object }

func DecodeGeneratedPaidMediaPurchased(value Object) GeneratedPaidMediaPurchased {
	return GeneratedPaidMediaPurchased{Object: value.Clone()}
}

type GeneratedPaidMediaVideo struct{ Object }

func DecodeGeneratedPaidMediaVideo(value Object) GeneratedPaidMediaVideo {
	return GeneratedPaidMediaVideo{Object: value.Clone()}
}

type GeneratedPaidMessagePriceChanged struct{ Object }

func DecodeGeneratedPaidMessagePriceChanged(value Object) GeneratedPaidMessagePriceChanged {
	return GeneratedPaidMessagePriceChanged{Object: value.Clone()}
}

type GeneratedPaidMessagesWaived struct{ Object }

func DecodeGeneratedPaidMessagesWaived(value Object) GeneratedPaidMessagesWaived {
	return GeneratedPaidMessagesWaived{Object: value.Clone()}
}

type GeneratedPassportData struct{ Object }

func DecodeGeneratedPassportData(value Object) GeneratedPassportData {
	return GeneratedPassportData{Object: value.Clone()}
}

type GeneratedPassportElementError struct{ Object }

func DecodeGeneratedPassportElementError(value Object) GeneratedPassportElementError {
	return GeneratedPassportElementError{Object: value.Clone()}
}

type GeneratedPassportElementErrorDataField struct{ Object }

func DecodeGeneratedPassportElementErrorDataField(value Object) GeneratedPassportElementErrorDataField {
	return GeneratedPassportElementErrorDataField{Object: value.Clone()}
}

type GeneratedPassportElementErrorFile struct{ Object }

func DecodeGeneratedPassportElementErrorFile(value Object) GeneratedPassportElementErrorFile {
	return GeneratedPassportElementErrorFile{Object: value.Clone()}
}

type GeneratedPassportElementErrorFiles struct{ Object }

func DecodeGeneratedPassportElementErrorFiles(value Object) GeneratedPassportElementErrorFiles {
	return GeneratedPassportElementErrorFiles{Object: value.Clone()}
}

type GeneratedPassportElementErrorFrontSide struct{ Object }

func DecodeGeneratedPassportElementErrorFrontSide(value Object) GeneratedPassportElementErrorFrontSide {
	return GeneratedPassportElementErrorFrontSide{Object: value.Clone()}
}

type GeneratedPassportElementErrorReverseSide struct{ Object }

func DecodeGeneratedPassportElementErrorReverseSide(value Object) GeneratedPassportElementErrorReverseSide {
	return GeneratedPassportElementErrorReverseSide{Object: value.Clone()}
}

type GeneratedPassportElementErrorSelfie struct{ Object }

func DecodeGeneratedPassportElementErrorSelfie(value Object) GeneratedPassportElementErrorSelfie {
	return GeneratedPassportElementErrorSelfie{Object: value.Clone()}
}

type GeneratedPassportElementErrorTranslationFile struct{ Object }

func DecodeGeneratedPassportElementErrorTranslationFile(value Object) GeneratedPassportElementErrorTranslationFile {
	return GeneratedPassportElementErrorTranslationFile{Object: value.Clone()}
}

type GeneratedPassportElementErrorTranslationFiles struct{ Object }

func DecodeGeneratedPassportElementErrorTranslationFiles(value Object) GeneratedPassportElementErrorTranslationFiles {
	return GeneratedPassportElementErrorTranslationFiles{Object: value.Clone()}
}

type GeneratedPassportElementErrorUnspecified struct{ Object }

func DecodeGeneratedPassportElementErrorUnspecified(value Object) GeneratedPassportElementErrorUnspecified {
	return GeneratedPassportElementErrorUnspecified{Object: value.Clone()}
}

type GeneratedPassportFile struct{ Object }

func DecodeGeneratedPassportFile(value Object) GeneratedPassportFile {
	return GeneratedPassportFile{Object: value.Clone()}
}

type GeneratedPhotoSize struct{ Object }

func DecodeGeneratedPhotoSize(value Object) GeneratedPhotoSize {
	return GeneratedPhotoSize{Object: value.Clone()}
}

type GeneratedPoll struct{ Object }

func DecodeGeneratedPoll(value Object) GeneratedPoll { return GeneratedPoll{Object: value.Clone()} }

type GeneratedPollAnswer struct{ Object }

func DecodeGeneratedPollAnswer(value Object) GeneratedPollAnswer {
	return GeneratedPollAnswer{Object: value.Clone()}
}

type GeneratedPollMedia struct{ Object }

func DecodeGeneratedPollMedia(value Object) GeneratedPollMedia {
	return GeneratedPollMedia{Object: value.Clone()}
}

type GeneratedPollOption struct{ Object }

func DecodeGeneratedPollOption(value Object) GeneratedPollOption {
	return GeneratedPollOption{Object: value.Clone()}
}

type GeneratedPollOptionAdded struct{ Object }

func DecodeGeneratedPollOptionAdded(value Object) GeneratedPollOptionAdded {
	return GeneratedPollOptionAdded{Object: value.Clone()}
}

type GeneratedPollOptionDeleted struct{ Object }

func DecodeGeneratedPollOptionDeleted(value Object) GeneratedPollOptionDeleted {
	return GeneratedPollOptionDeleted{Object: value.Clone()}
}

type GeneratedPreCheckoutQuery struct{ Object }

func DecodeGeneratedPreCheckoutQuery(value Object) GeneratedPreCheckoutQuery {
	return GeneratedPreCheckoutQuery{Object: value.Clone()}
}

type GeneratedPreparedInlineMessage struct{ Object }

func DecodeGeneratedPreparedInlineMessage(value Object) GeneratedPreparedInlineMessage {
	return GeneratedPreparedInlineMessage{Object: value.Clone()}
}

type GeneratedPreparedKeyboardButton struct{ Object }

func DecodeGeneratedPreparedKeyboardButton(value Object) GeneratedPreparedKeyboardButton {
	return GeneratedPreparedKeyboardButton{Object: value.Clone()}
}

type GeneratedProximityAlertTriggered struct{ Object }

func DecodeGeneratedProximityAlertTriggered(value Object) GeneratedProximityAlertTriggered {
	return GeneratedProximityAlertTriggered{Object: value.Clone()}
}

type GeneratedReactionCount struct{ Object }

func DecodeGeneratedReactionCount(value Object) GeneratedReactionCount {
	return GeneratedReactionCount{Object: value.Clone()}
}

type GeneratedReactionType struct{ Object }

func DecodeGeneratedReactionType(value Object) GeneratedReactionType {
	return GeneratedReactionType{Object: value.Clone()}
}

type GeneratedReactionTypeCustomEmoji struct{ Object }

func DecodeGeneratedReactionTypeCustomEmoji(value Object) GeneratedReactionTypeCustomEmoji {
	return GeneratedReactionTypeCustomEmoji{Object: value.Clone()}
}

type GeneratedReactionTypeEmoji struct{ Object }

func DecodeGeneratedReactionTypeEmoji(value Object) GeneratedReactionTypeEmoji {
	return GeneratedReactionTypeEmoji{Object: value.Clone()}
}

type GeneratedReactionTypePaid struct{ Object }

func DecodeGeneratedReactionTypePaid(value Object) GeneratedReactionTypePaid {
	return GeneratedReactionTypePaid{Object: value.Clone()}
}

type GeneratedRefundedPayment struct{ Object }

func DecodeGeneratedRefundedPayment(value Object) GeneratedRefundedPayment {
	return GeneratedRefundedPayment{Object: value.Clone()}
}

type GeneratedReplyKeyboardMarkup struct{ Object }

func DecodeGeneratedReplyKeyboardMarkup(value Object) GeneratedReplyKeyboardMarkup {
	return GeneratedReplyKeyboardMarkup{Object: value.Clone()}
}

type GeneratedReplyKeyboardRemove struct{ Object }

func DecodeGeneratedReplyKeyboardRemove(value Object) GeneratedReplyKeyboardRemove {
	return GeneratedReplyKeyboardRemove{Object: value.Clone()}
}

type GeneratedReplyParameters struct{ Object }

func DecodeGeneratedReplyParameters(value Object) GeneratedReplyParameters {
	return GeneratedReplyParameters{Object: value.Clone()}
}

type GeneratedResponseParameters struct{ Object }

func DecodeGeneratedResponseParameters(value Object) GeneratedResponseParameters {
	return GeneratedResponseParameters{Object: value.Clone()}
}

type GeneratedRevenueWithdrawalState struct{ Object }

func DecodeGeneratedRevenueWithdrawalState(value Object) GeneratedRevenueWithdrawalState {
	return GeneratedRevenueWithdrawalState{Object: value.Clone()}
}

type GeneratedRevenueWithdrawalStateFailed struct{ Object }

func DecodeGeneratedRevenueWithdrawalStateFailed(value Object) GeneratedRevenueWithdrawalStateFailed {
	return GeneratedRevenueWithdrawalStateFailed{Object: value.Clone()}
}

type GeneratedRevenueWithdrawalStatePending struct{ Object }

func DecodeGeneratedRevenueWithdrawalStatePending(value Object) GeneratedRevenueWithdrawalStatePending {
	return GeneratedRevenueWithdrawalStatePending{Object: value.Clone()}
}

type GeneratedRevenueWithdrawalStateSucceeded struct{ Object }

func DecodeGeneratedRevenueWithdrawalStateSucceeded(value Object) GeneratedRevenueWithdrawalStateSucceeded {
	return GeneratedRevenueWithdrawalStateSucceeded{Object: value.Clone()}
}

type GeneratedRichBlock struct{ Object }

func DecodeGeneratedRichBlock(value Object) GeneratedRichBlock {
	return GeneratedRichBlock{Object: value.Clone()}
}

type GeneratedRichBlockAnchor struct{ Object }

func DecodeGeneratedRichBlockAnchor(value Object) GeneratedRichBlockAnchor {
	return GeneratedRichBlockAnchor{Object: value.Clone()}
}

type GeneratedRichBlockAnimation struct{ Object }

func DecodeGeneratedRichBlockAnimation(value Object) GeneratedRichBlockAnimation {
	return GeneratedRichBlockAnimation{Object: value.Clone()}
}

type GeneratedRichBlockAudio struct{ Object }

func DecodeGeneratedRichBlockAudio(value Object) GeneratedRichBlockAudio {
	return GeneratedRichBlockAudio{Object: value.Clone()}
}

type GeneratedRichBlockBlockQuotation struct{ Object }

func DecodeGeneratedRichBlockBlockQuotation(value Object) GeneratedRichBlockBlockQuotation {
	return GeneratedRichBlockBlockQuotation{Object: value.Clone()}
}

type GeneratedRichBlockButtons struct{ Object }

func DecodeGeneratedRichBlockButtons(value Object) GeneratedRichBlockButtons {
	return GeneratedRichBlockButtons{Object: value.Clone()}
}

type GeneratedRichBlockCaption struct{ Object }

func DecodeGeneratedRichBlockCaption(value Object) GeneratedRichBlockCaption {
	return GeneratedRichBlockCaption{Object: value.Clone()}
}

type GeneratedRichBlockCollage struct{ Object }

func DecodeGeneratedRichBlockCollage(value Object) GeneratedRichBlockCollage {
	return GeneratedRichBlockCollage{Object: value.Clone()}
}

type GeneratedRichBlockDetails struct{ Object }

func DecodeGeneratedRichBlockDetails(value Object) GeneratedRichBlockDetails {
	return GeneratedRichBlockDetails{Object: value.Clone()}
}

type GeneratedRichBlockDivider struct{ Object }

func DecodeGeneratedRichBlockDivider(value Object) GeneratedRichBlockDivider {
	return GeneratedRichBlockDivider{Object: value.Clone()}
}

type GeneratedRichBlockDocument struct{ Object }

func DecodeGeneratedRichBlockDocument(value Object) GeneratedRichBlockDocument {
	return GeneratedRichBlockDocument{Object: value.Clone()}
}

type GeneratedRichBlockExpandableBlockQuotation struct{ Object }

func DecodeGeneratedRichBlockExpandableBlockQuotation(value Object) GeneratedRichBlockExpandableBlockQuotation {
	return GeneratedRichBlockExpandableBlockQuotation{Object: value.Clone()}
}

type GeneratedRichBlockFooter struct{ Object }

func DecodeGeneratedRichBlockFooter(value Object) GeneratedRichBlockFooter {
	return GeneratedRichBlockFooter{Object: value.Clone()}
}

type GeneratedRichBlockList struct{ Object }

func DecodeGeneratedRichBlockList(value Object) GeneratedRichBlockList {
	return GeneratedRichBlockList{Object: value.Clone()}
}

type GeneratedRichBlockListItem struct{ Object }

func DecodeGeneratedRichBlockListItem(value Object) GeneratedRichBlockListItem {
	return GeneratedRichBlockListItem{Object: value.Clone()}
}

type GeneratedRichBlockMap struct{ Object }

func DecodeGeneratedRichBlockMap(value Object) GeneratedRichBlockMap {
	return GeneratedRichBlockMap{Object: value.Clone()}
}

type GeneratedRichBlockMathematicalExpression struct{ Object }

func DecodeGeneratedRichBlockMathematicalExpression(value Object) GeneratedRichBlockMathematicalExpression {
	return GeneratedRichBlockMathematicalExpression{Object: value.Clone()}
}

type GeneratedRichBlockParagraph struct{ Object }

func DecodeGeneratedRichBlockParagraph(value Object) GeneratedRichBlockParagraph {
	return GeneratedRichBlockParagraph{Object: value.Clone()}
}

type GeneratedRichBlockPhoto struct{ Object }

func DecodeGeneratedRichBlockPhoto(value Object) GeneratedRichBlockPhoto {
	return GeneratedRichBlockPhoto{Object: value.Clone()}
}

type GeneratedRichBlockPreformatted struct{ Object }

func DecodeGeneratedRichBlockPreformatted(value Object) GeneratedRichBlockPreformatted {
	return GeneratedRichBlockPreformatted{Object: value.Clone()}
}

type GeneratedRichBlockPullQuotation struct{ Object }

func DecodeGeneratedRichBlockPullQuotation(value Object) GeneratedRichBlockPullQuotation {
	return GeneratedRichBlockPullQuotation{Object: value.Clone()}
}

type GeneratedRichBlockSectionHeading struct{ Object }

func DecodeGeneratedRichBlockSectionHeading(value Object) GeneratedRichBlockSectionHeading {
	return GeneratedRichBlockSectionHeading{Object: value.Clone()}
}

type GeneratedRichBlockSlideshow struct{ Object }

func DecodeGeneratedRichBlockSlideshow(value Object) GeneratedRichBlockSlideshow {
	return GeneratedRichBlockSlideshow{Object: value.Clone()}
}

type GeneratedRichBlockTable struct{ Object }

func DecodeGeneratedRichBlockTable(value Object) GeneratedRichBlockTable {
	return GeneratedRichBlockTable{Object: value.Clone()}
}

type GeneratedRichBlockTableCell struct{ Object }

func DecodeGeneratedRichBlockTableCell(value Object) GeneratedRichBlockTableCell {
	return GeneratedRichBlockTableCell{Object: value.Clone()}
}

type GeneratedRichBlockThinking struct{ Object }

func DecodeGeneratedRichBlockThinking(value Object) GeneratedRichBlockThinking {
	return GeneratedRichBlockThinking{Object: value.Clone()}
}

type GeneratedRichBlockVideo struct{ Object }

func DecodeGeneratedRichBlockVideo(value Object) GeneratedRichBlockVideo {
	return GeneratedRichBlockVideo{Object: value.Clone()}
}

type GeneratedRichBlockVoiceNote struct{ Object }

func DecodeGeneratedRichBlockVoiceNote(value Object) GeneratedRichBlockVoiceNote {
	return GeneratedRichBlockVoiceNote{Object: value.Clone()}
}

type GeneratedRichMessage struct{ Object }

func DecodeGeneratedRichMessage(value Object) GeneratedRichMessage {
	return GeneratedRichMessage{Object: value.Clone()}
}

type GeneratedRichMessageButton struct{ Object }

func DecodeGeneratedRichMessageButton(value Object) GeneratedRichMessageButton {
	return GeneratedRichMessageButton{Object: value.Clone()}
}

type GeneratedRichText struct{ Object }

func DecodeGeneratedRichText(value Object) GeneratedRichText {
	return GeneratedRichText{Object: value.Clone()}
}

type GeneratedRichTextAnchor struct{ Object }

func DecodeGeneratedRichTextAnchor(value Object) GeneratedRichTextAnchor {
	return GeneratedRichTextAnchor{Object: value.Clone()}
}

type GeneratedRichTextAnchorLink struct{ Object }

func DecodeGeneratedRichTextAnchorLink(value Object) GeneratedRichTextAnchorLink {
	return GeneratedRichTextAnchorLink{Object: value.Clone()}
}

type GeneratedRichTextBankCardNumber struct{ Object }

func DecodeGeneratedRichTextBankCardNumber(value Object) GeneratedRichTextBankCardNumber {
	return GeneratedRichTextBankCardNumber{Object: value.Clone()}
}

type GeneratedRichTextBold struct{ Object }

func DecodeGeneratedRichTextBold(value Object) GeneratedRichTextBold {
	return GeneratedRichTextBold{Object: value.Clone()}
}

type GeneratedRichTextBotCommand struct{ Object }

func DecodeGeneratedRichTextBotCommand(value Object) GeneratedRichTextBotCommand {
	return GeneratedRichTextBotCommand{Object: value.Clone()}
}

type GeneratedRichTextButton struct{ Object }

func DecodeGeneratedRichTextButton(value Object) GeneratedRichTextButton {
	return GeneratedRichTextButton{Object: value.Clone()}
}

type GeneratedRichTextCashtag struct{ Object }

func DecodeGeneratedRichTextCashtag(value Object) GeneratedRichTextCashtag {
	return GeneratedRichTextCashtag{Object: value.Clone()}
}

type GeneratedRichTextCode struct{ Object }

func DecodeGeneratedRichTextCode(value Object) GeneratedRichTextCode {
	return GeneratedRichTextCode{Object: value.Clone()}
}

type GeneratedRichTextCustomEmoji struct{ Object }

func DecodeGeneratedRichTextCustomEmoji(value Object) GeneratedRichTextCustomEmoji {
	return GeneratedRichTextCustomEmoji{Object: value.Clone()}
}

type GeneratedRichTextDateTime struct{ Object }

func DecodeGeneratedRichTextDateTime(value Object) GeneratedRichTextDateTime {
	return GeneratedRichTextDateTime{Object: value.Clone()}
}

type GeneratedRichTextEmailAddress struct{ Object }

func DecodeGeneratedRichTextEmailAddress(value Object) GeneratedRichTextEmailAddress {
	return GeneratedRichTextEmailAddress{Object: value.Clone()}
}

type GeneratedRichTextHashtag struct{ Object }

func DecodeGeneratedRichTextHashtag(value Object) GeneratedRichTextHashtag {
	return GeneratedRichTextHashtag{Object: value.Clone()}
}

type GeneratedRichTextItalic struct{ Object }

func DecodeGeneratedRichTextItalic(value Object) GeneratedRichTextItalic {
	return GeneratedRichTextItalic{Object: value.Clone()}
}

type GeneratedRichTextMarked struct{ Object }

func DecodeGeneratedRichTextMarked(value Object) GeneratedRichTextMarked {
	return GeneratedRichTextMarked{Object: value.Clone()}
}

type GeneratedRichTextMathematicalExpression struct{ Object }

func DecodeGeneratedRichTextMathematicalExpression(value Object) GeneratedRichTextMathematicalExpression {
	return GeneratedRichTextMathematicalExpression{Object: value.Clone()}
}

type GeneratedRichTextMention struct{ Object }

func DecodeGeneratedRichTextMention(value Object) GeneratedRichTextMention {
	return GeneratedRichTextMention{Object: value.Clone()}
}

type GeneratedRichTextPhoneNumber struct{ Object }

func DecodeGeneratedRichTextPhoneNumber(value Object) GeneratedRichTextPhoneNumber {
	return GeneratedRichTextPhoneNumber{Object: value.Clone()}
}

type GeneratedRichTextReference struct{ Object }

func DecodeGeneratedRichTextReference(value Object) GeneratedRichTextReference {
	return GeneratedRichTextReference{Object: value.Clone()}
}

type GeneratedRichTextReferenceLink struct{ Object }

func DecodeGeneratedRichTextReferenceLink(value Object) GeneratedRichTextReferenceLink {
	return GeneratedRichTextReferenceLink{Object: value.Clone()}
}

type GeneratedRichTextSpoiler struct{ Object }

func DecodeGeneratedRichTextSpoiler(value Object) GeneratedRichTextSpoiler {
	return GeneratedRichTextSpoiler{Object: value.Clone()}
}

type GeneratedRichTextStrikethrough struct{ Object }

func DecodeGeneratedRichTextStrikethrough(value Object) GeneratedRichTextStrikethrough {
	return GeneratedRichTextStrikethrough{Object: value.Clone()}
}

type GeneratedRichTextSubscript struct{ Object }

func DecodeGeneratedRichTextSubscript(value Object) GeneratedRichTextSubscript {
	return GeneratedRichTextSubscript{Object: value.Clone()}
}

type GeneratedRichTextSuperscript struct{ Object }

func DecodeGeneratedRichTextSuperscript(value Object) GeneratedRichTextSuperscript {
	return GeneratedRichTextSuperscript{Object: value.Clone()}
}

type GeneratedRichTextTextMention struct{ Object }

func DecodeGeneratedRichTextTextMention(value Object) GeneratedRichTextTextMention {
	return GeneratedRichTextTextMention{Object: value.Clone()}
}

type GeneratedRichTextTonAddress struct{ Object }

func DecodeGeneratedRichTextTonAddress(value Object) GeneratedRichTextTonAddress {
	return GeneratedRichTextTonAddress{Object: value.Clone()}
}

type GeneratedRichTextUnderline struct{ Object }

func DecodeGeneratedRichTextUnderline(value Object) GeneratedRichTextUnderline {
	return GeneratedRichTextUnderline{Object: value.Clone()}
}

type GeneratedRichTextUrl struct{ Object }

func DecodeGeneratedRichTextUrl(value Object) GeneratedRichTextUrl {
	return GeneratedRichTextUrl{Object: value.Clone()}
}

type GeneratedSentGuestMessage struct{ Object }

func DecodeGeneratedSentGuestMessage(value Object) GeneratedSentGuestMessage {
	return GeneratedSentGuestMessage{Object: value.Clone()}
}

type GeneratedSentWebAppMessage struct{ Object }

func DecodeGeneratedSentWebAppMessage(value Object) GeneratedSentWebAppMessage {
	return GeneratedSentWebAppMessage{Object: value.Clone()}
}

type GeneratedSharedUser struct{ Object }

func DecodeGeneratedSharedUser(value Object) GeneratedSharedUser {
	return GeneratedSharedUser{Object: value.Clone()}
}

type GeneratedSharedWidgetQuery struct{ Object }

func DecodeGeneratedSharedWidgetQuery(value Object) GeneratedSharedWidgetQuery {
	return GeneratedSharedWidgetQuery{Object: value.Clone()}
}

type GeneratedShippingAddress struct{ Object }

func DecodeGeneratedShippingAddress(value Object) GeneratedShippingAddress {
	return GeneratedShippingAddress{Object: value.Clone()}
}

type GeneratedShippingOption struct{ Object }

func DecodeGeneratedShippingOption(value Object) GeneratedShippingOption {
	return GeneratedShippingOption{Object: value.Clone()}
}

type GeneratedShippingQuery struct{ Object }

func DecodeGeneratedShippingQuery(value Object) GeneratedShippingQuery {
	return GeneratedShippingQuery{Object: value.Clone()}
}

type GeneratedStarAmount struct{ Object }

func DecodeGeneratedStarAmount(value Object) GeneratedStarAmount {
	return GeneratedStarAmount{Object: value.Clone()}
}

type GeneratedStarTransaction struct{ Object }

func DecodeGeneratedStarTransaction(value Object) GeneratedStarTransaction {
	return GeneratedStarTransaction{Object: value.Clone()}
}

type GeneratedStarTransactions struct{ Object }

func DecodeGeneratedStarTransactions(value Object) GeneratedStarTransactions {
	return GeneratedStarTransactions{Object: value.Clone()}
}

type GeneratedSticker struct{ Object }

func DecodeGeneratedSticker(value Object) GeneratedSticker {
	return GeneratedSticker{Object: value.Clone()}
}

type GeneratedStickerSet struct{ Object }

func DecodeGeneratedStickerSet(value Object) GeneratedStickerSet {
	return GeneratedStickerSet{Object: value.Clone()}
}

type GeneratedStory struct{ Object }

func DecodeGeneratedStory(value Object) GeneratedStory { return GeneratedStory{Object: value.Clone()} }

type GeneratedStoryArea struct{ Object }

func DecodeGeneratedStoryArea(value Object) GeneratedStoryArea {
	return GeneratedStoryArea{Object: value.Clone()}
}

type GeneratedStoryAreaType struct{ Object }

func DecodeGeneratedStoryAreaType(value Object) GeneratedStoryAreaType {
	return GeneratedStoryAreaType{Object: value.Clone()}
}

type GeneratedStoryAreaTypeLink struct{ Object }

func DecodeGeneratedStoryAreaTypeLink(value Object) GeneratedStoryAreaTypeLink {
	return GeneratedStoryAreaTypeLink{Object: value.Clone()}
}

type GeneratedStoryAreaTypeLocation struct{ Object }

func DecodeGeneratedStoryAreaTypeLocation(value Object) GeneratedStoryAreaTypeLocation {
	return GeneratedStoryAreaTypeLocation{Object: value.Clone()}
}

type GeneratedStoryAreaTypeSuggestedReaction struct{ Object }

func DecodeGeneratedStoryAreaTypeSuggestedReaction(value Object) GeneratedStoryAreaTypeSuggestedReaction {
	return GeneratedStoryAreaTypeSuggestedReaction{Object: value.Clone()}
}

type GeneratedStoryAreaTypeUniqueGift struct{ Object }

func DecodeGeneratedStoryAreaTypeUniqueGift(value Object) GeneratedStoryAreaTypeUniqueGift {
	return GeneratedStoryAreaTypeUniqueGift{Object: value.Clone()}
}

type GeneratedStoryAreaTypeWeather struct{ Object }

func DecodeGeneratedStoryAreaTypeWeather(value Object) GeneratedStoryAreaTypeWeather {
	return GeneratedStoryAreaTypeWeather{Object: value.Clone()}
}

type GeneratedSuccessfulPayment struct{ Object }

func DecodeGeneratedSuccessfulPayment(value Object) GeneratedSuccessfulPayment {
	return GeneratedSuccessfulPayment{Object: value.Clone()}
}

type GeneratedSuggestedPostApprovalFailed struct{ Object }

func DecodeGeneratedSuggestedPostApprovalFailed(value Object) GeneratedSuggestedPostApprovalFailed {
	return GeneratedSuggestedPostApprovalFailed{Object: value.Clone()}
}

type GeneratedSuggestedPostApproved struct{ Object }

func DecodeGeneratedSuggestedPostApproved(value Object) GeneratedSuggestedPostApproved {
	return GeneratedSuggestedPostApproved{Object: value.Clone()}
}

type GeneratedSuggestedPostDeclined struct{ Object }

func DecodeGeneratedSuggestedPostDeclined(value Object) GeneratedSuggestedPostDeclined {
	return GeneratedSuggestedPostDeclined{Object: value.Clone()}
}

type GeneratedSuggestedPostInfo struct{ Object }

func DecodeGeneratedSuggestedPostInfo(value Object) GeneratedSuggestedPostInfo {
	return GeneratedSuggestedPostInfo{Object: value.Clone()}
}

type GeneratedSuggestedPostPaid struct{ Object }

func DecodeGeneratedSuggestedPostPaid(value Object) GeneratedSuggestedPostPaid {
	return GeneratedSuggestedPostPaid{Object: value.Clone()}
}

type GeneratedSuggestedPostParameters struct{ Object }

func DecodeGeneratedSuggestedPostParameters(value Object) GeneratedSuggestedPostParameters {
	return GeneratedSuggestedPostParameters{Object: value.Clone()}
}

type GeneratedSuggestedPostPrice struct{ Object }

func DecodeGeneratedSuggestedPostPrice(value Object) GeneratedSuggestedPostPrice {
	return GeneratedSuggestedPostPrice{Object: value.Clone()}
}

type GeneratedSuggestedPostRefunded struct{ Object }

func DecodeGeneratedSuggestedPostRefunded(value Object) GeneratedSuggestedPostRefunded {
	return GeneratedSuggestedPostRefunded{Object: value.Clone()}
}

type GeneratedSwitchInlineQueryChosenChat struct{ Object }

func DecodeGeneratedSwitchInlineQueryChosenChat(value Object) GeneratedSwitchInlineQueryChosenChat {
	return GeneratedSwitchInlineQueryChosenChat{Object: value.Clone()}
}

type GeneratedTextQuote struct{ Object }

func DecodeGeneratedTextQuote(value Object) GeneratedTextQuote {
	return GeneratedTextQuote{Object: value.Clone()}
}

type GeneratedTonNft struct{ Object }

func DecodeGeneratedTonNft(value Object) GeneratedTonNft {
	return GeneratedTonNft{Object: value.Clone()}
}

type GeneratedTonNftAttribute struct{ Object }

func DecodeGeneratedTonNftAttribute(value Object) GeneratedTonNftAttribute {
	return GeneratedTonNftAttribute{Object: value.Clone()}
}

type GeneratedTonWalletCard struct{ Object }

func DecodeGeneratedTonWalletCard(value Object) GeneratedTonWalletCard {
	return GeneratedTonWalletCard{Object: value.Clone()}
}

type GeneratedTonWalletCardSticker struct{ Object }

func DecodeGeneratedTonWalletCardSticker(value Object) GeneratedTonWalletCardSticker {
	return GeneratedTonWalletCardSticker{Object: value.Clone()}
}

type GeneratedTonWalletTransfer struct{ Object }

func DecodeGeneratedTonWalletTransfer(value Object) GeneratedTonWalletTransfer {
	return GeneratedTonWalletTransfer{Object: value.Clone()}
}

type GeneratedTransactionPartner struct{ Object }

func DecodeGeneratedTransactionPartner(value Object) GeneratedTransactionPartner {
	return GeneratedTransactionPartner{Object: value.Clone()}
}

type GeneratedTransactionPartnerAffiliateProgram struct{ Object }

func DecodeGeneratedTransactionPartnerAffiliateProgram(value Object) GeneratedTransactionPartnerAffiliateProgram {
	return GeneratedTransactionPartnerAffiliateProgram{Object: value.Clone()}
}

type GeneratedTransactionPartnerChat struct{ Object }

func DecodeGeneratedTransactionPartnerChat(value Object) GeneratedTransactionPartnerChat {
	return GeneratedTransactionPartnerChat{Object: value.Clone()}
}

type GeneratedTransactionPartnerFragment struct{ Object }

func DecodeGeneratedTransactionPartnerFragment(value Object) GeneratedTransactionPartnerFragment {
	return GeneratedTransactionPartnerFragment{Object: value.Clone()}
}

type GeneratedTransactionPartnerOther struct{ Object }

func DecodeGeneratedTransactionPartnerOther(value Object) GeneratedTransactionPartnerOther {
	return GeneratedTransactionPartnerOther{Object: value.Clone()}
}

type GeneratedTransactionPartnerTelegramAds struct{ Object }

func DecodeGeneratedTransactionPartnerTelegramAds(value Object) GeneratedTransactionPartnerTelegramAds {
	return GeneratedTransactionPartnerTelegramAds{Object: value.Clone()}
}

type GeneratedTransactionPartnerTelegramApi struct{ Object }

func DecodeGeneratedTransactionPartnerTelegramApi(value Object) GeneratedTransactionPartnerTelegramApi {
	return GeneratedTransactionPartnerTelegramApi{Object: value.Clone()}
}

type GeneratedTransactionPartnerUser struct{ Object }

func DecodeGeneratedTransactionPartnerUser(value Object) GeneratedTransactionPartnerUser {
	return GeneratedTransactionPartnerUser{Object: value.Clone()}
}

type GeneratedUniqueGift struct{ Object }

func DecodeGeneratedUniqueGift(value Object) GeneratedUniqueGift {
	return GeneratedUniqueGift{Object: value.Clone()}
}

type GeneratedUniqueGiftBackdrop struct{ Object }

func DecodeGeneratedUniqueGiftBackdrop(value Object) GeneratedUniqueGiftBackdrop {
	return GeneratedUniqueGiftBackdrop{Object: value.Clone()}
}

type GeneratedUniqueGiftBackdropColors struct{ Object }

func DecodeGeneratedUniqueGiftBackdropColors(value Object) GeneratedUniqueGiftBackdropColors {
	return GeneratedUniqueGiftBackdropColors{Object: value.Clone()}
}

type GeneratedUniqueGiftColors struct{ Object }

func DecodeGeneratedUniqueGiftColors(value Object) GeneratedUniqueGiftColors {
	return GeneratedUniqueGiftColors{Object: value.Clone()}
}

type GeneratedUniqueGiftInfo struct{ Object }

func DecodeGeneratedUniqueGiftInfo(value Object) GeneratedUniqueGiftInfo {
	return GeneratedUniqueGiftInfo{Object: value.Clone()}
}

type GeneratedUniqueGiftModel struct{ Object }

func DecodeGeneratedUniqueGiftModel(value Object) GeneratedUniqueGiftModel {
	return GeneratedUniqueGiftModel{Object: value.Clone()}
}

type GeneratedUniqueGiftSymbol struct{ Object }

func DecodeGeneratedUniqueGiftSymbol(value Object) GeneratedUniqueGiftSymbol {
	return GeneratedUniqueGiftSymbol{Object: value.Clone()}
}

type GeneratedUpdate struct{ Object }

func DecodeGeneratedUpdate(value Object) GeneratedUpdate {
	return GeneratedUpdate{Object: value.Clone()}
}

type GeneratedUser struct{ Object }

func DecodeGeneratedUser(value Object) GeneratedUser { return GeneratedUser{Object: value.Clone()} }

type GeneratedUserChatBoosts struct{ Object }

func DecodeGeneratedUserChatBoosts(value Object) GeneratedUserChatBoosts {
	return GeneratedUserChatBoosts{Object: value.Clone()}
}

type GeneratedUserProfileAudios struct{ Object }

func DecodeGeneratedUserProfileAudios(value Object) GeneratedUserProfileAudios {
	return GeneratedUserProfileAudios{Object: value.Clone()}
}

type GeneratedUserProfilePhotos struct{ Object }

func DecodeGeneratedUserProfilePhotos(value Object) GeneratedUserProfilePhotos {
	return GeneratedUserProfilePhotos{Object: value.Clone()}
}

type GeneratedUserRating struct{ Object }

func DecodeGeneratedUserRating(value Object) GeneratedUserRating {
	return GeneratedUserRating{Object: value.Clone()}
}

type GeneratedUsersShared struct{ Object }

func DecodeGeneratedUsersShared(value Object) GeneratedUsersShared {
	return GeneratedUsersShared{Object: value.Clone()}
}

type GeneratedVenue struct{ Object }

func DecodeGeneratedVenue(value Object) GeneratedVenue { return GeneratedVenue{Object: value.Clone()} }

type GeneratedVideo struct{ Object }

func DecodeGeneratedVideo(value Object) GeneratedVideo { return GeneratedVideo{Object: value.Clone()} }

type GeneratedVideoChatEnded struct{ Object }

func DecodeGeneratedVideoChatEnded(value Object) GeneratedVideoChatEnded {
	return GeneratedVideoChatEnded{Object: value.Clone()}
}

type GeneratedVideoChatParticipantsInvited struct{ Object }

func DecodeGeneratedVideoChatParticipantsInvited(value Object) GeneratedVideoChatParticipantsInvited {
	return GeneratedVideoChatParticipantsInvited{Object: value.Clone()}
}

type GeneratedVideoChatScheduled struct{ Object }

func DecodeGeneratedVideoChatScheduled(value Object) GeneratedVideoChatScheduled {
	return GeneratedVideoChatScheduled{Object: value.Clone()}
}

type GeneratedVideoChatStarted struct{ Object }

func DecodeGeneratedVideoChatStarted(value Object) GeneratedVideoChatStarted {
	return GeneratedVideoChatStarted{Object: value.Clone()}
}

type GeneratedVideoNote struct{ Object }

func DecodeGeneratedVideoNote(value Object) GeneratedVideoNote {
	return GeneratedVideoNote{Object: value.Clone()}
}

type GeneratedVideoQuality struct{ Object }

func DecodeGeneratedVideoQuality(value Object) GeneratedVideoQuality {
	return GeneratedVideoQuality{Object: value.Clone()}
}

type GeneratedVoice struct{ Object }

func DecodeGeneratedVoice(value Object) GeneratedVoice { return GeneratedVoice{Object: value.Clone()} }

type GeneratedWebAppData struct{ Object }

func DecodeGeneratedWebAppData(value Object) GeneratedWebAppData {
	return GeneratedWebAppData{Object: value.Clone()}
}

type GeneratedWebAppInfo struct{ Object }

func DecodeGeneratedWebAppInfo(value Object) GeneratedWebAppInfo {
	return GeneratedWebAppInfo{Object: value.Clone()}
}

type GeneratedWebhookInfo struct{ Object }

func DecodeGeneratedWebhookInfo(value Object) GeneratedWebhookInfo {
	return GeneratedWebhookInfo{Object: value.Clone()}
}

type GeneratedWidget struct{ Object }

func DecodeGeneratedWidget(value Object) GeneratedWidget {
	return GeneratedWidget{Object: value.Clone()}
}

type GeneratedWidgetQuery struct{ Object }

func DecodeGeneratedWidgetQuery(value Object) GeneratedWidgetQuery {
	return GeneratedWidgetQuery{Object: value.Clone()}
}

type GeneratedWidgetQueryType struct{ Object }

func DecodeGeneratedWidgetQueryType(value Object) GeneratedWidgetQueryType {
	return GeneratedWidgetQueryType{Object: value.Clone()}
}

type GeneratedWidgetQueryTypeData struct{ Object }

func DecodeGeneratedWidgetQueryTypeData(value Object) GeneratedWidgetQueryTypeData {
	return GeneratedWidgetQueryTypeData{Object: value.Clone()}
}

type GeneratedWidgetQueryTypeSentTransaction struct{ Object }

func DecodeGeneratedWidgetQueryTypeSentTransaction(value Object) GeneratedWidgetQueryTypeSentTransaction {
	return GeneratedWidgetQueryTypeSentTransaction{Object: value.Clone()}
}

type GeneratedWidgetQueryTypeSignData struct{ Object }

func DecodeGeneratedWidgetQueryTypeSignData(value Object) GeneratedWidgetQueryTypeSignData {
	return GeneratedWidgetQueryTypeSignData{Object: value.Clone()}
}

type GeneratedWidgetQueryWallet struct{ Object }

func DecodeGeneratedWidgetQueryWallet(value Object) GeneratedWidgetQueryWallet {
	return GeneratedWidgetQueryWallet{Object: value.Clone()}
}

type GeneratedWriteAccessAllowed struct{ Object }

func DecodeGeneratedWriteAccessAllowed(value Object) GeneratedWriteAccessAllowed {
	return GeneratedWriteAccessAllowed{Object: value.Clone()}
}

type AddStickerToSetParams struct {
	Name    string `json:"name"`
	Sticker any    `json:"sticker"`
	UserID  int64  `json:"user_id"`
}

func (x AddStickerToSetParams) Params() Params {
	result := Params{}
	result["name"] = x.Name
	result["sticker"] = x.Sticker
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) AddStickerToSet(ctx context.Context, params AddStickerToSetParams) (Result, error) {
	return x.call(ctx, "addStickerToSet", params.Params())
}

type AnswerCallbackQueryParams struct {
	CacheTime       *int64  `json:"cache_time,omitempty"`
	CallbackQueryID string  `json:"callback_query_id"`
	ShowAlert       *bool   `json:"show_alert,omitempty"`
	Text            *string `json:"text,omitempty"`
	URL             *string `json:"url,omitempty"`
}

func (x AnswerCallbackQueryParams) Params() Params {
	result := Params{}
	if x.CacheTime != nil {
		result["cache_time"] = *x.CacheTime
	}
	result["callback_query_id"] = x.CallbackQueryID
	if x.ShowAlert != nil {
		result["show_alert"] = *x.ShowAlert
	}
	if x.Text != nil {
		result["text"] = *x.Text
	}
	if x.URL != nil {
		result["url"] = *x.URL
	}
	return result
}
func (x GeneratedClient) AnswerCallbackQuery(ctx context.Context, params AnswerCallbackQueryParams) (Result, error) {
	return x.call(ctx, "answerCallbackQuery", params.Params())
}

type AnswerChatJoinRequestQueryParams struct {
	ChatJoinRequestQueryID string `json:"chat_join_request_query_id"`
	Result                 string `json:"result"`
}

func (x AnswerChatJoinRequestQueryParams) Params() Params {
	result := Params{}
	result["chat_join_request_query_id"] = x.ChatJoinRequestQueryID
	result["result"] = x.Result
	return result
}
func (x GeneratedClient) AnswerChatJoinRequestQuery(ctx context.Context, params AnswerChatJoinRequestQueryParams) (Result, error) {
	return x.call(ctx, "answerChatJoinRequestQuery", params.Params())
}

type AnswerGuestQueryParams struct {
	GuestQueryID string            `json:"guest_query_id"`
	Result       InlineQueryResult `json:"result"`
}

func (x AnswerGuestQueryParams) Params() Params {
	result := Params{}
	result["guest_query_id"] = x.GuestQueryID
	result["result"] = x.Result
	return result
}
func (x GeneratedClient) AnswerGuestQuery(ctx context.Context, params AnswerGuestQueryParams) (Result, error) {
	return x.call(ctx, "answerGuestQuery", params.Params())
}

type AnswerInlineQueryParams struct {
	Button        any                 `json:"button,omitempty"`
	CacheTime     *int64              `json:"cache_time,omitempty"`
	InlineQueryID string              `json:"inline_query_id"`
	IsPersonal    *bool               `json:"is_personal,omitempty"`
	NextOffset    *string             `json:"next_offset,omitempty"`
	Results       []InlineQueryResult `json:"results"`
}

func (x AnswerInlineQueryParams) Params() Params {
	result := Params{}
	if x.Button != nil {
		result["button"] = x.Button
	}
	if x.CacheTime != nil {
		result["cache_time"] = *x.CacheTime
	}
	result["inline_query_id"] = x.InlineQueryID
	if x.IsPersonal != nil {
		result["is_personal"] = *x.IsPersonal
	}
	if x.NextOffset != nil {
		result["next_offset"] = *x.NextOffset
	}
	result["results"] = x.Results
	return result
}
func (x GeneratedClient) AnswerInlineQuery(ctx context.Context, params AnswerInlineQueryParams) (Result, error) {
	return x.call(ctx, "answerInlineQuery", params.Params())
}

type AnswerPreCheckoutQueryParams struct {
	ErrorMessage       *string `json:"error_message,omitempty"`
	Ok                 bool    `json:"ok"`
	PreCheckoutQueryID string  `json:"pre_checkout_query_id"`
}

func (x AnswerPreCheckoutQueryParams) Params() Params {
	result := Params{}
	if x.ErrorMessage != nil {
		result["error_message"] = *x.ErrorMessage
	}
	result["ok"] = x.Ok
	result["pre_checkout_query_id"] = x.PreCheckoutQueryID
	return result
}
func (x GeneratedClient) AnswerPreCheckoutQuery(ctx context.Context, params AnswerPreCheckoutQueryParams) (Result, error) {
	return x.call(ctx, "answerPreCheckoutQuery", params.Params())
}

type AnswerShippingQueryParams struct {
	ErrorMessage    *string `json:"error_message,omitempty"`
	Ok              bool    `json:"ok"`
	ShippingOptions *[]any  `json:"shipping_options,omitempty"`
	ShippingQueryID string  `json:"shipping_query_id"`
}

func (x AnswerShippingQueryParams) Params() Params {
	result := Params{}
	if x.ErrorMessage != nil {
		result["error_message"] = *x.ErrorMessage
	}
	result["ok"] = x.Ok
	if x.ShippingOptions != nil {
		result["shipping_options"] = *x.ShippingOptions
	}
	result["shipping_query_id"] = x.ShippingQueryID
	return result
}
func (x GeneratedClient) AnswerShippingQuery(ctx context.Context, params AnswerShippingQueryParams) (Result, error) {
	return x.call(ctx, "answerShippingQuery", params.Params())
}

type AnswerWebAppQueryParams struct {
	Result        InlineQueryResult `json:"result"`
	WebAppQueryID string            `json:"web_app_query_id"`
}

func (x AnswerWebAppQueryParams) Params() Params {
	result := Params{}
	result["result"] = x.Result
	result["web_app_query_id"] = x.WebAppQueryID
	return result
}
func (x GeneratedClient) AnswerWebAppQuery(ctx context.Context, params AnswerWebAppQueryParams) (Result, error) {
	return x.call(ctx, "answerWebAppQuery", params.Params())
}

type AnswerWidgetQueryParams struct {
	Data          *string `json:"data,omitempty"`
	WidgetQueryID string  `json:"widget_query_id"`
}

func (x AnswerWidgetQueryParams) Params() Params {
	result := Params{}
	if x.Data != nil {
		result["data"] = *x.Data
	}
	result["widget_query_id"] = x.WidgetQueryID
	return result
}
func (x GeneratedClient) AnswerWidgetQuery(ctx context.Context, params AnswerWidgetQueryParams) (Result, error) {
	return x.call(ctx, "answerWidgetQuery", params.Params())
}

type ApproveChatJoinRequestParams struct {
	ChatID any   `json:"chat_id"`
	UserID int64 `json:"user_id"`
}

func (x ApproveChatJoinRequestParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) ApproveChatJoinRequest(ctx context.Context, params ApproveChatJoinRequestParams) (Result, error) {
	return x.call(ctx, "approveChatJoinRequest", params.Params())
}

type ApproveSuggestedPostParams struct {
	ChatID    int64  `json:"chat_id"`
	MessageID int64  `json:"message_id"`
	SendDate  *int64 `json:"send_date,omitempty"`
}

func (x ApproveSuggestedPostParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["message_id"] = x.MessageID
	if x.SendDate != nil {
		result["send_date"] = *x.SendDate
	}
	return result
}
func (x GeneratedClient) ApproveSuggestedPost(ctx context.Context, params ApproveSuggestedPostParams) (Result, error) {
	return x.call(ctx, "approveSuggestedPost", params.Params())
}

type BanChatMemberParams struct {
	ChatID         any    `json:"chat_id"`
	RevokeMessages *bool  `json:"revoke_messages,omitempty"`
	UntilDate      *int64 `json:"until_date,omitempty"`
	UserID         int64  `json:"user_id"`
}

func (x BanChatMemberParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.RevokeMessages != nil {
		result["revoke_messages"] = *x.RevokeMessages
	}
	if x.UntilDate != nil {
		result["until_date"] = *x.UntilDate
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) BanChatMember(ctx context.Context, params BanChatMemberParams) (Result, error) {
	return x.call(ctx, "banChatMember", params.Params())
}

type BanChatSenderChatParams struct {
	ChatID       any   `json:"chat_id"`
	SenderChatID int64 `json:"sender_chat_id"`
}

func (x BanChatSenderChatParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["sender_chat_id"] = x.SenderChatID
	return result
}
func (x GeneratedClient) BanChatSenderChat(ctx context.Context, params BanChatSenderChatParams) (Result, error) {
	return x.call(ctx, "banChatSenderChat", params.Params())
}

func (x GeneratedClient) Close(ctx context.Context) (Result, error) {
	return x.call(ctx, "close", Params{})
}

type CloseForumTopicParams struct {
	ChatID          any   `json:"chat_id"`
	MessageThreadID int64 `json:"message_thread_id"`
}

func (x CloseForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["message_thread_id"] = x.MessageThreadID
	return result
}
func (x GeneratedClient) CloseForumTopic(ctx context.Context, params CloseForumTopicParams) (Result, error) {
	return x.call(ctx, "closeForumTopic", params.Params())
}

type CloseGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

func (x CloseGeneralForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) CloseGeneralForumTopic(ctx context.Context, params CloseGeneralForumTopicParams) (Result, error) {
	return x.call(ctx, "closeGeneralForumTopic", params.Params())
}

type ConvertGiftToStarsParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	OwnedGiftID          string `json:"owned_gift_id"`
}

func (x ConvertGiftToStarsParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["owned_gift_id"] = x.OwnedGiftID
	return result
}
func (x GeneratedClient) ConvertGiftToStars(ctx context.Context, params ConvertGiftToStarsParams) (Result, error) {
	return x.call(ctx, "convertGiftToStars", params.Params())
}

type CopyMessageParams struct {
	AllowPaidBroadcast      *bool       `json:"allow_paid_broadcast,omitempty"`
	Caption                 *string     `json:"caption,omitempty"`
	CaptionEntities         *[]any      `json:"caption_entities,omitempty"`
	ChatID                  any         `json:"chat_id"`
	DirectMessagesTopicID   *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification     *bool       `json:"disable_notification,omitempty"`
	FromChatID              any         `json:"from_chat_id"`
	MessageEffectID         *string     `json:"message_effect_id,omitempty"`
	MessageID               int64       `json:"message_id"`
	MessageThreadID         *int64      `json:"message_thread_id,omitempty"`
	ParseMode               *string     `json:"parse_mode,omitempty"`
	ProtectContent          *bool       `json:"protect_content,omitempty"`
	ReplyMarkup             ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters         any         `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia   *bool       `json:"show_caption_above_media,omitempty"`
	SuggestedPostParameters any         `json:"suggested_post_parameters,omitempty"`
	VideoStartTimestamp     *int64      `json:"video_start_timestamp,omitempty"`
}

func (x CopyMessageParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	result["chat_id"] = x.ChatID
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["from_chat_id"] = x.FromChatID
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	result["message_id"] = x.MessageID
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.VideoStartTimestamp != nil {
		result["video_start_timestamp"] = *x.VideoStartTimestamp
	}
	return result
}
func (x GeneratedClient) CopyMessage(ctx context.Context, params CopyMessageParams) (Result, error) {
	return x.call(ctx, "copyMessage", params.Params())
}

type CopyMessagesParams struct {
	ChatID                any     `json:"chat_id"`
	DirectMessagesTopicID *int64  `json:"direct_messages_topic_id,omitempty"`
	DisableNotification   *bool   `json:"disable_notification,omitempty"`
	FromChatID            any     `json:"from_chat_id"`
	MessageIds            []int64 `json:"message_ids"`
	MessageThreadID       *int64  `json:"message_thread_id,omitempty"`
	ProtectContent        *bool   `json:"protect_content,omitempty"`
	RemoveCaption         *bool   `json:"remove_caption,omitempty"`
}

func (x CopyMessagesParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["from_chat_id"] = x.FromChatID
	result["message_ids"] = x.MessageIds
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.RemoveCaption != nil {
		result["remove_caption"] = *x.RemoveCaption
	}
	return result
}
func (x GeneratedClient) CopyMessages(ctx context.Context, params CopyMessagesParams) (Result, error) {
	return x.call(ctx, "copyMessages", params.Params())
}

type CreateChatInviteLinkParams struct {
	ChatID             any     `json:"chat_id"`
	CreatesJoinRequest *bool   `json:"creates_join_request,omitempty"`
	ExpireDate         *int64  `json:"expire_date,omitempty"`
	MemberLimit        *int64  `json:"member_limit,omitempty"`
	Name               *string `json:"name,omitempty"`
}

func (x CreateChatInviteLinkParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.CreatesJoinRequest != nil {
		result["creates_join_request"] = *x.CreatesJoinRequest
	}
	if x.ExpireDate != nil {
		result["expire_date"] = *x.ExpireDate
	}
	if x.MemberLimit != nil {
		result["member_limit"] = *x.MemberLimit
	}
	if x.Name != nil {
		result["name"] = *x.Name
	}
	return result
}
func (x GeneratedClient) CreateChatInviteLink(ctx context.Context, params CreateChatInviteLinkParams) (Result, error) {
	return x.call(ctx, "createChatInviteLink", params.Params())
}

type CreateChatSubscriptionInviteLinkParams struct {
	ChatID             any     `json:"chat_id"`
	Name               *string `json:"name,omitempty"`
	SubscriptionPeriod int64   `json:"subscription_period"`
	SubscriptionPrice  int64   `json:"subscription_price"`
}

func (x CreateChatSubscriptionInviteLinkParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.Name != nil {
		result["name"] = *x.Name
	}
	result["subscription_period"] = x.SubscriptionPeriod
	result["subscription_price"] = x.SubscriptionPrice
	return result
}
func (x GeneratedClient) CreateChatSubscriptionInviteLink(ctx context.Context, params CreateChatSubscriptionInviteLinkParams) (Result, error) {
	return x.call(ctx, "createChatSubscriptionInviteLink", params.Params())
}

type CreateForumTopicParams struct {
	ChatID            any     `json:"chat_id"`
	IconColor         *int64  `json:"icon_color,omitempty"`
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	Name              string  `json:"name"`
}

func (x CreateForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.IconColor != nil {
		result["icon_color"] = *x.IconColor
	}
	if x.IconCustomEmojiID != nil {
		result["icon_custom_emoji_id"] = *x.IconCustomEmojiID
	}
	result["name"] = x.Name
	return result
}
func (x GeneratedClient) CreateForumTopic(ctx context.Context, params CreateForumTopicParams) (Result, error) {
	return x.call(ctx, "createForumTopic", params.Params())
}

type CreateInvoiceLinkParams struct {
	BusinessConnectionID      *string  `json:"business_connection_id,omitempty"`
	Currency                  string   `json:"currency"`
	Description               string   `json:"description"`
	IsFlexible                *bool    `json:"is_flexible,omitempty"`
	MaxTipAmount              *int64   `json:"max_tip_amount,omitempty"`
	NeedEmail                 *bool    `json:"need_email,omitempty"`
	NeedName                  *bool    `json:"need_name,omitempty"`
	NeedPhoneNumber           *bool    `json:"need_phone_number,omitempty"`
	NeedShippingAddress       *bool    `json:"need_shipping_address,omitempty"`
	Payload                   string   `json:"payload"`
	PhotoHeight               *int64   `json:"photo_height,omitempty"`
	PhotoSize                 *int64   `json:"photo_size,omitempty"`
	PhotoURL                  *string  `json:"photo_url,omitempty"`
	PhotoWidth                *int64   `json:"photo_width,omitempty"`
	Prices                    []any    `json:"prices"`
	ProviderData              *string  `json:"provider_data,omitempty"`
	ProviderToken             *string  `json:"provider_token,omitempty"`
	SendEmailToProvider       *bool    `json:"send_email_to_provider,omitempty"`
	SendPhoneNumberToProvider *bool    `json:"send_phone_number_to_provider,omitempty"`
	SubscriptionPeriod        *int64   `json:"subscription_period,omitempty"`
	SuggestedTipAmounts       *[]int64 `json:"suggested_tip_amounts,omitempty"`
	Title                     string   `json:"title"`
}

func (x CreateInvoiceLinkParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["currency"] = x.Currency
	result["description"] = x.Description
	if x.IsFlexible != nil {
		result["is_flexible"] = *x.IsFlexible
	}
	if x.MaxTipAmount != nil {
		result["max_tip_amount"] = *x.MaxTipAmount
	}
	if x.NeedEmail != nil {
		result["need_email"] = *x.NeedEmail
	}
	if x.NeedName != nil {
		result["need_name"] = *x.NeedName
	}
	if x.NeedPhoneNumber != nil {
		result["need_phone_number"] = *x.NeedPhoneNumber
	}
	if x.NeedShippingAddress != nil {
		result["need_shipping_address"] = *x.NeedShippingAddress
	}
	result["payload"] = x.Payload
	if x.PhotoHeight != nil {
		result["photo_height"] = *x.PhotoHeight
	}
	if x.PhotoSize != nil {
		result["photo_size"] = *x.PhotoSize
	}
	if x.PhotoURL != nil {
		result["photo_url"] = *x.PhotoURL
	}
	if x.PhotoWidth != nil {
		result["photo_width"] = *x.PhotoWidth
	}
	result["prices"] = x.Prices
	if x.ProviderData != nil {
		result["provider_data"] = *x.ProviderData
	}
	if x.ProviderToken != nil {
		result["provider_token"] = *x.ProviderToken
	}
	if x.SendEmailToProvider != nil {
		result["send_email_to_provider"] = *x.SendEmailToProvider
	}
	if x.SendPhoneNumberToProvider != nil {
		result["send_phone_number_to_provider"] = *x.SendPhoneNumberToProvider
	}
	if x.SubscriptionPeriod != nil {
		result["subscription_period"] = *x.SubscriptionPeriod
	}
	if x.SuggestedTipAmounts != nil {
		result["suggested_tip_amounts"] = *x.SuggestedTipAmounts
	}
	result["title"] = x.Title
	return result
}
func (x GeneratedClient) CreateInvoiceLink(ctx context.Context, params CreateInvoiceLinkParams) (Result, error) {
	return x.call(ctx, "createInvoiceLink", params.Params())
}

type CreateNewStickerSetParams struct {
	Name            string  `json:"name"`
	NeedsRepainting *bool   `json:"needs_repainting,omitempty"`
	StickerType     *string `json:"sticker_type,omitempty"`
	Stickers        []any   `json:"stickers"`
	Title           string  `json:"title"`
	UserID          int64   `json:"user_id"`
}

func (x CreateNewStickerSetParams) Params() Params {
	result := Params{}
	result["name"] = x.Name
	if x.NeedsRepainting != nil {
		result["needs_repainting"] = *x.NeedsRepainting
	}
	if x.StickerType != nil {
		result["sticker_type"] = *x.StickerType
	}
	result["stickers"] = x.Stickers
	result["title"] = x.Title
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) CreateNewStickerSet(ctx context.Context, params CreateNewStickerSetParams) (Result, error) {
	return x.call(ctx, "createNewStickerSet", params.Params())
}

type DeclineChatJoinRequestParams struct {
	ChatID any   `json:"chat_id"`
	UserID int64 `json:"user_id"`
}

func (x DeclineChatJoinRequestParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) DeclineChatJoinRequest(ctx context.Context, params DeclineChatJoinRequestParams) (Result, error) {
	return x.call(ctx, "declineChatJoinRequest", params.Params())
}

type DeclineSuggestedPostParams struct {
	ChatID    int64   `json:"chat_id"`
	Comment   *string `json:"comment,omitempty"`
	MessageID int64   `json:"message_id"`
}

func (x DeclineSuggestedPostParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.Comment != nil {
		result["comment"] = *x.Comment
	}
	result["message_id"] = x.MessageID
	return result
}
func (x GeneratedClient) DeclineSuggestedPost(ctx context.Context, params DeclineSuggestedPostParams) (Result, error) {
	return x.call(ctx, "declineSuggestedPost", params.Params())
}

type DeleteAllMessageReactionsParams struct {
	ActorChatID *int64 `json:"actor_chat_id,omitempty"`
	ChatID      any    `json:"chat_id"`
	UserID      *int64 `json:"user_id,omitempty"`
}

func (x DeleteAllMessageReactionsParams) Params() Params {
	result := Params{}
	if x.ActorChatID != nil {
		result["actor_chat_id"] = *x.ActorChatID
	}
	result["chat_id"] = x.ChatID
	if x.UserID != nil {
		result["user_id"] = *x.UserID
	}
	return result
}
func (x GeneratedClient) DeleteAllMessageReactions(ctx context.Context, params DeleteAllMessageReactionsParams) (Result, error) {
	return x.call(ctx, "deleteAllMessageReactions", params.Params())
}

type DeleteBusinessAccountGiftParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	OwnedGiftID          string `json:"owned_gift_id"`
}

func (x DeleteBusinessAccountGiftParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["owned_gift_id"] = x.OwnedGiftID
	return result
}
func (x GeneratedClient) DeleteBusinessAccountGift(ctx context.Context, params DeleteBusinessAccountGiftParams) (Result, error) {
	return x.call(ctx, "deleteBusinessAccountGift", params.Params())
}

type DeleteBusinessMessagesParams struct {
	BusinessConnectionID string  `json:"business_connection_id"`
	MessageIds           []int64 `json:"message_ids"`
}

func (x DeleteBusinessMessagesParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["message_ids"] = x.MessageIds
	return result
}
func (x GeneratedClient) DeleteBusinessMessages(ctx context.Context, params DeleteBusinessMessagesParams) (Result, error) {
	return x.call(ctx, "deleteBusinessMessages", params.Params())
}

type DeleteChatPhotoParams struct {
	ChatID any `json:"chat_id"`
}

func (x DeleteChatPhotoParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) DeleteChatPhoto(ctx context.Context, params DeleteChatPhotoParams) (Result, error) {
	return x.call(ctx, "deleteChatPhoto", params.Params())
}

type DeleteChatStickerSetParams struct {
	ChatID any `json:"chat_id"`
}

func (x DeleteChatStickerSetParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) DeleteChatStickerSet(ctx context.Context, params DeleteChatStickerSetParams) (Result, error) {
	return x.call(ctx, "deleteChatStickerSet", params.Params())
}

type DeleteEphemeralMessageParams struct {
	ChatID             any   `json:"chat_id"`
	EphemeralMessageID int64 `json:"ephemeral_message_id"`
	ReceiverUserID     int64 `json:"receiver_user_id"`
}

func (x DeleteEphemeralMessageParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["ephemeral_message_id"] = x.EphemeralMessageID
	result["receiver_user_id"] = x.ReceiverUserID
	return result
}
func (x GeneratedClient) DeleteEphemeralMessage(ctx context.Context, params DeleteEphemeralMessageParams) (Result, error) {
	return x.call(ctx, "deleteEphemeralMessage", params.Params())
}

type DeleteForumTopicParams struct {
	ChatID          any   `json:"chat_id"`
	MessageThreadID int64 `json:"message_thread_id"`
}

func (x DeleteForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["message_thread_id"] = x.MessageThreadID
	return result
}
func (x GeneratedClient) DeleteForumTopic(ctx context.Context, params DeleteForumTopicParams) (Result, error) {
	return x.call(ctx, "deleteForumTopic", params.Params())
}

type DeleteMessageParams struct {
	ChatID    any   `json:"chat_id"`
	MessageID int64 `json:"message_id"`
}

func (x DeleteMessageParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["message_id"] = x.MessageID
	return result
}
func (x GeneratedClient) DeleteMessage(ctx context.Context, params DeleteMessageParams) (Result, error) {
	return x.call(ctx, "deleteMessage", params.Params())
}

type DeleteMessageReactionParams struct {
	ActorChatID *int64 `json:"actor_chat_id,omitempty"`
	ChatID      any    `json:"chat_id"`
	MessageID   int64  `json:"message_id"`
	UserID      *int64 `json:"user_id,omitempty"`
}

func (x DeleteMessageReactionParams) Params() Params {
	result := Params{}
	if x.ActorChatID != nil {
		result["actor_chat_id"] = *x.ActorChatID
	}
	result["chat_id"] = x.ChatID
	result["message_id"] = x.MessageID
	if x.UserID != nil {
		result["user_id"] = *x.UserID
	}
	return result
}
func (x GeneratedClient) DeleteMessageReaction(ctx context.Context, params DeleteMessageReactionParams) (Result, error) {
	return x.call(ctx, "deleteMessageReaction", params.Params())
}

type DeleteMessagesParams struct {
	ChatID     any     `json:"chat_id"`
	MessageIds []int64 `json:"message_ids"`
}

func (x DeleteMessagesParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["message_ids"] = x.MessageIds
	return result
}
func (x GeneratedClient) DeleteMessages(ctx context.Context, params DeleteMessagesParams) (Result, error) {
	return x.call(ctx, "deleteMessages", params.Params())
}

type DeleteMyCommandsParams struct {
	LanguageCode *string         `json:"language_code,omitempty"`
	Scope        BotCommandScope `json:"scope,omitempty"`
}

func (x DeleteMyCommandsParams) Params() Params {
	result := Params{}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	if x.Scope != nil {
		result["scope"] = x.Scope
	}
	return result
}
func (x GeneratedClient) DeleteMyCommands(ctx context.Context, params DeleteMyCommandsParams) (Result, error) {
	return x.call(ctx, "deleteMyCommands", params.Params())
}

type DeleteStickerFromSetParams struct {
	Sticker string `json:"sticker"`
}

func (x DeleteStickerFromSetParams) Params() Params {
	result := Params{}
	result["sticker"] = x.Sticker
	return result
}
func (x GeneratedClient) DeleteStickerFromSet(ctx context.Context, params DeleteStickerFromSetParams) (Result, error) {
	return x.call(ctx, "deleteStickerFromSet", params.Params())
}

type DeleteStickerSetParams struct {
	Name string `json:"name"`
}

func (x DeleteStickerSetParams) Params() Params {
	result := Params{}
	result["name"] = x.Name
	return result
}
func (x GeneratedClient) DeleteStickerSet(ctx context.Context, params DeleteStickerSetParams) (Result, error) {
	return x.call(ctx, "deleteStickerSet", params.Params())
}

type DeleteStoryParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	StoryID              int64  `json:"story_id"`
}

func (x DeleteStoryParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["story_id"] = x.StoryID
	return result
}
func (x GeneratedClient) DeleteStory(ctx context.Context, params DeleteStoryParams) (Result, error) {
	return x.call(ctx, "deleteStory", params.Params())
}

type DeleteWebhookParams struct {
	DropPendingUpdates *bool `json:"drop_pending_updates,omitempty"`
}

func (x DeleteWebhookParams) Params() Params {
	result := Params{}
	if x.DropPendingUpdates != nil {
		result["drop_pending_updates"] = *x.DropPendingUpdates
	}
	return result
}
func (x GeneratedClient) DeleteWebhook(ctx context.Context, params DeleteWebhookParams) (Result, error) {
	return x.call(ctx, "deleteWebhook", params.Params())
}

type EditChatInviteLinkParams struct {
	ChatID             any     `json:"chat_id"`
	CreatesJoinRequest *bool   `json:"creates_join_request,omitempty"`
	ExpireDate         *int64  `json:"expire_date,omitempty"`
	InviteLink         string  `json:"invite_link"`
	MemberLimit        *int64  `json:"member_limit,omitempty"`
	Name               *string `json:"name,omitempty"`
}

func (x EditChatInviteLinkParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.CreatesJoinRequest != nil {
		result["creates_join_request"] = *x.CreatesJoinRequest
	}
	if x.ExpireDate != nil {
		result["expire_date"] = *x.ExpireDate
	}
	result["invite_link"] = x.InviteLink
	if x.MemberLimit != nil {
		result["member_limit"] = *x.MemberLimit
	}
	if x.Name != nil {
		result["name"] = *x.Name
	}
	return result
}
func (x GeneratedClient) EditChatInviteLink(ctx context.Context, params EditChatInviteLinkParams) (Result, error) {
	return x.call(ctx, "editChatInviteLink", params.Params())
}

type EditChatSubscriptionInviteLinkParams struct {
	ChatID     any     `json:"chat_id"`
	InviteLink string  `json:"invite_link"`
	Name       *string `json:"name,omitempty"`
}

func (x EditChatSubscriptionInviteLinkParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["invite_link"] = x.InviteLink
	if x.Name != nil {
		result["name"] = *x.Name
	}
	return result
}
func (x GeneratedClient) EditChatSubscriptionInviteLink(ctx context.Context, params EditChatSubscriptionInviteLinkParams) (Result, error) {
	return x.call(ctx, "editChatSubscriptionInviteLink", params.Params())
}

type EditEphemeralMessageCaptionParams struct {
	Caption               *string `json:"caption,omitempty"`
	CaptionEntities       *[]any  `json:"caption_entities,omitempty"`
	ChatID                any     `json:"chat_id"`
	EphemeralMessageID    int64   `json:"ephemeral_message_id"`
	ParseMode             *string `json:"parse_mode,omitempty"`
	ReceiverUserID        int64   `json:"receiver_user_id"`
	ReplyMarkup           any     `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool   `json:"show_caption_above_media,omitempty"`
}

func (x EditEphemeralMessageCaptionParams) Params() Params {
	result := Params{}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	result["chat_id"] = x.ChatID
	result["ephemeral_message_id"] = x.EphemeralMessageID
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	result["receiver_user_id"] = x.ReceiverUserID
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	return result
}
func (x GeneratedClient) EditEphemeralMessageCaption(ctx context.Context, params EditEphemeralMessageCaptionParams) (Result, error) {
	return x.call(ctx, "editEphemeralMessageCaption", params.Params())
}

type EditEphemeralMessageMediaParams struct {
	ChatID             any        `json:"chat_id"`
	EphemeralMessageID int64      `json:"ephemeral_message_id"`
	Media              InputMedia `json:"media"`
	ReceiverUserID     int64      `json:"receiver_user_id"`
	ReplyMarkup        any        `json:"reply_markup,omitempty"`
}

func (x EditEphemeralMessageMediaParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["ephemeral_message_id"] = x.EphemeralMessageID
	result["media"] = x.Media
	result["receiver_user_id"] = x.ReceiverUserID
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) EditEphemeralMessageMedia(ctx context.Context, params EditEphemeralMessageMediaParams) (Result, error) {
	return x.call(ctx, "editEphemeralMessageMedia", params.Params())
}

type EditEphemeralMessageReplyMarkupParams struct {
	ChatID             any   `json:"chat_id"`
	EphemeralMessageID int64 `json:"ephemeral_message_id"`
	ReceiverUserID     int64 `json:"receiver_user_id"`
	ReplyMarkup        any   `json:"reply_markup,omitempty"`
}

func (x EditEphemeralMessageReplyMarkupParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["ephemeral_message_id"] = x.EphemeralMessageID
	result["receiver_user_id"] = x.ReceiverUserID
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) EditEphemeralMessageReplyMarkup(ctx context.Context, params EditEphemeralMessageReplyMarkupParams) (Result, error) {
	return x.call(ctx, "editEphemeralMessageReplyMarkup", params.Params())
}

type EditEphemeralMessageTextParams struct {
	ChatID             any     `json:"chat_id"`
	Entities           *[]any  `json:"entities,omitempty"`
	EphemeralMessageID int64   `json:"ephemeral_message_id"`
	LinkPreviewOptions any     `json:"link_preview_options,omitempty"`
	ParseMode          *string `json:"parse_mode,omitempty"`
	ReceiverUserID     int64   `json:"receiver_user_id"`
	ReplyMarkup        any     `json:"reply_markup,omitempty"`
	RichMessage        any     `json:"rich_message,omitempty"`
	Text               *string `json:"text,omitempty"`
}

func (x EditEphemeralMessageTextParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.Entities != nil {
		result["entities"] = *x.Entities
	}
	result["ephemeral_message_id"] = x.EphemeralMessageID
	if x.LinkPreviewOptions != nil {
		result["link_preview_options"] = x.LinkPreviewOptions
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	result["receiver_user_id"] = x.ReceiverUserID
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.RichMessage != nil {
		result["rich_message"] = x.RichMessage
	}
	if x.Text != nil {
		result["text"] = *x.Text
	}
	return result
}
func (x GeneratedClient) EditEphemeralMessageText(ctx context.Context, params EditEphemeralMessageTextParams) (Result, error) {
	return x.call(ctx, "editEphemeralMessageText", params.Params())
}

type EditForumTopicParams struct {
	ChatID            any     `json:"chat_id"`
	IconCustomEmojiID *string `json:"icon_custom_emoji_id,omitempty"`
	MessageThreadID   int64   `json:"message_thread_id"`
	Name              *string `json:"name,omitempty"`
}

func (x EditForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.IconCustomEmojiID != nil {
		result["icon_custom_emoji_id"] = *x.IconCustomEmojiID
	}
	result["message_thread_id"] = x.MessageThreadID
	if x.Name != nil {
		result["name"] = *x.Name
	}
	return result
}
func (x GeneratedClient) EditForumTopic(ctx context.Context, params EditForumTopicParams) (Result, error) {
	return x.call(ctx, "editForumTopic", params.Params())
}

type EditGeneralForumTopicParams struct {
	ChatID any    `json:"chat_id"`
	Name   string `json:"name"`
}

func (x EditGeneralForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["name"] = x.Name
	return result
}
func (x GeneratedClient) EditGeneralForumTopic(ctx context.Context, params EditGeneralForumTopicParams) (Result, error) {
	return x.call(ctx, "editGeneralForumTopic", params.Params())
}

type EditMessageCaptionParams struct {
	BusinessConnectionID  *string `json:"business_connection_id,omitempty"`
	Caption               *string `json:"caption,omitempty"`
	CaptionEntities       *[]any  `json:"caption_entities,omitempty"`
	ChatID                any     `json:"chat_id,omitempty"`
	InlineMessageID       *string `json:"inline_message_id,omitempty"`
	MessageID             *int64  `json:"message_id,omitempty"`
	ParseMode             *string `json:"parse_mode,omitempty"`
	ReplyMarkup           any     `json:"reply_markup,omitempty"`
	ShowCaptionAboveMedia *bool   `json:"show_caption_above_media,omitempty"`
}

func (x EditMessageCaptionParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	return result
}
func (x GeneratedClient) EditMessageCaption(ctx context.Context, params EditMessageCaptionParams) (Result, error) {
	return x.call(ctx, "editMessageCaption", params.Params())
}

type EditMessageChecklistParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	ChatID               any    `json:"chat_id"`
	Checklist            any    `json:"checklist"`
	MessageID            int64  `json:"message_id"`
	ReplyMarkup          any    `json:"reply_markup,omitempty"`
}

func (x EditMessageChecklistParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["chat_id"] = x.ChatID
	result["checklist"] = x.Checklist
	result["message_id"] = x.MessageID
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) EditMessageChecklist(ctx context.Context, params EditMessageChecklistParams) (Result, error) {
	return x.call(ctx, "editMessageChecklist", params.Params())
}

type EditMessageLiveLocationParams struct {
	BusinessConnectionID *string  `json:"business_connection_id,omitempty"`
	ChatID               any      `json:"chat_id,omitempty"`
	Heading              *int64   `json:"heading,omitempty"`
	HorizontalAccuracy   *float64 `json:"horizontal_accuracy,omitempty"`
	InlineMessageID      *string  `json:"inline_message_id,omitempty"`
	Latitude             float64  `json:"latitude"`
	LivePeriod           *int64   `json:"live_period,omitempty"`
	Longitude            float64  `json:"longitude"`
	MessageID            *int64   `json:"message_id,omitempty"`
	ProximityAlertRadius *int64   `json:"proximity_alert_radius,omitempty"`
	ReplyMarkup          any      `json:"reply_markup,omitempty"`
}

func (x EditMessageLiveLocationParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.Heading != nil {
		result["heading"] = *x.Heading
	}
	if x.HorizontalAccuracy != nil {
		result["horizontal_accuracy"] = *x.HorizontalAccuracy
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	result["latitude"] = x.Latitude
	if x.LivePeriod != nil {
		result["live_period"] = *x.LivePeriod
	}
	result["longitude"] = x.Longitude
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	if x.ProximityAlertRadius != nil {
		result["proximity_alert_radius"] = *x.ProximityAlertRadius
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) EditMessageLiveLocation(ctx context.Context, params EditMessageLiveLocationParams) (Result, error) {
	return x.call(ctx, "editMessageLiveLocation", params.Params())
}

type EditMessageMediaParams struct {
	BusinessConnectionID *string    `json:"business_connection_id,omitempty"`
	ChatID               any        `json:"chat_id,omitempty"`
	InlineMessageID      *string    `json:"inline_message_id,omitempty"`
	Media                InputMedia `json:"media"`
	MessageID            *int64     `json:"message_id,omitempty"`
	ReplyMarkup          any        `json:"reply_markup,omitempty"`
}

func (x EditMessageMediaParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	result["media"] = x.Media
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) EditMessageMedia(ctx context.Context, params EditMessageMediaParams) (Result, error) {
	return x.call(ctx, "editMessageMedia", params.Params())
}

type EditMessageReplyMarkupParams struct {
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id,omitempty"`
	InlineMessageID      *string `json:"inline_message_id,omitempty"`
	MessageID            *int64  `json:"message_id,omitempty"`
	ReplyMarkup          any     `json:"reply_markup,omitempty"`
}

func (x EditMessageReplyMarkupParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) EditMessageReplyMarkup(ctx context.Context, params EditMessageReplyMarkupParams) (Result, error) {
	return x.call(ctx, "editMessageReplyMarkup", params.Params())
}

type EditMessageTextParams struct {
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id,omitempty"`
	Entities             *[]any  `json:"entities,omitempty"`
	InlineMessageID      *string `json:"inline_message_id,omitempty"`
	LinkPreviewOptions   any     `json:"link_preview_options,omitempty"`
	MessageID            *int64  `json:"message_id,omitempty"`
	ParseMode            *string `json:"parse_mode,omitempty"`
	ReplyMarkup          any     `json:"reply_markup,omitempty"`
	RichMessage          any     `json:"rich_message,omitempty"`
	Text                 *string `json:"text,omitempty"`
}

func (x EditMessageTextParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.Entities != nil {
		result["entities"] = *x.Entities
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	if x.LinkPreviewOptions != nil {
		result["link_preview_options"] = x.LinkPreviewOptions
	}
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.RichMessage != nil {
		result["rich_message"] = x.RichMessage
	}
	if x.Text != nil {
		result["text"] = *x.Text
	}
	return result
}
func (x GeneratedClient) EditMessageText(ctx context.Context, params EditMessageTextParams) (Result, error) {
	return x.call(ctx, "editMessageText", params.Params())
}

type EditMessageWidgetDataParams struct {
	ChatData        *string `json:"chat_data,omitempty"`
	ChatID          any     `json:"chat_id,omitempty"`
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	MessageID       *int64  `json:"message_id,omitempty"`
	PublicData      *string `json:"public_data,omitempty"`
}

func (x EditMessageWidgetDataParams) Params() Params {
	result := Params{}
	if x.ChatData != nil {
		result["chat_data"] = *x.ChatData
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	if x.PublicData != nil {
		result["public_data"] = *x.PublicData
	}
	return result
}
func (x GeneratedClient) EditMessageWidgetData(ctx context.Context, params EditMessageWidgetDataParams) (Result, error) {
	return x.call(ctx, "editMessageWidgetData", params.Params())
}

type EditSharedWidgetDataParams struct {
	CacheTime  *int64 `json:"cache_time,omitempty"`
	PublicData string `json:"public_data"`
	WidgetID   string `json:"widget_id"`
}

func (x EditSharedWidgetDataParams) Params() Params {
	result := Params{}
	if x.CacheTime != nil {
		result["cache_time"] = *x.CacheTime
	}
	result["public_data"] = x.PublicData
	result["widget_id"] = x.WidgetID
	return result
}
func (x GeneratedClient) EditSharedWidgetData(ctx context.Context, params EditSharedWidgetDataParams) (Result, error) {
	return x.call(ctx, "editSharedWidgetData", params.Params())
}

type EditStoryParams struct {
	Areas                *[]any            `json:"areas,omitempty"`
	BusinessConnectionID string            `json:"business_connection_id"`
	Caption              *string           `json:"caption,omitempty"`
	CaptionEntities      *[]any            `json:"caption_entities,omitempty"`
	Content              InputStoryContent `json:"content"`
	ParseMode            *string           `json:"parse_mode,omitempty"`
	StoryID              int64             `json:"story_id"`
}

func (x EditStoryParams) Params() Params {
	result := Params{}
	if x.Areas != nil {
		result["areas"] = *x.Areas
	}
	result["business_connection_id"] = x.BusinessConnectionID
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	result["content"] = x.Content
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	result["story_id"] = x.StoryID
	return result
}
func (x GeneratedClient) EditStory(ctx context.Context, params EditStoryParams) (Result, error) {
	return x.call(ctx, "editStory", params.Params())
}

type EditUserStarSubscriptionParams struct {
	IsCanceled              bool   `json:"is_canceled"`
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	UserID                  int64  `json:"user_id"`
}

func (x EditUserStarSubscriptionParams) Params() Params {
	result := Params{}
	result["is_canceled"] = x.IsCanceled
	result["telegram_payment_charge_id"] = x.TelegramPaymentChargeID
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) EditUserStarSubscription(ctx context.Context, params EditUserStarSubscriptionParams) (Result, error) {
	return x.call(ctx, "editUserStarSubscription", params.Params())
}

type ExportChatInviteLinkParams struct {
	ChatID any `json:"chat_id"`
}

func (x ExportChatInviteLinkParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) ExportChatInviteLink(ctx context.Context, params ExportChatInviteLinkParams) (Result, error) {
	return x.call(ctx, "exportChatInviteLink", params.Params())
}

type ForwardMessageParams struct {
	ChatID                  any     `json:"chat_id"`
	DirectMessagesTopicID   *int64  `json:"direct_messages_topic_id,omitempty"`
	DisableNotification     *bool   `json:"disable_notification,omitempty"`
	FromChatID              any     `json:"from_chat_id"`
	MessageEffectID         *string `json:"message_effect_id,omitempty"`
	MessageID               int64   `json:"message_id"`
	MessageThreadID         *int64  `json:"message_thread_id,omitempty"`
	ProtectContent          *bool   `json:"protect_content,omitempty"`
	SuggestedPostParameters any     `json:"suggested_post_parameters,omitempty"`
	VideoStartTimestamp     *int64  `json:"video_start_timestamp,omitempty"`
}

func (x ForwardMessageParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["from_chat_id"] = x.FromChatID
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	result["message_id"] = x.MessageID
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.VideoStartTimestamp != nil {
		result["video_start_timestamp"] = *x.VideoStartTimestamp
	}
	return result
}
func (x GeneratedClient) ForwardMessage(ctx context.Context, params ForwardMessageParams) (Result, error) {
	return x.call(ctx, "forwardMessage", params.Params())
}

type ForwardMessagesParams struct {
	ChatID                any     `json:"chat_id"`
	DirectMessagesTopicID *int64  `json:"direct_messages_topic_id,omitempty"`
	DisableNotification   *bool   `json:"disable_notification,omitempty"`
	FromChatID            any     `json:"from_chat_id"`
	MessageIds            []int64 `json:"message_ids"`
	MessageThreadID       *int64  `json:"message_thread_id,omitempty"`
	ProtectContent        *bool   `json:"protect_content,omitempty"`
}

func (x ForwardMessagesParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["from_chat_id"] = x.FromChatID
	result["message_ids"] = x.MessageIds
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	return result
}
func (x GeneratedClient) ForwardMessages(ctx context.Context, params ForwardMessagesParams) (Result, error) {
	return x.call(ctx, "forwardMessages", params.Params())
}

func (x GeneratedClient) GetAvailableGifts(ctx context.Context) (Result, error) {
	return x.call(ctx, "getAvailableGifts", Params{})
}

type GetBusinessAccountGiftsParams struct {
	BusinessConnectionID        string  `json:"business_connection_id"`
	ExcludeFromBlockchain       *bool   `json:"exclude_from_blockchain,omitempty"`
	ExcludeLimitedNonUpgradable *bool   `json:"exclude_limited_non_upgradable,omitempty"`
	ExcludeLimitedUpgradable    *bool   `json:"exclude_limited_upgradable,omitempty"`
	ExcludeSaved                *bool   `json:"exclude_saved,omitempty"`
	ExcludeUnique               *bool   `json:"exclude_unique,omitempty"`
	ExcludeUnlimited            *bool   `json:"exclude_unlimited,omitempty"`
	ExcludeUnsaved              *bool   `json:"exclude_unsaved,omitempty"`
	Limit                       *int64  `json:"limit,omitempty"`
	Offset                      *string `json:"offset,omitempty"`
	SortByPrice                 *bool   `json:"sort_by_price,omitempty"`
}

func (x GetBusinessAccountGiftsParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	if x.ExcludeFromBlockchain != nil {
		result["exclude_from_blockchain"] = *x.ExcludeFromBlockchain
	}
	if x.ExcludeLimitedNonUpgradable != nil {
		result["exclude_limited_non_upgradable"] = *x.ExcludeLimitedNonUpgradable
	}
	if x.ExcludeLimitedUpgradable != nil {
		result["exclude_limited_upgradable"] = *x.ExcludeLimitedUpgradable
	}
	if x.ExcludeSaved != nil {
		result["exclude_saved"] = *x.ExcludeSaved
	}
	if x.ExcludeUnique != nil {
		result["exclude_unique"] = *x.ExcludeUnique
	}
	if x.ExcludeUnlimited != nil {
		result["exclude_unlimited"] = *x.ExcludeUnlimited
	}
	if x.ExcludeUnsaved != nil {
		result["exclude_unsaved"] = *x.ExcludeUnsaved
	}
	if x.Limit != nil {
		result["limit"] = *x.Limit
	}
	if x.Offset != nil {
		result["offset"] = *x.Offset
	}
	if x.SortByPrice != nil {
		result["sort_by_price"] = *x.SortByPrice
	}
	return result
}
func (x GeneratedClient) GetBusinessAccountGifts(ctx context.Context, params GetBusinessAccountGiftsParams) (Result, error) {
	return x.call(ctx, "getBusinessAccountGifts", params.Params())
}

type GetBusinessAccountStarBalanceParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
}

func (x GetBusinessAccountStarBalanceParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	return result
}
func (x GeneratedClient) GetBusinessAccountStarBalance(ctx context.Context, params GetBusinessAccountStarBalanceParams) (Result, error) {
	return x.call(ctx, "getBusinessAccountStarBalance", params.Params())
}

type GetBusinessConnectionParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
}

func (x GetBusinessConnectionParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	return result
}
func (x GeneratedClient) GetBusinessConnection(ctx context.Context, params GetBusinessConnectionParams) (Result, error) {
	return x.call(ctx, "getBusinessConnection", params.Params())
}

type GetChatParams struct {
	ChatID any `json:"chat_id"`
}

func (x GetChatParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) GetChat(ctx context.Context, params GetChatParams) (Result, error) {
	return x.call(ctx, "getChat", params.Params())
}

type GetChatAdministratorsParams struct {
	ChatID     any   `json:"chat_id"`
	ReturnBots *bool `json:"return_bots,omitempty"`
}

func (x GetChatAdministratorsParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.ReturnBots != nil {
		result["return_bots"] = *x.ReturnBots
	}
	return result
}
func (x GeneratedClient) GetChatAdministrators(ctx context.Context, params GetChatAdministratorsParams) (Result, error) {
	return x.call(ctx, "getChatAdministrators", params.Params())
}

type GetChatGiftsParams struct {
	ChatID                      any     `json:"chat_id"`
	ExcludeFromBlockchain       *bool   `json:"exclude_from_blockchain,omitempty"`
	ExcludeLimitedNonUpgradable *bool   `json:"exclude_limited_non_upgradable,omitempty"`
	ExcludeLimitedUpgradable    *bool   `json:"exclude_limited_upgradable,omitempty"`
	ExcludeSaved                *bool   `json:"exclude_saved,omitempty"`
	ExcludeUnique               *bool   `json:"exclude_unique,omitempty"`
	ExcludeUnlimited            *bool   `json:"exclude_unlimited,omitempty"`
	ExcludeUnsaved              *bool   `json:"exclude_unsaved,omitempty"`
	Limit                       *int64  `json:"limit,omitempty"`
	Offset                      *string `json:"offset,omitempty"`
	SortByPrice                 *bool   `json:"sort_by_price,omitempty"`
}

func (x GetChatGiftsParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.ExcludeFromBlockchain != nil {
		result["exclude_from_blockchain"] = *x.ExcludeFromBlockchain
	}
	if x.ExcludeLimitedNonUpgradable != nil {
		result["exclude_limited_non_upgradable"] = *x.ExcludeLimitedNonUpgradable
	}
	if x.ExcludeLimitedUpgradable != nil {
		result["exclude_limited_upgradable"] = *x.ExcludeLimitedUpgradable
	}
	if x.ExcludeSaved != nil {
		result["exclude_saved"] = *x.ExcludeSaved
	}
	if x.ExcludeUnique != nil {
		result["exclude_unique"] = *x.ExcludeUnique
	}
	if x.ExcludeUnlimited != nil {
		result["exclude_unlimited"] = *x.ExcludeUnlimited
	}
	if x.ExcludeUnsaved != nil {
		result["exclude_unsaved"] = *x.ExcludeUnsaved
	}
	if x.Limit != nil {
		result["limit"] = *x.Limit
	}
	if x.Offset != nil {
		result["offset"] = *x.Offset
	}
	if x.SortByPrice != nil {
		result["sort_by_price"] = *x.SortByPrice
	}
	return result
}
func (x GeneratedClient) GetChatGifts(ctx context.Context, params GetChatGiftsParams) (Result, error) {
	return x.call(ctx, "getChatGifts", params.Params())
}

type GetChatMemberParams struct {
	ChatID any   `json:"chat_id"`
	UserID int64 `json:"user_id"`
}

func (x GetChatMemberParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetChatMember(ctx context.Context, params GetChatMemberParams) (Result, error) {
	return x.call(ctx, "getChatMember", params.Params())
}

type GetChatMemberCountParams struct {
	ChatID any `json:"chat_id"`
}

func (x GetChatMemberCountParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) GetChatMemberCount(ctx context.Context, params GetChatMemberCountParams) (Result, error) {
	return x.call(ctx, "getChatMemberCount", params.Params())
}

type GetChatMenuButtonParams struct {
	ChatID *int64 `json:"chat_id,omitempty"`
}

func (x GetChatMenuButtonParams) Params() Params {
	result := Params{}
	if x.ChatID != nil {
		result["chat_id"] = *x.ChatID
	}
	return result
}
func (x GeneratedClient) GetChatMenuButton(ctx context.Context, params GetChatMenuButtonParams) (Result, error) {
	return x.call(ctx, "getChatMenuButton", params.Params())
}

func (x GeneratedClient) GetChatShareThemeBackdrops(ctx context.Context) (Result, error) {
	return x.call(ctx, "getChatShareThemeBackdrops", Params{})
}

type GetCustomEmojiStickersParams struct {
	CustomEmojiIds []string `json:"custom_emoji_ids"`
}

func (x GetCustomEmojiStickersParams) Params() Params {
	result := Params{}
	result["custom_emoji_ids"] = x.CustomEmojiIds
	return result
}
func (x GeneratedClient) GetCustomEmojiStickers(ctx context.Context, params GetCustomEmojiStickersParams) (Result, error) {
	return x.call(ctx, "getCustomEmojiStickers", params.Params())
}

type GetFileParams struct {
	FileID string `json:"file_id"`
}

func (x GetFileParams) Params() Params {
	result := Params{}
	result["file_id"] = x.FileID
	return result
}
func (x GeneratedClient) GetFile(ctx context.Context, params GetFileParams) (Result, error) {
	return x.call(ctx, "getFile", params.Params())
}

func (x GeneratedClient) GetForumTopicIconStickers(ctx context.Context) (Result, error) {
	return x.call(ctx, "getForumTopicIconStickers", Params{})
}

type GetGameHighScoresParams struct {
	ChatID          *int64  `json:"chat_id,omitempty"`
	InlineMessageID *string `json:"inline_message_id,omitempty"`
	MessageID       *int64  `json:"message_id,omitempty"`
	UserID          int64   `json:"user_id"`
}

func (x GetGameHighScoresParams) Params() Params {
	result := Params{}
	if x.ChatID != nil {
		result["chat_id"] = *x.ChatID
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetGameHighScores(ctx context.Context, params GetGameHighScoresParams) (Result, error) {
	return x.call(ctx, "getGameHighScores", params.Params())
}

type GetManagedBotAccessSettingsParams struct {
	UserID int64 `json:"user_id"`
}

func (x GetManagedBotAccessSettingsParams) Params() Params {
	result := Params{}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetManagedBotAccessSettings(ctx context.Context, params GetManagedBotAccessSettingsParams) (Result, error) {
	return x.call(ctx, "getManagedBotAccessSettings", params.Params())
}

type GetManagedBotTokenParams struct {
	UserID int64 `json:"user_id"`
}

func (x GetManagedBotTokenParams) Params() Params {
	result := Params{}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetManagedBotToken(ctx context.Context, params GetManagedBotTokenParams) (Result, error) {
	return x.call(ctx, "getManagedBotToken", params.Params())
}

func (x GeneratedClient) GetMe(ctx context.Context) (Result, error) {
	return x.call(ctx, "getMe", Params{})
}

type GetMyCommandsParams struct {
	LanguageCode *string         `json:"language_code,omitempty"`
	Scope        BotCommandScope `json:"scope,omitempty"`
}

func (x GetMyCommandsParams) Params() Params {
	result := Params{}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	if x.Scope != nil {
		result["scope"] = x.Scope
	}
	return result
}
func (x GeneratedClient) GetMyCommands(ctx context.Context, params GetMyCommandsParams) (Result, error) {
	return x.call(ctx, "getMyCommands", params.Params())
}

type GetMyDefaultAdministratorRightsParams struct {
	ForChannels *bool `json:"for_channels,omitempty"`
}

func (x GetMyDefaultAdministratorRightsParams) Params() Params {
	result := Params{}
	if x.ForChannels != nil {
		result["for_channels"] = *x.ForChannels
	}
	return result
}
func (x GeneratedClient) GetMyDefaultAdministratorRights(ctx context.Context, params GetMyDefaultAdministratorRightsParams) (Result, error) {
	return x.call(ctx, "getMyDefaultAdministratorRights", params.Params())
}

type GetMyDescriptionParams struct {
	LanguageCode *string `json:"language_code,omitempty"`
}

func (x GetMyDescriptionParams) Params() Params {
	result := Params{}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	return result
}
func (x GeneratedClient) GetMyDescription(ctx context.Context, params GetMyDescriptionParams) (Result, error) {
	return x.call(ctx, "getMyDescription", params.Params())
}

type GetMyNameParams struct {
	LanguageCode *string `json:"language_code,omitempty"`
}

func (x GetMyNameParams) Params() Params {
	result := Params{}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	return result
}
func (x GeneratedClient) GetMyName(ctx context.Context, params GetMyNameParams) (Result, error) {
	return x.call(ctx, "getMyName", params.Params())
}

type GetMyShortDescriptionParams struct {
	LanguageCode *string `json:"language_code,omitempty"`
}

func (x GetMyShortDescriptionParams) Params() Params {
	result := Params{}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	return result
}
func (x GeneratedClient) GetMyShortDescription(ctx context.Context, params GetMyShortDescriptionParams) (Result, error) {
	return x.call(ctx, "getMyShortDescription", params.Params())
}

func (x GeneratedClient) GetMyStarBalance(ctx context.Context) (Result, error) {
	return x.call(ctx, "getMyStarBalance", Params{})
}

type GetStarTransactionsParams struct {
	Limit  *int64 `json:"limit,omitempty"`
	Offset *int64 `json:"offset,omitempty"`
}

func (x GetStarTransactionsParams) Params() Params {
	result := Params{}
	if x.Limit != nil {
		result["limit"] = *x.Limit
	}
	if x.Offset != nil {
		result["offset"] = *x.Offset
	}
	return result
}
func (x GeneratedClient) GetStarTransactions(ctx context.Context, params GetStarTransactionsParams) (Result, error) {
	return x.call(ctx, "getStarTransactions", params.Params())
}

type GetStickerSetParams struct {
	Name string `json:"name"`
}

func (x GetStickerSetParams) Params() Params {
	result := Params{}
	result["name"] = x.Name
	return result
}
func (x GeneratedClient) GetStickerSet(ctx context.Context, params GetStickerSetParams) (Result, error) {
	return x.call(ctx, "getStickerSet", params.Params())
}

type GetUniqueGiftParams struct {
	Name string `json:"name"`
}

func (x GetUniqueGiftParams) Params() Params {
	result := Params{}
	result["name"] = x.Name
	return result
}
func (x GeneratedClient) GetUniqueGift(ctx context.Context, params GetUniqueGiftParams) (Result, error) {
	return x.call(ctx, "getUniqueGift", params.Params())
}

type GetUpdatesParams struct {
	AllowedUpdates *[]string `json:"allowed_updates,omitempty"`
	Limit          *int64    `json:"limit,omitempty"`
	Offset         *int64    `json:"offset,omitempty"`
	Timeout        *int64    `json:"timeout,omitempty"`
}

func (x GetUpdatesParams) Params() Params {
	result := Params{}
	if x.AllowedUpdates != nil {
		result["allowed_updates"] = *x.AllowedUpdates
	}
	if x.Limit != nil {
		result["limit"] = *x.Limit
	}
	if x.Offset != nil {
		result["offset"] = *x.Offset
	}
	if x.Timeout != nil {
		result["timeout"] = *x.Timeout
	}
	return result
}
func (x GeneratedClient) GetUpdates(ctx context.Context, params GetUpdatesParams) (Result, error) {
	return x.call(ctx, "getUpdates", params.Params())
}

type GetUserChatBoostsParams struct {
	ChatID any   `json:"chat_id"`
	UserID int64 `json:"user_id"`
}

func (x GetUserChatBoostsParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetUserChatBoosts(ctx context.Context, params GetUserChatBoostsParams) (Result, error) {
	return x.call(ctx, "getUserChatBoosts", params.Params())
}

type GetUserGiftsParams struct {
	ExcludeFromBlockchain       *bool   `json:"exclude_from_blockchain,omitempty"`
	ExcludeLimitedNonUpgradable *bool   `json:"exclude_limited_non_upgradable,omitempty"`
	ExcludeLimitedUpgradable    *bool   `json:"exclude_limited_upgradable,omitempty"`
	ExcludeUnique               *bool   `json:"exclude_unique,omitempty"`
	ExcludeUnlimited            *bool   `json:"exclude_unlimited,omitempty"`
	Limit                       *int64  `json:"limit,omitempty"`
	Offset                      *string `json:"offset,omitempty"`
	SortByPrice                 *bool   `json:"sort_by_price,omitempty"`
	UserID                      int64   `json:"user_id"`
}

func (x GetUserGiftsParams) Params() Params {
	result := Params{}
	if x.ExcludeFromBlockchain != nil {
		result["exclude_from_blockchain"] = *x.ExcludeFromBlockchain
	}
	if x.ExcludeLimitedNonUpgradable != nil {
		result["exclude_limited_non_upgradable"] = *x.ExcludeLimitedNonUpgradable
	}
	if x.ExcludeLimitedUpgradable != nil {
		result["exclude_limited_upgradable"] = *x.ExcludeLimitedUpgradable
	}
	if x.ExcludeUnique != nil {
		result["exclude_unique"] = *x.ExcludeUnique
	}
	if x.ExcludeUnlimited != nil {
		result["exclude_unlimited"] = *x.ExcludeUnlimited
	}
	if x.Limit != nil {
		result["limit"] = *x.Limit
	}
	if x.Offset != nil {
		result["offset"] = *x.Offset
	}
	if x.SortByPrice != nil {
		result["sort_by_price"] = *x.SortByPrice
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetUserGifts(ctx context.Context, params GetUserGiftsParams) (Result, error) {
	return x.call(ctx, "getUserGifts", params.Params())
}

type GetUserPersonalChatMessagesParams struct {
	Limit  int64 `json:"limit"`
	UserID int64 `json:"user_id"`
}

func (x GetUserPersonalChatMessagesParams) Params() Params {
	result := Params{}
	result["limit"] = x.Limit
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetUserPersonalChatMessages(ctx context.Context, params GetUserPersonalChatMessagesParams) (Result, error) {
	return x.call(ctx, "getUserPersonalChatMessages", params.Params())
}

type GetUserProfileAudiosParams struct {
	Limit  *int64 `json:"limit,omitempty"`
	Offset *int64 `json:"offset,omitempty"`
	UserID int64  `json:"user_id"`
}

func (x GetUserProfileAudiosParams) Params() Params {
	result := Params{}
	if x.Limit != nil {
		result["limit"] = *x.Limit
	}
	if x.Offset != nil {
		result["offset"] = *x.Offset
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetUserProfileAudios(ctx context.Context, params GetUserProfileAudiosParams) (Result, error) {
	return x.call(ctx, "getUserProfileAudios", params.Params())
}

type GetUserProfilePhotosParams struct {
	Limit  *int64 `json:"limit,omitempty"`
	Offset *int64 `json:"offset,omitempty"`
	UserID int64  `json:"user_id"`
}

func (x GetUserProfilePhotosParams) Params() Params {
	result := Params{}
	if x.Limit != nil {
		result["limit"] = *x.Limit
	}
	if x.Offset != nil {
		result["offset"] = *x.Offset
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GetUserProfilePhotos(ctx context.Context, params GetUserProfilePhotosParams) (Result, error) {
	return x.call(ctx, "getUserProfilePhotos", params.Params())
}

func (x GeneratedClient) GetWebhookInfo(ctx context.Context) (Result, error) {
	return x.call(ctx, "getWebhookInfo", Params{})
}

type GiftPremiumSubscriptionParams struct {
	MonthCount    int64   `json:"month_count"`
	StarCount     int64   `json:"star_count"`
	Text          *string `json:"text,omitempty"`
	TextEntities  *[]any  `json:"text_entities,omitempty"`
	TextParseMode *string `json:"text_parse_mode,omitempty"`
	UserID        int64   `json:"user_id"`
}

func (x GiftPremiumSubscriptionParams) Params() Params {
	result := Params{}
	result["month_count"] = x.MonthCount
	result["star_count"] = x.StarCount
	if x.Text != nil {
		result["text"] = *x.Text
	}
	if x.TextEntities != nil {
		result["text_entities"] = *x.TextEntities
	}
	if x.TextParseMode != nil {
		result["text_parse_mode"] = *x.TextParseMode
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) GiftPremiumSubscription(ctx context.Context, params GiftPremiumSubscriptionParams) (Result, error) {
	return x.call(ctx, "giftPremiumSubscription", params.Params())
}

type HideGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

func (x HideGeneralForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) HideGeneralForumTopic(ctx context.Context, params HideGeneralForumTopicParams) (Result, error) {
	return x.call(ctx, "hideGeneralForumTopic", params.Params())
}

type LeaveChatParams struct {
	ChatID any `json:"chat_id"`
}

func (x LeaveChatParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) LeaveChat(ctx context.Context, params LeaveChatParams) (Result, error) {
	return x.call(ctx, "leaveChat", params.Params())
}

func (x GeneratedClient) LogOut(ctx context.Context) (Result, error) {
	return x.call(ctx, "logOut", Params{})
}

type PinChatMessageParams struct {
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id"`
	DisableNotification  *bool   `json:"disable_notification,omitempty"`
	MessageID            int64   `json:"message_id"`
}

func (x PinChatMessageParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["message_id"] = x.MessageID
	return result
}
func (x GeneratedClient) PinChatMessage(ctx context.Context, params PinChatMessageParams) (Result, error) {
	return x.call(ctx, "pinChatMessage", params.Params())
}

type PostStoryParams struct {
	ActivePeriod         int64             `json:"active_period"`
	Areas                *[]any            `json:"areas,omitempty"`
	BusinessConnectionID string            `json:"business_connection_id"`
	Caption              *string           `json:"caption,omitempty"`
	CaptionEntities      *[]any            `json:"caption_entities,omitempty"`
	Content              InputStoryContent `json:"content"`
	ParseMode            *string           `json:"parse_mode,omitempty"`
	PostToChatPage       *bool             `json:"post_to_chat_page,omitempty"`
	ProtectContent       *bool             `json:"protect_content,omitempty"`
}

func (x PostStoryParams) Params() Params {
	result := Params{}
	result["active_period"] = x.ActivePeriod
	if x.Areas != nil {
		result["areas"] = *x.Areas
	}
	result["business_connection_id"] = x.BusinessConnectionID
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	result["content"] = x.Content
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.PostToChatPage != nil {
		result["post_to_chat_page"] = *x.PostToChatPage
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	return result
}
func (x GeneratedClient) PostStory(ctx context.Context, params PostStoryParams) (Result, error) {
	return x.call(ctx, "postStory", params.Params())
}

type PromoteChatMemberParams struct {
	CanChangeInfo           *bool `json:"can_change_info,omitempty"`
	CanDeleteMessages       *bool `json:"can_delete_messages,omitempty"`
	CanDeleteStories        *bool `json:"can_delete_stories,omitempty"`
	CanEditMessages         *bool `json:"can_edit_messages,omitempty"`
	CanEditStories          *bool `json:"can_edit_stories,omitempty"`
	CanInviteUsers          *bool `json:"can_invite_users,omitempty"`
	CanManageChat           *bool `json:"can_manage_chat,omitempty"`
	CanManageDirectMessages *bool `json:"can_manage_direct_messages,omitempty"`
	CanManageTags           *bool `json:"can_manage_tags,omitempty"`
	CanManageTopics         *bool `json:"can_manage_topics,omitempty"`
	CanManageVideoChats     *bool `json:"can_manage_video_chats,omitempty"`
	CanPinMessages          *bool `json:"can_pin_messages,omitempty"`
	CanPostMessages         *bool `json:"can_post_messages,omitempty"`
	CanPostStories          *bool `json:"can_post_stories,omitempty"`
	CanPromoteMembers       *bool `json:"can_promote_members,omitempty"`
	CanRestrictMembers      *bool `json:"can_restrict_members,omitempty"`
	CanSendWelcomeMessages  *bool `json:"can_send_welcome_messages,omitempty"`
	ChatID                  any   `json:"chat_id"`
	IsAnonymous             *bool `json:"is_anonymous,omitempty"`
	UserID                  int64 `json:"user_id"`
}

func (x PromoteChatMemberParams) Params() Params {
	result := Params{}
	if x.CanChangeInfo != nil {
		result["can_change_info"] = *x.CanChangeInfo
	}
	if x.CanDeleteMessages != nil {
		result["can_delete_messages"] = *x.CanDeleteMessages
	}
	if x.CanDeleteStories != nil {
		result["can_delete_stories"] = *x.CanDeleteStories
	}
	if x.CanEditMessages != nil {
		result["can_edit_messages"] = *x.CanEditMessages
	}
	if x.CanEditStories != nil {
		result["can_edit_stories"] = *x.CanEditStories
	}
	if x.CanInviteUsers != nil {
		result["can_invite_users"] = *x.CanInviteUsers
	}
	if x.CanManageChat != nil {
		result["can_manage_chat"] = *x.CanManageChat
	}
	if x.CanManageDirectMessages != nil {
		result["can_manage_direct_messages"] = *x.CanManageDirectMessages
	}
	if x.CanManageTags != nil {
		result["can_manage_tags"] = *x.CanManageTags
	}
	if x.CanManageTopics != nil {
		result["can_manage_topics"] = *x.CanManageTopics
	}
	if x.CanManageVideoChats != nil {
		result["can_manage_video_chats"] = *x.CanManageVideoChats
	}
	if x.CanPinMessages != nil {
		result["can_pin_messages"] = *x.CanPinMessages
	}
	if x.CanPostMessages != nil {
		result["can_post_messages"] = *x.CanPostMessages
	}
	if x.CanPostStories != nil {
		result["can_post_stories"] = *x.CanPostStories
	}
	if x.CanPromoteMembers != nil {
		result["can_promote_members"] = *x.CanPromoteMembers
	}
	if x.CanRestrictMembers != nil {
		result["can_restrict_members"] = *x.CanRestrictMembers
	}
	if x.CanSendWelcomeMessages != nil {
		result["can_send_welcome_messages"] = *x.CanSendWelcomeMessages
	}
	result["chat_id"] = x.ChatID
	if x.IsAnonymous != nil {
		result["is_anonymous"] = *x.IsAnonymous
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) PromoteChatMember(ctx context.Context, params PromoteChatMemberParams) (Result, error) {
	return x.call(ctx, "promoteChatMember", params.Params())
}

type ReadBusinessMessageParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	ChatID               int64  `json:"chat_id"`
	MessageID            int64  `json:"message_id"`
}

func (x ReadBusinessMessageParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["chat_id"] = x.ChatID
	result["message_id"] = x.MessageID
	return result
}
func (x GeneratedClient) ReadBusinessMessage(ctx context.Context, params ReadBusinessMessageParams) (Result, error) {
	return x.call(ctx, "readBusinessMessage", params.Params())
}

type RefundStarPaymentParams struct {
	TelegramPaymentChargeID string `json:"telegram_payment_charge_id"`
	UserID                  int64  `json:"user_id"`
}

func (x RefundStarPaymentParams) Params() Params {
	result := Params{}
	result["telegram_payment_charge_id"] = x.TelegramPaymentChargeID
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) RefundStarPayment(ctx context.Context, params RefundStarPaymentParams) (Result, error) {
	return x.call(ctx, "refundStarPayment", params.Params())
}

type RemoveBusinessAccountProfilePhotoParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	IsPublic             *bool  `json:"is_public,omitempty"`
}

func (x RemoveBusinessAccountProfilePhotoParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	if x.IsPublic != nil {
		result["is_public"] = *x.IsPublic
	}
	return result
}
func (x GeneratedClient) RemoveBusinessAccountProfilePhoto(ctx context.Context, params RemoveBusinessAccountProfilePhotoParams) (Result, error) {
	return x.call(ctx, "removeBusinessAccountProfilePhoto", params.Params())
}

type RemoveChatVerificationParams struct {
	ChatID any `json:"chat_id"`
}

func (x RemoveChatVerificationParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) RemoveChatVerification(ctx context.Context, params RemoveChatVerificationParams) (Result, error) {
	return x.call(ctx, "removeChatVerification", params.Params())
}

func (x GeneratedClient) RemoveMyProfilePhoto(ctx context.Context) (Result, error) {
	return x.call(ctx, "removeMyProfilePhoto", Params{})
}

type RemoveUserVerificationParams struct {
	UserID int64 `json:"user_id"`
}

func (x RemoveUserVerificationParams) Params() Params {
	result := Params{}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) RemoveUserVerification(ctx context.Context, params RemoveUserVerificationParams) (Result, error) {
	return x.call(ctx, "removeUserVerification", params.Params())
}

type ReopenForumTopicParams struct {
	ChatID          any   `json:"chat_id"`
	MessageThreadID int64 `json:"message_thread_id"`
}

func (x ReopenForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["message_thread_id"] = x.MessageThreadID
	return result
}
func (x GeneratedClient) ReopenForumTopic(ctx context.Context, params ReopenForumTopicParams) (Result, error) {
	return x.call(ctx, "reopenForumTopic", params.Params())
}

type ReopenGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

func (x ReopenGeneralForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) ReopenGeneralForumTopic(ctx context.Context, params ReopenGeneralForumTopicParams) (Result, error) {
	return x.call(ctx, "reopenGeneralForumTopic", params.Params())
}

type ReplaceManagedBotTokenParams struct {
	UserID int64 `json:"user_id"`
}

func (x ReplaceManagedBotTokenParams) Params() Params {
	result := Params{}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) ReplaceManagedBotToken(ctx context.Context, params ReplaceManagedBotTokenParams) (Result, error) {
	return x.call(ctx, "replaceManagedBotToken", params.Params())
}

type ReplaceStickerInSetParams struct {
	Name       string `json:"name"`
	OldSticker string `json:"old_sticker"`
	Sticker    any    `json:"sticker"`
	UserID     int64  `json:"user_id"`
}

func (x ReplaceStickerInSetParams) Params() Params {
	result := Params{}
	result["name"] = x.Name
	result["old_sticker"] = x.OldSticker
	result["sticker"] = x.Sticker
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) ReplaceStickerInSet(ctx context.Context, params ReplaceStickerInSetParams) (Result, error) {
	return x.call(ctx, "replaceStickerInSet", params.Params())
}

type RepostStoryParams struct {
	ActivePeriod         int64  `json:"active_period"`
	BusinessConnectionID string `json:"business_connection_id"`
	FromChatID           int64  `json:"from_chat_id"`
	FromStoryID          int64  `json:"from_story_id"`
	PostToChatPage       *bool  `json:"post_to_chat_page,omitempty"`
	ProtectContent       *bool  `json:"protect_content,omitempty"`
}

func (x RepostStoryParams) Params() Params {
	result := Params{}
	result["active_period"] = x.ActivePeriod
	result["business_connection_id"] = x.BusinessConnectionID
	result["from_chat_id"] = x.FromChatID
	result["from_story_id"] = x.FromStoryID
	if x.PostToChatPage != nil {
		result["post_to_chat_page"] = *x.PostToChatPage
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	return result
}
func (x GeneratedClient) RepostStory(ctx context.Context, params RepostStoryParams) (Result, error) {
	return x.call(ctx, "repostStory", params.Params())
}

type RestrictChatMemberParams struct {
	ChatID                        any    `json:"chat_id"`
	Permissions                   any    `json:"permissions"`
	UntilDate                     *int64 `json:"until_date,omitempty"`
	UseIndependentChatPermissions *bool  `json:"use_independent_chat_permissions,omitempty"`
	UserID                        int64  `json:"user_id"`
}

func (x RestrictChatMemberParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["permissions"] = x.Permissions
	if x.UntilDate != nil {
		result["until_date"] = *x.UntilDate
	}
	if x.UseIndependentChatPermissions != nil {
		result["use_independent_chat_permissions"] = *x.UseIndependentChatPermissions
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) RestrictChatMember(ctx context.Context, params RestrictChatMemberParams) (Result, error) {
	return x.call(ctx, "restrictChatMember", params.Params())
}

type RevokeChatInviteLinkParams struct {
	ChatID     any    `json:"chat_id"`
	InviteLink string `json:"invite_link"`
}

func (x RevokeChatInviteLinkParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["invite_link"] = x.InviteLink
	return result
}
func (x GeneratedClient) RevokeChatInviteLink(ctx context.Context, params RevokeChatInviteLinkParams) (Result, error) {
	return x.call(ctx, "revokeChatInviteLink", params.Params())
}

type SavePreparedInlineMessageParams struct {
	AllowBotChats     *bool             `json:"allow_bot_chats,omitempty"`
	AllowChannelChats *bool             `json:"allow_channel_chats,omitempty"`
	AllowGroupChats   *bool             `json:"allow_group_chats,omitempty"`
	AllowUserChats    *bool             `json:"allow_user_chats,omitempty"`
	Result            InlineQueryResult `json:"result"`
	UserID            int64             `json:"user_id"`
}

func (x SavePreparedInlineMessageParams) Params() Params {
	result := Params{}
	if x.AllowBotChats != nil {
		result["allow_bot_chats"] = *x.AllowBotChats
	}
	if x.AllowChannelChats != nil {
		result["allow_channel_chats"] = *x.AllowChannelChats
	}
	if x.AllowGroupChats != nil {
		result["allow_group_chats"] = *x.AllowGroupChats
	}
	if x.AllowUserChats != nil {
		result["allow_user_chats"] = *x.AllowUserChats
	}
	result["result"] = x.Result
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SavePreparedInlineMessage(ctx context.Context, params SavePreparedInlineMessageParams) (Result, error) {
	return x.call(ctx, "savePreparedInlineMessage", params.Params())
}

type SavePreparedKeyboardButtonParams struct {
	Button any   `json:"button"`
	UserID int64 `json:"user_id"`
}

func (x SavePreparedKeyboardButtonParams) Params() Params {
	result := Params{}
	result["button"] = x.Button
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SavePreparedKeyboardButton(ctx context.Context, params SavePreparedKeyboardButtonParams) (Result, error) {
	return x.call(ctx, "savePreparedKeyboardButton", params.Params())
}

type SendAnimationParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	Animation                  any         `json:"animation"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	Caption                    *string     `json:"caption,omitempty"`
	CaptionEntities            *[]any      `json:"caption_entities,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	Duration                   *int64      `json:"duration,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	HasSpoiler                 *bool       `json:"has_spoiler,omitempty"`
	Height                     *int64      `json:"height,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ParseMode                  *string     `json:"parse_mode,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia      *bool       `json:"show_caption_above_media,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	Thumbnail                  any         `json:"thumbnail,omitempty"`
	Width                      *int64      `json:"width,omitempty"`
}

func (x SendAnimationParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	result["animation"] = x.Animation
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Duration != nil {
		result["duration"] = *x.Duration
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.HasSpoiler != nil {
		result["has_spoiler"] = *x.HasSpoiler
	}
	if x.Height != nil {
		result["height"] = *x.Height
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.Thumbnail != nil {
		result["thumbnail"] = x.Thumbnail
	}
	if x.Width != nil {
		result["width"] = *x.Width
	}
	return result
}
func (x GeneratedClient) SendAnimation(ctx context.Context, params SendAnimationParams) (Result, error) {
	return x.call(ctx, "sendAnimation", params.Params())
}

type SendAudioParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	Audio                      any         `json:"audio"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	Caption                    *string     `json:"caption,omitempty"`
	CaptionEntities            *[]any      `json:"caption_entities,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	Duration                   *int64      `json:"duration,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ParseMode                  *string     `json:"parse_mode,omitempty"`
	Performer                  *string     `json:"performer,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	Thumbnail                  any         `json:"thumbnail,omitempty"`
	Title                      *string     `json:"title,omitempty"`
}

func (x SendAudioParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	result["audio"] = x.Audio
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Duration != nil {
		result["duration"] = *x.Duration
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.Performer != nil {
		result["performer"] = *x.Performer
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.Thumbnail != nil {
		result["thumbnail"] = x.Thumbnail
	}
	if x.Title != nil {
		result["title"] = *x.Title
	}
	return result
}
func (x GeneratedClient) SendAudio(ctx context.Context, params SendAudioParams) (Result, error) {
	return x.call(ctx, "sendAudio", params.Params())
}

type SendChatActionParams struct {
	Action               string  `json:"action"`
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id"`
	MessageThreadID      *int64  `json:"message_thread_id,omitempty"`
}

func (x SendChatActionParams) Params() Params {
	result := Params{}
	result["action"] = x.Action
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	return result
}
func (x GeneratedClient) SendChatAction(ctx context.Context, params SendChatActionParams) (Result, error) {
	return x.call(ctx, "sendChatAction", params.Params())
}

type SendChatJoinRequestWebAppParams struct {
	ChatJoinRequestQueryID string `json:"chat_join_request_query_id"`
	WebAppURL              string `json:"web_app_url"`
}

func (x SendChatJoinRequestWebAppParams) Params() Params {
	result := Params{}
	result["chat_join_request_query_id"] = x.ChatJoinRequestQueryID
	result["web_app_url"] = x.WebAppURL
	return result
}
func (x GeneratedClient) SendChatJoinRequestWebApp(ctx context.Context, params SendChatJoinRequestWebAppParams) (Result, error) {
	return x.call(ctx, "sendChatJoinRequestWebApp", params.Params())
}

type SendChecklistParams struct {
	BusinessConnectionID string  `json:"business_connection_id"`
	ChatID               any     `json:"chat_id"`
	Checklist            any     `json:"checklist"`
	DisableNotification  *bool   `json:"disable_notification,omitempty"`
	MessageEffectID      *string `json:"message_effect_id,omitempty"`
	ProtectContent       *bool   `json:"protect_content,omitempty"`
	ReplyMarkup          any     `json:"reply_markup,omitempty"`
	ReplyParameters      any     `json:"reply_parameters,omitempty"`
}

func (x SendChecklistParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["chat_id"] = x.ChatID
	result["checklist"] = x.Checklist
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	return result
}
func (x GeneratedClient) SendChecklist(ctx context.Context, params SendChecklistParams) (Result, error) {
	return x.call(ctx, "sendChecklist", params.Params())
}

type SendContactParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	FirstName                  string      `json:"first_name"`
	LastName                   *string     `json:"last_name,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	PhoneNumber                string      `json:"phone_number"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	Vcard                      *string     `json:"vcard,omitempty"`
}

func (x SendContactParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	result["first_name"] = x.FirstName
	if x.LastName != nil {
		result["last_name"] = *x.LastName
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	result["phone_number"] = x.PhoneNumber
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.Vcard != nil {
		result["vcard"] = *x.Vcard
	}
	return result
}
func (x GeneratedClient) SendContact(ctx context.Context, params SendContactParams) (Result, error) {
	return x.call(ctx, "sendContact", params.Params())
}

type SendDiceParams struct {
	AllowPaidBroadcast      *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID    *string     `json:"business_connection_id,omitempty"`
	ChatID                  any         `json:"chat_id"`
	DirectMessagesTopicID   *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification     *bool       `json:"disable_notification,omitempty"`
	Emoji                   *string     `json:"emoji,omitempty"`
	MessageEffectID         *string     `json:"message_effect_id,omitempty"`
	MessageThreadID         *int64      `json:"message_thread_id,omitempty"`
	ProtectContent          *bool       `json:"protect_content,omitempty"`
	ReplyMarkup             ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters         any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters any         `json:"suggested_post_parameters,omitempty"`
}

func (x SendDiceParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Emoji != nil {
		result["emoji"] = *x.Emoji
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	return result
}
func (x GeneratedClient) SendDice(ctx context.Context, params SendDiceParams) (Result, error) {
	return x.call(ctx, "sendDice", params.Params())
}

type SendDocumentParams struct {
	AllowPaidBroadcast          *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID        *string     `json:"business_connection_id,omitempty"`
	Caption                     *string     `json:"caption,omitempty"`
	CaptionEntities             *[]any      `json:"caption_entities,omitempty"`
	ChatID                      any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID       *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableContentTypeDetection *bool       `json:"disable_content_type_detection,omitempty"`
	DisableNotification         *bool       `json:"disable_notification,omitempty"`
	Document                    any         `json:"document"`
	EphemeralMessageParameters  any         `json:"ephemeral_message_parameters,omitempty"`
	MessageEffectID             *string     `json:"message_effect_id,omitempty"`
	MessageThreadID             *int64      `json:"message_thread_id,omitempty"`
	ParseMode                   *string     `json:"parse_mode,omitempty"`
	ProtectContent              *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                 ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters             any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters     any         `json:"suggested_post_parameters,omitempty"`
	Thumbnail                   any         `json:"thumbnail,omitempty"`
}

func (x SendDocumentParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableContentTypeDetection != nil {
		result["disable_content_type_detection"] = *x.DisableContentTypeDetection
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["document"] = x.Document
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.Thumbnail != nil {
		result["thumbnail"] = x.Thumbnail
	}
	return result
}
func (x GeneratedClient) SendDocument(ctx context.Context, params SendDocumentParams) (Result, error) {
	return x.call(ctx, "sendDocument", params.Params())
}

type SendGameParams struct {
	AllowPaidBroadcast   *bool   `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id"`
	DisableNotification  *bool   `json:"disable_notification,omitempty"`
	GameShortName        string  `json:"game_short_name"`
	MessageEffectID      *string `json:"message_effect_id,omitempty"`
	MessageThreadID      *int64  `json:"message_thread_id,omitempty"`
	ProtectContent       *bool   `json:"protect_content,omitempty"`
	ReplyMarkup          any     `json:"reply_markup,omitempty"`
	ReplyParameters      any     `json:"reply_parameters,omitempty"`
}

func (x SendGameParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["game_short_name"] = x.GameShortName
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	return result
}
func (x GeneratedClient) SendGame(ctx context.Context, params SendGameParams) (Result, error) {
	return x.call(ctx, "sendGame", params.Params())
}

type SendGiftParams struct {
	ChatID        any     `json:"chat_id,omitempty"`
	GiftID        string  `json:"gift_id"`
	PayForUpgrade *bool   `json:"pay_for_upgrade,omitempty"`
	Text          *string `json:"text,omitempty"`
	TextEntities  *[]any  `json:"text_entities,omitempty"`
	TextParseMode *string `json:"text_parse_mode,omitempty"`
	UserID        *int64  `json:"user_id,omitempty"`
}

func (x SendGiftParams) Params() Params {
	result := Params{}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	result["gift_id"] = x.GiftID
	if x.PayForUpgrade != nil {
		result["pay_for_upgrade"] = *x.PayForUpgrade
	}
	if x.Text != nil {
		result["text"] = *x.Text
	}
	if x.TextEntities != nil {
		result["text_entities"] = *x.TextEntities
	}
	if x.TextParseMode != nil {
		result["text_parse_mode"] = *x.TextParseMode
	}
	if x.UserID != nil {
		result["user_id"] = *x.UserID
	}
	return result
}
func (x GeneratedClient) SendGift(ctx context.Context, params SendGiftParams) (Result, error) {
	return x.call(ctx, "sendGift", params.Params())
}

type SendInvoiceParams struct {
	AllowPaidBroadcast        *bool    `json:"allow_paid_broadcast,omitempty"`
	ChatID                    any      `json:"chat_id"`
	Currency                  string   `json:"currency"`
	Description               string   `json:"description"`
	DirectMessagesTopicID     *int64   `json:"direct_messages_topic_id,omitempty"`
	DisableNotification       *bool    `json:"disable_notification,omitempty"`
	IsFlexible                *bool    `json:"is_flexible,omitempty"`
	MaxTipAmount              *int64   `json:"max_tip_amount,omitempty"`
	MessageEffectID           *string  `json:"message_effect_id,omitempty"`
	MessageThreadID           *int64   `json:"message_thread_id,omitempty"`
	NeedEmail                 *bool    `json:"need_email,omitempty"`
	NeedName                  *bool    `json:"need_name,omitempty"`
	NeedPhoneNumber           *bool    `json:"need_phone_number,omitempty"`
	NeedShippingAddress       *bool    `json:"need_shipping_address,omitempty"`
	Payload                   string   `json:"payload"`
	PhotoHeight               *int64   `json:"photo_height,omitempty"`
	PhotoSize                 *int64   `json:"photo_size,omitempty"`
	PhotoURL                  *string  `json:"photo_url,omitempty"`
	PhotoWidth                *int64   `json:"photo_width,omitempty"`
	Prices                    []any    `json:"prices"`
	ProtectContent            *bool    `json:"protect_content,omitempty"`
	ProviderData              *string  `json:"provider_data,omitempty"`
	ProviderToken             *string  `json:"provider_token,omitempty"`
	ReplyMarkup               any      `json:"reply_markup,omitempty"`
	ReplyParameters           any      `json:"reply_parameters,omitempty"`
	SendEmailToProvider       *bool    `json:"send_email_to_provider,omitempty"`
	SendPhoneNumberToProvider *bool    `json:"send_phone_number_to_provider,omitempty"`
	StartParameter            *string  `json:"start_parameter,omitempty"`
	SuggestedPostParameters   any      `json:"suggested_post_parameters,omitempty"`
	SuggestedTipAmounts       *[]int64 `json:"suggested_tip_amounts,omitempty"`
	Title                     string   `json:"title"`
}

func (x SendInvoiceParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	result["chat_id"] = x.ChatID
	result["currency"] = x.Currency
	result["description"] = x.Description
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.IsFlexible != nil {
		result["is_flexible"] = *x.IsFlexible
	}
	if x.MaxTipAmount != nil {
		result["max_tip_amount"] = *x.MaxTipAmount
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.NeedEmail != nil {
		result["need_email"] = *x.NeedEmail
	}
	if x.NeedName != nil {
		result["need_name"] = *x.NeedName
	}
	if x.NeedPhoneNumber != nil {
		result["need_phone_number"] = *x.NeedPhoneNumber
	}
	if x.NeedShippingAddress != nil {
		result["need_shipping_address"] = *x.NeedShippingAddress
	}
	result["payload"] = x.Payload
	if x.PhotoHeight != nil {
		result["photo_height"] = *x.PhotoHeight
	}
	if x.PhotoSize != nil {
		result["photo_size"] = *x.PhotoSize
	}
	if x.PhotoURL != nil {
		result["photo_url"] = *x.PhotoURL
	}
	if x.PhotoWidth != nil {
		result["photo_width"] = *x.PhotoWidth
	}
	result["prices"] = x.Prices
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ProviderData != nil {
		result["provider_data"] = *x.ProviderData
	}
	if x.ProviderToken != nil {
		result["provider_token"] = *x.ProviderToken
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SendEmailToProvider != nil {
		result["send_email_to_provider"] = *x.SendEmailToProvider
	}
	if x.SendPhoneNumberToProvider != nil {
		result["send_phone_number_to_provider"] = *x.SendPhoneNumberToProvider
	}
	if x.StartParameter != nil {
		result["start_parameter"] = *x.StartParameter
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.SuggestedTipAmounts != nil {
		result["suggested_tip_amounts"] = *x.SuggestedTipAmounts
	}
	result["title"] = x.Title
	return result
}
func (x GeneratedClient) SendInvoice(ctx context.Context, params SendInvoiceParams) (Result, error) {
	return x.call(ctx, "sendInvoice", params.Params())
}

type SendLivePhotoParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	Caption                    *string     `json:"caption,omitempty"`
	CaptionEntities            *[]any      `json:"caption_entities,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	HasSpoiler                 *bool       `json:"has_spoiler,omitempty"`
	LivePhoto                  any         `json:"live_photo"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ParseMode                  *string     `json:"parse_mode,omitempty"`
	Photo                      any         `json:"photo"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia      *bool       `json:"show_caption_above_media,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
}

func (x SendLivePhotoParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.HasSpoiler != nil {
		result["has_spoiler"] = *x.HasSpoiler
	}
	result["live_photo"] = x.LivePhoto
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	result["photo"] = x.Photo
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	return result
}
func (x GeneratedClient) SendLivePhoto(ctx context.Context, params SendLivePhotoParams) (Result, error) {
	return x.call(ctx, "sendLivePhoto", params.Params())
}

type SendLocationParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	Heading                    *int64      `json:"heading,omitempty"`
	HorizontalAccuracy         *float64    `json:"horizontal_accuracy,omitempty"`
	Latitude                   float64     `json:"latitude"`
	LivePeriod                 *int64      `json:"live_period,omitempty"`
	Longitude                  float64     `json:"longitude"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ProximityAlertRadius       *int64      `json:"proximity_alert_radius,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
}

func (x SendLocationParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.Heading != nil {
		result["heading"] = *x.Heading
	}
	if x.HorizontalAccuracy != nil {
		result["horizontal_accuracy"] = *x.HorizontalAccuracy
	}
	result["latitude"] = x.Latitude
	if x.LivePeriod != nil {
		result["live_period"] = *x.LivePeriod
	}
	result["longitude"] = x.Longitude
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ProximityAlertRadius != nil {
		result["proximity_alert_radius"] = *x.ProximityAlertRadius
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	return result
}
func (x GeneratedClient) SendLocation(ctx context.Context, params SendLocationParams) (Result, error) {
	return x.call(ctx, "sendLocation", params.Params())
}

type SendMediaGroupParams struct {
	AllowPaidBroadcast    *bool        `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID  *string      `json:"business_connection_id,omitempty"`
	ChatID                any          `json:"chat_id"`
	DirectMessagesTopicID *int64       `json:"direct_messages_topic_id,omitempty"`
	DisableNotification   *bool        `json:"disable_notification,omitempty"`
	Media                 []InputMedia `json:"media"`
	MessageEffectID       *string      `json:"message_effect_id,omitempty"`
	MessageThreadID       *int64       `json:"message_thread_id,omitempty"`
	ProtectContent        *bool        `json:"protect_content,omitempty"`
	ReplyParameters       any          `json:"reply_parameters,omitempty"`
}

func (x SendMediaGroupParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["media"] = x.Media
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	return result
}
func (x GeneratedClient) SendMediaGroup(ctx context.Context, params SendMediaGroupParams) (Result, error) {
	return x.call(ctx, "sendMediaGroup", params.Params())
}

type SendMessageParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	Entities                   *[]any      `json:"entities,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	LinkPreviewOptions         any         `json:"link_preview_options,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ParseMode                  *string     `json:"parse_mode,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	Text                       string      `json:"text"`
}

func (x SendMessageParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Entities != nil {
		result["entities"] = *x.Entities
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.LinkPreviewOptions != nil {
		result["link_preview_options"] = x.LinkPreviewOptions
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	result["text"] = x.Text
	return result
}
func (x GeneratedClient) SendMessage(ctx context.Context, params SendMessageParams) (Result, error) {
	return x.call(ctx, "sendMessage", params.Params())
}

type SendMessageDraftParams struct {
	CanStop         *bool   `json:"can_stop,omitempty"`
	ChatID          int64   `json:"chat_id"`
	DraftID         int64   `json:"draft_id"`
	Entities        *[]any  `json:"entities,omitempty"`
	KeepOnStop      *bool   `json:"keep_on_stop,omitempty"`
	MessageThreadID *int64  `json:"message_thread_id,omitempty"`
	ParseMode       *string `json:"parse_mode,omitempty"`
	Text            *string `json:"text,omitempty"`
}

func (x SendMessageDraftParams) Params() Params {
	result := Params{}
	if x.CanStop != nil {
		result["can_stop"] = *x.CanStop
	}
	result["chat_id"] = x.ChatID
	result["draft_id"] = x.DraftID
	if x.Entities != nil {
		result["entities"] = *x.Entities
	}
	if x.KeepOnStop != nil {
		result["keep_on_stop"] = *x.KeepOnStop
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.Text != nil {
		result["text"] = *x.Text
	}
	return result
}
func (x GeneratedClient) SendMessageDraft(ctx context.Context, params SendMessageDraftParams) (Result, error) {
	return x.call(ctx, "sendMessageDraft", params.Params())
}

type SendPaidMediaParams struct {
	AllowPaidBroadcast      *bool            `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID    *string          `json:"business_connection_id,omitempty"`
	Caption                 *string          `json:"caption,omitempty"`
	CaptionEntities         *[]any           `json:"caption_entities,omitempty"`
	ChatID                  any              `json:"chat_id"`
	DirectMessagesTopicID   *int64           `json:"direct_messages_topic_id,omitempty"`
	DisableNotification     *bool            `json:"disable_notification,omitempty"`
	Media                   []InputPaidMedia `json:"media"`
	MessageThreadID         *int64           `json:"message_thread_id,omitempty"`
	ParseMode               *string          `json:"parse_mode,omitempty"`
	Payload                 *string          `json:"payload,omitempty"`
	ProtectContent          *bool            `json:"protect_content,omitempty"`
	ReplyMarkup             ReplyMarkup      `json:"reply_markup,omitempty"`
	ReplyParameters         any              `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia   *bool            `json:"show_caption_above_media,omitempty"`
	StarCount               int64            `json:"star_count"`
	SuggestedPostParameters any              `json:"suggested_post_parameters,omitempty"`
}

func (x SendPaidMediaParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	result["chat_id"] = x.ChatID
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	result["media"] = x.Media
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.Payload != nil {
		result["payload"] = *x.Payload
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	result["star_count"] = x.StarCount
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	return result
}
func (x GeneratedClient) SendPaidMedia(ctx context.Context, params SendPaidMediaParams) (Result, error) {
	return x.call(ctx, "sendPaidMedia", params.Params())
}

type SendPhotoParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	Caption                    *string     `json:"caption,omitempty"`
	CaptionEntities            *[]any      `json:"caption_entities,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	HasSpoiler                 *bool       `json:"has_spoiler,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ParseMode                  *string     `json:"parse_mode,omitempty"`
	Photo                      any         `json:"photo"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia      *bool       `json:"show_caption_above_media,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
}

func (x SendPhotoParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.HasSpoiler != nil {
		result["has_spoiler"] = *x.HasSpoiler
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	result["photo"] = x.Photo
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	return result
}
func (x GeneratedClient) SendPhoto(ctx context.Context, params SendPhotoParams) (Result, error) {
	return x.call(ctx, "sendPhoto", params.Params())
}

type SendPollParams struct {
	AllowAddingOptions     *bool          `json:"allow_adding_options,omitempty"`
	AllowPaidBroadcast     *bool          `json:"allow_paid_broadcast,omitempty"`
	AllowsMultipleAnswers  *bool          `json:"allows_multiple_answers,omitempty"`
	AllowsRevoting         *bool          `json:"allows_revoting,omitempty"`
	BusinessConnectionID   *string        `json:"business_connection_id,omitempty"`
	ChatID                 any            `json:"chat_id"`
	CloseDate              *int64         `json:"close_date,omitempty"`
	CorrectOptionIds       *[]int64       `json:"correct_option_ids,omitempty"`
	CountryCodes           *[]string      `json:"country_codes,omitempty"`
	Description            *string        `json:"description,omitempty"`
	DescriptionEntities    *[]any         `json:"description_entities,omitempty"`
	DescriptionParseMode   *string        `json:"description_parse_mode,omitempty"`
	DisableNotification    *bool          `json:"disable_notification,omitempty"`
	Explanation            *string        `json:"explanation,omitempty"`
	ExplanationEntities    *[]any         `json:"explanation_entities,omitempty"`
	ExplanationMedia       InputPollMedia `json:"explanation_media,omitempty"`
	ExplanationParseMode   *string        `json:"explanation_parse_mode,omitempty"`
	HideResultsUntilCloses *bool          `json:"hide_results_until_closes,omitempty"`
	IsAnonymous            *bool          `json:"is_anonymous,omitempty"`
	IsClosed               *bool          `json:"is_closed,omitempty"`
	Media                  InputPollMedia `json:"media,omitempty"`
	MembersOnly            *bool          `json:"members_only,omitempty"`
	MessageEffectID        *string        `json:"message_effect_id,omitempty"`
	MessageThreadID        *int64         `json:"message_thread_id,omitempty"`
	OpenPeriod             *int64         `json:"open_period,omitempty"`
	Options                []any          `json:"options"`
	ProtectContent         *bool          `json:"protect_content,omitempty"`
	Question               string         `json:"question"`
	QuestionEntities       *[]any         `json:"question_entities,omitempty"`
	QuestionParseMode      *string        `json:"question_parse_mode,omitempty"`
	ReplyMarkup            ReplyMarkup    `json:"reply_markup,omitempty"`
	ReplyParameters        any            `json:"reply_parameters,omitempty"`
	ShuffleOptions         *bool          `json:"shuffle_options,omitempty"`
	Type                   *string        `json:"type,omitempty"`
}

func (x SendPollParams) Params() Params {
	result := Params{}
	if x.AllowAddingOptions != nil {
		result["allow_adding_options"] = *x.AllowAddingOptions
	}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.AllowsMultipleAnswers != nil {
		result["allows_multiple_answers"] = *x.AllowsMultipleAnswers
	}
	if x.AllowsRevoting != nil {
		result["allows_revoting"] = *x.AllowsRevoting
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	if x.CloseDate != nil {
		result["close_date"] = *x.CloseDate
	}
	if x.CorrectOptionIds != nil {
		result["correct_option_ids"] = *x.CorrectOptionIds
	}
	if x.CountryCodes != nil {
		result["country_codes"] = *x.CountryCodes
	}
	if x.Description != nil {
		result["description"] = *x.Description
	}
	if x.DescriptionEntities != nil {
		result["description_entities"] = *x.DescriptionEntities
	}
	if x.DescriptionParseMode != nil {
		result["description_parse_mode"] = *x.DescriptionParseMode
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Explanation != nil {
		result["explanation"] = *x.Explanation
	}
	if x.ExplanationEntities != nil {
		result["explanation_entities"] = *x.ExplanationEntities
	}
	if x.ExplanationMedia != nil {
		result["explanation_media"] = x.ExplanationMedia
	}
	if x.ExplanationParseMode != nil {
		result["explanation_parse_mode"] = *x.ExplanationParseMode
	}
	if x.HideResultsUntilCloses != nil {
		result["hide_results_until_closes"] = *x.HideResultsUntilCloses
	}
	if x.IsAnonymous != nil {
		result["is_anonymous"] = *x.IsAnonymous
	}
	if x.IsClosed != nil {
		result["is_closed"] = *x.IsClosed
	}
	if x.Media != nil {
		result["media"] = x.Media
	}
	if x.MembersOnly != nil {
		result["members_only"] = *x.MembersOnly
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.OpenPeriod != nil {
		result["open_period"] = *x.OpenPeriod
	}
	result["options"] = x.Options
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	result["question"] = x.Question
	if x.QuestionEntities != nil {
		result["question_entities"] = *x.QuestionEntities
	}
	if x.QuestionParseMode != nil {
		result["question_parse_mode"] = *x.QuestionParseMode
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShuffleOptions != nil {
		result["shuffle_options"] = *x.ShuffleOptions
	}
	if x.Type != nil {
		result["type"] = *x.Type
	}
	return result
}
func (x GeneratedClient) SendPoll(ctx context.Context, params SendPollParams) (Result, error) {
	return x.call(ctx, "sendPoll", params.Params())
}

type SendRichMessageParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	RichMessage                any         `json:"rich_message"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
}

func (x SendRichMessageParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	result["rich_message"] = x.RichMessage
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	return result
}
func (x GeneratedClient) SendRichMessage(ctx context.Context, params SendRichMessageParams) (Result, error) {
	return x.call(ctx, "sendRichMessage", params.Params())
}

type SendRichMessageDraftParams struct {
	CanStop         *bool  `json:"can_stop,omitempty"`
	ChatID          int64  `json:"chat_id"`
	DraftID         int64  `json:"draft_id"`
	KeepOnStop      *bool  `json:"keep_on_stop,omitempty"`
	MessageThreadID *int64 `json:"message_thread_id,omitempty"`
	RichMessage     any    `json:"rich_message"`
}

func (x SendRichMessageDraftParams) Params() Params {
	result := Params{}
	if x.CanStop != nil {
		result["can_stop"] = *x.CanStop
	}
	result["chat_id"] = x.ChatID
	result["draft_id"] = x.DraftID
	if x.KeepOnStop != nil {
		result["keep_on_stop"] = *x.KeepOnStop
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	result["rich_message"] = x.RichMessage
	return result
}
func (x GeneratedClient) SendRichMessageDraft(ctx context.Context, params SendRichMessageDraftParams) (Result, error) {
	return x.call(ctx, "sendRichMessageDraft", params.Params())
}

type SendSharedWidgetParams struct {
	AllowPaidBroadcast    *bool       `json:"allow_paid_broadcast,omitempty"`
	Caption               *string     `json:"caption,omitempty"`
	CaptionEntities       *[]any      `json:"caption_entities,omitempty"`
	ChatData              *string     `json:"chat_data,omitempty"`
	ChatID                any         `json:"chat_id"`
	DisableNotification   *bool       `json:"disable_notification,omitempty"`
	MessageEffectID       *string     `json:"message_effect_id,omitempty"`
	MessageThreadID       *int64      `json:"message_thread_id,omitempty"`
	ParseMode             *string     `json:"parse_mode,omitempty"`
	ProtectContent        *bool       `json:"protect_content,omitempty"`
	ReplyMarkup           ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters       any         `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia *bool       `json:"show_caption_above_media,omitempty"`
	WidgetID              string      `json:"widget_id"`
}

func (x SendSharedWidgetParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatData != nil {
		result["chat_data"] = *x.ChatData
	}
	result["chat_id"] = x.ChatID
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	result["widget_id"] = x.WidgetID
	return result
}
func (x GeneratedClient) SendSharedWidget(ctx context.Context, params SendSharedWidgetParams) (Result, error) {
	return x.call(ctx, "sendSharedWidget", params.Params())
}

type SendStickerParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	Emoji                      *string     `json:"emoji,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	Sticker                    any         `json:"sticker"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
}

func (x SendStickerParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Emoji != nil {
		result["emoji"] = *x.Emoji
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	result["sticker"] = x.Sticker
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	return result
}
func (x GeneratedClient) SendSticker(ctx context.Context, params SendStickerParams) (Result, error) {
	return x.call(ctx, "sendSticker", params.Params())
}

type SendVenueParams struct {
	Address                    string      `json:"address"`
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	FoursquareID               *string     `json:"foursquare_id,omitempty"`
	FoursquareType             *string     `json:"foursquare_type,omitempty"`
	GooglePlaceID              *string     `json:"google_place_id,omitempty"`
	GooglePlaceType            *string     `json:"google_place_type,omitempty"`
	Latitude                   float64     `json:"latitude"`
	Longitude                  float64     `json:"longitude"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	Title                      string      `json:"title"`
}

func (x SendVenueParams) Params() Params {
	result := Params{}
	result["address"] = x.Address
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.FoursquareID != nil {
		result["foursquare_id"] = *x.FoursquareID
	}
	if x.FoursquareType != nil {
		result["foursquare_type"] = *x.FoursquareType
	}
	if x.GooglePlaceID != nil {
		result["google_place_id"] = *x.GooglePlaceID
	}
	if x.GooglePlaceType != nil {
		result["google_place_type"] = *x.GooglePlaceType
	}
	result["latitude"] = x.Latitude
	result["longitude"] = x.Longitude
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	result["title"] = x.Title
	return result
}
func (x GeneratedClient) SendVenue(ctx context.Context, params SendVenueParams) (Result, error) {
	return x.call(ctx, "sendVenue", params.Params())
}

type SendVideoParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	Caption                    *string     `json:"caption,omitempty"`
	CaptionEntities            *[]any      `json:"caption_entities,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	Cover                      any         `json:"cover,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	Duration                   *int64      `json:"duration,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	HasSpoiler                 *bool       `json:"has_spoiler,omitempty"`
	Height                     *int64      `json:"height,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ParseMode                  *string     `json:"parse_mode,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia      *bool       `json:"show_caption_above_media,omitempty"`
	StartTimestamp             *int64      `json:"start_timestamp,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	SupportsStreaming          *bool       `json:"supports_streaming,omitempty"`
	Thumbnail                  any         `json:"thumbnail,omitempty"`
	Video                      any         `json:"video"`
	Width                      *int64      `json:"width,omitempty"`
}

func (x SendVideoParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.Cover != nil {
		result["cover"] = x.Cover
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Duration != nil {
		result["duration"] = *x.Duration
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.HasSpoiler != nil {
		result["has_spoiler"] = *x.HasSpoiler
	}
	if x.Height != nil {
		result["height"] = *x.Height
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	if x.StartTimestamp != nil {
		result["start_timestamp"] = *x.StartTimestamp
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.SupportsStreaming != nil {
		result["supports_streaming"] = *x.SupportsStreaming
	}
	if x.Thumbnail != nil {
		result["thumbnail"] = x.Thumbnail
	}
	result["video"] = x.Video
	if x.Width != nil {
		result["width"] = *x.Width
	}
	return result
}
func (x GeneratedClient) SendVideo(ctx context.Context, params SendVideoParams) (Result, error) {
	return x.call(ctx, "sendVideo", params.Params())
}

type SendVideoNoteParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	Duration                   *int64      `json:"duration,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	Length                     *int64      `json:"length,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	Thumbnail                  any         `json:"thumbnail,omitempty"`
	VideoNote                  any         `json:"video_note"`
}

func (x SendVideoNoteParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Duration != nil {
		result["duration"] = *x.Duration
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.Length != nil {
		result["length"] = *x.Length
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	if x.Thumbnail != nil {
		result["thumbnail"] = x.Thumbnail
	}
	result["video_note"] = x.VideoNote
	return result
}
func (x GeneratedClient) SendVideoNote(ctx context.Context, params SendVideoNoteParams) (Result, error) {
	return x.call(ctx, "sendVideoNote", params.Params())
}

type SendVoiceParams struct {
	AllowPaidBroadcast         *bool       `json:"allow_paid_broadcast,omitempty"`
	BusinessConnectionID       *string     `json:"business_connection_id,omitempty"`
	Caption                    *string     `json:"caption,omitempty"`
	CaptionEntities            *[]any      `json:"caption_entities,omitempty"`
	ChatID                     any         `json:"chat_id,omitempty"`
	DirectMessagesTopicID      *int64      `json:"direct_messages_topic_id,omitempty"`
	DisableNotification        *bool       `json:"disable_notification,omitempty"`
	Duration                   *int64      `json:"duration,omitempty"`
	EphemeralMessageParameters any         `json:"ephemeral_message_parameters,omitempty"`
	MessageEffectID            *string     `json:"message_effect_id,omitempty"`
	MessageThreadID            *int64      `json:"message_thread_id,omitempty"`
	ParseMode                  *string     `json:"parse_mode,omitempty"`
	ProtectContent             *bool       `json:"protect_content,omitempty"`
	ReplyMarkup                ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters            any         `json:"reply_parameters,omitempty"`
	SuggestedPostParameters    any         `json:"suggested_post_parameters,omitempty"`
	Voice                      any         `json:"voice"`
}

func (x SendVoiceParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.DirectMessagesTopicID != nil {
		result["direct_messages_topic_id"] = *x.DirectMessagesTopicID
	}
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Duration != nil {
		result["duration"] = *x.Duration
	}
	if x.EphemeralMessageParameters != nil {
		result["ephemeral_message_parameters"] = x.EphemeralMessageParameters
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.SuggestedPostParameters != nil {
		result["suggested_post_parameters"] = x.SuggestedPostParameters
	}
	result["voice"] = x.Voice
	return result
}
func (x GeneratedClient) SendVoice(ctx context.Context, params SendVoiceParams) (Result, error) {
	return x.call(ctx, "sendVoice", params.Params())
}

type SendWidgetParams struct {
	AllowPaidBroadcast    *bool       `json:"allow_paid_broadcast,omitempty"`
	AllowQueries          *bool       `json:"allow_queries,omitempty"`
	Caption               *string     `json:"caption,omitempty"`
	CaptionEntities       *[]any      `json:"caption_entities,omitempty"`
	ChatData              *string     `json:"chat_data,omitempty"`
	ChatID                any         `json:"chat_id"`
	DisableNotification   *bool       `json:"disable_notification,omitempty"`
	Height                *int64      `json:"height,omitempty"`
	Html                  string      `json:"html"`
	IsShared              *bool       `json:"is_shared,omitempty"`
	MessageEffectID       *string     `json:"message_effect_id,omitempty"`
	MessageThreadID       *int64      `json:"message_thread_id,omitempty"`
	ParseMode             *string     `json:"parse_mode,omitempty"`
	ProtectContent        *bool       `json:"protect_content,omitempty"`
	PublicData            *string     `json:"public_data,omitempty"`
	ReplyMarkup           ReplyMarkup `json:"reply_markup,omitempty"`
	ReplyParameters       any         `json:"reply_parameters,omitempty"`
	ShowCaptionAboveMedia *bool       `json:"show_caption_above_media,omitempty"`
	Width                 *int64      `json:"width,omitempty"`
}

func (x SendWidgetParams) Params() Params {
	result := Params{}
	if x.AllowPaidBroadcast != nil {
		result["allow_paid_broadcast"] = *x.AllowPaidBroadcast
	}
	if x.AllowQueries != nil {
		result["allow_queries"] = *x.AllowQueries
	}
	if x.Caption != nil {
		result["caption"] = *x.Caption
	}
	if x.CaptionEntities != nil {
		result["caption_entities"] = *x.CaptionEntities
	}
	if x.ChatData != nil {
		result["chat_data"] = *x.ChatData
	}
	result["chat_id"] = x.ChatID
	if x.DisableNotification != nil {
		result["disable_notification"] = *x.DisableNotification
	}
	if x.Height != nil {
		result["height"] = *x.Height
	}
	result["html"] = x.Html
	if x.IsShared != nil {
		result["is_shared"] = *x.IsShared
	}
	if x.MessageEffectID != nil {
		result["message_effect_id"] = *x.MessageEffectID
	}
	if x.MessageThreadID != nil {
		result["message_thread_id"] = *x.MessageThreadID
	}
	if x.ParseMode != nil {
		result["parse_mode"] = *x.ParseMode
	}
	if x.ProtectContent != nil {
		result["protect_content"] = *x.ProtectContent
	}
	if x.PublicData != nil {
		result["public_data"] = *x.PublicData
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	if x.ReplyParameters != nil {
		result["reply_parameters"] = x.ReplyParameters
	}
	if x.ShowCaptionAboveMedia != nil {
		result["show_caption_above_media"] = *x.ShowCaptionAboveMedia
	}
	if x.Width != nil {
		result["width"] = *x.Width
	}
	return result
}
func (x GeneratedClient) SendWidget(ctx context.Context, params SendWidgetParams) (Result, error) {
	return x.call(ctx, "sendWidget", params.Params())
}

type SetBusinessAccountBioParams struct {
	Bio                  *string `json:"bio,omitempty"`
	BusinessConnectionID string  `json:"business_connection_id"`
}

func (x SetBusinessAccountBioParams) Params() Params {
	result := Params{}
	if x.Bio != nil {
		result["bio"] = *x.Bio
	}
	result["business_connection_id"] = x.BusinessConnectionID
	return result
}
func (x GeneratedClient) SetBusinessAccountBio(ctx context.Context, params SetBusinessAccountBioParams) (Result, error) {
	return x.call(ctx, "setBusinessAccountBio", params.Params())
}

type SetBusinessAccountGiftSettingsParams struct {
	AcceptedGiftTypes    any    `json:"accepted_gift_types"`
	BusinessConnectionID string `json:"business_connection_id"`
	ShowGiftButton       bool   `json:"show_gift_button"`
}

func (x SetBusinessAccountGiftSettingsParams) Params() Params {
	result := Params{}
	result["accepted_gift_types"] = x.AcceptedGiftTypes
	result["business_connection_id"] = x.BusinessConnectionID
	result["show_gift_button"] = x.ShowGiftButton
	return result
}
func (x GeneratedClient) SetBusinessAccountGiftSettings(ctx context.Context, params SetBusinessAccountGiftSettingsParams) (Result, error) {
	return x.call(ctx, "setBusinessAccountGiftSettings", params.Params())
}

type SetBusinessAccountNameParams struct {
	BusinessConnectionID string  `json:"business_connection_id"`
	FirstName            string  `json:"first_name"`
	LastName             *string `json:"last_name,omitempty"`
}

func (x SetBusinessAccountNameParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["first_name"] = x.FirstName
	if x.LastName != nil {
		result["last_name"] = *x.LastName
	}
	return result
}
func (x GeneratedClient) SetBusinessAccountName(ctx context.Context, params SetBusinessAccountNameParams) (Result, error) {
	return x.call(ctx, "setBusinessAccountName", params.Params())
}

type SetBusinessAccountProfilePhotoParams struct {
	BusinessConnectionID string            `json:"business_connection_id"`
	IsPublic             *bool             `json:"is_public,omitempty"`
	Photo                InputProfilePhoto `json:"photo"`
}

func (x SetBusinessAccountProfilePhotoParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	if x.IsPublic != nil {
		result["is_public"] = *x.IsPublic
	}
	result["photo"] = x.Photo
	return result
}
func (x GeneratedClient) SetBusinessAccountProfilePhoto(ctx context.Context, params SetBusinessAccountProfilePhotoParams) (Result, error) {
	return x.call(ctx, "setBusinessAccountProfilePhoto", params.Params())
}

type SetBusinessAccountUsernameParams struct {
	BusinessConnectionID string  `json:"business_connection_id"`
	Username             *string `json:"username,omitempty"`
}

func (x SetBusinessAccountUsernameParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	if x.Username != nil {
		result["username"] = *x.Username
	}
	return result
}
func (x GeneratedClient) SetBusinessAccountUsername(ctx context.Context, params SetBusinessAccountUsernameParams) (Result, error) {
	return x.call(ctx, "setBusinessAccountUsername", params.Params())
}

type SetChatAdministratorCustomTitleParams struct {
	ChatID      any    `json:"chat_id"`
	CustomTitle string `json:"custom_title"`
	UserID      int64  `json:"user_id"`
}

func (x SetChatAdministratorCustomTitleParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["custom_title"] = x.CustomTitle
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SetChatAdministratorCustomTitle(ctx context.Context, params SetChatAdministratorCustomTitleParams) (Result, error) {
	return x.call(ctx, "setChatAdministratorCustomTitle", params.Params())
}

type SetChatDescriptionParams struct {
	ChatID      any     `json:"chat_id"`
	Description *string `json:"description,omitempty"`
}

func (x SetChatDescriptionParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.Description != nil {
		result["description"] = *x.Description
	}
	return result
}
func (x GeneratedClient) SetChatDescription(ctx context.Context, params SetChatDescriptionParams) (Result, error) {
	return x.call(ctx, "setChatDescription", params.Params())
}

type SetChatMemberTagParams struct {
	ChatID any     `json:"chat_id"`
	Tag    *string `json:"tag,omitempty"`
	UserID int64   `json:"user_id"`
}

func (x SetChatMemberTagParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.Tag != nil {
		result["tag"] = *x.Tag
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SetChatMemberTag(ctx context.Context, params SetChatMemberTagParams) (Result, error) {
	return x.call(ctx, "setChatMemberTag", params.Params())
}

type SetChatMenuButtonParams struct {
	ChatID     *int64     `json:"chat_id,omitempty"`
	MenuButton MenuButton `json:"menu_button,omitempty"`
}

func (x SetChatMenuButtonParams) Params() Params {
	result := Params{}
	if x.ChatID != nil {
		result["chat_id"] = *x.ChatID
	}
	if x.MenuButton != nil {
		result["menu_button"] = x.MenuButton
	}
	return result
}
func (x GeneratedClient) SetChatMenuButton(ctx context.Context, params SetChatMenuButtonParams) (Result, error) {
	return x.call(ctx, "setChatMenuButton", params.Params())
}

type SetChatPermissionsParams struct {
	ChatID                        any   `json:"chat_id"`
	Permissions                   any   `json:"permissions"`
	UseIndependentChatPermissions *bool `json:"use_independent_chat_permissions,omitempty"`
}

func (x SetChatPermissionsParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["permissions"] = x.Permissions
	if x.UseIndependentChatPermissions != nil {
		result["use_independent_chat_permissions"] = *x.UseIndependentChatPermissions
	}
	return result
}
func (x GeneratedClient) SetChatPermissions(ctx context.Context, params SetChatPermissionsParams) (Result, error) {
	return x.call(ctx, "setChatPermissions", params.Params())
}

type SetChatPhotoParams struct {
	ChatID any    `json:"chat_id"`
	Photo  Upload `json:"photo"`
}

func (x SetChatPhotoParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["photo"] = x.Photo
	return result
}
func (x GeneratedClient) SetChatPhoto(ctx context.Context, params SetChatPhotoParams) (Result, error) {
	return x.call(ctx, "setChatPhoto", params.Params())
}

type SetChatStickerSetParams struct {
	ChatID         any    `json:"chat_id"`
	StickerSetName string `json:"sticker_set_name"`
}

func (x SetChatStickerSetParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["sticker_set_name"] = x.StickerSetName
	return result
}
func (x GeneratedClient) SetChatStickerSet(ctx context.Context, params SetChatStickerSetParams) (Result, error) {
	return x.call(ctx, "setChatStickerSet", params.Params())
}

type SetChatTitleParams struct {
	ChatID any    `json:"chat_id"`
	Title  string `json:"title"`
}

func (x SetChatTitleParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["title"] = x.Title
	return result
}
func (x GeneratedClient) SetChatTitle(ctx context.Context, params SetChatTitleParams) (Result, error) {
	return x.call(ctx, "setChatTitle", params.Params())
}

type SetCustomEmojiStickerSetThumbnailParams struct {
	CustomEmojiID *string `json:"custom_emoji_id,omitempty"`
	Name          string  `json:"name"`
}

func (x SetCustomEmojiStickerSetThumbnailParams) Params() Params {
	result := Params{}
	if x.CustomEmojiID != nil {
		result["custom_emoji_id"] = *x.CustomEmojiID
	}
	result["name"] = x.Name
	return result
}
func (x GeneratedClient) SetCustomEmojiStickerSetThumbnail(ctx context.Context, params SetCustomEmojiStickerSetThumbnailParams) (Result, error) {
	return x.call(ctx, "setCustomEmojiStickerSetThumbnail", params.Params())
}

type SetGameScoreParams struct {
	ChatID             *int64  `json:"chat_id,omitempty"`
	DisableEditMessage *bool   `json:"disable_edit_message,omitempty"`
	Force              *bool   `json:"force,omitempty"`
	InlineMessageID    *string `json:"inline_message_id,omitempty"`
	MessageID          *int64  `json:"message_id,omitempty"`
	Score              int64   `json:"score"`
	UserID             int64   `json:"user_id"`
}

func (x SetGameScoreParams) Params() Params {
	result := Params{}
	if x.ChatID != nil {
		result["chat_id"] = *x.ChatID
	}
	if x.DisableEditMessage != nil {
		result["disable_edit_message"] = *x.DisableEditMessage
	}
	if x.Force != nil {
		result["force"] = *x.Force
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	result["score"] = x.Score
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SetGameScore(ctx context.Context, params SetGameScoreParams) (Result, error) {
	return x.call(ctx, "setGameScore", params.Params())
}

type SetManagedBotAccessSettingsParams struct {
	AddedUserIds       *[]int64 `json:"added_user_ids,omitempty"`
	IsAccessRestricted bool     `json:"is_access_restricted"`
	UserID             int64    `json:"user_id"`
}

func (x SetManagedBotAccessSettingsParams) Params() Params {
	result := Params{}
	if x.AddedUserIds != nil {
		result["added_user_ids"] = *x.AddedUserIds
	}
	result["is_access_restricted"] = x.IsAccessRestricted
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SetManagedBotAccessSettings(ctx context.Context, params SetManagedBotAccessSettingsParams) (Result, error) {
	return x.call(ctx, "setManagedBotAccessSettings", params.Params())
}

type SetMessageReactionParams struct {
	ChatID    any            `json:"chat_id"`
	IsBig     *bool          `json:"is_big,omitempty"`
	MessageID int64          `json:"message_id"`
	Reaction  []ReactionType `json:"reaction,omitempty"`
}

func (x SetMessageReactionParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.IsBig != nil {
		result["is_big"] = *x.IsBig
	}
	result["message_id"] = x.MessageID
	if x.Reaction != nil {
		result["reaction"] = x.Reaction
	}
	return result
}
func (x GeneratedClient) SetMessageReaction(ctx context.Context, params SetMessageReactionParams) (Result, error) {
	return x.call(ctx, "setMessageReaction", params.Params())
}

type SetMyCommandsParams struct {
	Commands     []any           `json:"commands"`
	LanguageCode *string         `json:"language_code,omitempty"`
	Scope        BotCommandScope `json:"scope,omitempty"`
}

func (x SetMyCommandsParams) Params() Params {
	result := Params{}
	result["commands"] = x.Commands
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	if x.Scope != nil {
		result["scope"] = x.Scope
	}
	return result
}
func (x GeneratedClient) SetMyCommands(ctx context.Context, params SetMyCommandsParams) (Result, error) {
	return x.call(ctx, "setMyCommands", params.Params())
}

type SetMyDefaultAdministratorRightsParams struct {
	ForChannels *bool `json:"for_channels,omitempty"`
	Rights      any   `json:"rights,omitempty"`
}

func (x SetMyDefaultAdministratorRightsParams) Params() Params {
	result := Params{}
	if x.ForChannels != nil {
		result["for_channels"] = *x.ForChannels
	}
	if x.Rights != nil {
		result["rights"] = x.Rights
	}
	return result
}
func (x GeneratedClient) SetMyDefaultAdministratorRights(ctx context.Context, params SetMyDefaultAdministratorRightsParams) (Result, error) {
	return x.call(ctx, "setMyDefaultAdministratorRights", params.Params())
}

type SetMyDescriptionParams struct {
	Description  *string `json:"description,omitempty"`
	LanguageCode *string `json:"language_code,omitempty"`
}

func (x SetMyDescriptionParams) Params() Params {
	result := Params{}
	if x.Description != nil {
		result["description"] = *x.Description
	}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	return result
}
func (x GeneratedClient) SetMyDescription(ctx context.Context, params SetMyDescriptionParams) (Result, error) {
	return x.call(ctx, "setMyDescription", params.Params())
}

type SetMyNameParams struct {
	LanguageCode *string `json:"language_code,omitempty"`
	Name         *string `json:"name,omitempty"`
}

func (x SetMyNameParams) Params() Params {
	result := Params{}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	if x.Name != nil {
		result["name"] = *x.Name
	}
	return result
}
func (x GeneratedClient) SetMyName(ctx context.Context, params SetMyNameParams) (Result, error) {
	return x.call(ctx, "setMyName", params.Params())
}

type SetMyProfilePhotoParams struct {
	Photo InputProfilePhoto `json:"photo"`
}

func (x SetMyProfilePhotoParams) Params() Params {
	result := Params{}
	result["photo"] = x.Photo
	return result
}
func (x GeneratedClient) SetMyProfilePhoto(ctx context.Context, params SetMyProfilePhotoParams) (Result, error) {
	return x.call(ctx, "setMyProfilePhoto", params.Params())
}

type SetMySettingsParams struct {
	AllowsUsersToCreateTopics      *bool   `json:"allows_users_to_create_topics,omitempty"`
	CallbackQueryMode              *string `json:"callback_query_mode,omitempty"`
	CanCommunicateWithBots         *bool   `json:"can_communicate_with_bots,omitempty"`
	CanConnectToBusiness           *bool   `json:"can_connect_to_business,omitempty"`
	CanJoinGroups                  *bool   `json:"can_join_groups,omitempty"`
	CanManageBots                  *bool   `json:"can_manage_bots,omitempty"`
	CanReadAllGroupMessages        *bool   `json:"can_read_all_group_messages,omitempty"`
	HasTopicSidebar                *bool   `json:"has_topic_sidebar,omitempty"`
	HasTopicsEnabled               *bool   `json:"has_topics_enabled,omitempty"`
	InlineFeedbackShareDenominator *int64  `json:"inline_feedback_share_denominator,omitempty"`
	InlineQueryPlaceholder         *string `json:"inline_query_placeholder,omitempty"`
	NeedsInlineQueryLocation       *bool   `json:"needs_inline_query_location,omitempty"`
	SupportsGuestQueries           *bool   `json:"supports_guest_queries,omitempty"`
	SupportsInlineQueries          *bool   `json:"supports_inline_queries,omitempty"`
	SupportsJoinRequestQueries     *bool   `json:"supports_join_request_queries,omitempty"`
}

func (x SetMySettingsParams) Params() Params {
	result := Params{}
	if x.AllowsUsersToCreateTopics != nil {
		result["allows_users_to_create_topics"] = *x.AllowsUsersToCreateTopics
	}
	if x.CallbackQueryMode != nil {
		result["callback_query_mode"] = *x.CallbackQueryMode
	}
	if x.CanCommunicateWithBots != nil {
		result["can_communicate_with_bots"] = *x.CanCommunicateWithBots
	}
	if x.CanConnectToBusiness != nil {
		result["can_connect_to_business"] = *x.CanConnectToBusiness
	}
	if x.CanJoinGroups != nil {
		result["can_join_groups"] = *x.CanJoinGroups
	}
	if x.CanManageBots != nil {
		result["can_manage_bots"] = *x.CanManageBots
	}
	if x.CanReadAllGroupMessages != nil {
		result["can_read_all_group_messages"] = *x.CanReadAllGroupMessages
	}
	if x.HasTopicSidebar != nil {
		result["has_topic_sidebar"] = *x.HasTopicSidebar
	}
	if x.HasTopicsEnabled != nil {
		result["has_topics_enabled"] = *x.HasTopicsEnabled
	}
	if x.InlineFeedbackShareDenominator != nil {
		result["inline_feedback_share_denominator"] = *x.InlineFeedbackShareDenominator
	}
	if x.InlineQueryPlaceholder != nil {
		result["inline_query_placeholder"] = *x.InlineQueryPlaceholder
	}
	if x.NeedsInlineQueryLocation != nil {
		result["needs_inline_query_location"] = *x.NeedsInlineQueryLocation
	}
	if x.SupportsGuestQueries != nil {
		result["supports_guest_queries"] = *x.SupportsGuestQueries
	}
	if x.SupportsInlineQueries != nil {
		result["supports_inline_queries"] = *x.SupportsInlineQueries
	}
	if x.SupportsJoinRequestQueries != nil {
		result["supports_join_request_queries"] = *x.SupportsJoinRequestQueries
	}
	return result
}
func (x GeneratedClient) SetMySettings(ctx context.Context, params SetMySettingsParams) (Result, error) {
	return x.call(ctx, "setMySettings", params.Params())
}

type SetMyShortDescriptionParams struct {
	LanguageCode     *string `json:"language_code,omitempty"`
	ShortDescription *string `json:"short_description,omitempty"`
}

func (x SetMyShortDescriptionParams) Params() Params {
	result := Params{}
	if x.LanguageCode != nil {
		result["language_code"] = *x.LanguageCode
	}
	if x.ShortDescription != nil {
		result["short_description"] = *x.ShortDescription
	}
	return result
}
func (x GeneratedClient) SetMyShortDescription(ctx context.Context, params SetMyShortDescriptionParams) (Result, error) {
	return x.call(ctx, "setMyShortDescription", params.Params())
}

type SetPassportDataErrorsParams struct {
	Errors []PassportElementError `json:"errors"`
	UserID int64                  `json:"user_id"`
}

func (x SetPassportDataErrorsParams) Params() Params {
	result := Params{}
	result["errors"] = x.Errors
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SetPassportDataErrors(ctx context.Context, params SetPassportDataErrorsParams) (Result, error) {
	return x.call(ctx, "setPassportDataErrors", params.Params())
}

type SetStickerEmojiListParams struct {
	EmojiList []string `json:"emoji_list"`
	Sticker   string   `json:"sticker"`
}

func (x SetStickerEmojiListParams) Params() Params {
	result := Params{}
	result["emoji_list"] = x.EmojiList
	result["sticker"] = x.Sticker
	return result
}
func (x GeneratedClient) SetStickerEmojiList(ctx context.Context, params SetStickerEmojiListParams) (Result, error) {
	return x.call(ctx, "setStickerEmojiList", params.Params())
}

type SetStickerKeywordsParams struct {
	Keywords *[]string `json:"keywords,omitempty"`
	Sticker  string    `json:"sticker"`
}

func (x SetStickerKeywordsParams) Params() Params {
	result := Params{}
	if x.Keywords != nil {
		result["keywords"] = *x.Keywords
	}
	result["sticker"] = x.Sticker
	return result
}
func (x GeneratedClient) SetStickerKeywords(ctx context.Context, params SetStickerKeywordsParams) (Result, error) {
	return x.call(ctx, "setStickerKeywords", params.Params())
}

type SetStickerMaskPositionParams struct {
	MaskPosition any    `json:"mask_position,omitempty"`
	Sticker      string `json:"sticker"`
}

func (x SetStickerMaskPositionParams) Params() Params {
	result := Params{}
	if x.MaskPosition != nil {
		result["mask_position"] = x.MaskPosition
	}
	result["sticker"] = x.Sticker
	return result
}
func (x GeneratedClient) SetStickerMaskPosition(ctx context.Context, params SetStickerMaskPositionParams) (Result, error) {
	return x.call(ctx, "setStickerMaskPosition", params.Params())
}

type SetStickerPositionInSetParams struct {
	Position int64  `json:"position"`
	Sticker  string `json:"sticker"`
}

func (x SetStickerPositionInSetParams) Params() Params {
	result := Params{}
	result["position"] = x.Position
	result["sticker"] = x.Sticker
	return result
}
func (x GeneratedClient) SetStickerPositionInSet(ctx context.Context, params SetStickerPositionInSetParams) (Result, error) {
	return x.call(ctx, "setStickerPositionInSet", params.Params())
}

type SetStickerSetThumbnailParams struct {
	Format    string `json:"format"`
	Name      string `json:"name"`
	Thumbnail any    `json:"thumbnail,omitempty"`
	UserID    int64  `json:"user_id"`
}

func (x SetStickerSetThumbnailParams) Params() Params {
	result := Params{}
	result["format"] = x.Format
	result["name"] = x.Name
	if x.Thumbnail != nil {
		result["thumbnail"] = x.Thumbnail
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SetStickerSetThumbnail(ctx context.Context, params SetStickerSetThumbnailParams) (Result, error) {
	return x.call(ctx, "setStickerSetThumbnail", params.Params())
}

type SetStickerSetTitleParams struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

func (x SetStickerSetTitleParams) Params() Params {
	result := Params{}
	result["name"] = x.Name
	result["title"] = x.Title
	return result
}
func (x GeneratedClient) SetStickerSetTitle(ctx context.Context, params SetStickerSetTitleParams) (Result, error) {
	return x.call(ctx, "setStickerSetTitle", params.Params())
}

type SetUserEmojiStatusParams struct {
	EmojiStatusCustomEmojiID  *string `json:"emoji_status_custom_emoji_id,omitempty"`
	EmojiStatusExpirationDate *int64  `json:"emoji_status_expiration_date,omitempty"`
	UserID                    int64   `json:"user_id"`
}

func (x SetUserEmojiStatusParams) Params() Params {
	result := Params{}
	if x.EmojiStatusCustomEmojiID != nil {
		result["emoji_status_custom_emoji_id"] = *x.EmojiStatusCustomEmojiID
	}
	if x.EmojiStatusExpirationDate != nil {
		result["emoji_status_expiration_date"] = *x.EmojiStatusExpirationDate
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) SetUserEmojiStatus(ctx context.Context, params SetUserEmojiStatusParams) (Result, error) {
	return x.call(ctx, "setUserEmojiStatus", params.Params())
}

type SetWebhookParams struct {
	AllowedUpdates     *[]string `json:"allowed_updates,omitempty"`
	Certificate        *Upload   `json:"certificate,omitempty"`
	DropPendingUpdates *bool     `json:"drop_pending_updates,omitempty"`
	IpAddress          *string   `json:"ip_address,omitempty"`
	MaxConnections     *int64    `json:"max_connections,omitempty"`
	SecretToken        *string   `json:"secret_token,omitempty"`
	URL                string    `json:"url"`
}

func (x SetWebhookParams) Params() Params {
	result := Params{}
	if x.AllowedUpdates != nil {
		result["allowed_updates"] = *x.AllowedUpdates
	}
	if x.Certificate != nil {
		result["certificate"] = *x.Certificate
	}
	if x.DropPendingUpdates != nil {
		result["drop_pending_updates"] = *x.DropPendingUpdates
	}
	if x.IpAddress != nil {
		result["ip_address"] = *x.IpAddress
	}
	if x.MaxConnections != nil {
		result["max_connections"] = *x.MaxConnections
	}
	if x.SecretToken != nil {
		result["secret_token"] = *x.SecretToken
	}
	result["url"] = x.URL
	return result
}
func (x GeneratedClient) SetWebhook(ctx context.Context, params SetWebhookParams) (Result, error) {
	return x.call(ctx, "setWebhook", params.Params())
}

type StopMessageLiveLocationParams struct {
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id,omitempty"`
	InlineMessageID      *string `json:"inline_message_id,omitempty"`
	MessageID            *int64  `json:"message_id,omitempty"`
	ReplyMarkup          any     `json:"reply_markup,omitempty"`
}

func (x StopMessageLiveLocationParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	if x.ChatID != nil {
		result["chat_id"] = x.ChatID
	}
	if x.InlineMessageID != nil {
		result["inline_message_id"] = *x.InlineMessageID
	}
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) StopMessageLiveLocation(ctx context.Context, params StopMessageLiveLocationParams) (Result, error) {
	return x.call(ctx, "stopMessageLiveLocation", params.Params())
}

type StopPollParams struct {
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id"`
	MessageID            int64   `json:"message_id"`
	ReplyMarkup          any     `json:"reply_markup,omitempty"`
}

func (x StopPollParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	result["message_id"] = x.MessageID
	if x.ReplyMarkup != nil {
		result["reply_markup"] = x.ReplyMarkup
	}
	return result
}
func (x GeneratedClient) StopPoll(ctx context.Context, params StopPollParams) (Result, error) {
	return x.call(ctx, "stopPoll", params.Params())
}

type TransferBusinessAccountStarsParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	StarCount            int64  `json:"star_count"`
}

func (x TransferBusinessAccountStarsParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["star_count"] = x.StarCount
	return result
}
func (x GeneratedClient) TransferBusinessAccountStars(ctx context.Context, params TransferBusinessAccountStarsParams) (Result, error) {
	return x.call(ctx, "transferBusinessAccountStars", params.Params())
}

type TransferGiftParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	NewOwnerChatID       int64  `json:"new_owner_chat_id"`
	OwnedGiftID          string `json:"owned_gift_id"`
	StarCount            *int64 `json:"star_count,omitempty"`
}

func (x TransferGiftParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	result["new_owner_chat_id"] = x.NewOwnerChatID
	result["owned_gift_id"] = x.OwnedGiftID
	if x.StarCount != nil {
		result["star_count"] = *x.StarCount
	}
	return result
}
func (x GeneratedClient) TransferGift(ctx context.Context, params TransferGiftParams) (Result, error) {
	return x.call(ctx, "transferGift", params.Params())
}

type UnbanChatMemberParams struct {
	ChatID       any   `json:"chat_id"`
	OnlyIfBanned *bool `json:"only_if_banned,omitempty"`
	UserID       int64 `json:"user_id"`
}

func (x UnbanChatMemberParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.OnlyIfBanned != nil {
		result["only_if_banned"] = *x.OnlyIfBanned
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) UnbanChatMember(ctx context.Context, params UnbanChatMemberParams) (Result, error) {
	return x.call(ctx, "unbanChatMember", params.Params())
}

type UnbanChatSenderChatParams struct {
	ChatID       any   `json:"chat_id"`
	SenderChatID int64 `json:"sender_chat_id"`
}

func (x UnbanChatSenderChatParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["sender_chat_id"] = x.SenderChatID
	return result
}
func (x GeneratedClient) UnbanChatSenderChat(ctx context.Context, params UnbanChatSenderChatParams) (Result, error) {
	return x.call(ctx, "unbanChatSenderChat", params.Params())
}

type UnhideGeneralForumTopicParams struct {
	ChatID any `json:"chat_id"`
}

func (x UnhideGeneralForumTopicParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) UnhideGeneralForumTopic(ctx context.Context, params UnhideGeneralForumTopicParams) (Result, error) {
	return x.call(ctx, "unhideGeneralForumTopic", params.Params())
}

type UnpinAllChatMessagesParams struct {
	ChatID any `json:"chat_id"`
}

func (x UnpinAllChatMessagesParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) UnpinAllChatMessages(ctx context.Context, params UnpinAllChatMessagesParams) (Result, error) {
	return x.call(ctx, "unpinAllChatMessages", params.Params())
}

type UnpinAllForumTopicMessagesParams struct {
	ChatID          any   `json:"chat_id"`
	MessageThreadID int64 `json:"message_thread_id"`
}

func (x UnpinAllForumTopicMessagesParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	result["message_thread_id"] = x.MessageThreadID
	return result
}
func (x GeneratedClient) UnpinAllForumTopicMessages(ctx context.Context, params UnpinAllForumTopicMessagesParams) (Result, error) {
	return x.call(ctx, "unpinAllForumTopicMessages", params.Params())
}

type UnpinAllGeneralForumTopicMessagesParams struct {
	ChatID any `json:"chat_id"`
}

func (x UnpinAllGeneralForumTopicMessagesParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	return result
}
func (x GeneratedClient) UnpinAllGeneralForumTopicMessages(ctx context.Context, params UnpinAllGeneralForumTopicMessagesParams) (Result, error) {
	return x.call(ctx, "unpinAllGeneralForumTopicMessages", params.Params())
}

type UnpinChatMessageParams struct {
	BusinessConnectionID *string `json:"business_connection_id,omitempty"`
	ChatID               any     `json:"chat_id"`
	MessageID            *int64  `json:"message_id,omitempty"`
}

func (x UnpinChatMessageParams) Params() Params {
	result := Params{}
	if x.BusinessConnectionID != nil {
		result["business_connection_id"] = *x.BusinessConnectionID
	}
	result["chat_id"] = x.ChatID
	if x.MessageID != nil {
		result["message_id"] = *x.MessageID
	}
	return result
}
func (x GeneratedClient) UnpinChatMessage(ctx context.Context, params UnpinChatMessageParams) (Result, error) {
	return x.call(ctx, "unpinChatMessage", params.Params())
}

type UpgradeGiftParams struct {
	BusinessConnectionID string `json:"business_connection_id"`
	KeepOriginalDetails  *bool  `json:"keep_original_details,omitempty"`
	OwnedGiftID          string `json:"owned_gift_id"`
	StarCount            *int64 `json:"star_count,omitempty"`
}

func (x UpgradeGiftParams) Params() Params {
	result := Params{}
	result["business_connection_id"] = x.BusinessConnectionID
	if x.KeepOriginalDetails != nil {
		result["keep_original_details"] = *x.KeepOriginalDetails
	}
	result["owned_gift_id"] = x.OwnedGiftID
	if x.StarCount != nil {
		result["star_count"] = *x.StarCount
	}
	return result
}
func (x GeneratedClient) UpgradeGift(ctx context.Context, params UpgradeGiftParams) (Result, error) {
	return x.call(ctx, "upgradeGift", params.Params())
}

type UploadStickerFileParams struct {
	Sticker       Upload `json:"sticker"`
	StickerFormat string `json:"sticker_format"`
	UserID        int64  `json:"user_id"`
}

func (x UploadStickerFileParams) Params() Params {
	result := Params{}
	result["sticker"] = x.Sticker
	result["sticker_format"] = x.StickerFormat
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) UploadStickerFile(ctx context.Context, params UploadStickerFileParams) (Result, error) {
	return x.call(ctx, "uploadStickerFile", params.Params())
}

type VerifyChatParams struct {
	ChatID                     any     `json:"chat_id"`
	CustomDescription          *string `json:"custom_description,omitempty"`
	CustomDescriptionEntities  *[]any  `json:"custom_description_entities,omitempty"`
	CustomDescriptionParseMode *string `json:"custom_description_parse_mode,omitempty"`
}

func (x VerifyChatParams) Params() Params {
	result := Params{}
	result["chat_id"] = x.ChatID
	if x.CustomDescription != nil {
		result["custom_description"] = *x.CustomDescription
	}
	if x.CustomDescriptionEntities != nil {
		result["custom_description_entities"] = *x.CustomDescriptionEntities
	}
	if x.CustomDescriptionParseMode != nil {
		result["custom_description_parse_mode"] = *x.CustomDescriptionParseMode
	}
	return result
}
func (x GeneratedClient) VerifyChat(ctx context.Context, params VerifyChatParams) (Result, error) {
	return x.call(ctx, "verifyChat", params.Params())
}

type VerifyUserParams struct {
	CustomDescription          *string `json:"custom_description,omitempty"`
	CustomDescriptionEntities  *[]any  `json:"custom_description_entities,omitempty"`
	CustomDescriptionParseMode *string `json:"custom_description_parse_mode,omitempty"`
	UserID                     int64   `json:"user_id"`
}

func (x VerifyUserParams) Params() Params {
	result := Params{}
	if x.CustomDescription != nil {
		result["custom_description"] = *x.CustomDescription
	}
	if x.CustomDescriptionEntities != nil {
		result["custom_description_entities"] = *x.CustomDescriptionEntities
	}
	if x.CustomDescriptionParseMode != nil {
		result["custom_description_parse_mode"] = *x.CustomDescriptionParseMode
	}
	result["user_id"] = x.UserID
	return result
}
func (x GeneratedClient) VerifyUser(ctx context.Context, params VerifyUserParams) (Result, error) {
	return x.call(ctx, "verifyUser", params.Params())
}
