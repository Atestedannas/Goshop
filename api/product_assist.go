package api

import "github.com/gogf/gf/v2/frame/g"

// ProductAssist 辅助属性
type ProductAssist struct {
	ListReq   ProductAssistListReq
	ListRes   ProductAssistListRes
	AddReq    ProductAssistAddReq
	AddRes    ProductAssistAddRes
	EditReq   ProductAssistEditReq
	EditRes   ProductAssistEditRes
	RemoveReq ProductAssistRemoveReq
	RemoveRes ProductAssistRemoveRes
}

type ProductAssistListReq struct {
	g.Meta     `path:"/api/product/assist/list" method:"GET" tags:"辅助属性"`
	AssistName string `json:"assistName"` // 辅助属性名称模糊搜索
	TypeId     uint   `json:"typeId"`
	CategoryId uint   `json:"categoryId"`
	Page       int    `json:"page" d:"1"`
	Size       int    `json:"size" d:"20"`
}

type ProductAssistListRes struct {
	Items []ProductAssistInfo `json:"items"`
	Total int                 `json:"total"`
	Page  int                 `json:"page"`
	Size  int                 `json:"size"`
}

type ProductAssistInfo struct {
	AssistId       uint   `json:"assistId"`
	AssistName     string `json:"assistName"`
	TypeId         uint   `json:"typeId"`
	CategoryId     uint   `json:"categoryId"`
	AssistItem     string `json:"assistItem"`
	AssistFormat   string `json:"assistFormat"`
	AssistIsSearch bool   `json:"assistIsSearch"`
	AssistSort     uint   `json:"assistSort"`
}

type ProductAssistAddReq struct {
	g.Meta         `path:"/api/product/assist/add" method:"POST" tags:"辅助属性"`
	AssistName     string `json:"assistName" v:"required#辅助属性名称不能为空"`
	TypeId         uint   `json:"typeId"`
	CategoryId     uint   `json:"categoryId"`
	AssistItem     string `json:"assistItem"`
	AssistFormat   string `json:"assistFormat"`
	AssistIsSearch bool   `json:"assistIsSearch"`
	AssistSort     uint   `json:"assistSort"`
}

type ProductAssistAddRes struct {
	AssistId uint `json:"assistId"`
}

type ProductAssistEditReq struct {
	g.Meta         `path:"/api/product/assist/edit" method:"POST" tags:"辅助属性"`
	AssistId       uint   `json:"assistId" v:"required#辅助属性ID不能为空"`
	AssistName     string `json:"assistName"`
	TypeId         uint   `json:"typeId"`
	CategoryId     uint   `json:"categoryId"`
	AssistItem     string `json:"assistItem"`
	AssistFormat   string `json:"assistFormat"`
	AssistIsSearch bool   `json:"assistIsSearch"`
	AssistSort     uint   `json:"assistSort"`
}

type ProductAssistEditRes struct {
	AssistId uint `json:"assistId"`
}

type ProductAssistRemoveReq struct {
	g.Meta   `path:"/api/product/assist/remove" method:"POST" tags:"辅助属性"`
	AssistId uint `json:"assistId" v:"required#辅助属性ID不能为空"`
}

type ProductAssistRemoveRes struct{}
