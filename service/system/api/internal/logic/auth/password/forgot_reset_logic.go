package password

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/appcfg"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/otp"
	"github.com/jiangbyte/light-gozero/common/passwd"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/model/audit"
	usermodel "github.com/jiangbyte/light-gozero/service/system/api/internal/model/user"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ForgotResetLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewForgotResetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ForgotResetLogic {
	return &ForgotResetLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ForgotReset 凭邮件一次性 token 重置密码并吊销全部会话。
func (l *ForgotResetLogic) ForgotReset(req *types.ForgotResetReq) error {
	ip := reqmeta.ClientIP(l.ctx)
	ua := reqmeta.UserAgent(l.ctx)
	if req.Token == "" || req.NewPassword == "" {
		return errorx.New(400, "重置令牌和新密码不能为空")
	}

	// 1. 解密新密码并做策略校验
	plain, err := l.svcCtx.PwdCipher.Decrypt(req.NewPassword)
	if err != nil {
		return errorx.New(400, "密码密文无效")
	}
	minLen := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordMinLen, appcfg.DefaultPasswordMinLen)
	complexityOn := l.svcCtx.AppConfig.GetBool(l.ctx, appcfg.KeyPasswordComplexityEnabled, appcfg.DefaultPasswordComplexityEnabled)
	if err := passwd.ValidateComplexity(plain, minLen, complexityOn); err != nil {
		return err
	}

	// 2. 消费一次性 token，得到绑定邮箱（链接本身不暴露邮箱）
	email, ok := l.svcCtx.OtpStore.ConsumeToken(l.ctx, otp.SceneResetPassword, "email", req.Token)
	if !ok {
		return errorx.New(400, "重置链接无效或已过期")
	}

	// 3. 查用户；统一失败文案
	user, err := l.svcCtx.Repo.User.FindByEmail(l.ctx, email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return errorx.New(400, "重置链接无效或已过期")
		}
		return err
	}
	if user.Status != 1 {
		return errorx.New(400, "重置链接无效或已过期")
	}

	// 4. 历史密码校验
	histN := l.svcCtx.AppConfig.GetInt(l.ctx, appcfg.KeyPasswordHistoryCount, appcfg.DefaultPasswordHistoryCount)
	if histN <= 0 {
		histN = appcfg.DefaultPasswordHistoryCount
	}
	hashes, err := l.svcCtx.Repo.User.ListRecentPasswordHashes(l.ctx, user.Id, histN)
	if err != nil {
		return err
	}
	check := append([]string{user.PasswordHash}, hashes...)
	if passwd.InHistory(plain, check) {
		return errorx.New(400, "不能使用最近用过的密码")
	}

	newHash, err := passwd.Hash(plain)
	if err != nil {
		return err
	}
	oldHash := user.PasswordHash
	now := time.Now()

	// 5. 短事务：历史 + 列级更新密码
	if err := l.svcCtx.Repo.Transaction(l.ctx, func(tx *model.Repo) error {
		if err := tx.User.AddPasswordHistory(l.ctx, &usermodel.PasswordHistory{
			UserId: user.Id, PasswordHash: oldHash,
		}); err != nil {
			return err
		}
		if err := tx.User.UpdatePassword(l.ctx, user.Id, user.Id, newHash, now, 0); err != nil {
			return err
		}
		return tx.User.TrimPasswordHistory(l.ctx, user.Id, histN)
	}); err != nil {
		return err
	}

	// 6. 强退全部会话 + 审计
	_ = l.svcCtx.SessionStore.DeleteAllByUser(l.ctx, idconvert.FormatID(user.Id))
	l.writeLoginLog(user.Id, user.Username, "success", "找回密码重置成功", ip, ua)
	_ = l.svcCtx.Repo.Audit.CreateOperLog(l.ctx, &audit.OperLog{
		UserId: user.Id, Username: user.Username, Module: "auth", Action: "forgot_reset",
		Method: "POST", Path: "/api/v1/auth/password/forgot/reset", Ip: ip,
		Result: "success", Message: "找回密码重置成功",
	})
	return nil
}

func (l *ForgotResetLogic) writeLoginLog(userId uint64, username, result, message, ip, ua string) {
	row := &audit.LoginLog{
		UserId: userId, Username: username, Ip: ip, UserAgent: ua,
		Result: result, Message: message,
	}
	_ = l.svcCtx.Repo.Audit.CreateLoginLog(l.ctx, row)
}
