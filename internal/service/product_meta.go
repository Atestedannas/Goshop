package service

import (
	"context"
	"goshop/api"
)

type IProductMeta interface {
	List(ctx context.Context, req *api.ProductMetaListReq) (res *api.ProductMetaListRes, err error)
	Add(ctx context.Context, req *api.ProductMetaAddReq) (res *api.ProductMetaAddRes, err error)
	Edit(ctx context.Context, req *api.ProductMetaEditReq) (res *api.ProductMetaEditRes, err error)
	Remove(ctx context.Context, req *api.ProductMetaRemoveReq) (res *api.ProductMetaRemoveRes, err error)
}

var localProductMeta IProductMeta

func ProductMeta() IProductMeta {
	if localProductMeta == nil {
		panic("implement not found for IProductMeta")
	}
	return localProductMeta
}

func RegisterProductMeta(i IProductMeta) {
	localProductMeta = i
}
