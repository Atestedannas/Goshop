package service

import (
	"context"
	"goshop/api"
)

type IProductImage interface {
	List(ctx context.Context, req *api.ProductImageListReq) (res *api.ProductImageListRes, err error)
	Add(ctx context.Context, req *api.ProductImageAddReq) (res *api.ProductImageAddRes, err error)
	Edit(ctx context.Context, req *api.ProductImageEditReq) (res *api.ProductImageEditRes, err error)
	Remove(ctx context.Context, req *api.ProductImageRemoveReq) (res *api.ProductImageRemoveRes, err error)
}

var localProductImage IProductImage

func ProductImage() IProductImage {
	if localProductImage == nil {
		panic("implement not found for IProductImage")
	}
	return localProductImage
}

func RegisterProductImage(i IProductImage) {
	localProductImage = i
}
