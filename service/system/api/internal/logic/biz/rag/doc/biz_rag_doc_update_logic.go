package doc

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
	"gorm.io/gorm"
)

type BizRagDocUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagDocUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagDocUpdateLogic {
	return &BizRagDocUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagDocUpdateLogic) BizRagDocUpdate(req *types.BizRagDocUpdateReq) error {
	uidStr := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uidStr, perm.BizRagUpdate); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "文档 ID 无效")
	}
	doc, err := l.svcCtx.Repo.BizRag.FindById(l.ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "文档不存在")
		}
		return err
	}
	fields := map[string]any{}
	op, _ := idconvert.ParseID(uidStr)
	fields["updated_by"] = op
	if t := strings.TrimSpace(req.Title); t != "" {
		fields["title"] = t
	}
	if req.Status != "" {
		st, e := convert.Int64FromString(req.Status)
		if e != nil {
			return e
		}
		fields["status"] = st
		// 停用时删除向量，避免脏召回；重新启用后需重建索引
		if st == bizknowledge.StatusDisabled && l.svcCtx.RAG != nil {
			_ = l.svcCtx.RAG.DeleteByDoc(l.ctx, doc.Id)
			fields["index_status"] = bizknowledge.IndexPending
			fields["chunk_count"] = 0
		}
	}
	if err := l.svcCtx.Repo.BizRag.UpdateFields(l.ctx, id, fields); err != nil {
		return err
	}
	return nil
}
