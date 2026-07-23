package service

import (
	"context"
	"goshop/api"
)

type IProductSpecItem interface {
	List(ctx context.Context, req *api.ProductSpecItemListReq) (res *api.ProductSpecItemListRes, err error)
	Add(ctx context.Context, req *api.ProductSpecItemAddReq) (res *api.ProductSpecItemAddRes, err error)
	Edit(ctx context.Context, req *api.ProductSpecItemEditReq) (res *api.ProductSpecItemEditRes, err error)
	Remove(ctx context.Context, req *api.ProductSpecItemRemoveReq) (res *api.ProductSpecItemRemoveRes, err error)
}

var localProductSpecItem IProductSpecItem

func ProductSpecItem() IProductSpecItem {
	if localProductSpecItem == nil {
		panic("implement not found for IProductSpecItem")
	}
	return localProductSpecItem
}

func RegisterProductSpecItem(i IProductSpecItem) {
	localProductSpecItem = i
}
