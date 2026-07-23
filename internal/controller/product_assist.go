package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductAssist struct{}

func NewProductAssist() *cProductAssist { return &cProductAssist{} }

func (c *cProductAssist) List(ctx context.Context, req *api.ProductAssistListReq) (res *api.ProductAssistListRes, err error) {
	return service.ProductAssist().List(ctx, req)
}

func (c *cProductAssist) Add(ctx context.Context, req *api.ProductAssistAddReq) (res *api.ProductAssistAddRes, err error) {
	return service.ProductAssist().Add(ctx, req)
}

func (c *cProductAssist) Edit(ctx context.Context, req *api.ProductAssistEditReq) (res *api.ProductAssistEditRes, err error) {
	return service.ProductAssist().Edit(ctx, req)
}

func (c *cProductAssist) Remove(ctx context.Context, req *api.ProductAssistRemoveReq) (res *api.ProductAssistRemoveRes, err error) {
	return service.ProductAssist().Remove(ctx, req)
}
