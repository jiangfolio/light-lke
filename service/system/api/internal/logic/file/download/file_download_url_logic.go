package download

import (
	"context"
	"time"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/storage"
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileDownloadUrlLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileDownloadUrlLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileDownloadUrlLogic {
	return &FileDownloadUrlLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileDownloadUrl 按 AccessMode 组装下载地址：public 直链；private 预签名（local HMAC / s3）。
func (l *FileDownloadUrlLogic) FileDownloadUrl(req *types.FileDownloadUrlReq) (resp *types.FileDownloadUrlResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileDownloadURL); err != nil {
		return nil, err
	}
	source, err := filelogic.ParseSource(req.Source)
	if err != nil {
		return nil, err
	}
	id, err := idconvert.ParseID(req.Id)
	if err != nil || id == 0 {
		return nil, errorx.New(400, "id 无效")
	}
	var objectKey string
	if source == filelogic.SourceBiz {
		row, qErr := l.svcCtx.Repo.BizFile.FindById(l.ctx, id)
		if qErr != nil {
			if qErr == gorm.ErrRecordNotFound {
				return nil, errorx.New(404, "文件不存在")
			}
			return nil, qErr
		}
		objectKey = row.ObjectKey
	} else {
		row, qErr := l.svcCtx.Repo.SysFile.FindById(l.ctx, id)
		if qErr != nil {
			if qErr == gorm.ErrRecordNotFound {
				return nil, errorx.New(404, "文件不存在")
			}
			return nil, qErr
		}
		if err := filelogic.AssertCanAccessSysFile(l.ctx, l.svcCtx, row.CreatedBy); err != nil {
			return nil, err
		}
		objectKey = row.ObjectKey
	}

	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	if store.AccessMode() == storage.AccessPublic {
		u := storage.AssemblePublicURL(store, objectKey)
		if u == "" {
			return nil, errorx.New(500, "无法组装公开地址")
		}
		return &types.FileDownloadUrlResp{DownloadUrl: u}, nil
	}
	sec := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyStorageS3PresignExpireSeconds, appcfg.DefaultStorageS3PresignExpireSec)
	expire := time.Duration(sec) * time.Second
	u, pErr := store.PresignGet(l.ctx, objectKey, expire)
	if pErr != nil {
		return nil, storage.MapError(pErr)
	}
	return &types.FileDownloadUrlResp{
		DownloadUrl: u,
		ExpiresAt:   time.Now().UTC().Add(expire).Format(time.RFC3339),
	}, nil
}
