package service

import (
	"context"
	"goshop/api"
	"goshop/internal/model/entity"
)

type IProduct interface {
	// GetList 获取分类列表
	GetList(ctx context.Context, page, size int, categoryId uint) (list []entity.ProductBase, total int, err error)
	// GetById 根据ID获取商品主体
	GetById(ctx context.Context, id uint) (*entity.ProductBase, error)
	// GetDetail 商品详情聚合：主体+SKU+图集+参数+规格+评价
	GetDetail(ctx context.Context, id uint) (*api.ProductDetailRes, error)
	// Search 商品搜索：关键词+分类+价格区间+排序+分页
	Search(ctx context.Context, req *api.ProductSearchReq) (*api.ProductSearchRes, error)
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
