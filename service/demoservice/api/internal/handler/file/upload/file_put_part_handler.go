package upload

import (
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/service/demoservice/api/internal/logic/file/upload"
	"github.com/jiangbyte/light-gozero/service/demoservice/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type localURLVerifier interface {
	VerifySignedRequest(method, path string, query url.Values, now time.Time) error
}

// FilePutPartHandler 签名直传分片（local）；s3 不会打到本接口。
func FilePutPartHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if v, ok := svcCtx.FileStore.(localURLVerifier); ok {
			if err := v.VerifySignedRequest(r.Method, r.URL.Path, r.URL.Query(), time.Now()); err != nil {
				httpx.ErrorCtx(r.Context(), w, errorx.New(403, "签名无效或已过期"))
				return
			}
		} else if !svcCtx.FileStore.Capabilities().ServerPutPart {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "当前存储不支持服务端收流分片"))
			return
		}

		q := r.URL.Query()
		key := q.Get("key")
		uploadID := q.Get("upload_id")
		partNumber, err := convert.IntFromString(q.Get("part_number"))
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "part_number 无效"))
			return
		}
		chunkSHA256 := r.Header.Get("X-Chunk-SHA256")
		if chunkSHA256 == "" {
			chunkSHA256 = q.Get("chunk_sha256")
		}
		size := r.ContentLength
		if size < 0 {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "必须提供 Content-Length"))
			return
		}

		body := io.LimitReader(r.Body, size+1)
		l := upload.NewFilePutPartLogic(r.Context(), svcCtx)
		resp, err := l.FilePutPart(key, uploadID, partNumber, size, chunkSHA256, body)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if resp != nil && resp.Sha256 != "" {
			w.Header().Set("ETag", `"`+resp.Sha256+`"`)
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
