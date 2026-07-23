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
func (s *sPayNotify) Notify(ctx context.Context, req *api.PayNotifyReq) (res *api.PayNotifyRes, err error) {
	idempotentKey := fmt.Sprintf("goshop:pay:notify:%s", req.TransactionId)

	// SETNX：只有首次回调能写入成功，后续重复回调直接返回已处理
	ok, err := g.Redis().SetNX(ctx, idempotentKey, 1)
	if err != nil {
		return nil, gerror.New("系统繁忙，请稍后重试")
	}
	if !ok {
		return &api.PayNotifyRes{Success: true, Message: "已处理"}, nil
	}
	_, _ = g.Redis().Expire(ctx, idempotentKey, 86400) // 24 小时自动过期

	// 更新订单状态（payStatus=1 支付成功 → 更新为已支付状态 2）
	orderStateId := req.PayStatus + 1 // 由业务定义映射，此处 payStatus=1→orderStateId=2
	_, err = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Data(g.Map{
		"order_state_id": orderStateId,
	}).Update()
	if err != nil {
		_, _ = g.Redis().Del(ctx, idempotentKey) // 更新失败释放锁，允许重试
		return nil, gerror.Newf("订单状态更新失败: %v", err)
	}

	return &api.PayNotifyRes{Success: true, Message: "处理成功"}, nil
}
