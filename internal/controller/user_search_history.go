package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserSearchHistory struct{}

func NewUserSearchHistory() *cUserSearchHistory {
	return &cUserSearchHistory{}
}

func (c *cUserSearchHistory) List(ctx context.Context, req *api.UserSearchHistoryListReq) (res *api.UserSearchHistoryListRes, err error) {
	return service.UserSearchHistory().List(ctx, req)
}

// Add 新增搜索记录
func (c *cUserSearchHistory) Add(ctx context.Context, req *api.UserSearchHistoryAddReq) (res *api.UserSearchHistoryAddRes, err error) {
	return service.UserSearchHistory().Add(ctx, req)
}

func (c *cUserSearchHistory) Remove(ctx context.Context, req *api.UserSearchHistoryRemoveReq) (res *api.UserSearchHistoryRemoveRes, err error) {
	return service.UserSearchHistory().Remove(ctx, req)
}

func (c *cUserSearchHistory) Clear(ctx context.Context, req *api.UserSearchHistoryClearReq) (res *api.UserSearchHistoryClearRes, err error) {
	return service.UserSearchHistory().Clear(ctx, req)
}
