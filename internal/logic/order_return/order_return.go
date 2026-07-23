package order_return

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"
)

type sOrderReturn struct{}

func init() {
	service.RegisterOrderReturn(&sOrderReturn{})
}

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

// Edit 编辑退单
func (s *sOrderReturn) Edit(ctx context.Context, req *api.OrderReturnEditReq) (res *api.OrderReturnEditRes, err error) {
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
