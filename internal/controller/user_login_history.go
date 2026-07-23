package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserLoginHistory struct{}

func NewUserLoginHistory() *cUserLoginHistory {
	return &cUserLoginHistory{}
}

func (c *cUserLoginHistory) List(ctx context.Context, req *api.UserLoginHistoryListReq) (res *api.UserLoginHistoryListRes, err error) {
	return service.UserLoginHistory().List(ctx, req)
}
