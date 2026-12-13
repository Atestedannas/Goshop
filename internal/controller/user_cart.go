package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserCart struct{}

func NewUserCart() *cUserCart {
	return &cUserCart{}
}

func (c *cUserCart) List(ctx context.Context, req *api.UserCartListReq) (res *api.UserCartListRes, err error) {
	return service.UserCart().List(ctx, req)
}

func (c *cUserCart) Add(ctx context.Context, req *api.UserCartAddReq) (res *api.UserCartAddRes, err error) {
	return service.UserCart().Add(ctx, req)
}

func (c *cUserCart) Edit(ctx context.Context, req *api.UserCartEditReq) (res *api.UserCartEditRes, err error) {
	return service.UserCart().Edit(ctx, req)
}

func (c *cUserCart) Remove(ctx context.Context, req *api.UserCartRemoveReq) (res *api.UserCartRemoveRes, err error) {
	return service.UserCart().Remove(ctx, req)
}

func (c *cUserCart) Merge(ctx context.Context, req *api.UserCartMergeReq) (res *api.UserCartMergeRes, err error) {
	return service.UserCart().Merge(ctx, req)
}
