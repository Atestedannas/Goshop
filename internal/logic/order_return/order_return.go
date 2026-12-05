package order_return

import (
	"context"
	"fmt"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/frame/g"
)

type sOrderReturn struct{}

func init() {
	service.RegisterOrderReturn(&sOrderReturn{})
}

// 退单已审核通过的状态 ID（需根据实际业务定义，此处 2=审核通过）
const returnStateApproved = 2

// List 退单列表
func (s *sOrderReturn) List(ctx context.Context, req *api.OrderReturnListReq) (res *api.OrderReturnListRes, err error) {
	m := dao.OrderReturn.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
	}
	if req.BuyerUserId > 0 {
		m = m.Where("buyer_user_id", req.BuyerUserId)
	}
	var items []api.OrderReturnListItem
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增退单
func (s *sOrderReturn) Add(ctx context.Context, req *api.OrderReturnAddReq) (res *api.OrderReturnAddRes, err error) {
	_, err = dao.OrderReturn.Ctx(ctx).Data(do.OrderReturn{
		ReturnId:               req.ReturnId,
		ServiceTypeId:          req.ServiceTypeId,
		OrderId:                req.OrderId,
		ReturnRefundAmount:     req.ReturnRefundAmount,
		ReturnRefundPoint:      req.ReturnRefundPoint,
		StoreId:                req.StoreId,
		BuyerUserId:            req.BuyerUserId,
		BuyerStoreId:           req.BuyerStoreId,
		ReturnAddTime:          req.ReturnAddTime,
		ReturnReasonId:         req.ReturnReasonId,
		ReturnBuyerMessage:     req.ReturnBuyerMessage,
		ReturnAddrContacter:    req.ReturnAddrContacter,
		ReturnTel:              req.ReturnTel,
		ReturnAddr:             req.ReturnAddr,
		ReturnPostCode:         req.ReturnPostCode,
		ExpressId:              req.ExpressId,
		ReturnTrackingName:     req.ReturnTrackingName,
		ReturnTrackingNumber:   req.ReturnTrackingNumber,
		PlantformReturnStateId: req.PlantformReturnStateId,
		ReturnStateId:          req.ReturnStateId,
		ReturnIsPaid:           req.ReturnIsPaid,
		ReturnIsShippingFee:    req.ReturnIsShippingFee,
		ReturnShippingFee:      req.ReturnShippingFee,
		ReturnFlag:             req.ReturnFlag,
		ReturnType:             req.ReturnType,
		ReturnOrderLock:        req.ReturnOrderLock,
		ReturnItemStateId:      req.ReturnItemStateId,
		ReturnStoreMessage:     req.ReturnStoreMessage,
		ReturnCommisionFee:     req.ReturnCommisionFee,
		ReturnPlatformMessage:  req.ReturnPlatformMessage,
		ReturnIsSettlemented:   req.ReturnIsSettlemented,
		ReturnChannelCode:      req.ReturnChannelCode,
		ReturnChannelFlag:      req.ReturnChannelFlag,
		ReturnChannelTransId:   req.ReturnChannelTransId,
		DepositTradeNo:         req.DepositTradeNo,
		PaymentChannelId:       req.PaymentChannelId,
		TradePaymentAmount:     req.TradePaymentAmount,
		ReturnContactName:      req.ReturnContactName,
		ReturnStoreUserId:      req.ReturnStoreUserId,
		ReturnWithdrawConfirm:  req.ReturnWithdrawConfirm,
		ReturnFinancialConfirm: req.ReturnFinancialConfirm,
		SubsiteId:              req.SubsiteId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnAddRes{ReturnId: req.ReturnId}, nil
}

// Edit 编辑退单（状态为审核通过时，自动退款 + 回滚库存）
func (s *sOrderReturn) Edit(ctx context.Context, req *api.OrderReturnEditReq) (res *api.OrderReturnEditRes, err error) {
	// 查询旧状态用于判断是否需要执行退款
	var oldState struct {
		ReturnStateId      uint
		BuyerUserId        uint
		ReturnRefundAmount float64
		OrderId            string
	}
	err = dao.OrderReturn.Ctx(ctx).Where("return_id", req.ReturnId).
		Fields("return_state_id, buyer_user_id, return_refund_amount, order_id").Scan(&oldState)
	if err != nil {
		return nil, err
	}

	// 如果状态从非审核通过变为审核通过，执行退款和库存回滚
	if req.ReturnStateId == returnStateApproved && oldState.ReturnStateId != returnStateApproved {
		// 1. 退款到用户账户
		if req.ReturnRefundAmount > 0 && oldState.BuyerUserId > 0 {
			_, refundErr := service.Account().Recharge(ctx, oldState.BuyerUserId, req.ReturnRefundAmount,
				fmt.Sprintf("退单退款: %s", req.ReturnId))
			if refundErr != nil {
				return nil, fmt.Errorf("退款失败: %v", refundErr)
			}
		}

		// 2. 回滚库存（从 order_return_item 表中查询退单商品）
		var returnItems []struct {
			ItemId   uint64
			Quantity uint
		}
		err = dao.OrderReturnItem.Ctx(ctx).Where("return_id", req.ReturnId).
			Fields("item_id, order_item_quantity").Scan(&returnItems)
		if err == nil {
			for _, ri := range returnItems {
				if ri.ItemId > 0 && ri.Quantity > 0 {
					_, _ = g.DB().Model("product_item").Ctx(ctx).
						Where("item_id", ri.ItemId).
						Increment("item_quantity", ri.Quantity)
				}
			}
		}
	}

	// 更新退单
	_, err = dao.OrderReturn.Ctx(ctx).Where("return_id", req.ReturnId).Data(do.OrderReturn{
		ServiceTypeId:          req.ServiceTypeId,
		OrderId:                req.OrderId,
		ReturnRefundAmount:     req.ReturnRefundAmount,
		ReturnRefundPoint:      req.ReturnRefundPoint,
		StoreId:                req.StoreId,
		BuyerUserId:            req.BuyerUserId,
		BuyerStoreId:           req.BuyerStoreId,
		ReturnAddTime:          req.ReturnAddTime,
		ReturnReasonId:         req.ReturnReasonId,
		ReturnBuyerMessage:     req.ReturnBuyerMessage,
		ReturnAddrContacter:    req.ReturnAddrContacter,
		ReturnTel:              req.ReturnTel,
		ReturnAddr:             req.ReturnAddr,
		ReturnPostCode:         req.ReturnPostCode,
		ExpressId:              req.ExpressId,
		ReturnTrackingName:     req.ReturnTrackingName,
		ReturnTrackingNumber:   req.ReturnTrackingNumber,
		PlantformReturnStateId: req.PlantformReturnStateId,
		ReturnStateId:          req.ReturnStateId,
		ReturnIsPaid:           req.ReturnIsPaid,
		ReturnIsShippingFee:    req.ReturnIsShippingFee,
		ReturnShippingFee:      req.ReturnShippingFee,
		ReturnFlag:             req.ReturnFlag,
		ReturnType:             req.ReturnType,
		ReturnOrderLock:        req.ReturnOrderLock,
		ReturnItemStateId:      req.ReturnItemStateId,
		ReturnStoreMessage:     req.ReturnStoreMessage,
		ReturnCommisionFee:     req.ReturnCommisionFee,
		ReturnPlatformMessage:  req.ReturnPlatformMessage,
		ReturnIsSettlemented:   req.ReturnIsSettlemented,
		ReturnChannelCode:      req.ReturnChannelCode,
		ReturnChannelFlag:      req.ReturnChannelFlag,
		ReturnChannelTransId:   req.ReturnChannelTransId,
		DepositTradeNo:         req.DepositTradeNo,
		PaymentChannelId:       req.PaymentChannelId,
		TradePaymentAmount:     req.TradePaymentAmount,
		ReturnContactName:      req.ReturnContactName,
		ReturnStoreUserId:      req.ReturnStoreUserId,
		ReturnWithdrawConfirm:  req.ReturnWithdrawConfirm,
		ReturnFinancialConfirm: req.ReturnFinancialConfirm,
		SubsiteId:              req.SubsiteId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnEditRes{ReturnId: req.ReturnId}, nil
}

// Remove 删除退单
func (s *sOrderReturn) Remove(ctx context.Context, req *api.OrderReturnRemoveReq) (res *api.OrderReturnRemoveRes, err error) {
	_, err = dao.OrderReturn.Ctx(ctx).Where("return_id", req.ReturnId).Delete()
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnRemoveRes{}, nil
}
