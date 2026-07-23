package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderDeliveryAddress struct{}

func NewOrderDeliveryAddress() *cOrderDeliveryAddress { return &cOrderDeliveryAddress{} }

// List 订单配送地址列表
func (c *cOrderDeliveryAddress) List(ctx context.Context, req *api.OrderDeliveryAddressListReq) (res *api.OrderDeliveryAddressListRes, err error) {
	return service.OrderDeliveryAddress().List(ctx, req)
}

// Add 新增订单配送地址
func (c *cOrderDeliveryAddress) Add(ctx context.Context, req *api.OrderDeliveryAddressAddReq) (res *api.OrderDeliveryAddressAddRes, err error) {
	return service.OrderDeliveryAddress().Add(ctx, req)
}

// Edit 编辑订单配送地址
func (c *cOrderDeliveryAddress) Edit(ctx context.Context, req *api.OrderDeliveryAddressEditReq) (res *api.OrderDeliveryAddressEditRes, err error) {
	return service.OrderDeliveryAddress().Edit(ctx, req)
}

// Remove 删除订单配送地址
func (c *cOrderDeliveryAddress) Remove(ctx context.Context, req *api.OrderDeliveryAddressRemoveReq) (res *api.OrderDeliveryAddressRemoveRes, err error) {
	return service.OrderDeliveryAddress().Remove(ctx, req)
}
