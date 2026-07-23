package service

import (
	"context"
	"goshop/api"
)

type IProductAssistItem interface {
	List(ctx context.Context, req *api.ProductAssistItemListReq) (res *api.ProductAssistItemListRes, err error)
	Add(ctx context.Context, req *api.ProductAssistItemAddReq) (res *api.ProductAssistItemAddRes, err error)
	Edit(ctx context.Context, req *api.ProductAssistItemEditReq) (res *api.ProductAssistItemEditRes, err error)
	Remove(ctx context.Context, req *api.ProductAssistItemRemoveReq) (res *api.ProductAssistItemRemoveRes, err error)
}

var localProductAssistItem IProductAssistItem

func ProductAssistItem() IProductAssistItem {
	if localProductAssistItem == nil {
		panic("implement not found for IProductAssistItem")
	}
	return localProductAssistItem
}

func RegisterProductAssistItem(i IProductAssistItem) {
	localProductAssistItem = i
}
