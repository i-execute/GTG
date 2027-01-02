package cache

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Store interface {
	AllowRate(ctx context.Context, key string, limit int, window time.Duration) (bool, int, time.Duration, error)
	Ping(ctx context.Context) error
	Close() error
}

const numShards = 64

type bucket struct {
	count int
	exp   int64
}

type shard struct {
	mu         sync.Mutex
	rates      map[string]*bucket
	nextExpiry int64
	_          [40]byte // cache-line padding to prevent false sharing
}

// MemoryStore is a 64-shard, lock-partitioned TTL rate limiter.
type MemoryStore struct {
	maxPerShard int
	shards      [numShards]shard
}

func NewMemory(maxSize int) *MemoryStore {
	if maxSize <= 0 {
		maxSize = 32768
	}
	per := maxSize / numShards
	if per < 64 {
		per = 64
	}
	m := &MemoryStore{maxPerShard: per}
	for i := range m.shards {
		m.shards[i].rates = make(map[string]*bucket)
	}
	return m
}

func shardIndex[K string | []byte](key K) uint64 {
	var h uint64 = 14695981039346656037
	for i := 0; i < len(key); i++ {
		h ^= uint64(key[i])
		h *= 1099511628211
	}
	return h & (numShards - 1)
}

func (m *MemoryStore) AllowRate(_ context.Context, key string, limit int, window time.Duration) (bool, int, time.Duration, error) {
	return m.allowRate([]byte(key), limit, window)
}

// AllowRateBytes accepts a temporary formatted key. Only new in-memory
// entries need to retain a copy. Other stores use their normal string API.
func AllowRateBytes(ctx context.Context, store Store, key []byte, limit int, window time.Duration) (bool, int, time.Duration, error) {
	if m, ok := store.(*MemoryStore); ok {
		return m.allowRate(key, limit, window)
	}
	return store.AllowRate(ctx, string(key), limit, window)
}

func (m *MemoryStore) allowRate(key []byte, limit int, window time.Duration) (bool, int, time.Duration, error) {
	if limit <= 0 || window <= 0 {
		return true, 0, 0, nil
	}
	now := time.Now().UnixNano()
	s := &m.shards[shardIndex(key)]
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.rates[string(key)]
	if !ok || now >= b.exp {
		// Never erase active windows to admit a new key. At capacity,
		// scan only when at least one window could have expired.
		if !ok && len(s.rates) >= m.maxPerShard {
			if now >= s.nextExpiry {
				s.nextExpiry = 0
				for k, v := range s.rates {
					if now >= v.exp {
						delete(s.rates, k)
					} else if s.nextExpiry == 0 || v.exp < s.nextExpiry {
						s.nextExpiry = v.exp
					}
				}
			}
			if len(s.rates) >= m.maxPerShard {
				return false, 0, time.Duration(s.nextExpiry - now), nil
			}
		}
		until := now + window.Nanoseconds()
		if s.nextExpiry == 0 || until < s.nextExpiry {
			s.nextExpiry = until
		}
		if !ok {
			b = new(bucket)
			s.rates[string(key)] = b
		}
		*b = bucket{count: 1, exp: until}
		return true, limit - 1, 0, nil
	}
	if b.count >= limit {
		return false, 0, time.Duration(b.exp - now), nil
	}
	b.count++
	return true, limit - b.count, 0, nil
}

func (m *MemoryStore) Ping(context.Context) error { return nil }
func (m *MemoryStore) Close() error               { return nil }

type RedisStore struct {
	client *redis.Client
}

var rateScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
    redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
local pttl = redis.call("PTTL", KEYS[1])
return {current, pttl}
`)

func NewRedis(ctx context.Context, addr, password string, db int) (*RedisStore, error) {
	rdb := redis.NewClient(&redis.Options{Addr: addr, Password: password, DB: db})
	if err := rdb.Ping(ctx).Err(); err != nil {
		_ = rdb.Close()
		return nil, fmt.Errorf("cache: redis ping: %w", err)
	}
	return &RedisStore{client: rdb}, nil
}

func (r *RedisStore) AllowRate(ctx context.Context, key string, limit int, window time.Duration) (bool, int, time.Duration, error) {
	if limit <= 0 || window <= 0 {
		return true, 0, 0, nil
	}
	res, err := rateScript.Run(ctx, r.client, []string{"ub:rate:" + key}, window.Milliseconds()).Int64Slice()
	if err != nil {
		return true, 0, 0, err
	}
	count := int(res[0])
	pttl := time.Duration(res[1]) * time.Millisecond
	if pttl < 0 {
		pttl = window
	}
	if count > limit {
		return false, 0, pttl, nil
	}
	return true, limit - count, 0, nil
}

func (r *RedisStore) Ping(ctx context.Context) error { return r.client.Ping(ctx).Err() }
func (r *RedisStore) Close() error                   { return r.client.Close() }
