package service

import (
	"context"
	"goshop/api"
)

type IUserBase interface {
	List(ctx context.Context, req *api.UserBaseListReq) (res *api.UserBaseListRes, err error)
	Get(ctx context.Context, req *api.UserBaseGetReq) (res *api.UserBaseGetRes, err error)
	Update(ctx context.Context, req *api.UserBaseUpdateReq) (res *api.UserBaseUpdateRes, err error)
}

var localUserBase IUserBase

func UserBase() IUserBase {
	if localUserBase == nil {
		panic("implement not found for IUserBase")
	}
	return localUserBase
}

func RegisterUserBase(i IUserBase) {
	localUserBase = i
}
