package manage

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/common/perm"
	configlogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/config"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ConfigPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConfigPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConfigPageLogic {
	return &ConfigPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ConfigPageLogic) ConfigPage(req *types.ConfigPageReq) (resp *types.ConfigPageResp, err error) {
	// 1. 校验操作权限
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemConfigPage); err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	var status int64
	hasStatus := false
	if req.Status != "" {
		status, err = convert.Int64FromString(req.Status)
		if err != nil {
			return nil, err
		}
		hasStatus = true
	}
	// 未指定分组时排除托管分组；安全分组禁止经通用页点名读取；仅白名单命名分组可点名
	var exclude []string
	if req.GroupName == "" {
		exclude = configlogic.ManagedConfigGroups
	} else if configlogic.IsSecurityConfigGroup(req.GroupName) {
		return nil, errorx.New(403, "请使用安全配置接口查询")
	} else if !configlogic.IsGeneralNamedConfigGroup(req.GroupName) {
		return nil, errorx.New(403, "不支持的配置分组")
	}
	list, total, err := l.svcCtx.Repo.Config.Page(
		l.ctx, req.GroupName, req.ConfigKey, status, hasStatus,
		pageutil.Offset(page, pageSize), pageSize,
		exclude...,
	)
	if err != nil {
		return nil, err
	}
	items := make([]types.ConfigItem, 0, len(list))
	for i := range list {
		items = append(items, *configlogic.ToConfigItem(&list[i]))
	}
	return &types.ConfigPageResp{
		Items: items, Page: convert.Int64ToString(int64(page)), PageSize: convert.Int64ToString(int64(pageSize)), Total: convert.Int64ToString(total),
	}, nil
}

