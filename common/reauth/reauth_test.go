package reauth

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

func TestConsumeOnce(t *testing.T) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mr.Close)
	rdb := redis.MustNewRedis(redis.RedisConf{Host: mr.Addr(), Type: "node"})
	s := NewStore(rdb, "t:reauth:", 60)
	ctx := context.Background()
	ticket, err := s.Issue(ctx, "1")
	if err != nil || ticket == "" {
		t.Fatalf("issue: %v", err)
	}
	if !s.Consume(ctx, "1", ticket) {
		t.Fatal("first consume should succeed")
	}
	if s.Consume(ctx, "1", ticket) {
		t.Fatal("second consume must fail")
	}
}
