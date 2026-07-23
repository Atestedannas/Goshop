package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderReturn struct{}

func NewOrderReturn() *cOrderReturn { return &cOrderReturn{} }

// List 退单列表
func (c *cOrderReturn) List(ctx context.Context, req *api.OrderReturnListReq) (res *api.OrderReturnListRes, err error) {
	return service.OrderReturn().List(ctx, req)
}

// Add 新增退单
func (c *cOrderReturn) Add(ctx context.Context, req *api.OrderReturnAddReq) (res *api.OrderReturnAddRes, err error) {
	return service.OrderReturn().Add(ctx, req)
}

// Edit 编辑退单
func (c *cOrderReturn) Edit(ctx context.Context, req *api.OrderReturnEditReq) (res *api.OrderReturnEditRes, err error) {
	return service.OrderReturn().Edit(ctx, req)
}

// Remove 删除退单
func (c *cOrderReturn) Remove(ctx context.Context, req *api.OrderReturnRemoveReq) (res *api.OrderReturnRemoveRes, err error) {
	return service.OrderReturn().Remove(ctx, req)
}
