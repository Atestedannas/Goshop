package order_logistics

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"
)

type sOrderLogistics struct{}

func init() {
	service.RegisterOrderLogistics(&sOrderLogistics{})
}

// List 订单物流列表
func (s *sOrderLogistics) List(ctx context.Context, req *api.OrderLogisticsListReq) (res *api.OrderLogisticsListRes, err error) {
	m := dao.OrderLogistics.Ctx(ctx)
	if req.OrderId != "" {
		m = m.Where("order_id", req.OrderId)
	}
	var items []api.OrderLogisticsItem
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	err = m.Page(req.Page, req.Size).ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.OrderLogisticsListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

// Add 新增订单物流
func (s *sOrderLogistics) Add(ctx context.Context, req *api.OrderLogisticsAddReq) (res *api.OrderLogisticsAddRes, err error) {
	result, err := dao.OrderLogistics.Ctx(ctx).Data(do.OrderLogistics{
		OrderId:             req.OrderId,
		StockBillId:         req.StockBillId,
		OrderTrackingNumber: req.OrderTrackingNumber,
		LogisticsExplain:    req.LogisticsExplain,
		LogisticsTime:       req.LogisticsTime,
		LogisticsId:         req.LogisticsId,
		ExpressName:         req.ExpressName,
		ExpressId:           req.ExpressId,
		SsId:                req.SsId,
		LogisticsPhone:      req.LogisticsPhone,
		LogisticsMobile:     req.LogisticsMobile,
		LogisticsContacter:  req.LogisticsContacter,
		LogisticsAddress:    req.LogisticsAddress,
		LogisticsPostcode:   req.LogisticsPostcode,
		LogisticsEnable:     req.LogisticsEnable,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.OrderLogisticsAddRes{OrderLogisticsId: uint64(id)}, nil
}

// Edit 编辑订单物流
func (s *sOrderLogistics) Edit(ctx context.Context, req *api.OrderLogisticsEditReq) (res *api.OrderLogisticsEditRes, err error) {
	_, err = dao.OrderLogistics.Ctx(ctx).Where("order_logistics_id", req.OrderLogisticsId).Data(do.OrderLogistics{
		OrderId:             req.OrderId,
		StockBillId:         req.StockBillId,
		OrderTrackingNumber: req.OrderTrackingNumber,
		LogisticsExplain:    req.LogisticsExplain,
		LogisticsTime:       req.LogisticsTime,
		LogisticsId:         req.LogisticsId,
		ExpressName:         req.ExpressName,
		ExpressId:           req.ExpressId,
		SsId:                req.SsId,
		LogisticsPhone:      req.LogisticsPhone,
		LogisticsMobile:     req.LogisticsMobile,
		LogisticsContacter:  req.LogisticsContacter,
		LogisticsAddress:    req.LogisticsAddress,
		LogisticsPostcode:   req.LogisticsPostcode,
		LogisticsEnable:     req.LogisticsEnable,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.OrderLogisticsEditRes{OrderLogisticsId: req.OrderLogisticsId}, nil
}

// Remove 删除订单物流
func (s *sOrderLogistics) Remove(ctx context.Context, req *api.OrderLogisticsRemoveReq) (res *api.OrderLogisticsRemoveRes, err error) {
	_, err = dao.OrderLogistics.Ctx(ctx).Where("order_logistics_id", req.OrderLogisticsId).Delete()
	if err != nil {
		return nil, err
	}
	return &api.OrderLogisticsRemoveRes{}, nil
}
