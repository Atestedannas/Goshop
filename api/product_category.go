package api

import (
	"github.com/gogf/gf/v2/frame/g"
	"goshop/internal/model/entity"
)

type ProductCategory struct {
	ListReq   ProductCategoryListReq
	ListRes   ProductCategoryListRes
	DetailReq ProductCategoryDetailReq
	DetailRes ProductCategoryDetailRes
}

type ProductCategoryListReq struct {
	g.Meta `path:"/api/category/list" method:"GET" tags:"商品分类"`
}

type ProductCategoryListRes struct {
	List []entity.ProductCategory `json:"list"`
}

type ProductCategoryDetailReq struct {
	g.Meta `path:"/api/category/detail" method:"GET" tags:"商品分类"`
	Id     uint `json:"id" v:"required#分类ID不能为空"`
}

type ProductCategoryDetailRes struct {
	Item entity.ProductCategory `json:"item"`
}
