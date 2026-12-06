package manage

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	usermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type UserDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDetailLogic {
	return &UserDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserDetailLogic) UserDetail(req *types.UserDetailReq) (resp *types.UserItem, err error) {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserDetail); err != nil {
		return nil, err
	}
	id, _ := idconvert.ParseID(req.Id)
	if id == 0 {
		return nil, errorx.New(400, "缺少 id")
	}
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, id)
	if err != nil {
		return nil, errorx.New(404, "用户不存在")
	}
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return nil, err
	}
	if err := datascope.AllowUser(scope, uid, idconvert.FormatID(user.Id), idconvert.FormatID(user.OrgId)); err != nil {
		return nil, err
	}
	roleIds, err := l.svcCtx.Repo.User.ListRoleIdsByUserId(l.ctx, user.Id)
	if err != nil {
		return nil, err
	}
	return toUserItem(user, roleIds), nil
}

func toUserItem(u *usermodel.SysUser, roleIds []uint64) *types.UserItem {
	lockedUntil := ""
	if u.LockedUntil != nil {
		lockedUntil = convert.TimeToString(*u.LockedUntil)
	}
	return &types.UserItem{
		Id: idconvert.FormatID(u.Id), OrgId: idconvert.FormatID(u.OrgId), Username: u.Username, Nickname: u.Nickname,
		Avatar: u.Avatar, Status: convert.Int64ToString(u.Status), FailCount: convert.Int64ToString(u.FailCount),
		LockedUntil: lockedUntil, RoleIds: idconvert.FormatIDs(roleIds),
		CreatedBy: idconvert.FormatID(u.CreatedBy), UpdatedBy: idconvert.FormatID(u.UpdatedBy),
		CreatedAt: convert.TimeToString(u.CreatedAt), UpdatedAt: convert.TimeToString(u.UpdatedAt),
	}
}
