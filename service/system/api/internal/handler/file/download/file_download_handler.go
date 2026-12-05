package download

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/storage"
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
	"gorm.io/gorm"
)

// FileDownloadHandler 鉴权后流式下载；须具备下载权限且 key 在元数据中存在。
func FileDownloadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. 权限与规范化 key
		if err := svcCtx.RbacGuard.Require(r.Context(), authctx.UserId(r.Context()), perm.SystemFileDownloadURL); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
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

		// 2. 仅允许下载已登记元数据的对象；sys 校验属主/全局，biz 仅依赖入口文件权限
		if meta, sErr := svcCtx.Repo.SysFile.FindByObjectKey(r.Context(), key); sErr == nil {
			if err := filelogic.AssertCanAccessSysFile(r.Context(), svcCtx, meta.CreatedBy); err != nil {
				httpx.ErrorCtx(r.Context(), w, err)
				return
			}
		} else if !errors.Is(sErr, gorm.ErrRecordNotFound) {
			httpx.ErrorCtx(r.Context(), w, sErr)
			return
		} else {
			_, bErr := svcCtx.Repo.BizFile.FindByObjectKey(r.Context(), key)
			if bErr != nil {
				if errors.Is(bErr, gorm.ErrRecordNotFound) {
					httpx.ErrorCtx(r.Context(), w, errorx.New(404, "文件不存在"))
					return
				}
				httpx.ErrorCtx(r.Context(), w, bErr)
				return
			}
		}

		// 3. Open 流式写出（强制 attachment，防浏览器执行）
		store, err := svcCtx.FileStore.Get(r.Context())
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "存储不可用"))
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
