package user

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/jiangbyte/light-gozero/common/batchutil"
)

// Repo 用户数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func (r *Repo) FindByUsername(ctx context.Context, username string) (*SysUser, error) {
	var u SysUser
	err := r.withCtx(ctx).Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByEmail 按绑定邮箱精确查找（email 须已规范化小写）。
func (r *Repo) FindByEmail(ctx context.Context, email string) (*SysUser, error) {
	var u SysUser
	err := r.withCtx(ctx).Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repo) FindById(ctx context.Context, id uint64) (*SysUser, error) {
	var u SysUser
	err := r.withCtx(ctx).Where("id = ?", id).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindAccessById 鉴权路径只取状态与锁定，避免每次请求带回 password_hash。
func (r *Repo) FindAccessById(ctx context.Context, id uint64) (status int64, lockedUntil *time.Time, err error) {
	var row struct {
		Status      int64
		LockedUntil *time.Time
	}
	err = r.withCtx(ctx).Model(&SysUser{}).Select("status", "locked_until").Where("id = ?", id).Take(&row).Error
	if err != nil {
		return 0, nil, err
	}
	return row.Status, row.LockedUntil, nil
}

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]SysUser, error) {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var out []SysUser
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		var rows []SysUser
		if err := r.withCtx(ctx).Where("id IN ?", part).Find(&rows).Error; err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

func (r *Repo) CountByOrgIds(ctx context.Context, orgIds []uint64) (int64, error) {
	orgIds = batchutil.UniqueUint64s(orgIds)
	if len(orgIds) == 0 {
		return 0, nil
	}
	var total int64
	for _, part := range batchutil.Chunk(orgIds, batchutil.InSize) {
		var n int64
		if err := r.withCtx(ctx).Model(&SysUser{}).Where("org_id IN ?", part).Count(&n).Error; err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}

// ListUserIdsByOrgIds 按组织批量取用户 ID（组织改挂后刷 scope 缓存用），IN 分批。
func (r *Repo) ListUserIdsByOrgIds(ctx context.Context, orgIds []uint64) ([]uint64, error) {
	orgIds = batchutil.UniqueUint64s(orgIds)
	if len(orgIds) == 0 {
		return nil, nil
	}
	var ids []uint64
	for _, part := range batchutil.Chunk(orgIds, batchutil.InSize) {
		var chunk []uint64
		if err := r.withCtx(ctx).Model(&SysUser{}).Where("org_id IN ?", part).Pluck("id", &chunk).Error; err != nil {
			return nil, err
		}
		ids = append(ids, chunk...)
	}
	return batchutil.UniqueUint64s(ids), nil
}

func (r *Repo) Page(ctx context.Context, username string, orgId uint64, status int64, hasStatus bool, scopeOrgIds []uint64, selfUserId uint64, offset, limit int) ([]SysUser, int64, error) {
	q := r.withCtx(ctx).Model(&SysUser{})
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if orgId != 0 {
		q = q.Where("org_id = ?", orgId)
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	// 数据范围：本人 / 组织 IN / 全局
	if selfUserId != 0 {
		q = q.Where("id = ?", selfUserId)
	} else if scopeOrgIds != nil {
		q = applyUserOrgInFilter(q, scopeOrgIds)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysUser
	err := q.Select(
		"id", "org_id", "username", "nickname", "avatar", "email", "status",
		"fail_count", "locked_until", "password_changed_at", "must_change_password",
		"created_by", "updated_by", "created_at", "updated_at",
	).Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func applyUserOrgInFilter(q *gorm.DB, ids []uint64) *gorm.DB {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return q.Where("1 = 0")
	}
	parts := batchutil.Chunk(ids, batchutil.InSize)
	if len(parts) == 1 {
		return q.Where("org_id IN ?", parts[0])
	}
	return q.Where(func(db *gorm.DB) *gorm.DB {
		for i, part := range parts {
			if i == 0 {
				db = db.Where("org_id IN ?", part)
			} else {
				db = db.Or("org_id IN ?", part)
			}
		}
		return db
	})
}

func (r *Repo) Create(ctx context.Context, u *SysUser) error {
	return r.withCtx(ctx).Create(u).Error
}

func (r *Repo) Save(ctx context.Context, u *SysUser) error {
	return r.withCtx(ctx).Where("id = ?", u.Id).Save(u).Error
}

// UpdateEmail 仅更新邮箱。
func (r *Repo) UpdateEmail(ctx context.Context, userId, updatedBy uint64, email *string) error {
	return r.withCtx(ctx).Model(&SysUser{}).Where("id = ?", userId).
		Updates(map[string]any{"email": email, "updated_by": updatedBy}).Error
}

// UpdateAvatar 仅更新头像 object_key。
func (r *Repo) UpdateAvatar(ctx context.Context, userId, updatedBy uint64, avatar string) error {
	return r.withCtx(ctx).Model(&SysUser{}).Where("id = ?", userId).
		Updates(map[string]any{"avatar": avatar, "updated_by": updatedBy}).Error
}

// UpdatePassword 更新密码相关列并清失败锁定。
func (r *Repo) UpdatePassword(ctx context.Context, userId, updatedBy uint64, hash string, changedAt time.Time, mustChange int64) error {
	return r.withCtx(ctx).Model(&SysUser{}).Where("id = ?", userId).Updates(map[string]any{
		"password_hash": hash, "password_changed_at": changedAt, "must_change_password": mustChange,
		"fail_count": 0, "locked_until": nil, "updated_by": updatedBy,
	}).Error
}

// ClearFailLock 登录成功时清失败计数与锁定，并可写强制改密标记。
func (r *Repo) ClearFailLock(ctx context.Context, userId, updatedBy uint64, mustChange int64) error {
	return r.withCtx(ctx).Model(&SysUser{}).Where("id = ?", userId).Updates(map[string]any{
		"fail_count": 0, "locked_until": nil, "must_change_password": mustChange, "updated_by": updatedBy,
	}).Error
}

// IncrFailCount 原子递增失败次数；达阈写入锁定截止时间。
func (r *Repo) IncrFailCount(ctx context.Context, userId, updatedBy uint64, maxFail int, lockUntil time.Time) (locked bool, err error) {
	if userId == 0 || maxFail <= 0 {
		return false, nil
	}
	// MySQL 左到右赋值：先 +1，再用新 fail_count 与阈值比较，避免提前一次锁定
	res := r.withCtx(ctx).Exec(`
UPDATE sys_user SET
  fail_count = fail_count + 1,
  locked_until = IF(fail_count >= ?, ?, locked_until),
  updated_by = ?,
  updated_at = ?
WHERE id = ?`, maxFail, lockUntil, updatedBy, time.Now(), userId)
	if res.Error != nil {
		return false, res.Error
	}
	var fc int64
	if err := r.withCtx(ctx).Model(&SysUser{}).Select("fail_count").Where("id = ?", userId).Scan(&fc).Error; err != nil {
		return false, err
	}
	return fc >= int64(maxFail), nil
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&SysUser{}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) ListUserIdsByRoles(ctx context.Context, roleIds []uint64) ([]uint64, error) {
	roleIds = batchutil.UniqueUint64s(roleIds)
	if len(roleIds) == 0 {
		return nil, nil
	}
	var ids []uint64
	for _, part := range batchutil.Chunk(roleIds, batchutil.InSize) {
		var chunk []uint64
		err := r.withCtx(ctx).Model(&RelUserRole{}).Where("role_id IN ?", part).Distinct("user_id").Pluck("user_id", &chunk).Error
		if err != nil {
			return nil, err
		}
		ids = append(ids, chunk...)
	}
	return batchutil.UniqueUint64s(ids), nil
}

// ListUserIdsByResources 查出绑定过指定资源的用户（资源增删改后刷 RBAC 缓存用）。
func (r *Repo) ListUserIdsByResources(ctx context.Context, resourceIds []uint64) ([]uint64, error) {
	resourceIds = batchutil.UniqueUint64s(resourceIds)
	if len(resourceIds) == 0 {
		return nil, nil
	}
	var ids []uint64
	for _, part := range batchutil.Chunk(resourceIds, batchutil.InSize) {
		var chunk []uint64
		// 跨表 JOIN：按资源反查用户，ORM 单表 API 表达不清
		err := r.withCtx(ctx).Raw(`
select distinct ur.user_id
from rel_user_role ur
inner join rel_role_resources rr on rr.role_id = ur.role_id
where rr.resource_id in ?`, part).Scan(&chunk).Error
		if err != nil {
			return nil, err
		}
		ids = append(ids, chunk...)
	}
	return batchutil.UniqueUint64s(ids), nil
}

// ListRoleIdsByUserId 列出用户已绑定角色 ID（详情回显勾选）。
func (r *Repo) ListRoleIdsByUserId(ctx context.Context, userId uint64) ([]uint64, error) {
	if userId == 0 {
		return nil, nil
	}
	var ids []uint64
	err := r.withCtx(ctx).Model(&RelUserRole{}).Where("user_id = ?", userId).Pluck("role_id", &ids).Error
	return ids, err
}

func (r *Repo) BindRoles(ctx context.Context, rows []RelUserRole) error {
	if len(rows) == 0 {
		return nil
	}
	return r.withCtx(ctx).Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(rows, batchutil.WriteSize).Error
}

func (r *Repo) UnbindRoles(ctx context.Context, userId uint64, roleIds []uint64) error {
	roleIds = batchutil.UniqueUint64s(roleIds)
	if userId == 0 || len(roleIds) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(roleIds, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("user_id = ? AND role_id IN ?", userId, part).Delete(&RelUserRole{}).Error; err != nil {
			return err
		}
	}
	return nil
}

// DeleteRelationsByUserIds 删除用户的角色关联。
func (r *Repo) DeleteRelationsByUserIds(ctx context.Context, userIds []uint64) error {
	userIds = batchutil.UniqueUint64s(userIds)
	if len(userIds) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(userIds, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("user_id IN ?", part).Delete(&RelUserRole{}).Error; err != nil {
			return err
		}
	}
	return nil
}

// DeleteRelationsByRoleIds 删除角色侧的用户关联。
func (r *Repo) DeleteRelationsByRoleIds(ctx context.Context, roleIds []uint64) error {
	roleIds = batchutil.UniqueUint64s(roleIds)
	if len(roleIds) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(roleIds, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("role_id IN ?", part).Delete(&RelUserRole{}).Error; err != nil {
			return err
		}
	}
	return nil
}

// AddPasswordHistory 追加密码历史。
func (r *Repo) AddPasswordHistory(ctx context.Context, row *PasswordHistory) error {
	return r.withCtx(ctx).Create(row).Error
}

// ListRecentPasswordHashes 最近 N 条历史哈希（含当前可另传）。
func (r *Repo) ListRecentPasswordHashes(ctx context.Context, userId uint64, limit int) ([]string, error) {
	if userId == 0 || limit <= 0 {
		return nil, nil
	}
	var hashes []string
	err := r.withCtx(ctx).Model(&PasswordHistory{}).
		Where("user_id = ?", userId).
		Order("created_at desc").
		Limit(limit).
		Pluck("password_hash", &hashes).Error
	return hashes, err
}

// TrimPasswordHistory 仅保留最近 keep 条。
func (r *Repo) TrimPasswordHistory(ctx context.Context, userId uint64, keep int) error {
	if userId == 0 || keep < 0 {
		return nil
	}
	// 1. 取出应保留的最近 keep 条 id
	var keepIds []uint64
	err := r.withCtx(ctx).Model(&PasswordHistory{}).
		Where("user_id = ?", userId).
		Order("created_at desc").
		Limit(keep).
		Pluck("id", &keepIds).Error
	if err != nil {
		return err
	}
	// 2. 查出全部 id，删掉不在保留集中的（避免 NOT IN）
	var allIds []uint64
	if err := r.withCtx(ctx).Model(&PasswordHistory{}).Where("user_id = ?", userId).Pluck("id", &allIds).Error; err != nil {
		return err
	}
	keepSet := make(map[uint64]struct{}, len(keepIds))
	for _, id := range keepIds {
		keepSet[id] = struct{}{}
	}
	delIds := make([]uint64, 0)
	for _, id := range allIds {
		if _, ok := keepSet[id]; !ok {
			delIds = append(delIds, id)
		}
	}
	for _, part := range batchutil.Chunk(delIds, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&PasswordHistory{}).Error; err != nil {
			return err
		}
	}
	return nil
}

// DeletePasswordHistoryByUserIds 删用户时清历史。
func (r *Repo) DeletePasswordHistoryByUserIds(ctx context.Context, userIds []uint64) error {
	userIds = batchutil.UniqueUint64s(userIds)
	if len(userIds) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(userIds, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("user_id IN ?", part).Delete(&PasswordHistory{}).Error; err != nil {
			return err
		}
	}
	return nil
}
