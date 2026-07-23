package service

import (
	"context"
	"goshop/api"
)

type IProductIndex interface {
	List(ctx context.Context, req *api.ProductIndexListReq) (res *api.ProductIndexListRes, err error)
	Add(ctx context.Context, req *api.ProductIndexAddReq) (res *api.ProductIndexAddRes, err error)
	Edit(ctx context.Context, req *api.ProductIndexEditReq) (res *api.ProductIndexEditRes, err error)
	Remove(ctx context.Context, req *api.ProductIndexRemoveReq) (res *api.ProductIndexRemoveRes, err error)
}

var localProductIndex IProductIndex

func ProductIndex() IProductIndex {
	if localProductIndex == nil {
		panic("implement not found for IProductIndex")
	}
	return localProductIndex
}

func RegisterProductIndex(i IProductIndex) {
	localProductIndex = i
}
