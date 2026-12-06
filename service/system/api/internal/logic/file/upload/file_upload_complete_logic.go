package upload

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileUploadCompleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadCompleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadCompleteLogic {
	return &FileUploadCompleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileUploadComplete 合并分片并写入 sys_file 元数据（仅 object_key，不存 URL）。
func (l *FileUploadCompleteLogic) FileUploadComplete(req *types.FileUploadCompleteReq) (resp *types.FileUploadCompleteResp, err error) {
	// 1. 权限与会话归属
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileUpload); err != nil {
		return nil, err
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if req.ObjectKey == "" || req.UploadId == "" {
		return nil, errorx.New(400, "object_key 与 upload_id 不能为空")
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

	// 2. 解析客户端分片（S3 需 ETag）
	parts := make([]storage.PartResult, 0, len(req.Parts))
	for _, p := range req.Parts {
		n, convErr := convert.IntFromString(p.PartNumber)
		if convErr != nil || n < 1 {
			return nil, errorx.New(400, "parts.part_number 无效")
		}
		var size int64
		if p.Size != "" {
			size, convErr = convert.Int64FromString(p.Size)
			if convErr != nil {
				return nil, errorx.New(400, "parts.size 无效")
			}
		}
		parts = append(parts, storage.PartResult{
			PartNumber: n,
			Size:       size,
			SHA256:     p.Sha256,
			ETag:       p.Etag,
		})
	}

	// 3. Complete 存储对象
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	info, err := store.Complete(l.ctx, req.ObjectKey, req.UploadId, parts, req.MerkleSha256)
	if err != nil {
		return nil, storage.MapError(err)
	}

	// 4. 短事务：落库元数据 + CAS 会话状态；行级 access_mode 对齐当前 Store AccessMode
	accessMode := store.AccessMode()
	if accessMode != storage.AccessPublic {
		accessMode = storage.AccessPrivate
	}
	row := &sysfile.SysFile{
		ObjectKey: sess.ObjectKey, OriginalName: sess.OriginalName, ContentType: sess.ContentType,
		SizeBytes: uint64(info.Size), MerkleSha256: info.Integrity.MerkleSHA256, ChunkCount: info.Integrity.ChunkCount,
		Provider: store.Provider(), AccessMode: accessMode, BizType: sess.BizType, BizId: sess.BizId,
		CreatedBy: uid, UpdatedBy: uid,
	}
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.SysFile.Create(l.ctx, row); err != nil {
			return err
		}
		ok, e := tx.SysFile.CasUploadStatus(l.ctx, req.UploadId, sysfile.UploadStatusUploading, sysfile.UploadStatusCompleted)
		if e != nil {
			return e
		}
		if !ok {
			return errorx.New(409, "上传会话状态不允许此操作")
		}
		return nil
	}); err != nil {
		return nil, err
	}

	operlog.SetSummary(l.ctx, "完成文件上传 "+sess.OriginalName)
	return &types.FileUploadCompleteResp{
		Id:           idconvert.FormatID(row.Id),
		ObjectKey:    info.Key,
		Size:         convert.Int64ToString(info.Size),
		MerkleSha256: info.Integrity.MerkleSHA256,
		ChunkCount:   convert.IntToString(info.Integrity.ChunkCount),
		Url:          storage.AssemblePublicURL(store, info.Key),
	}, nil
}
