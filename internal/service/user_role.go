package service

import (
	"context"
	"goshop/api"
)

type IUserRole interface {
	// GetRoles 返回用户已分配的角色（含 id/code/name/dataScope）。
	GetRoles(ctx context.Context, userId uint) ([]api.RoleItem, error)
	// Assign 全量替换用户角色（多角色并集）。
	Assign(ctx context.Context, userId uint, roleIds []uint) error
	// Remove 移除用户的单个角色。
	Remove(ctx context.Context, userId, roleId uint) error
}

var localUserRole IUserRole

func UserRole() IUserRole {
	if localUserRole == nil {
		panic("implement not found for interface IUserRole")
	}
	return localUserRole
}

func RegisterUserRole(i IUserRole) {
	localUserRole = i
}
