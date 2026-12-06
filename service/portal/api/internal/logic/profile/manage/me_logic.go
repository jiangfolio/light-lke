package manage

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
)

type MeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MeLogic {
	return &MeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// Me 返回当前登录门户用户基本信息。
func (l *MeLogic) Me() (resp *types.MeResp, err error) {
	// 1. 从上下文取当前用户 ID 并解析
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if uid == 0 {
		return nil, errorx.New(401, "未登录或登录已失效")
	}
	// 2. 查询用户并组装响应
	user, err := l.svcCtx.BizUser.FindById(l.ctx, uid)
	if err != nil {
		return nil, errorx.New(404, "用户不存在")
	}
	return &types.MeResp{
		Id:        idconvert.FormatID(user.Id),
		Username:  user.Username,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Email:     convert.DerefString(user.Email),
		Status:    convert.Int64ToString(user.Status),
		CreatedAt: convert.TimeToString(user.CreatedAt),
		UpdatedAt: convert.TimeToString(user.UpdatedAt),
	}, nil
}
