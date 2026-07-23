package controller

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "goshop/api"
	"goshop/internal/service"
)

type cProductCategory struct{}

func NewProductCategory() *cProductCategory {
	return &cProductCategory{}
}

// List 分类列表
func (c *cProductCategory) List(ctx context.Context, req *v1.ProductCategoryListReq) (res *v1.ProductCategoryListRes, err error) {
	list, err := service.ProductCategory().GetList(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.ProductCategoryListRes{List: list}, nil
}

// Detail 分类详情
func (c *cProductCategory) Detail(ctx context.Context, req *v1.ProductCategoryDetailReq) (res *v1.ProductCategoryDetailRes, err error) {
	item, err := service.ProductCategory().GetById(ctx, req.Id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, gerror.New("分类不存在")
	}
	return &v1.ProductCategoryDetailRes{Item: *item}, nil
}
