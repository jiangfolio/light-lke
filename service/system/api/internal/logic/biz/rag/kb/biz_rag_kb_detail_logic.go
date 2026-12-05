package kb

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type BizRagKbDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagKbDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagKbDetailLogic {
	return &BizRagKbDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagKbDetailLogic) BizRagKbDetail(req *types.BizRagKbDetailReq) (*types.BizRagKbItem, error) {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagDetail); err != nil {
		return nil, err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "知识库 ID 无效")
	}
	base, err := l.svcCtx.Repo.BizRag.FindBaseById(l.ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "知识库不存在")
		}
		return nil, err
	}
	ids, _ := l.svcCtx.Repo.BizRag.ListIdsByKb(l.ctx, id)
	item := toKbItem(base, int64(len(ids)))
	return &item, nil
}
