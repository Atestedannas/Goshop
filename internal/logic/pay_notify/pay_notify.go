package pay_notify

import (
	"context"
	"fmt"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

type sPayNotify struct{}

func init() {
	service.RegisterPayNotify(&sPayNotify{})
}

// Notify 支付回调处理（String + SETNX 幂等，同一 transactionId 只处理一次）
// 步骤：幂等检查 → 更新订单状态 → 扣减用户余额
func (s *sPayNotify) Notify(ctx context.Context, req *api.PayNotifyReq) (res *api.PayNotifyRes, err error) {
	idempotentKey := fmt.Sprintf("goshop:pay:notify:%s", req.TransactionId)

	ok, err := g.Redis().SetNX(ctx, idempotentKey, 1)
	if err != nil {
		return nil, gerror.New("系统繁忙，请稍后重试")
	}
	if !ok {
		return &api.PayNotifyRes{Success: true, Message: "已处理"}, nil
	}
	_, _ = g.Redis().Expire(ctx, idempotentKey, 86400)

	// 1. 更新订单状态（payStatus=1 支付成功 → 更新为已支付状态 2）
	orderStateId := req.PayStatus + 1
	_, err = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Data(g.Map{
		"order_state_id": orderStateId,
	}).Update()
	if err != nil {
		_, _ = g.Redis().Del(ctx, idempotentKey)
		return nil, gerror.Newf("订单状态更新失败: %v", err)
	}

	// 2. 获取订单金额和用户信息用于扣款
	var orderInfo struct {
		OrderPaymentAmount float64
		UserId             uint
	}
	err = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).
		Fields("order_payment_amount, user_id").Scan(&orderInfo)
	if err != nil || orderInfo.UserId == 0 {
		// 订单不存在或无用户信息，回滚订单状态
		_, _ = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Data(g.Map{
			"order_state_id": 1,
		}).Update()
		_, _ = g.Redis().Del(ctx, idempotentKey)
		return nil, gerror.New("订单信息查询失败")
	}

	// 3. 扣减用户余额（amount 由回调传入，若未传则用订单金额）
	amount := req.PayAmount
	if amount <= 0 {
		amount = orderInfo.OrderPaymentAmount
	}
	if amount > 0 {
		_, err = service.Account().Consume(ctx, orderInfo.UserId, amount,
			fmt.Sprintf("订单支付: %s", req.OrderId))
		if err != nil {
			// 扣款失败：回滚订单状态为待支付
			_, _ = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Data(g.Map{
				"order_state_id": 1,
			}).Update()
			_, _ = g.Redis().Del(ctx, idempotentKey)
			return nil, gerror.Newf("余额扣款失败: %v", err)
		}
	}

	return &api.PayNotifyRes{Success: true, Message: "处理成功"}, nil
}
