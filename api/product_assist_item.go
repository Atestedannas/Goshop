package api

import "github.com/gogf/gf/v2/frame/g"

// ProductAssistItem 辅助属性选项
type ProductAssistItem struct {
	ListReq   ProductAssistItemListReq
	ListRes   ProductAssistItemListRes
	AddReq    ProductAssistItemAddReq
	AddRes    ProductAssistItemAddRes
	EditReq   ProductAssistItemEditReq
	EditRes   ProductAssistItemEditRes
	RemoveReq ProductAssistItemRemoveReq
	RemoveRes ProductAssistItemRemoveRes
}

type ProductAssistItemListReq struct {
	g.Meta         `path:"/api/product/assistItem/list" method:"GET" tags:"辅助属性选项"`
	AssistItemName string `json:"assistItemName"` // 选项名称模糊搜索
	AssistId       uint   `json:"assistId"`
	Page           int    `json:"page" d:"1"`
	Size           int    `json:"size" d:"20"`
}

type ProductAssistItemListRes struct {
	Items []ProductAssistItemItem `json:"items"`
	Total int                     `json:"total"`
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
}

type ProductAssistItemItem struct {
	AssistItemId   uint   `json:"assistItemId"`
	AssistItemName string `json:"assistItemName"`
	AssistId       uint   `json:"assistId"`
	AssistItemSort uint   `json:"assistItemSort"`
}

type ProductAssistItemAddReq struct {
	g.Meta         `path:"/api/product/assistItem/add" method:"POST" tags:"辅助属性选项"`
	AssistItemName string `json:"assistItemName" v:"required#选项名称不能为空"`
	AssistId       uint   `json:"assistId"`
	AssistItemSort uint   `json:"assistItemSort"`
}

type ProductAssistItemAddRes struct {
	AssistItemId uint `json:"assistItemId"`
}

type ProductAssistItemEditReq struct {
	g.Meta         `path:"/api/product/assistItem/edit" method:"POST" tags:"辅助属性选项"`
	AssistItemId   uint   `json:"assistItemId" v:"required#选项ID不能为空"`
	AssistItemName string `json:"assistItemName"`
	AssistId       uint   `json:"assistId"`
	AssistItemSort uint   `json:"assistItemSort"`
}

type ProductAssistItemEditRes struct {
	AssistItemId uint `json:"assistItemId"`
}

type ProductAssistItemRemoveReq struct {
	g.Meta       `path:"/api/product/assistItem/remove" method:"POST" tags:"辅助属性选项"`
	AssistItemId uint `json:"assistItemId" v:"required#选项ID不能为空"`
}

type ProductAssistItemRemoveRes struct{}
