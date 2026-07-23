package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderReturnReason struct{}

func NewOrderReturnReason() *cOrderReturnReason { return &cOrderReturnReason{} }

// List 退货原因列表
func (c *cOrderReturnReason) List(ctx context.Context, req *api.OrderReturnReasonListReq) (res *api.OrderReturnReasonListRes, err error) {
	return service.OrderReturnReason().List(ctx, req)
}

// Add 新增退货原因
func (c *cOrderReturnReason) Add(ctx context.Context, req *api.OrderReturnReasonAddReq) (res *api.OrderReturnReasonAddRes, err error) {
	return service.OrderReturnReason().Add(ctx, req)
}

// Edit 编辑退货原因
func (c *cOrderReturnReason) Edit(ctx context.Context, req *api.OrderReturnReasonEditReq) (res *api.OrderReturnReasonEditRes, err error) {
	return service.OrderReturnReason().Edit(ctx, req)
}

// Remove 删除退货原因
func (c *cOrderReturnReason) Remove(ctx context.Context, req *api.OrderReturnReasonRemoveReq) (res *api.OrderReturnReasonRemoveRes, err error) {
	return service.OrderReturnReason().Remove(ctx, req)
}
