package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderInvoice struct{}

func NewOrderInvoice() *cOrderInvoice { return &cOrderInvoice{} }

// List 订单发票列表
func (c *cOrderInvoice) List(ctx context.Context, req *api.OrderInvoiceListReq) (res *api.OrderInvoiceListRes, err error) {
	return service.OrderInvoice().List(ctx, req)
}

// Add 新增订单发票
func (c *cOrderInvoice) Add(ctx context.Context, req *api.OrderInvoiceAddReq) (res *api.OrderInvoiceAddRes, err error) {
	return service.OrderInvoice().Add(ctx, req)
}

// Edit 编辑订单发票
func (c *cOrderInvoice) Edit(ctx context.Context, req *api.OrderInvoiceEditReq) (res *api.OrderInvoiceEditRes, err error) {
	return service.OrderInvoice().Edit(ctx, req)
}

// Remove 删除订单发票
func (c *cOrderInvoice) Remove(ctx context.Context, req *api.OrderInvoiceRemoveReq) (res *api.OrderInvoiceRemoveRes, err error) {
	return service.OrderInvoice().Remove(ctx, req)
}
