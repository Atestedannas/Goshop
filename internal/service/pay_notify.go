package service

import (
	"context"
	"goshop/api"
)

// 支付回调
type IPayNotify interface {
	Notify(ctx context.Context, req *api.PayNotifyReq) (res *api.PayNotifyRes, err error)
}

var localPayNotify IPayNotify

func PayNotify() IPayNotify {
	if localPayNotify == nil {
		panic("implement not found for IPayNotify")
	}
	return localPayNotify
}

func RegisterPayNotify(i IPayNotify) {
	localPayNotify = i
}
