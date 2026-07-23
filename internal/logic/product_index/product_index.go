package product_index

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductIndex struct{}

func init() {
	service.RegisterProductIndex(&sProductIndex{})
}

func (s *sProductIndex) List(ctx context.Context, req *api.ProductIndexListReq) (res *api.ProductIndexListRes, err error) {
	m := dao.ProductIndex.Ctx(ctx)
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	if req.CategoryId > 0 {
		m = m.Where("category_id", req.CategoryId)
	}
	if req.BrandId > 0 {
		m = m.Where("brand_id", req.BrandId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductIndexItem
	err = m.Page(req.Page, req.Size).Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductIndexListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductIndex) Add(ctx context.Context, req *api.ProductIndexAddReq) (res *api.ProductIndexAddRes, err error) {
	_, err = dao.ProductIndex.Ctx(ctx).Data(do.ProductIndex{
		ProductId:           req.ProductId,
		ProductNumber:       req.ProductNumber,
		ProductName:         req.ProductName,
		StoreId:             req.StoreId,
		CategoryId:          req.CategoryId,
		TypeId:              req.TypeId,
		BrandId:             req.BrandId,
		ProductStateId:      req.ProductStateId,
		ProductVerifyId:     req.ProductVerifyId,
		ProductUnitPriceMin: req.ProductUnitPriceMin,
		ProductUnitPriceMax: req.ProductUnitPriceMax,
		ProductQuantity:     req.ProductQuantity,
		ProductSaleNum:      req.ProductSaleNum,
		ProductOrder:        req.ProductOrder,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.ProductIndexAddRes{}, nil
}

func (s *sProductIndex) Edit(ctx context.Context, req *api.ProductIndexEditReq) (res *api.ProductIndexEditRes, err error) {
	_, err = dao.ProductIndex.Ctx(ctx).Where("product_id", req.ProductId).Data(do.ProductIndex{
		ProductNumber:       req.ProductNumber,
		ProductName:         req.ProductName,
		StoreId:             req.StoreId,
		CategoryId:          req.CategoryId,
		TypeId:              req.TypeId,
		BrandId:             req.BrandId,
		ProductStateId:      req.ProductStateId,
		ProductVerifyId:     req.ProductVerifyId,
		ProductUnitPriceMin: req.ProductUnitPriceMin,
		ProductUnitPriceMax: req.ProductUnitPriceMax,
		ProductQuantity:     req.ProductQuantity,
		ProductSaleNum:      req.ProductSaleNum,
		ProductOrder:        req.ProductOrder,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductIndexEditRes{}, nil
}

func (s *sProductIndex) Remove(ctx context.Context, req *api.ProductIndexRemoveReq) (res *api.ProductIndexRemoveRes, err error) {
	result, err := dao.ProductIndex.Ctx(ctx).Where("product_id", req.ProductId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("商品索引不存在或已删除")
	}
	return &api.ProductIndexRemoveRes{}, nil
}
