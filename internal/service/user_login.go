package service

import (
	"context"
	"goshop/api"
)

// 用户登录信息
type IUserLogin interface {
	List(ctx context.Context, req *api.UserLoginListReq) (res *api.UserLoginListRes, err error)
	Get(ctx context.Context, req *api.UserLoginGetReq) (res *api.UserLoginGetRes, err error)
}

var localUserLogin IUserLogin

func UserLogin() IUserLogin {
	if localUserLogin == nil {
		panic("implement not found for IUserLogin")
	}
	return localUserLogin
}

func RegisterUserLogin(i IUserLogin) {
	localUserLogin = i
}
