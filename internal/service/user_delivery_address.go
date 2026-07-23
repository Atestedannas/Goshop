package service

import (
	"context"
	"goshop/api"
)

type IUserDeliveryAddress interface {
	List(ctx context.Context, req *api.UserDeliveryAddressListReq) (res *api.UserDeliveryAddressListRes, err error)
	Add(ctx context.Context, req *api.UserDeliveryAddressAddReq) (res *api.UserDeliveryAddressAddRes, err error)
	Edit(ctx context.Context, req *api.UserDeliveryAddressEditReq) (res *api.UserDeliveryAddressEditRes, err error)
	Remove(ctx context.Context, req *api.UserDeliveryAddressRemoveReq) (res *api.UserDeliveryAddressRemoveRes, err error)
}

var localUserDeliveryAddress IUserDeliveryAddress

func UserDeliveryAddress() IUserDeliveryAddress {
	if localUserDeliveryAddress == nil {
		panic("implement not found for IUserDeliveryAddress")
	}
	return localUserDeliveryAddress
}

func RegisterUserDeliveryAddress(i IUserDeliveryAddress) {
	localUserDeliveryAddress = i
}
