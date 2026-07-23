package service

import (
	"context"
	"goshop/api"
)

type IUserAdmin interface {
	List(ctx context.Context, req *api.UserAdminListReq) (res *api.UserAdminListRes, err error)
	Add(ctx context.Context, req *api.UserAdminAddReq) (res *api.UserAdminAddRes, err error)
	Edit(ctx context.Context, req *api.UserAdminEditReq) (res *api.UserAdminEditRes, err error)
	Remove(ctx context.Context, req *api.UserAdminRemoveReq) (res *api.UserAdminRemoveRes, err error)
}

var localUserAdmin IUserAdmin

func UserAdmin() IUserAdmin {
	if localUserAdmin == nil {
		panic("implement not found for IUserAdmin")
	}
	return localUserAdmin
}

func RegisterUserAdmin(i IUserAdmin) {
	localUserAdmin = i
}
