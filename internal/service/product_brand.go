package service

import (
	"context"
	"goshop/api"
)

type IProductBrand interface {
	List(ctx context.Context, req *api.ProductBrandListReq) (res *api.ProductBrandListRes, err error)
	Add(ctx context.Context, req *api.ProductBrandAddReq) (res *api.ProductBrandAddRes, err error)
	Edit(ctx context.Context, req *api.ProductBrandEditReq) (res *api.ProductBrandEditRes, err error)
	Remove(ctx context.Context, req *api.ProductBrandRemoveReq) (res *api.ProductBrandRemoveRes, err error)
}

var localProductBrand IProductBrand

func ProductBrand() IProductBrand {
	if localProductBrand == nil {
		panic("implement not found for IProductBrand")
	}
	return localProductBrand
}

func RegisterProductBrand(i IProductBrand) {
	localProductBrand = i
}
