package session

import (
	"context"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/batchutil"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/pageutil"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/common/session"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/datascope"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type SessionPageLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSessionPageLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionPageLogic {
	return &SessionPageLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// SessionPage 按 realm 分页列出在线用户会话聚合；admin 受数据范围约束。
func (l *SessionPageLogic) SessionPage(req *types.SessionPageReq) (resp *types.SessionPageResp, err error) {
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemSessionPage); err != nil {
		return nil, err
	}
	store, realm, err := pickStore(l.svcCtx, req.Realm)
	if err != nil {
		return nil, err
	}
	page, pageSize, err := pageutil.Parse(req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}
	offset := pageutil.Offset(page, pageSize)
	kw := strings.TrimSpace(req.Username)

	// 1. admin 解析数据范围；全局可走 Redis 索引分页，非全局需先过滤再切页
	var users []session.OnlineUser
	var total int64
	if realm == session.RealmAdmin {
		users, total, err = l.pageAdminScoped(store, offset, pageSize, kw)
	} else {
		// biz：与 kick 一致，持门户用户分页权限即可看全量门户会话
		if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.BizUserPage); err != nil {
			return nil, errorx.New(403, "无门户会话管理权限")
		}
		users, total, err = store.PageOnlineUsers(l.ctx, offset, pageSize, kw)
	}
	if err != nil {
		return nil, err
	}

	// 2. 组装当前页
	items := make([]types.SessionItem, 0, len(users))
	for _, u := range users {
		items = append(items, types.SessionItem{
			UserId:     u.UserId,
			Username:   u.Username,
			Nickname:   u.Nickname,
			Ip:         u.Ip,
			Location:   "-",
			LoginAt:    convert.UnixToString(u.LoginAt),
			TokenCount: convert.Int64ToString(int64(u.TokenCount)),
			Realm:      realm,
		})
	}
	return &types.SessionPageResp{
		Items: items, Page: convert.Int64ToString(int64(page)), PageSize: convert.Int64ToString(int64(pageSize)),
		Total: convert.Int64ToString(total),
	}, nil
}

// pageAdminScoped 全局走索引分页；否则拉全量在线用户，用库中 org_id 覆盖后再按 data_scope 过滤切页。
func (l *SessionPageLogic) pageAdminScoped(store *session.Store, offset, pageSize int, kw string) ([]session.OnlineUser, int64, error) {
	opUID := authctx.UserId(l.ctx)
	scope, err := l.svcCtx.RbacGuard.ResolveDataScope(l.ctx, opUID)
	if err != nil {
		return nil, 0, err
	}
	if scope != nil && scope.All {
		return store.PageOnlineUsers(l.ctx, offset, pageSize, kw)
	}

	all, err := store.ScanOnlineUsers(l.ctx)
	if err != nil {
		return nil, 0, err
	}
	if err := l.overlayOrgIds(all); err != nil {
		return nil, 0, err
	}
	filtered := make([]session.OnlineUser, 0, len(all))
	for _, u := range all {
		if kw != "" && !strings.Contains(u.Username, kw) && !strings.Contains(u.Nickname, kw) {
			continue
		}
		if err := datascope.AllowUser(scope, opUID, u.UserId, u.OrgId); err != nil {
			continue
		}
		filtered = append(filtered, u)
	}
	total := int64(len(filtered))
	if offset >= len(filtered) {
		return []session.OnlineUser{}, total, nil
	}
	end := offset + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[offset:end], total, nil
}

// overlayOrgIds 一律用 sys_user.org_id 覆盖在线 meta 快照，避免调部门后列表与强退不一致。
func (l *SessionPageLogic) overlayOrgIds(users []session.OnlineUser) error {
	need := make([]uint64, 0, len(users))
	for i := range users {
		if users[i].UserId == "" {
			continue
		}
		id, err := idconvert.ParseID(users[i].UserId)
		if err != nil || id == 0 {
			continue
		}
		need = append(need, id)
	}
	need = batchutil.UniqueUint64s(need)
	if len(need) == 0 {
		return nil
	}
	rows, err := l.svcCtx.Repo.User.ListByIds(l.ctx, need)
	if err != nil {
		return err
	}
	orgByUID := make(map[string]string, len(rows))
	for i := range rows {
		orgByUID[idconvert.FormatID(rows[i].Id)] = idconvert.FormatID(rows[i].OrgId)
	}
	for i := range users {
		if org, ok := orgByUID[users[i].UserId]; ok {
			users[i].OrgId = org
		}
	}
	return nil
}

func pickStore(svcCtx *svc.ServiceContext, realm string) (*session.Store, string, error) {
	switch strings.TrimSpace(realm) {
	case session.RealmAdmin, "":
		return svcCtx.SessionStore, session.RealmAdmin, nil
	case session.RealmBiz:
		return svcCtx.PortalStore, session.RealmBiz, nil
	default:
		return nil, "", errorx.New(400, "realm 仅支持 admin 或 biz")
	}
}
