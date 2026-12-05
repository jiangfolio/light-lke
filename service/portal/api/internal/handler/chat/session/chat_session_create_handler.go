// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package session

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/chat/session"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ChatSessionCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := session.NewChatSessionCreateLogic(r.Context(), svcCtx)
		resp, err := l.ChatSessionCreate()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
