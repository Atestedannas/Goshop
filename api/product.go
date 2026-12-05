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
	SearchReq ProductSearchReq
	SearchRes ProductSearchRes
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

// ProductDetailRes 商品详情聚合响应：一次返回主体、SKU、图集、参数、规格、评价。
// 把原本分散在多个 CRUD 接口的数据聚合成一个前台详情接口，减少往返。
type ProductDetailRes struct {
	Item         entity.ProductBase      `json:"item"`         // 商品主体
	Skus         []entity.ProductItem    `json:"skus"`         // SKU 列表（含独立价格/库存）
	Images       []entity.ProductImage   `json:"images"`       // 图集（主图/副图/视频）
	Params       []entity.ProductMeta    `json:"params"`       // 参数（键值对）
	Specs        []SpecGroup             `json:"specs"`        // 规格组（含规格值）
	Comments     []entity.ProductComment `json:"comments"`     // 评价列表（仅正常显示）
	CommentTotal int                     `json:"commentTotal"` // 评价总数
	Info         *entity.ProductInfo     `json:"info"`         // 商品详情描述/SEO
}

// SpecGroup 规格组：一个规格（如"颜色"）及其可选值（如"红/蓝/黑"）。
type SpecGroup struct {
	SpecId     uint                     `json:"specId"`
	SpecName   string                   `json:"specName"`
	SpecFormat string                   `json:"specFormat"`
	Items      []entity.ProductSpecItem `json:"items"`
}

// Search 商品搜索：关键词 + 分类 + 价格区间 + 排序 + 分页。
type ProductSearchReq struct {
	g.Meta     `path:"/api/product/search" method:"GET" tags:"商品搜索"`
	Keyword    string  `json:"keyword"  dc:"商品名称关键词（模糊匹配）"`
	CategoryId uint    `json:"category_id" dc:"分类ID，0 表示不限"`
	MinPrice   float64 `json:"min_price" dc:"最低价，0 表示不限"`
	MaxPrice   float64 `json:"max_price" dc:"最高价，0 表示不限"`
	Sort       string  `json:"sort"     d:"default" dc:"排序：default/price_asc/price_desc/newest"`
	Page       int     `json:"page"     d:"1"`
	Size       int     `json:"size"     d:"10"`
}

type ProductSearchRes struct {
	List  []entity.ProductBase `json:"list"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Size  int                  `json:"size"`
}
