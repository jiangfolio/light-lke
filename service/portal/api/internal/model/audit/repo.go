package audit

import (
	"context"
	"errors"

	"github.com/jiangbyte/light-gozero/common/auditchain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repo 审计日志写入（与 system 共用表，同样串 SM3 链）。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func scanPrevHash(err error) error {
	if err == nil || errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	return err
}

func (r *Repo) CreateLoginLog(ctx context.Context, row *LoginLog) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 锁链尖取 prev；读失败不得写空 prev 断链
		var prev string
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&LoginLog{}).
			Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		if err := scanPrevHash(err); err != nil {
			return err
		}
		row.PrevHash = prev
		row.RowHash = auditchain.LoginRowHash(row.UserId, row.Username, row.Ip, row.UserAgent, row.Result, row.Message, row.PrevHash)
		return tx.Create(row).Error
	})
}

func (r *Repo) CreateOperLog(ctx context.Context, row *OperLog) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var prev string
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Model(&OperLog{}).
			Select("row_hash").Order("id desc").Limit(1).Scan(&prev).Error
		if err := scanPrevHash(err); err != nil {
			return err
		}
		row.PrevHash = prev
		row.RowHash = auditchain.OperRowHash(
			row.UserId, row.Username, row.Module, row.Action, row.Method, row.Path, row.ReqBody,
			row.Ip, row.LatencyMs, row.Result, row.Message, row.PrevHash,
		)
		return tx.Create(row).Error
	})
}
