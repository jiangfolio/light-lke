package captcha

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"image/color"
	"strings"
	"time"

	"github.com/mojocn/base64Captcha"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

// Redis key 按端前缀对称：admin:captcha: / portal:captcha:
const (
	AdminKeyPrefix  = "admin:captcha:"
	PortalKeyPrefix = "portal:captcha:"
)

// 字符源：去掉易混的 0/O、1/I/L，接近常见后台验证码观感。
const charSource = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// TTLProvider 按请求取验证码 TTL。
type TTLProvider func(ctx context.Context) time.Duration

// LengthProvider 按请求取验证码位数。
type LengthProvider func(ctx context.Context) int

// Store 基于 Redis 的一次性图形验证码（渲染用 base64Captcha）。
type Store struct {
	rdb       *redis.Redis
	ttlFn     TTLProvider
	lengthFn  LengthProvider
	keyPrefix string
}

// NewStore 创建验证码存储；keyPrefix 空则用 admin:captcha:。
func NewStore(rdb *redis.Redis, ttlFn TTLProvider, lengthFn LengthProvider, keyPrefix ...string) *Store {
	if ttlFn == nil {
		ttlFn = func(context.Context) time.Duration { return 120 * time.Second }
	}
	if lengthFn == nil {
		lengthFn = func(context.Context) int { return 4 }
	}
	prefix := AdminKeyPrefix
	if len(keyPrefix) > 0 && keyPrefix[0] != "" {
		prefix = keyPrefix[0]
	}
	return &Store{rdb: rdb, ttlFn: ttlFn, lengthFn: lengthFn, keyPrefix: prefix}
}

// Issue 生成验证码，返回 id 与 PNG base64（不含 data URI 前缀）。
func (s *Store) Issue(ctx context.Context) (id, b64 string, err error) {
	// 1. 取当前长度/TTL，生成 id
	length := s.lengthFn(ctx)
	if length <= 0 {
		length = 4
	}
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	id = hex.EncodeToString(buf)

	// 2. 浅底 + 轻度字符噪点 + 空心干扰线（可读优先，仍高于纯净底）
	bg := &color.RGBA{R: 248, G: 250, B: 252, A: 255}
	driver := base64Captcha.NewDriverString(
		48,
		140,
		16,
		base64Captcha.OptionShowHollowLine,
		length,
		charSource,
		bg,
		nil,
		[]string{"RitaSmith.ttf", "actionj.ttf", "chromohv.ttf"},
	).ConvertFonts()
	_, content, answer := driver.GenerateIdQuestionAnswer()
	item, err := driver.DrawCaptcha(content)
	if err != nil {
		return "", "", err
	}
	b64 = stripDataURI(item.EncodeB64string())

	// 3. 写入 Redis（一次性）
	ttl := s.ttlFn(ctx)
	if ttl <= 0 {
		ttl = 120 * time.Second
	}
	if err := s.rdb.SetexCtx(ctx, s.keyPrefix+id, answer, int(ttl.Seconds())); err != nil {
		return "", "", err
	}
	return id, b64, nil
}

// luaCompareDel 匹配成功才删除；返回 1 成功、-1 不匹配、0 不存在。
const luaCompareDel = `
local v = redis.call('GET', KEYS[1])
if not v then return 0 end
if string.lower(v) ~= string.lower(ARGV[1]) then return -1 end
redis.call('DEL', KEYS[1])
return 1
`

// Verify 校验并删除；大小写不敏感；错码不烧有效码。
func (s *Store) Verify(ctx context.Context, id, code string) bool {
	if id == "" || code == "" {
		return false
	}
	key := s.keyPrefix + id
	res, err := s.rdb.EvalCtx(ctx, luaCompareDel, []string{key}, strings.TrimSpace(code))
	if err != nil {
		return false
	}
	n, ok := res.(int64)
	return ok && n == 1
}

func stripDataURI(s string) string {
	const prefix = "base64,"
	if i := strings.Index(s, prefix); i >= 0 {
		return s[i+len(prefix):]
	}
	return s
}
