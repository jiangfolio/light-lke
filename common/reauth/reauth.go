package reauth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	AdminKeyPrefix  = "admin:reauth:"
	PortalKeyPrefix = "portal:reauth:"
	DefaultTTLSec   = 300
)

// Store 敏感操作二次确认票据（短期 Redis）。
type Store struct {
	rdb       *redis.Redis
	keyPrefix string
	ttlSec    int
}

func NewStore(rdb *redis.Redis, keyPrefix string, ttlSec int) *Store {
	if keyPrefix == "" {
		keyPrefix = AdminKeyPrefix
	}
	if ttlSec <= 0 {
		ttlSec = DefaultTTLSec
	}
	return &Store{rdb: rdb, keyPrefix: keyPrefix, ttlSec: ttlSec}
}

func (s *Store) key(userId, ticket string) string {
	return s.keyPrefix + userId + ":" + ticket
}

// Issue 签发二次确认票据。
func (s *Store) Issue(ctx context.Context, userId string) (ticket string, err error) {
	if userId == "" {
		return "", fmt.Errorf("empty user")
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	ticket = hex.EncodeToString(buf)
	if err := s.rdb.SetexCtx(ctx, s.key(userId, ticket), "1", s.ttlSec); err != nil {
		return "", err
	}
	return ticket, nil
}

// luaGetDel 原子取出并删除。
const luaGetDel = `
local v = redis.call('GET', KEYS[1])
if not v then return false end
redis.call('DEL', KEYS[1])
return v
`

// Consume 校验并消费票据（一次性）。
func (s *Store) Consume(ctx context.Context, userId, ticket string) bool {
	if userId == "" || ticket == "" {
		return false
	}
	k := s.key(userId, ticket)
	res, err := s.rdb.EvalCtx(ctx, luaGetDel, []string{k})
	if err != nil || res == nil || res == false {
		return false
	}
	val, ok := res.(string)
	return ok && val != ""
}

// Peek 仅检查是否有效，不删除（同一次请求多处校验时用）。
func (s *Store) Peek(ctx context.Context, userId, ticket string) bool {
	if userId == "" || ticket == "" {
		return false
	}
	val, err := s.rdb.GetCtx(ctx, s.key(userId, ticket))
	return err == nil && val != ""
}
