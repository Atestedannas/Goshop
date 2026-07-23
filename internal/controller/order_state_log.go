package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderStateLog struct{}

func NewOrderStateLog() *cOrderStateLog { return &cOrderStateLog{} }

// List 订单状态日志列表
func (c *cOrderStateLog) List(ctx context.Context, req *api.OrderStateLogListReq) (res *api.OrderStateLogListRes, err error) {
	return service.OrderStateLog().List(ctx, req)
}

// Add 新增订单状态日志
func (c *cOrderStateLog) Add(ctx context.Context, req *api.OrderStateLogAddReq) (res *api.OrderStateLogAddRes, err error) {
	return service.OrderStateLog().Add(ctx, req)
}

// Edit 编辑订单状态日志
func (c *cOrderStateLog) Edit(ctx context.Context, req *api.OrderStateLogEditReq) (res *api.OrderStateLogEditRes, err error) {
	return service.OrderStateLog().Edit(ctx, req)
}

// Remove 删除订单状态日志
func (c *cOrderStateLog) Remove(ctx context.Context, req *api.OrderStateLogRemoveReq) (res *api.OrderStateLogRemoveRes, err error) {
	return service.OrderStateLog().Remove(ctx, req)
}
