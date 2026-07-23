package service

import (
	"context"
	"goshop/api"
	"goshop/internal/model/entity"
)

type IRole interface {
	GetList(ctx context.Context, page, size int) (list []entity.Role, total int, err error)
	Detail(ctx context.Context, roleId uint) (*entity.Role, error)
	Create(ctx context.Context, roleName, description string) (uint, error)
	Update(ctx context.Context, roleId uint, roleName, description string) error
	Delete(ctx context.Context, roleId uint) error
	GetPermList(ctx context.Context, roleId uint) ([]api.PermItem, error)
	AssignPerm(ctx context.Context, roleId uint, perms []api.PermItem) error
	GetPermOptions(ctx context.Context) ([]api.PermItem, error)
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
