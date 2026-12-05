package otp

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func testRedis(t *testing.T) *redis.Redis {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("miniredis: %v", err)
	}
	t.Cleanup(mr.Close)
	return redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
}

func TestVerifyWrongCodeDoesNotBurn(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, nil)
	ctx := context.Background()
	code, _, ok, err := s.Issue(ctx, SceneLogin, "email", "a@b.com")
	if err != nil || !ok || code == "" {
		t.Fatalf("issue: ok=%v err=%v", ok, err)
	}
	if s.Verify(ctx, SceneLogin, "email", "a@b.com", "000000") {
		t.Fatal("wrong code should fail")
	}
	if !s.Verify(ctx, SceneLogin, "email", "a@b.com", code) {
		t.Fatal("correct code should still work after wrong attempt")
	}
	if s.Verify(ctx, SceneLogin, "email", "a@b.com", code) {
		t.Fatal("code must be single-use")
	}
}

func TestConsumeTokenOnce(t *testing.T) {
	rdb := testRedis(t)
	s := NewStore(rdb, "t:otp:", nil, nil, nil)
	ctx := context.Background()
	tok, _, ok, err := s.IssueToken(ctx, SceneResetPassword, "email", "a@b.com")
	if err != nil || !ok || tok == "" {
		t.Fatalf("issue token: ok=%v err=%v", ok, err)
	}
	target, ok := s.ConsumeToken(ctx, SceneResetPassword, "email", tok)
	if !ok || target != "a@b.com" {
		t.Fatalf("consume: ok=%v target=%q", ok, target)
	}
	if _, ok := s.ConsumeToken(ctx, SceneResetPassword, "email", tok); ok {
		t.Fatal("token must be single-use")
	}
}
