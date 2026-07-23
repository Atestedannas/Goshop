package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserDeliveryAddress struct{}

func NewUserDeliveryAddress() *cUserDeliveryAddress { return &cUserDeliveryAddress{} }

func (c *cUserDeliveryAddress) List(ctx context.Context, req *api.UserDeliveryAddressListReq) (res *api.UserDeliveryAddressListRes, err error) {
	return service.UserDeliveryAddress().List(ctx, req)
}
func (c *cUserDeliveryAddress) Add(ctx context.Context, req *api.UserDeliveryAddressAddReq) (res *api.UserDeliveryAddressAddRes, err error) {
	return service.UserDeliveryAddress().Add(ctx, req)
}
func (c *cUserDeliveryAddress) Edit(ctx context.Context, req *api.UserDeliveryAddressEditReq) (res *api.UserDeliveryAddressEditRes, err error) {
	return service.UserDeliveryAddress().Edit(ctx, req)
}
func (c *cUserDeliveryAddress) Remove(ctx context.Context, req *api.UserDeliveryAddressRemoveReq) (res *api.UserDeliveryAddressRemoveRes, err error) {
	return service.UserDeliveryAddress().Remove(ctx, req)
}
