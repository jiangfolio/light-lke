package resource

import (
	"context"

	"gorm.io/gorm"

	"github.com/jiangbyte/light-gozero/common/batchutil"
)

// Repo 资源数据访问。
type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo { return &Repo{db: db} }

func (r *Repo) withCtx(ctx context.Context) *gorm.DB { return r.db.WithContext(ctx) }

func (r *Repo) FindById(ctx context.Context, id uint64) (*SysResource, error) {
	var res SysResource
	err := r.withCtx(ctx).Where("id = ?", id).First(&res).Error
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *Repo) CountChildren(ctx context.Context, parentIds []uint64) (int64, error) {
	parentIds = batchutil.UniqueUint64s(parentIds)
	if len(parentIds) == 0 {
		return 0, nil
	}
	var total int64
	for _, part := range batchutil.Chunk(parentIds, batchutil.InSize) {
		var n int64
		if err := r.withCtx(ctx).Model(&SysResource{}).Where("parent_id IN ?", part).Count(&n).Error; err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}

func (r *Repo) Page(ctx context.Context, name, typ string, parentId uint64, status int64, hasStatus bool, offset, limit int) ([]SysResource, int64, error) {
	q := r.withCtx(ctx).Model(&SysResource{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if typ != "" {
		q = q.Where("type = ?", typ)
	}
	if parentId != 0 {
		q = q.Where("parent_id = ?", parentId)
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []SysResource
	err := q.Order("sort asc, created_at desc").Offset(offset).Limit(limit).Find(&list).Error
	return list, total, err
}

// ListByParent 按父节点一次性列出子资源（如菜单下按钮），无分页。
func (r *Repo) ListByParent(ctx context.Context, parentId uint64, name, typ string, status int64, hasStatus bool) ([]SysResource, error) {
	q := r.withCtx(ctx).Model(&SysResource{}).Where("parent_id = ?", parentId)
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if typ != "" {
		q = q.Where("type = ?", typ)
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var list []SysResource
	err := q.Order("sort asc, created_at desc").Find(&list).Error
	return list, err
}

// ListForTree 管理端组树：仅目录/菜单，不含按钮；按钮按 parent_id 另查。
func (r *Repo) ListForTree(ctx context.Context, name, typ string, status int64, hasStatus bool) ([]SysResource, error) {
	// 树接口不承载按钮；显式查 button 时直接空结果
	if typ == "button" {
		return nil, nil
	}
	q := r.withCtx(ctx).Model(&SysResource{})
	if name != "" {
		q = q.Where("name LIKE ?", "%"+name+"%")
	}
	if typ != "" {
		q = q.Where("type = ?", typ)
	} else {
		q = q.Where("type IN ?", []string{"directory", "menu"})
	}
	if hasStatus {
		q = q.Where("status = ?", status)
	}
	var list []SysResource
	err := q.Order("sort asc, created_at desc").Find(&list).Error
	return list, err
}

func (r *Repo) ListByIds(ctx context.Context, ids []uint64) ([]SysResource, error) {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil, nil
	}
	var list []SysResource
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		var chunk []SysResource
		if err := r.withCtx(ctx).Where("id IN ?", part).Find(&chunk).Error; err != nil {
			return nil, err
		}
		list = append(list, chunk...)
	}
	return list, nil
}

func (r *Repo) ListPermCodesByUser(ctx context.Context, userId uint64) ([]string, error) {
	var codes []string
	// 多表权限展开，GORM 关联不便表达且需 DISTINCT；仅启用角色生效
	err := r.withCtx(ctx).Raw(`
select distinct r.perm_code
from sys_resources r
inner join rel_role_resources rr on rr.resource_id = r.id
inner join rel_user_role ur on ur.role_id = rr.role_id
inner join sys_role role on role.id = ur.role_id and role.status = 1
where ur.user_id = ?
  and r.type = 'button'
  and r.status = 1
  and r.perm_code is not null
  and r.perm_code <> ''`, userId).Scan(&codes).Error
	return codes, err
}

// ListPermCodesByRoleIds 按角色批量取按钮权限码（roleId -> codes）。
func (r *Repo) ListPermCodesByRoleIds(ctx context.Context, roleIds []uint64) (map[uint64][]string, error) {
	out := make(map[uint64][]string)
	roleIds = batchutil.UniqueUint64s(roleIds)
	if len(roleIds) == 0 {
		return out, nil
	}
	type row struct {
		RoleId   uint64 `gorm:"column:role_id"`
		PermCode string `gorm:"column:perm_code"`
	}
	for _, part := range batchutil.Chunk(roleIds, batchutil.InSize) {
		var rows []row
		err := r.withCtx(ctx).Raw(`
select rr.role_id, r.perm_code
from sys_resources r
inner join rel_role_resources rr on rr.resource_id = r.id
where rr.role_id in ?
  and r.type = 'button'
  and r.status = 1
  and r.perm_code is not null
  and r.perm_code <> ''`, part).Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		for _, it := range rows {
			out[it.RoleId] = append(out[it.RoleId], it.PermCode)
		}
	}
	return out, nil
}

// ListDescendantIds 按层 BFS 取子孙资源 ID（不含根自身），IN 分批。
func (r *Repo) ListDescendantIds(ctx context.Context, rootIds []uint64) ([]uint64, error) {
	frontier := batchutil.UniqueUint64s(rootIds)
	if len(frontier) == 0 {
		return nil, nil
	}
	seen := make(map[uint64]struct{})
	var out []uint64
	for len(frontier) > 0 {
		var next []uint64
		for _, part := range batchutil.Chunk(frontier, batchutil.InSize) {
			var children []uint64
			if err := r.withCtx(ctx).Model(&SysResource{}).Where("parent_id IN ?", part).Pluck("id", &children).Error; err != nil {
				return nil, err
			}
			for _, id := range children {
				if id == 0 {
					continue
				}
				if _, ok := seen[id]; ok {
					continue
				}
				seen[id] = struct{}{}
				out = append(out, id)
				next = append(next, id)
			}
		}
		frontier = next
	}
	return out, nil
}

func (r *Repo) ListByUser(ctx context.Context, userId uint64) ([]SysResource, error) {
	var list []SysResource
	// 多表 JOIN + DISTINCT 资源树，显式列避免 SELECT *；仅启用角色生效
	err := r.withCtx(ctx).Raw(`
select distinct
  r.id, r.parent_id, r.name, r.type, r.perm_code, r.path, r.component_path,
  r.redirect, r.route_name, r.icon, r.hidden, r.keep_alive, r.affix, r.sort,
  r.status, r.created_by, r.updated_by, r.created_at, r.updated_at
from sys_resources r
inner join rel_role_resources rr on rr.resource_id = r.id
inner join rel_user_role ur on ur.role_id = rr.role_id
inner join sys_role role on role.id = ur.role_id and role.status = 1
where ur.user_id = ?
  and r.status = 1
order by r.sort asc, r.created_at asc`, userId).Scan(&list).Error
	if err != nil {
		return nil, err
	}
	// 补齐启用状态的祖先节点，避免叶子孤儿抬根破坏菜单树
	return r.expandEnabledAncestors(ctx, list)
}

// expandEnabledAncestors 闭包加载 status=1 的祖先，禁止循环单查。
func (r *Repo) expandEnabledAncestors(ctx context.Context, list []SysResource) ([]SysResource, error) {
	if len(list) == 0 {
		return list, nil
	}
	byID := make(map[uint64]SysResource, len(list))
	for i := range list {
		byID[list[i].Id] = list[i]
	}
	pending := make([]uint64, 0)
	seenPend := make(map[uint64]struct{})
	for i := range list {
		pid := list[i].ParentId
		if pid == 0 {
			continue
		}
		if _, ok := byID[pid]; ok {
			continue
		}
		if _, ok := seenPend[pid]; ok {
			continue
		}
		seenPend[pid] = struct{}{}
		pending = append(pending, pid)
	}
	for len(pending) > 0 {
		rows, err := r.ListByIds(ctx, pending)
		if err != nil {
			return nil, err
		}
		next := make([]uint64, 0)
		nextSeen := make(map[uint64]struct{})
		for i := range rows {
			if rows[i].Status != 1 {
				continue
			}
			byID[rows[i].Id] = rows[i]
			pid := rows[i].ParentId
			if pid == 0 {
				continue
			}
			if _, ok := byID[pid]; ok {
				continue
			}
			if _, ok := nextSeen[pid]; ok {
				continue
			}
			nextSeen[pid] = struct{}{}
			next = append(next, pid)
		}
		pending = next
	}
	out := make([]SysResource, 0, len(byID))
	for _, v := range byID {
		out = append(out, v)
	}
	return out, nil
}

func (r *Repo) Create(ctx context.Context, res *SysResource) error {
	return r.withCtx(ctx).Create(res).Error
}

func (r *Repo) Save(ctx context.Context, res *SysResource) error {
	return r.withCtx(ctx).Where("id = ?", res.Id).Save(res).Error
}

func (r *Repo) Delete(ctx context.Context, ids []uint64) error {
	ids = batchutil.UniqueUint64s(ids)
	if len(ids) == 0 {
		return nil
	}
	for _, part := range batchutil.Chunk(ids, batchutil.InSize) {
		if err := r.withCtx(ctx).Where("id IN ?", part).Delete(&SysResource{}).Error; err != nil {
			return err
		}
	}
	return nil
}
