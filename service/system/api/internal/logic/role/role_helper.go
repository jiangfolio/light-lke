package role

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	rolemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/role"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

// assertGrantOrgsExist 校验指定部门均存在，避免写入幽灵组织。
func assertGrantOrgsExist(ctx context.Context, svcCtx *svc.ServiceContext, orgIds []string) error {
	ids, err := idconvert.ParseIDs(orgIds)
	if err != nil {
		return errorx.New(400, "组织 id 格式错误")
	}
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	rows, err := svcCtx.Repo.Org.ListByIds(ctx, ids)
	if err != nil {
		return err
	}
	if len(rows) != len(ids) {
		return errorx.New(400, "组织不存在")
	}
	return nil
}

func parseDataScope(raw string, def int64) (int64, error) {
	if raw == "" {
		return def, nil
	}
	v, err := convert.Int64FromString(raw)
	if err != nil {
		return 0, errorx.New(400, "数据范围无效")
	}
	switch v {
	case rolemodel.DataScopeSelf, rolemodel.DataScopeDept, rolemodel.DataScopeDeptAndBelow,
		rolemodel.DataScopeCustom, rolemodel.DataScopeAll:
		return v, nil
	default:
		return 0, errorx.New(400, "数据范围无效")
	}
}

func toRoleItem(role *rolemodel.SysRole, orgIds, resourceIds []uint64) *types.RoleItem {
	if orgIds == nil {
		orgIds = []uint64{}
	}
	return &types.RoleItem{
		Id: idconvert.FormatID(role.Id), Name: role.Name, Code: role.Code,
		DataScope: convert.Int64ToString(role.DataScope), OrgIds: idconvert.FormatIDs(orgIds), ResourceIds: idconvert.FormatIDs(resourceIds),
		Remark: role.Remark, Status: convert.Int64ToString(role.Status),
		CreatedBy: idconvert.FormatID(role.CreatedBy), UpdatedBy: idconvert.FormatID(role.UpdatedBy),
		CreatedAt: convert.TimeToString(role.CreatedAt), UpdatedAt: convert.TimeToString(role.UpdatedAt),
	}
}

func buildRoleOrgRows(roleId, op uint64, orgIds []string) ([]rolemodel.RelRoleOrg, error) {
	orgIdInts, err := idconvert.ParseIDs(orgIds)
	if err != nil {
		return nil, errorx.New(400, "组织 id 格式错误")
	}
	orgIdInts = batchutil.UniqueUint64s(orgIdInts)
	rows := make([]rolemodel.RelRoleOrg, 0, len(orgIdInts))
	for _, oid := range orgIdInts {
		rows = append(rows, rolemodel.RelRoleOrg{RoleId: roleId, OrgId: oid, CreatedBy: op})
	}
	return rows, nil
}
