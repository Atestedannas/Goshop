package user_role

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"goshop/api"
	"goshop/internal/logic/rbac"
	"goshop/internal/service"
)

type sUserRole struct{}

func init() {
	service.RegisterUserRole(&sUserRole{})
}

// GetRoles 返回用户已分配角色（含数据范围与权限数量）。
func (s *sUserRole) GetRoles(ctx context.Context, userId uint) ([]api.RoleItem, error) {
	out := make([]api.RoleItem, 0)
	if userId == 0 {
		return out, gerror.New("用户ID不能为空")
	}
	var rows []struct {
		RoleId      uint   `orm:"role_id"`
		RoleCode    string `orm:"role_code"`
		RoleName    string `orm:"role_name"`
		DataScope   int    `orm:"data_scope"`
		DeptId      uint   `orm:"dept_id"`
		Description string `orm:"description"`
		IsBuiltin   int    `orm:"is_builtin"`
		Sort        int    `orm:"sort"`
		Status      int    `orm:"status"`
		CreatedTime int64  `orm:"created_time"`
	}
	err := g.DB().Model("sys_user_role ur").Ctx(ctx).
		LeftJoin("sys_role r", "r.role_id=ur.role_id").
		Fields("r.role_id,r.role_code,r.role_name,r.data_scope,r.dept_id,r.description,r.is_builtin,r.sort,r.status,r.created_time").
		Where("ur.user_id", userId).Where("r.status", 1).
		Order("r.sort ASC").Scan(&rows)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out = append(out, api.RoleItem{
			RoleId: r.RoleId, RoleCode: r.RoleCode, RoleName: r.RoleName,
			DataScope: r.DataScope, DeptId: r.DeptId, Description: r.Description,
			IsBuiltin: r.IsBuiltin, Sort: r.Sort, Status: r.Status,
			CreatedTime: r.CreatedTime,
			MenuCount:   rbac.RoleMenuCount(r.RoleId),
		})
	}
	return out, nil
}

// Assign 全量替换用户角色，权限取多角色并集。
func (s *sUserRole) Assign(ctx context.Context, userId uint, roleIds []uint) error {
	if userId == 0 {
		return gerror.New("用户ID不能为空")
	}
	if len(roleIds) == 0 {
		return gerror.New("角色列表不能为空")
	}
	n, err := g.DB().Model("sys_role").Ctx(ctx).
		WhereIn("role_id", roleIds).Where("status", 1).Count()
	if err != nil {
		return err
	}
	if int(n) != len(dedup(roleIds)) {
		return gerror.New("存在无效或停用的角色ID")
	}
	return rbac.AssignUserRoles(userId, roleIds)
}

// Remove 移除单个角色。
func (s *sUserRole) Remove(ctx context.Context, userId, roleId uint) error {
	if userId == 0 || roleId == 0 {
		return gerror.New("用户ID和角色ID不能为空")
	}
	if _, err := g.DB().Model("sys_user_role").Ctx(ctx).
		Where("user_id", userId).Where("role_id", roleId).Delete(); err != nil {
		return err
	}
	_ = rbac.InvalidateUserPerm(userId)
	return rbac.Reload()
}

func dedup(ids []uint) []uint {
	seen := make(map[uint]struct{}, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}
