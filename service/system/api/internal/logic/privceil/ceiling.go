package privceil

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/rbac"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	rolemodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/role"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
)

// 受保护角色编码：禁止非超管分配/删除/抽空。
const (
	CodeSuperAdmin = "super_admin"
)

// IsProtectedRoleCode 是否内置保护角色。
func IsProtectedRoleCode(code string) bool {
	return code == CodeSuperAdmin
}

// OperatorHasSuperAdmin 操作者是否持有超管角色。
func OperatorHasSuperAdmin(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string) (bool, error) {
	uid, err := idconvert.ParseID(operatorUserId)
	if err != nil || uid == 0 {
		return false, errorx.New(401, "未登录")
	}
	roles, err := svcCtx.Repo.Role.ListEnabledByUserId(ctx, uid)
	if err != nil {
		return false, err
	}
	for i := range roles {
		if IsProtectedRoleCode(roles[i].Code) {
			return true, nil
		}
	}
	return false, nil
}

// AssertCanAssignRoles 校验可分配角色：权限 ⊆ 操作者；数据范围不得宽于操作者；保护角色仅超管可赋。
func AssertCanAssignRoles(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, roles []rolemodel.SysRole) error {
	if len(roles) == 0 {
		return nil
	}
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	roleIDs := make([]uint64, 0, len(roles))
	for i := range roles {
		if IsProtectedRoleCode(roles[i].Code) && !isSuper {
			return errorx.New(403, "无权分配保护角色")
		}
		roleIDs = append(roleIDs, roles[i].Id)
	}
	if isSuper {
		return nil
	}

	// 1. 数据范围天花板：不可把更宽 scope/组织赋给他人
	opRoles, err := svcCtx.Repo.Role.ListEnabledByUserId(ctx, mustParseUID(operatorUserId))
	if err != nil {
		return err
	}
	opMax := MaxDataScopeFromRoles(opRoles)
	opScope, err := svcCtx.RbacGuard.ResolveDataScope(ctx, operatorUserId)
	if err != nil {
		return err
	}
	opOrgId, err := loadOperatorOrgId(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	customRoleIDs := make([]uint64, 0)
	for i := range roles {
		if err := AssertCanGrantDataScope(opScope, opMax, roles[i].DataScope); err != nil {
			return err
		}
		if roles[i].DataScope == rolemodel.DataScopeCustom {
			customRoleIDs = append(customRoleIDs, roles[i].Id)
		}
	}
	if len(customRoleIDs) > 0 {
		orgMap, err := svcCtx.Repo.Role.ListOrgIdsByRoleIds(ctx, customRoleIDs)
		if err != nil {
			return err
		}
		for _, rid := range customRoleIDs {
			if err := AssertCanGrantScopeOrgs(opScope, opOrgId, idconvert.FormatIDs(orgMap[rid])); err != nil {
				return err
			}
		}
	}

	// 2. 权限码 ⊆ 操作者
	opPerms, err := svcCtx.RbacGuard.ListPerms(ctx, operatorUserId)
	if err != nil {
		return err
	}
	opSet := make(map[string]struct{}, len(opPerms))
	for _, p := range opPerms {
		opSet[p] = struct{}{}
	}
	permByRole, err := svcCtx.Repo.Resource.ListPermCodesByRoleIds(ctx, roleIDs)
	if err != nil {
		return err
	}
	for _, role := range roles {
		for _, code := range permByRole[role.Id] {
			if code == "" {
				continue
			}
			if _, ok := opSet[code]; !ok {
				return errorx.New(403, "不能分配超出自身权限的角色")
			}
		}
	}
	return nil
}

func mustParseUID(operatorUserId string) uint64 {
	uid, _ := idconvert.ParseID(operatorUserId)
	return uid
}

func loadOperatorOrgId(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string) (string, error) {
	uid, err := idconvert.ParseID(operatorUserId)
	if err != nil || uid == 0 {
		return "", errorx.New(401, "未登录")
	}
	u, err := svcCtx.Repo.User.FindById(ctx, uid)
	if err != nil {
		return "", err
	}
	return idconvert.FormatID(u.OrgId), nil
}

// AssertCanBindResources 校验可绑资源 ⊆ 操作者资源（超管豁免）。
func AssertCanBindResources(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, resourceIds []uint64) error {
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	if isSuper {
		return nil
	}
	uid, err := idconvert.ParseID(operatorUserId)
	if err != nil || uid == 0 {
		return errorx.New(401, "未登录")
	}
	owned, err := svcCtx.Repo.Resource.ListByUser(ctx, uid)
	if err != nil {
		return err
	}
	set := make(map[uint64]struct{}, len(owned))
	for i := range owned {
		set[owned[i].Id] = struct{}{}
	}
	for _, rid := range resourceIds {
		if _, ok := set[rid]; !ok {
			return errorx.New(403, "不能绑定超出自身资源的权限")
		}
	}
	return nil
}

// MaxDataScopeFromRoles 取启用角色中最高数据范围档位（数值序：本人 < 本部门 < 本部门及以下 < 指定部门 < 全局）。
func MaxDataScopeFromRoles(roles []rolemodel.SysRole) int64 {
	var max int64
	for i := range roles {
		ds := roles[i].DataScope
		if ds == rolemodel.DataScopeAll {
			return rolemodel.DataScopeAll
		}
		if ds > max {
			max = ds
		}
	}
	return max
}

// AssertCanGrantDataScope 授予的数据范围不得宽于操作者。
// opMax 来自操作者启用角色最高档；Custom 的具体组织另走 AssertCanGrantScopeOrgs。
func AssertCanGrantDataScope(opScope *rbac.DataScopeResult, opMax, grant int64) error {
	// 1. 全局操作者可授任意档
	if opScope != nil && opScope.All {
		return nil
	}
	if opMax == rolemodel.DataScopeAll {
		return nil
	}
	// 2. 非全局不可授全局
	if grant == rolemodel.DataScopeAll {
		return errorx.New(403, "无权授予全局数据范围")
	}
	// 3. 仅本人：只能授本人
	if opScope != nil && opScope.SelfOnly {
		if grant != rolemodel.DataScopeSelf {
			return errorx.New(403, "无权授予该数据范围")
		}
		return nil
	}
	if opMax == rolemodel.DataScopeSelf {
		if grant != rolemodel.DataScopeSelf {
			return errorx.New(403, "无权授予该数据范围")
		}
		return nil
	}
	// 4. 指定部门档：允许有组织可见性的操作者授予，组织集合另检；不可用「仅 Custom」去授 Dept/Below（会按被授权人组织扩张）
	if grant == rolemodel.DataScopeCustom {
		if opMax < rolemodel.DataScopeDept && (opScope == nil || len(opScope.OrgIds) == 0) {
			return errorx.New(403, "无权授予指定部门范围")
		}
		return nil
	}
	if (grant == rolemodel.DataScopeDept || grant == rolemodel.DataScopeDeptAndBelow) && opMax == rolemodel.DataScopeCustom {
		return errorx.New(403, "无权授予该数据范围")
	}
	// 5. Self/Dept/DeptAndBelow：档位不得高于操作者
	if opMax < grant {
		return errorx.New(403, "无权授予该数据范围")
	}
	return nil
}

// AssertCanGrantScopeOrgs 指定部门必须全部落在操作者数据范围内。
func AssertCanGrantScopeOrgs(opScope *rbac.DataScopeResult, operatorOrgId string, orgIds []string) error {
	if len(orgIds) == 0 {
		return nil
	}
	for _, id := range orgIds {
		if id == "" {
			continue
		}
		if err := datascope.AllowOrg(opScope, operatorOrgId, id); err != nil {
			return errorx.New(403, "不能授予超出自身数据范围的组织")
		}
	}
	return nil
}

// AssertCanMutateRole 非超管不可删改保护角色；不可改保护角色编码。
func AssertCanMutateRole(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, role *rolemodel.SysRole, newCode string) error {
	if role == nil {
		return errorx.New(404, "角色不存在")
	}
	if !IsProtectedRoleCode(role.Code) && (newCode == "" || !IsProtectedRoleCode(newCode)) {
		return nil
	}
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	return assertMutateProtectedRole(isSuper, role, newCode)
}

// AssertCanMutateRoles 批量删改角色前校验；操作者超管身份只查一次。
func AssertCanMutateRoles(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, roles []rolemodel.SysRole) error {
	if len(roles) == 0 {
		return nil
	}
	needSuper := false
	for i := range roles {
		if IsProtectedRoleCode(roles[i].Code) {
			needSuper = true
			break
		}
	}
	var isSuper bool
	if needSuper {
		var err error
		isSuper, err = OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
		if err != nil {
			return err
		}
	}
	for i := range roles {
		if err := assertMutateProtectedRole(isSuper, &roles[i], ""); err != nil {
			return err
		}
	}
	return nil
}

func assertMutateProtectedRole(isSuper bool, role *rolemodel.SysRole, newCode string) error {
	if role == nil {
		return errorx.New(404, "角色不存在")
	}
	if !IsProtectedRoleCode(role.Code) && (newCode == "" || !IsProtectedRoleCode(newCode)) {
		return nil
	}
	if !isSuper {
		return errorx.New(403, "无权变更保护角色")
	}
	if newCode != "" && newCode != role.Code && IsProtectedRoleCode(role.Code) {
		return errorx.New(403, "保护角色编码不可修改")
	}
	return nil
}

// AssertRoleHoldersInOperatorScope 抬档/改 Custom 前：全部持有人须在操作者数据范围内。
func AssertRoleHoldersInOperatorScope(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, roleId uint64) error {
	// 1. 全局操作者无需再检持有人
	opScope, err := svcCtx.RbacGuard.ResolveDataScope(ctx, operatorUserId)
	if err != nil {
		return err
	}
	if opScope != nil && opScope.All {
		return nil
	}
	// 2. 批量取持有人与组织，禁止循环单查
	userIds, err := svcCtx.Repo.User.ListUserIdsByRoles(ctx, []uint64{roleId})
	if err != nil {
		return err
	}
	if len(userIds) == 0 {
		return nil
	}
	users, err := svcCtx.Repo.User.ListByIds(ctx, userIds)
	if err != nil {
		return err
	}
	// 3. 任一人超范围则拒绝，避免抬档放大到操作者看不见的部门
	for i := range users {
		if err := datascope.AllowUser(opScope, operatorUserId, idconvert.FormatID(users[i].Id), idconvert.FormatID(users[i].OrgId)); err != nil {
			return errorx.New(403, "角色持有人超出自身数据范围，无法变更数据范围")
		}
	}
	return nil
}

// AssertCanSetPermCode 非超管只能写入自己已持有的权限码。
func AssertCanSetPermCode(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId, permCode string) error {
	if permCode == "" {
		return nil
	}
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	if isSuper {
		return nil
	}
	perms, err := svcCtx.RbacGuard.ListPerms(ctx, operatorUserId)
	if err != nil {
		return err
	}
	for _, p := range perms {
		if p == permCode {
			return nil
		}
	}
	return errorx.New(403, "不能设置超出自身权限的权限码")
}

// AssertCanMutateResources 非超管只能删改自己角色资源树内的资源。
func AssertCanMutateResources(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, resourceIds []uint64) error {
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	if isSuper {
		return nil
	}
	return AssertCanBindResources(ctx, svcCtx, operatorUserId, resourceIds)
}

// AssertCanMutateUser 禁止自删；目标持保护角色时仅超管可删改。
func AssertCanMutateUser(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, targetUserId uint64, allowSelf bool) error {
	return AssertCanMutateUsers(ctx, svcCtx, operatorUserId, []uint64{targetUserId}, allowSelf)
}

// AssertCanMutateUsers 批量校验可删改用户：角色一次 IN 查出，操作者超管只解析一次。
func AssertCanMutateUsers(ctx context.Context, svcCtx *svc.ServiceContext, operatorUserId string, targetUserIds []uint64, allowSelf bool) error {
	// 1. 解析操作者并拦截自删
	opID, err := idconvert.ParseID(operatorUserId)
	if err != nil || opID == 0 {
		return errorx.New(401, "未登录")
	}
	if len(targetUserIds) == 0 {
		return nil
	}
	for _, tid := range targetUserIds {
		if !allowSelf && opID == tid {
			return errorx.New(403, "不能操作自己的账号")
		}
	}
	// 2. 批量加载目标用户启用角色，禁止循环单查
	rolesByUser, err := svcCtx.Repo.Role.ListEnabledByUserIds(ctx, targetUserIds)
	if err != nil {
		return err
	}
	needSuper := false
	for _, tid := range targetUserIds {
		for _, role := range rolesByUser[tid] {
			if IsProtectedRoleCode(role.Code) {
				needSuper = true
				break
			}
		}
		if needSuper {
			break
		}
	}
	if !needSuper {
		return nil
	}
	// 3. 存在保护账号时，操作者超管身份只查一次
	isSuper, err := OperatorHasSuperAdmin(ctx, svcCtx, operatorUserId)
	if err != nil {
		return err
	}
	if isSuper {
		return nil
	}
	return errorx.New(403, "无权操作保护账号")
}
