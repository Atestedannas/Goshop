package product_spec_item

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductSpecItem struct{}

func init() {
	service.RegisterProductSpecItem(&sProductSpecItem{})
}

func (s *sProductSpecItem) List(ctx context.Context, req *api.ProductSpecItemListReq) (res *api.ProductSpecItemListRes, err error) {
	m := dao.ProductSpecItem.Ctx(ctx)
	if req.SpecItemName != "" {
		m = m.WhereLike("spec_item_name", "%"+req.SpecItemName+"%")
	}
	if req.SpecId > 0 {
		m = m.Where("spec_id", req.SpecId)
	}
	if req.CategoryId > 0 {
		m = m.Where("category_id", req.CategoryId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductSpecItemItem
	err = m.Page(req.Page, req.Size).OrderAsc("spec_item_sort").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductSpecItemListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductSpecItem) Add(ctx context.Context, req *api.ProductSpecItemAddReq) (res *api.ProductSpecItemAddRes, err error) {
	result, err := dao.ProductSpecItem.Ctx(ctx).Data(do.ProductSpecItem{
		StoreId:        req.StoreId,
		CategoryId:     req.CategoryId,
		SpecId:         req.SpecId,
		SpecItemName:   req.SpecItemName,
		SpecItemSort:   req.SpecItemSort,
		SpecItemEnable: req.SpecItemEnable,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductSpecItemAddRes{SpecItemId: uint(id)}, nil
}

func (s *sProductSpecItem) Edit(ctx context.Context, req *api.ProductSpecItemEditReq) (res *api.ProductSpecItemEditRes, err error) {
	_, err = dao.ProductSpecItem.Ctx(ctx).Where("spec_item_id", req.SpecItemId).Data(do.ProductSpecItem{
		StoreId:        req.StoreId,
		CategoryId:     req.CategoryId,
		SpecId:         req.SpecId,
		SpecItemName:   req.SpecItemName,
		SpecItemSort:   req.SpecItemSort,
		SpecItemEnable: req.SpecItemEnable,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductSpecItemEditRes{SpecItemId: req.SpecItemId}, nil
}

func (s *sProductSpecItem) Remove(ctx context.Context, req *api.ProductSpecItemRemoveReq) (res *api.ProductSpecItemRemoveRes, err error) {
	result, err := dao.ProductSpecItem.Ctx(ctx).Where("spec_item_id", req.SpecItemId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("规格值不存在或已删除")
	}
	return &api.ProductSpecItemRemoveRes{}, nil
}
