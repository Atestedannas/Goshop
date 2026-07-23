package service

import (
	"context"
	"goshop/api"
)

type IUserLevel interface {
	List(ctx context.Context, req *api.UserLevelListReq) (res *api.UserLevelListRes, err error)
	Add(ctx context.Context, req *api.UserLevelAddReq) (res *api.UserLevelAddRes, err error)
	Edit(ctx context.Context, req *api.UserLevelEditReq) (res *api.UserLevelEditRes, err error)
	Remove(ctx context.Context, req *api.UserLevelRemoveReq) (res *api.UserLevelRemoveRes, err error)
}

var localUserLevel IUserLevel

func UserLevel() IUserLevel {
	if localUserLevel == nil {
		panic("implement not found for IUserLevel")
	}
	return localUserLevel
}

func RegisterUserLevel(i IUserLevel) {
	localUserLevel = i
}
