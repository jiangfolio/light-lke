package code

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
)

type DictByCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDictByCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DictByCodeLogic {
	return &DictByCodeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// DictByCode 公开只读：按编码返回启用中的字典项，供公开页使用。
func (l *DictByCodeLogic) DictByCode(req *types.DictByCodeReq) (resp *types.DictByCodeResp, err error) {
	// 1. 校验 dict_code，避免空编码扫全表
	if req.DictCode == "" {
		return nil, errorx.New(400, "缺少 dict_code")
	}
	// 2. 只读加载启用项（排除类型行）
	list, err := l.svcCtx.Dict.ListEnabledItemsByCode(l.ctx, req.DictCode)
	if err != nil {
		return nil, err
	}
	// 3. 组装 label/value/sort
	items := make([]types.DictByCodeItem, 0, len(list))
	for _, row := range list {
		items = append(items, types.DictByCodeItem{
			Label: row.Label, Value: row.Value, Sort: convert.Int64ToString(row.Sort),
		})
	}
	return &types.DictByCodeResp{Items: items}, nil
}
