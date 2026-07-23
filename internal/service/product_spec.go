package service

import (
	"context"
	"goshop/api"
)

type IProductSpec interface {
	List(ctx context.Context, req *api.ProductSpecListReq) (res *api.ProductSpecListRes, err error)
	Add(ctx context.Context, req *api.ProductSpecAddReq) (res *api.ProductSpecAddRes, err error)
	Edit(ctx context.Context, req *api.ProductSpecEditReq) (res *api.ProductSpecEditRes, err error)
	Remove(ctx context.Context, req *api.ProductSpecRemoveReq) (res *api.ProductSpecRemoveRes, err error)
}

var localProductSpec IProductSpec

func ProductSpec() IProductSpec {
	if localProductSpec == nil {
		panic("implement not found for IProductSpec")
	}
	return localProductSpec
}

func RegisterProductSpec(i IProductSpec) {
	localProductSpec = i
}
