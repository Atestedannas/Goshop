package service

import (
	"context"
	"goshop/api"
)

// 用户优惠券领取数量
type IUserVoucherNum interface {
	List(ctx context.Context, req *api.UserVoucherNumListReq) (res *api.UserVoucherNumListRes, err error)
	Get(ctx context.Context, req *api.UserVoucherNumGetReq) (res *api.UserVoucherNumGetRes, err error)
}

var localUserVoucherNum IUserVoucherNum

func UserVoucherNum() IUserVoucherNum {
	if localUserVoucherNum == nil {
		panic("implement not found for IUserVoucherNum")
	}
	return localUserVoucherNum
}

func RegisterUserVoucherNum(i IUserVoucherNum) {
	localUserVoucherNum = i
}
