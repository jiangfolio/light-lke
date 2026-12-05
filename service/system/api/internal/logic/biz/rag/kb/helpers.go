package kb

import (
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	bizknowledge "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz/knowledge"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

func toKbItem(base *bizknowledge.Base, docCount int64) types.BizRagKbItem {
	return types.BizRagKbItem{
		Id:          idconvert.FormatID(base.Id),
		Name:        base.Name,
		Description: base.Description,
		Status:      convert.Int64ToString(base.Status),
		DocCount:    convert.Int64ToString(docCount),
		CreatedBy:   idconvert.FormatID(base.CreatedBy),
		UpdatedBy:   idconvert.FormatID(base.UpdatedBy),
		CreatedAt:   convert.TimeToString(base.CreatedAt),
		UpdatedAt:   convert.TimeToString(base.UpdatedAt),
	}
}
