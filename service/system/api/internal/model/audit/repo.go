package audit

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ExportBatchSize 审计导出 keyset 每批行数。
const ExportBatchSize = 1000

// MaxExportRows 兼容旧引用；流式导出按 ExportBatchSize 分批，不再作硬截断。
const MaxExportRows = ExportBatchSize

// Repo 审计日志数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func scanPrevHash(err error) error {
	if err == nil || errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	return err
}

// CreateLoginLog 写入登录审计并串 SM3 哈希链。
func (r *Repo) CreateLoginLog(ctx context.Context, row *LoginLog) error {
	return r.withCtx(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 锁链尖再取 prev，防并发断链；读失败不得写空 prev
		var prev string
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&LoginLog{}).
			Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		if err := scanPrevHash(err); err != nil {
			return err
		}
		row.PrevHash = prev
		// 2. 计算本行摘要并插入
		sealLogin(row)
		return tx.Create(row).Error
	})
}

// CreateOperLog 写入操作审计并串 SM3 哈希链。
func (r *Repo) CreateOperLog(ctx context.Context, row *OperLog) error {
	return r.withCtx(ctx).Transaction(func(tx *gorm.DB) error {
		var prev string
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&OperLog{}).
			Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		if err := scanPrevHash(err); err != nil {
			return err
		}
		row.PrevHash = prev
		sealOper(row)
		return tx.Create(row).Error
	})
}

// CheckIntegrity 抽检最近 limit 条审计哈希链（按 id 升序校验 prev→row）。
func (r *Repo) CheckIntegrity(ctx context.Context, limit int) (IntegrityResult, error) {
	if limit <= 0 {
		limit = 200
	}
	res := IntegrityResult{LoginOK: true, OperOK: true}
	var logins []LoginLog
	if err := r.withCtx(ctx).Order("id desc").Limit(limit).Find(&logins).Error; err != nil {
		return res, err
	}
	// 反转为 id 升序
	for i, j := 0, len(logins)-1; i < j; i, j = i+1, j-1 {
		logins[i], logins[j] = logins[j], logins[i]
	}
	res.LoginChecked = len(logins)
	var expectPrev string
	if len(logins) > 0 {
		// 链首 prev 可为空（历史数据）或指向更早记录；仅校验本批内部衔接与行摘要
		expectPrev = logins[0].PrevHash
	}
	for _, row := range logins {
		if row.PrevHash != expectPrev || !verifyLoginRow(&row) {
			res.LoginOK = false
			break
		}
		expectPrev = row.RowHash
	}

	var opers []OperLog
	if err := r.withCtx(ctx).Order("id desc").Limit(limit).Find(&opers).Error; err != nil {
		return res, err
	}
	for i, j := 0, len(opers)-1; i < j; i, j = i+1, j-1 {
		opers[i], opers[j] = opers[j], opers[i]
	}
	res.OperChecked = len(opers)
	expectPrev = ""
	if len(opers) > 0 {
		expectPrev = opers[0].PrevHash
	}
	for _, row := range opers {
		if row.PrevHash != expectPrev || !verifyOperRow(&row) {
			res.OperOK = false
			break
		}
		expectPrev = row.RowHash
	}
	res.Message = formatIntegrityMsg(res)
	return res, nil
}

func (r *Repo) PageLoginLogs(ctx context.Context, username, result string, offset, limit int) ([]LoginLog, int64, error) {
	q := r.withCtx(ctx).Model(&LoginLog{})
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []LoginLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

func (r *Repo) PageOperLogs(ctx context.Context, username, module, result string, offset, limit int) ([]OperLog, int64, error) {
	q := r.withCtx(ctx).Model(&OperLog{})
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if module != "" {
		q = q.Where("module = ?", module)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []OperLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// PageLoginLogsByUserId 按用户 ID 精确查登录日志；个人中心专用，ID 不可变、不受改名影响。
func (r *Repo) PageLoginLogsByUserId(ctx context.Context, userId uint64, result string, offset, limit int) ([]LoginLog, int64, error) {
	q := r.withCtx(ctx).Model(&LoginLog{}).Where("user_id = ?", userId)
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []LoginLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// PageOperLogsByUserId 按用户 ID 精确查操作日志；个人中心专用，ID 不可变、不受改名影响。
func (r *Repo) PageOperLogsByUserId(ctx context.Context, userId uint64, module, result string, offset, limit int) ([]OperLog, int64, error) {
	q := r.withCtx(ctx).Model(&OperLog{}).Where("user_id = ?", userId)
	if module != "" {
		q = q.Where("module = ?", module)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []OperLog
	err := q.Order("created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// ListLoginLogsForExportBatch 按时间窗 keyset 分批导出登录日志（半开区间）。
// cursorCreatedAt/cursorId 为零表示首批；后续传上一批最后一行。
func (r *Repo) ListLoginLogsForExportBatch(ctx context.Context, username, result string, from, to time.Time, cursorCreatedAt time.Time, cursorId uint64, limit int) ([]LoginLog, error) {
	if limit <= 0 {
		limit = ExportBatchSize
	}
	q := r.withCtx(ctx).Model(&LoginLog{}).
		Select("id", "user_id", "username", "ip", "user_agent", "result", "message", "created_at").
		Where("created_at >= ? AND created_at < ?", from, to)
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	if cursorId != 0 {
		q = q.Where("(created_at < ?) OR (created_at = ? AND id < ?)", cursorCreatedAt, cursorCreatedAt, cursorId)
	}
	var list []LoginLog
	err := q.Order("created_at desc, id desc").Limit(limit).Find(&list).Error
	return list, err
}

// ListOperLogsForExportBatch 按时间窗 keyset 分批导出操作日志（半开区间）。
func (r *Repo) ListOperLogsForExportBatch(ctx context.Context, username, module, result string, from, to time.Time, cursorCreatedAt time.Time, cursorId uint64, limit int) ([]OperLog, error) {
	if limit <= 0 {
		limit = ExportBatchSize
	}
	q := r.withCtx(ctx).Model(&OperLog{}).
		Select("id", "user_id", "username", "module", "action", "method", "path", "req_body", "ip", "latency_ms", "result", "message", "created_at").
		Where("created_at >= ? AND created_at < ?", from, to)
	if username != "" {
		q = q.Where("username LIKE ?", "%"+username+"%")
	}
	if module != "" {
		q = q.Where("module = ?", module)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	if cursorId != 0 {
		q = q.Where("(created_at < ?) OR (created_at = ? AND id < ?)", cursorCreatedAt, cursorCreatedAt, cursorId)
	}
	var list []OperLog
	err := q.Order("created_at desc, id desc").Limit(limit).Find(&list).Error
	return list, err
}
