package product_item_seq

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductItemSeq struct{}

func init() {
	service.RegisterProductItemSeq(&sProductItemSeq{})
}

func (s *sProductItemSeq) List(ctx context.Context, req *api.ProductItemSeqListReq) (res *api.ProductItemSeqListRes, err error) {
	m := dao.ProductItemSeq.Ctx(ctx)
	if req.ItemId > 0 {
		m = m.Where("item_id", req.ItemId)
	}
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductItemSeqItem
	err = m.Page(req.Page, req.Size).Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductItemSeqListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductItemSeq) Add(ctx context.Context, req *api.ProductItemSeqAddReq) (res *api.ProductItemSeqAddRes, err error) {
	_, err = dao.ProductItemSeq.Ctx(ctx).Data(do.ProductItemSeq{
		ProductItemSeqId:  req.ProductItemSeqId,
		ProductItemSeqVal: req.ProductItemSeqVal,
		ItemId:            req.ItemId,
		ProductId:         req.ProductId,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.ProductItemSeqAddRes{}, nil
}

func (s *sProductItemSeq) Edit(ctx context.Context, req *api.ProductItemSeqEditReq) (res *api.ProductItemSeqEditRes, err error) {
	_, err = dao.ProductItemSeq.Ctx(ctx).Where("product_item_seq_id", req.ProductItemSeqId).Data(do.ProductItemSeq{
		ProductItemSeqVal: req.ProductItemSeqVal,
		ItemId:            req.ItemId,
		ProductId:         req.ProductId,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductItemSeqEditRes{}, nil
}

func (s *sProductItemSeq) Remove(ctx context.Context, req *api.ProductItemSeqRemoveReq) (res *api.ProductItemSeqRemoveRes, err error) {
	result, err := dao.ProductItemSeq.Ctx(ctx).Where("product_item_seq_id", req.ProductItemSeqId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("序号记录不存在或已删除")
	}
	return &api.ProductItemSeqRemoveRes{}, nil
}
