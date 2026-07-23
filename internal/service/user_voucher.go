package service

import (
	"context"
	"goshop/api"
)

type IUserVoucher interface {
	List(ctx context.Context, req *api.UserVoucherListReq) (res *api.UserVoucherListRes, err error)
	Remove(ctx context.Context, req *api.UserVoucherRemoveReq) (res *api.UserVoucherRemoveRes, err error)
}

var localUserVoucher IUserVoucher

func UserVoucher() IUserVoucher {
	if localUserVoucher == nil {
		panic("implement not found for IUserVoucher")
	}
	return localUserVoucher
}

func RegisterUserVoucher(i IUserVoucher) {
	localUserVoucher = i
}
