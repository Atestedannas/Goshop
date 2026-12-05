package product_item

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductItem struct{}

func init() {
	service.RegisterProductItem(&sProductItem{})
}

func (s *sProductItem) List(ctx context.Context, req *api.ProductItemListReq) (res *api.ProductItemListRes, err error) {
	m := dao.ProductItem.Ctx(ctx)
	if req.ItemName != "" {
		m = m.WhereLike("item_name", "%"+req.ItemName+"%")
	}
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductItemItem
	err = m.Page(req.Page, req.Size).OrderAsc("item_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductItemListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductItem) Add(ctx context.Context, req *api.ProductItemAddReq) (res *api.ProductItemAddRes, err error) {
	result, err := dao.ProductItem.Ctx(ctx).Data(do.ProductItem{
		ProductId:          req.ProductId,
		ItemName:           req.ItemName,
		ItemNumber:         req.ItemNumber,
		ItemBarcode:        req.ItemBarcode,
		ItemCostPrice:      req.ItemCostPrice,
		ItemUnitPrice:      req.ItemUnitPrice,
		ItemMarketPrice:    req.ItemMarketPrice,
		ItemUnitPoints:     req.ItemUnitPoints,
		ItemQuantity:       req.ItemQuantity,
		ItemQuantityFrozen: req.ItemQuantityFrozen,
		ItemWarnQuantity:   req.ItemWarnQuantity,
		ColorId:            req.ColorId,
		ItemIsDefault:      req.ItemIsDefault,
		ItemEnable:         req.ItemEnable,
		ItemWeight:         req.ItemWeight,
		ItemVolume:         req.ItemVolume,
		ItemFxCommission:   req.ItemFxCommission,
		ItemRebate:         req.ItemRebate,
		CategoryId:         req.CategoryId,
		StoreId:            req.StoreId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductItemAddRes{ItemId: uint64(id)}, nil
}

// Edit 编辑商品SKU（使用 version 乐观锁）
func (s *sProductItem) Edit(ctx context.Context, req *api.ProductItemEditReq) (res *api.ProductItemEditRes, err error) {
	// 先查询当前记录的 version
	var current struct{ Version uint }
	err = dao.ProductItem.Ctx(ctx).Where("item_id", req.ItemId).Fields("version").Scan(&current)
	if err != nil {
		return nil, err
	}
	if current.Version == 0 {
		// version=0 说明记录不存在
		return nil, gerror.New("SKU不存在")
	}

	// 使用乐观锁更新：同时匹配 item_id 和 version，更新后自增 version
	result, err := dao.ProductItem.Ctx(ctx).
		Where("item_id", req.ItemId).
		Where("version", current.Version).
		Data(do.ProductItem{
			ItemName:           req.ItemName,
			ItemNumber:         req.ItemNumber,
			ItemBarcode:        req.ItemBarcode,
			ItemCostPrice:      req.ItemCostPrice,
			ItemUnitPrice:      req.ItemUnitPrice,
			ItemMarketPrice:    req.ItemMarketPrice,
			ItemUnitPoints:     req.ItemUnitPoints,
			ItemQuantity:       req.ItemQuantity,
			ItemQuantityFrozen: req.ItemQuantityFrozen,
			ItemWarnQuantity:   req.ItemWarnQuantity,
			ColorId:            req.ColorId,
			ItemIsDefault:      req.ItemIsDefault,
			ItemEnable:         req.ItemEnable,
			ItemWeight:         req.ItemWeight,
			ItemVolume:         req.ItemVolume,
			CategoryId:         req.CategoryId,
			StoreId:            req.StoreId,
			Version:            current.Version + 1,
		}).Update()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("数据已被他人修改，请刷新后重试")
	}
	return &api.ProductItemEditRes{ItemId: req.ItemId}, nil
}

func (s *sProductItem) Remove(ctx context.Context, req *api.ProductItemRemoveReq) (res *api.ProductItemRemoveRes, err error) {
	result, err := dao.ProductItem.Ctx(ctx).Where("item_id", req.ItemId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("SKU不存在或已删除")
	}
	return &api.ProductItemRemoveRes{}, nil
}
