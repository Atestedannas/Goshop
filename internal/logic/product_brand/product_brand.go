package product_brand

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductBrand struct{}

func init() {
	service.RegisterProductBrand(&sProductBrand{})
}

func (s *sProductBrand) List(ctx context.Context, req *api.ProductBrandListReq) (res *api.ProductBrandListRes, err error) {
	m := dao.ProductBrand.Ctx(ctx)
	if req.BrandName != "" {
		m = m.WhereLike("brand_name", "%"+req.BrandName+"%")
	}
	if req.BrandInitial != "" {
		m = m.Where("brand_initial", req.BrandInitial)
	}
	if req.CategoryId > 0 {
		m = m.Where("category_id", req.CategoryId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductBrandItem
	err = m.Page(req.Page, req.Size).OrderAsc("brand_sort").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductBrandListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductBrand) Add(ctx context.Context, req *api.ProductBrandAddReq) (res *api.ProductBrandAddRes, err error) {
	count, err := dao.ProductBrand.Ctx(ctx).Where("brand_name", req.BrandName).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("品牌名称已存在")
	}
	result, err := dao.ProductBrand.Ctx(ctx).Data(do.ProductBrand{
		BrandName:      req.BrandName,
		BrandCode:      req.BrandCode,
		BrandInitial:   req.BrandInitial,
		BrandDesc:      req.BrandDesc,
		CategoryId:     req.CategoryId,
		BrandShowType:  req.BrandShowType,
		BrandImage:     req.BrandImage,
		BrandRecommend: req.BrandRecommend,
		BrandEnable:    req.BrandEnable,
		StoreId:        req.StoreId,
		BrandApply:     req.BrandApply,
		BrandBg:        req.BrandBg,
		BrandSort:      req.BrandSort,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductBrandAddRes{BrandId: uint(id)}, nil
}

func (s *sProductBrand) Edit(ctx context.Context, req *api.ProductBrandEditReq) (res *api.ProductBrandEditRes, err error) {
	_, err = dao.ProductBrand.Ctx(ctx).Where("brand_id", req.BrandId).Data(do.ProductBrand{
		BrandName:      req.BrandName,
		BrandCode:      req.BrandCode,
		BrandInitial:   req.BrandInitial,
		BrandDesc:      req.BrandDesc,
		CategoryId:     req.CategoryId,
		BrandShowType:  req.BrandShowType,
		BrandImage:     req.BrandImage,
		BrandRecommend: req.BrandRecommend,
		BrandEnable:    req.BrandEnable,
		StoreId:        req.StoreId,
		BrandApply:     req.BrandApply,
		BrandBg:        req.BrandBg,
		BrandSort:      req.BrandSort,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductBrandEditRes{BrandId: req.BrandId}, nil
}

func (s *sProductBrand) Remove(ctx context.Context, req *api.ProductBrandRemoveReq) (res *api.ProductBrandRemoveRes, err error) {
	result, err := dao.ProductBrand.Ctx(ctx).Where("brand_id", req.BrandId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("品牌不存在或已删除")
	}
	return &api.ProductBrandRemoveRes{}, nil
}
