package kb

import (
	"context"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	bizknowledge "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz/knowledge"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BizRagKbCreateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagKbCreateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagKbCreateLogic {
	return &BizRagKbCreateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagKbCreateLogic) BizRagKbCreate(req *types.BizRagKbCreateReq) (*types.IdResp, error) {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagCreate); err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, errorx.New(400, "名称不能为空")
	}
	status := bizknowledge.StatusEnabled
	if req.Status != "" {
		st, e := convert.Int64FromString(req.Status)
		if e != nil {
			return nil, e
		}
		status = st
	}
	op, _ := idconvert.ParseID(uid)
	row := &bizknowledge.Base{
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		Status:      status,
		CreatedBy:   op,
		UpdatedBy:   op,
	}
	if err := l.svcCtx.Repo.BizRag.CreateBase(l.ctx, row); err != nil {
		return nil, err
	}
	return &types.IdResp{Id: idconvert.FormatID(row.Id)}, nil
}
