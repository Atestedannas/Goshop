package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductType struct{}

func NewProductType() *cProductType { return &cProductType{} }

func (c *cProductType) List(ctx context.Context, req *api.ProductTypeListReq) (res *api.ProductTypeListRes, err error) {
	return service.ProductType().List(ctx, req)
}

func (c *cProductType) Add(ctx context.Context, req *api.ProductTypeAddReq) (res *api.ProductTypeAddRes, err error) {
	return service.ProductType().Add(ctx, req)
}

func (c *cProductType) Edit(ctx context.Context, req *api.ProductTypeEditReq) (res *api.ProductTypeEditRes, err error) {
	return service.ProductType().Edit(ctx, req)
}

func (c *cProductType) Remove(ctx context.Context, req *api.ProductTypeRemoveReq) (res *api.ProductTypeRemoveRes, err error) {
	return service.ProductType().Remove(ctx, req)
}
