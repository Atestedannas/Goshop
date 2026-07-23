package service

import (
	"context"
	"goshop/api"
)

// 用户资源
type IUserResource interface {
	Get(ctx context.Context, req *api.UserResourceGetReq) (res *api.UserResourceGetRes, err error)
}

var localUserResource IUserResource

func UserResource() IUserResource {
	if localUserResource == nil {
		panic("implement not found for IUserResource")
	}
	return localUserResource
}

func RegisterUserResource(i IUserResource) {
	localUserResource = i
}
