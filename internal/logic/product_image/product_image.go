package product_image

import (
	"context"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/do"
	"goshop/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"
)

type sProductImage struct{}

func init() {
	service.RegisterProductImage(&sProductImage{})
}

func (s *sProductImage) List(ctx context.Context, req *api.ProductImageListReq) (res *api.ProductImageListRes, err error) {
	m := dao.ProductImage.Ctx(ctx)
	if req.ProductId > 0 {
		m = m.Where("product_id", req.ProductId)
	}
	if req.StoreId > 0 {
		m = m.Where("store_id", req.StoreId)
	}
	if req.ColorId > 0 {
		m = m.Where("color_id", req.ColorId)
	}
	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var items []api.ProductImageItem
	err = m.Page(req.Page, req.Size).Scan(&items)
	if err != nil {
		return nil, err
	}
	return &api.ProductImageListRes{Items: items, Total: total, Page: req.Page, Size: req.Size}, nil
}

func (s *sProductImage) Add(ctx context.Context, req *api.ProductImageAddReq) (res *api.ProductImageAddRes, err error) {
	result, err := dao.ProductImage.Ctx(ctx).Data(do.ProductImage{
		ProductId:        req.ProductId,
		StoreId:          req.StoreId,
		ColorId:          req.ColorId,
		ColorName:        req.ColorName,
		ItemImageDefault: req.ItemImageDefault,
		ItemImageOther:   req.ItemImageOther,
		ItemVideo:        req.ItemVideo,
	}).Insert()
	if err != nil {
		return nil, err
	}
	id, _ := result.LastInsertId()
	return &api.ProductImageAddRes{ProductImageId: uint64(id)}, nil
}

func (s *sProductImage) Edit(ctx context.Context, req *api.ProductImageEditReq) (res *api.ProductImageEditRes, err error) {
	_, err = dao.ProductImage.Ctx(ctx).Where("product_image_id", req.ProductImageId).Data(do.ProductImage{
		ProductId:        req.ProductId,
		StoreId:          req.StoreId,
		ColorId:          req.ColorId,
		ColorName:        req.ColorName,
		ItemImageDefault: req.ItemImageDefault,
		ItemImageOther:   req.ItemImageOther,
		ItemVideo:        req.ItemVideo,
	}).Update()
	if err != nil {
		return nil, err
	}
	return &api.ProductImageEditRes{}, nil
}

func (s *sProductImage) Remove(ctx context.Context, req *api.ProductImageRemoveReq) (res *api.ProductImageRemoveRes, err error) {
	result, err := dao.ProductImage.Ctx(ctx).Where("product_image_id", req.ProductImageId).Delete()
	if err != nil {
		return nil, err
	}
	affected, _ := result.RowsAffected()
	if affected == 0 {
		return nil, gerror.New("图片记录不存在或已删除")
	}
	return &api.ProductImageRemoveRes{}, nil
}
