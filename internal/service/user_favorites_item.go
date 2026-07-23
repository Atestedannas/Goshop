package service

import (
	"context"
	"goshop/api"
)

// 用户收藏
type IUserFavoritesItem interface {
	List(ctx context.Context, req *api.UserFavoritesItemListReq) (res *api.UserFavoritesItemListRes, err error)
	Add(ctx context.Context, req *api.UserFavoritesItemAddReq) (res *api.UserFavoritesItemAddRes, err error)
	Remove(ctx context.Context, req *api.UserFavoritesItemRemoveReq) (res *api.UserFavoritesItemRemoveRes, err error)
}

var localUserFavoritesItem IUserFavoritesItem

func UserFavoritesItem() IUserFavoritesItem {
	if localUserFavoritesItem == nil {
		panic("implement not found for IUserFavoritesItem")
	}
	return localUserFavoritesItem
}

func RegisterUserFavoritesItem(i IUserFavoritesItem) {
	localUserFavoritesItem = i
}
