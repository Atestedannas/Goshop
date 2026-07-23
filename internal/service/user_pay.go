package service

import (
	"context"
	"goshop/api"
)

// 用户支付密码
type IUserPay interface {
	Get(ctx context.Context, req *api.UserPayGetReq) (res *api.UserPayGetRes, err error)
	Set(ctx context.Context, req *api.UserPaySetReq) (res *api.UserPaySetRes, err error)
	Remove(ctx context.Context, req *api.UserPayRemoveReq) (res *api.UserPayRemoveRes, err error)
}

var localUserPay IUserPay

func UserPay() IUserPay {
	if localUserPay == nil {
		panic("implement not found for IUserPay")
	}
	return localUserPay
}

func RegisterUserPay(i IUserPay) {
	localUserPay = i
}
