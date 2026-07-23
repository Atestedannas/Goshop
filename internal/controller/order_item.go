package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderItem struct{}

func NewOrderItem() *cOrderItem { return &cOrderItem{} }

// List 订单商品列表
func (c *cOrderItem) List(ctx context.Context, req *api.OrderItemListReq) (res *api.OrderItemListRes, err error) {
	return service.OrderItem().List(ctx, req)
}

// Add 新增订单商品
func (c *cOrderItem) Add(ctx context.Context, req *api.OrderItemAddReq) (res *api.OrderItemAddRes, err error) {
	return service.OrderItem().Add(ctx, req)
}

// Edit 编辑订单商品
func (c *cOrderItem) Edit(ctx context.Context, req *api.OrderItemEditReq) (res *api.OrderItemEditRes, err error) {
	return service.OrderItem().Edit(ctx, req)
}

// Remove 删除订单商品
func (c *cOrderItem) Remove(ctx context.Context, req *api.OrderItemRemoveReq) (res *api.OrderItemRemoveRes, err error) {
	return service.OrderItem().Remove(ctx, req)
}
