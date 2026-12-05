package doc

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BizRagDocPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBizRagDocPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BizRagDocPageLogic {
	return &BizRagDocPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BizRagDocPageLogic) BizRagDocPage(req *types.BizRagDocPageReq) (*types.BizRagDocPageResp, error) {
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.BizRagPage); err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	kbId, err := idconvert.ParseID(req.KbId)
	if err != nil || kbId == 0 {
		return nil, errorx.New(400, "知识库 ID 无效")
	}
	var statusPtr, indexPtr *int64
	if req.Status != "" {
		v, e := convert.Int64FromString(req.Status)
		if e != nil {
			return nil, e
		}
		statusPtr = &v
	}
	if req.IndexStatus != "" {
		v, e := convert.Int64FromString(req.IndexStatus)
		if e != nil {
			return nil, e
		}
		indexPtr = &v
	}
	list, total, err := l.svcCtx.Repo.BizRag.Page(
		l.ctx, kbId, req.Title, statusPtr, indexPtr, pageutil.Offset(page, pageSize), pageSize,
	)
	if err != nil {
		return nil, err
	}
	fileIds := make([]uint64, 0, len(list))
	for i := range list {
		if list[i].FileId > 0 {
			fileIds = append(fileIds, list[i].FileId)
		}
	}
	nameById := map[uint64]string{}
	if len(fileIds) > 0 {
		files, e := l.svcCtx.Repo.BizFile.ListByIds(l.ctx, fileIds)
		if e == nil {
			for _, f := range files {
				nameById[f.Id] = f.OriginalName
			}
		}
	}
	items := make([]types.BizRagDocItem, 0, len(list))
	for i := range list {
		items = append(items, toItem(&list[i], nameById[list[i].FileId]))
	}
	return &types.BizRagDocPageResp{
		Items:    items,
		Page:     convert.IntToString(page),
		PageSize: convert.IntToString(pageSize),
		Total:    convert.Int64ToString(total),
	}, nil
}
