package api

import "github.com/gogf/gf/v2/frame/g"

// OrderReturnItem 退货单明细
type OrderReturnItem struct {
	ListReq   OrderReturnItemListReq
	ListRes   OrderReturnItemListRes
	AddReq    OrderReturnItemAddReq
	AddRes    OrderReturnItemAddRes
	EditReq   OrderReturnItemEditReq
	EditRes   OrderReturnItemEditRes
	RemoveReq OrderReturnItemRemoveReq
	RemoveRes OrderReturnItemRemoveRes
}

type OrderReturnItemListReq struct {
	g.Meta   `path:"/api/order/return_item/list" method:"GET" tags:"退货单明细"`
	OrderId  string `json:"orderId"`  // 订单编号
	ReturnId string `json:"returnId"` // 退单号
	Page     int    `json:"page" d:"1"`
	Size     int    `json:"size" d:"20"`
}

type OrderReturnItemListRes struct {
	Items []OrderReturnItemItem `json:"items"`
	Total int                   `json:"total"`
	Page  int                   `json:"page"`
	Size  int                   `json:"size"`
}

type OrderReturnItemItem struct {
	OrderReturnItemId      uint    `json:"orderReturnItemId"`      // 编号
	OrderId                string  `json:"orderId"`                // 订单编号
	ReturnId               string  `json:"returnId"`               // 退单号
	OrderItemId            uint64  `json:"orderItemId"`            // 订单项目编号
	ReturnItemNum          uint    `json:"returnItemNum"`          // 退货商品数量
	ReturnItemStoreRemark  string  `json:"returnItemStoreRemark"`  // 商家备注
	ReturnReasonId         uint    `json:"returnReasonId"`         // 退款理由
	ReturnItemNote         string  `json:"returnItemNote"`         // 退货申请原因
	ReturnItemSubtotal     float64 `json:"returnItemSubtotal"`     // 退款总额
	ReturnItemCommisionFee float64 `json:"returnItemCommisionFee"` // 退款佣金总额
	ReturnItemImage        string  `json:"returnItemImage"`        // 退款凭据(DOT)
	ReturnStateId          uint    `json:"returnStateId"`          // 卖家处理状态
}

type OrderReturnItemAddReq struct {
	g.Meta                 `path:"/api/order/return_item/add" method:"POST" tags:"退货单明细"`
	OrderId                string  `json:"orderId" v:"required#订单编号不能为空"`
	ReturnId               string  `json:"returnId" v:"required#退单号不能为空"`
	OrderItemId            uint64  `json:"orderItemId"`
	ReturnItemNum          uint    `json:"returnItemNum"`
	ReturnItemStoreRemark  string  `json:"returnItemStoreRemark"`
	ReturnReasonId         uint    `json:"returnReasonId"`
	ReturnItemNote         string  `json:"returnItemNote"`
	ReturnItemSubtotal     float64 `json:"returnItemSubtotal"`
	ReturnItemCommisionFee float64 `json:"returnItemCommisionFee"`
	ReturnItemImage        string  `json:"returnItemImage"`
	ReturnStateId          uint    `json:"returnStateId"`
}

type OrderReturnItemAddRes struct {
	OrderReturnItemId uint `json:"orderReturnItemId"`
}

type OrderReturnItemEditReq struct {
	g.Meta                 `path:"/api/order/return_item/edit" method:"POST" tags:"退货单明细"`
	OrderReturnItemId      uint    `json:"orderReturnItemId" v:"required#编号不能为空"`
	OrderId                string  `json:"orderId"`
	ReturnId               string  `json:"returnId"`
	OrderItemId            uint64  `json:"orderItemId"`
	ReturnItemNum          uint    `json:"returnItemNum"`
	ReturnItemStoreRemark  string  `json:"returnItemStoreRemark"`
	ReturnReasonId         uint    `json:"returnReasonId"`
	ReturnItemNote         string  `json:"returnItemNote"`
	ReturnItemSubtotal     float64 `json:"returnItemSubtotal"`
	ReturnItemCommisionFee float64 `json:"returnItemCommisionFee"`
	ReturnItemImage        string  `json:"returnItemImage"`
	ReturnStateId          uint    `json:"returnStateId"`
}

type OrderReturnItemEditRes struct {
	OrderReturnItemId uint `json:"orderReturnItemId"`
}

type OrderReturnItemRemoveReq struct {
	g.Meta            `path:"/api/order/return_item/remove" method:"POST" tags:"退货单明细"`
	OrderReturnItemId uint `json:"orderReturnItemId" v:"required#编号不能为空"`
}

type OrderReturnItemRemoveRes struct{}
