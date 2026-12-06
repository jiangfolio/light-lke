// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package download

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/demoservice/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/demoservice/api/internal/types"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/zeromicro/go-zero/core/logx"
)

type FileHeadLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileHeadLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileHeadLogic {
	return &FileHeadLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileHead 查询已完成对象元信息。
func (l *FileHeadLogic) FileHead(req *types.FileHeadReq) (resp *types.FileHeadResp, err error) {
	// 1. 入参校验
	if req.Key == "" {
		return nil, errorx.New(400, "key 不能为空")
	}
	store := l.svcCtx.FileStore

	// 2. Head 对象
	info, err := store.Head(l.ctx, req.Key)
	if err != nil {
		return nil, storage.MapError(err)
	}

	// 3. 组装响应
	resp = &types.FileHeadResp{
		Key:          info.Key,
		Size:         convert.Int64ToString(info.Size),
		MerkleSha256: info.Integrity.MerkleSHA256,
		ChunkCount:   convert.IntToString(info.Integrity.ChunkCount),
	}
	if store.AccessMode() == storage.AccessPublic {
		if u, uErr := store.PublicURL(info.Key); uErr == nil {
			resp.PublicUrl = u
			resp.DownloadUrl = u
		}
	} else if store.Capabilities().PresignGet {
		if u, uErr := store.PresignGet(l.ctx, info.Key, time.Minute); uErr == nil {
			resp.DownloadUrl = u
		}
	}
	return resp, nil
}
