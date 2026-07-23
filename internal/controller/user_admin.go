package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type CUserAdmin struct{}

func NewUserAdmin() *CUserAdmin { return &CUserAdmin{} }

func (c *CUserAdmin) List(ctx context.Context, req *api.UserAdminListReq) (res *api.UserAdminListRes, err error) {
	return service.UserAdmin().List(ctx, req)
}
func (c *CUserAdmin) Add(ctx context.Context, req *api.UserAdminAddReq) (res *api.UserAdminAddRes, err error) {
	return service.UserAdmin().Add(ctx, req)
}
func (c *CUserAdmin) Edit(ctx context.Context, req *api.UserAdminEditReq) (res *api.UserAdminEditRes, err error) {
	return service.UserAdmin().Edit(ctx, req)
}
func (c *CUserAdmin) Remove(ctx context.Context, req *api.UserAdminRemoveReq) (res *api.UserAdminRemoveRes, err error) {
	return service.UserAdmin().Remove(ctx, req)
}
