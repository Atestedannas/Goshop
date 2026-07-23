package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductLog struct{}

func NewProductLog() *cProductLog { return &cProductLog{} }

func (c *cProductLog) List(ctx context.Context, req *api.ProductLogListReq) (res *api.ProductLogListRes, err error) {
	return service.ProductLog().List(ctx, req)
}
func (c *cProductLog) Add(ctx context.Context, req *api.ProductLogAddReq) (res *api.ProductLogAddRes, err error) {
	return service.ProductLog().Add(ctx, req)
}
func (c *cProductLog) Edit(ctx context.Context, req *api.ProductLogEditReq) (res *api.ProductLogEditRes, err error) {
	return service.ProductLog().Edit(ctx, req)
}
func (c *cProductLog) Remove(ctx context.Context, req *api.ProductLogRemoveReq) (res *api.ProductLogRemoveRes, err error) {
	return service.ProductLog().Remove(ctx, req)
}
