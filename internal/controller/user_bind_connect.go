package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserBindConnect struct{}

func NewUserBindConnect() *cUserBindConnect {
	return &cUserBindConnect{}
}

func (c *cUserBindConnect) List(ctx context.Context, req *api.UserBindConnectListReq) (res *api.UserBindConnectListRes, err error) {
	return service.UserBindConnect().List(ctx, req)
}

func (c *cUserBindConnect) Remove(ctx context.Context, req *api.UserBindConnectRemoveReq) (res *api.UserBindConnectRemoveRes, err error) {
	return service.UserBindConnect().Remove(ctx, req)
}
