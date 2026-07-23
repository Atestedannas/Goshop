package product_valid_period

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductValidPeriod struct{}

func init() {
	service.RegisterProductValidPeriod(&sProductValidPeriod{})
}

func (s *sProductValidPeriod) List(ctx context.Context, req *api.ProductValidPeriodListReq) (res *api.ProductValidPeriodListRes, err error) {
	m := dao.ProductValidPeriod.Ctx(ctx)
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductValidPeriodItem
	err = m.Page(req.Page, req.Size).Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductValidPeriodListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductValidPeriod) Add(ctx context.Context, req *api.ProductValidPeriodAddReq) (res *api.ProductValidPeriodAddRes, err error) {
	result, err := dao.ProductValidPeriod.Ctx(ctx).Data(do.ProductValidPeriod{
		ProductId:                   req.ProductId,
		ProductValidPeriod:          req.ProductValidPeriod,
		ProductValidityStart:        req.ProductValidityStart,
		ProductValidityEnd:          req.ProductValidityEnd,
		ProductValidityDuration:     req.ProductValidityDuration,
		ProductValidType:            req.ProductValidType,
		ProductServiceDateFlag:      req.ProductServiceDateFlag,
		ProductServiceContactorFlag: req.ProductServiceContactorFlag,
		ProductValidRefundFlag:      req.ProductValidRefundFlag,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductValidPeriodAddRes{PeriodId: uint64(id)}, nil
}

func (s *sProductValidPeriod) Edit(ctx context.Context, req *api.ProductValidPeriodEditReq) (res *api.ProductValidPeriodEditRes, err error) {
	_, err = dao.ProductValidPeriod.Ctx(ctx).Where("period_id", req.PeriodId).Data(do.ProductValidPeriod{
		ProductId:                   req.ProductId,
		ProductValidPeriod:          req.ProductValidPeriod,
		ProductValidityStart:        req.ProductValidityStart,
		ProductValidityEnd:          req.ProductValidityEnd,
		ProductValidityDuration:     req.ProductValidityDuration,
		ProductValidType:            req.ProductValidType,
		ProductServiceDateFlag:      req.ProductServiceDateFlag,
		ProductServiceContactorFlag: req.ProductServiceContactorFlag,
		ProductValidRefundFlag:      req.ProductValidRefundFlag,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductValidPeriodEditRes{}, nil
}

func (s *sProductValidPeriod) Remove(ctx context.Context, req *api.ProductValidPeriodRemoveReq) (res *api.ProductValidPeriodRemoveRes, err error) {
	result, err := dao.ProductValidPeriod.Ctx(ctx).Where("period_id", req.PeriodId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("有效期记录不存在或已删除")
	}
	return &api.ProductValidPeriodRemoveRes{}, nil
}
