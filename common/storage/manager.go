package storage

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/zeromicro/go-zero/core/logx"
)

// Manager 按 appcfg 指纹懒重建 Store，更新配置后无需重启。
type Manager struct {
	appCfg                 *appcfg.Service
	allowInsecurePublicURL bool
	localPublicPathPrefix  string
	signSecret             string
	apiPrefix              string

	mu      sync.Mutex
	current atomic.Value // storeHolder
}

type storeHolder struct {
	fp    string
	store Store
}

// NewManager 创建可热更新的存储管理器。
// allowInsecurePublicURL 仅本地调试；localPublicPathPrefix 为网关可见的公开读路径
// （如 /api/v1/file/public），空则用 LocalPublicAPIPathPrefix。
// signSecret / apiPrefix 注入 local HMAC 预签名（复用进程密钥，如 PwdCipher）。
func NewManager(appCfg *appcfg.Service, allowInsecurePublicURL bool, localPublicPathPrefix, signSecret, apiPrefix string) *Manager {
	return &Manager{
		appCfg:                 appCfg,
		allowInsecurePublicURL: allowInsecurePublicURL,
		localPublicPathPrefix:  strings.TrimSpace(localPublicPathPrefix),
		signSecret:             strings.TrimSpace(signSecret),
		apiPrefix:              strings.TrimSpace(apiPrefix),
	}
}

// Get 返回与当前配置匹配的 Store；配置变更时重建，失败则保留旧实例。
func (m *Manager) Get(ctx context.Context) (Store, error) {
	cfg := ResolveConfig(ctx, m.appCfg, m.allowInsecurePublicURL)
	cfg.LocalPublicPathPrefix = m.localPublicPathPrefix
	cfg.Local.SignSecret = m.signSecret
	cfg.Local.APIPrefix = m.apiPrefix
	fp := fingerprint(cfg)
	if h, ok := m.current.Load().(storeHolder); ok && h.store != nil && h.fp == fp {
		return h.store, nil
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if h, ok := m.current.Load().(storeHolder); ok && h.store != nil && h.fp == fp {
		return h.store, nil
	}

	store, err := New(cfg)
	if err != nil {
		if h, ok := m.current.Load().(storeHolder); ok && h.store != nil {
			logx.Errorf("storage reload failed, keep old store: %v", err)
			return h.store, nil
		}
		return nil, err
	}
	m.current.Store(storeHolder{fp: fp, store: store})
	return store, nil
}

// StartExpiredGC 后台定时清理过期未完成分片；stop 关闭时结束。
func (m *Manager) StartExpiredGC(interval time.Duration) (stop func()) {
	if interval <= 0 {
		interval = 15 * time.Minute
	}
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		run := func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer cancel()
			store, err := m.Get(ctx)
			if err != nil || store == nil {
				return
			}
			n, gErr := store.GCExpired(ctx, time.Now())
			if gErr != nil {
				logx.Errorf("storage GCExpired: %v", gErr)
				return
			}
			if n > 0 {
				logx.Infof("storage GCExpired removed %d", n)
			}
		}
		run()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				run()
			}
		}
	}()
	return func() { close(done) }
}

// ResolveConfig 从 sys_config 组装存储配置。
func ResolveConfig(ctx context.Context, appCfg *appcfg.Service, allowInsecurePublicURL bool) Config {
	cfg := Config{
		Provider:               appCfg.GetString(ctx, appcfg.KeyStorageProvider, appcfg.DefaultStorageProvider),
		AccessMode:             appCfg.GetString(ctx, appcfg.KeyStorageAccessMode, appcfg.DefaultStorageAccessMode),
		PublicBaseURL:          appCfg.GetString(ctx, appcfg.KeyStoragePublicBaseURL, ""),
		AllowInsecurePublicURL: allowInsecurePublicURL,
		ChunkSizeBytes:         int64(appCfg.GetInt(ctx, appcfg.KeyStorageChunkSizeBytes, appcfg.DefaultStorageChunkSizeBytes)),
		MaxObjectBytes:         int64(appCfg.GetInt(ctx, appcfg.KeyStorageMaxObjectBytes, int(appcfg.DefaultStorageMaxObjectBytes))),
		UploadExpireSeconds:    int64(appCfg.GetInt(ctx, appcfg.KeyStorageUploadExpireSeconds, appcfg.DefaultStorageUploadExpireSeconds)),
	}
	cfg.Integrity.FullContentHash = appCfg.GetBool(ctx, appcfg.KeyStorageIntegrityFullHash, appcfg.DefaultStorageIntegrityFullHash)
	cfg.Local.Root = appCfg.GetString(ctx, appcfg.KeyStorageLocalRoot, appcfg.DefaultStorageLocalRoot)
	if cfg.Local.Root == "" {
		cfg.Local.Root = appcfg.DefaultStorageLocalRoot
	}
	cfg.S3.Endpoint = appCfg.GetString(ctx, appcfg.KeyStorageS3Endpoint, "")
	cfg.S3.Region = appCfg.GetString(ctx, appcfg.KeyStorageS3Region, appcfg.DefaultStorageS3Region)
	cfg.S3.Bucket = appCfg.GetString(ctx, appcfg.KeyStorageS3Bucket, appcfg.DefaultStorageS3Bucket)
	cfg.S3.AccessKey = appCfg.GetString(ctx, appcfg.KeyStorageS3AccessKey, "")
	cfg.S3.SecretKey = appCfg.GetString(ctx, appcfg.KeyStorageS3SecretKey, "")
	cfg.S3.ForcePathStyle = appCfg.GetBool(ctx, appcfg.KeyStorageS3ForcePathStyle, appcfg.DefaultStorageS3ForcePathStyle)
	cfg.S3.PresignExpireSeconds = int64(appCfg.GetInt(ctx, appcfg.KeyStorageS3PresignExpireSeconds, appcfg.DefaultStorageS3PresignExpireSec))
	return cfg
}

func fingerprint(c Config) string {
	return fmt.Sprintf("%s|%s|%s|%s|%t|%d|%d|%d|%t|%s|%s|%d|%s|%s|%s|%s|%s|%t|%d",
		c.Provider, c.AccessMode, c.PublicBaseURL, c.LocalPublicPathPrefix, c.AllowInsecurePublicURL,
		c.ChunkSizeBytes, c.MaxObjectBytes, c.UploadExpireSeconds, c.Integrity.FullContentHash,
		c.Local.Root, c.Local.APIPrefix, len(c.Local.SignSecret),
		c.S3.Endpoint, c.S3.Region, c.S3.Bucket, c.S3.AccessKey, c.S3.SecretKey,
		c.S3.ForcePathStyle, c.S3.PresignExpireSeconds,
	)
}
