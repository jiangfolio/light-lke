package manage

import (
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"context"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type FileDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileDetailLogic {
	return &FileDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileDetail 按 source+id 查元数据，URL 运行时组装。
func (l *FileDetailLogic) FileDetail(req *types.FileDetailReq) (resp *types.FileInfo, err error) {
	// 1. 权限与来源
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileDetail); err != nil {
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
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return nil, errorx.New(500, "存储不可用")
	}

	// 2. 查表；biz 仅依赖入口文件权限，sys 校验属主或全局范围
	if source == filelogic.SourceBiz {
		row, qErr := l.svcCtx.Repo.BizFile.FindById(l.ctx, id)
		if qErr != nil {
			if qErr == gorm.ErrRecordNotFound {
				return nil, errorx.New(404, "文件不存在")
			}
			return nil, qErr
		}
		info := filelogic.ToBizFileInfo(row, storage.AssemblePublicURL(store, row.ObjectKey))
		return &info, nil
	}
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
	info := filelogic.ToSysFileInfo(row, storage.AssemblePublicURL(store, row.ObjectKey))
	return &info, nil
}
