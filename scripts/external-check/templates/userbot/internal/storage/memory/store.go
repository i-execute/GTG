package memory

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/domain"
)

type Store struct {
	mu    sync.RWMutex
	chats map[string]domain.Chat
}

func New() *Store {
	return &Store{chats: make(map[string]domain.Chat)}
}

func chatKey(accountID string, chatID int64) string {
	return fmt.Sprintf("%s:%d", accountID, chatID)
}

func (s *Store) UpsertChat(_ context.Context, c domain.Chat) error {
	now := time.Now().UTC()
	k := chatKey(c.AccountID, c.ChatID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if prev, ok := s.chats[k]; ok {
		if c.JoinedAt.IsZero() {
			c.JoinedAt = prev.JoinedAt
		}
		if c.AccessHash == 0 {
			c.AccessHash = prev.AccessHash
		}
	} else if c.JoinedAt.IsZero() {
		c.JoinedAt = now
	}
	if c.Status == "" {
		c.Status = domain.ChatStatusActive
	}
	c.UpdatedAt = now
	s.chats[k] = c
	return nil
}

func (s *Store) SetChatStatus(_ context.Context, accountID string, chatID int64, status domain.ChatStatus) error {
	k := chatKey(accountID, chatID)
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.chats[k]
	if !ok {
		c = domain.Chat{AccountID: accountID, ChatID: chatID, Kind: domain.ChatGroup, JoinedAt: time.Now().UTC()}
	}
	c.Status = status
	c.UpdatedAt = time.Now().UTC()
	s.chats[k] = c
	return nil
}

func (s *Store) ListActiveChats(_ context.Context, accountID string, limit int) ([]domain.Chat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []domain.Chat
	for _, c := range s.chats {
		if c.Status != domain.ChatStatusActive {
			continue
		}
		if accountID != "" && c.AccountID != accountID {
			continue
		}
		out = append(out, c)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (s *Store) Stats(_ context.Context) (domain.Stats, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var active int64
	for _, c := range s.chats {
		if c.Status == domain.ChatStatusActive {
			active++
		}
	}
	return domain.Stats{ActiveChats: active}, nil
}

func (s *Store) Ping(context.Context) error  { return nil }
func (s *Store) Close(context.Context) error { return nil }
