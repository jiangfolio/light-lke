package manage

import (
	rolelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/role"
	"context"
	"errors"
	"strings"

	"github.com/go-sql-driver/mysql"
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

type RoleCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRoleCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RoleCreateLogic {
	return &RoleCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RoleCreateLogic) RoleCreate(req *types.RoleCreateReq) (resp *types.IdResp, err error) {
	// 1. 校验权限与入参
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemRoleCreate); err != nil {
		return nil, err
	}
	if req.Name == "" || req.Code == "" {
		return nil, errorx.New(400, "名称和编码不能为空")
	}
	status, err := convert.ParseStatus(req.Status, 1)
	if err != nil {
		return nil, err
	}
	dataScope, err := rolelogic.ParseDataScope(req.DataScope, rolemodel.DataScopeDept)
	if err != nil {
		return nil, err
	}
	opUID := authctx.UserId(l.ctx)
	opID, _ := idconvert.ParseID(opUID)
	// 2. 数据范围天花板：档位 ≤ 操作者，Custom 组织 ⊆ 可见范围
	opRoles, err := l.svcCtx.Repo.Role.ListEnabledByUserId(l.ctx, opID)
	if err != nil {
		return nil, err
	}
	opMax := privceil.MaxDataScopeFromRoles(opRoles)
	opScope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, opUID)
	if err != nil {
		return nil, err
	}
	if err := privceil.AssertCanGrantDataScope(opScope, opMax, dataScope); err != nil {
		return nil, err
	}
	if privceil.IsProtectedRoleCode(req.Code) {
		ok, err := privceil.OperatorHasSuperAdmin(l.ctx, l.svcCtx, opUID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errorx.New(403, "无权创建保护角色")
		}
	}
	orgIds, err := batchutil.CapRequestIDs(req.OrgIds)
	if err != nil {
		return nil, err
	}
	if dataScope == rolemodel.DataScopeCustom && len(orgIds) == 0 {
		return nil, errorx.New(400, "指定部门范围须选择组织")
	}
	opOrgId := ""
	if sess, ok := authctx.SessionFrom(l.ctx); ok {
		opOrgId = sess.OrgId
	}
	if dataScope == rolemodel.DataScopeCustom {
		if err := rolelogic.AssertGrantOrgsExist(l.ctx, l.svcCtx, orgIds); err != nil {
			return nil, err
		}
		if err := privceil.AssertCanGrantScopeOrgs(opScope, opOrgId, orgIds); err != nil {
			return nil, err
		}
	}
	op := opID

	// 3. 短事务：角色 + 指定部门；主键由数据库自增填充
	role := &rolemodel.SysRole{
		Name: req.Name, Code: req.Code, DataScope: dataScope, Remark: req.Remark, Status: status,
		CreatedBy: op, UpdatedBy: op,
	}
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.Role.Create(l.ctx, role); err != nil {
			return err
		}
		if dataScope != rolemodel.DataScopeCustom {
			return nil
		}
		orgRows, err := rolelogic.BuildRoleOrgRows(role.Id, op, orgIds)
		if err != nil {
			return err
		}
		if len(orgRows) == 0 {
			return nil
		}
		return tx.Role.ReplaceOrgs(l.ctx, role.Id, orgRows)
	}); err != nil {
		var me *mysql.MySQLError
		if errors.As(err, &me) && me.Number == 1062 {
			return nil, errorx.New(400, "角色编码已存在")
		}
		if strings.Contains(err.Error(), "Duplicate") {
			return nil, errorx.New(400, "角色编码已存在")
		}
		return nil, err
	}
	operlog.SetSummary(l.ctx, "创建角色「"+req.Name+"」")
	return &types.IdResp{Id: idconvert.FormatID(role.Id)}, nil
}
