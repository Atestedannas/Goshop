package api

import "github.com/gogf/gf/v2/frame/g"

// ProductAssistIndex 辅助属性索引
type ProductAssistIndex struct {
	ListReq   ProductAssistIndexListReq
	ListRes   ProductAssistIndexListRes
	AddReq    ProductAssistIndexAddReq
	AddRes    ProductAssistIndexAddRes
	RemoveReq ProductAssistIndexRemoveReq
	RemoveRes ProductAssistIndexRemoveRes
}

type ProductAssistIndexListReq struct {
	g.Meta    `path:"/api/product/assistIndex/list" method:"GET" tags:"辅助属性索引"`
	ProductId uint64 `json:"productId"`
	AssistId  uint   `json:"assistId"`
	Page      int    `json:"page" d:"1"`
	Size      int    `json:"size" d:"20"`
}

type ProductAssistIndexListRes struct {
	Items []ProductAssistIndexItem `json:"items"`
	Total int                      `json:"total"`
	Page  int                      `json:"page"`
	Size  int                      `json:"size"`
}

type ProductAssistIndexItem struct {
	ProductAssistIndexId string `json:"productAssistIndexId"`
	ProductId            uint64 `json:"productId"`
	AssistId             uint   `json:"assistId"`
	AssistItemId         string `json:"assistItemId"`
}

type ProductAssistIndexAddReq struct {
	g.Meta       `path:"/api/product/assistIndex/add" method:"POST" tags:"辅助属性索引"`
	ProductId    uint64 `json:"productId" v:"required#商品ID不能为空"`
	AssistId     uint   `json:"assistId" v:"required#属性ID不能为空"`
	AssistItemId string `json:"assistItemId" v:"required#属性值不能为空"`
}

type ProductAssistIndexAddRes struct {
	ProductAssistIndexId string `json:"productAssistIndexId"`
}

type ProductAssistIndexRemoveReq struct {
	g.Meta               `path:"/api/product/assistIndex/remove" method:"POST" tags:"辅助属性索引"`
	ProductAssistIndexId string `json:"productAssistIndexId" v:"required#索引ID不能为空"`
}

type ProductAssistIndexRemoveRes struct{}
