package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cPayNotify struct{}

func NewPayNotify() *cPayNotify {
	return &cPayNotify{}
}

// Notify 支付回调通知
func (c *cPayNotify) Notify(ctx context.Context, req *api.PayNotifyReq) (res *api.PayNotifyRes, err error) {
	return service.PayNotify().Notify(ctx, req)
}
