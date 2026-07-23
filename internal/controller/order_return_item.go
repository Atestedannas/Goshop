package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderReturnItem struct{}

func NewOrderReturnItem() *cOrderReturnItem { return &cOrderReturnItem{} }

// List 退货单明细列表
func (c *cOrderReturnItem) List(ctx context.Context, req *api.OrderReturnItemListReq) (res *api.OrderReturnItemListRes, err error) {
	return service.OrderReturnItem().List(ctx, req)
}

// Add 新增退货单明细
func (c *cOrderReturnItem) Add(ctx context.Context, req *api.OrderReturnItemAddReq) (res *api.OrderReturnItemAddRes, err error) {
	return service.OrderReturnItem().Add(ctx, req)
}

// Edit 编辑退货单明细
func (c *cOrderReturnItem) Edit(ctx context.Context, req *api.OrderReturnItemEditReq) (res *api.OrderReturnItemEditRes, err error) {
	return service.OrderReturnItem().Edit(ctx, req)
}

// Remove 删除退货单明细
func (c *cOrderReturnItem) Remove(ctx context.Context, req *api.OrderReturnItemRemoveReq) (res *api.OrderReturnItemRemoveRes, err error) {
	return service.OrderReturnItem().Remove(ctx, req)
}
