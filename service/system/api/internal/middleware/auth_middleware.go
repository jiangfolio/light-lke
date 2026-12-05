package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// UserAccess 鉴权时加载的账号访问态。
type UserAccess struct {
	Status      int64
	LockedUntil *time.Time
}

// UserAccessLoader 按用户 ID 加载启用状态与锁定截止时间。
type UserAccessLoader func(userId string) (UserAccess, error)

// UserStatusLoader 兼容旧签名；优先使用 UserAccessLoader。
type UserStatusLoader = UserAccessLoader

// BoolProvider 按请求读取动态布尔配置（会话绑定 IP/UA 开关）。
type BoolProvider func(ctx context.Context) bool

type AuthMiddleware struct {
	store    *session.Store
	loader   UserAccessLoader
	bindIPFn BoolProvider // 会话是否绑定登录 IP，nil 表示不启用
	bindUAFn BoolProvider // 会话是否绑定 User-Agent，nil 表示不启用
}

func NewAuthMiddleware(store *session.Store, loader UserAccessLoader) *AuthMiddleware {
	return &AuthMiddleware{store: store, loader: loader}
}

// SetBindIPProvider 注入会话-IP 绑定开关提供者；启用后请求 IP 与登录 IP 不一致则吊销。
func (m *AuthMiddleware) SetBindIPProvider(fn BoolProvider) { m.bindIPFn = fn }

// SetBindUAProvider 注入会话-UA 绑定开关提供者；启用后请求 UA 与登录 UA 不一致则吊销。
func (m *AuthMiddleware) SetBindUAProvider(fn BoolProvider) { m.bindUAFn = fn }

// Handle 校验 token、用户启用/锁定状态、会话 IP/UA 绑定，并拦截强制改密场景下的非白名单请求。
func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 读取原始 Authorization，拒绝 Bearer 前缀
		raw := strings.TrimSpace(r.Header.Get("Authorization"))
		if raw == "" || strings.HasPrefix(raw, "Bearer ") || strings.HasPrefix(strings.ToLower(raw), "bearer ") {
			httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
			return
		}
		// 2. Redis 查会话（含空闲超时判定）
		info, err := m.store.Get(r.Context(), raw)
		if err != nil || info == nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
			return
		}
		// 3. 校验用户仍启用且未锁定；基础设施错误不吊销会话
		if m.loader != nil {
			access, err := m.loader(info.UserId)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					_ = m.store.Delete(r.Context(), raw, info.UserId)
					httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
					return
				}
				httpx.ErrorCtx(r.Context(), w, errorx.New(503, "服务暂时不可用"))
				return
			}
			now := time.Now()
			locked := access.LockedUntil != nil && access.LockedUntil.After(now)
			if access.Status != 1 || locked {
				_ = m.store.Delete(r.Context(), raw, info.UserId)
				httpx.ErrorCtx(r.Context(), w, errorx.New(401, "未登录或登录已失效"))
				return
			}
		}
		// 4. 会话 IP/UA 绑定校验：与登录态不一致则吊销当前 token
		if !m.checkBinding(r, info) {
			_ = m.store.Delete(r.Context(), raw, info.UserId)
			httpx.ErrorCtx(r.Context(), w, errorx.New(401, "会话环境变更，请重新登录"))
			return
		}
		// 5. 强制改密：仅允许改密与登出
		if info.MustChangePassword && !session.AllowWhenMustChange(r.URL.Path) {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "请先修改密码"))
			return
		}
		// 6. 写入 authctx 后放行
		ctx := authctx.WithSession(r.Context(), authctx.Session{
			UserId:             info.UserId,
			Username:           info.Username,
			OrgId:              info.OrgId,
			Token:              raw,
			MustChangePassword: info.MustChangePassword,
		})
		next(w, r.WithContext(ctx))
	}
}

// checkBinding 按动态开关比对请求 IP/UA 与会话登录态；任一开关关闭则跳过对应项。
func (m *AuthMiddleware) checkBinding(r *http.Request, info *session.Info) bool {
	if m.bindIPFn != nil && m.bindIPFn(r.Context()) {
		if reqIP := reqmeta.ClientIP(r.Context()); reqIP != "" && info.Ip != "" && reqIP != info.Ip {
			return false
		}
	}
	if m.bindUAFn != nil && m.bindUAFn(r.Context()) {
		if reqUA := reqmeta.UserAgent(r.Context()); reqUA != "" && info.UserAgent != "" && reqUA != info.UserAgent {
			return false
		}
	}
	return true
}
