package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cUserProductBrowse struct{}

func NewUserProductBrowse() *cUserProductBrowse {
	return &cUserProductBrowse{}
}

func (c *cUserProductBrowse) List(ctx context.Context, req *api.UserProductBrowseListReq) (res *api.UserProductBrowseListRes, err error) {
	return service.UserProductBrowse().List(ctx, req)
}

// Add 新增浏览记录
func (c *cUserProductBrowse) Add(ctx context.Context, req *api.UserProductBrowseAddReq) (res *api.UserProductBrowseAddRes, err error) {
	return service.UserProductBrowse().Add(ctx, req)
}

func (c *cUserProductBrowse) Remove(ctx context.Context, req *api.UserProductBrowseRemoveReq) (res *api.UserProductBrowseRemoveRes, err error) {
	return service.UserProductBrowse().Remove(ctx, req)
}
