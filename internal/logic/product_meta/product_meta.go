package product_meta

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductMeta struct{}

func init() {
	service.RegisterProductMeta(&sProductMeta{})
}

func (s *sProductMeta) List(ctx context.Context, req *api.ProductMetaListReq) (res *api.ProductMetaListRes, err error) {
	m := dao.ProductMeta.Ctx(ctx)
	if req.DataId > 0 {
		m = m.Where("data_id", req.DataId)
	}
	if req.MetaKey != "" {
		m = m.Where("meta_key", req.MetaKey)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductMetaItem
	err = m.Page(req.Page, req.Size).Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductMetaListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductMeta) Add(ctx context.Context, req *api.ProductMetaAddReq) (res *api.ProductMetaAddRes, err error) {
	_, err = dao.ProductMeta.Ctx(ctx).Data(do.ProductMeta{
		MetaId:       req.MetaId,
		DataId:       req.DataId,
		MetaKey:      req.MetaKey,
		MetaValue:    req.MetaValue,
		MetaDatatype: req.MetaDatatype,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.ProductMetaAddRes{}, nil
}

func (s *sProductMeta) Edit(ctx context.Context, req *api.ProductMetaEditReq) (res *api.ProductMetaEditRes, err error) {
	_, err = dao.ProductMeta.Ctx(ctx).Where("meta_id", req.MetaId).Data(do.ProductMeta{
		MetaValue:    req.MetaValue,
		MetaDatatype: req.MetaDatatype,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductMetaEditRes{}, nil
}

func (s *sProductMeta) Remove(ctx context.Context, req *api.ProductMetaRemoveReq) (res *api.ProductMetaRemoveRes, err error) {
	result, err := dao.ProductMeta.Ctx(ctx).Where("meta_id", req.MetaId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("元数据不存在或已删除")
	}
	return &api.ProductMetaRemoveRes{}, nil
}
