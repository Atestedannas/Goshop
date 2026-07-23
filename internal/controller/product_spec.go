package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductSpec struct{}

func NewProductSpec() *cProductSpec { return &cProductSpec{} }

func (c *cProductSpec) List(ctx context.Context, req *api.ProductSpecListReq) (res *api.ProductSpecListRes, err error) {
	return service.ProductSpec().List(ctx, req)
}

func (c *cProductSpec) Add(ctx context.Context, req *api.ProductSpecAddReq) (res *api.ProductSpecAddRes, err error) {
	return service.ProductSpec().Add(ctx, req)
}

func (c *cProductSpec) Edit(ctx context.Context, req *api.ProductSpecEditReq) (res *api.ProductSpecEditRes, err error) {
	return service.ProductSpec().Edit(ctx, req)
}

func (c *cProductSpec) Remove(ctx context.Context, req *api.ProductSpecRemoveReq) (res *api.ProductSpecRemoveRes, err error) {
	return service.ProductSpec().Remove(ctx, req)
}
