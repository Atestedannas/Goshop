package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderInfo struct{}

func NewOrderInfo() *cOrderInfo { return &cOrderInfo{} }

// List 订单信息列表
func (c *cOrderInfo) List(ctx context.Context, req *api.OrderInfoListReq) (res *api.OrderInfoListRes, err error) {
	return service.OrderInfo().List(ctx, req)
}

// Add 新增订单信息
func (c *cOrderInfo) Add(ctx context.Context, req *api.OrderInfoAddReq) (res *api.OrderInfoAddRes, err error) {
	return service.OrderInfo().Add(ctx, req)
}

// Edit 编辑订单信息
func (c *cOrderInfo) Edit(ctx context.Context, req *api.OrderInfoEditReq) (res *api.OrderInfoEditRes, err error) {
	return service.OrderInfo().Edit(ctx, req)
}

// Remove 删除订单信息
func (c *cOrderInfo) Remove(ctx context.Context, req *api.OrderInfoRemoveReq) (res *api.OrderInfoRemoveRes, err error) {
	return service.OrderInfo().Remove(ctx, req)
}
