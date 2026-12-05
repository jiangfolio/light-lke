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
	"gorm.io/gorm"
)

type BizRagKbUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagKbUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagKbUpdateLogic {
	return &BizRagKbUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagKbUpdateLogic) BizRagKbUpdate(req *types.BizRagKbUpdateReq) error {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagUpdate); err != nil {
		return err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return errorx.New(400, "知识库 ID 无效")
	}
	base, err := l.svcCtx.Repo.BizRag.FindBaseById(l.ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "知识库不存在")
		}
		return err
	}
	fields := map[string]any{}
	op, _ := idconvert.ParseID(uid)
	fields["updated_by"] = op
	if n := strings.TrimSpace(req.Name); n != "" {
		fields["name"] = n
		fields["description"] = strings.TrimSpace(req.Description)
	}
	if req.Status != "" {
		st, e := convert.Int64FromString(req.Status)
		if e != nil {
			return e
		}
		fields["status"] = st
		// 停用：清库内向量，文档标待处理
		if st == bizknowledge.StatusDisabled && l.svcCtx.RAG != nil {
			_ = l.svcCtx.RAG.DeleteByKb(l.ctx, base.Id)
			_ = l.svcCtx.Repo.BizRag.UpdateFieldsByKb(l.ctx, base.Id, map[string]any{
				"index_status": bizknowledge.IndexPending,
				"index_error":  "",
				"chunk_count":  0,
			})
		}
	}
	return l.svcCtx.Repo.BizRag.UpdateBaseFields(l.ctx, id, fields)
}
