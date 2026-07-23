package api

import "github.com/gogf/gf/v2/frame/g"

// ProductInfo 商品详情 API
type ProductInfo struct {
	ListReq   ProductInfoListReq
	ListRes   ProductInfoListRes
	AddReq    ProductInfoAddReq
	AddRes    ProductInfoAddRes
	EditReq   ProductInfoEditReq
	EditRes   ProductInfoEditRes
	RemoveReq ProductInfoRemoveReq
	RemoveRes ProductInfoRemoveRes
}

type ProductInfoListReq struct {
	g.Meta    `path:"/api/product/info/list" method:"GET" tags:"商品详情"`
	ProductId uint64 `json:"productId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductInfoListRes struct {
	Items []ProductInfoItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type ProductInfoItem struct {
	ProductId              uint64 `json:"productId"`
	ProductAssist          string `json:"productAssist"`
	ProductSpec            string `json:"productSpec"`
	ProductUniqid          string `json:"productUniqid"`
	ProductDetail          string `json:"productDetail"`
	ProductMetaTitle       string `json:"productMetaTitle"`
	ProductMetaDescription string `json:"productMetaDescription"`
	ProductMetaKeyword     string `json:"productMetaKeyword"`
	SpecIds                string `json:"specIds"`
}

type ProductInfoAddReq struct {
	g.Meta                 `path:"/api/product/info/add" method:"POST" tags:"商品详情"`
	ProductId              uint64 `json:"productId"`
	ProductAssist          string `json:"productAssist"`
	ProductSpec            string `json:"productSpec"`
	ProductUniqid          string `json:"productUniqid"`
	ProductDetail          string `json:"productDetail"`
	ProductMetaTitle       string `json:"productMetaTitle"`
	ProductMetaDescription string `json:"productMetaDescription"`
	ProductMetaKeyword     string `json:"productMetaKeyword"`
	SpecIds                string `json:"specIds"`
}

type ProductInfoAddRes struct{}

type ProductInfoEditReq struct {
	g.Meta                 `path:"/api/product/info/edit" method:"POST" tags:"商品详情"`
	ProductId              uint64 `json:"productId" v:"required#产品ID不能为空"`
	ProductAssist          string `json:"productAssist"`
	ProductSpec            string `json:"productSpec"`
	ProductUniqid          string `json:"productUniqid"`
	ProductDetail          string `json:"productDetail"`
	ProductMetaTitle       string `json:"productMetaTitle"`
	ProductMetaDescription string `json:"productMetaDescription"`
	ProductMetaKeyword     string `json:"productMetaKeyword"`
	SpecIds                string `json:"specIds"`
}

type ProductInfoEditRes struct{}

type ProductInfoRemoveReq struct {
	g.Meta    `path:"/api/product/info/remove" method:"POST" tags:"商品详情"`
	ProductId uint64 `json:"productId" v:"required#产品ID不能为空"`
}

type ProductInfoRemoveRes struct{}
