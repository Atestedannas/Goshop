package product_log

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductLog struct{}

func init() {
	service.RegisterProductLog(&sProductLog{})
}

func (s *sProductLog) List(ctx context.Context, req *api.ProductLogListReq) (res *api.ProductLogListRes, err error) {
	m := dao.ProductLog.Ctx(ctx)
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductLogItem
	err = m.Page(req.Page, req.Size).Order("log_id DESC").Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductLogListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductLog) Add(ctx context.Context, req *api.ProductLogAddReq) (res *api.ProductLogAddRes, err error) {
	_, err = dao.ProductLog.Ctx(ctx).Data(do.ProductLog{
		ProductId:         req.ProductId,
		ProductStateId:    req.ProductStateId,
		ProductStatePreId: req.ProductStatePreId,
		ProductRemark:     req.ProductRemark,
		OperateUserId:     req.OperateUserId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.ProductLogAddRes{}, nil
}

func (s *sProductLog) Edit(ctx context.Context, req *api.ProductLogEditReq) (res *api.ProductLogEditRes, err error) {
	_, err = dao.ProductLog.Ctx(ctx).Where("log_id", req.LogId).Data(do.ProductLog{
		ProductStateId:    req.ProductStateId,
		ProductStatePreId: req.ProductStatePreId,
		ProductRemark:     req.ProductRemark,
		OperateUserId:     req.OperateUserId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductLogEditRes{}, nil
}

func (s *sProductLog) Remove(ctx context.Context, req *api.ProductLogRemoveReq) (res *api.ProductLogRemoveRes, err error) {
	result, err := dao.ProductLog.Ctx(ctx).Where("log_id", req.LogId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("日志记录不存在或已删除")
	}
	return &api.ProductLogRemoveRes{}, nil
}
