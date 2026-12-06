package manage

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	configmodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/config"
	configlogic "github.com/jiangbyte/light-gozero/service/system/api/internal/logic/config"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ConfigUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConfigUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConfigUpdateLogic {
	return &ConfigUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ConfigUpdate 按 config_key 批量更新 config_value，禁止改 key/value_type。
func (l *ConfigUpdateLogic) ConfigUpdate(req *types.ConfigUpdateReq) error {
	// 1. 校验权限与 items：非空、条数上限、key 去重
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemConfigUpdate); err != nil {
		return err
	}
	if len(req.Items) == 0 {
		return errorx.New(400, "缺少 items")
	}
	if len(req.Items) > batchutil.MaxRequestIDs {
		return errorx.New(400, "单次最多处理 100 条")
	}
	seen := make(map[string]struct{}, len(req.Items))
	keys := make([]string, 0, len(req.Items))
	valueByKey := make(map[string]string, len(req.Items))
	for _, it := range req.Items {
		key := strings.TrimSpace(it.ConfigKey)
		if key == "" {
			return errorx.New(400, "config_key 不能为空")
		}
		if _, ok := seen[key]; ok {
			return errorx.New(400, "配置键重复："+key)
		}
		seen[key] = struct{}{}
		keys = append(keys, key)
		valueByKey[key] = strings.TrimSpace(it.ConfigValue)
	}

	// 2. 按 key 批量加载；缺 key 拒绝（禁止隐式创建）
	rows, err := l.svcCtx.Repo.Config.ListByKeys(l.ctx, keys)
	if err != nil {
		return err
	}
	rowByKey := make(map[string]*configmodel.SysConfig, len(rows))
	for i := range rows {
		rowByKey[rows[i].ConfigKey] = &rows[i]
	}
	for _, key := range keys {
		row, ok := rowByKey[key]
		if !ok {
			return errorx.New(404, "配置不存在："+key)
		}
		// 安全分组须走 /config/security/update
		if configlogic.IsSecurityConfigGroup(row.GroupName) {
			return errorx.New(403, "安全配置请使用安全配置接口更新："+key)
		}
	}

	// 2.1 存储安全字段变更须二次确认
	if configlogic.NeedsStorageSecurityReauth(keys) {
		if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqmeta.ReauthTicket(l.ctx)); err != nil {
			return err
		}
	}

	// 3. 按 value_type 与业务边界校验，组装待写行；密钥空串表示保持原值
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	toSave := make([]*configmodel.SysConfig, 0, len(keys))
	for _, key := range keys {
		row := rowByKey[key]
		value := valueByKey[key]
		if configlogic.IsSecretConfigKey(key) && value == "" {
			continue
		}
		if configlogic.IsSecretConfigKey(key) && strings.HasPrefix(value, "****") {
			return errorx.New(400, "请重新输入完整密钥，勿提交掩码值："+key)
		}
		if err := configlogic.ValidateConfigValue(row.ValueType, value); err != nil {
			return err
		}
		if err := configlogic.ValidateConfigBounds(row.ConfigKey, row.ValueType, value); err != nil {
			return err
		}
		if err := configlogic.ValidateConfigEnums(row.ConfigKey, value); err != nil {
			return err
		}
		row.ConfigValue = value
		row.UpdatedBy = op
		toSave = append(toSave, row)
		valueByKey[key] = value
	}
	if len(toSave) == 0 {
		return nil
	}
	if err := configlogic.ValidateStorageAccessMode(l.ctx, l.svcCtx, valueByKey); err != nil {
		return err
	}
	if err := configlogic.ValidateStorageProviderSecrets(l.ctx, l.svcCtx, valueByKey); err != nil {
		return err
	}

	// 4. 短事务批量落库；事务外失效缓存
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		for _, row := range toSave {
			if err := tx.Config.Save(l.ctx, row); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	// 5. 推进共享 Redis 配置代际，system/portal 下次读取立即回源
	if err := l.svcCtx.AppConfig.Invalidate(l.ctx); err != nil {
		return errorx.New(500, "配置已保存但缓存失效失败，请重试保存")
	}
	operlog.SetSummary(l.ctx, "批量更新配置 "+convert.Int64ToString(int64(len(toSave)))+" 项")
	return nil
}

