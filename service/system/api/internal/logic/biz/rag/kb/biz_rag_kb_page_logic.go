package kb

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BizRagKbPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagKbPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagKbPageLogic {
	return &BizRagKbPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagKbPageLogic) BizRagKbPage(req *types.BizRagKbPageReq) (*types.BizRagKbPageResp, error) {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagPage); err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	var statusPtr *int64
	if req.Status != "" {
		v, e := convert.Int64FromString(req.Status)
		if e != nil {
			return nil, e
		}
		statusPtr = &v
	}
	list, total, err := l.svcCtx.Repo.BizRag.PageBase(
		l.ctx, req.Name, statusPtr, pageutil.Offset(page, pageSize), pageSize,
	)
	if err != nil {
		return nil, err
	}
	items := make([]types.BizRagKbItem, 0, len(list))
	for i := range list {
		ids, _ := l.svcCtx.Repo.BizRag.ListIdsByKb(l.ctx, list[i].Id)
		items = append(items, toKbItem(&list[i], int64(len(ids))))
	}
	return &types.BizRagKbPageResp{
		Items:    items,
		Page:     convert.IntToString(page),
		PageSize: convert.IntToString(pageSize),
		Total:    convert.Int64ToString(total),
	}, nil
}
