package service

import (
	"context"
	"goshop/api"
)

type IProductInfo interface {
	List(ctx context.Context, req *api.ProductInfoListReq) (res *api.ProductInfoListRes, err error)
	Add(ctx context.Context, req *api.ProductInfoAddReq) (res *api.ProductInfoAddRes, err error)
	Edit(ctx context.Context, req *api.ProductInfoEditReq) (res *api.ProductInfoEditRes, err error)
	Remove(ctx context.Context, req *api.ProductInfoRemoveReq) (res *api.ProductInfoRemoveRes, err error)
}

var localProductInfo IProductInfo

func ProductInfo() IProductInfo {
	if localProductInfo == nil {
		panic("implement not found for IProductInfo")
	}
	return localProductInfo
}

func RegisterProductInfo(i IProductInfo) {
	localProductInfo = i
}
