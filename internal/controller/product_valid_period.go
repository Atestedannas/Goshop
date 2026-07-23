package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductValidPeriod struct{}

func NewProductValidPeriod() *cProductValidPeriod { return &cProductValidPeriod{} }

func (c *cProductValidPeriod) List(ctx context.Context, req *api.ProductValidPeriodListReq) (res *api.ProductValidPeriodListRes, err error) {
	return service.ProductValidPeriod().List(ctx, req)
}
func (c *cProductValidPeriod) Add(ctx context.Context, req *api.ProductValidPeriodAddReq) (res *api.ProductValidPeriodAddRes, err error) {
	return service.ProductValidPeriod().Add(ctx, req)
}
func (c *cProductValidPeriod) Edit(ctx context.Context, req *api.ProductValidPeriodEditReq) (res *api.ProductValidPeriodEditRes, err error) {
	return service.ProductValidPeriod().Edit(ctx, req)
}
func (c *cProductValidPeriod) Remove(ctx context.Context, req *api.ProductValidPeriodRemoveReq) (res *api.ProductValidPeriodRemoveRes, err error) {
	return service.ProductValidPeriod().Remove(ctx, req)
}
