package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserInvoice struct{}

func NewUserInvoice() *cUserInvoice {
	return &cUserInvoice{}
}

func (c *cUserInvoice) List(ctx context.Context, req *api.UserInvoiceListReq) (res *api.UserInvoiceListRes, err error) {
	return service.UserInvoice().List(ctx, req)
}

func (c *cUserInvoice) Add(ctx context.Context, req *api.UserInvoiceAddReq) (res *api.UserInvoiceAddRes, err error) {
	return service.UserInvoice().Add(ctx, req)
}

func (c *cUserInvoice) Edit(ctx context.Context, req *api.UserInvoiceEditReq) (res *api.UserInvoiceEditRes, err error) {
	return service.UserInvoice().Edit(ctx, req)
}

func (c *cUserInvoice) Remove(ctx context.Context, req *api.UserInvoiceRemoveReq) (res *api.UserInvoiceRemoveRes, err error) {
	return service.UserInvoice().Remove(ctx, req)
}
