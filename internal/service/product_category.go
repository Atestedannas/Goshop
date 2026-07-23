package service

import (
	"context"
	"goshop/internal/model/entity"
)

type IProductCategory interface {
	// GetList 获取分类列表
	GetList(ctx context.Context) ([]entity.ProductCategory, error)
	// GetById 根据ID获取分类
	GetById(ctx context.Context, id uint) (*entity.ProductCategory, error)
}

var localProductCategory IProductCategory

func ProductCategory() IProductCategory {
	if localProductCategory == nil {
		panic("implement not found for interface IProductCategory")
	}
	return localProductCategory
}

func RegisterProductCategory(i IProductCategory) {
	localProductCategory = i
}
