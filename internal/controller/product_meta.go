package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductMeta struct{}

func NewProductMeta() *cProductMeta { return &cProductMeta{} }

func (c *cProductMeta) List(ctx context.Context, req *api.ProductMetaListReq) (res *api.ProductMetaListRes, err error) {
	return service.ProductMeta().List(ctx, req)
}
func (c *cProductMeta) Add(ctx context.Context, req *api.ProductMetaAddReq) (res *api.ProductMetaAddRes, err error) {
	return service.ProductMeta().Add(ctx, req)
}
func (c *cProductMeta) Edit(ctx context.Context, req *api.ProductMetaEditReq) (res *api.ProductMetaEditRes, err error) {
	return service.ProductMeta().Edit(ctx, req)
}
func (c *cProductMeta) Remove(ctx context.Context, req *api.ProductMetaRemoveReq) (res *api.ProductMetaRemoveRes, err error) {
	return service.ProductMeta().Remove(ctx, req)
}
