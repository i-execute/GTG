package botapi

import (
	"encoding/json"
	"testing"
)

func TestGeneratedUnions(t *testing.T) {
	reaction := DecodeReactionType(Object{"type": json.RawMessage(`"emoji"`), "emoji": json.RawMessage(`"x"`)})
	if _, ok := reaction.(ReactionTypeEmoji); !ok {
		t.Fatalf("reaction = %T", reaction)
	}
	unknownReaction := DecodeReactionType(Object{"type": json.RawMessage(`"future"`), "future": json.RawMessage(`true`)})
	if value, ok := unknownReaction.(UnknownReactionType); !ok || value.Object == nil {
		t.Fatalf("unknown reaction = %#v", unknownReaction)
	}
	markup := DecodeReplyMarkup(Object{"inline_keyboard": json.RawMessage(`[]`)})
	if _, ok := markup.(InlineKeyboardMarkup); !ok {
		t.Fatalf("markup = %T", markup)
	}
	unknownMarkup := DecodeReplyMarkup(Object{"future": json.RawMessage(`true`)})
	if value, ok := unknownMarkup.(UnknownReplyMarkup); !ok || value.Object == nil {
		t.Fatalf("unknown markup = %#v", unknownMarkup)
	}
	var input InputMedia = InputMediaPhoto{}
	var member ChatMember = ChatMemberMember{}
	var scope BotCommandScope = BotCommandScopeDefault{}
	var button MenuButton = MenuButtonDefault{}
	var origin MessageOrigin = MessageOriginUser{}
	var source ChatBoostSource = ChatBoostSourcePremium{}
	var passport PassportElementError = PassportElementErrorUnspecified{}
	var query InlineQueryResult = InlineQueryResultArticle{}
	var content InputMessageContent = InputTextMessageContent{}
	if input == nil || member == nil || scope == nil || button == nil || origin == nil || source == nil || passport == nil || query == nil || content == nil {
		t.Fatal("union marker missing")
	}
	params := SendMessageParams{ChatID: int64(1), Text: "x", ReplyMarkup: InlineKeyboardMarkup{}}
	if _, ok := params.Params()["reply_markup"].(InlineKeyboardMarkup); !ok {
		t.Fatal("reply markup parameter lost its union variant")
	}
	media := SendMediaGroupParams{ChatID: int64(1), Media: []InputMedia{InputMediaPhoto{}}}
	if _, ok := media.Params()["media"].([]InputMedia); !ok {
		t.Fatal("input media parameter lost its union variant")
	}
}
