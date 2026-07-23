package service

import (
	"context"
	"goshop/api"
)

// 用户浏览记录
type IUserProductBrowse interface {
	List(ctx context.Context, req *api.UserProductBrowseListReq) (res *api.UserProductBrowseListRes, err error)
	Add(ctx context.Context, req *api.UserProductBrowseAddReq) (res *api.UserProductBrowseAddRes, err error)
	Remove(ctx context.Context, req *api.UserProductBrowseRemoveReq) (res *api.UserProductBrowseRemoveRes, err error)
}

var localUserProductBrowse IUserProductBrowse

func UserProductBrowse() IUserProductBrowse {
	if localUserProductBrowse == nil {
		panic("implement not found for IUserProductBrowse")
	}
	return localUserProductBrowse
}

func RegisterUserProductBrowse(i IUserProductBrowse) {
	localUserProductBrowse = i
}
