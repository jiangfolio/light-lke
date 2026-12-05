package session

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ChatSessionDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatSessionDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatSessionDeleteLogic {
	return &ChatSessionDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ChatSessionDelete 软删会话，并尽力清理 Milvus 向量。
func (l *ChatSessionDeleteLogic) ChatSessionDelete(req *types.ChatSessionDeleteReq) error {
	// 1. 校验登录与会话 ID
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return errorx.New(401, "未登录或登录已失效")
	}
	sid, err := idconvert.ParseID(req.Id)
	if err != nil || sid == 0 {
		return errorx.New(400, "会话 ID 无效")
	}
	// 2. 软删 MySQL
	if err := l.svcCtx.BizChat.SoftDeleteSession(l.ctx, sid, uid); err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "会话不存在")
		}
		l.Errorf("delete chat session: %v", err)
		return errorx.New(500, "删除会话失败")
	}
	// 3. 尽力删除向量点（失败只记日志）
	if l.svcCtx.ChatRAG != nil {
		if err := l.svcCtx.ChatRAG.DeleteBySession(l.ctx, uid, sid); err != nil {
			l.Errorf("delete milvus session chunks session=%d: %v", sid, err)
		}
	}
	return nil
}
