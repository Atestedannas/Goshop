package order_return_reason

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"
)

type sOrderReturnReason struct{}

func init() {
	service.RegisterOrderReturnReason(&sOrderReturnReason{})
}

// List 退货原因列表
func (s *sOrderReturnReason) List(ctx context.Context, req *api.OrderReturnReasonListReq) (res *api.OrderReturnReasonListRes, err error) {
	m := dao.OrderReturnReason.Ctx(ctx)
	if req.ReturnReasonName != "" {
		m = m.Where("return_reason_name like ?", "%"+req.ReturnReasonName+"%")
	}
	var items []api.OrderReturnReasonItem
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnReasonListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增退货原因
func (s *sOrderReturnReason) Add(ctx context.Context, req *api.OrderReturnReasonAddReq) (res *api.OrderReturnReasonAddRes, err error) {
	result, err := dao.OrderReturnReason.Ctx(ctx).Data(do.OrderReturnReason{
		ReturnReasonName: req.ReturnReasonName,
		ReturnReasonSort: req.ReturnReasonSort,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.OrderReturnReasonAddRes{ReturnReasonId: uint(id)}, nil
}

// Edit 编辑退货原因
func (s *sOrderReturnReason) Edit(ctx context.Context, req *api.OrderReturnReasonEditReq) (res *api.OrderReturnReasonEditRes, err error) {
	_, err = dao.OrderReturnReason.Ctx(ctx).Where("return_reason_id", req.ReturnReasonId).Data(do.OrderReturnReason{
		ReturnReasonName: req.ReturnReasonName,
		ReturnReasonSort: req.ReturnReasonSort,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnReasonEditRes{ReturnReasonId: req.ReturnReasonId}, nil
}

// Remove 删除退货原因
func (s *sOrderReturnReason) Remove(ctx context.Context, req *api.OrderReturnReasonRemoveReq) (res *api.OrderReturnReasonRemoveRes, err error) {
	_, err = dao.OrderReturnReason.Ctx(ctx).Where("return_reason_id", req.ReturnReasonId).Delete()
	if err != nil {
		return nil, err
	}
	return &api.OrderReturnReasonRemoveRes{}, nil
}
