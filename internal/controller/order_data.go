package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderData struct{}

func NewOrderData() *cOrderData { return &cOrderData{} }

// List 订单数据列表
func (c *cOrderData) List(ctx context.Context, req *api.OrderDataListReq) (res *api.OrderDataListRes, err error) {
	return service.OrderData().List(ctx, req)
}

// Add 新增订单数据
func (c *cOrderData) Add(ctx context.Context, req *api.OrderDataAddReq) (res *api.OrderDataAddRes, err error) {
	return service.OrderData().Add(ctx, req)
}

// Edit 编辑订单数据
func (c *cOrderData) Edit(ctx context.Context, req *api.OrderDataEditReq) (res *api.OrderDataEditRes, err error) {
	return service.OrderData().Edit(ctx, req)
}

// Remove 删除订单数据
func (c *cOrderData) Remove(ctx context.Context, req *api.OrderDataRemoveReq) (res *api.OrderDataRemoveRes, err error) {
	return service.OrderData().Remove(ctx, req)
}
