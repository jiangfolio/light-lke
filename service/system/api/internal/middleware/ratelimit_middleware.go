package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/zeromicro/go-zero/core/limit"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// RateLimitMiddleware 对登录/验证码/公钥按 IP 做周期限流；配额每次从 appcfg 读取。
type RateLimitMiddleware struct {
	rdb    *redis.Redis
	appCfg *appcfg.Service
	// loginKey / captchaKey / publicKeyKey 为对应端配额配置键
	loginKey     string
	captchaKey   string
	publicKeyKey string
	// redis 前缀，如 admin:rl:
	keyPrefix string
}

// NewRateLimitMiddleware 创建限流中间件；side 为 b|c。
func NewRateLimitMiddleware(rdb *redis.Redis, appCfg *appcfg.Service, side, keyPrefix string) *RateLimitMiddleware {
	m := &RateLimitMiddleware{rdb: rdb, appCfg: appCfg, keyPrefix: keyPrefix}
	if side == "c" {
		m.loginKey = appcfg.KeyRateLimitCLoginQuota
		m.captchaKey = appcfg.KeyRateLimitCCaptchaQuota
		m.publicKeyKey = appcfg.KeyRateLimitCPublicKeyQuota
	} else {
		m.loginKey = appcfg.KeyRateLimitBLoginQuota
		m.captchaKey = appcfg.KeyRateLimitBCaptchaQuota
		m.publicKeyKey = appcfg.KeyRateLimitBPublicKeyQuota
	}
	return m
}

func (m *RateLimitMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		kind, ok := m.pick(r.URL.Path)
		if ok {
			ip := reqmeta.ClientIP(r.Context())
			if ip == "" {
				ip = "unknown"
			}
			limiter := m.limiter(r.Context(), kind)
			code, err := limiter.TakeCtx(r.Context(), ip)
			if err == nil && code == limit.OverQuota {
				httpx.ErrorCtx(r.Context(), w, errorx.New(429, "请求过于频繁，请稍后再试"))
				return
			}
		}
		next(w, r)
	}
}

func (m *RateLimitMiddleware) pick(path string) (string, bool) {
	switch {
	case strings.HasSuffix(path, "/auth/login"),
		strings.HasSuffix(path, "/auth/email/send/code"),
		strings.HasSuffix(path, "/auth/password/forgot/send/code"),
		strings.HasSuffix(path, "/auth/password/forgot/reset"):
		return "login", true
	case strings.HasSuffix(path, "/auth/captcha"):
		return "captcha", true
	case strings.HasSuffix(path, "/auth/public/key"):
		return "pubkey", true
	default:
		return "", false
	}
}

func (m *RateLimitMiddleware) limiter(ctx context.Context, kind string) *limit.PeriodLimit {
	period := m.appCfg.GetInt(ctx, appcfg.KeyRateLimitPeriodSeconds, appcfg.DefaultRateLimitPeriodSeconds)
	if period <= 0 {
		period = appcfg.DefaultRateLimitPeriodSeconds
	}
	var quota int
	var suffix string
	switch kind {
	case "captcha":
		quota = m.appCfg.GetInt(ctx, m.captchaKey, appcfg.DefaultRateLimitCaptchaQuota)
		suffix = "captcha:"
	case "pubkey":
		quota = m.appCfg.GetInt(ctx, m.publicKeyKey, appcfg.DefaultRateLimitPublicKeyQuota)
		suffix = "pubkey:"
	default:
		quota = m.appCfg.GetInt(ctx, m.loginKey, appcfg.DefaultRateLimitLoginQuota)
		suffix = "login:"
	}
	if quota <= 0 {
		quota = 1
	}
	return limit.NewPeriodLimit(period, quota, m.rdb, m.keyPrefix+suffix)
}
