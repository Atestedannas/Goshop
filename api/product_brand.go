package api

import "github.com/gogf/gf/v2/frame/g"

// ProductBrand 商品品牌
type ProductBrand struct {
	ListReq   ProductBrandListReq
	ListRes   ProductBrandListRes
	AddReq    ProductBrandAddReq
	AddRes    ProductBrandAddRes
	EditReq   ProductBrandEditReq
	EditRes   ProductBrandEditRes
	RemoveReq ProductBrandRemoveReq
	RemoveRes ProductBrandRemoveRes
}

type ProductBrandListReq struct {
	g.Meta       `path:"/api/product/brand/list" method:"GET" tags:"商品品牌"`
	BrandName    string `json:"brandName"`    // 品牌名称模糊搜索
	BrandInitial string `json:"brandInitial"` // 首字母
	CategoryId   uint   `json:"categoryId"`   // 所属分类
	Page         int    `json:"page" d:"1"`
	Size         int    `json:"size" d:"20"`
}

type ProductBrandListRes struct {
	Items []ProductBrandItem `json:"items"`
	Total int                `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

type ProductBrandItem struct {
	BrandId        uint   `json:"brandId"`
	BrandName      string `json:"brandName"`
	BrandCode      string `json:"brandCode"`
	BrandInitial   string `json:"brandInitial"`
	BrandDesc      string `json:"brandDesc"`
	CategoryId     uint   `json:"categoryId"`
	BrandShowType  uint   `json:"brandShowType"`
	BrandImage     string `json:"brandImage"`
	BrandRecommend bool   `json:"brandRecommend"`
	BrandEnable    bool   `json:"brandEnable"`
	StoreId        uint   `json:"storeId"`
	BrandApply     uint   `json:"brandApply"`
	BrandBg        string `json:"brandBg"`
	BrandSort      uint   `json:"brandSort"`
}

type ProductBrandAddReq struct {
	g.Meta         `path:"/api/product/brand/add" method:"POST" tags:"商品品牌"`
	BrandName      string `json:"brandName" v:"required#品牌名称不能为空"`
	BrandCode      string `json:"brandCode"`
	BrandInitial   string `json:"brandInitial"`
	BrandDesc      string `json:"brandDesc"`
	CategoryId     uint   `json:"categoryId"`
	BrandShowType  uint   `json:"brandShowType"`
	BrandImage     string `json:"brandImage"`
	BrandRecommend bool   `json:"brandRecommend"`
	BrandEnable    bool   `json:"brandEnable"`
	StoreId        uint   `json:"storeId"`
	BrandApply     uint   `json:"brandApply"`
	BrandBg        string `json:"brandBg"`
	BrandSort      uint   `json:"brandSort"`
}

type ProductBrandAddRes struct {
	BrandId uint `json:"brandId"`
}

type ProductBrandEditReq struct {
	g.Meta         `path:"/api/product/brand/edit" method:"POST" tags:"商品品牌"`
	BrandId        uint   `json:"brandId" v:"required#品牌ID不能为空"`
	BrandName      string `json:"brandName"`
	BrandCode      string `json:"brandCode"`
	BrandInitial   string `json:"brandInitial"`
	BrandDesc      string `json:"brandDesc"`
	CategoryId     uint   `json:"categoryId"`
	BrandShowType  uint   `json:"brandShowType"`
	BrandImage     string `json:"brandImage"`
	BrandRecommend bool   `json:"brandRecommend"`
	BrandEnable    bool   `json:"brandEnable"`
	StoreId        uint   `json:"storeId"`
	BrandApply     uint   `json:"brandApply"`
	BrandBg        string `json:"brandBg"`
	BrandSort      uint   `json:"brandSort"`
}

type ProductBrandEditRes struct {
	BrandId uint `json:"brandId"`
}

type ProductBrandRemoveReq struct {
	g.Meta  `path:"/api/product/brand/remove" method:"POST" tags:"商品品牌"`
	BrandId uint `json:"brandId" v:"required#品牌ID不能为空"`
}

type ProductBrandRemoveRes struct{}
