package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS account_chats (
    account_id  TEXT NOT NULL,
    chat_id     BIGINT NOT NULL,
    access_hash BIGINT NOT NULL DEFAULT 0,
    kind        TEXT NOT NULL,
    title       TEXT NOT NULL DEFAULT '',
    username    TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'active',
    added_by    BIGINT NOT NULL DEFAULT 0,
    joined_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (account_id, chat_id)
);
CREATE INDEX IF NOT EXISTS idx_account_chats_status ON account_chats(account_id, status);
`

type Store struct{ pool *pgxpool.Pool }

func New(ctx context.Context, dsn string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("postgres: parse config: %w", err)
	}
	cfg.MaxConns = 16
	cfg.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	if _, err := pool.Exec(ctx, schemaSQL); err != nil {
		pool.Close()
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) UpsertChat(ctx context.Context, c domain.Chat) error {
	if c.Status == "" {
		c.Status = domain.ChatStatusActive
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO account_chats (account_id, chat_id, access_hash, kind, title, username, status, added_by, joined_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW(),NOW())
		ON CONFLICT (account_id, chat_id) DO UPDATE SET
			access_hash = CASE WHEN EXCLUDED.access_hash <> 0 THEN EXCLUDED.access_hash ELSE account_chats.access_hash END,
			kind        = EXCLUDED.kind,
			title       = CASE WHEN EXCLUDED.title <> '' THEN EXCLUDED.title ELSE account_chats.title END,
			username    = CASE WHEN EXCLUDED.username <> '' THEN EXCLUDED.username ELSE account_chats.username END,
			status      = EXCLUDED.status,
			added_by    = CASE WHEN EXCLUDED.added_by <> 0 THEN EXCLUDED.added_by ELSE account_chats.added_by END,
			updated_at  = NOW()
	`, c.AccountID, c.ChatID, c.AccessHash, string(c.Kind), c.Title, c.Username, string(c.Status), c.AddedBy)
	return err
}

func (s *Store) SetChatStatus(ctx context.Context, accountID string, chatID int64, status domain.ChatStatus) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO account_chats (account_id, chat_id, kind, status, joined_at, updated_at)
		VALUES ($1,$2,'group',$3,NOW(),NOW())
		ON CONFLICT (account_id, chat_id) DO UPDATE SET status = EXCLUDED.status, updated_at = NOW()
	`, accountID, chatID, string(status))
	return err
}

func (s *Store) ListActiveChats(ctx context.Context, accountID string, limit int) ([]domain.Chat, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT account_id, chat_id, access_hash, kind, title, username, status, added_by, joined_at, updated_at
		FROM account_chats
		WHERE status = 'active' AND ($1 = '' OR account_id = $1)
		ORDER BY updated_at DESC LIMIT $2
	`, accountID, limit)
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
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM account_chats WHERE status = 'active'`).Scan(&st.ActiveChats)
	return st, err
}

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }
func (s *Store) Close(context.Context) error    { s.pool.Close(); return nil }
