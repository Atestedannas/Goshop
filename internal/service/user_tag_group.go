package service

import (
	"context"
	"goshop/api"
)

// 用户标签分组
type IUserTagGroup interface {
	List(ctx context.Context, req *api.UserTagGroupListReq) (res *api.UserTagGroupListRes, err error)
	Add(ctx context.Context, req *api.UserTagGroupAddReq) (res *api.UserTagGroupAddRes, err error)
	Edit(ctx context.Context, req *api.UserTagGroupEditReq) (res *api.UserTagGroupEditRes, err error)
	Remove(ctx context.Context, req *api.UserTagGroupRemoveReq) (res *api.UserTagGroupRemoveRes, err error)
}

var localUserTagGroup IUserTagGroup

func UserTagGroup() IUserTagGroup {
	if localUserTagGroup == nil {
		panic("implement not found for IUserTagGroup")
	}
	return localUserTagGroup
}

func RegisterUserTagGroup(i IUserTagGroup) {
	localUserTagGroup = i
}
