package order_data

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sOrderData struct{}

func init() {
	service.RegisterOrderData(&sOrderData{})
}

// List 订单数据列表
func (s *sOrderData) List(ctx context.Context, req *api.OrderDataListReq) (res *api.OrderDataListRes, err error) {
	m := dao.OrderData.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.OrderDataItem
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderDataListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单数据
func (s *sOrderData) Add(ctx context.Context, req *api.OrderDataAddReq) (res *api.OrderDataAddRes, err error) {
	count, err := dao.OrderData.Ctx(ctx).Where("order_id", req.OrderId).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("该订单数据已存在")
	}
	_, err = dao.OrderData.Ctx(ctx).Data(do.OrderData{
		OrderId:                  req.OrderId,
		OrderDesc:                req.OrderDesc,
		OrderDelayTime:           req.OrderDelayTime,
		DeliveryTypeId:           req.DeliveryTypeId,
		DeliveryTimeId:           req.DeliveryTimeId,
		DeliveryTime:             req.DeliveryTime,
		DeliveryIstimer:          req.DeliveryIstimer,
		OrderMessage:             req.OrderMessage,
		OrderItemAmount:          req.OrderItemAmount,
		OrderDiscountAmount:      req.OrderDiscountAmount,
		OrderAdjustFee:           req.OrderAdjustFee,
		OrderPointsFee:           req.OrderPointsFee,
		OrderShippingFeeAmount:   req.OrderShippingFeeAmount,
		OrderShippingFee:         req.OrderShippingFee,
		VoucherId:                req.VoucherId,
		VoucherNumber:            req.VoucherNumber,
		VoucherPrice:             req.VoucherPrice,
		RedpacketId:              req.RedpacketId,
		RedpacketNumber:          req.RedpacketNumber,
		RedpacketPrice:           req.RedpacketPrice,
		OrderRedpacketPrice:      req.OrderRedpacketPrice,
		OrderResourceExt1:        req.OrderResourceExt1,
		OrderResourceExt2:        req.OrderResourceExt2,
		OrderResourceExt3:        req.OrderResourceExt3,
		TradePaymentMoney:        req.TradePaymentMoney,
		TradePaymentRechargeCard: req.TradePaymentRechargeCard,
		TradePaymentCredit:       req.TradePaymentCredit,
		OrderRefundStatus:        req.OrderRefundStatus,
		OrderRefundAmount:        req.OrderRefundAmount,
		OrderRefundAgreeAmount:   req.OrderRefundAgreeAmount,
		OrderRefundAgreeCash:     req.OrderRefundAgreeCash,
		OrderRefundAgreePoints:   req.OrderRefundAgreePoints,
		OrderReturnStatus:        req.OrderReturnStatus,
		OrderReturnNum:           req.OrderReturnNum,
		OrderReturnIds:           req.OrderReturnIds,
		OrderCommissionFee:       req.OrderCommissionFee,
		OrderCommissionFeeRefund: req.OrderCommissionFeeRefund,
		OrderPointsAdd:           req.OrderPointsAdd,
		OrderActivityData:        req.OrderActivityData,
		OrderCancelIdentity:      req.OrderCancelIdentity,
		OrderCancelReason:        req.OrderCancelReason,
		OrderBpAdd:               req.OrderBpAdd,
		OrderRebate:              req.OrderRebate,
		BuyerMobile:              req.BuyerMobile,
		BuyerContacter:           req.BuyerContacter,
		ActivityManhuiId:         req.ActivityManhuiId,
		ActivityDoublePointsId:   req.ActivityDoublePointsId,
		OrderDoublePointsAdd:     req.OrderDoublePointsAdd,
		ActivityVoucherId:        req.ActivityVoucherId,
		OrderActivityManhuiState: req.OrderActivityManhuiState,
		Version:                  req.Version,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.OrderDataAddRes{OrderId: req.OrderId}, nil
}

// Edit 编辑订单数据
func (s *sOrderData) Edit(ctx context.Context, req *api.OrderDataEditReq) (res *api.OrderDataEditRes, err error) {
	_, err = dao.OrderData.Ctx(ctx).Where("order_id", req.OrderId).Data(do.OrderData{
		OrderDesc:                req.OrderDesc,
		OrderDelayTime:           req.OrderDelayTime,
		DeliveryTypeId:           req.DeliveryTypeId,
		DeliveryTimeId:           req.DeliveryTimeId,
		DeliveryTime:             req.DeliveryTime,
		DeliveryIstimer:          req.DeliveryIstimer,
		OrderMessage:             req.OrderMessage,
		OrderItemAmount:          req.OrderItemAmount,
		OrderDiscountAmount:      req.OrderDiscountAmount,
		OrderAdjustFee:           req.OrderAdjustFee,
		OrderPointsFee:           req.OrderPointsFee,
		OrderShippingFeeAmount:   req.OrderShippingFeeAmount,
		OrderShippingFee:         req.OrderShippingFee,
		VoucherId:                req.VoucherId,
		VoucherNumber:            req.VoucherNumber,
		VoucherPrice:             req.VoucherPrice,
		RedpacketId:              req.RedpacketId,
		RedpacketNumber:          req.RedpacketNumber,
		RedpacketPrice:           req.RedpacketPrice,
		OrderRedpacketPrice:      req.OrderRedpacketPrice,
		OrderResourceExt1:        req.OrderResourceExt1,
		OrderResourceExt2:        req.OrderResourceExt2,
		OrderResourceExt3:        req.OrderResourceExt3,
		TradePaymentMoney:        req.TradePaymentMoney,
		TradePaymentRechargeCard: req.TradePaymentRechargeCard,
		TradePaymentCredit:       req.TradePaymentCredit,
		OrderRefundStatus:        req.OrderRefundStatus,
		OrderRefundAmount:        req.OrderRefundAmount,
		OrderRefundAgreeAmount:   req.OrderRefundAgreeAmount,
		OrderRefundAgreeCash:     req.OrderRefundAgreeCash,
		OrderRefundAgreePoints:   req.OrderRefundAgreePoints,
		OrderReturnStatus:        req.OrderReturnStatus,
		OrderReturnNum:           req.OrderReturnNum,
		OrderReturnIds:           req.OrderReturnIds,
		OrderCommissionFee:       req.OrderCommissionFee,
		OrderCommissionFeeRefund: req.OrderCommissionFeeRefund,
		OrderPointsAdd:           req.OrderPointsAdd,
		OrderActivityData:        req.OrderActivityData,
		OrderCancelIdentity:      req.OrderCancelIdentity,
		OrderCancelReason:        req.OrderCancelReason,
		OrderBpAdd:               req.OrderBpAdd,
		OrderRebate:              req.OrderRebate,
		BuyerMobile:              req.BuyerMobile,
		BuyerContacter:           req.BuyerContacter,
		ActivityManhuiId:         req.ActivityManhuiId,
		ActivityDoublePointsId:   req.ActivityDoublePointsId,
		OrderDoublePointsAdd:     req.OrderDoublePointsAdd,
		ActivityVoucherId:        req.ActivityVoucherId,
		OrderActivityManhuiState: req.OrderActivityManhuiState,
		Version:                  req.Version,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderDataEditRes{OrderId: req.OrderId}, nil
}

// Remove 删除订单数据
func (s *sOrderData) Remove(ctx context.Context, req *api.OrderDataRemoveReq) (res *api.OrderDataRemoveRes, err error) {
	result, err := dao.OrderData.Ctx(ctx).Where("order_id", req.OrderId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("订单数据不存在或已删除")
	}
	return &api.OrderDataRemoveRes{}, nil
}
