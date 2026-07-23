package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductBrand struct{}

func NewProductBrand() *cProductBrand { return &cProductBrand{} }

func (c *cProductBrand) List(ctx context.Context, req *api.ProductBrandListReq) (res *api.ProductBrandListRes, err error) {
	return service.ProductBrand().List(ctx, req)
}

func (c *cProductBrand) Add(ctx context.Context, req *api.ProductBrandAddReq) (res *api.ProductBrandAddRes, err error) {
	return service.ProductBrand().Add(ctx, req)
}

func (c *cProductBrand) Edit(ctx context.Context, req *api.ProductBrandEditReq) (res *api.ProductBrandEditRes, err error) {
	return service.ProductBrand().Edit(ctx, req)
}

func (c *cProductBrand) Remove(ctx context.Context, req *api.ProductBrandRemoveReq) (res *api.ProductBrandRemoveRes, err error) {
	return service.ProductBrand().Remove(ctx, req)
}
