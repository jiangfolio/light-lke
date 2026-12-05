package otp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

// 场景：登录与找回密码命名空间隔离。
const (
	SceneLogin         = "login"
	SceneResetPassword = "reset_password"
	SceneBindEmail     = "bind_email"
)

// Redis key 按端前缀：admin:otp: / portal:otp:
const (
	AdminKeyPrefix  = "admin:otp:"
	PortalKeyPrefix = "portal:otp:"
)

// IntProvider 动态取整型配置。
type IntProvider func(ctx context.Context) int

// Store 基于 Redis 的一次性 OTP。
type Store struct {
	rdb        *redis.Redis
	keyPrefix  string
	ttlFn      IntProvider
	lengthFn   IntProvider
	intervalFn IntProvider
}

// NewStore 创建 OTP 存储。
func NewStore(rdb *redis.Redis, keyPrefix string, ttlFn, lengthFn, intervalFn IntProvider) *Store {
	if keyPrefix == "" {
		keyPrefix = AdminKeyPrefix
	}
	if ttlFn == nil {
		ttlFn = func(context.Context) int { return 300 }
	}
	if lengthFn == nil {
		lengthFn = func(context.Context) int { return 6 }
	}
	if intervalFn == nil {
		intervalFn = func(context.Context) int { return 60 }
	}
	return &Store{rdb: rdb, keyPrefix: keyPrefix, ttlFn: ttlFn, lengthFn: lengthFn, intervalFn: intervalFn}
}

func (s *Store) codeKey(scene, channel, target string) string {
	return s.keyPrefix + scene + ":" + channel + ":code:" + strings.ToLower(strings.TrimSpace(target))
}

func (s *Store) intervalKey(scene, channel, target string) string {
	return s.keyPrefix + scene + ":" + channel + ":interval:" + strings.ToLower(strings.TrimSpace(target))
}

// Issue 生成并写入 OTP；若在发送间隔内返回 ok=false。
func (s *Store) Issue(ctx context.Context, scene, channel, target string) (code string, ttlSec int, ok bool, err error) {
	target = strings.TrimSpace(target)
	if scene == "" || channel == "" || target == "" {
		return "", 0, false, fmt.Errorf("invalid otp target")
	}
	interval := s.intervalFn(ctx)
	if interval < 0 {
		interval = 0
	}
	ik := s.intervalKey(scene, channel, target)
	if interval > 0 {
		exists, e := s.rdb.ExistsCtx(ctx, ik)
		if e != nil {
			return "", 0, false, e
		}
		if exists {
			return "", 0, false, nil
		}
	}

	length := s.lengthFn(ctx)
	if length < 4 {
		length = 6
	}
	if length > 8 {
		length = 8
	}
	code, err = randomDigits(length)
	if err != nil {
		return "", 0, false, err
	}
	ttlSec = s.ttlFn(ctx)
	if ttlSec <= 0 {
		ttlSec = 300
	}
	ck := s.codeKey(scene, channel, target)
	if err := s.rdb.SetexCtx(ctx, ck, code, ttlSec); err != nil {
		return "", 0, false, err
	}
	if interval > 0 {
		_ = s.rdb.SetexCtx(ctx, ik, "1", interval)
	}
	return code, ttlSec, true, nil
}

// luaCompareDel 匹配成功才删除；返回 1 成功、-1 不匹配、0 不存在。
const luaCompareDel = `
local v = redis.call('GET', KEYS[1])
if not v then return 0 end
if string.lower(v) ~= string.lower(ARGV[1]) then return -1 end
redis.call('DEL', KEYS[1])
return 1
`

// luaGetDel 原子取出并删除。
const luaGetDel = `
local v = redis.call('GET', KEYS[1])
if not v then return false end
redis.call('DEL', KEYS[1])
return v
`

// Verify 校验并删除；大小写不敏感；错码不烧有效码。
func (s *Store) Verify(ctx context.Context, scene, channel, target, code string) bool {
	target = strings.TrimSpace(target)
	code = strings.TrimSpace(code)
	if scene == "" || channel == "" || target == "" || code == "" {
		return false
	}
	ck := s.codeKey(scene, channel, target)
	res, err := s.rdb.EvalCtx(ctx, luaCompareDel, []string{ck}, code)
	if err != nil {
		return false
	}
	n, ok := res.(int64)
	return ok && n == 1
}

