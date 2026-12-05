package profile

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
)

type ProfileUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProfileUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileUpdateLogic {
	return &ProfileUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ProfileUpdate 仅更新当前登录用户昵称（与头像接口分离）。
func (l *ProfileUpdateLogic) ProfileUpdate(req *types.ProfileUpdateReq) error {
	// 1. 解析当前登录用户
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return errorx.New(401, "未登录")
	}

	// 2. 校验昵称：去空白后非空且不超过 64 字符
	nickname := strings.TrimSpace(req.Nickname)
	if nickname == "" {
		return errorx.New(400, "昵称不能为空")
	}
	if utf8.RuneCountInString(nickname) > 64 {
		return errorx.New(400, "昵称长度不能超过 64")
	}

	// 3. 列级更新昵称，避免全行 Save 回滚密码
	user, err := l.svcCtx.BizUser.FindById(l.ctx, uid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.New(404, "用户不存在")
		}
		return err
	}
	if user.Nickname == nickname {
		return nil
	}
	return l.svcCtx.BizUser.UpdateNickname(l.ctx, uid, uid, nickname)
}
