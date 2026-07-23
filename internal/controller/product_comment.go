package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductComment struct{}

func NewProductComment() *cProductComment { return &cProductComment{} }

func (c *cProductComment) List(ctx context.Context, req *api.ProductCommentListReq) (res *api.ProductCommentListRes, err error) {
	return service.ProductComment().List(ctx, req)
}
func (c *cProductComment) Add(ctx context.Context, req *api.ProductCommentAddReq) (res *api.ProductCommentAddRes, err error) {
	return service.ProductComment().Add(ctx, req)
}
func (c *cProductComment) Edit(ctx context.Context, req *api.ProductCommentEditReq) (res *api.ProductCommentEditRes, err error) {
	return service.ProductComment().Edit(ctx, req)
}
func (c *cProductComment) Remove(ctx context.Context, req *api.ProductCommentRemoveReq) (res *api.ProductCommentRemoveRes, err error) {
	return service.ProductComment().Remove(ctx, req)
}
