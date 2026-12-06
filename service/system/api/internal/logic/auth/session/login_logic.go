package session

import (
	"context"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/otp"
	"github.com/jiangbyte/light-gozero/common/passwd"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/audit"
	usermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// Login 一步登录：账密或邮箱验证码。
func (l *LoginLogic) Login(req *types.LoginReq) (resp *types.LoginResp, err error) {
	ip := reqmeta.ClientIP(l.ctx)
	ua := reqmeta.UserAgent(l.ctx)
	loginType := strings.TrimSpace(req.LoginType)
	if loginType == "" {
		loginType = "password"
	}
	switch loginType {
	case "password":
		return l.loginByPassword(req, ip, ua)
	case "email_otp":
		return l.loginByEmailOTP(req, ip, ua)
	default:
		return nil, errorx.New(400, "不支持的登录方式")
	}
}

func (l *LoginLogic) loginByPassword(req *types.LoginReq, ip, ua string) (*types.LoginResp, error) {
	// 1. 校验图形验证码
	if !l.svcCtx.CaptchaStore.Verify(l.ctx, req.CaptchaId, req.CaptchaCode) {
		l.writeLoginLog(0, req.Username, "fail", "验证码错误", ip, ua)
		return nil, errorx.New(400, "验证码错误")
	}
	// 2. 解密密码密文
	plainPwd, err := l.svcCtx.PwdCipher.Decrypt(req.Password)
	if err != nil {
		l.writeLoginLog(0, req.Username, "fail", "密码密文无效", ip, ua)
		return nil, errorx.New(400, "密码密文无效")
	}
	// 3. 查用户
	user, err := l.svcCtx.Repo.User.FindByUsername(l.ctx, req.Username)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			l.writeLoginLog(0, req.Username, "fail", "用户名或密码错误", ip, ua)
			return nil, errorx.New(401, "用户名或密码错误")
		}
		return nil, err
	}
	if user.Status != 1 {
		l.writeLoginLog(user.Id, user.Username, "fail", "账号已停用", ip, ua)
		return nil, errorx.New(401, "用户名或密码错误")
	}
	// 4. 锁定检查
	now := time.Now()
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		l.writeLoginLog(user.Id, user.Username, "locked", "账号已锁定", ip, ua)
		return nil, errorx.New(401, "用户名或密码错误")
	}
	// 5. 校验密码
	if !passwd.Match(user.PasswordHash, plainPwd) {
		locked, err := l.onAuthFail(user, now)
		if err != nil {
			return nil, err
		}
		if locked {
			l.writeLoginLog(user.Id, user.Username, "locked", "连续登录失败，账号已锁定", ip, ua)
		} else {
			l.writeLoginLog(user.Id, user.Username, "fail", "用户名或密码错误", ip, ua)
		}
		return nil, errorx.New(401, "用户名或密码错误")
	}
	return l.issueSession(user, now, ip, ua, "账密登录成功")
}

func (l *LoginLogic) loginByEmailOTP(req *types.LoginReq, ip, ua string) (*types.LoginResp, error) {
	// 1. 图形验证码（与账密登录一致）
	if !l.svcCtx.CaptchaStore.Verify(l.ctx, req.CaptchaId, req.CaptchaCode) {
		l.writeLoginLog(0, req.Email, "fail", "验证码错误", ip, ua)
		return nil, errorx.New(400, "验证码错误")
	}
	email := otp.NormalizeEmail(req.Email)
	channel := otp.NormalizeChannel(req.Channel)
	if !otp.ValidEmail(email) {
		return nil, errorx.New(400, "邮箱格式不正确")
	}
	if req.OtpCode == "" {
		return nil, errorx.New(400, "请输入验证码")
	}
	// 2. 查用户；不存在统一失败，防枚举
	user, err := l.svcCtx.Repo.User.FindByEmail(l.ctx, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			l.writeLoginLog(0, email, "fail", "邮箱或验证码错误", ip, ua)
			return nil, errorx.New(401, "邮箱或验证码错误")
		}
		return nil, err
	}
	if user.Status != 1 {
		l.writeLoginLog(user.Id, user.Username, "fail", "账号已停用", ip, ua)
		return nil, errorx.New(401, "邮箱或验证码错误")
	}
	now := time.Now()
	if user.LockedUntil != nil && user.LockedUntil.After(now) {
		l.writeLoginLog(user.Id, user.Username, "locked", "账号已锁定", ip, ua)
		return nil, errorx.New(401, "邮箱或验证码错误")
	}
	// 3. 校验 OTP
	if !l.svcCtx.OtpStore.Verify(l.ctx, otp.SceneLogin, channel, email, req.OtpCode) {
		locked, err := l.onAuthFail(user, now)
		if err != nil {
			return nil, err
		}
		if locked {
			l.writeLoginLog(user.Id, user.Username, "locked", "连续登录失败，账号已锁定", ip, ua)
		} else {
			l.writeLoginLog(user.Id, user.Username, "fail", "邮箱或验证码错误", ip, ua)
		}
		return nil, errorx.New(401, "邮箱或验证码错误")
	}
	return l.issueSession(user, now, ip, ua, "邮箱验证码登录成功")
}

