package domain

import (
	"context"
	"time"
)

type ChatKind string

const (
	ChatPrivate    ChatKind = "private"
	ChatGroup      ChatKind = "group"
	ChatSupergroup ChatKind = "supergroup"
	ChatChannel    ChatKind = "channel"
)

type ChatStatus string

const (
	ChatStatusActive ChatStatus = "active"
	ChatStatusLeft   ChatStatus = "left"
	ChatStatusKicked ChatStatus = "kicked"
)

// Chat is keyed by (AccountID, ChatID) so multiple userbots in one process can
// independently track membership and access hashes without overwriting each other.
type Chat struct {
	AccountID  string     `bson:"account_id" json:"account_id"`
	ChatID     int64      `bson:"chat_id" json:"chat_id"`
	AccessHash int64      `bson:"access_hash" json:"access_hash,omitempty"`
	Kind       ChatKind   `bson:"kind" json:"kind"`
	Title      string     `bson:"title" json:"title"`
	Username   string     `bson:"username,omitempty" json:"username,omitempty"`
	Status     ChatStatus `bson:"status" json:"status"`
	AddedBy    int64      `bson:"added_by,omitempty" json:"added_by,omitempty"`
	JoinedAt   time.Time  `bson:"joined_at" json:"joined_at"`
	UpdatedAt  time.Time  `bson:"updated_at" json:"updated_at"`
}

type AuditEvent struct {
	Type      string         `json:"type"`
	AccountID string         `json:"account_id"`
	UserID    int64          `json:"user_id,omitempty"`
	ChatID    int64          `json:"chat_id,omitempty"`
	Payload   map[string]any `json:"payload,omitempty"`
	Timestamp time.Time      `json:"timestamp"`
}

type Stats struct {
	ActiveChats int64 `json:"active_chats"`
}

type Repository interface {
	UpsertChat(ctx context.Context, chat Chat) error
	SetChatStatus(ctx context.Context, accountID string, chatID int64, status ChatStatus) error
	ListActiveChats(ctx context.Context, accountID string, limit int) ([]Chat, error)
	Stats(ctx context.Context) (Stats, error)
	Ping(ctx context.Context) error
	Close(ctx context.Context) error
}
