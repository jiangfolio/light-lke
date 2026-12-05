package login

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/audit/login"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// AuditLoginExportHandler 流式输出 CSV（非 JSON 包络）。
func AuditLoginExportHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AuditLoginExportReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := login.NewAuditLoginExportLogic(r.Context(), svcCtx)
		sw := &statusWriter{ResponseWriter: w}
		filename, err := l.AuditLoginExport(&req, sw)
		if err != nil {
			if !sw.wrote {
				httpx.ErrorCtx(r.Context(), w, err)
			}
			return
		}
		if !sw.wrote {
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(filename)))
			w.WriteHeader(http.StatusOK)
		}
	}
}

type statusWriter struct {
	http.ResponseWriter
	wrote bool
}

func (s *statusWriter) Write(p []byte) (int, error) {
	if !s.wrote {
		s.Header().Set("Content-Type", "text/csv; charset=utf-8")
		s.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape("login_audit.csv")))
		s.wrote = true
	}
	return s.ResponseWriter.Write(p)
}
