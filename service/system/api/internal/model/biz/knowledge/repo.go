package knowledge

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Repo 知识库（库+文档）仓储。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func baseSelect() []string {
	return []string{
		"id", "name", "description", "status",
		"created_by", "updated_by", "created_at", "updated_at",
	}
}

func docSelect() []string {
	return []string{
		"id", "kb_id", "title", "file_id", "status", "index_status", "index_error",
		"chunk_count", "created_by", "updated_by", "created_at", "updated_at",
	}
}

// --- Base ---

func (r *Repo) FindBaseById(ctx context.Context, id uint64) (*Base, error) {
	var row Base
	err := r.withCtx(ctx).Select(baseSelect()).Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) CreateBase(ctx context.Context, row *Base) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) UpdateBaseFields(ctx context.Context, id uint64, fields map[string]any) error {
	fields["updated_at"] = time.Now()
	return r.withCtx(ctx).Model(&Base{}).Where("id = ?", id).Updates(fields).Error
}

func (r *Repo) DeleteBase(ctx context.Context, id uint64) error {
	return r.withCtx(ctx).Where("id = ?", id).Delete(&Base{}).Error
}

func (r *Repo) PageBase(ctx context.Context, name string, status *int64, offset, limit int) ([]Base, int64, error) {
	q := r.withCtx(ctx).Model(&Base{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Base
	err := q.Select(baseSelect()).Order("updated_at DESC, id DESC").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, total, err
}

func (r *Repo) ListBasesByIds(ctx context.Context, ids []uint64) ([]Base, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []Base
	err := r.withCtx(ctx).Select(baseSelect()).Where("id IN ?", ids).Find(&rows).Error
	return rows, err
}

// --- Doc ---

func (r *Repo) FindById(ctx context.Context, id uint64) (*Doc, error) {
	var row Doc
	err := r.withCtx(ctx).Select(docSelect()).Where("id = ?", id).First(&row).Error
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repo) ListEnabledIndexed(ctx context.Context, ids []uint64) ([]Doc, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []Doc
	err := r.withCtx(ctx).Select(docSelect()).
		Where("id IN ? AND status = ? AND index_status = ?", ids, StatusEnabled, IndexOK).
		Find(&rows).Error
	return rows, err
}

func (r *Repo) Create(ctx context.Context, row *Doc) error {
	return r.withCtx(ctx).Create(row).Error
}

func (r *Repo) UpdateFields(ctx context.Context, id uint64, fields map[string]any) error {
	fields["updated_at"] = time.Now()
	return r.withCtx(ctx).Model(&Doc{}).Where("id = ?", id).Updates(fields).Error
}

func (r *Repo) UpdateFieldsByKb(ctx context.Context, kbId uint64, fields map[string]any) error {
	fields["updated_at"] = time.Now()
	return r.withCtx(ctx).Model(&Doc{}).Where("kb_id = ?", kbId).Updates(fields).Error
}

func (r *Repo) Delete(ctx context.Context, id uint64) error {
	return r.withCtx(ctx).Where("id = ?", id).Delete(&Doc{}).Error
}

func (r *Repo) DeleteByKb(ctx context.Context, kbId uint64) error {
	return r.withCtx(ctx).Where("kb_id = ?", kbId).Delete(&Doc{}).Error
}

func (r *Repo) ListIdsByKb(ctx context.Context, kbId uint64) ([]uint64, error) {
	var ids []uint64
	err := r.withCtx(ctx).Model(&Doc{}).Where("kb_id = ?", kbId).Pluck("id", &ids).Error
	return ids, err
}

func (r *Repo) Page(ctx context.Context, kbId uint64, title string, status, indexStatus *int64, offset, limit int) ([]Doc, int64, error) {
	q := r.withCtx(ctx).Model(&Doc{}).Where("kb_id = ?", kbId)
	if title != "" {
		q = q.Where("title LIKE ?", "%"+title+"%")
	}
	if status != nil {
		q = q.Where("status = ?", *status)
	}
	if indexStatus != nil {
		q = q.Where("index_status = ?", *indexStatus)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Doc
	err := q.Select(docSelect()).Order("updated_at DESC, id DESC").Offset(offset).Limit(limit).Find(&rows).Error
	return rows, total, err
}

func (r *Repo) DB() *gorm.DB { return r.db }
