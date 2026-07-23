package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserPointsHistory struct{}

func NewUserPointsHistory() *cUserPointsHistory {
	return &cUserPointsHistory{}
}

func (c *cUserPointsHistory) List(ctx context.Context, req *api.UserPointsHistoryListReq) (res *api.UserPointsHistoryListRes, err error) {
	return service.UserPointsHistory().List(ctx, req)
}
