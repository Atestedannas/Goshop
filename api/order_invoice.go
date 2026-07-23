package api

import "github.com/gogf/gf/v2/frame/g"

// OrderInvoice 订单发票
type OrderInvoice struct {
	ListReq   OrderInvoiceListReq
	ListRes   OrderInvoiceListRes
	AddReq    OrderInvoiceAddReq
	AddRes    OrderInvoiceAddRes
	EditReq   OrderInvoiceEditReq
	EditRes   OrderInvoiceEditRes
	RemoveReq OrderInvoiceRemoveReq
	RemoveRes OrderInvoiceRemoveRes
}

type OrderInvoiceListReq struct {
	g.Meta  `path:"/api/order/invoice/list" method:"GET" tags:"订单发票"`
	OrderId string `json:"orderId"` // 订单编号
	UserId  uint   `json:"userId"`  // 买家编号
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

type OrderInvoiceListRes struct {
	Items []OrderInvoiceItem `json:"items"`
	Total int                `json:"total"`
	Page  int                `json:"page"`
	Size  int                `json:"size"`
}

type OrderInvoiceItem struct {
	OrderInvoiceId        int     `json:"orderInvoiceId"`
	OrderId               string  `json:"orderId"`
	UserId                uint    `json:"userId"`
	StoreId               int     `json:"storeId"`
	InvoiceTitle          string  `json:"invoiceTitle"`
	InvoiceContent        string  `json:"invoiceContent"`
	InvoiceAmount         float64 `json:"invoiceAmount"`
	InvoiceCompanyCode    string  `json:"invoiceCompanyCode"`
	InvoiceIsCompany      bool    `json:"invoiceIsCompany"`
	InvoiceIsElectronic   bool    `json:"invoiceIsElectronic"`
	InvoiceType           int     `json:"invoiceType"`
	InvoiceStatus         bool    `json:"invoiceStatus"`
	InvoiceImg            string  `json:"invoiceImg"`
	InvoiceDatetime       uint64  `json:"invoiceDatetime"`
	InvoiceAddress        string  `json:"invoiceAddress"`
	InvoicePhone          string  `json:"invoicePhone"`
	InvoiceBankname       string  `json:"invoiceBankname"`
	InvoiceBankaccount    string  `json:"invoiceBankaccount"`
	InvoiceContactName    string  `json:"invoiceContactName"`
	InvoiceContactArea    string  `json:"invoiceContactArea"`
	InvoiceContactAddress string  `json:"invoiceContactAddress"`
	UserIntl              string  `json:"userIntl"`
	UserMobile            string  `json:"userMobile"`
	UserEmail             string  `json:"userEmail"`
	OrderIsPaid           bool    `json:"orderIsPaid"`
	InvoiceTime           uint64  `json:"invoiceTime"`
	InvoiceCancel         bool    `json:"invoiceCancel"`
}

type OrderInvoiceAddReq struct {
	g.Meta                `path:"/api/order/invoice/add" method:"POST" tags:"订单发票"`
	OrderId               string  `json:"orderId" v:"required#订单编号不能为空"`
	UserId                uint    `json:"userId"`
	StoreId               int     `json:"storeId"`
	InvoiceTitle          string  `json:"invoiceTitle"`
	InvoiceContent        string  `json:"invoiceContent"`
	InvoiceAmount         float64 `json:"invoiceAmount"`
	InvoiceCompanyCode    string  `json:"invoiceCompanyCode"`
	InvoiceIsCompany      bool    `json:"invoiceIsCompany"`
	InvoiceIsElectronic   bool    `json:"invoiceIsElectronic"`
	InvoiceType           int     `json:"invoiceType"`
	InvoiceStatus         bool    `json:"invoiceStatus"`
	InvoiceImg            string  `json:"invoiceImg"`
	InvoiceDatetime       uint64  `json:"invoiceDatetime"`
	InvoiceAddress        string  `json:"invoiceAddress"`
	InvoicePhone          string  `json:"invoicePhone"`
	InvoiceBankname       string  `json:"invoiceBankname"`
	InvoiceBankaccount    string  `json:"invoiceBankaccount"`
	InvoiceContactName    string  `json:"invoiceContactName"`
	InvoiceContactArea    string  `json:"invoiceContactArea"`
	InvoiceContactAddress string  `json:"invoiceContactAddress"`
	UserIntl              string  `json:"userIntl"`
	UserMobile            string  `json:"userMobile"`
	UserEmail             string  `json:"userEmail"`
	OrderIsPaid           bool    `json:"orderIsPaid"`
	InvoiceTime           uint64  `json:"invoiceTime"`
	InvoiceCancel         bool    `json:"invoiceCancel"`
}

type OrderInvoiceAddRes struct {
	OrderInvoiceId int `json:"orderInvoiceId"`
}

type OrderInvoiceEditReq struct {
	g.Meta                `path:"/api/order/invoice/edit" method:"POST" tags:"订单发票"`
	OrderInvoiceId        int     `json:"orderInvoiceId" v:"required#发票编号不能为空"`
	OrderId               string  `json:"orderId"`
	UserId                uint    `json:"userId"`
	StoreId               int     `json:"storeId"`
	InvoiceTitle          string  `json:"invoiceTitle"`
	InvoiceContent        string  `json:"invoiceContent"`
	InvoiceAmount         float64 `json:"invoiceAmount"`
	InvoiceCompanyCode    string  `json:"invoiceCompanyCode"`
	InvoiceIsCompany      bool    `json:"invoiceIsCompany"`
	InvoiceIsElectronic   bool    `json:"invoiceIsElectronic"`
	InvoiceType           int     `json:"invoiceType"`
	InvoiceStatus         bool    `json:"invoiceStatus"`
	InvoiceImg            string  `json:"invoiceImg"`
	InvoiceDatetime       uint64  `json:"invoiceDatetime"`
	InvoiceAddress        string  `json:"invoiceAddress"`
	InvoicePhone          string  `json:"invoicePhone"`
	InvoiceBankname       string  `json:"invoiceBankname"`
	InvoiceBankaccount    string  `json:"invoiceBankaccount"`
	InvoiceContactName    string  `json:"invoiceContactName"`
	InvoiceContactArea    string  `json:"invoiceContactArea"`
	InvoiceContactAddress string  `json:"invoiceContactAddress"`
	UserIntl              string  `json:"userIntl"`
	UserMobile            string  `json:"userMobile"`
	UserEmail             string  `json:"userEmail"`
	OrderIsPaid           bool    `json:"orderIsPaid"`
	InvoiceTime           uint64  `json:"invoiceTime"`
	InvoiceCancel         bool    `json:"invoiceCancel"`
}

type OrderInvoiceEditRes struct {
	OrderInvoiceId int `json:"orderInvoiceId"`
}

type OrderInvoiceRemoveReq struct {
	g.Meta         `path:"/api/order/invoice/remove" method:"POST" tags:"订单发票"`
	OrderInvoiceId int `json:"orderInvoiceId" v:"required#发票编号不能为空"`
}

type OrderInvoiceRemoveRes struct{}
