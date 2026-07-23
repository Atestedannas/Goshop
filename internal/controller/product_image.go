package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductImage struct{}

func NewProductImage() *cProductImage { return &cProductImage{} }

func (c *cProductImage) List(ctx context.Context, req *api.ProductImageListReq) (res *api.ProductImageListRes, err error) {
	return service.ProductImage().List(ctx, req)
}
func (c *cProductImage) Add(ctx context.Context, req *api.ProductImageAddReq) (res *api.ProductImageAddRes, err error) {
	return service.ProductImage().Add(ctx, req)
}
func (c *cProductImage) Edit(ctx context.Context, req *api.ProductImageEditReq) (res *api.ProductImageEditRes, err error) {
	return service.ProductImage().Edit(ctx, req)
}
func (c *cProductImage) Remove(ctx context.Context, req *api.ProductImageRemoveReq) (res *api.ProductImageRemoveRes, err error) {
	return service.ProductImage().Remove(ctx, req)
}
