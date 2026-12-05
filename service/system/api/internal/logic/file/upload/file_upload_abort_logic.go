package upload

import (
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/sysfile"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileUploadAbortLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileUploadAbortLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileUploadAbortLogic {
	return &FileUploadAbortLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileUploadAbort 中止上传并清理临时分片。
func (l *FileUploadAbortLogic) FileUploadAbort(req *types.FileUploadAbortReq) error {
	// 1. 权限与会话归属
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileUpload); err != nil {
		return err
	}
	uid, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if req.ObjectKey == "" || req.UploadId == "" {
		return errorx.New(400, "object_key 与 upload_id 不能为空")
	}
	sess, err := l.svcCtx.Repo.SysFile.FindUploadByUploadId(l.ctx, req.UploadId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(404, "上传会话不存在")
		}
		return err
	}
	if sess.CreatedBy != uid || sess.ObjectKey != req.ObjectKey {
		return errorx.New(403, "无权操作该上传会话")
	}

	// 2. 先 CAS 抢状态，再清存储临时分片
	ok, err := l.svcCtx.Repo.SysFile.CasUploadStatus(l.ctx, req.UploadId, sysfile.UploadStatusUploading, sysfile.UploadStatusAborted)
	if err != nil {
		return err
	}
	if !ok {
		return errorx.New(409, "上传会话状态不允许此操作")
	}
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return errorx.New(500, "存储不可用")
	}
	if err := store.Abort(l.ctx, req.ObjectKey, req.UploadId); err != nil {
		return storage.MapError(err)
	}
	operlog.SetSummary(l.ctx, "中止文件上传 "+sess.OriginalName)
	return nil
}
