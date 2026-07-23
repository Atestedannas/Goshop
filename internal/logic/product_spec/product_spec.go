package product_spec

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductSpec struct{}

func init() {
	service.RegisterProductSpec(&sProductSpec{})
}

func (s *sProductSpec) List(ctx context.Context, req *api.ProductSpecListReq) (res *api.ProductSpecListRes, err error) {
	m := dao.ProductSpec.Ctx(ctx)
	if req.SpecName != "" {
		m = m.WhereLike("spec_name", "%"+req.SpecName+"%")
	}
	if req.CategoryId > 0 {
		m = m.Where("category_id", req.CategoryId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductSpecInfo
	err = m.Page(req.Page, req.Size).OrderAsc("spec_sort").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductSpecListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductSpec) Add(ctx context.Context, req *api.ProductSpecAddReq) (res *api.ProductSpecAddRes, err error) {
	result, err := dao.ProductSpec.Ctx(ctx).Data(do.ProductSpec{
		SpecName:    req.SpecName,
		SpecRemark:  req.SpecRemark,
		SpecFormat:  req.SpecFormat,
		SpecSort:    req.SpecSort,
		CategoryId:  req.CategoryId,
		SpecBuildin: req.SpecBuildin,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductSpecAddRes{SpecId: uint(id)}, nil
}

func (s *sProductSpec) Edit(ctx context.Context, req *api.ProductSpecEditReq) (res *api.ProductSpecEditRes, err error) {
	_, err = dao.ProductSpec.Ctx(ctx).Where("spec_id", req.SpecId).Data(do.ProductSpec{
		SpecName:    req.SpecName,
		SpecRemark:  req.SpecRemark,
		SpecFormat:  req.SpecFormat,
		SpecSort:    req.SpecSort,
		CategoryId:  req.CategoryId,
		SpecBuildin: req.SpecBuildin,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductSpecEditRes{SpecId: req.SpecId}, nil
}

func (s *sProductSpec) Remove(ctx context.Context, req *api.ProductSpecRemoveReq) (res *api.ProductSpecRemoveRes, err error) {
	result, err := dao.ProductSpec.Ctx(ctx).Where("spec_id", req.SpecId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("规格不存在或已删除")
	}
	return &api.ProductSpecRemoveRes{}, nil
}
