package session

import (
	"context"
	"unicode/utf8"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ChatSessionRenameLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatSessionRenameLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatSessionRenameLogic {
	return &ChatSessionRenameLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ChatSessionRename 重命名当前用户的会话。
func (l *ChatSessionRenameLogic) ChatSessionRename(req *types.ChatSessionRenameReq) error {
	// 1. 校验登录与入参
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return errorx.New(401, "未登录或登录已失效")
	}
	sid, err := idconvert.ParseID(req.Id)
	if err != nil || sid == 0 {
		return errorx.New(400, "会话 ID 无效")
	}
	title := trimSpaceRunes(req.Title)
	if title == "" {
		return errorx.New(400, "标题不能为空")
	}
	if utf8.RuneCountInString(title) > 64 {
		return errorx.New(400, "标题过长")
	}
	// 2. 更新（带归属条件）
	if err := l.svcCtx.BizChat.UpdateSessionTitle(l.ctx, sid, uid, title); err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "会话不存在")
		}
		l.Errorf("rename chat session: %v", err)
		return errorx.New(500, "重命名失败")
	}
	return nil
}
