package manage

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type UserDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserDeleteLogic {
	return &UserDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserDeleteLogic) UserDelete(req *types.IdsReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemUserDelete); err != nil {
		return err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqmeta.ReauthTicket(l.ctx)); err != nil {
		return err
	}
	ids, err := batchutil.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	idInts, err := idconvert.ParseIDs(ids)
	if err != nil {
		return errorx.New(400, "id 格式错误")
	}
	if len(idInts) == 0 {
		return errorx.New(400, "缺少 ids")
	}
	// 1. 批量加载并校验数据范围
	users, err := l.svcCtx.Repo.User.ListByIds(l.ctx, idInts)
	if err != nil {
		return err
	}
	if len(users) != len(idInts) {
		return errorx.New(404, "用户不存在")
	}
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return err
	}
	// 1.1 数据范围逐条校验（纯内存）；权限天花板批量 IN，禁止循环查库
	targetIDs := make([]uint64, 0, len(users))
	for i := range users {
		if err := datascope.AllowUser(scope, uid, idconvert.FormatID(users[i].Id), idconvert.FormatID(users[i].OrgId)); err != nil {
			return err
		}
		targetIDs = append(targetIDs, users[i].Id)
	}
	if err := privceil.AssertCanMutateUsers(l.ctx, l.svcCtx, uid, targetIDs, false); err != nil {
		return err
	}
	// 2. 短事务：清关联、密码历史后删用户
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.User.DeleteRelationsByUserIds(l.ctx, idInts); err != nil {
			return err
		}
		if err := tx.User.DeletePasswordHistoryByUserIds(l.ctx, idInts); err != nil {
			return err
		}
		return tx.User.Delete(l.ctx, idInts)
	}); err != nil {
		return err
	}
	l.svcCtx.RbacGuard.InvalidateUsers(l.ctx, idconvert.FormatIDs(idInts))
	for _, id := range idInts {
		_ = l.svcCtx.SessionStore.DeleteAllByUser(l.ctx, idconvert.FormatID(id))
	}
	operlog.SetSummary(l.ctx, "删除用户 "+convert.Int64ToString(int64(len(idInts)))+" 个")
	return nil
}
