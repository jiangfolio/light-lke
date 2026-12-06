package storage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	queryExp = "exp"
	querySig = "sig"
)

// SignLocalURL 为 method+path+query 生成 HMAC-SHA256 签名（hex），写入 query[sig]。
// query 中已有的 sig 会被覆盖；返回带签名的相对 URL：path?query。
func SignLocalURL(secret, method, path string, query url.Values, expireAt time.Time) (string, error) {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return "", fmt.Errorf("%w: empty sign secret", ErrInvalidConfig)
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" {
		return "", fmt.Errorf("%w: empty method", ErrInvalidConfig)
	}
	q := cloneValues(query)
	q.Del(querySig)
	q.Set(queryExp, strconv.FormatInt(expireAt.UTC().Unix(), 10))
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonicalLocalURL(method, path, q)))
	q.Set(querySig, hex.EncodeToString(mac.Sum(nil)))
	return path + "?" + q.Encode(), nil
}

// VerifyLocalURL 校验 request 的 method/path/query 签名与未过期。
func VerifyLocalURL(secret, method, path string, query url.Values, now time.Time) error {
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return ErrNotSupported
	}
	sig := strings.TrimSpace(query.Get(querySig))
	if sig == "" {
		return fmt.Errorf("%w: missing sig", ErrNotSupported)
	}
	expRaw := strings.TrimSpace(query.Get(queryExp))
	expUnix, err := strconv.ParseInt(expRaw, 10, 64)
	if err != nil || expUnix <= 0 {
		return fmt.Errorf("%w: invalid exp", ErrNotSupported)
	}
	if now.UTC().Unix() > expUnix {
		return fmt.Errorf("%w: expired", ErrNotSupported)
	}
	q := cloneValues(query)
	q.Del(querySig)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonicalLocalURL(strings.ToUpper(method), path, q)))
	want := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(strings.ToLower(sig)), []byte(strings.ToLower(want))) {
		return fmt.Errorf("%w: bad sig", ErrNotSupported)
	}
	return nil
}

func canonicalLocalURL(method, path string, query url.Values) string {
	keys := make([]string, 0, len(query))
	for k := range query {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(method)
	b.WriteByte('\n')
	b.WriteString(path)
	b.WriteByte('\n')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('&')
		}
		vals := append([]string(nil), query[k]...)
		sort.Strings(vals)
		for j, v := range vals {
			if j > 0 {
				b.WriteByte('&')
			}
			b.WriteString(url.QueryEscape(k))
			b.WriteByte('=')
			b.WriteString(url.QueryEscape(v))
		}
	}
	return b.String()
}

func cloneValues(in url.Values) url.Values {
	out := make(url.Values, len(in))
	for k, vs := range in {
		out[k] = append([]string(nil), vs...)
	}
	return out
}

// JoinAPIPrefix 规范化 API 前缀并拼接子路径。
func JoinAPIPrefix(prefix, sub string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" {
		prefix = "/api/v1"
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	prefix = strings.TrimRight(prefix, "/")
	if !strings.HasPrefix(sub, "/") {
		sub = "/" + sub
	}
	return prefix + sub
}
