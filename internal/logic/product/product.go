package product

import (
	"context"
	"goshop/internal/dao"
	"goshop/internal/model/entity"
	"goshop/internal/service"
)

type sProduct struct{}

func init() {
	service.RegisterProduct(&sProduct{})
}

func (s *sProduct) GetList(ctx context.Context, page, size int, categoryId uint) (list []entity.ProductBase, total int, err error) {
	m := dao.ProductBase.Ctx(ctx).Order("product_id DESC")
	if categoryId > 0 {
		m = m.Where("category_id", categoryId)
	}
	total, err = m.Count()
	if err != nil {
		return
	}
	err = m.Page(page, size).Scan(&list)
	return
}

// GetById 根据ID获取分类

func (s *sProduct) GetById(ctx context.Context, id uint) (*entity.ProductBase, error) {
	var item entity.ProductBase
	err := dao.ProductBase.Ctx(ctx).Where("product_id", id).Scan(&item)
	if err != nil {
		return nil, err
	}
	if item.ProductId == 0 {
		return nil, nil
	}
	return &item, nil
}
