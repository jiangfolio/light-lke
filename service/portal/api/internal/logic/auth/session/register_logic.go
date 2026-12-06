package session

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/passwd"
	bizuser "github.com/jiangbyte/light-gozero/service/portal/api/internal/model/biz/user"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/portal/api/internal/types"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

/**
 * 门户自助注册：验证码 → 解密密码 → 策略校验 → 用户名唯一 → 写入 biz_user。
 * 成功后不签发会话，由前端跳转登录页。
 */
func (l *RegisterLogic) Register(req *types.RegisterReq) error {
	username := strings.TrimSpace(req.Username)

	// 1. 校验图形验证码（一次性）
	if !l.svcCtx.CaptchaStore.Verify(l.ctx, req.CaptchaId, req.CaptchaCode) {
		return errorx.New(400, "验证码错误")
	}

	// 2. 基础入参与用户名规则（字母数字下划线，3～32）
	if username == "" || req.Password == "" {
		return errorx.New(400, "用户名和密码不能为空")
	}
	if err := passwd.ValidateUsername(username); err != nil {
		return err
	}

	// 3. 解密密码并校验策略（含禁中文）
	plainPwd, err := l.svcCtx.PwdCipher.Decrypt(req.Password)
	if err != nil {
		return errorx.New(400, "密码密文无效")
	}
	minLen := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordMinLen, appcfg.DefaultPasswordMinLen)
	complexityOn := l.svcCtx.AppConfig.GetBool(l.ctx, appcfg.KeyPasswordComplexityEnabled, appcfg.DefaultPasswordComplexityEnabled)
	if err := passwd.ValidateComplexity(plainPwd, minLen, complexityOn); err != nil {
		return err
	}

	// 4. 用户名唯一
	_, err = l.svcCtx.BizUser.FindByUsername(l.ctx, username)
	if err == nil {
		return errorx.New(400, "用户名已存在")
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	// 5. 落库：随机默认昵称、启用、无需强制改密；主键由数据库自增填充
	hash, err := passwd.Hash(plainPwd)
	if err != nil {
		return err
	}
	now := time.Now()
	return l.svcCtx.BizUser.Create(l.ctx, &bizuser.BizUser{
		Username:           username,
		PasswordHash:       hash,
		Nickname:           randomNickname(),
		Status:             1,
		PasswordChangedAt:  now,
		MustChangePassword: 0,
	})
}

/** 生成随机默认昵称，形如「user_a3f9」。 */
func randomNickname() string {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("user_%d", time.Now().Unix()%10000)
	}
	return fmt.Sprintf("user_%x", b[:])
}
