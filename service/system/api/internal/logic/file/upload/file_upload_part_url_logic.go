package upload

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileUploadPartUrlLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadPartUrlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadPartUrlLogic {
	return &FileUploadPartUrlLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileUploadPartUrl 校验会话所有者后下发分片 PUT 地址（local HMAC / s3 预签名同形）。
func (l *FileUploadPartUrlLogic) FileUploadPartUrl(req *types.FileUploadPartUrlReq) (resp *types.FileUploadPartUrlResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileUpload); err != nil {
		return nil, err
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if req.ObjectKey == "" || req.UploadId == "" || req.PartNumber == "" {
		return nil, errorx.New(400, "object_key/upload_id/part_number 不能为空")
	}
	partNumber, err := convert.IntFromString(req.PartNumber)
	if err != nil || partNumber < 1 {
		return nil, errorx.New(400, "part_number 无效")
	}
	var size int64
	if req.Size != "" {
		size, err = convert.Int64FromString(req.Size)
		if err != nil || size < 0 {
			return nil, errorx.New(400, "size 无效")
		}
	}
	sess, err := l.svcCtx.Repo.SysFile.FindUploadByUploadId(l.ctx, req.UploadId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "上传会话不存在")
		}
		return nil, err
	}
	if sess.CreatedBy != uid || sess.ObjectKey != req.ObjectKey {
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
	prep, err := store.PreparePart(l.ctx, req.ObjectKey, req.UploadId, partNumber, storage.PartOpts{
		ChunkSHA256: req.ChunkSha256,
		Size:        size,
	})
	if err != nil {
		return nil, storage.MapError(err)
	}
	return &types.FileUploadPartUrlResp{
		UploadUrl: prep.UploadURL,
		Headers:   prep.Headers,
		ExpiresAt: prep.ExpiresAt.UTC().Format(time.RFC3339),
	}, nil
}
