package product_tag

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

type sProductTag struct{}

func init() {
	service.RegisterProductTag(&sProductTag{})
}

func (s *sProductTag) List(ctx context.Context, req *api.ProductTagListReq) (res *api.ProductTagListRes, err error) {
	m := dao.ProductTag.Ctx(ctx)
	if req.ProductTagName != "" {
		m = m.WhereLike("product_tag_name", "%"+req.ProductTagName+"%")
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductTagItem
	err = m.Page(req.Page, req.Size).OrderAsc("product_tag_sort").ScanAndCount(&items, &total, false)
	if err != nil {
		return nil, err
	}
	return &api.ProductTagListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductTag) Add(ctx context.Context, req *api.ProductTagAddReq) (res *api.ProductTagAddRes, err error) {
	result, err := dao.ProductTag.Ctx(ctx).Data(do.ProductTag{
		ProductTagName: req.ProductTagName,
		StoreId:        req.StoreId,
		CreateTime:     gtime.Now(),
		ProductTagSort: req.ProductTagSort,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductTagAddRes{ProductTagId: uint(id)}, nil
}

func (s *sProductTag) Edit(ctx context.Context, req *api.ProductTagEditReq) (res *api.ProductTagEditRes, err error) {
	_, err = dao.ProductTag.Ctx(ctx).Where("product_tag_id", req.ProductTagId).Data(do.ProductTag{
		ProductTagName: req.ProductTagName,
		StoreId:        req.StoreId,
		ProductTagSort: req.ProductTagSort,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductTagEditRes{ProductTagId: req.ProductTagId}, nil
}

func (s *sProductTag) Remove(ctx context.Context, req *api.ProductTagRemoveReq) (res *api.ProductTagRemoveRes, err error) {
	result, err := dao.ProductTag.Ctx(ctx).Where("product_tag_id", req.ProductTagId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("标签不存在或已删除")
	}
	return &api.ProductTagRemoveRes{}, nil
}
