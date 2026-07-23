package service

import (
	"context"
	"goshop/api"
)

type IProductAssist interface {
	List(ctx context.Context, req *api.ProductAssistListReq) (res *api.ProductAssistListRes, err error)
	Add(ctx context.Context, req *api.ProductAssistAddReq) (res *api.ProductAssistAddRes, err error)
	Edit(ctx context.Context, req *api.ProductAssistEditReq) (res *api.ProductAssistEditRes, err error)
	Remove(ctx context.Context, req *api.ProductAssistRemoveReq) (res *api.ProductAssistRemoveRes, err error)
}

var localProductAssist IProductAssist

func ProductAssist() IProductAssist {
	if localProductAssist == nil {
		panic("implement not found for IProductAssist")
	}
	return localProductAssist
}

func RegisterProductAssist(i IProductAssist) {
	localProductAssist = i
}
