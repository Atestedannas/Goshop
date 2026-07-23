package product_type

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductType struct{}

func init() {
	service.RegisterProductType(&sProductType{})
}

func (s *sProductType) List(ctx context.Context, req *api.ProductTypeListReq) (res *api.ProductTypeListRes, err error) {
	m := dao.ProductType.Ctx(ctx)
	if req.TypeName != "" {
		m = m.WhereLike("type_name", "%"+req.TypeName+"%")
	}
	if req.CategoryId > 0 {
		m = m.Where("category_id", req.CategoryId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductTypeItem
	err = m.Page(req.Page, req.Size).OrderAsc("type_id").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductTypeListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductType) Add(ctx context.Context, req *api.ProductTypeAddReq) (res *api.ProductTypeAddRes, err error) {
	result, err := dao.ProductType.Ctx(ctx).Data(do.ProductType{
		TypeName:    req.TypeName,
		TypeRemark:  req.TypeRemark,
		CategoryId:  req.CategoryId,
		SpecIds:     req.SpecIds,
		BrandIds:    req.BrandIds,
		AssistIds:   req.AssistIds,
		TypeIsDraft: req.TypeIsDraft,
		TypeBuildin: req.TypeBuildin,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductTypeAddRes{TypeId: uint(id)}, nil
}

func (s *sProductType) Edit(ctx context.Context, req *api.ProductTypeEditReq) (res *api.ProductTypeEditRes, err error) {
	_, err = dao.ProductType.Ctx(ctx).Where("type_id", req.TypeId).Data(do.ProductType{
		TypeName:    req.TypeName,
		TypeRemark:  req.TypeRemark,
		CategoryId:  req.CategoryId,
		SpecIds:     req.SpecIds,
		BrandIds:    req.BrandIds,
		AssistIds:   req.AssistIds,
		TypeIsDraft: req.TypeIsDraft,
		TypeBuildin: req.TypeBuildin,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductTypeEditRes{TypeId: req.TypeId}, nil
}

func (s *sProductType) Remove(ctx context.Context, req *api.ProductTypeRemoveReq) (res *api.ProductTypeRemoveRes, err error) {
	result, err := dao.ProductType.Ctx(ctx).Where("type_id", req.TypeId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("类型不存在或已删除")
	}
	return &api.ProductTypeRemoveRes{}, nil
}
