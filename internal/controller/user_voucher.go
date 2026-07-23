package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserVoucher struct{}

func NewUserVoucher() *cUserVoucher { return &cUserVoucher{} }

func (c *cUserVoucher) List(ctx context.Context, req *api.UserVoucherListReq) (res *api.UserVoucherListRes, err error) {
	return service.UserVoucher().List(ctx, req)
}
func (c *cUserVoucher) Remove(ctx context.Context, req *api.UserVoucherRemoveReq) (res *api.UserVoucherRemoveRes, err error) {
	return service.UserVoucher().Remove(ctx, req)
}
