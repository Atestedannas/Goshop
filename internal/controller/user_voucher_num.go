package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserVoucherNum struct{}

func NewUserVoucherNum() *cUserVoucherNum {
	return &cUserVoucherNum{}
}

func (c *cUserVoucherNum) List(ctx context.Context, req *api.UserVoucherNumListReq) (res *api.UserVoucherNumListRes, err error) {
	return service.UserVoucherNum().List(ctx, req)
}

func (c *cUserVoucherNum) Get(ctx context.Context, req *api.UserVoucherNumGetReq) (res *api.UserVoucherNumGetRes, err error) {
	return service.UserVoucherNum().Get(ctx, req)
}
