package storage

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jiangbyte/light-gozero/common/errorx"
)

const maxOriginalRunes = 200

var unsafeNameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// SanitizeOriginalName 清洗原始文件名，仅保留 key 白名单字符；扩展名单独保留，避免中文 basename 被 Trim 掉点号后变成无扩展名。
func SanitizeOriginalName(name string) (string, error) {
	// 1. 取 basename 并校验空/过长
	name = strings.TrimSpace(path.Base(name))
	if name == "" || name == "." || name == ".." {
		return "", errorx.New(400, "原始文件名无效")
	}
	if utf8.RuneCountInString(name) > maxOriginalRunes {
		return "", errorx.New(400, "原始文件名过长")
	}
	// 2. 拆扩展名；basename 非法字符替换后再 Trim，扩展名只保留 .[0-9a-z]+
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	safeBase := unsafeNameChars.ReplaceAllString(base, "_")
	safeBase = strings.Trim(safeBase, "._-")
	if safeBase == "" {
		safeBase = "file"
	}
	safeExt := sanitizeFileExt(ext)
	return safeBase + safeExt, nil
}

// sanitizeFileExt 规范化扩展名；非法则丢弃。
func sanitizeFileExt(ext string) string {
	if ext == "" {
		return ""
	}
	e := strings.ToLower(ext)
	if e[0] != '.' || len(e) < 2 {
		return ""
	}
	for _, r := range e[1:] {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return ""
		}
	}
	return e
}

// BuildObjectKey 生成服务端 object_key：{prefix}/{userId}/{yyyy}/{rand}_{safeName}。
func BuildObjectKey(prefix string, userID uint64, originalName string) (string, error) {
	safe, err := SanitizeOriginalName(originalName)
	if err != nil {
		return "", err
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", errorx.New(500, "生成对象键失败")
	}
	key := fmt.Sprintf("%s/%d/%s/%s_%s", prefix, userID, time.Now().UTC().Format("2006"), hex.EncodeToString(b[:]), safe)
	return NormalizeKey(key)
}

// AssemblePublicURL AccessMode=public 时取稳定公开 URL；否则返回空串。
func AssemblePublicURL(store Store, objectKey string) string {
	if store == nil || store.AccessMode() != AccessPublic {
		return ""
	}
	u, err := store.PublicURL(objectKey)
	if err != nil {
		return ""
	}
	return u
}

// ExpireAtUTC 按秒数计算 UTC 过期时间；sec≤0 时用 fallbackSec。
func ExpireAtUTC(sec, fallbackSec int) time.Time {
	if sec <= 0 {
		sec = fallbackSec
	}
	if sec <= 0 {
		sec = 86400
	}
	return time.Now().UTC().Add(time.Duration(sec) * time.Second)
}
