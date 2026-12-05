package doc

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

type BizRagDocDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagDocDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagDocDeleteLogic {
	return &BizRagDocDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagDocDeleteLogic) BizRagDocDelete(req *types.BizRagDocIdReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagDelete); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "文档 ID 无效")
	}
	if _, err := l.svcCtx.Repo.BizRag.FindById(l.ctx, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "文档不存在")
		}
		return err
	}
	if l.svcCtx.RAG != nil {
		_ = l.svcCtx.RAG.DeleteByDoc(l.ctx, id)
	}
	return l.svcCtx.Repo.BizRag.Delete(l.ctx, id)
}