func (s *Store) tokenKey(scene, channel, token string) string {
	return s.keyPrefix + scene + ":" + channel + ":token:" + strings.TrimSpace(token)
}

func (s *Store) tokenByTargetKey(scene, channel, target string) string {
	return s.keyPrefix + scene + ":" + channel + ":token_by_target:" + strings.ToLower(strings.TrimSpace(target))
}

// IssueToken 签发一次性重置令牌（长随机串，不暴露邮箱）；间隔内返回 ok=false。
func (s *Store) IssueToken(ctx context.Context, scene, channel, target string) (token string, ttlSec int, ok bool, err error) {
	target = strings.TrimSpace(target)
	if scene == "" || channel == "" || target == "" {
		return "", 0, false, fmt.Errorf("invalid reset token target")
	}
	interval := s.intervalFn(ctx)
	if interval < 0 {
		interval = 0
	}
	ik := s.intervalKey(scene, channel, target)
	if interval > 0 {
		exists, e := s.rdb.ExistsCtx(ctx, ik)
		if e != nil {
			return "", 0, false, e
		}
		if exists {
			return "", 0, false, nil
		}
	}

	// 1. 作废同一邮箱上一次未使用令牌，避免多链接并存
	byTarget := s.tokenByTargetKey(scene, channel, target)
	if old, e := s.rdb.GetCtx(ctx, byTarget); e == nil && old != "" {
		_, _ = s.rdb.DelCtx(ctx, s.tokenKey(scene, channel, old))
	}

	// 2. 生成 32 字节随机令牌
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", 0, false, err
	}
	token = hex.EncodeToString(buf)
	ttlSec = s.ttlFn(ctx)
	if ttlSec <= 0 {
		ttlSec = 300
	}

	// 3. 写入 token→邮箱 与 邮箱→token，并记录发送间隔
	if err = s.rdb.SetexCtx(ctx, s.tokenKey(scene, channel, token), target, ttlSec); err != nil {
		return "", 0, false, err
	}
	_ = s.rdb.SetexCtx(ctx, byTarget, token, ttlSec)
	if interval > 0 {
		_ = s.rdb.SetexCtx(ctx, ik, "1", interval)
	}
	return token, ttlSec, true, nil
}

// ConsumeToken 校验并消费令牌，返回绑定的目标（邮箱）；一次性。
func (s *Store) ConsumeToken(ctx context.Context, scene, channel, token string) (target string, ok bool) {
	token = strings.TrimSpace(token)
	if scene == "" || channel == "" || token == "" {
		return "", false
	}
	tk := s.tokenKey(scene, channel, token)
	res, err := s.rdb.EvalCtx(ctx, luaGetDel, []string{tk})
	if err != nil || res == nil || res == false {
		return "", false
	}
	target, ok = res.(string)
	if !ok || target == "" {
		return "", false
	}
	_, _ = s.rdb.DelCtx(ctx, s.tokenByTargetKey(scene, channel, target))
	return target, true
}

func randomDigits(n int) (string, error) {
	var b strings.Builder
	b.Grow(n)
	ten := big.NewInt(10)
	for i := 0; i < n; i++ {
		v, err := rand.Int(rand.Reader, ten)
		if err != nil {
			return "", err
		}
		b.WriteByte(byte('0' + v.Int64()))
	}
	return b.String(), nil
}

// NormalizeEmail 规范化邮箱。
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// NormalizeChannel 规范化 OTP 通道；空串默认 email。
func NormalizeChannel(ch string) string {
	ch = strings.ToLower(strings.TrimSpace(ch))
	if ch == "" {
		return "email"
	}
	return ch
}

// ValidEmail 简易邮箱格式校验。
func ValidEmail(email string) bool {
	email = NormalizeEmail(email)
	if email == "" || len(email) > 128 {
		return false
	}
	at := strings.LastIndexByte(email, '@')
	if at <= 0 || at == len(email)-1 {
		return false
	}
	if strings.Contains(email[:at], " ") || !strings.Contains(email[at+1:], ".") {
		return false
	}
	return true
}
