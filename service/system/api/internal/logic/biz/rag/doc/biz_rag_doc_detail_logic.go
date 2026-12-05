package doc

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type BizRagDocDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagDocDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagDocDetailLogic {
	return &BizRagDocDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagDocDetailLogic) BizRagDocDetail(req *types.BizRagDocDetailReq) (*types.BizRagDocDetailResp, error) {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagDetail); err != nil {
		return nil, err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "文档 ID 无效")
	}
	// 1. 读文档元数据
	doc, err := l.svcCtx.Repo.BizRag.FindById(l.ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "文档不存在")
		}
		return nil, err
	}
	fileName := ""
	if doc.FileId > 0 {
		if f, e := l.svcCtx.Repo.BizFile.FindById(l.ctx, doc.FileId); e == nil {
			fileName = f.OriginalName
		}
	}
	item := toItem(doc, fileName)
	resp := &types.BizRagDocDetailResp{
		Doc:    item,
		Chunks: []types.BizRagChunkItem{},
	}
	// 2. 从 Milvus 拉取该文档分块文本，供详情展示
	if l.svcCtx.RAG != nil {
		rows, qErr := l.svcCtx.RAG.ListByDoc(l.ctx, doc.Id, 100)
		if qErr != nil {
			l.Errorf("list chunks doc=%d: %v", doc.Id, qErr)
		} else {
			chunks := make([]types.BizRagChunkItem, 0, len(rows))
			for _, row := range rows {
				chunks = append(chunks, types.BizRagChunkItem{
					Id:      row.ID,
					Index:   convert.IntToString(row.Index),
					Content: row.Content,
				})
			}
			resp.Chunks = chunks
		}
	}
	return resp, nil
}
