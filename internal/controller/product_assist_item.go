package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductAssistItem struct{}

func NewProductAssistItem() *cProductAssistItem { return &cProductAssistItem{} }

func (c *cProductAssistItem) List(ctx context.Context, req *api.ProductAssistItemListReq) (res *api.ProductAssistItemListRes, err error) {
	return service.ProductAssistItem().List(ctx, req)
}

func (c *cProductAssistItem) Add(ctx context.Context, req *api.ProductAssistItemAddReq) (res *api.ProductAssistItemAddRes, err error) {
	return service.ProductAssistItem().Add(ctx, req)
}

func (c *cProductAssistItem) Edit(ctx context.Context, req *api.ProductAssistItemEditReq) (res *api.ProductAssistItemEditRes, err error) {
	return service.ProductAssistItem().Edit(ctx, req)
}

func (c *cProductAssistItem) Remove(ctx context.Context, req *api.ProductAssistItemRemoveReq) (res *api.ProductAssistItemRemoveRes, err error) {
	return service.ProductAssistItem().Remove(ctx, req)
}
