package session

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func TestAllowWhenMustChange(t *testing.T) {
	if !AllowWhenMustChange("/api/v1/auth/password/change") {
		t.Fatal("want allow change_password")
	}
	if !AllowWhenMustChange("/api/v1/auth/logout") {
		t.Fatal("want allow logout with gateway prefix")
	}
	if AllowWhenMustChange("/api/v1/user/page") {
		t.Fatal("user/page must be blocked")
	}
}

func testRedis(t *testing.T) (*miniredis.Miniredis, *redis.Redis) {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	t.Cleanup(mr.Close)
	rdb := redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
	return mr, rdb
}

func TestCreateGetAndIdleExpire(t *testing.T) {
	_, rdb := testRedis(t)
	store := NewStore(rdb, func(context.Context) time.Duration { return time.Hour }, "test:auth:", RealmAdmin)
	store.SetIdleTimeout(func(context.Context) int { return 2 })

	ctx := context.Background()
	token, err := store.Create(ctx, Info{UserId: "1", Username: "u1"})
	if err != nil || token == "" {
		t.Fatalf("create: %v token=%q", err, token)
	}
	info, err := store.Get(ctx, token)
	if err != nil || info == nil {
		t.Fatalf("get: %v info=%v", err, info)
	}

	// 把 LastActiveAt 拨回，模拟空闲超时
	raw, err := rdb.GetCtx(ctx, store.tokenKey(token))
	if err != nil {
		t.Fatal(err)
	}
	var payload Info
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}
	payload.LastActiveAt = time.Now().Unix() - 10
	b, _ := json.Marshal(payload)
	_ = rdb.SetexCtx(ctx, store.tokenKey(token), string(b), 60)

	gone, err := store.Get(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if gone != nil {
		t.Fatalf("expected idle expire, got %+v", gone)
	}
}

func TestMaxConcurrentKeepsNewest(t *testing.T) {
	_, rdb := testRedis(t)
	store := NewStore(rdb, func(context.Context) time.Duration { return time.Hour }, "test:auth:", RealmAdmin)
	store.SetMaxConcurrent(func(context.Context) int { return 2 })

	ctx := context.Background()
	var tokens []string
	for i := 0; i < 3; i++ {
		tok, err := store.Create(ctx, Info{UserId: "9", Username: "u9"})
		if err != nil {
			t.Fatal(err)
		}
		tokens = append(tokens, tok)
		time.Sleep(10 * time.Millisecond) // 保证 LoginAt 递增
	}
	alive, err := store.ListTokensByUser(ctx, "9")
	if err != nil {
		t.Fatal(err)
	}
	if len(alive) != 2 {
		t.Fatalf("want 2 concurrent, got %d", len(alive))
	}
	// 最新签发的必须保留；前两个中至少一个被踢（LoginAt 同秒时按 token 字典序踢）
	newest, err := store.Peek(ctx, tokens[len(tokens)-1])
	if err != nil {
		t.Fatal(err)
	}
	if newest == nil {
		t.Fatalf("newest token must be kept")
	}
	dropped := 0
	for _, tok := range tokens[:2] {
		info, err := store.Peek(ctx, tok)
		if err != nil {
			t.Fatal(err)
		}
		if info == nil {
			dropped++
		}
	}
	if dropped < 1 {
		t.Fatalf("expected at least one older token kicked")
	}
}

func TestDeleteByUserAndID(t *testing.T) {
	_, rdb := testRedis(t)
	store := NewStore(rdb, func(context.Context) time.Duration { return time.Hour }, "test:auth:", RealmAdmin)
	ctx := context.Background()
	token, err := store.Create(ctx, Info{UserId: "7", Username: "u7"})
	if err != nil {
		t.Fatal(err)
	}
	id := TokenID(token)
	if err := store.DeleteByUserAndID(ctx, "7", id); err != nil {
		t.Fatalf("delete by id: %v", err)
	}
	info, err := store.Peek(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	if info != nil {
		t.Fatalf("expected token gone")
	}
	if err := store.DeleteByUserAndID(ctx, "7", id); err == nil {
		t.Fatalf("expected not found")
	}
}

func TestPeekDoesNotTouch(t *testing.T) {
	_, rdb := testRedis(t)
	store := NewStore(rdb, func(context.Context) time.Duration { return time.Hour }, "test:auth:", RealmAdmin)
	store.SetIdleTimeout(func(context.Context) int { return 1800 })

	ctx := context.Background()
	token, err := store.Create(ctx, Info{UserId: "2", Username: "u2"})
	if err != nil {
		t.Fatal(err)
	}
	raw1, _ := rdb.GetCtx(ctx, store.tokenKey(token))
	var before Info
	_ = json.Unmarshal([]byte(raw1), &before)

	if _, err := store.Peek(ctx, token); err != nil {
		t.Fatal(err)
	}
	raw2, _ := rdb.GetCtx(ctx, store.tokenKey(token))
	var after Info
	_ = json.Unmarshal([]byte(raw2), &after)
	if after.LastActiveAt != before.LastActiveAt {
		t.Fatalf("peek should not renew last_active_at")
	}
}

func TestRedisTTLSeconds(t *testing.T) {
	now := int64(1_000_000)
	if got := redisTTLSeconds(now+100, now, 30); got != 30 {
		t.Fatalf("idle wins: got %d", got)
	}
	if got := redisTTLSeconds(now+20, now, 30); got != 20 {
		t.Fatalf("abs wins: got %d", got)
	}
	if got := redisTTLSeconds(now-1, now, 30); got != 0 {
		t.Fatalf("expired: got %d", got)
	}
}

func TestPageOnlineUsersUsesIndex(t *testing.T) {
	_, rdb := testRedis(t)
	store := NewStore(rdb, func(context.Context) time.Duration { return time.Hour }, "test:auth:", RealmAdmin)
	ctx := context.Background()
	for i, uid := range []string{"1", "2", "3"} {
		if _, err := store.Create(ctx, Info{UserId: uid, Username: "u" + uid}); err != nil {
			t.Fatal(err)
		}
		if i < 2 {
			time.Sleep(15 * time.Millisecond)
		}
	}
	page, total, err := store.PageOnlineUsers(ctx, 0, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 {
		t.Fatalf("total want 3 got %d", total)
	}
	if len(page) != 2 {
		t.Fatalf("page size want 2 got %d", len(page))
	}
	page2, _, err := store.PageOnlineUsers(ctx, 2, 2, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page2) != 1 {
		t.Fatalf("second page want 1 got %d", len(page2))
	}
	filtered, ftotal, err := store.PageOnlineUsers(ctx, 0, 10, "u2")
	if err != nil {
		t.Fatal(err)
	}
	if ftotal != 1 || len(filtered) != 1 || filtered[0].UserId != "2" {
		t.Fatalf("filter u2 got total=%d items=%+v", ftotal, filtered)
	}
}
