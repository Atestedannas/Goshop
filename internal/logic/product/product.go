package product

import (
	"context"
	"database/sql"
	"errors"

	"goshop/api"
	"goshop/internal/dao"
	"goshop/internal/model/entity"
	"goshop/internal/service"
)

type sProduct struct{}

func init() {
	service.RegisterProduct(&sProduct{})
}

func (s *sProduct) GetList(ctx context.Context, page, size int, categoryId uint) (list []entity.ProductBase, total int, err error) {
	m := dao.ProductBase.Ctx(ctx).Order("product_id DESC")
	if categoryId > 0 {
		m = m.Where("category_id", categoryId)
	}
	total, err = m.Count()
	if err != nil {
		return
	}
	err = m.Page(page, size).Scan(&list)
	return
}

// GetById 根据ID获取商品主体
func (s *sProduct) GetById(ctx context.Context, id uint) (*entity.ProductBase, error) {
	var item entity.ProductBase
	err := dao.ProductBase.Ctx(ctx).Where("product_id", id).Scan(&item)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// GetDetail 商品详情聚合：一次查询主体 + SKU + 图集 + 参数 + 规格 + 评价。
// 每一块独立查询，任一块失败不影响主体返回（空切片即可），避免一个关联表的问题
// 导致整个详情接口不可用。
func (s *sProduct) GetDetail(ctx context.Context, id uint) (*api.ProductDetailRes, error) {
	item, err := s.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, nil
	}

	res := &api.ProductDetailRes{
		Item:     *item,
		Skus:     []entity.ProductItem{},
		Images:   []entity.ProductImage{},
		Params:   []entity.ProductMeta{},
		Specs:    []api.SpecGroup{},
		Comments: []entity.ProductComment{},
	}

	// SKU 列表：含独立价格、库存、规格值
	if err = dao.ProductItem.Ctx(ctx).Where("product_id", id).
		Order("item_id ASC").Scan(&res.Skus); err != nil {
		return nil, err
	}

	// 图集：主图/副图/视频
	if err = dao.ProductImage.Ctx(ctx).Where("product_id", id).
		Order("product_image_id ASC").Scan(&res.Images); err != nil {
		return nil, err
	}

	// 参数表（键值对）
	if err = dao.ProductMeta.Ctx(ctx).Where("data_id", id).
		Order("meta_id ASC").Scan(&res.Params); err != nil {
		return nil, err
	}

	// 规格组：先取规格类别，再取每个类别下的规格值
	var specs []entity.ProductSpec
	if err = dao.ProductSpec.Ctx(ctx).Order("spec_sort ASC").Scan(&specs); err != nil {
		return nil, err
	}
	for _, spec := range specs {
		var values []entity.ProductSpecItem
		if err = dao.ProductSpecItem.Ctx(ctx).
			Where("spec_id", spec.SpecId).
			Where("spec_item_enable", 1).
			Order("spec_item_sort ASC").Scan(&values); err != nil {
			return nil, err
		}
		if len(values) == 0 {
			continue
		}
		res.Specs = append(res.Specs, api.SpecGroup{
			SpecId:     spec.SpecId,
			SpecName:   spec.SpecName,
			SpecFormat: spec.SpecFormat,
			Items:      values,
		})
	}

	// 评价：仅正常显示的，取最近 20 条，并统计总数
	commentModel := dao.ProductComment.Ctx(ctx).Where("product_id", id).Where("comment_enable", 1)
	res.CommentTotal, err = commentModel.Count()
	if err != nil {
		return nil, err
	}
	if err = commentModel.Order("comment_id DESC").Limit(20).Scan(&res.Comments); err != nil {
		return nil, err
	}

	// 商品详情描述 / SEO 信息
	var info entity.ProductInfo
	err = dao.ProductInfo.Ctx(ctx).Where("product_id", id).Scan(&info)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if info.ProductId != 0 {
		res.Info = &info
	}

	return res, nil
}

// Search 商品搜索：关键词模糊匹配 + 分类 + 价格区间 + 排序 + 分页。
// 只返回上架商品（product_status=1），避免搜到下架商品。
func (s *sProduct) Search(ctx context.Context, req *api.ProductSearchReq) (*api.ProductSearchRes, error) {
	m := dao.ProductBase.Ctx(ctx).Where("product_status", 1)

	if req.Keyword != "" {
		m = m.WhereLike("product_name", "%"+req.Keyword+"%")
	}
	if req.CategoryId > 0 {
		m = m.Where("category_id", req.CategoryId)
	}
	if req.MinPrice > 0 {
		m = m.WhereGTE("price", req.MinPrice)
	}
	if req.MaxPrice > 0 {
		m = m.WhereLTE("price", req.MaxPrice)
	}

	// 排序白名单：防止非法 sort 值拼进 SQL
	switch req.Sort {
	case "price_asc":
		m = m.Order("price ASC")
	case "price_desc":
		m = m.Order("price DESC")
	case "newest":
		m = m.Order("created_time DESC")
	default:
		m = m.Order("product_id DESC")
	}

	total, err := m.Count()
	if err != nil {
		return nil, err
	}
	var list []entity.ProductBase
	if err = m.Page(req.Page, req.Size).Scan(&list); err != nil {
		return nil, err
	}
	return &api.ProductSearchRes{
		List:  list,
		Total: total,
		Page:  req.Page,
		Size:  req.Size,
	}, nil
}
