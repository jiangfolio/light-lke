// Code scaffolded by goctl. Safe to edit.
package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	PwdCipher struct {
		PrivateKey string `json:",env=SYSTEM_PWD_PRIVATE_KEY"`
	}
	Mysql struct {
		DataSource string `json:",env=SYSTEM_MYSQL_DATASOURCE"`
	}
	Redis redis.RedisConf
	// TrustProxy 为 true 时才信任 X-Forwarded-For / X-Real-IP。
	TrustProxy bool `json:",optional"`
	// FrontendBaseURL 管理端前端根地址，用于拼密码重置邮件链接。
	FrontendBaseURL string `json:",optional,env=SYSTEM_FRONTEND_BASE_URL"`
	// Storage 仅保留本地调试开关；运营项与密钥见 sys_config。
	Storage struct {
		AllowInsecurePublicURL bool `json:",optional"`
	} `json:",optional"`
	// Mail 邮件通道；Host 空则回退为仅打日志（本地/E2E）。
	Mail struct {
		Host     string `json:",optional,env=SYSTEM_MAIL_HOST"`
		Port     int    `json:",default=465"`
		Username string `json:",optional,env=SYSTEM_MAIL_USERNAME"`
		Password string `json:",optional,env=SYSTEM_MAIL_PASSWORD"`
		From     string `json:",optional,env=SYSTEM_MAIL_FROM"`
	} `json:",optional"`
	// Embedding 向量模型（知识库索引）；与 portal 同形。
	Embedding struct {
		BaseURL   string `json:",optional,env=SYSTEM_EMBEDDING_BASE_URL"`
		APIKey    string `json:",optional,env=SYSTEM_EMBEDDING_API_KEY"`
		Model     string `json:",optional,env=SYSTEM_EMBEDDING_MODEL"`
		Dimension int    `json:",default=1024"`
	} `json:",optional"`
	// Milvus 向量库（知识库）。
	Milvus struct {
		Address    string `json:",optional,env=SYSTEM_MILVUS_ADDRESS"`
		Username   string `json:",optional,env=SYSTEM_MILVUS_USERNAME"`
		Password   string `json:",optional,env=SYSTEM_MILVUS_PASSWORD"`
		DBName     string `json:",optional"`
		Collection string `json:",optional"`
		TopK       int    `json:",default=5"`
	} `json:",optional"`
	// Swagger 本地调试可开；生产务必保持 false（可用 SYSTEM_SWAGGER_ENABLED 覆盖）。
	Swagger struct {
		Enabled bool `json:",default=false,env=SYSTEM_SWAGGER_ENABLED"`
	} `json:",optional"`
}
