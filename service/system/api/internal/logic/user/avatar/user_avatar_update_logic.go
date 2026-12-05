package avatar

import (
	"context"
	"errors"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type UserAvatarUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserAvatarUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserAvatarUpdateLogic {
	return &UserAvatarUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// UserAvatarUpdate 仅更新当前登录用户头像 object_key，并尽力清理旧对象。
func (l *UserAvatarUpdateLogic) UserAvatarUpdate(req *types.UserAvatarUpdateReq) error {
	// 1. 解析当前用户
	uid, err := idconvert.ParseID(authctx.UserId(l.ctx))
	if err != nil || uid == 0 {
		return errorx.New(401, "未登录")
	}
	rawKey := strings.TrimSpace(req.Avatar)
	if rawKey == "" {
		return errorx.New(400, "avatar 不能为空")
	}
	objectKey, nErr := storage.NormalizeKey(rawKey)
	if nErr != nil || !strings.HasPrefix(objectKey, "sys/") {
		return errorx.New(400, "头像 object_key 无效")
	}

	// 2. 校验文件归属：本人上传、biz_type=avatar、安全图片类型
	fileRow, err := l.svcCtx.Repo.SysFile.FindByObjectKey(l.ctx, objectKey)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.New(400, "头像文件不存在，请先上传")
		}
		return err
	}
	if fileRow.CreatedBy != uid {
		return errorx.New(403, "无权使用该文件作为头像")
	}
	if fileRow.BizType != "avatar" {
		return errorx.New(400, "请上传 biz_type=avatar 的文件")
	}
	if err := storage.ValidateAvatarUpload(fileRow.OriginalName, fileRow.ContentType); err != nil {
		return err
	}

	// 3. 落库新头像，记录旧 key
	user, err := l.svcCtx.Repo.User.FindById(l.ctx, uid)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errorx.New(404, "用户不存在")
		}
		return err
	}
	oldKey := strings.TrimSpace(user.Avatar)
	if oldKey == objectKey {
		return nil
	}
	if err := l.svcCtx.Repo.User.UpdateAvatar(l.ctx, uid, uid, objectKey); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "更新头像")

	// 4. 尽力硬删旧头像对象与元数据（失败不影响主流程）
	if oldKey != "" && oldKey != objectKey {
		l.cleanupOldAvatar(oldKey)
	}
	return nil
}

func (l *UserAvatarUpdateLogic) cleanupOldAvatar(objectKey string) {
	old, err := l.svcCtx.Repo.SysFile.FindByObjectKey(l.ctx, objectKey)
	if err != nil {
		return
	}
	if store, sErr := l.svcCtx.FileStore.Get(l.ctx); sErr == nil {
		if delErr := store.Delete(l.ctx, objectKey); delErr != nil && !errors.Is(delErr, storage.ErrObjectNotFound) {
			l.Errorf("delete old avatar object: %v", delErr)
		}
	}
	_ = l.svcCtx.Repo.SysFile.Delete(l.ctx, []uint64{old.Id})
}
