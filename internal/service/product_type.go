package service

import (
	"context"
	"goshop/api"
)

type IProductType interface {
	List(ctx context.Context, req *api.ProductTypeListReq) (res *api.ProductTypeListRes, err error)
	Add(ctx context.Context, req *api.ProductTypeAddReq) (res *api.ProductTypeAddRes, err error)
	Edit(ctx context.Context, req *api.ProductTypeEditReq) (res *api.ProductTypeEditRes, err error)
	Remove(ctx context.Context, req *api.ProductTypeRemoveReq) (res *api.ProductTypeRemoveRes, err error)
}

var localProductType IProductType

func ProductType() IProductType {
	if localProductType == nil {
		panic("implement not found for IProductType")
	}
	return localProductType
}

func RegisterProductType(i IProductType) {
	localProductType = i
}
