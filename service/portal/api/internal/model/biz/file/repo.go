package file

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/batchutil"
	"gorm.io/gorm"
)

// Repo 门户文件元数据与上传会话。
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

// ListByIds 按主键批量查文件元数据。
func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]BizFile, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var out []BizFile
	const batch = 500
	for i := 0; i < len(ids); i += batch {
		end := i + batch
		if end > len(ids) {
			end = len(ids)
		}
		var rows []BizFile
		if err := r.withCtx(ctx).Select(fileSelect()).Where("id IN ?", ids[i:end]).Find(&rows).Error; err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

// UpdateBizId 回写业务关联 ID（如会话 ID）。
func (r *Repo) UpdateBizId(ctx context.Context, id, bizId uint64) error {
	return r.withCtx(ctx).Model(&BizFile{}).
		Where("id = ?", id).
		Updates(map[string]any{"biz_id": bizId, "updated_at": time.Now()}).Error
}

func (r *Repo) FindByObjectKey(ctx context.Context, objectKey string) (*BizFile, error) {
	var row BizFile
	err := r.withCtx(ctx).Select(fileSelect()).Where("object_key = ?", objectKey).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) DeleteByIds(ctx context.Context, ids []uint64) error {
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
