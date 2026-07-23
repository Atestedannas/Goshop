package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductCommentReply struct{}

func NewProductCommentReply() *cProductCommentReply { return &cProductCommentReply{} }

func (c *cProductCommentReply) List(ctx context.Context, req *api.ProductCommentReplyListReq) (res *api.ProductCommentReplyListRes, err error) {
	return service.ProductCommentReply().List(ctx, req)
}
func (c *cProductCommentReply) Add(ctx context.Context, req *api.ProductCommentReplyAddReq) (res *api.ProductCommentReplyAddRes, err error) {
	return service.ProductCommentReply().Add(ctx, req)
}
func (c *cProductCommentReply) Edit(ctx context.Context, req *api.ProductCommentReplyEditReq) (res *api.ProductCommentReplyEditRes, err error) {
	return service.ProductCommentReply().Edit(ctx, req)
}
func (c *cProductCommentReply) Remove(ctx context.Context, req *api.ProductCommentReplyRemoveReq) (res *api.ProductCommentReplyRemoveRes, err error) {
	return service.ProductCommentReply().Remove(ctx, req)
}
