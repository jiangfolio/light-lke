package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/redis"
)

const (
	RealmAdmin = "admin"
	RealmBiz   = "biz"

	// Redis key 按端前缀对称：admin:auth: / portal:auth:
	AdminKeyPrefix  = "admin:auth:"
	PortalKeyPrefix = "portal:auth:"

	// touchMinInterval 滑动续期最小写间隔，降低 Redis 写放大
	touchMinInterval = int64(60)
)

// Info 存入 Redis 的会话内容。
type Info struct {
	UserId             string `json:"user_id"`
	Username           string `json:"username"`
	Nickname           string `json:"nickname,omitempty"`
	OrgId              string `json:"org_id,omitempty"`
	Realm              string `json:"realm,omitempty"`
	Ip                 string `json:"ip,omitempty"`
	UserAgent          string `json:"user_agent,omitempty"`
	LoginAt            int64  `json:"login_at"`
	LastActiveAt       int64  `json:"last_active_at"`
	ExpireAt           int64  `json:"expire_at"` // 绝对截止（登录时 LoginAt+token_ttl）
	MustChangePassword bool   `json:"must_change_password"`
}

// OnlineUser 在线用户聚合（按 user_id）。
type OnlineUser struct {
	UserId     string
	Username   string
	Nickname   string
	OrgId      string
	Ip         string
	UserAgent  string
	LoginAt    int64 // 该用户最近一次登录
	TokenCount int
}

// TokenItem 单条令牌明细。
type TokenItem struct {
	Token  string // 仅 Store 内部使用，勿序列化给客户端
	ID     string // SHA-256(hex) 踢人句柄，可安全下发
	Info   Info
	Masked string // 展示用脱敏 token
}

// TTLProvider 按请求取当前会话绝对 TTL，支持改配热生效。
type TTLProvider func(ctx context.Context) time.Duration

// IntProvider 按请求取整型策略（空闲秒 / 并发上限）。
type IntProvider func(ctx context.Context) int

// Store 基于 Redis 的不透明 token 会话存储。
type Store struct {
	rdb           *redis.Redis
	ttlFn         TTLProvider
	idleFn        IntProvider
	maxConcurrent IntProvider
	keyPrefix     string
	realm         string
}

// NewStore 创建会话存储；keyPrefix 空则用 admin:auth:；realm 写入新建会话。
func NewStore(rdb *redis.Redis, ttlFn TTLProvider, keyPrefix, realm string) *Store {
	if ttlFn == nil {
		ttlFn = func(context.Context) time.Duration { return 24 * time.Hour }
	}
	if keyPrefix == "" {
		keyPrefix = AdminKeyPrefix
	}
	if realm == "" {
		realm = RealmAdmin
	}
	return &Store{rdb: rdb, ttlFn: ttlFn, keyPrefix: keyPrefix, realm: realm}
}

// SetIdleTimeout 设置空闲超时秒数提供者；0 表示关闭空闲检测。
func (s *Store) SetIdleTimeout(fn IntProvider) { s.idleFn = fn }

// SetMaxConcurrent 设置单账号并发会话上限提供者；0 表示不限制。
func (s *Store) SetMaxConcurrent(fn IntProvider) { s.maxConcurrent = fn }

func (s *Store) tokenKey(token string) string { return s.keyPrefix + "token:" + token }
func (s *Store) userTokensKey(userId string) string {
	return s.keyPrefix + "user:tokens:" + userId
}
func (s *Store) issuedTotalKey() string { return s.keyPrefix + "issued:total" }
func (s *Store) issuedZSetKey() string  { return s.keyPrefix + "issued:zset" }
func (s *Store) onlineZSetKey() string  { return s.keyPrefix + "online:users" }
func (s *Store) onlineMetaKey(userId string) string {
	return s.keyPrefix + "online:meta:" + userId
}
func (s *Store) onlineEmptyKey() string  { return s.keyPrefix + "online:empty" }
func (s *Store) onlineRebuildKey() string { return s.keyPrefix + "online:rebuild_lock" }

const onlineEmptyTTLSec = 5

// onlineMeta 在线用户索引摘要，供分页列表避免 Peek 全量 token。
type onlineMeta struct {
	Username   string `json:"username"`
	Nickname   string `json:"nickname,omitempty"`
	OrgId      string `json:"org_id,omitempty"`
	Ip         string `json:"ip,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`
	LoginAt    int64  `json:"login_at"`
	TokenCount int    `json:"token_count,omitempty"`
}

