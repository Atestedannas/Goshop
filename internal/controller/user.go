package controller

import (
	"context"
	v1 "goshop/api"
	"goshop/internal/service"
)

type CUser struct{}

func NewUser() *CUser {
	return &CUser{}
}
func (c *CUser) Register(ctx context.Context, req *v1.UserRegisterReq) (res *v1.UserRegisterRes, err error) {
	id, err := service.User().Register(ctx, req.Account, req.Password)
	if err != nil {
		return nil, err
	}
	return &v1.UserRegisterRes{UserId: id}, nil
}

func (c *CUser) Login(ctx context.Context, req *v1.UserLoginReq) (res *v1.UserLoginRes, err error) {
	userInfo, token, err := service.User().Login(ctx, req.Account, req.Password)
	if err != nil {
		return nil, err
	}
	return &v1.UserLoginRes{UserInfo: *userInfo, Token: token}, nil
}

func (c *CUser) Info(ctx context.Context, req *v1.UserInfoReq) (res *v1.UserInfoRes, err error) {
	userInfo, err := service.User().Info(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.UserInfoRes{UserInfo: *userInfo}, nil
}
