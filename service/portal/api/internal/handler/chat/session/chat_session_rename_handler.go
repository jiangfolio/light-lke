// Code scaffolded by goctl. Safe to edit.
// goctl 1.11.0

package session

import (
	"net/http"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/chat/session"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ChatSessionRenameHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ChatSessionRenameReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := session.NewChatSessionRenameLogic(r.Context(), svcCtx)
		err := l.ChatSessionRename(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.Ok(w)
		}
	}
}
