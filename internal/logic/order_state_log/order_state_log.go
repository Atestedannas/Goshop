package order_state_log

import (
	"context"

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

type sOrderStateLog struct{}

func init() {
	service.RegisterOrderStateLog(&sOrderStateLog{})
}

// List 订单状态日志列表
func (s *sOrderStateLog) List(ctx context.Context, req *api.OrderStateLogListReq) (res *api.OrderStateLogListRes, err error) {
	m := dao.OrderStateLog.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	var items []api.OrderStateLogItem
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderStateLogListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单状态日志
func (s *sOrderStateLog) Add(ctx context.Context, req *api.OrderStateLogAddReq) (res *api.OrderStateLogAddRes, err error) {
	result, err := dao.OrderStateLog.Ctx(ctx).Data(do.OrderStateLog{
		OrderId:          req.OrderId,
		OrderStateId:     req.OrderStateId,
		OrderStatePreId:  req.OrderStatePreId,
		OrderStateType:   req.OrderStateType,
		UserId:           getUserId(ctx),
		UserAccount:      req.UserAccount,
		OrderStateNote:   req.OrderStateNote,
		OrderStateTime:   req.OrderStateTime,
		OrderStateIsSync: req.OrderStateIsSync,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.OrderStateLogAddRes{OrderStateLogId: uint(id)}, nil
}

// Edit 编辑订单状态日志
func (s *sOrderStateLog) Edit(ctx context.Context, req *api.OrderStateLogEditReq) (res *api.OrderStateLogEditRes, err error) {
	_, err = dao.OrderStateLog.Ctx(ctx).Where("order_state_log_id", req.OrderStateLogId).Data(do.OrderStateLog{
		OrderId:          req.OrderId,
		OrderStateId:     req.OrderStateId,
		OrderStatePreId:  req.OrderStatePreId,
		OrderStateType:   req.OrderStateType,
		UserId:           getUserId(ctx),
		UserAccount:      req.UserAccount,
		OrderStateNote:   req.OrderStateNote,
		OrderStateTime:   req.OrderStateTime,
		OrderStateIsSync: req.OrderStateIsSync,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderStateLogEditRes{OrderStateLogId: req.OrderStateLogId}, nil
}

// Remove 删除订单状态日志
func (s *sOrderStateLog) Remove(ctx context.Context, req *api.OrderStateLogRemoveReq) (res *api.OrderStateLogRemoveRes, err error) {
	_, err = dao.OrderStateLog.Ctx(ctx).Where("order_state_log_id", req.OrderStateLogId).Delete()
	if err != nil {
		return nil, err
	}
	return &api.OrderStateLogRemoveRes{}, nil
}