func (s *Store) idleSeconds(ctx context.Context) int {
	if s.idleFn == nil {
		return 0
	}
	n := s.idleFn(ctx)
	if n < 0 {
		return 0
	}
	return n
}

func (s *Store) maxConcurrentSessions(ctx context.Context) int {
	if s.maxConcurrent == nil {
		return 0
	}
	n := s.maxConcurrent(ctx)
	if n < 0 {
		return 0
	}
	return n
}

// Create 生成 token 并写入 Redis；超并发上限时踢最旧会话。
func (s *Store) Create(ctx context.Context, info Info) (string, error) {
	// 1. 生成高熵不透明 token，写入绝对截止与最近活跃时间
	token, err := newToken()
	if err != nil {
		return "", err
	}
	if info.Realm == "" {
		info.Realm = s.realm
	}
	now := time.Now()
	ttl := s.ttlFn(ctx)
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	info.LoginAt = now.Unix()
	info.LastActiveAt = info.LoginAt
	info.ExpireAt = now.Add(ttl).Unix()
	payload, err := json.Marshal(info)
	if err != nil {
		return "", err
	}
	// 2. 按用户串行化写入+裁剪，避免并发登录短暂超过上限
	seconds := redisTTLSeconds(info.ExpireAt, now.Unix(), s.idleSeconds(ctx))
	if seconds <= 0 {
		seconds = 1
	}
	lockKey := s.keyPrefix + "create_lock:" + info.UserId
	if err := s.withUserCreateLock(ctx, lockKey, func() error {
		if err := s.rdb.SetexCtx(ctx, s.tokenKey(token), string(payload), seconds); err != nil {
			return err
		}
		if _, err := s.rdb.SaddCtx(ctx, s.userTokensKey(info.UserId), token); err != nil {
			_, _ = s.rdb.DelCtx(ctx, s.tokenKey(token))
			return err
		}
		_ = s.rdb.ExpireCtx(ctx, s.userTokensKey(info.UserId), int(info.ExpireAt-now.Unix()))
		_, _ = s.rdb.IncrCtx(ctx, s.issuedTotalKey())
		_, _ = s.rdb.ZaddCtx(ctx, s.issuedZSetKey(), info.LoginAt, token)
		_ = s.enforceMaxConcurrent(ctx, info.UserId, token)
		n, _ := s.rdb.ScardCtx(ctx, s.userTokensKey(info.UserId))
		s.upsertOnlineUser(ctx, info, seconds, int(n))
		return nil
	}); err != nil {
		return "", err
	}
	return token, nil
}

