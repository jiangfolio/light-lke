package manage

import (
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"context"
	"errors"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type FileDeleteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFileDeleteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FileDeleteLogic {
	return &FileDeleteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FileDelete 硬删：先删对象再删元数据行；对象不存在仍删库。
func (l *FileDeleteLogic) FileDelete(req *types.FileDeleteReq) error {
	// 1. 权限与入参
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemFileDelete); err != nil {
		return err
	}
	source, err := filelogic.ParseSource(req.Source)
	if err != nil {
		return err
	}
	idStrs, err := batchutil.CapRequestIDs(req.Ids)
	if err != nil {
		return err
	}
	ids, err := idconvert.ParseIDs(idStrs)
	if err != nil || len(ids) == 0 {
		return errorx.New(400, "ids 无效")
	}
	store, err := l.svcCtx.FileStore.Get(l.ctx)
	if err != nil {
		return errorx.New(500, "存储不可用")
	}

	// 2. 先全量鉴权，再删对象，再删库（避免中途 403 留下半删）
	// biz：入口已 Require 删除权限，不套属主/数据范围；sys：须属主或全局
	if source == filelogic.SourceBiz {
		list, qErr := l.svcCtx.Repo.BizFile.ListByIds(l.ctx, ids)
		if qErr != nil {
			return qErr
		}
		for i := range list {
			if delErr := store.Delete(l.ctx, list[i].ObjectKey); delErr != nil && !errors.Is(delErr, storage.ErrObjectNotFound) {
				return storage.MapError(delErr)
			}
		}
		if err := l.svcCtx.Repo.BizFile.Delete(l.ctx, ids); err != nil {
			return err
		}
	} else {
		list, qErr := l.svcCtx.Repo.SysFile.ListByIds(l.ctx, ids)
		if qErr != nil {
			return qErr
		}
		for i := range list {
			if err := filelogic.AssertCanAccessSysFile(l.ctx, l.svcCtx, list[i].CreatedBy); err != nil {
				return err
			}
		}
		for i := range list {
			if delErr := store.Delete(l.ctx, list[i].ObjectKey); delErr != nil && !errors.Is(delErr, storage.ErrObjectNotFound) {
				return storage.MapError(delErr)
			}
		}
		if err := l.svcCtx.Repo.SysFile.Delete(l.ctx, ids); err != nil {
			return err
		}
	}
	operlog.SetSummary(l.ctx, "硬删文件 "+source+" "+convert.Int64ToString(int64(len(ids)))+" 个")
	return nil
}
