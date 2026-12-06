package upload

import (
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	filelogic "github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/file/upload"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type localURLVerifier interface {
	VerifySignedRequest(method, path string, query url.Values, now time.Time) error
}

// FilePutPartHandler 签名直传分片：无 Auth。
func FilePutPartHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		store, err := svcCtx.FileStore.Get(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "存储不可用"))
			return
		}
		v, ok := store.(localURLVerifier)
		if !ok {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "当前存储不支持签名直传"))
			return
		}
		if err := v.VerifySignedRequest(r.Method, r.URL.Path, r.URL.Query(), time.Now()); err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(403, "签名无效或已过期"))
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
		if sz := q.Get("size"); sz != "" {
			want, e := convert.Int64FromString(sz)
			if e != nil || want != size {
				httpx.ErrorCtx(r.Context(), w, errorx.New(400, "Content-Length 与签名 size 不一致"))
				return
			}
		}

		body := io.LimitReader(r.Body, size+1)
		l := filelogic.NewFilePutPartLogic(r.Context(), svcCtx)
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
