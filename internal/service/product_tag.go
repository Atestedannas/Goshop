package service

import (
	"context"
	"goshop/api"
)

type IProductTag interface {
	List(ctx context.Context, req *api.ProductTagListReq) (res *api.ProductTagListRes, err error)
	Add(ctx context.Context, req *api.ProductTagAddReq) (res *api.ProductTagAddRes, err error)
	Edit(ctx context.Context, req *api.ProductTagEditReq) (res *api.ProductTagEditRes, err error)
	Remove(ctx context.Context, req *api.ProductTagRemoveReq) (res *api.ProductTagRemoveRes, err error)
}

var localProductTag IProductTag

func ProductTag() IProductTag {
	if localProductTag == nil {
		panic("implement not found for IProductTag")
	}
	return localProductTag
}

func RegisterProductTag(i IProductTag) {
	localProductTag = i
}