// withUserCreateLock 短锁串行化同用户 Create，防 max-concurrent 竞态。
func (s *Store) withUserCreateLock(ctx context.Context, lockKey string, fn func() error) error {
	acquired := false
	for i := 0; i < 50; i++ {
		ok, err := s.rdb.SetnxExCtx(ctx, lockKey, "1", 5)
		if err != nil {
			return err
		}
		if ok {
			acquired = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !acquired {
		return fmt.Errorf("session create busy")
	}
	defer func() { _, _ = s.rdb.DelCtx(ctx, lockKey) }()
	return fn()
}

// Peek 只读会话，不续期、不更新 LastActiveAt；超时则删除并返回 nil。
func (s *Store) Peek(ctx context.Context, token string) (*Info, error) {
	return s.load(ctx, token, false)
}

// Get 读取会话并在空闲窗口内滑动续期；超时/过期则删除并返回 nil。
func (s *Store) Get(ctx context.Context, token string) (*Info, error) {
	return s.load(ctx, token, true)
}

func (s *Store) load(ctx context.Context, token string, touch bool) (*Info, error) {
	val, err := s.rdb.GetCtx(ctx, s.tokenKey(token))
	if err != nil {
		return nil, err
	}
	if val == "" {
		return nil, nil
	}
	var info Info
	if err := json.Unmarshal([]byte(val), &info); err != nil {
		return nil, err
	}
	now := time.Now().Unix()
	// 1. 绝对过期
	if info.ExpireAt > 0 && now >= info.ExpireAt {
		_ = s.Delete(ctx, token, info.UserId)
		return nil, nil
	}
	// 兼容旧会话：无 ExpireAt 时用 Redis TTL 语义，不强制绝对截止
	last := info.LastActiveAt
	if last == 0 {
		last = info.LoginAt
	}
	idle := s.idleSeconds(ctx)
	// 2. 空闲超时
	if idle > 0 && last > 0 && now-last >= int64(idle) {
		_ = s.Delete(ctx, token, info.UserId)
		return nil, nil
	}
	if !touch {
		return &info, nil
	}
	// 3. 滑动续期（节流写）
	if now-last >= touchMinInterval || info.LastActiveAt == 0 {
		info.LastActiveAt = now
		payload, err := json.Marshal(info)
		if err != nil {
			return &info, nil
		}
		seconds := redisTTLSeconds(info.ExpireAt, now, idle)
		if seconds <= 0 {
			_ = s.Delete(ctx, token, info.UserId)
			return nil, nil
		}
		_ = s.rdb.SetexCtx(ctx, s.tokenKey(token), string(payload), seconds)
	}
	return &info, nil
}

func redisTTLSeconds(expireAt, now int64, idle int) int {
	remainAbs := int64(24 * 3600)
	if expireAt > 0 {
		remainAbs = expireAt - now
	}
	if remainAbs <= 0 {
		return 0
	}
	if idle > 0 && int64(idle) < remainAbs {
		return idle
	}
	if remainAbs > int64(^uint32(0)>>1) {
		return int(^uint32(0) >> 1)
	}
	return int(remainAbs)
}

// enforceMaxConcurrent 保留最新 max 个会话（含刚创建的 keepToken），踢掉更旧的。
func (s *Store) enforceMaxConcurrent(ctx context.Context, userId, keepToken string) error {
	max := s.maxConcurrentSessions(ctx)
	if max <= 0 || userId == "" {
		return nil
	}
	items, err := s.ListTokensByUser(ctx, userId)
	if err != nil || len(items) <= max {
		return err
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Info.LoginAt == items[j].Info.LoginAt {
			return items[i].Token < items[j].Token
		}
		return items[i].Info.LoginAt < items[j].Info.LoginAt
	})
	// 从最旧开始删，直到数量 == max；优先保留 keepToken
	needDrop := len(items) - max
	for _, it := range items {
		if needDrop <= 0 {
			break
		}
		if it.Token == keepToken {
			continue
		}
		_ = s.Delete(ctx, it.Token, userId)
		needDrop--
	}
	// 若仍超限（极端：全部是 keep），再删最旧非 keep 已处理完；若 keep 也超则不删 keep
	return nil
}

// Delete 注销单个 token。
func (s *Store) Delete(ctx context.Context, token, userId string) error {
	if _, err := s.rdb.DelCtx(ctx, s.tokenKey(token)); err != nil {
		return err
	}
	_, _ = s.rdb.ZremCtx(ctx, s.issuedZSetKey(), token)
	if userId != "" {
		if _, err := s.rdb.SremCtx(ctx, s.userTokensKey(userId), token); err != nil {
			return err
		}
		s.syncOnlineUserAfterTokenChange(ctx, userId)
	}
	return nil
}

// DeleteAllByUser 吊销该用户全部会话（改密/停用/锁定后调用）。
func (s *Store) DeleteAllByUser(ctx context.Context, userId string) error {
	if userId == "" {
		return nil
	}
	setKey := s.userTokensKey(userId)
	tokens, err := s.rdb.SmembersCtx(ctx, setKey)
	if err != nil {
		return err
	}
	for _, token := range tokens {
		_, _ = s.rdb.DelCtx(ctx, s.tokenKey(token))
		_, _ = s.rdb.ZremCtx(ctx, s.issuedZSetKey(), token)
	}
	_, err = s.rdb.DelCtx(ctx, setKey)
	s.removeOnlineUser(ctx, userId)
	return err
}

func (s *Store) upsertOnlineUser(ctx context.Context, info Info, ttlSeconds int, tokenCount int) {
	if info.UserId == "" {
		return
	}
	_, _ = s.rdb.DelCtx(ctx, s.onlineEmptyKey())
	_, _ = s.rdb.ZaddCtx(ctx, s.onlineZSetKey(), info.LoginAt, info.UserId)
	payload, err := json.Marshal(onlineMeta{
		Username: info.Username, Nickname: info.Nickname, OrgId: info.OrgId,
		Ip: info.Ip, UserAgent: info.UserAgent, LoginAt: info.LoginAt, TokenCount: tokenCount,
	})
	if err != nil {
		return
	}
	if ttlSeconds <= 0 {
		ttlSeconds = 1
	}
	_ = s.rdb.SetexCtx(ctx, s.onlineMetaKey(info.UserId), string(payload), ttlSeconds)
}

func (s *Store) removeOnlineUser(ctx context.Context, userId string) {
	if userId == "" {
		return
	}
	_, _ = s.rdb.ZremCtx(ctx, s.onlineZSetKey(), userId)
	_, _ = s.rdb.DelCtx(ctx, s.onlineMetaKey(userId))
}

// syncOnlineUserAfterTokenChange 刷新在线 meta 的 token 数；无剩余会话时摘掉索引。
func (s *Store) syncOnlineUserAfterTokenChange(ctx context.Context, userId string) {
	n, err := s.rdb.ScardCtx(ctx, s.userTokensKey(userId))
	if err != nil {
		return
	}
	if n <= 0 {
		s.removeOnlineUser(ctx, userId)
		return
	}
	raw, _ := s.rdb.GetCtx(ctx, s.onlineMetaKey(userId))
	var meta onlineMeta
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &meta)
	}
	meta.TokenCount = int(n)
	payload, err := json.Marshal(meta)
	if err != nil {
		return
	}
	ttl, _ := s.rdb.TtlCtx(ctx, s.onlineMetaKey(userId))
	if ttl <= 0 {
		ttl = 3600
	}
	_ = s.rdb.SetexCtx(ctx, s.onlineMetaKey(userId), string(payload), ttl)
}

