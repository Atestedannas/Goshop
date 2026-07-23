package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductInfo struct{}

func NewProductInfo() *cProductInfo { return &cProductInfo{} }

func (c *cProductInfo) List(ctx context.Context, req *api.ProductInfoListReq) (res *api.ProductInfoListRes, err error) {
	return service.ProductInfo().List(ctx, req)
}
func (c *cProductInfo) Add(ctx context.Context, req *api.ProductInfoAddReq) (res *api.ProductInfoAddRes, err error) {
	return service.ProductInfo().Add(ctx, req)
}
func (c *cProductInfo) Edit(ctx context.Context, req *api.ProductInfoEditReq) (res *api.ProductInfoEditRes, err error) {
	return service.ProductInfo().Edit(ctx, req)
}
func (c *cProductInfo) Remove(ctx context.Context, req *api.ProductInfoRemoveReq) (res *api.ProductInfoRemoveRes, err error) {
	return service.ProductInfo().Remove(ctx, req)
}
