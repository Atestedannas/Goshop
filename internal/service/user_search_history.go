package service

import (
	"context"
	"goshop/api"
)

// 用户搜索历史
type IUserSearchHistory interface {
	List(ctx context.Context, req *api.UserSearchHistoryListReq) (res *api.UserSearchHistoryListRes, err error)
	Add(ctx context.Context, req *api.UserSearchHistoryAddReq) (res *api.UserSearchHistoryAddRes, err error)
	Remove(ctx context.Context, req *api.UserSearchHistoryRemoveReq) (res *api.UserSearchHistoryRemoveRes, err error)
	Clear(ctx context.Context, req *api.UserSearchHistoryClearReq) (res *api.UserSearchHistoryClearRes, err error)
}

var localUserSearchHistory IUserSearchHistory

func UserSearchHistory() IUserSearchHistory {
	if localUserSearchHistory == nil {
		panic("implement not found for IUserSearchHistory")
	}
	return localUserSearchHistory
}

func RegisterUserSearchHistory(i IUserSearchHistory) {
	localUserSearchHistory = i
}
