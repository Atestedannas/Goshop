package service

import (
	"context"
	"goshop/api"
)

type IProductLog interface {
	List(ctx context.Context, req *api.ProductLogListReq) (res *api.ProductLogListRes, err error)
	Add(ctx context.Context, req *api.ProductLogAddReq) (res *api.ProductLogAddRes, err error)
	Edit(ctx context.Context, req *api.ProductLogEditReq) (res *api.ProductLogEditRes, err error)
	Remove(ctx context.Context, req *api.ProductLogRemoveReq) (res *api.ProductLogRemoveRes, err error)
}

var localProductLog IProductLog

func ProductLog() IProductLog {
	if localProductLog == nil {
		panic("implement not found for IProductLog")
	}
	return localProductLog
}

func RegisterProductLog(i IProductLog) {
	localProductLog = i
}
