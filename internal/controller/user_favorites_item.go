package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserFavoritesItem struct{}

func NewUserFavoritesItem() *cUserFavoritesItem {
	return &cUserFavoritesItem{}
}

func (c *cUserFavoritesItem) List(ctx context.Context, req *api.UserFavoritesItemListReq) (res *api.UserFavoritesItemListRes, err error) {
	return service.UserFavoritesItem().List(ctx, req)
}

func (c *cUserFavoritesItem) Add(ctx context.Context, req *api.UserFavoritesItemAddReq) (res *api.UserFavoritesItemAddRes, err error) {
	return service.UserFavoritesItem().Add(ctx, req)
}

func (c *cUserFavoritesItem) Remove(ctx context.Context, req *api.UserFavoritesItemRemoveReq) (res *api.UserFavoritesItemRemoveRes, err error) {
	return service.UserFavoritesItem().Remove(ctx, req)
}
