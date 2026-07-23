package api

import "github.com/gogf/gf/v2/frame/g"

// OrderReturnReason 退货原因
type OrderReturnReason struct {
	ListReq   OrderReturnReasonListReq
	ListRes   OrderReturnReasonListRes
	AddReq    OrderReturnReasonAddReq
	AddRes    OrderReturnReasonAddRes
	EditReq   OrderReturnReasonEditReq
	EditRes   OrderReturnReasonEditRes
	RemoveReq OrderReturnReasonRemoveReq
	RemoveRes OrderReturnReasonRemoveRes
}

type OrderReturnReasonListReq struct {
	g.Meta           `path:"/api/order/return_reason/list" method:"GET" tags:"退货原因"`
	ReturnReasonName string `json:"returnReasonName"` // 售后理由
	Page             int    `json:"page" d:"1"`
	Size             int    `json:"size" d:"20"`
}

type OrderReturnReasonListRes struct {
	Items []OrderReturnReasonItem `json:"items"`
	Total int                     `json:"total"`
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
}

type OrderReturnReasonItem struct {
	ReturnReasonId   uint   `json:"returnReasonId"`   // 售后编号
	ReturnReasonName string `json:"returnReasonName"` // 售后理由
	ReturnReasonSort int    `json:"returnReasonSort"` // 售后排序
}

type OrderReturnReasonAddReq struct {
	g.Meta           `path:"/api/order/return_reason/add" method:"POST" tags:"退货原因"`
	ReturnReasonName string `json:"returnReasonName" v:"required#售后理由不能为空"`
	ReturnReasonSort int    `json:"returnReasonSort"`
}

type OrderReturnReasonAddRes struct {
	ReturnReasonId uint `json:"returnReasonId"`
}

type OrderReturnReasonEditReq struct {
	g.Meta           `path:"/api/order/return_reason/edit" method:"POST" tags:"退货原因"`
	ReturnReasonId   uint   `json:"returnReasonId" v:"required#编号不能为空"`
	ReturnReasonName string `json:"returnReasonName"`
	ReturnReasonSort int    `json:"returnReasonSort"`
}

type OrderReturnReasonEditRes struct {
	ReturnReasonId uint `json:"returnReasonId"`
}

type OrderReturnReasonRemoveReq struct {
	g.Meta         `path:"/api/order/return_reason/remove" method:"POST" tags:"退货原因"`
	ReturnReasonId uint `json:"returnReasonId" v:"required#编号不能为空"`
}

type OrderReturnReasonRemoveRes struct{}
