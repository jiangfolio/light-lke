package download

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/demoservice/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type localURLVerifier interface {
	VerifySignedRequest(method, path string, query url.Values, now time.Time) error
}

// FileDownloadHandler private+local 需签名；其它模式 demo 仍可直开（兼容旧脚本）。
func FileDownloadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		store := svcCtx.FileStore
		if store.Capabilities().PresignGet {
			if v, ok := store.(localURLVerifier); ok {
				if err := v.VerifySignedRequest(r.Method, r.URL.Path, r.URL.Query(), time.Now()); err != nil {
					httpx.ErrorCtx(r.Context(), w, errorx.New(403, "签名无效或已过期"))
					return
				}
			}
		}
		key := r.URL.Query().Get("key")
		if key == "" {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "key 不能为空"))
			return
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
