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
	res, err = service.Product().GetDetail(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return nil, gerror.New("商品不存在")
	}
	return res, nil
}

// Search 商品搜索
func (c *CProduct) Search(ctx context.Context, req *v1.ProductSearchReq) (res *v1.ProductSearchRes, err error) {
	return service.Product().Search(ctx, req)
}
