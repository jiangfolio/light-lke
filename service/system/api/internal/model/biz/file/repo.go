package file

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/batchutil"
)

// Repo 门户文件元数据（管理端只读/硬删；上传会话由 portal 维护，此处仅元数据）。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func fileSelect() []string {
	return []string{
		"id", "object_key", "original_name", "content_type", "size_bytes",
		"merkle_sha256", "chunk_count", "provider", "access_mode",
		"biz_type", "biz_id", "created_by", "updated_by", "created_at", "updated_at",
	}
}

func (r *Repo) FindById(ctx context.Context, id uint64) (*BizFile, error) {
	var row BizFile
	err := r.withCtx(ctx).Select(fileSelect()).Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) FindByObjectKey(ctx context.Context, objectKey string) (*BizFile, error) {
	var row BizFile
	err := r.withCtx(ctx).Select(fileSelect()).Where("object_key = ?", objectKey).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// Page 管理端分页；createdBy>0 时仅属主（对齐非全局数据范围）。
func (r *Repo) Page(ctx context.Context, originalName, objectKey, bizType string, createdBy uint64, offset, limit int) ([]BizFile, int64, error) {
	q := r.withCtx(ctx).Model(&BizFile{})
	if originalName != "" {
		q = q.Where("original_name LIKE ?", "%"+originalName+"%")
	}
	if objectKey != "" {
		q = q.Where("object_key LIKE ?", "%"+objectKey+"%")
	}
	if bizType != "" {
		q = q.Where("biz_type = ?", bizType)
	}
	if createdBy > 0 {
		q = q.Where("created_by = ?", createdBy)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []BizFile
	err := q.Select(fileSelect()).Order("id desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&BizFile{}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]BizFile, error) {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var list []BizFile
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		var chunk []BizFile
		if err := r.withCtx(ctx).Select(fileSelect()).Where("id IN ?", part).Find(&chunk).Error; err != nil {
			return nil, err
		}
		list = append(list, chunk...)
	}
	return list, nil
}

// Create 供跨服务测试或后续复用；portal 有独立 Repo。
func (r *Repo) Create(ctx context.Context, row *BizFile) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) CreateUpload(ctx context.Context, row *BizFileUpload) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) FindUploadByUploadId(ctx context.Context, uploadID string) (*BizFileUpload, error) {
	var row BizFileUpload
	err := r.withCtx(ctx).
		Select("id", "upload_id", "object_key", "original_name", "content_type", "biz_type", "biz_id", "status", "expire_at", "created_by", "created_at", "updated_at").
		Where("upload_id = ?", uploadID).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// CasUploadStatus 仅当当前 status=from 时更新为 to；返回是否抢到状态。
func (r *Repo) CasUploadStatus(ctx context.Context, uploadID string, from, to int64) (bool, error) {
	res := r.withCtx(ctx).Model(&BizFileUpload{}).
		Where("upload_id = ? AND status = ?", uploadID, from).
		Updates(map[string]any{"status": to, "updated_at": time.Now()})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}
