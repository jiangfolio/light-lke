package manage

import (
	rolelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/role"
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	rolemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/role"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type RoleUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleUpdateLogic {
	return &RoleUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RoleUpdateLogic) RoleUpdate(req *types.RoleUpdateReq) error {
	// 1. 校验权限与角色
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemRoleUpdate); err != nil {
		return err
	}
	if req.Id == "" {
		return errorx.New(400, "缺少 id")
	}
	id, _ := idconvert.ParseID(req.Id)
	if id == 0 {
		return errorx.New(400, "缺少 id")
	}
	role, err := l.svcCtx.Repo.Role.FindById(l.ctx, id)
	if err != nil {
		return errorx.New(404, "角色不存在")
	}
	opUID := authctx.UserId(l.ctx)
	if err := privceil.AssertCanMutateRole(l.ctx, l.svcCtx, opUID, role, req.Code); err != nil {
		return err
	}
	op, _ := idconvert.ParseID(opUID)
	statusChanged := false
	if req.Name != "" {
		role.Name = req.Name
	}
	if req.Code != "" {
		role.Code = req.Code
	}
	if req.Remark != "" {
		role.Remark = req.Remark
	}
	if req.Status != "" {
		v, err := convert.ParseStatus(req.Status, role.Status)
		if err != nil {
			return err
		}
		if v != role.Status {
			statusChanged = true
		}
		role.Status = v
	}
	// 2. 数据范围天花板（档位 + Custom 组织 ⊆ 操作者可见）
	opRoles, err := l.svcCtx.Repo.Role.ListEnabledByUserId(l.ctx, op)
	if err != nil {
		return err
	}
	opMax := privceil.MaxDataScopeFromRoles(opRoles)
	opScope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, opUID)
	if err != nil {
		return err
	}
	opOrgId := ""
	if sess, ok := authctx.SessionFrom(l.ctx); ok {
		opOrgId = sess.OrgId
	}
	scopeChanged := false
	if req.DataScope != "" {
		ds, err := rolelogic.ParseDataScope(req.DataScope, role.DataScope)
		if err != nil {
			return err
		}
		if err := privceil.AssertCanGrantDataScope(opScope, opMax, ds); err != nil {
			return err
		}
		if ds != role.DataScope {
			scopeChanged = true
		}
		role.DataScope = ds
	} else if err := privceil.AssertCanGrantDataScope(opScope, opMax, role.DataScope); err != nil {
		// 改组织等字段时，亦不可维护自身无权持有的范围
		return err
	}
	replaceOrgs := req.OrgIds != nil || scopeChanged
	var cappedOrgIds []string
	if req.OrgIds != nil {
		cappedOrgIds, err = batchutil.CapRequestIDs(req.OrgIds)
		if err != nil {
			return err
		}
	}
	role.UpdatedBy = op

	var orgRows []rolemodel.RelRoleOrg
	if replaceOrgs {
		ids := cappedOrgIds
		if role.DataScope != rolemodel.DataScopeCustom {
			ids = nil
		} else {
			if req.OrgIds == nil {
				// 未传 OrgIds：沿用库中已有部门并再检范围
				exist, e := l.svcCtx.Repo.Role.ListOrgIdsByRoleId(l.ctx, role.Id)
				if e != nil {
					return e
				}
				ids = idconvert.FormatIDs(exist)
			}
			if len(ids) == 0 {
				return errorx.New(400, "指定部门范围须选择组织")
			}
			if err := rolelogic.AssertGrantOrgsExist(l.ctx, l.svcCtx, ids); err != nil {
				return err
			}
			if err := privceil.AssertCanGrantScopeOrgs(opScope, opOrgId, ids); err != nil {
				return err
			}
		}
		orgRows, err = rolelogic.BuildRoleOrgRows(role.Id, op, ids)
		if err != nil {
			return err
		}
	} else if role.DataScope == rolemodel.DataScopeCustom {
		exist, e := l.svcCtx.Repo.Role.ListOrgIdsByRoleId(l.ctx, role.Id)
		if e != nil {
			return e
		}
		if err := privceil.AssertCanGrantScopeOrgs(opScope, opOrgId, idconvert.FormatIDs(exist)); err != nil {
			return err
		}
	}

	// 3. 抬档/改 Custom/启用角色前：持有人须全在操作者范围内，防范围外放大
	needHolderCheck := scopeChanged || replaceOrgs || (statusChanged && role.Status == 1)
	if needHolderCheck {
		if err := privceil.AssertRoleHoldersInOperatorScope(l.ctx, l.svcCtx, opUID, role.Id); err != nil {
			return err
		}
	}

	// 4. 短事务落库；范围/状态变更后刷对应用户缓存
	users, err := l.svcCtx.Repo.User.ListUserIdsByRoles(l.ctx, []uint64{role.Id})
	if err != nil {
		return err
	}
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.Role.Save(l.ctx, role); err != nil {
			return err
		}
		if replaceOrgs {
			return tx.Role.ReplaceOrgs(l.ctx, role.Id, orgRows)
		}
		return nil
	}); err != nil {
		return err
	}
	if scopeChanged || replaceOrgs || statusChanged {
		l.svcCtx.RbacGuard.InvalidateUsers(l.ctx, idconvert.FormatIDs(users))
	}
	operlog.SetSummary(l.ctx, "更新角色「"+role.Name+"」")
	return nil
}
