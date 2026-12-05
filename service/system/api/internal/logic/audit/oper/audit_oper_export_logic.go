package oper

import (
	"context"
	"encoding/csv"
	"io"
	"time"

	auditlogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/audit"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	auditmodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/audit"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type AuditOperExportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAuditOperExportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuditOperExportLogic {
	return &AuditOperExportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// AuditOperExport 流式导出操作审计 CSV（keyset 分批，不静默截断）。
func (l *AuditOperExportLogic) AuditOperExport(req *types.AuditOperExportReq, w io.Writer) (filename string, err error) {
	// 1. 权限、二次确认与时间窗
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemAuditOperExport); err != nil {
		return "", err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqmeta.ReauthTicket(l.ctx)); err != nil {
		return "", err
	}
	from, to, err := auditlogic.ParseExportRange(req.CreatedFrom, req.CreatedTo)
	if err != nil {
		return "", err
	}

	// 2. 写 BOM + 表头，再按批刷出
	if _, err := w.Write([]byte{0xEF, 0xBB, 0xBF}); err != nil {
		return "", err
	}
	cw := csv.NewWriter(w)
	headers := []string{
		"id", "user_id", "username", "module", "action", "method", "path", "req_body",
		"ip", "latency_ms", "result", "message", "created_at",
	}
	if err := cw.Write(headers); err != nil {
		return "", err
	}
	var total int64
	var cursorAt time.Time
	var cursorId uint64
	for {
		list, qErr := l.svcCtx.Repo.Audit.ListOperLogsForExportBatch(
			l.ctx, req.Username, req.Module, req.Result, from, to, cursorAt, cursorId, auditmodel.ExportBatchSize,
		)
		if qErr != nil {
			return "", qErr
		}
		if len(list) == 0 {
			break
		}
		for _, row := range list {
			if err := cw.Write([]string{
				idconvert.FormatID(row.Id),
				idconvert.FormatID(row.UserId),
				row.Username,
				row.Module,
				row.Action,
				row.Method,
				row.Path,
				row.ReqBody,
				row.Ip,
				convert.Int64ToString(row.LatencyMs),
				row.Result,
				row.Message,
				convert.TimeToString(row.CreatedAt),
			}); err != nil {
				return "", err
			}
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return "", err
		}
		total += int64(len(list))
		last := list[len(list)-1]
		cursorAt, cursorId = last.CreatedAt, last.Id
		if len(list) < auditmodel.ExportBatchSize {
			break
		}
	}

	sess, _ := authctx.SessionFrom(l.ctx)
	uid, _ := idconvert.ParseID(sess.UserId)
	_ = l.svcCtx.Repo.Audit.CreateOperLog(l.ctx, &auditmodel.OperLog{
		UserId: uid, Username: sess.Username, Module: "audit", Action: "oper_export",
		Method: "GET", Path: "/api/v1/audit/oper_export", Ip: reqmeta.ClientIP(l.ctx),
		Result: "success", Message: "导出操作日志 " + convert.Int64ToString(total) + " 条",
	})
	return "oper_audit.csv", nil
}
