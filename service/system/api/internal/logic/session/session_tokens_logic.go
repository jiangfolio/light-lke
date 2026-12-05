package session

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"strings"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	sess "github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type SessionTokensLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSessionTokensLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionTokensLogic {
	return &SessionTokensLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SessionTokens 列出某用户当前有效令牌（仅 id/masked，不含明文）。
func (l *SessionTokensLogic) SessionTokens(req *types.SessionTokensReq) (resp *types.SessionTokensResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemSessionTokens); err != nil {
		return nil, err
	}
	if req.UserId == "" {
		return nil, errorx.New(400, "user_id 不能为空")
	}
	if err := assertSessionTargetAccess(l.ctx, l.svcCtx, req.Realm, req.UserId); err != nil {
		return nil, err
	}
	realmTrim := strings.TrimSpace(req.Realm)
	if realmTrim == sess.RealmAdmin || realmTrim == "" {
		tid, _ := idconvert.ParseID(req.UserId)
		if err := privceil.AssertCanMutateUser(l.ctx, l.svcCtx, authctx.UserId(l.ctx), tid, true); err != nil {
			return nil, err
		}
	}
	store, _, err := pickStore(l.svcCtx, req.Realm)
	if err != nil {
		return nil, err
	}
	tokens, err := store.ListTokensByUser(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	items := make([]types.SessionTokenItem, 0, len(tokens))
	for _, t := range tokens {
		items = append(items, types.SessionTokenItem{
			Id:        t.ID,
			Masked:    t.Masked,
			Ip:        t.Info.Ip,
			UserAgent: t.Info.UserAgent,
			LoginAt:   convert.UnixToString(t.Info.LoginAt),
		})
	}
	return &types.SessionTokensResp{Items: items}, nil
}
