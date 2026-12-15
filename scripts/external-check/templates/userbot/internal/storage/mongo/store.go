package mongo

import (
	"context"
	"fmt"
	"time"

	"github.com/i-execute/GTG-MTProto-template/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Store struct {
	client *mongo.Client
	chats  *mongo.Collection
}

func New(ctx context.Context, uri, dbName string) (*Store, error) {
	cli, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, fmt.Errorf("mongo: connect: %w", err)
	}
	if err := cli.Ping(ctx, nil); err != nil {
		_ = cli.Disconnect(ctx)
		return nil, err
	}
	col := cli.Database(dbName).Collection("account_chats")
	_, _ = col.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "account_id", Value: 1}, {Key: "chat_id", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	return &Store{client: cli, chats: col}, nil
}

func (s *Store) UpsertChat(ctx context.Context, c domain.Chat) error {
	now := time.Now().UTC()
	if c.Status == "" {
		c.Status = domain.ChatStatusActive
	}
	set := bson.M{"kind": c.Kind, "status": c.Status, "updated_at": now}
	if c.AccessHash != 0 {
		set["access_hash"] = c.AccessHash
	}
	if c.Title != "" {
		set["title"] = c.Title
	}
	if c.Username != "" {
		set["username"] = c.Username
	}
	if c.AddedBy != 0 {
		set["added_by"] = c.AddedBy
	}
	_, err := s.chats.UpdateOne(ctx,
		bson.M{"account_id": c.AccountID, "chat_id": c.ChatID},
		bson.M{"$set": set, "$setOnInsert": bson.M{"joined_at": now}},
		options.UpdateOne().SetUpsert(true),
	)
	return err
}

func (s *Store) SetChatStatus(ctx context.Context, accountID string, chatID int64, status domain.ChatStatus) error {
	now := time.Now().UTC()
	_, err := s.chats.UpdateOne(ctx,
		bson.M{"account_id": accountID, "chat_id": chatID},
		bson.M{"$set": bson.M{"status": status, "updated_at": now}, "$setOnInsert": bson.M{"kind": domain.ChatGroup, "joined_at": now}},
		options.UpdateOne().SetUpsert(true),
	)
	return err
}

func (s *Store) ListActiveChats(ctx context.Context, accountID string, limit int) ([]domain.Chat, error) {
	if limit <= 0 {
		limit = 100
	}
	filter := bson.M{"status": domain.ChatStatusActive}
	if accountID != "" {
		filter["account_id"] = accountID
	}
	cur, err := s.chats.Find(ctx, filter, options.Find().SetSort(bson.D{{Key: "updated_at", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []domain.Chat
	return out, cur.All(ctx, &out)
}

func (s *Store) Stats(ctx context.Context) (domain.Stats, error) {
	n, err := s.chats.CountDocuments(ctx, bson.M{"status": domain.ChatStatusActive})
	return domain.Stats{ActiveChats: n}, err
}

func (s *Store) Ping(ctx context.Context) error  { return s.client.Ping(ctx, nil) }
func (s *Store) Close(ctx context.Context) error { return s.client.Disconnect(ctx) }
