package product

import (
	"context"
	"goshop/internal/dao"
	"goshop/internal/model/entity"
	"goshop/internal/service"
)

type sProductCategory struct{}

func init() {
	service.RegisterProductCategory(&sProductCategory{})
}

func (s *sProductCategory) GetList(ctx context.Context) ([]entity.ProductCategory, error) {
	var list []entity.ProductCategory
	err := dao.ProductCategory.Ctx(ctx).Order("sort_order ASC").Scan(&list)
	return list, err
}

// GetById 根据ID获取分类

func (s *sProductCategory) GetById(ctx context.Context, id uint) (*entity.ProductCategory, error) {
	var item entity.ProductCategory
	err := dao.ProductCategory.Ctx(ctx).Where("category_id", id).Scan(&item)
	if err != nil {
		return nil, err
	}
	if item.CategoryId == 0 {
		return nil, nil // 查不到返回 nil, nil，由 Controller 判断
	}
	return &item, nil
}
