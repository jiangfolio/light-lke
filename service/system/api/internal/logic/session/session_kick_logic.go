package session

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/operlog"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/reauth"
	"github.com/jiangbyte/light-gozero/common/reqmeta"
	sess "github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type SessionKickLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSessionKickLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionKickLogic {
	return &SessionKickLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SessionKick 强退单 token（按 id）或该用户全部会话。
func (l *SessionKickLogic) SessionKick(req *types.SessionKickReq) error {
	// 1. 权限与二次确认
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemSessionKick); err != nil {
		return err
	}
	if err := reauth.Require(l.ctx, l.svcCtx.ReauthStore, reqmeta.ReauthTicket(l.ctx)); err != nil {
		return err
	}
	if req.UserId == "" {
		return errorx.New(400, "user_id 不能为空")
	}
	// 2. 目标须在可管范围；admin 另拦保护账号
	if err := assertSessionTargetAccess(l.ctx, l.svcCtx, req.Realm, req.UserId); err != nil {
		return err
	}
	realmTrim := strings.TrimSpace(req.Realm)
	if realmTrim == sess.RealmAdmin || realmTrim == "" {
		tid, _ := idconvert.ParseID(req.UserId)
		if err := privceil.AssertCanMutateUser(l.ctx, l.svcCtx, authctx.UserId(l.ctx), tid, true); err != nil {
			return err
		}
	}
	store, realm, err := pickStore(l.svcCtx, req.Realm)
	if err != nil {
		return err
	}

	// 3. 有 token_id 则踢单条；否则吊销该用户全部
	tokenID := strings.TrimSpace(req.TokenId)
	if tokenID != "" {
		if err := store.DeleteByUserAndID(l.ctx, req.UserId, tokenID); err != nil {
			return errorx.New(404, "令牌不存在或已失效")
		}
		operlog.SetSummary(l.ctx, "强退会话令牌 "+realm+"/"+req.UserId)
		return nil
	}
	if err := store.DeleteAllByUser(l.ctx, req.UserId); err != nil {
		return err
	}
	operlog.SetSummary(l.ctx, "强退用户全部会话 "+realm+"/"+req.UserId)
	return nil
}
