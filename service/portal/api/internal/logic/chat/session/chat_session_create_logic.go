package session

import (
	"context"
	"unicode/utf8"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	bizchat "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/chat"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ChatSessionCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewChatSessionCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ChatSessionCreateLogic {
	return &ChatSessionCreateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ChatSessionCreate 为当前用户创建空会话。
func (l *ChatSessionCreateLogic) ChatSessionCreate() (resp *types.ChatSessionCreateResp, err error) {
	// 1. 解析登录用户
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return nil, errorx.New(401, "未登录或登录已失效")
	}
	// 2. 写入空标题会话
	row := &bizchat.ChatSession{
		UserId: uid,
		Title:  "",
		Status: bizchat.SessionStatusActive,
	}
	if err := l.svcCtx.BizChat.CreateSession(l.ctx, row); err != nil {
		l.Errorf("create chat session: %v", err)
		return nil, errorx.New(500, "创建会话失败")
	}
	return &types.ChatSessionCreateResp{
		Id:    idconvert.FormatID(row.Id),
		Title: row.Title,
	}, nil
}

// TruncateTitle 从文本生成会话标题。
func TruncateTitle(s string, maxRunes int) string {
	s = trimSpaceRunes(s)
	if s == "" {
		return "新对话"
	}
	if maxRunes <= 0 {
		maxRunes = 40
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes]) + "…"
}

func trimSpaceRunes(s string) string {
	start, end := 0, len(s)
	for start < end {
		r, size := utf8.DecodeRuneInString(s[start:])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		start += size
	}
	for end > start {
		r, size := utf8.DecodeLastRuneInString(s[:end])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		end -= size
	}
	return s[start:end]
}
