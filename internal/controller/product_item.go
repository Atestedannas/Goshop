package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductItem struct{}

func NewProductItem() *cProductItem { return &cProductItem{} }

func (c *cProductItem) List(ctx context.Context, req *api.ProductItemListReq) (res *api.ProductItemListRes, err error) {
	return service.ProductItem().List(ctx, req)
}

func (c *cProductItem) Add(ctx context.Context, req *api.ProductItemAddReq) (res *api.ProductItemAddRes, err error) {
	return service.ProductItem().Add(ctx, req)
}

func (c *cProductItem) Edit(ctx context.Context, req *api.ProductItemEditReq) (res *api.ProductItemEditRes, err error) {
	return service.ProductItem().Edit(ctx, req)
}

func (c *cProductItem) Remove(ctx context.Context, req *api.ProductItemRemoveReq) (res *api.ProductItemRemoveRes, err error) {
	return service.ProductItem().Remove(ctx, req)
}
