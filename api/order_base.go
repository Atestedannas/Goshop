package api

import "github.com/gogf/gf/v2/frame/g"

// OrderBase 订单基础
type OrderBase struct {
	ListReq   OrderBaseListReq
	ListRes   OrderBaseListRes
	AddReq    OrderBaseAddReq
	AddRes    OrderBaseAddRes
	EditReq   OrderBaseEditReq
	EditRes   OrderBaseEditRes
	RemoveReq OrderBaseRemoveReq
	RemoveRes OrderBaseRemoveRes
}

type OrderBaseListReq struct {
	g.Meta       `path:"/api/order/base/list" method:"GET" tags:"订单基础"`
	OrderNumber  string `json:"orderNumber"`  // 订单号
	OrderStateId uint   `json:"orderStateId"` // 订单状态
	StoreId      uint   `json:"storeId"`      // 店铺编号
	UserId       uint   `json:"userId"`       // 买家编号
	Page         int    `json:"page" d:"1"`
	Size         int    `json:"size" d:"20"`
}

type OrderBaseListRes struct {
	Items []OrderBaseItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type OrderBaseItem struct {
	OrderId            string  `json:"orderId"`
	OrderNumber        string  `json:"orderNumber"`
	OrderTime          string  `json:"orderTime"`
	OrderProductAmount float64 `json:"orderProductAmount"`
	OrderPaymentAmount float64 `json:"orderPaymentAmount"`
	CurrencyId         uint    `json:"currencyId"`
	CurrencySymbolLeft string  `json:"currencySymbolLeft"`
	StoreId            uint    `json:"storeId"`
	StoreName          string  `json:"storeName"`
	UserId             uint    `json:"userId"`
	UserNickname       string  `json:"userNickname"`
	OrderStateId       uint    `json:"orderStateId"`
}

type OrderBaseAddReq struct {
	g.Meta             `path:"/api/order/base/add" method:"POST" tags:"订单基础"`
	OrderId            string  `json:"orderId" v:"required#订单编号不能为空"`
	OrderNumber        string  `json:"orderNumber"`
	OrderProductAmount float64 `json:"orderProductAmount"`
	OrderPaymentAmount float64 `json:"orderPaymentAmount"`
	CurrencyId         uint    `json:"currencyId"`
	CurrencySymbolLeft string  `json:"currencySymbolLeft"`
	StoreId            uint    `json:"storeId"`
	StoreName          string  `json:"storeName"`
	UserId             uint    `json:"userId"`
	UserNickname       string  `json:"userNickname"`
	OrderStateId       uint    `json:"orderStateId"`
}

type OrderBaseAddRes struct {
	OrderId string `json:"orderId"`
}

type OrderBaseEditReq struct {
	g.Meta             `path:"/api/order/base/edit" method:"POST" tags:"订单基础"`
	OrderId            string  `json:"orderId" v:"required#订单编号不能为空"`
	OrderNumber        string  `json:"orderNumber"`
	OrderProductAmount float64 `json:"orderProductAmount"`
	OrderPaymentAmount float64 `json:"orderPaymentAmount"`
	CurrencyId         uint    `json:"currencyId"`
	CurrencySymbolLeft string  `json:"currencySymbolLeft"`
	StoreId            uint    `json:"storeId"`
	StoreName          string  `json:"storeName"`
	UserId             uint    `json:"userId"`
	UserNickname       string  `json:"userNickname"`
	OrderStateId       uint    `json:"orderStateId"`
}

type OrderBaseEditRes struct {
	OrderId string `json:"orderId"`
}

type OrderBaseRemoveReq struct {
	g.Meta  `path:"/api/order/base/remove" method:"POST" tags:"订单基础"`
	OrderId string `json:"orderId" v:"required#订单编号不能为空"`
}

type OrderBaseRemoveRes struct{}
