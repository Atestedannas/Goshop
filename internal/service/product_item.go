package service

import (
	"context"
	"goshop/api"
)

type IProductItem interface {
	List(ctx context.Context, req *api.ProductItemListReq) (res *api.ProductItemListRes, err error)
	Add(ctx context.Context, req *api.ProductItemAddReq) (res *api.ProductItemAddRes, err error)
	Edit(ctx context.Context, req *api.ProductItemEditReq) (res *api.ProductItemEditRes, err error)
	Remove(ctx context.Context, req *api.ProductItemRemoveReq) (res *api.ProductItemRemoveRes, err error)
}

var localProductItem IProductItem

func ProductItem() IProductItem {
	if localProductItem == nil {
		panic("implement not found for IProductItem")
	}
	return localProductItem
}

func RegisterProductItem(i IProductItem) {
	localProductItem = i
}
