package order_return_item

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"
)

type sOrderReturnItem struct{}

func init() {
	service.RegisterOrderReturnItem(&sOrderReturnItem{})
}

// List 退货单明细列表
func (s *sOrderReturnItem) List(ctx context.Context, req *api.OrderReturnItemListReq) (res *api.OrderReturnItemListRes, err error) {
	m := dao.OrderReturnItem.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	if req.ReturnId != "" {
		m = m.Where("return_id", req.ReturnId)
	}
	var items []api.OrderReturnItemItem
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnItemListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增退货单明细
func (s *sOrderReturnItem) Add(ctx context.Context, req *api.OrderReturnItemAddReq) (res *api.OrderReturnItemAddRes, err error) {
	result, err := dao.OrderReturnItem.Ctx(ctx).Data(do.OrderReturnItem{
		OrderId:                req.OrderId,
		ReturnId:               req.ReturnId,
		OrderItemId:            req.OrderItemId,
		ReturnItemNum:          req.ReturnItemNum,
		ReturnItemStoreRemark:  req.ReturnItemStoreRemark,
		ReturnReasonId:         req.ReturnReasonId,
		ReturnItemNote:         req.ReturnItemNote,
		ReturnItemSubtotal:     req.ReturnItemSubtotal,
		ReturnItemCommisionFee: req.ReturnItemCommisionFee,
		ReturnItemImage:        req.ReturnItemImage,
		ReturnStateId:          req.ReturnStateId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.OrderReturnItemAddRes{OrderReturnItemId: uint(id)}, nil
}

// Edit 编辑退货单明细
func (s *sOrderReturnItem) Edit(ctx context.Context, req *api.OrderReturnItemEditReq) (res *api.OrderReturnItemEditRes, err error) {
	_, err = dao.OrderReturnItem.Ctx(ctx).Where("order_return_item_id", req.OrderReturnItemId).Data(do.OrderReturnItem{
		OrderId:                req.OrderId,
		ReturnId:               req.ReturnId,
		OrderItemId:            req.OrderItemId,
		ReturnItemNum:          req.ReturnItemNum,
		ReturnItemStoreRemark:  req.ReturnItemStoreRemark,
		ReturnReasonId:         req.ReturnReasonId,
		ReturnItemNote:         req.ReturnItemNote,
		ReturnItemSubtotal:     req.ReturnItemSubtotal,
		ReturnItemCommisionFee: req.ReturnItemCommisionFee,
		ReturnItemImage:        req.ReturnItemImage,
		ReturnStateId:          req.ReturnStateId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnItemEditRes{OrderReturnItemId: req.OrderReturnItemId}, nil
}

// Remove 删除退货单明细
func (s *sOrderReturnItem) Remove(ctx context.Context, req *api.OrderReturnItemRemoveReq) (res *api.OrderReturnItemRemoveRes, err error) {
	_, err = dao.OrderReturnItem.Ctx(ctx).Where("order_return_item_id", req.OrderReturnItemId).Delete()
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnItemRemoveRes{}, nil
}
