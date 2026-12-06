package download

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

type localURLVerifier interface {
	VerifySignedRequest(method, path string, query url.Values, now time.Time) error
}

// FileDownloadHandler 签名直链下载（无 Auth）；校验 HMAC 后流式输出。
func FileDownloadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		store, err := svcCtx.FileStore.Get(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "存储不可用"))
			return
		}
		v, ok := store.(localURLVerifier)
		if !ok {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "当前存储不支持签名下载"))
			return
		}
		if err := v.VerifySignedRequest(r.Method, r.URL.Path, r.URL.Query(), time.Now()); err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "签名无效或已过期"))
			return
		}

		raw := strings.TrimSpace(r.URL.Query().Get("key"))
		if raw == "" {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 不能为空"))
			return
		}
		key, err := storage.NormalizeKey(raw)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 无效"))
			return
		}

		// 元数据须已登记（sys 或 biz）
		if _, sErr := svcCtx.Repo.SysFile.FindByObjectKey(r.Context(), key); sErr != nil {
			if !errors.Is(sErr, gorm.ErrRecordNotFound) {
				httpx.ErrorCtx(r.Context(), w, sErr)
				return
			}
			if _, bErr := svcCtx.Repo.BizFile.FindByObjectKey(r.Context(), key); bErr != nil {
				if errors.Is(bErr, gorm.ErrRecordNotFound) {
					httpx.ErrorCtx(r.Context(), w, errorx.New(404, "文件不存在"))
					return
				}
				httpx.ErrorCtx(r.Context(), w, bErr)
				return
			}
		}

		rc, info, err := store.Open(r.Context(), key)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, storage.MapError(err))
			return
		}
		defer func() { _ = rc.Close() }()

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Disposition", "attachment")
		if info.Size > 0 {
			w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
		}
		if info.Integrity.MerkleSHA256 != "" {
			w.Header().Set("X-Content-Merkle-SHA256", info.Integrity.MerkleSHA256)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = io.Copy(w, rc)
	}
}
