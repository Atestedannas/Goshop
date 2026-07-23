package service

import (
	"context"
	"goshop/api"
)

// 用户标签基础
type IUserTagBase interface {
	List(ctx context.Context, req *api.UserTagBaseListReq) (res *api.UserTagBaseListRes, err error)
	Add(ctx context.Context, req *api.UserTagBaseAddReq) (res *api.UserTagBaseAddRes, err error)
	Edit(ctx context.Context, req *api.UserTagBaseEditReq) (res *api.UserTagBaseEditRes, err error)
	Remove(ctx context.Context, req *api.UserTagBaseRemoveReq) (res *api.UserTagBaseRemoveRes, err error)
}

var localUserTagBase IUserTagBase

func UserTagBase() IUserTagBase {
	if localUserTagBase == nil {
		panic("implement not found for IUserTagBase")
	}
	return localUserTagBase
}

func RegisterUserTagBase(i IUserTagBase) {
	localUserTagBase = i
}