// UpdateOnlineOrgId 用户调部门后刷新在线索引中的组织快照，避免会话列表按旧 org 过滤。
func (s *Store) UpdateOnlineOrgId(ctx context.Context, userId, orgId string) {
	if userId == "" {
		return
	}
	raw, err := s.rdb.GetCtx(ctx, s.onlineMetaKey(userId))
	if err != nil || raw == "" {
		return
	}
	var meta onlineMeta
	if json.Unmarshal([]byte(raw), &meta) != nil {
		return
	}
	meta.OrgId = orgId
	payload, err := json.Marshal(meta)
	if err != nil {
		return
	}
	ttl, _ := s.rdb.TtlCtx(ctx, s.onlineMetaKey(userId))
	if ttl <= 0 {
		ttl = 3600
	}
	_ = s.rdb.SetexCtx(ctx, s.onlineMetaKey(userId), string(payload), ttl)
}

// ListTokensByUser 列出用户当前有效令牌（只读 Peek，不续期）。
func (s *Store) ListTokensByUser(ctx context.Context, userId string) ([]TokenItem, error) {
	if userId == "" {
		return nil, nil
	}
	tokens, err := s.rdb.SmembersCtx(ctx, s.userTokensKey(userId))
	if err != nil {
		return nil, err
	}
	out := make([]TokenItem, 0, len(tokens))
	for _, token := range tokens {
		info, err := s.Peek(ctx, token)
		if err != nil || info == nil {
			_, _ = s.rdb.SremCtx(ctx, s.userTokensKey(userId), token)
			continue
		}
		out = append(out, TokenItem{
			Token:  token,
			ID:     TokenID(token),
			Info:   *info,
			Masked: maskToken(token),
		})
	}
	return out, nil
}

// DeleteByUserAndID 按用户与令牌句柄（SHA-256 hex）吊销单条会话。
func (s *Store) DeleteByUserAndID(ctx context.Context, userId, id string) error {
	id = strings.TrimSpace(id)
	if userId == "" || id == "" {
		return fmt.Errorf("user_id and token id required")
	}
	items, err := s.ListTokensByUser(ctx, userId)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.ID == id {
			return s.Delete(ctx, it.Token, userId)
		}
	}
	return fmt.Errorf("token not found")
}

