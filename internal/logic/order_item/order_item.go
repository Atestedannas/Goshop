package order_item

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sOrderItem struct{}

func init() {
	service.RegisterOrderItem(&sOrderItem{})
}

// List 订单商品列表
func (s *sOrderItem) List(ctx context.Context, req *api.OrderItemListReq) (res *api.OrderItemListRes, err error) {
	m := dao.OrderItem.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	var items []api.OrderItemItem
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderItemListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单商品
func (s *sOrderItem) Add(ctx context.Context, req *api.OrderItemAddReq) (res *api.OrderItemAddRes, err error) {

	lockKey := fmt.Sprintf("goshop:lock:stock:%d:%d", req.ProductId, req.ItemId)
	ok, err := g.Redis().SetNX(ctx, lockKey, 1)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, gerror.New("操作太频繁，请稍后重试")
	}

	result, err := dao.OrderItem.Ctx(ctx).Data(do.OrderItem{
		OrderId:                      req.OrderId,
		UserId:                       getUserId(ctx),
		StoreId:                      req.StoreId,
		ProductId:                    req.ProductId,
		ProductName:                  req.ProductName,
		ItemId:                       req.ItemId,
		ItemName:                     req.ItemName,
		CategoryId:                   req.CategoryId,
		ItemCostPrice:                req.ItemCostPrice,
		ItemUnitPrice:                req.ItemUnitPrice,
		ItemUnitPoints:               req.ItemUnitPoints,
		ItemUnitSp:                   req.ItemUnitSp,
		OrderItemSalePrice:           req.OrderItemSalePrice,
		OrderItemQuantity:            req.OrderItemQuantity,
		OrderItemInventoryLock:       req.OrderItemInventoryLock,
		OrderItemImage:               req.OrderItemImage,
		OrderItemReturnNum:           req.OrderItemReturnNum,
		OrderItemReturnSubtotal:      req.OrderItemReturnSubtotal,
		OrderItemReturnAgreeAmount:   req.OrderItemReturnAgreeAmount,
		OrderItemAmount:              req.OrderItemAmount,
		OrderItemDiscountAmount:      req.OrderItemDiscountAmount,
		OrderItemAdjustFee:           req.OrderItemAdjustFee,
		OrderItemPointsFee:           req.OrderItemPointsFee,
		OrderItemPointsAdd:           req.OrderItemPointsAdd,
		OrderItemPaymentAmount:       req.OrderItemPaymentAmount,
		OrderItemEvaluationStatus:    req.OrderItemEvaluationStatus,
		ActivityTypeId:               req.ActivityTypeId,
		ActivityId:                   req.ActivityId,
		ActivityCode:                 req.ActivityCode,
		OrderItemCommissionRate:      req.OrderItemCommissionRate,
		OrderItemCommissionFee:       req.OrderItemCommissionFee,
		OrderItemCommissionFeeRefund: req.OrderItemCommissionFeeRefund,
		PolicyDiscountrate:           req.PolicyDiscountrate,
		OrderItemVoucher:             req.OrderItemVoucher,
		OrderItemReduce:              req.OrderItemReduce,
		OrderItemNote:                req.OrderItemNote,
		OrderItemFile:                req.OrderItemFile,
		OrderItemConfirmFile:         req.OrderItemConfirmFile,
		OrderItemConfirmStatus:       req.OrderItemConfirmStatus,
		OrderItemSalerId:             req.OrderItemSalerId,
		ItemSrcId:                    req.ItemSrcId,
		OrderItemSupplierSync:        req.OrderItemSupplierSync,
		SrcOrderId:                   req.SrcOrderId,
		OrderItemReturnAgreeNum:      req.OrderItemReturnAgreeNum,
		OrderGiveId:                  req.OrderGiveId,
		Version:                      req.Version,
	}).Insert()
	if err != nil {
		_, _ = g.Redis().Del(ctx, lockKey) // 失败释放锁return nil, err
	}
	id, _ := result.LastInsertId()

	_, _ = g.Redis().Del(ctx, lockKey)
	return &api.OrderItemAddRes{OrderItemId: uint64(id)}, nil
}

