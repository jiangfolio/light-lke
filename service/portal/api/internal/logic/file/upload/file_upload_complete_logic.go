package upload

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/storage"
	bizfile "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/file"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileUploadCompleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadCompleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadCompleteLogic {
	return &FileUploadCompleteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// FileUploadComplete 合并分片并写入 biz_file；会话状态 CAS，仅 avatar 可公开。
func (l *FileUploadCompleteLogic) FileUploadComplete(req *types.FileUploadCompleteReq) (resp *types.FileUploadCompleteResp, err error) {
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if req.ObjectKey == "" || req.UploadId == "" {
		return nil, errorx.New(400, "object_key 与 upload_id 不能为空")
	}
	sess, err := l.svcCtx.BizFile.FindUploadByUploadId(l.ctx, req.UploadId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.New(404, "上传会话不存在")
		}
		return nil, err
	}
	if sess.CreatedBy != uid || sess.ObjectKey != req.ObjectKey {
		return nil, errorx.New(403, "无权操作该上传会话")
	}
	if sess.Status != bizfile.UploadStatusUploading {
		return nil, errorx.New(409, "上传会话状态不允许此操作")
	}
	if time.Now().After(sess.ExpireAt) {
		return nil, errorx.New(410, "上传会话已过期")
	}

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
		parts = append(parts, storage.PartResult{PartNumber: n, Size: size, SHA256: p.Sha256, ETag: p.Etag})
	}

	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	info, err := store.Complete(l.ctx, req.ObjectKey, req.UploadId, parts, req.MerkleSha256)
	if err != nil {
		return nil, storage.MapError(err)
	}

	// 行级 access_mode 对齐 Store；/file/public 仍仅放行 avatar
	accessMode := store.AccessMode()
	if accessMode != storage.AccessPublic {
		accessMode = storage.AccessPrivate
	}
	row := &bizfile.BizFile{
		ObjectKey: sess.ObjectKey, OriginalName: sess.OriginalName, ContentType: sess.ContentType,
		SizeBytes: uint64(info.Size), MerkleSha256: info.Integrity.MerkleSHA256, ChunkCount: info.Integrity.ChunkCount,
		Provider: store.Provider(), AccessMode: accessMode, BizType: sess.BizType, BizId: sess.BizId,
		CreatedBy: uid, UpdatedBy: uid,
	}
	// 短事务：落库元数据 + CAS 会话状态，防与 abort 竞态
	if err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		repo := bizfile.NewRepo(tx)
		if err := repo.Create(l.ctx, row); err != nil {
			return err
		}
		ok, e := repo.CasUploadStatus(l.ctx, req.UploadId, bizfile.UploadStatusUploading, bizfile.UploadStatusCompleted)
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
		Id: idconvert.FormatID(row.Id), ObjectKey: info.Key, Size: convert.Int64ToString(info.Size),
		MerkleSha256: info.Integrity.MerkleSHA256, ChunkCount: convert.IntToString(info.Integrity.ChunkCount),
		Url: storage.AssemblePublicURL(store, info.Key),
	}, nil
}
