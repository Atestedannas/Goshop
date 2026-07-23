package service

import (
	"context"
	"goshop/api"
)

// 用户登录历史
type IUserLoginHistory interface {
	List(ctx context.Context, req *api.UserLoginHistoryListReq) (res *api.UserLoginHistoryListRes, err error)
}

var localUserLoginHistory IUserLoginHistory

func UserLoginHistory() IUserLoginHistory {
	if localUserLoginHistory == nil {
		panic("implement not found for IUserLoginHistory")
	}
	return localUserLoginHistory
}

func RegisterUserLoginHistory(i IUserLoginHistory) {
	localUserLoginHistory = i
}
