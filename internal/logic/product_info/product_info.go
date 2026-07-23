package product_info

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductInfo struct{}

func init() {
	service.RegisterProductInfo(&sProductInfo{})
}

func (s *sProductInfo) List(ctx context.Context, req *api.ProductInfoListReq) (res *api.ProductInfoListRes, err error) {
	m := dao.ProductInfo.Ctx(ctx)
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductInfoItem
	err = m.Page(req.Page, req.Size).Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductInfoListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductInfo) Add(ctx context.Context, req *api.ProductInfoAddReq) (res *api.ProductInfoAddRes, err error) {
	_, err = dao.ProductInfo.Ctx(ctx).Data(do.ProductInfo{
		ProductId:              req.ProductId,
		ProductAssist:          req.ProductAssist,
		ProductSpec:            req.ProductSpec,
		ProductUniqid:          req.ProductUniqid,
		ProductDetail:          req.ProductDetail,
		ProductMetaTitle:       req.ProductMetaTitle,
		ProductMetaDescription: req.ProductMetaDescription,
		ProductMetaKeyword:     req.ProductMetaKeyword,
		SpecIds:                req.SpecIds,
	}).Insert()
	if err != nil {
		return nil, err
	}
	return &api.ProductInfoAddRes{}, nil
}

func (s *sProductInfo) Edit(ctx context.Context, req *api.ProductInfoEditReq) (res *api.ProductInfoEditRes, err error) {
	_, err = dao.ProductInfo.Ctx(ctx).Where("product_id", req.ProductId).Data(do.ProductInfo{
		ProductAssist:          req.ProductAssist,
		ProductSpec:            req.ProductSpec,
		ProductUniqid:          req.ProductUniqid,
		ProductDetail:          req.ProductDetail,
		ProductMetaTitle:       req.ProductMetaTitle,
		ProductMetaDescription: req.ProductMetaDescription,
		ProductMetaKeyword:     req.ProductMetaKeyword,
		SpecIds:                req.SpecIds,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductInfoEditRes{}, nil
}

func (s *sProductInfo) Remove(ctx context.Context, req *api.ProductInfoRemoveReq) (res *api.ProductInfoRemoveRes, err error) {
	result, err := dao.ProductInfo.Ctx(ctx).Where("product_id", req.ProductId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("商品详情不存在或已删除")
	}
	return &api.ProductInfoRemoveRes{}, nil
}
