package service

import (
	"context"
	"goshop/api"
)

type IProductItemSeq interface {
	List(ctx context.Context, req *api.ProductItemSeqListReq) (res *api.ProductItemSeqListRes, err error)
	Add(ctx context.Context, req *api.ProductItemSeqAddReq) (res *api.ProductItemSeqAddRes, err error)
	Edit(ctx context.Context, req *api.ProductItemSeqEditReq) (res *api.ProductItemSeqEditRes, err error)
	Remove(ctx context.Context, req *api.ProductItemSeqRemoveReq) (res *api.ProductItemSeqRemoveRes, err error)
}

var localProductItemSeq IProductItemSeq

func ProductItemSeq() IProductItemSeq {
	if localProductItemSeq == nil {
		panic("implement not found for IProductItemSeq")
	}
	return localProductItemSeq
}

func RegisterProductItemSeq(i IProductItemSeq) {
	localProductItemSeq = i
}
