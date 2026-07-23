package service

import (
	"context"
	"goshop/api"
)

// 用户积分历史
type IUserPointsHistory interface {
	List(ctx context.Context, req *api.UserPointsHistoryListReq) (res *api.UserPointsHistoryListRes, err error)
}

var localUserPointsHistory IUserPointsHistory

func UserPointsHistory() IUserPointsHistory {
	if localUserPointsHistory == nil {
		panic("implement not found for IUserPointsHistory")
	}
	return localUserPointsHistory
}

func RegisterUserPointsHistory(i IUserPointsHistory) {
	localUserPointsHistory = i
}