func (l *LoginLogic) issueSession(user *usermodel.SysUser, now time.Time, ip, ua, msg string) (*types.LoginResp, error) {
	// 1. 列级清失败计数，判断强制改密/过期
	mustChange := user.MustChangePassword == 1 || passwd.Expired(user.PasswordChangedAt, l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordExpireDays, appcfg.DefaultPasswordExpireDays), now)
	mustFlag := int64(0)
	if mustChange {
		mustFlag = 1
	}
	_ = l.svcCtx.Repo.User.ClearFailLock(l.ctx, user.Id, user.Id, mustFlag)

	// 2. 签发会话
	uid := idconvert.FormatID(user.Id)
	token, err := l.svcCtx.SessionStore.Create(l.ctx, session.Info{
		UserId: uid, Username: user.Username, Nickname: user.Nickname, OrgId: idconvert.FormatID(user.OrgId),
		Realm: session.RealmAdmin, Ip: ip, UserAgent: ua,
		MustChangePassword: mustChange,
	})
	if err != nil {
		return nil, err
	}

	// 3. 刷掉登录前遗留的菜单/权限缓存，保证本次会话拉资源走库
	l.svcCtx.RbacGuard.InvalidateUser(l.ctx, uid)

	// 4. 写登录成功审计并返回
	l.writeLoginLog(user.Id, user.Username, "success", msg, ip, ua)
	return &types.LoginResp{
		Token:              token,
		MustChangePassword: convert.Flag01(mustChange),
		User: types.LoginUser{
			Id: uid, Username: user.Username, Nickname: user.Nickname,
			Avatar: user.Avatar, OrgId: idconvert.FormatID(user.OrgId), Email: convert.DerefString(user.Email),
		},
	}, nil
}

func (l *LoginLogic) onAuthFail(user *usermodel.SysUser, now time.Time) (locked bool, err error) {
	maxFail := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyMaxFailAttempts, appcfg.DefaultMaxFailAttempts)
	if maxFail <= 0 {
		maxFail = appcfg.DefaultMaxFailAttempts
	}
	lockMin := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyLockMinutes, appcfg.DefaultLockMinutes)
	if lockMin <= 0 {
		lockMin = appcfg.DefaultLockMinutes
	}
	until := now.Add(time.Duration(lockMin) * time.Minute)
	locked, err = l.svcCtx.Repo.User.IncrFailCount(l.ctx, user.Id, user.Id, maxFail, until)
	if err != nil {
		return false, err
	}
	if locked {
		_ = l.svcCtx.SessionStore.DeleteAllByUser(l.ctx, idconvert.FormatID(user.Id))
	}
	return locked, nil
}

func (l *LoginLogic) writeLoginLog(userId uint64, username, result, message, ip, ua string) {
	row := &audit.LoginLog{
		UserId: userId, Username: username, Ip: ip, UserAgent: ua,
		Result: result, Message: message,
	}
	if err := l.svcCtx.Repo.Audit.CreateLoginLog(l.ctx, row); err != nil {
		l.Errorf("write login log: %v", err)
	}
}
