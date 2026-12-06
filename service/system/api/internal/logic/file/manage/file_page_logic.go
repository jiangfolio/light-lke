package manage

import (
	filelogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/file"
	"context"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/zeromicro/go-zero/core/logx"
)

type FilePageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewFilePageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FilePageLogic {
	return &FilePageLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// FilePage 统一管理分页；source=sys|biz，默认 sys。非全局数据范围仅看本人上传。
func (l *FilePageLogic) FilePage(req *types.FilePageReq) (resp *types.FilePageResp, err error) {
	// 1. 权限、分页与数据范围
	uid := authctx.UserId(l.ctx)
	if err := l.svcCtx.RbacGuard.Require(l.ctx, uid, perm.SystemFilePage); err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	source, err := filelogic.ParseSource(req.Source)
	if err != nil {
		return nil, err
	}
	store, storeErr := l.svcCtx.FileStore.Get(l.ctx)
	if storeErr != nil {
		return nil, errorx.New(500, "存储不可用")
	}
	offset := pageutil.Offset(page, pageSize)
	name := strings.TrimSpace(req.OriginalName)
	key := strings.TrimSpace(req.ObjectKey)
	bizType := strings.TrimSpace(req.BizType)

	// 2. 按来源查表并组装 URL（仅 public）
	// biz：有文件权限即可看全量门户文件，不套数据范围/属主
	// sys：非全局仅看本人上传
	items := make([]types.FileInfo, 0, pageSize)
	var total int64
	if source == filelogic.SourceBiz {
		list, t, qErr := l.svcCtx.Repo.BizFile.Page(l.ctx, name, key, bizType, 0, offset, pageSize)
		if qErr != nil {
			return nil, qErr
		}
		total = t
		for i := range list {
			items = append(items, filelogic.ToBizFileInfo(&list[i], storage.AssemblePublicURL(store, list[i].ObjectKey)))
		}
	} else {
		var ownerOnly uint64
		scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, uid)
		if err != nil {
			return nil, err
		}
		if scope == nil || !scope.All {
			opID, _ := idconvert.ParseID(uid)
			if opID == 0 {
				return nil, errorx.New(401, "未登录")
			}
			ownerOnly = opID
		}
		list, t, qErr := l.svcCtx.Repo.SysFile.Page(l.ctx, name, key, bizType, ownerOnly, offset, pageSize)
		if qErr != nil {
			return nil, qErr
		}
		total = t
		for i := range list {
			items = append(items, filelogic.ToSysFileInfo(&list[i], storage.AssemblePublicURL(store, list[i].ObjectKey)))
		}
	}
	return &types.FilePageResp{
		Items:    items,
		Page:     convert.Int64ToString(int64(page)),
		PageSize: convert.Int64ToString(int64(pageSize)),
		Total:    convert.Int64ToString(total),
	}, nil
}
