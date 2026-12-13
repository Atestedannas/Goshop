package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserRole struct{}

func NewUserRole() *cUserRole { return &cUserRole{} }

// List 查询用户拥有的角色列表
func (c *cUserRole) List(ctx context.Context, req *api.UserRoleListReq) (res *api.UserRoleListRes, err error) {
	roles, err := service.UserRole().GetRoles(ctx, req.UserId)
	if err != nil {
		return nil, err
	}
	return &api.UserRoleListRes{Roles: roles}, nil
}

// Assign 为用户分配角色
func (c *cUserRole) Assign(ctx context.Context, req *api.UserRoleAssignReq) (res *api.UserRoleAssignRes, err error) {
	err = service.UserRole().Assign(ctx, req.UserId, req.RoleIds)
	if err != nil {
		return nil, err
	}
	return &api.UserRoleAssignRes{}, nil
}

// Remove 移除用户的角色
func (c *cUserRole) Remove(ctx context.Context, req *api.UserRoleRemoveReq) (res *api.UserRoleRemoveRes, err error) {
	err = service.UserRole().Remove(ctx, req.UserId, req.RoleId)
	if err != nil {
		return nil, err
	}
	return &api.UserRoleRemoveRes{}, nil
}
