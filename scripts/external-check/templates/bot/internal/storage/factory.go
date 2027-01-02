package storage

import (
	"context"
	"fmt"

	"github.com/i-execute/GTG-BotAPI-template/internal/config"
	"github.com/i-execute/GTG-BotAPI-template/internal/domain"
	"github.com/i-execute/GTG-BotAPI-template/internal/storage/memory"
	"github.com/i-execute/GTG-BotAPI-template/internal/storage/mongo"
	"github.com/i-execute/GTG-BotAPI-template/internal/storage/mysql"
	"github.com/i-execute/GTG-BotAPI-template/internal/storage/postgres"
)

// Open instantiates the configured Repository backend (memory|postgres|mysql|mongo).
func Open(ctx context.Context, cfg config.Config) (domain.Repository, error) {
	switch cfg.DBDriver {
	case "memory":
		return memory.New(), nil
	case "postgres":
		return postgres.New(ctx, cfg.PostgresDSN)
	case "mysql":
		return mysql.New(ctx, cfg.MySQLDSN)
	case "mongo":
		return mongo.New(ctx, cfg.MongoURI, cfg.MongoDB)
	default:
		return nil, fmt.Errorf("storage: unsupported driver %q", cfg.DBDriver)
	}
}
