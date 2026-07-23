package controller

import (
	"context"

	"goshop/api"
	"goshop/internal/service"
)

type cProductItemSeq struct{}

func NewProductItemSeq() *cProductItemSeq { return &cProductItemSeq{} }

func (c *cProductItemSeq) List(ctx context.Context, req *api.ProductItemSeqListReq) (res *api.ProductItemSeqListRes, err error) {
	return service.ProductItemSeq().List(ctx, req)
}
func (c *cProductItemSeq) Add(ctx context.Context, req *api.ProductItemSeqAddReq) (res *api.ProductItemSeqAddRes, err error) {
	return service.ProductItemSeq().Add(ctx, req)
}
func (c *cProductItemSeq) Edit(ctx context.Context, req *api.ProductItemSeqEditReq) (res *api.ProductItemSeqEditRes, err error) {
	return service.ProductItemSeq().Edit(ctx, req)
}
func (c *cProductItemSeq) Remove(ctx context.Context, req *api.ProductItemSeqRemoveReq) (res *api.ProductItemSeqRemoveRes, err error) {
	return service.ProductItemSeq().Remove(ctx, req)
}
