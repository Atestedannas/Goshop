package service

import (
	"context"
	"goshop/api"
)

// 用户经验历史
type IUserExpHistory interface {
	List(ctx context.Context, req *api.UserExpHistoryListReq) (res *api.UserExpHistoryListRes, err error)
}

var localUserExpHistory IUserExpHistory

func UserExpHistory() IUserExpHistory {
	if localUserExpHistory == nil {
		panic("implement not found for IUserExpHistory")
	}
	return localUserExpHistory
}

func RegisterUserExpHistory(i IUserExpHistory) {
	localUserExpHistory = i
}
