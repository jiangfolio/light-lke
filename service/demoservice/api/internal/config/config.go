// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package config

import (
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Storage storage.Config
	// Swagger 本地调试可开；生产务必保持 false（可用 DEMOSERVICE_SWAGGER_ENABLED 覆盖）。
	Swagger struct {
		Enabled bool `json:",default=false,env=DEMOSERVICE_SWAGGER_ENABLED"`
	} `json:",optional"`
}
