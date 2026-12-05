package order_info

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sOrderInfo struct{}

func init() {
	service.RegisterOrderInfo(&sOrderInfo{})
}

// List 订单信息列表
func (s *sOrderInfo) List(ctx context.Context, req *api.OrderInfoListReq) (res *api.OrderInfoListRes, err error) {
	m := dao.OrderInfo.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
	}
	// 始终限制为当前登录用户的订单
	userId := getUserId(ctx)
	if userId > 0 {
		m = m.Where("user_id", userId)
	}
	if req.OrderStateId > 0 {
		m = m.Where("order_state_id", req.OrderStateId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.OrderInfoItem
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderInfoListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单信息
func (s *sOrderInfo) Add(ctx context.Context, req *api.OrderInfoAddReq) (res *api.OrderInfoAddRes, err error) {
	count, err := dao.OrderInfo.Ctx(ctx).Where("order_id", req.OrderId).Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("订单编号已存在")
	}
	_, err = dao.OrderInfo.Ctx(ctx).Data(do.OrderInfo{
		OrderId:                     req.OrderId,
		OrderTitle:                  req.OrderTitle,
		StoreId:                     req.StoreId,
		SubsiteId:                   req.SubsiteId,
		UserId:                      getUserId(ctx),
		KindId:                      req.KindId,
		OrderLockStatus:             req.OrderLockStatus,
		OrderIsSettlemented:         req.OrderIsSettlemented,
		OrderBuyerEvaluationStatus:  req.OrderBuyerEvaluationStatus,
		OrderSellerEvaluationStatus: req.OrderSellerEvaluationStatus,
		OrderBuyerHidden:            req.OrderBuyerHidden,
		OrderShopHidden:             req.OrderShopHidden,
		PaymentTypeId:               req.PaymentTypeId,
		OrderStateId:                req.OrderStateId,
		OrderIsReview:               req.OrderIsReview,
		OrderFinanceReview:          req.OrderFinanceReview,
		OrderIsPaid:                 req.OrderIsPaid,
		OrderIsOut:                  req.OrderIsOut,
		OrderIsShipped:              req.OrderIsShipped,
		OrderIsReceived:             req.OrderIsReceived,
		ChainId:                     req.ChainId,
		DeliveryTypeId:              req.DeliveryTypeId,
		OrderIsOffline:              req.OrderIsOffline,
		OrderExpressPrint:           req.OrderExpressPrint,
		ActivityId:                  req.ActivityId,
		ActivityTypeId:              req.ActivityTypeId,
		SalespersonId:               req.SalespersonId,
		OrderIsSync:                 req.OrderIsSync,
		StoreIsSelfsupport:          req.StoreIsSelfsupport,
		StoreType:                   req.StoreType,
		OrderErpId:                  req.OrderErpId,
		DistributorUserId:           req.DistributorUserId,
		OrderIsCb:                   req.OrderIsCb,
		OrderIsCbSync:               req.OrderIsCbSync,
		SrcOrderId:                  req.SrcOrderId,
		OrderIsTransfer:             req.OrderIsTransfer,
		OrderIsTransferNote:         req.OrderIsTransferNote,
		OrderFxIsSettlemented:       req.OrderFxIsSettlemented,
		OrderType:                   req.OrderType,
		OrderWithdrawConfirm:        req.OrderWithdrawConfirm,
		PaymentFormId:               req.PaymentFormId,
		CartTypeId:                  req.CartTypeId,
		CardKindId:                  req.CardKindId,
		CreateTime:                  req.CreateTime,
		UpdateTime:                  req.UpdateTime,
		Version:                     req.Version,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.OrderInfoAddRes{OrderId: req.OrderId}, nil
}

// Edit 编辑订单信息
func (s *sOrderInfo) Edit(ctx context.Context, req *api.OrderInfoEditReq) (res *api.OrderInfoEditRes, err error) {
	_, err = dao.OrderInfo.Ctx(ctx).Where("order_id", req.OrderId).Data(do.OrderInfo{
		OrderTitle:                  req.OrderTitle,
		StoreId:                     req.StoreId,
		SubsiteId:                   req.SubsiteId,
		UserId:                      getUserId(ctx),
		KindId:                      req.KindId,
		OrderLockStatus:             req.OrderLockStatus,
		OrderIsSettlemented:         req.OrderIsSettlemented,
		OrderBuyerEvaluationStatus:  req.OrderBuyerEvaluationStatus,
		OrderSellerEvaluationStatus: req.OrderSellerEvaluationStatus,
		OrderBuyerHidden:            req.OrderBuyerHidden,
		OrderShopHidden:             req.OrderShopHidden,
		PaymentTypeId:               req.PaymentTypeId,
		OrderStateId:                req.OrderStateId,
		OrderIsReview:               req.OrderIsReview,
		OrderFinanceReview:          req.OrderFinanceReview,
		OrderIsPaid:                 req.OrderIsPaid,
		OrderIsOut:                  req.OrderIsOut,
		OrderIsShipped:              req.OrderIsShipped,
		OrderIsReceived:             req.OrderIsReceived,
		ChainId:                     req.ChainId,
		DeliveryTypeId:              req.DeliveryTypeId,
		OrderIsOffline:              req.OrderIsOffline,
		OrderExpressPrint:           req.OrderExpressPrint,
		ActivityId:                  req.ActivityId,
		ActivityTypeId:              req.ActivityTypeId,
		SalespersonId:               req.SalespersonId,
		OrderIsSync:                 req.OrderIsSync,
		StoreIsSelfsupport:          req.StoreIsSelfsupport,
		StoreType:                   req.StoreType,
		OrderErpId:                  req.OrderErpId,
		DistributorUserId:           req.DistributorUserId,
		OrderIsCb:                   req.OrderIsCb,
		OrderIsCbSync:               req.OrderIsCbSync,
		SrcOrderId:                  req.SrcOrderId,
		OrderIsTransfer:             req.OrderIsTransfer,
		OrderIsTransferNote:         req.OrderIsTransferNote,
		OrderFxIsSettlemented:       req.OrderFxIsSettlemented,
		OrderType:                   req.OrderType,
		OrderWithdrawConfirm:        req.OrderWithdrawConfirm,
		PaymentFormId:               req.PaymentFormId,
		CartTypeId:                  req.CartTypeId,
		CardKindId:                  req.CardKindId,
		CreateTime:                  req.CreateTime,
		UpdateTime:                  req.UpdateTime,
		Version:                     req.Version,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderInfoEditRes{OrderId: req.OrderId}, nil
}

// Remove 删除订单信息
func (s *sOrderInfo) Remove(ctx context.Context, req *api.OrderInfoRemoveReq) (res *api.OrderInfoRemoveRes, err error) {
	result, err := dao.OrderInfo.Ctx(ctx).Where("order_id", req.OrderId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("订单信息不存在或已删除")
	}
	return &api.OrderInfoRemoveRes{}, nil
}
