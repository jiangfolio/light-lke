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

type BizRagKbDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagKbDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagKbDeleteLogic {
	return &BizRagKbDeleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagKbDeleteLogic) BizRagKbDelete(req *types.BizRagKbIdReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagDelete); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "知识库 ID 无效")
	}
	if _, err := l.svcCtx.Repo.BizRag.FindBaseById(l.ctx, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "知识库不存在")
		}
		return err
	}
	// 1. 清向量 2. 删文档行 3. 删库（不解绑对象存储）
	if l.svcCtx.RAG != nil {
		_ = l.svcCtx.RAG.DeleteByKb(l.ctx, id)
	}
	_ = l.svcCtx.Repo.BizRag.DeleteByKb(l.ctx, id)
	return l.svcCtx.Repo.BizRag.DeleteBase(l.ctx, id)
}
