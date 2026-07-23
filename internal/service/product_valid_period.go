package service

import (
	"context"
	"goshop/api"
)

type IProductValidPeriod interface {
	List(ctx context.Context, req *api.ProductValidPeriodListReq) (res *api.ProductValidPeriodListRes, err error)
	Add(ctx context.Context, req *api.ProductValidPeriodAddReq) (res *api.ProductValidPeriodAddRes, err error)
	Edit(ctx context.Context, req *api.ProductValidPeriodEditReq) (res *api.ProductValidPeriodEditRes, err error)
	Remove(ctx context.Context, req *api.ProductValidPeriodRemoveReq) (res *api.ProductValidPeriodRemoveRes, err error)
}

var localProductValidPeriod IProductValidPeriod

func ProductValidPeriod() IProductValidPeriod {
	if localProductValidPeriod == nil {
		panic("implement not found for IProductValidPeriod")
	}
	return localProductValidPeriod
}

func RegisterProductValidPeriod(i IProductValidPeriod) {
	localProductValidPeriod = i
}
