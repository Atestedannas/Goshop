package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserExpHistory struct{}

func NewUserExpHistory() *cUserExpHistory {
	return &cUserExpHistory{}
}

func (c *cUserExpHistory) List(ctx context.Context, req *api.UserExpHistoryListReq) (res *api.UserExpHistoryListRes, err error) {
	return service.UserExpHistory().List(ctx, req)
}
