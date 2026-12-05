package resource

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"github.com/jiangbyte/light-gozero/common/authctx"
	"github.com/jiangbyte/light-gozero/common/convert"
	"github.com/jiangbyte/light-gozero/common/errorx"
	"github.com/jiangbyte/light-gozero/common/idconvert"
	"github.com/jiangbyte/light-gozero/common/perm"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/logic/privceil"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/svc"
	"github.com/jiangbyte/light-gozero/service/system/api/internal/types"
)

type ResourceUpdateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewResourceUpdateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResourceUpdateLogic {
	return &ResourceUpdateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

/** 更新资源元数据；落库后刷受影响用户的菜单/权限缓存，避免再登录仍读旧树。 */
func (l *ResourceUpdateLogic) ResourceUpdate(req *types.ResourceUpdateReq) error {
	// 1. 校验操作权限与目标资源
	if err := l.svcCtx.RbacGuard.Require(l.ctx, authctx.UserId(l.ctx), perm.SystemResourceUpdate); err != nil {
		return err
	}
	if req.Id == "" {
		return errorx.New(400, "缺少 id")
	}
	id, _ := idconvert.ParseID(req.Id)
	op, _ := idconvert.ParseID(authctx.UserId(l.ctx))
	if id == 0 {
		return errorx.New(400, "缺少 id")
	}
	res, err := l.svcCtx.Repo.Resource.FindById(l.ctx, id)
	if err != nil {
		return errorx.New(404, "资源不存在")
	}
	opUID := authctx.UserId(l.ctx)
	if err := privceil.AssertCanMutateResources(l.ctx, l.svcCtx, opUID, []uint64{id}); err != nil {
		return err
	}

	// 2. 合并可写字段并做类型/上级/权限码校验
	if req.Type != "" {
		switch req.Type {
		case "directory", "menu", "button":
			res.Type = req.Type
		default:
			return errorx.New(400, "类型无效")
		}
	}
	if req.ParentId != "" {
		if req.ParentId == req.Id {
			return errorx.New(400, "上级不能是自身")
		}
		parentId, err := idconvert.ParseID(req.ParentId)
		if err != nil {
			return errorx.New(400, "上级资源ID无效")
		}
		if parentId != 0 {
			if _, err := l.svcCtx.Repo.Resource.FindById(l.ctx, parentId); err != nil {
				return errorx.New(400, "上级资源不存在")
			}
			desc, err := l.svcCtx.Repo.Resource.ListDescendantIds(l.ctx, []uint64{res.Id})
			if err != nil {
				return err
			}
			for _, d := range desc {
				if d == parentId {
					return errorx.New(400, "上级不能是自身的下级资源")
				}
			}
		}
		res.ParentId = parentId
	}
	if req.Name != "" {
		res.Name = req.Name
	}
	if req.PermCode != "" {
		if !perm.Valid(req.PermCode) {
			return errorx.New(400, "权限码无效")
		}
		if err := privceil.AssertCanSetPermCode(l.ctx, l.svcCtx, opUID, req.PermCode); err != nil {
			return err
		}
		res.PermCode = convert.StringPtr(req.PermCode)
	}
	if req.Path != "" {
		res.Path = req.Path
	}
	if req.ComponentPath != "" {
		res.ComponentPath = req.ComponentPath
	}
	if req.Redirect != "" {
		res.Redirect = req.Redirect
	}
	if req.RouteName != "" {
		res.RouteName = req.RouteName
	}
	if req.Icon != "" {
		res.Icon = req.Icon
	}
	if req.Sort != "" {
		v, err := convert.ParseSort(req.Sort, res.Sort)
		if err != nil {
			return err
		}
		res.Sort = v
	}
	if req.Status != "" {
		v, err := convert.ParseStatus(req.Status, res.Status)
		if err != nil {
			return err
		}
		res.Status = v
	}
	if req.Hidden != "" {
		v, err := convert.ParseFlag(req.Hidden, res.Hidden)
		if err != nil {
			return err
		}
		res.Hidden = v
	}
	if req.KeepAlive != "" {
		v, err := convert.ParseFlag(req.KeepAlive, res.KeepAlive)
		if err != nil {
			return err
		}
		res.KeepAlive = v
	}
	if req.Affix != "" {
		v, err := convert.ParseFlag(req.Affix, res.Affix)
		if err != nil {
			return err
		}
		res.Affix = v
	}
	if res.Type == "button" && convert.DerefString(res.PermCode) == "" {
		return errorx.New(400, "按钮类型必须填写权限码")
	}
	res.UpdatedBy = op

	// 3. 落库前查出绑定该资源的用户，供写后刷缓存（远程 Redis 不进事务）
	users, err := l.svcCtx.Repo.User.ListUserIdsByResources(l.ctx, []uint64{id})
	if err != nil {
		return err
	}

	// 4. 持久化资源变更
	if err := l.svcCtx.Repo.Resource.Save(l.ctx, res); err != nil {
		return err
	}

	// 5. 清理受影响用户的 perms/resources 缓存，下次拉菜单或鉴权走库
	l.svcCtx.RbacGuard.InvalidateUsers(l.ctx, idconvert.FormatIDs(users))
	return nil
}
