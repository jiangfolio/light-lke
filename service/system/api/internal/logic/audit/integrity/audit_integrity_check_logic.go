package integrity

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type AuditIntegrityCheckLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAuditIntegrityCheckLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AuditIntegrityCheckLogic {
	return &AuditIntegrityCheckLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// AuditIntegrityCheck 抽检近期审计哈希链完整性。
func (l *AuditIntegrityCheckLogic) AuditIntegrityCheck(req *types.AuditIntegrityCheckReq) (*types.AuditIntegrityCheckResp, error) {
	// 1. 权限：仅审计完整性
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemAuditIntegrity); err != nil {
		return nil, err
	}
	// 2. 解析抽检条数
	limit := 200
	if req.Limit != "" {
		if n, err := convert.IntFromString(req.Limit); err == nil && n > 0 && n <= 2000 {
			limit = n
		}
	}
	// 3. 执行巡检；查询失败不得报完整
	res, err := l.svcCtx.Repo.Audit.CheckIntegrity(l.ctx, limit)
	if err != nil {
		return nil, err
	}
	operlog.SetSummary(l.ctx, "审计完整性巡检")
	return &types.AuditIntegrityCheckResp{
		LoginOk: convert.Flag01(res.LoginOK), OperOk: convert.Flag01(res.OperOK),
		LoginChecked: convert.IntToString(res.LoginChecked),
		OperChecked:  convert.IntToString(res.OperChecked),
		Message:      res.Message,
	}, nil
}
