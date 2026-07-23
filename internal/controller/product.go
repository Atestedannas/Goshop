package controller

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "goshop/api"
	"goshop/internal/service"
)

type CProduct struct{}

func NewProduct() *CProduct {
	return &CProduct{}
}

// List 分类列表
func (c *CProduct) List(ctx context.Context, req *v1.ProductListReq) (res *v1.ProductListRes, err error) {
	list, total, err := service.Product().GetList(ctx, req.Page, req.Size, req.CategoryId)
	if err != nil {
		return nil, err
	}
	return &v1.ProductListRes{
		List:  list,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}

func (c *CProduct) Detail(ctx context.Context, req *v1.ProductDetailReq) (res *v1.ProductDetailRes, err error) {
	item, err := service.Product().GetById(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, gerror.New("商品不存在")
	}
	return &v1.ProductDetailRes{Item: *item}, nil
}