// Edit 编辑订单商品
func (s *sOrderItem) Edit(ctx context.Context, req *api.OrderItemEditReq) (res *api.OrderItemEditRes, err error) {
	_, err = dao.OrderItem.Ctx(ctx).Where("order_item_id", req.OrderItemId).Data(do.OrderItem{
		OrderId:                      req.OrderId,
		UserId:                       getUserId(ctx),
		StoreId:                      req.StoreId,
		ProductId:                    req.ProductId,
		ProductName:                  req.ProductName,
		ItemId:                       req.ItemId,
		ItemName:                     req.ItemName,
		CategoryId:                   req.CategoryId,
		ItemCostPrice:                req.ItemCostPrice,
		ItemUnitPrice:                req.ItemUnitPrice,
		ItemUnitPoints:               req.ItemUnitPoints,
		ItemUnitSp:                   req.ItemUnitSp,
		OrderItemSalePrice:           req.OrderItemSalePrice,
		OrderItemQuantity:            req.OrderItemQuantity,
		OrderItemInventoryLock:       req.OrderItemInventoryLock,
		OrderItemImage:               req.OrderItemImage,
		OrderItemReturnNum:           req.OrderItemReturnNum,
		OrderItemReturnSubtotal:      req.OrderItemReturnSubtotal,
		OrderItemReturnAgreeAmount:   req.OrderItemReturnAgreeAmount,
		OrderItemAmount:              req.OrderItemAmount,
		OrderItemDiscountAmount:      req.OrderItemDiscountAmount,
		OrderItemAdjustFee:           req.OrderItemAdjustFee,
		OrderItemPointsFee:           req.OrderItemPointsFee,
		OrderItemPointsAdd:           req.OrderItemPointsAdd,
		OrderItemPaymentAmount:       req.OrderItemPaymentAmount,
		OrderItemEvaluationStatus:    req.OrderItemEvaluationStatus,
		ActivityTypeId:               req.ActivityTypeId,
		ActivityId:                   req.ActivityId,
		ActivityCode:                 req.ActivityCode,
		OrderItemCommissionRate:      req.OrderItemCommissionRate,
		OrderItemCommissionFee:       req.OrderItemCommissionFee,
		OrderItemCommissionFeeRefund: req.OrderItemCommissionFeeRefund,
		PolicyDiscountrate:           req.PolicyDiscountrate,
		OrderItemVoucher:             req.OrderItemVoucher,
		OrderItemReduce:              req.OrderItemReduce,
		OrderItemNote:                req.OrderItemNote,
		OrderItemFile:                req.OrderItemFile,
		OrderItemConfirmFile:         req.OrderItemConfirmFile,
		OrderItemConfirmStatus:       req.OrderItemConfirmStatus,
		OrderItemSalerId:             req.OrderItemSalerId,
		ItemSrcId:                    req.ItemSrcId,
		OrderItemSupplierSync:        req.OrderItemSupplierSync,
		SrcOrderId:                   req.SrcOrderId,
		OrderItemReturnAgreeNum:      req.OrderItemReturnAgreeNum,
		OrderGiveId:                  req.OrderGiveId,
		Version:                      req.Version,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderItemEditRes{OrderItemId: req.OrderItemId}, nil
}

// Remove 删除订单商品
func (s *sOrderItem) Remove(ctx context.Context, req *api.OrderItemRemoveReq) (res *api.OrderItemRemoveRes, err error) {
	_, err = dao.OrderItem.Ctx(ctx).Where("order_item_id", req.OrderItemId).Delete()
	if err != nil {
		return nil, err
	}
	return &api.OrderItemRemoveRes{}, nil
}
