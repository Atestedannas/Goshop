package service

import (
	"context"
	"goshop/api"
)

type IProductAssistIndex interface {
	List(ctx context.Context, req *api.ProductAssistIndexListReq) (res *api.ProductAssistIndexListRes, err error)
	Add(ctx context.Context, req *api.ProductAssistIndexAddReq) (res *api.ProductAssistIndexAddRes, err error)
	Remove(ctx context.Context, req *api.ProductAssistIndexRemoveReq) (res *api.ProductAssistIndexRemoveRes, err error)
}

var localProductAssistIndex IProductAssistIndex

func ProductAssistIndex() IProductAssistIndex {
	if localProductAssistIndex == nil {
		panic("implement not found for IProductAssistIndex")
	}
	return localProductAssistIndex
}

func RegisterProductAssistIndex(i IProductAssistIndex) {
	localProductAssistIndex = i
}
