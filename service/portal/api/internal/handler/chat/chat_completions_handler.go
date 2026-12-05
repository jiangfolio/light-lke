package chat

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/jiangbyte/light-gozero/service/portal/api/internal/logic/chat"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
)

// ChatCompletionsHandler SSE 流式对话。
func ChatCompletionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		var req chat.CompletionsReq
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		l := chat.NewChatCompletionsLogic(r.Context(), svcCtx)
		l.StreamCompletions(w, &req)
	}
}
