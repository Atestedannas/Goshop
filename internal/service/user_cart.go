package service

import (
	"context"
	"goshop/api"
)

// 用户购物车
type IUserCart interface {
	List(ctx context.Context, req *api.UserCartListReq) (res *api.UserCartListRes, err error)
	Add(ctx context.Context, req *api.UserCartAddReq) (res *api.UserCartAddRes, err error)
	Edit(ctx context.Context, req *api.UserCartEditReq) (res *api.UserCartEditRes, err error)
	Remove(ctx context.Context, req *api.UserCartRemoveReq) (res *api.UserCartRemoveRes, err error)
	Merge(ctx context.Context, req *api.UserCartMergeReq) (res *api.UserCartMergeRes, err error)
}

var localUserCart IUserCart

func UserCart() IUserCart {
	if localUserCart == nil {
		panic("implement not found for IUserCart")
	}
	return localUserCart
}

func RegisterUserCart(i IUserCart) {
	localUserCart = i
}
