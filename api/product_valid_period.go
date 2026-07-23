package api

import "github.com/gogf/gf/v2/frame/g"

// ProductValidPeriod 商品有效期 API
type ProductValidPeriod struct {
	ListReq   ProductValidPeriodListReq
	ListRes   ProductValidPeriodListRes
	AddReq    ProductValidPeriodAddReq
	AddRes    ProductValidPeriodAddRes
	EditReq   ProductValidPeriodEditReq
	EditRes   ProductValidPeriodEditRes
	RemoveReq ProductValidPeriodRemoveReq
	RemoveRes ProductValidPeriodRemoveRes
}

type ProductValidPeriodListReq struct {
	g.Meta    `path:"/api/product/valid/period/list" method:"GET" tags:"商品有效期"`
	ProductId uint64 `json:"productId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductValidPeriodListRes struct {
	Items []ProductValidPeriodItem `json:"items"`
	Total int                      `json:"total"`
	Page  int                      `json:"page"`
	Size  int                      `json:"size"`
}

type ProductValidPeriodItem struct {
	PeriodId                    uint64 `json:"periodId"`
	ProductId                   uint64 `json:"productId"`
	ProductValidPeriod          uint   `json:"productValidPeriod"`
	ProductValidityStart        uint64 `json:"productValidityStart"`
	ProductValidityEnd          uint64 `json:"productValidityEnd"`
	ProductValidityDuration     uint   `json:"productValidityDuration"`
	ProductValidType            uint   `json:"productValidType"`
	ProductServiceDateFlag      bool   `json:"productServiceDateFlag"`
	ProductServiceContactorFlag bool   `json:"productServiceContactorFlag"`
	ProductValidRefundFlag      bool   `json:"productValidRefundFlag"`
}

type ProductValidPeriodAddReq struct {
	g.Meta                      `path:"/api/product/valid/period/add" method:"POST" tags:"商品有效期"`
	ProductId                   uint64 `json:"productId"`
	ProductValidPeriod          uint   `json:"productValidPeriod"`
	ProductValidityStart        uint64 `json:"productValidityStart"`
	ProductValidityEnd          uint64 `json:"productValidityEnd"`
	ProductValidityDuration     uint   `json:"productValidityDuration"`
	ProductValidType            uint   `json:"productValidType"`
	ProductServiceDateFlag      bool   `json:"productServiceDateFlag"`
	ProductServiceContactorFlag bool   `json:"productServiceContactorFlag"`
	ProductValidRefundFlag      bool   `json:"productValidRefundFlag"`
}

type ProductValidPeriodAddRes struct {
	PeriodId uint64 `json:"periodId"`
}

type ProductValidPeriodEditReq struct {
	g.Meta                      `path:"/api/product/valid/period/edit" method:"POST" tags:"商品有效期"`
	PeriodId                    uint64 `json:"periodId" v:"required#有效期ID不能为空"`
	ProductId                   uint64 `json:"productId"`
	ProductValidPeriod          uint   `json:"productValidPeriod"`
	ProductValidityStart        uint64 `json:"productValidityStart"`
	ProductValidityEnd          uint64 `json:"productValidityEnd"`
	ProductValidityDuration     uint   `json:"productValidityDuration"`
	ProductValidType            uint   `json:"productValidType"`
	ProductServiceDateFlag      bool   `json:"productServiceDateFlag"`
	ProductServiceContactorFlag bool   `json:"productServiceContactorFlag"`
	ProductValidRefundFlag      bool   `json:"productValidRefundFlag"`
}

type ProductValidPeriodEditRes struct{}

type ProductValidPeriodRemoveReq struct {
	g.Meta   `path:"/api/product/valid/period/remove" method:"POST" tags:"商品有效期"`
	PeriodId uint64 `json:"periodId" v:"required#有效期ID不能为空"`
}

type ProductValidPeriodRemoveRes struct{}
