package avatar

import (
	"context"
	"errors"
	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/storage"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ProfileAvatarUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewProfileAvatarUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileAvatarUpdateLogic {
	return &ProfileAvatarUpdateLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// ProfileAvatarUpdate 仅更新当前门户用户头像 object_key，并尽力清理旧对象。
func (l *ProfileAvatarUpdateLogic) ProfileAvatarUpdate(req *types.ProfileAvatarUpdateReq) error {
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
	if nErr != nil || !strings.HasPrefix(objectKey, "biz/") {
		return errorx.New(400, "头像 object_key 无效")
	}

	// 2. 校验文件归属：本人上传、biz_type=avatar、安全图片类型
	fileRow, err := l.svcCtx.BizFile.FindByObjectKey(l.ctx, objectKey)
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

	// 3. 落库新头像
	user, err := l.svcCtx.BizUser.FindById(l.ctx, uid)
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
	if err := l.svcCtx.BizUser.UpdateAvatar(l.ctx, uid, uid, objectKey); err != nil {
		return err
	}

	// 4. 尽力硬删旧头像
	if oldKey != "" && oldKey != objectKey {
		l.cleanupOldAvatar(oldKey)
	}
	return nil
}

func (l *ProfileAvatarUpdateLogic) cleanupOldAvatar(objectKey string) {
	old, err := l.svcCtx.BizFile.FindByObjectKey(l.ctx, objectKey)
	if err != nil {
		return
	}
	if store, sErr := l.svcCtx.FileStore.Get(l.ctx); sErr == nil {
		if delErr := store.Delete(l.ctx, objectKey); delErr != nil && !errors.Is(delErr, storage.ErrObjectNotFound) {
			l.Errorf("delete old avatar object: %v", delErr)
		}
	}
	_ = l.svcCtx.BizFile.DeleteByIds(l.ctx, []uint64{old.Id})
}
