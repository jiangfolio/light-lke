package org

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
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type OrgUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOrgUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OrgUpdateLogic {
	return &OrgUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *OrgUpdateLogic) OrgUpdate(req *types.OrgUpdateReq) error {
	// 1. 权限、目标组织与数据范围
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemOrgUpdate); err != nil {
		return err
	}
	if req.Id == "" {
		return errorx.New(400, "缺少 id")
	}
	id, _ := idconvert.ParseID(req.Id)
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if id == 0 {
		return errorx.New(400, "缺少 id")
	}
	org, err := l.svcCtx.Repo.Org.FindById(l.ctx, id)
	if err != nil {
		return errorx.New(404, "组织不存在")
	}
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
	if err != nil {
		return err
	}
	sess, _ := authctx.SessionFrom(l.ctx)
	if err := datascope.AllowOrg(scope, sess.OrgId, idconvert.FormatID(org.Id)); err != nil {
		return err
	}

	// 2. 合并上级：非全局禁止摘根；新父须在范围内且不成环
	oldParentId := org.ParentId
	parentChanged := false
	if req.ParentId != "" {
		if req.ParentId == req.Id {
			return errorx.New(400, "上级不能是自身")
		}
		parentId, err := idconvert.ParseID(req.ParentId)
		if err != nil {
			return errorx.New(400, "上级组织ID无效")
		}
		if parentId == 0 {
			if scope == nil || !scope.All {
				return errorx.New(403, "无数据权限")
			}
		} else {
			if _, err := l.svcCtx.Repo.Org.FindById(l.ctx, parentId); err != nil {
				return errorx.New(400, "上级组织不存在")
			}
			if err := datascope.AllowOrg(scope, sess.OrgId, req.ParentId); err != nil {
				return err
			}
			desc, err := l.svcCtx.Repo.Org.ListDescendantIds(l.ctx, []uint64{org.Id})
			if err != nil {
				return err
			}
			for _, d := range desc {
				if d == parentId {
					return errorx.New(400, "上级不能是自身的下级组织")
				}
			}
		}
		if parentId != org.ParentId {
			parentChanged = true
		}
		org.ParentId = parentId
	}
	if req.Name != "" {
		org.Name = req.Name
	}
	if req.Code != "" {
		org.Code = req.Code
	}
	if req.Sort != "" {
		v, err := convert.ParseSort(req.Sort, org.Sort)
		if err != nil {
			return err
		}
		org.Sort = v
	}
	if req.Status != "" {
		v, err := convert.ParseStatus(req.Status, org.Status)
		if err != nil {
			return err
		}
		org.Status = v
	}
	org.UpdatedBy = op

	// 3. 落库；改挂后刷相关用户 scope 缓存（子树 + 旧/新父祖先）
	if err := l.svcCtx.Repo.Org.Save(l.ctx, org); err != nil {
		return err
	}
	if parentChanged {
		if err := l.invalidateScopeAroundReparent(org.Id, oldParentId, org.ParentId); err != nil {
			return err
		}
	}
	operlog.SetSummary(l.ctx, "更新组织「"+org.Name+"」")
	return nil
}

// invalidateScopeAroundReparent 组织改挂影响 DeptAndBelow 闭包，批量清相关用户 scope。
func (l *OrgUpdateLogic) invalidateScopeAroundReparent(orgId, oldParentId, newParentId uint64) error {
	// 1. 收集子树（含自身）与旧/新父祖先链
	orgIds := []uint64{orgId}
	desc, err := l.svcCtx.Repo.Org.ListDescendantIds(l.ctx, []uint64{orgId})
	if err != nil {
		return err
	}
	orgIds = append(orgIds, desc...)
	if oldParentId != 0 {
		anc, err := l.svcCtx.Repo.Org.ListAncestorIds(l.ctx, oldParentId)
		if err != nil {
			return err
		}
		orgIds = append(orgIds, oldParentId)
		orgIds = append(orgIds, anc...)
	}
	if newParentId != 0 {
		anc, err := l.svcCtx.Repo.Org.ListAncestorIds(l.ctx, newParentId)
		if err != nil {
			return err
		}
		orgIds = append(orgIds, newParentId)
		orgIds = append(orgIds, anc...)
	}
	orgIds = batchutil.UniqueUint64s(orgIds)

	// 2. 反查用户并刷缓存
	userIds, err := l.svcCtx.Repo.User.ListUserIdsByOrgIds(l.ctx, orgIds)
	if err != nil {
		return err
	}
	l.svcCtx.RbacGuard.InvalidateUsers(l.ctx, idconvert.FormatIDs(userIds))
	return nil
}