// ensureOnlineIndex 索引为空时带锁重建；真实为空写短 TTL 负缓存，避免每次请求 SCAN。
func (s *Store) ensureOnlineIndex(ctx context.Context) (card int, err error) {
	card, err = s.rdb.ZcardCtx(ctx, s.onlineZSetKey())
	if err != nil {
		return 0, err
	}
	if card > 0 {
		return card, nil
	}
	// 1. 负缓存命中：确认当前就是空集
	if empty, _ := s.rdb.GetCtx(ctx, s.onlineEmptyKey()); empty != "" {
		return 0, nil
	}
	// 2. SETNX 锁，单飞重建；未抢到锁则短暂等待再读 card
	ok, lockErr := s.rdb.SetnxExCtx(ctx, s.onlineRebuildKey(), "1", 10)
	if lockErr != nil {
		return 0, lockErr
	}
	if !ok {
		time.Sleep(50 * time.Millisecond)
		return s.rdb.ZcardCtx(ctx, s.onlineZSetKey())
	}
	defer func() { _, _ = s.rdb.DelCtx(ctx, s.onlineRebuildKey()) }()
	if err := s.rebuildOnlineIndexFromScan(ctx); err != nil {
		return 0, err
	}
	card, err = s.rdb.ZcardCtx(ctx, s.onlineZSetKey())
	if err != nil {
		return 0, err
	}
	if card == 0 {
		_ = s.rdb.SetexCtx(ctx, s.onlineEmptyKey(), "1", onlineEmptyTTLSec)
	} else {
		_, _ = s.rdb.DelCtx(ctx, s.onlineEmptyKey())
	}
	return card, nil
}

