package api

import (
	"github.com/gogf/gf/v2/frame/g"
	"goshop/internal/model/entity"
)

// 顶层容器（和 product_category.go 保持同风格）
type Product struct {
	ListReq   ProductListReq
	ListRes   ProductListRes
	DetailReq ProductDetailReq
	DetailRes ProductDetailRes
}

// List
type ProductListReq struct {
	g.Meta     `path:"/api/product/list" method:"GET" tags:"商品"`
	Page       int  `json:"page"  d:"1"`
	Size       int  `json:"size"  d:"10"`
	CategoryId uint `json:"category_id"`
}

type ProductListRes struct {
	List  []entity.ProductBase `json:"list"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Size  int                  `json:"size"`
}

// Detail
type ProductDetailReq struct {
	g.Meta `path:"/api/product/detail" method:"GET" tags:"商品"`
	Id     uint `json:"id" v:"required#商品ID不能为空"`
}

type ProductDetailRes struct {
	Item entity.ProductBase `json:"item"`
}
