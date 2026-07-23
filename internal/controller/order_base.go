package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderBase struct{}

func NewOrderBase() *cOrderBase { return &cOrderBase{} }

// List 订单基础列表
func (c *cOrderBase) List(ctx context.Context, req *api.OrderBaseListReq) (res *api.OrderBaseListRes, err error) {
	return service.OrderBase().List(ctx, req)
}

// Add 新增订单基础
func (c *cOrderBase) Add(ctx context.Context, req *api.OrderBaseAddReq) (res *api.OrderBaseAddRes, err error) {
	return service.OrderBase().Add(ctx, req)
}

// Edit 编辑订单基础
func (c *cOrderBase) Edit(ctx context.Context, req *api.OrderBaseEditReq) (res *api.OrderBaseEditRes, err error) {
	return service.OrderBase().Edit(ctx, req)
}

// Remove 删除订单基础
func (c *cOrderBase) Remove(ctx context.Context, req *api.OrderBaseRemoveReq) (res *api.OrderBaseRemoveRes, err error) {
	return service.OrderBase().Remove(ctx, req)
}
