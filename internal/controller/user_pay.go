package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserPay struct{}

func NewUserPay() *cUserPay {
	return &cUserPay{}
}

func (c *cUserPay) Get(ctx context.Context, req *api.UserPayGetReq) (res *api.UserPayGetRes, err error) {
	return service.UserPay().Get(ctx, req)
}

func (c *cUserPay) Set(ctx context.Context, req *api.UserPaySetReq) (res *api.UserPaySetRes, err error) {
	return service.UserPay().Set(ctx, req)
}
