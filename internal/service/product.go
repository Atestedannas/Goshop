package service

import (
	"context"
	"goshop/internal/model/entity"
)

type IProduct interface {
	// GetList 获取分类列表
	GetList(ctx context.Context, page, size int, categoryId uint) (list []entity.ProductBase, total int, err error)
	// GetById 根据ID获取分类
	GetById(ctx context.Context, id uint) (*entity.ProductBase, error)
}

var localProduct IProduct

func Product() IProduct {
	if localProductCategory == nil {
		panic("implement not found for interface IProduct") // ✅ 有保护
	}
	return localProduct
}

// ④ 登记函数：Logic 通过这个把实现塞进来
func RegisterProduct(i IProduct) {
	localProduct = i
}
