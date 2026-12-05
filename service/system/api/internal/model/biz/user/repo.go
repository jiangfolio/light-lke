package user

import (
	"context"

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
