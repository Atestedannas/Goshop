package order_base

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"
)

// 不可编辑/删除的订单状态（已支付=2, 已发货=3, 已完成=4）
var lockedOrderStates = map[uint]bool{2: true, 3: true, 4: true}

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

// List 订单基础列表（普通用户只能查自己的订单）
func (s *sOrderBase) List(ctx context.Context, req *api.OrderBaseListReq) (res *api.OrderBaseListRes, err error) {
	m := dao.OrderBase.Ctx(ctx)

	// 普通用户始终只能查自己的订单
	userId := getUserId(ctx)
	if userId > 0 {
		m = m.Where("user_id", userId)
	}

	if req.OrderNumber != "" {
		m = m.WhereLike("order_number", "%"+req.OrderNumber+"%")
	}
	if req.OrderStateId > 0 {
		m = m.Where("order_state_id", req.OrderStateId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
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

	ok, err := g.Redis().SetNX(ctx, lockKey, 1)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, gerror.New("请勿重复提交订单")
	}
	_, _ = g.Redis().Expire(ctx, lockKey, 30)

	// 幂等检查
	count, err := dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Count()
	if err != nil {
		_, _ = g.Redis().Del(ctx, lockKey)
		return nil, err
	}
	if count > 0 {
		return nil, gerror.New("订单编号已存在")
	}

	userId := getUserId(ctx)
	_, err = dao.OrderBase.Ctx(ctx).Data(do.OrderBase{
		OrderId:            req.OrderId,
		OrderNumber:        req.OrderNumber,
		OrderTime:          time.Now().Format("2006-01-02 15:04:05"),
		OrderProductAmount: req.OrderProductAmount,
		OrderPaymentAmount: req.OrderPaymentAmount,
		CurrencyId:         req.CurrencyId,
		CurrencySymbolLeft: req.CurrencySymbolLeft,
		StoreId:            req.StoreId,
		StoreName:          req.StoreName,
		UserId:             userId,
		UserNickname:       req.UserNickname,
		OrderStateId:       req.OrderStateId,
	}).Insert()
	if err != nil {
		_, _ = g.Redis().Del(ctx, lockKey)
		return nil, err
	}

	return &api.OrderBaseAddRes{OrderId: req.OrderId}, nil
}

// Edit 编辑订单基础（已支付/已发货/已完成的订单不允许修改）
func (s *sOrderBase) Edit(ctx context.Context, req *api.OrderBaseEditReq) (res *api.OrderBaseEditRes, err error) {
	// 查询当前订单状态
	var current struct {
		OrderStateId uint
		UserId       uint
	}
	err = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Fields("order_state_id, user_id").Scan(&current)
	if err != nil {
		return nil, err
	}
	if lockedOrderStates[current.OrderStateId] {
		return nil, gerror.New("订单当前状态不允许修改")
	}

	userId := getUserId(ctx)
	_, err = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Data(do.OrderBase{
		OrderNumber:        req.OrderNumber,
		OrderProductAmount: req.OrderProductAmount,
		OrderPaymentAmount: req.OrderPaymentAmount,
		CurrencyId:         req.CurrencyId,
		CurrencySymbolLeft: req.CurrencySymbolLeft,
		StoreId:            req.StoreId,
		StoreName:          req.StoreName,
		UserId:             userId,
		UserNickname:       req.UserNickname,
		OrderStateId:       req.OrderStateId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderBaseEditRes{OrderId: req.OrderId}, nil
}

// Remove 删除订单基础（已支付/已发货/已完成的订单不允许删除）
func (s *sOrderBase) Remove(ctx context.Context, req *api.OrderBaseRemoveReq) (res *api.OrderBaseRemoveRes, err error) {
	// 查询当前订单状态
	var current struct{ OrderStateId uint }
	err = dao.OrderBase.Ctx(ctx).Where("order_id", req.OrderId).Fields("order_state_id").Scan(&current)
	if err != nil {
		return nil, err
	}
	if lockedOrderStates[current.OrderStateId] {
		return nil, gerror.New("订单当前状态不允许删除")
	}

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
