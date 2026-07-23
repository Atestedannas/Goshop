package api

import "github.com/gogf/gf/v2/frame/g"

// ProductIndex 商品索引 API
type ProductIndex struct {
	ListReq   ProductIndexListReq
	ListRes   ProductIndexListRes
	AddReq    ProductIndexAddReq
	AddRes    ProductIndexAddRes
	EditReq   ProductIndexEditReq
	EditRes   ProductIndexEditRes
	RemoveReq ProductIndexRemoveReq
	RemoveRes ProductIndexRemoveRes
}

type ProductIndexListReq struct {
	g.Meta     `path:"/api/product/index/list" method:"GET" tags:"商品索引"`
	ProductId  uint64 `json:"productId"`
	CategoryId uint   `json:"categoryId"`
	BrandId    uint   `json:"brandId"`
	StoreId    uint   `json:"storeId"`
	Page       int    `json:"page" d:"1"`
	Size       int    `json:"size" d:"20"`
}

type ProductIndexListRes struct {
	Items []ProductIndexItem `json:"items"`
	Total int                `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

type ProductIndexItem struct {
	ProductId            uint64  `json:"productId"`
	ProductNumber        string  `json:"productNumber"`
	ProductName          string  `json:"productName"`
	StoreId              uint    `json:"storeId"`
	CategoryId           uint    `json:"categoryId"`
	TypeId               uint    `json:"typeId"`
	BrandId              uint    `json:"brandId"`
	ProductStateId       uint    `json:"productStateId"`
	ProductVerifyId      uint    `json:"productVerifyId"`
	ProductUnitPriceMin  float64 `json:"productUnitPriceMin"`
	ProductUnitPriceMax  float64 `json:"productUnitPriceMax"`
	ProductSaleNum       uint    `json:"productSaleNum"`
	ProductFavoriteNum   uint    `json:"productFavoriteNum"`
	ProductClick         uint    `json:"productClick"`
	ProductEvaluationNum uint    `json:"productEvaluationNum"`
	ProductAddTime       uint64  `json:"productAddTime"`
	ProductSaleTime      uint64  `json:"productSaleTime"`
	ProductOrder         uint    `json:"productOrder"`
	Version              uint    `json:"version"`
}

type ProductIndexAddReq struct {
	g.Meta              `path:"/api/product/index/add" method:"POST" tags:"商品索引"`
	ProductId           uint64  `json:"productId"`
	ProductNumber       string  `json:"productNumber"`
	ProductName         string  `json:"productName"`
	StoreId             uint    `json:"storeId"`
	CategoryId          uint    `json:"categoryId"`
	TypeId              uint    `json:"typeId"`
	BrandId             uint    `json:"brandId"`
	ProductStateId      uint    `json:"productStateId"`
	ProductVerifyId     uint    `json:"productVerifyId"`
	ProductUnitPriceMin float64 `json:"productUnitPriceMin"`
	ProductUnitPriceMax float64 `json:"productUnitPriceMax"`
	ProductQuantity     uint    `json:"productQuantity"`
	ProductSaleNum      uint    `json:"productSaleNum"`
	ProductOrder        uint    `json:"productOrder"`
}

type ProductIndexAddRes struct{}

type ProductIndexEditReq struct {
	g.Meta              `path:"/api/product/index/edit" method:"POST" tags:"商品索引"`
	ProductId           uint64  `json:"productId" v:"required#产品ID不能为空"`
	ProductNumber       string  `json:"productNumber"`
	ProductName         string  `json:"productName"`
	StoreId             uint    `json:"storeId"`
	CategoryId          uint    `json:"categoryId"`
	TypeId              uint    `json:"typeId"`
	BrandId             uint    `json:"brandId"`
	ProductStateId      uint    `json:"productStateId"`
	ProductVerifyId     uint    `json:"productVerifyId"`
	ProductUnitPriceMin float64 `json:"productUnitPriceMin"`
	ProductUnitPriceMax float64 `json:"productUnitPriceMax"`
	ProductQuantity     uint    `json:"productQuantity"`
	ProductSaleNum      uint    `json:"productSaleNum"`
	ProductOrder        uint    `json:"productOrder"`
}

type ProductIndexEditRes struct{}

type ProductIndexRemoveReq struct {
	g.Meta    `path:"/api/product/index/remove" method:"POST" tags:"商品索引"`
	ProductId uint64 `json:"productId" v:"required#产品ID不能为空"`
}

type ProductIndexRemoveRes struct{}
