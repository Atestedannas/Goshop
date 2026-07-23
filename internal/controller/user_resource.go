package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserResource struct{}

func NewUserResource() *cUserResource {
	return &cUserResource{}
}

func (c *cUserResource) Get(ctx context.Context, req *api.UserResourceGetReq) (res *api.UserResourceGetRes, err error) {
	return service.UserResource().Get(ctx, req)
}
