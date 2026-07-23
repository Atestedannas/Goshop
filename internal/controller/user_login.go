package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserLogin struct{}

func NewUserLogin() *cUserLogin {
	return &cUserLogin{}
}

// List 列出所有用户登录信息
func (c *cUserLogin) List(ctx context.Context, req *api.UserLoginListReq) (res *api.UserLoginListRes, err error) {
	return service.UserLogin().List(ctx, req)
}

// Get 查询指定用户的登录信息
func (c *cUserLogin) Get(ctx context.Context, req *api.UserLoginGetReq) (res *api.UserLoginGetRes, err error) {
	return service.UserLogin().Get(ctx, req)
}
