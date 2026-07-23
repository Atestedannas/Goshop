package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserTagBase struct{}

func NewUserTagBase() *cUserTagBase {
	return &cUserTagBase{}
}

func (c *cUserTagBase) List(ctx context.Context, req *api.UserTagBaseListReq) (res *api.UserTagBaseListRes, err error) {
	return service.UserTagBase().List(ctx, req)
}

func (c *cUserTagBase) Add(ctx context.Context, req *api.UserTagBaseAddReq) (res *api.UserTagBaseAddRes, err error) {
	return service.UserTagBase().Add(ctx, req)
}

func (c *cUserTagBase) Edit(ctx context.Context, req *api.UserTagBaseEditReq) (res *api.UserTagBaseEditRes, err error) {
	return service.UserTagBase().Edit(ctx, req)
}

func (c *cUserTagBase) Remove(ctx context.Context, req *api.UserTagBaseRemoveReq) (res *api.UserTagBaseRemoveRes, err error) {
	return service.UserTagBase().Remove(ctx, req)
}
