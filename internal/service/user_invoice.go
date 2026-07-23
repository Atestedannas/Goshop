package service

import (
	"context"
	"goshop/api"
)

// 用户发票
type IUserInvoice interface {
	List(ctx context.Context, req *api.UserInvoiceListReq) (res *api.UserInvoiceListRes, err error)
	Add(ctx context.Context, req *api.UserInvoiceAddReq) (res *api.UserInvoiceAddRes, err error)
	Edit(ctx context.Context, req *api.UserInvoiceEditReq) (res *api.UserInvoiceEditRes, err error)
	Remove(ctx context.Context, req *api.UserInvoiceRemoveReq) (res *api.UserInvoiceRemoveRes, err error)
}

var localUserInvoice IUserInvoice

func UserInvoice() IUserInvoice {
	if localUserInvoice == nil {
		panic("implement not found for IUserInvoice")
	}
	return localUserInvoice
}

func RegisterUserInvoice(i IUserInvoice) {
	localUserInvoice = i
}
