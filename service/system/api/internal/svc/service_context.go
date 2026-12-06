package svc

import (
	"context"
	"fmt"
	"time"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/captcha"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/notify"
	"github.com/jiangbyte/light-gozero/common/otp"
	"github.com/jiangbyte/light-gozero/common/pwdcipher"
	"github.com/jiangbyte/light-gozero/common/rag"
	"github.com/jiangbyte/light-gozero/common/rbac"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/config"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/middleware"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/audit"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type ServiceContext struct {
	Config        config.Config
	Auth          rest.Middleware
	OperLog       rest.Middleware
	RateLimit     rest.Middleware
	SessionStore  *session.Store // B 端 admin
	PortalStore   *session.Store // C 端 biz（会话管理只读/踢人）
	CaptchaStore  *captcha.Store
	OtpStore      *otp.Store
	ReauthStore   *reauth.Store
	Notifier      *notify.Multi
	AppConfig     *appcfg.Service
	PwdCipher     *pwdcipher.Cipher
	RbacGuard     *rbac.Guard
	Repo          *model.Repo
	FileStore     *storage.Manager
	RAG           *rag.Client
	stopStorageGC func()
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 1. 密码传输密钥
	pwdc, err := pwdcipher.NewFromPrivateKeyHex(c.PwdCipher.PrivateKey)
	if err != nil {
		panic(err)
	}

	// 2. GORM + Redis
	db, err := gorm.Open(mysql.Open(c.Mysql.DataSource), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		panic(err)
	}
	rdb := redis.MustNewRedis(c.Redis)
	repo := model.NewRepo(db)

	// 3. 动态配置
	appCfg := appcfg.New(rdb, repo.Config, 60*time.Second)
	ttlFn := func(ctx context.Context) time.Duration {
		sec := appCfg.GetInt(ctx, appcfg.KeyTokenTTLSeconds, appcfg.DefaultTokenTTLSeconds)
		return time.Duration(sec) * time.Second
	}
	store := session.NewStore(rdb, ttlFn, session.AdminKeyPrefix, session.RealmAdmin)
	store.SetIdleTimeout(func(ctx context.Context) int {
		return appCfg.GetInt(ctx, appcfg.KeyIdleTimeoutSeconds, appcfg.DefaultIdleTimeoutSeconds)
	})
	store.SetMaxConcurrent(func(ctx context.Context) int {
		return appCfg.GetInt(ctx, appcfg.KeyMaxConcurrentSessions, appcfg.DefaultMaxConcurrentSessions)
	})
	portalStore := session.NewStore(rdb, ttlFn, session.PortalKeyPrefix, session.RealmBiz)
	portalStore.SetIdleTimeout(func(ctx context.Context) int {
		return appCfg.GetInt(ctx, appcfg.KeyIdleTimeoutSeconds, appcfg.DefaultIdleTimeoutSeconds)
	})
	portalStore.SetMaxConcurrent(func(ctx context.Context) int {
		return appCfg.GetInt(ctx, appcfg.KeyMaxConcurrentSessions, appcfg.DefaultMaxConcurrentSessions)
	})
	capStore := captcha.NewStore(rdb,
		func(ctx context.Context) time.Duration {
			sec := appCfg.GetInt(ctx, appcfg.KeyCaptchaTTLSeconds, appcfg.DefaultCaptchaTTLSeconds)
			return time.Duration(sec) * time.Second
		},
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyCaptchaLength, appcfg.DefaultCaptchaLength)
		},
		captcha.AdminKeyPrefix,
	)
	otpStore := otp.NewStore(rdb, otp.AdminKeyPrefix,
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyOtpEmailTTLSeconds, appcfg.DefaultOtpEmailTTLSeconds)
		},
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyOtpEmailLength, appcfg.DefaultOtpEmailLength)
		},
		func(ctx context.Context) int {
			return appCfg.GetInt(ctx, appcfg.KeyOtpSendIntervalSeconds, appcfg.DefaultOtpSendIntervalSeconds)
		},
	)
	reauthStore := reauth.NewStore(rdb, reauth.AdminKeyPrefix, reauth.DefaultTTLSec)
	var mailSender notify.Sender = notify.NewLogSender()
	if c.Mail.Host != "" && c.Mail.From != "" {
		mailSender = notify.NewSMTPSender(notify.SMTPConfig{
			Host: c.Mail.Host, Port: c.Mail.Port, Username: c.Mail.Username,
			Password: c.Mail.Password, From: c.Mail.From,
		})
	}
	notifier := notify.NewMulti(mailSender, notify.NewSMSStub())
	guard := rbac.NewGuard(rdb, func(ctx context.Context, userId string) ([]string, error) {
		uid, _ := idconvert.ParseID(userId)
		return repo.Resource.ListPermCodesByUser(ctx, uid)
	})
	guard.SetScopeLoader(newScopeLoader(repo))

	authMw := middleware.NewAuthMiddleware(store, func(userId string) (middleware.UserAccess, error) {
		uid, _ := idconvert.ParseID(userId)
		status, lockedUntil, err := repo.User.FindAccessById(context.Background(), uid)
		if err != nil {
			return middleware.UserAccess{}, err
		}
		return middleware.UserAccess{Status: status, LockedUntil: lockedUntil}, nil
	})
	authMw.SetBindIPProvider(func(ctx context.Context) bool {
		return appCfg.GetBool(ctx, appcfg.KeySessionBindIP, appcfg.DefaultSessionBindIP)
	})
	authMw.SetBindUAProvider(func(ctx context.Context) bool {
		return appCfg.GetBool(ctx, appcfg.KeySessionBindUA, appcfg.DefaultSessionBindUA)
	})

	operMw := middleware.NewOperLogMiddleware(func(row *audit.OperLog) {
		if row == nil {
			return
		}
		if err := repo.Audit.CreateOperLog(context.Background(), row); err != nil {
			logx.Errorf("write oper log: %v", err)
		}
	})

	rateMw := middleware.NewRateLimitMiddleware(rdb, appCfg, "b", "admin:rl:")

	// 4. 对象存储（全部运营项与密钥来自 sys_config），供后续 file 模块注入
	fileStore := storage.NewManager(appCfg, c.Storage.AllowInsecurePublicURL, "/api/v1/file/public", c.PwdCipher.PrivateKey, "/api/v1")
	if st, err := fileStore.Get(context.Background()); err != nil {
		panic(err)
	} else {
		fmt.Printf("Storage.Provider=%s AccessMode=%s\n", st.Provider(), st.AccessMode())
	}
	stopGC := fileStore.StartExpiredGC(15 * time.Minute)

	// 5. 知识库向量（可选）
	ragClient, err := rag.New(context.Background(), rag.Config{
		EmbeddingBaseURL: c.Embedding.BaseURL,
		EmbeddingAPIKey:  c.Embedding.APIKey,
		EmbeddingModel:   c.Embedding.Model,
		Dimension:        c.Embedding.Dimension,
		MilvusAddress:    c.Milvus.Address,
		MilvusUsername:   c.Milvus.Username,
		MilvusPassword:   c.Milvus.Password,
		MilvusDBName:     c.Milvus.DBName,
		MilvusCollection: c.Milvus.Collection,
		TopK:             c.Milvus.TopK,
	})
	if err != nil {
		logx.Errorf("init RAG failed (admin CRUD still available): %v", err)
		ragClient = nil
	}

	return &ServiceContext{
		Config:        c,
		Auth:          authMw.Handle,
		OperLog:       operMw.Handle,
		RateLimit:     rateMw.Handle,
		SessionStore:  store,
		PortalStore:   portalStore,
		CaptchaStore:  capStore,
		OtpStore:      otpStore,
		ReauthStore:   reauthStore,
		Notifier:      notifier,
		AppConfig:     appCfg,
		PwdCipher:     pwdc,
		RbacGuard:     guard,
		Repo:          repo,
		FileStore:     fileStore,
		RAG:           ragClient,
		stopStorageGC: stopGC,
	}
}

// Close 释放后台任务。
func (s *ServiceContext) Close() {
	if s == nil {
		return
	}
	if s.stopStorageGC != nil {
		s.stopStorageGC()
	}
	if s.RAG != nil {
		s.RAG.Close(context.Background())
	}
}
