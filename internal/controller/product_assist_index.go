package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductAssistIndex struct{}

func NewProductAssistIndex() *cProductAssistIndex { return &cProductAssistIndex{} }

func (c *cProductAssistIndex) List(ctx context.Context, req *api.ProductAssistIndexListReq) (res *api.ProductAssistIndexListRes, err error) {
	return service.ProductAssistIndex().List(ctx, req)
}

func (c *cProductAssistIndex) Add(ctx context.Context, req *api.ProductAssistIndexAddReq) (res *api.ProductAssistIndexAddRes, err error) {
	return service.ProductAssistIndex().Add(ctx, req)
}

func (c *cProductAssistIndex) Remove(ctx context.Context, req *api.ProductAssistIndexRemoveReq) (res *api.ProductAssistIndexRemoveRes, err error) {
	return service.ProductAssistIndex().Remove(ctx, req)
}
