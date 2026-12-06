package upload

import (
	"context"
	"io"
	"time"

	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FilePutPartLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFilePutPartLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FilePutPartLogic {
	return &FilePutPartLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FilePutPart 接收签名 URL 分片流（无登录态）；会话归属在 part/url 签发时已校验。
func (l *FilePutPartLogic) FilePutPart(key, uploadID string, partNumber int, size int64, chunkSHA256 string, body io.Reader) (*types.FilePutPartResp, error) {
	if key == "" || uploadID == "" || partNumber < 1 || size <= 0 || chunkSHA256 == "" {
		return nil, errorx.New(400, "分片参数不完整")
	}
	sess, err := l.svcCtx.Repo.SysFile.FindUploadByUploadId(l.ctx, uploadID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "上传会话不存在")
		}
		return nil, err
	}
	if sess.ObjectKey != key {
		return nil, errorx.New(403, "无权操作该上传会话")
	}
	if sess.Status != sysfile.UploadStatusUploading {
		return nil, errorx.New(409, "上传会话状态不允许此操作")
	}
	if time.Now().After(sess.ExpireAt) {
		return nil, errorx.New(410, "上传会话已过期")
	}

	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	if !store.Capabilities().ServerPutPart {
		return nil, errorx.New(400, "当前存储不支持服务端收流分片")
	}
	res, err := store.PutPart(l.ctx, key, uploadID, partNumber, body, size, chunkSHA256)
	if err != nil {
		return nil, storage.MapError(err)
	}
	return &types.FilePutPartResp{
		PartNumber: convert.IntToString(res.PartNumber),
		Size:       convert.Int64ToString(res.Size),
		Sha256:     res.SHA256,
	}, nil
}
