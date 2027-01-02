package supervisor

import (
	"context"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/rich"
	"github.com/i-execute/GTG/tl"
)

// AccountStatus tracks the health of one userbot inside the shared process.
type AccountStatus string

const (
	StatusStarting     AccountStatus = "starting"
	StatusOnline       AccountStatus = "online"
	StatusReconnecting AccountStatus = "reconnecting"
	StatusQuarantined  AccountStatus = "quarantined"
	StatusStopped      AccountStatus = "stopped"
)

// AccountSnapshot is a read-only view exposed to .status, Prometheus, and Mini App API.
type AccountSnapshot struct {
	ID            string        `json:"id"`
	SelfID        int64         `json:"self_id"`
	Username      string        `json:"username,omitempty"`
	DisplayName   string        `json:"display_name,omitempty"`
	CommandPrefix string        `json:"command_prefix,omitempty"`
	DC            int           `json:"dc"`
	Status        AccountStatus `json:"status"`
	LastError     string        `json:"last_error,omitempty"`
	StartedAt     time.Time     `json:"started_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	EventsCount   int64         `json:"events_count"`
}

type EventKind string

const (
	KindMessage    EventKind = "message"
	KindChatMember EventKind = "chat_member"
)

// AccountClient abstracts MTProto actions on a single userbot for modules and tests.
type AccountClient interface {
	AccountID() string
	SelfID() int64
	CommandPrefix() string
	IsOwner(userID int64) bool
	SendRichMessage(ctx context.Context, chatID int64, rm *rich.Message) error
	EditRichMessage(ctx context.Context, chatID int64, msgID int32, rm *rich.Message) error
	StreamRichDraft(ctx context.Context, chatID int64, topMsgID int32, draftID int64, canStop, keepOnStop bool, rm *rich.Message) error
	StreamAIResponse(ctx context.Context, chatID int64, topMsgID int32, title string, tokens <-chan string) (string, error)
	SendHTML(ctx context.Context, chatID int64, htmlText string) error
	Call(ctx context.Context, req tl.Dynamic) (tl.Dynamic, error)
	ChatMeta(chatID int64) (title, username string, accessHash int64, kind string)
}

// Envelope wraps one incoming MTProto event tagged with its owning AccountID.
type Envelope struct {
	AccountID string
	SelfID    int64
	Kind      EventKind
	UserID    int64
	ChatID    int64
	MessageID int32
	Outgoing  bool
	Text      string
	Raw       tl.Dynamic
	Client    AccountClient
}
