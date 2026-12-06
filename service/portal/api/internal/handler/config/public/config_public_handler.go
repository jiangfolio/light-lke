// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package public

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/config/public"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ConfigPublicHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := public.NewConfigPublicLogic(r.Context(), svcCtx)
		resp, err := l.ConfigPublic()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
