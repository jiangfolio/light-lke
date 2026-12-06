package file

import (
	"strings"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	bizfile "github.com/jiangbyte/light-gozero/service/system/api/internal/model/biz/file"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

const (
	SourceSys = "sys"
	SourceBiz = "biz"

	ApiV1Prefix = "/api/v1"
)

func ParseSource(s string) (string, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return SourceSys, nil
	}
	if s != SourceSys && s != SourceBiz {
		return "", errorx.New(400, "source 须为 sys 或 biz")
	}
	return s, nil
}

func ToSysFileInfo(row *sysfile.SysFile, url string) types.FileInfo {
	return types.FileInfo{
		Id:           idconvert.FormatID(row.Id),
		Source:       SourceSys,
		ObjectKey:    row.ObjectKey,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		SizeBytes:    convert.Int64ToString(int64(row.SizeBytes)),
		MerkleSha256: row.MerkleSha256,
		ChunkCount:   convert.Int64ToString(int64(row.ChunkCount)),
		Provider:     row.Provider,
		AccessMode:   row.AccessMode,
		BizType:      row.BizType,
		BizId:        idconvert.FormatID(row.BizId),
		Url:          url,
		CreatedBy:    idconvert.FormatID(row.CreatedBy),
		UpdatedBy:    idconvert.FormatID(row.UpdatedBy),
		CreatedAt:    convert.TimeToString(row.CreatedAt),
		UpdatedAt:    convert.TimeToString(row.UpdatedAt),
	}
}

func ToBizFileInfo(row *bizfile.BizFile, url string) types.FileInfo {
	return types.FileInfo{
		Id:           idconvert.FormatID(row.Id),
		Source:       SourceBiz,
		ObjectKey:    row.ObjectKey,
		OriginalName: row.OriginalName,
		ContentType:  row.ContentType,
		SizeBytes:    convert.Int64ToString(int64(row.SizeBytes)),
		MerkleSha256: row.MerkleSha256,
		ChunkCount:   convert.Int64ToString(int64(row.ChunkCount)),
		Provider:     row.Provider,
		AccessMode:   row.AccessMode,
		BizType:      row.BizType,
		BizId:        idconvert.FormatID(row.BizId),
		Url:          url,
		CreatedBy:    idconvert.FormatID(row.CreatedBy),
		UpdatedBy:    idconvert.FormatID(row.UpdatedBy),
		CreatedAt:    convert.TimeToString(row.CreatedAt),
		UpdatedAt:    convert.TimeToString(row.UpdatedAt),
	}
}
