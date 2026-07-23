package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductIndex struct{}

func NewProductIndex() *cProductIndex { return &cProductIndex{} }

func (c *cProductIndex) List(ctx context.Context, req *api.ProductIndexListReq) (res *api.ProductIndexListRes, err error) {
	return service.ProductIndex().List(ctx, req)
}
func (c *cProductIndex) Add(ctx context.Context, req *api.ProductIndexAddReq) (res *api.ProductIndexAddRes, err error) {
	return service.ProductIndex().Add(ctx, req)
}
func (c *cProductIndex) Edit(ctx context.Context, req *api.ProductIndexEditReq) (res *api.ProductIndexEditRes, err error) {
	return service.ProductIndex().Edit(ctx, req)
}
func (c *cProductIndex) Remove(ctx context.Context, req *api.ProductIndexRemoveReq) (res *api.ProductIndexRemoveRes, err error) {
	return service.ProductIndex().Remove(ctx, req)
}
