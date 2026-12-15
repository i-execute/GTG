package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/domain"
	_ "github.com/go-sql-driver/mysql"
)

const initSQL = `
CREATE TABLE IF NOT EXISTS account_chats (
    account_id  VARCHAR(64) NOT NULL,
    chat_id     BIGINT NOT NULL,
    access_hash BIGINT NOT NULL DEFAULT 0,
    kind        VARCHAR(32) NOT NULL,
    title       VARCHAR(255) NOT NULL DEFAULT '',
    username    VARCHAR(128) NOT NULL DEFAULT '',
    status      VARCHAR(32) NOT NULL DEFAULT 'active',
    added_by    BIGINT NOT NULL DEFAULT 0,
    joined_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (account_id, chat_id),
    INDEX idx_account_chats_status (account_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`

type Store struct{ db *sql.DB }

func New(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("mysql: open: %w", err)
	}
	db.SetMaxOpenConns(16)
	db.SetConnMaxLifetime(10 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if _, err := db.ExecContext(ctx, initSQL); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) UpsertChat(ctx context.Context, c domain.Chat) error {
	if c.Status == "" {
		c.Status = domain.ChatStatusActive
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO account_chats (account_id, chat_id, access_hash, kind, title, username, status, added_by)
		VALUES (?,?,?,?,?,?,?,?)
		ON DUPLICATE KEY UPDATE
			access_hash = IF(VALUES(access_hash) <> 0, VALUES(access_hash), access_hash),
			kind        = VALUES(kind),
			title       = IF(VALUES(title) <> '', VALUES(title), title),
			username    = IF(VALUES(username) <> '', VALUES(username), username),
			status      = VALUES(status),
			added_by    = IF(VALUES(added_by) <> 0, VALUES(added_by), added_by),
			updated_at  = CURRENT_TIMESTAMP
	`, c.AccountID, c.ChatID, c.AccessHash, string(c.Kind), c.Title, c.Username, string(c.Status), c.AddedBy)
	return err
}

func (s *Store) SetChatStatus(ctx context.Context, accountID string, chatID int64, status domain.ChatStatus) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO account_chats (account_id, chat_id, kind, status)
		VALUES (?,?,'group',?)
		ON DUPLICATE KEY UPDATE status = VALUES(status), updated_at = CURRENT_TIMESTAMP
	`, accountID, chatID, string(status))
	return err
}

func (s *Store) ListActiveChats(ctx context.Context, accountID string, limit int) ([]domain.Chat, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT account_id, chat_id, access_hash, kind, title, username, status, added_by, joined_at, updated_at
		FROM account_chats
		WHERE status = 'active' AND (? = '' OR account_id = ?)
		ORDER BY updated_at DESC LIMIT ?
	`, accountID, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Chat
	for rows.Next() {
		var c domain.Chat
		var kind, status string
		if err := rows.Scan(&c.AccountID, &c.ChatID, &c.AccessHash, &kind, &c.Title, &c.Username, &status, &c.AddedBy, &c.JoinedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Kind, c.Status = domain.ChatKind(kind), domain.ChatStatus(status)
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) Stats(ctx context.Context) (domain.Stats, error) {
	var st domain.Stats
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_chats WHERE status = 'active'`).Scan(&st.ActiveChats)
	return st, err
}

func (s *Store) Ping(ctx context.Context) error { return s.db.PingContext(ctx) }
func (s *Store) Close(context.Context) error    { return s.db.Close() }
