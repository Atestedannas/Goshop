package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductSpecItem struct{}

func NewProductSpecItem() *cProductSpecItem { return &cProductSpecItem{} }

func (c *cProductSpecItem) List(ctx context.Context, req *api.ProductSpecItemListReq) (res *api.ProductSpecItemListRes, err error) {
	return service.ProductSpecItem().List(ctx, req)
}

func (c *cProductSpecItem) Add(ctx context.Context, req *api.ProductSpecItemAddReq) (res *api.ProductSpecItemAddRes, err error) {
	return service.ProductSpecItem().Add(ctx, req)
}

func (c *cProductSpecItem) Edit(ctx context.Context, req *api.ProductSpecItemEditReq) (res *api.ProductSpecItemEditRes, err error) {
	return service.ProductSpecItem().Edit(ctx, req)
}

func (c *cProductSpecItem) Remove(ctx context.Context, req *api.ProductSpecItemRemoveReq) (res *api.ProductSpecItemRemoveRes, err error) {
	return service.ProductSpecItem().Remove(ctx, req)
}
