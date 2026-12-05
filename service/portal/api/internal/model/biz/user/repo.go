package user

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/batchutil"
)

// Repo 门户用户数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func (r *Repo) FindByUsername(ctx context.Context, username string) (*BizUser, error) {
	var u BizUser
	err := r.withCtx(ctx).Where("username = ?", username).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// FindByEmail 按绑定邮箱精确查找。
func (r *Repo) FindByEmail(ctx context.Context, email string) (*BizUser, error) {
	var u BizUser
	err := r.withCtx(ctx).Where("email = ?", email).First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repo) FindById(ctx context.Context, id uint64) (*BizUser, error) {
	var u BizUser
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
	err = r.withCtx(ctx).Model(&BizUser{}).Select("status", "locked_until").Where("id = ?", id).Take(&row).Error
	if err != nil {
		return 0, nil, err
	}
	return row.Status, row.LockedUntil, nil
}

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]BizUser, error) {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var out []BizUser
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		var rows []BizUser
		if err := r.withCtx(ctx).Where("id IN ?", part).Find(&rows).Error; err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

// Page 分页查询门户用户。
func (r *Repo) Page(ctx context.Context, username string, status int64, hasStatus bool, offset, limit int) ([]BizUser, int64, error) {
	q := r.withCtx(ctx).Model(&BizUser{})
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []BizUser
	err := q.Select(
		"id", "username", "nickname", "avatar", "email", "status",
		"fail_count", "locked_until", "password_changed_at", "must_change_password",
		"created_by", "updated_by", "created_at", "updated_at",
	).Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) Create(ctx context.Context, u *BizUser) error {
	return r.withCtx(ctx).Create(u).Error
}

func (r *Repo) Save(ctx context.Context, u *BizUser) error {
	return r.withCtx(ctx).Where("id = ?", u.Id).Save(u).Error
}

// UpdateNickname 仅更新昵称，避免全行 Save 回滚密码字段。
func (r *Repo) UpdateNickname(ctx context.Context, userId, updatedBy uint64, nickname string) error {
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).
		Updates(map[string]any{"nickname": nickname, "updated_by": updatedBy}).Error
}

// UpdateAvatar 仅更新头像 object_key。
func (r *Repo) UpdateAvatar(ctx context.Context, userId, updatedBy uint64, avatar string) error {
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).
		Updates(map[string]any{"avatar": avatar, "updated_by": updatedBy}).Error
}

// UpdateEmail 仅更新邮箱。
func (r *Repo) UpdateEmail(ctx context.Context, userId, updatedBy uint64, email *string) error {
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).
		Updates(map[string]any{"email": email, "updated_by": updatedBy}).Error
}

// UpdatePassword 更新密码相关列并清失败锁定。
func (r *Repo) UpdatePassword(ctx context.Context, userId, updatedBy uint64, hash string, changedAt time.Time, mustChange int64) error {
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).Updates(map[string]any{
		"password_hash": hash, "password_changed_at": changedAt, "must_change_password": mustChange,
		"fail_count": 0, "locked_until": nil, "updated_by": updatedBy,
	}).Error
}

// ClearFailLock 登录成功时清失败计数与锁定，并可写强制改密标记。
func (r *Repo) ClearFailLock(ctx context.Context, userId, updatedBy uint64, mustChange int64) error {
	return r.withCtx(ctx).Model(&BizUser{}).Where("id = ?", userId).Updates(map[string]any{
		"fail_count": 0, "locked_until": nil, "must_change_password": mustChange, "updated_by": updatedBy,
	}).Error
}

// IncrFailCount 原子递增失败次数；达阈写入锁定截止时间。返回是否已锁定。
func (r *Repo) IncrFailCount(ctx context.Context, userId, updatedBy uint64, maxFail int, lockUntil time.Time) (locked bool, err error) {
	if userId == 0 || maxFail <= 0 {
		return false, nil
	}
	// MySQL 左到右赋值：先 +1，再用新 fail_count 与阈值比较，避免提前一次锁定
	res := r.withCtx(ctx).Exec(`
UPDATE biz_user SET
  fail_count = fail_count + 1,
  locked_until = IF(fail_count >= ?, ?, locked_until),
  updated_by = ?,
  updated_at = ?
WHERE id = ?`, maxFail, lockUntil, updatedBy, time.Now(), userId)
	if res.Error != nil {
		return false, res.Error
	}
	var fc int64
	if err := r.withCtx(ctx).Model(&BizUser{}).Select("fail_count").Where("id = ?", userId).Scan(&fc).Error; err != nil {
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
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&BizUser{}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) AddPasswordHistory(ctx context.Context, row *PasswordHistory) error {
	return r.withCtx(ctx).Create(row).Error
}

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

// TrimPasswordHistory 仅保留最近 keep 条密码历史。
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
