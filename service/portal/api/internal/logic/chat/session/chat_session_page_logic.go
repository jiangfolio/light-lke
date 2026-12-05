package session

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChatSessionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatSessionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatSessionPageLogic {
	return &ChatSessionPageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ChatSessionPage 分页列出当前用户会话。
func (l *ChatSessionPageLogic) ChatSessionPage(req *types.ChatSessionPageReq) (resp *types.ChatSessionPageResp, err error) {
	// 1. 鉴权与分页参数
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return nil, errorx.New(401, "未登录或登录已失效")
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	// 2. 查库并组装
	rows, total, err := l.svcCtx.BizChat.PageSessions(l.ctx, uid, pageutil.Offset(page, pageSize), pageSize)
	if err != nil {
		l.Errorf("page chat sessions: %v", err)
		return nil, errorx.New(500, "查询会话失败")
	}
	items := make([]types.ChatSessionItem, 0, len(rows))
	for _, row := range rows {
		title := row.Title
		if title == "" {
			title = "新对话"
		}
		items = append(items, types.ChatSessionItem{
			Id:        idconvert.FormatID(row.Id),
			Title:     title,
			CreatedAt: convert.TimeToString(row.CreatedAt),
			UpdatedAt: convert.TimeToString(row.UpdatedAt),
		})
	}
	return &types.ChatSessionPageResp{
		Items:    items,
		Page:     convert.IntToString(page),
		PageSize: convert.IntToString(pageSize),
		Total:    convert.Int64ToString(total),
	}, nil
}
