package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderLogistics struct{}

func NewOrderLogistics() *cOrderLogistics { return &cOrderLogistics{} }

// List 订单物流列表
func (c *cOrderLogistics) List(ctx context.Context, req *api.OrderLogisticsListReq) (res *api.OrderLogisticsListRes, err error) {
	return service.OrderLogistics().List(ctx, req)
}

// Add 新增订单物流
func (c *cOrderLogistics) Add(ctx context.Context, req *api.OrderLogisticsAddReq) (res *api.OrderLogisticsAddRes, err error) {
	return service.OrderLogistics().Add(ctx, req)
}

// Edit 编辑订单物流
func (c *cOrderLogistics) Edit(ctx context.Context, req *api.OrderLogisticsEditReq) (res *api.OrderLogisticsEditRes, err error) {
	return service.OrderLogistics().Edit(ctx, req)
}

// Remove 删除订单物流
func (c *cOrderLogistics) Remove(ctx context.Context, req *api.OrderLogisticsRemoveReq) (res *api.OrderLogisticsRemoveRes, err error) {
	return service.OrderLogistics().Remove(ctx, req)
}
