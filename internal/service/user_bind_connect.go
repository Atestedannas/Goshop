package service

import (
	"context"
	"goshop/api"
)

// 用户绑定连接
type IUserBindConnect interface {
	List(ctx context.Context, req *api.UserBindConnectListReq) (res *api.UserBindConnectListRes, err error)
	Remove(ctx context.Context, req *api.UserBindConnectRemoveReq) (res *api.UserBindConnectRemoveRes, err error)
}

var localUserBindConnect IUserBindConnect

func UserBindConnect() IUserBindConnect {
	if localUserBindConnect == nil {
		panic("implement not found for IUserBindConnect")
	}
	return localUserBindConnect
}

func RegisterUserBindConnect(i IUserBindConnect) {
	localUserBindConnect = i
}