// PageOnlineUsers Redis 侧分页列出在线用户；禁止先 Peek 全量 token 再内存截断。
func (s *Store) PageOnlineUsers(ctx context.Context, offset, limit int, usernameKw string) ([]OnlineUser, int64, error) {
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 {
		limit = 20
	}
	// 1. 索引为空时带锁回退 SCAN；负缓存避免空集反复扫
	card, err := s.ensureOnlineIndex(ctx)
	if err != nil {
		return nil, 0, err
	}
	kw := strings.TrimSpace(usernameKw)
	// 2. 无关键字：ZREVRANGE 直接分页
	if kw == "" {
		total := int64(card)
		if offset >= card {
			return []OnlineUser{}, total, nil
		}
		stop := int64(offset + limit - 1)
		ids, err := s.rdb.ZrevrangeCtx(ctx, s.onlineZSetKey(), int64(offset), stop)
		if err != nil {
			return nil, 0, err
		}
		users, err := s.loadOnlineUsersByIDs(ctx, ids)
		return users, total, err
	}
	// 3. 有关键字：先取全量 userId+meta（轻量），过滤后再截断；不 Peek token
	ids, err := s.rdb.ZrevrangeCtx(ctx, s.onlineZSetKey(), 0, -1)
	if err != nil {
		return nil, 0, err
	}
	all, err := s.loadOnlineUsersByIDs(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	filtered := make([]OnlineUser, 0, len(all))
	for _, u := range all {
		if strings.Contains(u.Username, kw) || strings.Contains(u.Nickname, kw) {
			filtered = append(filtered, u)
		}
	}
	total := int64(len(filtered))
	if offset >= len(filtered) {
		return []OnlineUser{}, total, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

func (s *Store) loadOnlineUsersByIDs(ctx context.Context, ids []string) ([]OnlineUser, error) {
	if len(ids) == 0 {
		return []OnlineUser{}, nil
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = s.onlineMetaKey(id)
	}
	// 1. 批量 MGET meta；空壳从索引摘掉
	vals, err := s.rdb.MgetCtx(ctx, keys...)
	if err != nil {
		return nil, err
	}
	out := make([]OnlineUser, 0, len(ids))
	for i, id := range ids {
		raw := ""
		if i < len(vals) {
			raw = vals[i]
		}
		if raw == "" {
			s.removeOnlineUser(ctx, id)
			continue
		}
		var meta onlineMeta
		if json.Unmarshal([]byte(raw), &meta) != nil {
			s.removeOnlineUser(ctx, id)
			continue
		}
		// 优先用 meta 计数；旧 meta 无计数时回退 SCARD；SCARD 失败勿摘索引
		n := meta.TokenCount
		if n <= 0 {
			sc, scErr := s.rdb.ScardCtx(ctx, s.userTokensKey(id))
			if scErr != nil {
				continue
			}
			n = int(sc)
		}
		if n <= 0 {
			s.removeOnlineUser(ctx, id)
			continue
		}
		out = append(out, OnlineUser{
			UserId: id, Username: meta.Username, Nickname: meta.Nickname, OrgId: meta.OrgId,
			Ip: meta.Ip, UserAgent: meta.UserAgent, LoginAt: meta.LoginAt, TokenCount: n,
		})
	}
	return out, nil
}

// rebuildOnlineIndexFromScan 仅在索引空时回退 SCAN，并写回 ZSET/meta。
func (s *Store) rebuildOnlineIndexFromScan(ctx context.Context) error {
	pattern := s.keyPrefix + "user:tokens:*"
	prefix := s.keyPrefix + "user:tokens:"
	var cursor uint64
	for {
		keys, next, err := s.rdb.ScanCtx(ctx, cursor, pattern, 100)
		if err != nil {
			return err
		}
		for _, key := range keys {
			userId := strings.TrimPrefix(key, prefix)
			if userId == "" || userId == key {
				continue
			}
			tokens, err := s.ListTokensByUser(ctx, userId)
			if err != nil || len(tokens) == 0 {
				continue
			}
			best := tokens[0].Info
			for i := 1; i < len(tokens); i++ {
				if tokens[i].Info.LoginAt > best.LoginAt {
					best = tokens[i].Info
				}
			}
			ttl := redisTTLSeconds(best.ExpireAt, time.Now().Unix(), s.idleSeconds(ctx))
			s.upsertOnlineUser(ctx, best, ttl, len(tokens))
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return nil
}

// ScanOnlineUsers 兼容旧调用：按页拉取全部（内部走索引分页）。
func (s *Store) ScanOnlineUsers(ctx context.Context) ([]OnlineUser, error) {
	const pageSize = 100
	out := make([]OnlineUser, 0, 64)
	for offset := 0; ; offset += pageSize {
		page, total, err := s.PageOnlineUsers(ctx, offset, pageSize, "")
		if err != nil {
			return nil, err
		}
		out = append(out, page...)
		if int64(offset+len(page)) >= total || len(page) == 0 {
			break
		}
	}
	return out, nil
}

// CountOnlineTokens 当前有效 token 数：优先 meta.TokenCount，空洞再 SCARD。
func (s *Store) CountOnlineTokens(ctx context.Context) (int64, error) {
	if _, err := s.ensureOnlineIndex(ctx); err != nil {
		return 0, err
	}
	ids, err := s.rdb.ZrevrangeCtx(ctx, s.onlineZSetKey(), 0, -1)
	if err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = s.onlineMetaKey(id)
	}
	vals, err := s.rdb.MgetCtx(ctx, keys...)
	if err != nil {
		return 0, err
	}
	var n int64
	for i, id := range ids {
		raw := ""
		if i < len(vals) {
			raw = vals[i]
		}
		if raw != "" {
			var meta onlineMeta
			if json.Unmarshal([]byte(raw), &meta) == nil && meta.TokenCount > 0 {
				n += int64(meta.TokenCount)
				continue
			}
		}
		c, scErr := s.rdb.ScardCtx(ctx, s.userTokensKey(id))
		if scErr != nil {
			return 0, scErr
		}
		if c <= 0 {
			s.removeOnlineUser(ctx, id)
			continue
		}
		n += c
	}
	return n, nil
}

// IssuedTotal 累计签发令牌数。
func (s *Store) IssuedTotal(ctx context.Context) (int64, error) {
	val, err := s.rdb.GetCtx(ctx, s.issuedTotalKey())
	if err != nil {
		return 0, err
	}
	if val == "" {
		return 0, nil
	}
	var n int64
	_, _ = fmt.Sscan(val, &n)
	return n, nil
}

// IssuedSince 自 unix 秒起累计签发数（zset 计数）。
func (s *Store) IssuedSince(ctx context.Context, sinceUnix int64) (int64, error) {
	n, err := s.rdb.ZcountCtx(ctx, s.issuedZSetKey(), sinceUnix, time.Now().Unix()+1)
	return int64(n), err
}

// Realm 返回本 Store 绑定的端标识。
func (s *Store) Realm() string { return s.realm }

// AllowWhenMustChange 强制改密时仅放行改密与登出（按路径后缀匹配，不绑死服务前缀）。
func AllowWhenMustChange(path string) bool {
	path = strings.TrimSpace(path)
	return strings.HasSuffix(path, "/auth/password/change") || strings.HasSuffix(path, "/auth/logout")
}

// TokenID 对原始 token 做 SHA-256 hex，用作对外踢人句柄。
func TokenID(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func maskToken(token string) string {
	if len(token) <= 12 {
		return token
	}
	return token[:6] + "..." + token[len(token)-4:]
}

func newToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
