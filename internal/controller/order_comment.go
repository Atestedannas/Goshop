package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cOrderComment struct{}

func NewOrderComment() *cOrderComment { return &cOrderComment{} }

// List 订单评价列表
func (c *cOrderComment) List(ctx context.Context, req *api.OrderCommentListReq) (res *api.OrderCommentListRes, err error) {
	return service.OrderComment().List(ctx, req)
}

// Add 新增订单评价
func (c *cOrderComment) Add(ctx context.Context, req *api.OrderCommentAddReq) (res *api.OrderCommentAddRes, err error) {
	return service.OrderComment().Add(ctx, req)
}

// Edit 编辑订单评价
func (c *cOrderComment) Edit(ctx context.Context, req *api.OrderCommentEditReq) (res *api.OrderCommentEditRes, err error) {
	return service.OrderComment().Edit(ctx, req)
}

// Remove 删除订单评价
func (c *cOrderComment) Remove(ctx context.Context, req *api.OrderCommentRemoveReq) (res *api.OrderCommentRemoveRes, err error) {
	return service.OrderComment().Remove(ctx, req)
}
