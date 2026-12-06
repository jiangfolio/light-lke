package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	PwdCipher struct {
		PrivateKey string `json:",env=PORTAL_PWD_PRIVATE_KEY"`
	}
	Mysql struct {
		DataSource string `json:",env=PORTAL_MYSQL_DATASOURCE"`
	}
	Redis      redis.RedisConf
	TrustProxy bool `json:",optional"`
	// FrontendBaseURL 门户前端根地址，用于拼密码重置邮件链接。
	FrontendBaseURL string `json:",optional,env=PORTAL_FRONTEND_BASE_URL"`
	// Storage 仅保留本地调试开关；运营项与密钥见 sys_config。
	Storage struct {
		AllowInsecurePublicURL bool `json:",optional"`
	} `json:",optional"`
	Mail struct {
		Host     string `json:",optional,env=PORTAL_MAIL_HOST"`
		Port     int    `json:",default=465"`
		Username string `json:",optional,env=PORTAL_MAIL_USERNAME"`
		Password string `json:",optional,env=PORTAL_MAIL_PASSWORD"`
		From     string `json:",optional,env=PORTAL_MAIL_FROM"`
	} `json:",optional"`
	// LLM OpenAI 兼容对话模型；SystemPrompt 正文见 SystemPromptFile。
	LLM struct {
		BaseURL               string `json:",optional,env=PORTAL_LLM_BASE_URL"`
		APIKey                string `json:",optional,env=PORTAL_LLM_API_KEY"`
		Model                 string `json:",optional,env=PORTAL_LLM_MODEL"`
		SystemPromptFile      string `json:",optional"`
		TimeoutSeconds        int    `json:",default=120"`
		HistoryLimit          int    `json:",default=20"`
		MaxAttachments        int    `json:",default=6"`
		MaxAttachmentBytes    int64  `json:",default=10485760"`
		AllowedAttachmentExts string `json:",optional"`
		VisionEnabled         bool   `json:",optional"`
	} `json:",optional"`
	// Embedding 向量模型；BaseURL/APIKey 为空时回落 LLM。
	Embedding struct {
		BaseURL   string `json:",optional,env=PORTAL_EMBEDDING_BASE_URL"`
		APIKey    string `json:",optional,env=PORTAL_EMBEDDING_API_KEY"`
		Model     string `json:",optional,env=PORTAL_EMBEDDING_MODEL"`
		Dimension int    `json:",default=1024"`
	} `json:",optional"`
	// Milvus 向量库（RAG）。
	Milvus struct {
		Address    string `json:",optional,env=PORTAL_MILVUS_ADDRESS"`
		Username   string `json:",optional,env=PORTAL_MILVUS_USERNAME"`
		Password   string `json:",optional,env=PORTAL_MILVUS_PASSWORD"`
		DBName     string `json:",optional"`
		Collection string `json:",optional"`
		TopK       int    `json:",default=5"`
	} `json:",optional"`
	// Swagger 本地调试可开；生产务必保持 false（可用 PORTAL_SWAGGER_ENABLED 覆盖）。
	Swagger struct {
		Enabled bool `json:",default=false,env=PORTAL_SWAGGER_ENABLED"`
	} `json:",optional"`
}
