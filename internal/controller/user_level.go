package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserLevel struct{}

func NewUserLevel() *cUserLevel { return &cUserLevel{} }

func (c *cUserLevel) List(ctx context.Context, req *api.UserLevelListReq) (res *api.UserLevelListRes, err error) {
	return service.UserLevel().List(ctx, req)
}
func (c *cUserLevel) Add(ctx context.Context, req *api.UserLevelAddReq) (res *api.UserLevelAddRes, err error) {
	return service.UserLevel().Add(ctx, req)
}
func (c *cUserLevel) Edit(ctx context.Context, req *api.UserLevelEditReq) (res *api.UserLevelEditRes, err error) {
	return service.UserLevel().Edit(ctx, req)
}
func (c *cUserLevel) Remove(ctx context.Context, req *api.UserLevelRemoveReq) (res *api.UserLevelRemoveRes, err error) {
	return service.UserLevel().Remove(ctx, req)
}
