package service

import "context"

type IUserRole interface {
	GetRoles(ctx context.Context, userId uint) ([]string, error)
	Assign(ctx context.Context, userId, roleId uint) error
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
