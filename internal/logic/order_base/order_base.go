package order_base

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

// getUserId 从 Context 中获取当前登录用户 ID
func getUserId(ctx context.Context) uint {
	r := g.RequestFromCtx(ctx)
	if r == nil {
		return 0
	}
	return r.GetCtxVar("userId").Uint()
}

type sOrderBase struct{}

func init() {
	service.RegisterOrderBase(&sOrderBase{})
}

// List 订单基础列表
func (s *sOrderBase) List(ctx context.Context, req *api.OrderBaseListReq) (res *api.OrderBaseListRes, err error) {
	m := dao.OrderBase.Ctx(ctx)
	if req.OrderNumber != "" {
		m = m.WhereLike("order_number", "%"+req.OrderNumber+"%")
	}
	if req.OrderStateId > 0 {
		m = m.Where("order_state_id", req.OrderStateId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
	}
	if req.UserId > 0 {
		m = m.Where("user_id", getUserId(ctx))
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.OrderBaseItem
	err = m.Page(req.Page, req.Size).OrderDesc("order_time").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderBaseListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单基础
func (s *sOrderBase) Add(ctx context.Context, req *api.OrderBaseAddReq) (res *api.OrderBaseAddRes, err error) {
	lockKey := fmt.Sprintf("goshop:order:idempotent:%s", req.OrderId)

	//fixme  设置了一个key   return bool
	ok, err := g.Redis().SetNX(ctx, lockKey, 1)
	if err != nil {
		return nil, err // Redis 异常，安全起见拒绝
	}
	if !ok {
		return nil, gerror.New("请勿重复提交订单")
	}
	_, _ = g.Redis().Expire(ctx, lockKey, 30) // 5分钟自动过期

	// 2. 原有的 DB 检查（保留，双重保险）
	count, err := dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Count()
	if err != nil {
		_, _ = g.Redis().Del(ctx, lockKey) // Redis 锁释放
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("订单编号已存在")
	}

	// 3. 插入
	_, err = dao.OrderBase.Ctx(ctx).Data(do.OrderBase{
		// ... 字段不变 ...
	}).Insert()
	if err != nil {
		_, _ = g.Redis().Del(ctx, lockKey) // 插入失败释放锁，允许重试
		return nil, err
	}

	return &api.OrderBaseAddRes{OrderId: req.OrderId}, nil

}

// Edit 编辑订单基础
func (s *sOrderBase) Edit(ctx context.Context, req *api.OrderBaseEditReq) (res *api.OrderBaseEditRes, err error) {
	_, err = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Data(do.OrderBase{
		OrderNumber:        req.OrderNumber,
		OrderProductAmount: req.OrderProductAmount,
		OrderPaymentAmount: req.OrderPaymentAmount,
		CurrencyId:         req.CurrencyId,
		CurrencySymbolLeft: req.CurrencySymbolLeft,
		StoreId:            req.StoreId,
		StoreName:          req.StoreName,
		UserId:             getUserId(ctx),
		UserNickname:       req.UserNickname,
		OrderStateId:       req.OrderStateId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderBaseEditRes{OrderId: req.OrderId}, nil
}

// Remove 删除订单基础
func (s *sOrderBase) Remove(ctx context.Context, req *api.OrderBaseRemoveReq) (res *api.OrderBaseRemoveRes, err error) {
	result, err := dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("订单不存在或已删除")
	}
	return &api.OrderBaseRemoveRes{}, nil
}
