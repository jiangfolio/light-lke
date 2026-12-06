package config

import (
	"strings"

	"github.com/jiangbyte/light-gozero/common/appcfg"
)

// 只读接口脱敏的密钥类配置键。
var secretConfigKeys = map[string]struct{}{
	appcfg.KeyStorageS3AccessKey: {},
	appcfg.KeyStorageS3SecretKey: {},
}

// IsSecretConfigKey 是否密钥类配置（读脱敏、写空=保持）。
func IsSecretConfigKey(key string) bool {
	_, ok := secretConfigKeys[strings.TrimSpace(key)]
	return ok
}

// NeedsStorageSecurityReauth 变更存储安全相关键时须二次确认。
func NeedsStorageSecurityReauth(keys []string) bool {
	for _, key := range keys {
		switch key {
		case appcfg.KeyStorageAccessMode, appcfg.KeyStorageAllowedExtensions, appcfg.KeyStoragePublicBaseURL:
			return true
		}
	}
	return false
}
