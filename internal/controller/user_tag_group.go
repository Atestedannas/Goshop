package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserTagGroup struct{}

func NewUserTagGroup() *cUserTagGroup {
	return &cUserTagGroup{}
}

func (c *cUserTagGroup) List(ctx context.Context, req *api.UserTagGroupListReq) (res *api.UserTagGroupListRes, err error) {
	return service.UserTagGroup().List(ctx, req)
}

func (c *cUserTagGroup) Add(ctx context.Context, req *api.UserTagGroupAddReq) (res *api.UserTagGroupAddRes, err error) {
	return service.UserTagGroup().Add(ctx, req)
}

func (c *cUserTagGroup) Edit(ctx context.Context, req *api.UserTagGroupEditReq) (res *api.UserTagGroupEditRes, err error) {
	return service.UserTagGroup().Edit(ctx, req)
}

func (c *cUserTagGroup) Remove(ctx context.Context, req *api.UserTagGroupRemoveReq) (res *api.UserTagGroupRemoveRes, err error) {
	return service.UserTagGroup().Remove(ctx, req)
}
