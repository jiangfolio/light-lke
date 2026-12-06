package session

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/passwd"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ReauthLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewReauthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReauthLogic {
	return &ReauthLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// Reauth 敏感操作前用当前密码签发短期票据。
func (l *ReauthLogic) Reauth(req *types.ReauthReq) (resp *types.ReauthResp, err error) {
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return nil, errorx.New(401, "未登录或登录已失效")
	}
	if req.Password == "" {
		return nil, errorx.New(400, "请输入当前密码")
	}
	plain, err := l.svcCtx.PwdCipher.Decrypt(req.Password)
	if err != nil {
		return nil, errorx.New(400, "密码密文无效")
	}
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, uid)
	if err != nil {
		return nil, errorx.New(404, "用户不存在")
	}
	if !passwd.Match(user.PasswordHash, plain) {
		return nil, errorx.New(400, "密码不正确")
	}
	ticket, err := l.svcCtx.ReauthStore.Issue(l.ctx, idconvert.FormatID(uid))
	if err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "敏感操作二次确认")
	return &types.ReauthResp{ReauthTicket: ticket}, nil
}
