package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductTag struct{}

func NewProductTag() *cProductTag { return &cProductTag{} }

func (c *cProductTag) List(ctx context.Context, req *api.ProductTagListReq) (res *api.ProductTagListRes, err error) {
	return service.ProductTag().List(ctx, req)
}

func (c *cProductTag) Add(ctx context.Context, req *api.ProductTagAddReq) (res *api.ProductTagAddRes, err error) {
	return service.ProductTag().Add(ctx, req)
}

func (c *cProductTag) Edit(ctx context.Context, req *api.ProductTagEditReq) (res *api.ProductTagEditRes, err error) {
	return service.ProductTag().Edit(ctx, req)
}

func (c *cProductTag) Remove(ctx context.Context, req *api.ProductTagRemoveReq) (res *api.ProductTagRemoveRes, err error) {
	return service.ProductTag().Remove(ctx, req)
}
