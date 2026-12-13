package service

import (
	"context"
	"goshop/api"
)

type IRole interface {
	GetList(ctx context.Context, page, size int) (list []api.RoleItem, total int, err error)
	Detail(ctx context.Context, roleId uint) (*api.RoleItem, error)
	Create(ctx context.Context, roleCode, roleName string, dataScope int, deptId uint, description string, sort int) (uint, error)
	Update(ctx context.Context, roleId uint, roleName string, dataScope int, deptId uint, description string, sort int) error
	Delete(ctx context.Context, roleId uint) error
	// GetPermList 返回角色已绑定的 menu_id 及其资源节点。
	GetPermList(ctx context.Context, roleId uint) ([]uint, []api.SysMenuSimple, error)
	// AssignPerm 全量替换角色的资源绑定（menu_ids）。
	AssignPerm(ctx context.Context, roleId uint, menuIds []uint) error
	GetPermOptions(ctx context.Context) ([]api.SysMenuSimple, error)
}

var localRole IRole

func Role() IRole {
	if localRole == nil {
		panic("implement not found for interface IRole")
	}
	return localRole
}

func RegisterRole(i IRole) {
	localRole = i
}
