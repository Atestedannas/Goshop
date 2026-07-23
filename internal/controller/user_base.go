package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type CUserBase struct{}

func NewUserBase() *CUserBase { return &CUserBase{} }

func (c *CUserBase) List(ctx context.Context, req *api.UserBaseListReq) (res *api.UserBaseListRes, err error) {
	return service.UserBase().List(ctx, req)
}
func (c *CUserBase) Get(ctx context.Context, req *api.UserBaseGetReq) (res *api.UserBaseGetRes, err error) {
	return service.UserBase().Get(ctx, req)
}
func (c *CUserBase) Update(ctx context.Context, req *api.UserBaseUpdateReq) (res *api.UserBaseUpdateRes, err error) {
	return service.UserBase().Update(ctx, req)
}
