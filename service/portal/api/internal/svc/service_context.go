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
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/config"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/llm"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/middleware"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/model/audit"
	bizchat "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/chat"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
	bizuser "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/user"
	sysconfig "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/config"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/model/dict"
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
	SessionStore  *session.Store
	CaptchaStore  *captcha.Store
	OtpStore      *otp.Store
	ReauthStore   *reauth.Store
	Notifier      *notify.Multi
	AppConfig     *appcfg.Service
	PwdCipher     *pwdcipher.Cipher
	DB            *gorm.DB
	BizUser       *bizuser.Repo
	BizFile       *bizfile.Repo
	BizChat       *bizchat.Repo
	Dict          *dict.Repo
	Audit         *audit.Repo
	FileStore     *storage.Manager
	ChatService   *llm.ChatService
	ChatRAG       *rag.Client
	stopStorageGC func()
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 1. 密码传输密钥（与 system 同算法；可用 PORTAL_PWD_PRIVATE_KEY 覆盖）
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
	bizRepo := bizuser.NewRepo(db)
	cfgRepo := sysconfig.NewRepo(db)
	dictRepo := dict.NewRepo(db)
	auditRepo := audit.NewRepo(db)

	// 3. 动态配置（共用 sys_config）+ portal:* Redis 命名空间
	appCfg := appcfg.New(rdb, cfgRepo, 60*time.Second)
	ttlFn := func(ctx context.Context) time.Duration {
		sec := appCfg.GetInt(ctx, appcfg.KeyTokenTTLSeconds, appcfg.DefaultTokenTTLSeconds)
		return time.Duration(sec) * time.Second
	}
	store := session.NewStore(rdb, ttlFn, session.PortalKeyPrefix, session.RealmBiz)
	store.SetIdleTimeout(func(ctx context.Context) int {
		return appCfg.GetInt(ctx, appcfg.KeyIdleTimeoutSeconds, appcfg.DefaultIdleTimeoutSeconds)
	})
	store.SetMaxConcurrent(func(ctx context.Context) int {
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
		captcha.PortalKeyPrefix,
	)
	otpStore := otp.NewStore(rdb, otp.PortalKeyPrefix,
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
	reauthStore := reauth.NewStore(rdb, reauth.PortalKeyPrefix, reauth.DefaultTTLSec)
	var mailSender notify.Sender = notify.NewLogSender()
	if c.Mail.Host != "" && c.Mail.From != "" {
		mailSender = notify.NewSMTPSender(notify.SMTPConfig{
			Host: c.Mail.Host, Port: c.Mail.Port, Username: c.Mail.Username,
			Password: c.Mail.Password, From: c.Mail.From,
		})
	}
	notifier := notify.NewMulti(mailSender, notify.NewSMSStub())

	authMw := middleware.NewAuthMiddleware(store, func(userId string) (middleware.UserAccess, error) {
		uid, _ := idconvert.ParseID(userId)
		status, lockedUntil, err := bizRepo.FindAccessById(context.Background(), uid)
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
		if err := auditRepo.CreateOperLog(context.Background(), row); err != nil {
			logx.Errorf("write oper log: %v", err)
		}
	})

	rateMw := middleware.NewRateLimitMiddleware(rdb, appCfg)

	// 4. 对象存储（与 system 共用 sys_config；公开路径走 portal 网关前缀）
	fileStore := storage.NewManager(appCfg, c.Storage.AllowInsecurePublicURL, "/api/v1/file/public", c.PwdCipher.PrivateKey, "/api/v1")
	if st, err := fileStore.Get(context.Background()); err != nil {
		panic(err)
	} else {
		fmt.Printf("Storage.Provider=%s AccessMode=%s\n", st.Provider(), st.AccessMode())
	}
	stopGC := fileStore.StartExpiredGC(15 * time.Minute)
	bizFileRepo := bizfile.NewRepo(db)
	bizChatRepo := bizchat.NewRepo(db)

	// 5. 对话：SystemPrompt 文件 + ChatModel；Milvus 可选
	promptPath := c.LLM.SystemPromptFile
	if promptPath == "" {
		promptPath = "etc/prompts/system.md"
	}
	promptStore, err := llm.NewPromptStore(promptPath)
	if err != nil {
		panic(err)
	}
	chatSvc, err := llm.NewChatService(context.Background(), c, promptStore)
	if err != nil {
		panic(err)
	}
	chatRAG, err := llm.NewChatRAG(context.Background(), c)
	if err != nil {
		logx.Errorf("init ChatRAG failed (chat CRUD still available): %v", err)
		chatRAG = nil
	}

	return &ServiceContext{
		Config:        c,
		Auth:          authMw.Handle,
		OperLog:       operMw.Handle,
		RateLimit:     rateMw.Handle,
		SessionStore:  store,
		CaptchaStore:  capStore,
		OtpStore:      otpStore,
		ReauthStore:   reauthStore,
		Notifier:      notifier,
		AppConfig:     appCfg,
		PwdCipher:     pwdc,
		DB:            db,
		BizUser:       bizRepo,
		BizFile:       bizFileRepo,
		BizChat:       bizChatRepo,
		Dict:          dictRepo,
		Audit:         auditRepo,
		FileStore:     fileStore,
		ChatService:   chatSvc,
		ChatRAG:       chatRAG,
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
	if s.ChatRAG != nil {
		s.ChatRAG.Close(context.Background())
	}
}
