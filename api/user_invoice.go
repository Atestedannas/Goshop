package api

import "github.com/gogf/gf/v2/frame/g"

// UserInvoice 用户发票 API
type UserInvoice struct {
	List      UserInvoiceListReq
	ListRes   UserInvoiceListRes
	Add       UserInvoiceAddReq
	AddRes    UserInvoiceAddRes
	Edit      UserInvoiceEditReq
	EditRes   UserInvoiceEditRes
	Remove    UserInvoiceRemoveReq
	RemoveRes UserInvoiceRemoveRes
}

// --- 列表 ---
type UserInvoiceListReq struct {
	g.Meta `path:"/api/user/invoice/list" method:"GET" tags:"用户发票"`
}

type UserInvoiceListRes struct {
	Items []UserInvoiceItem `json:"items"`
}

type UserInvoiceItem struct {
	UserInvoiceId         int    `json:"userInvoiceId"`
	UserId                uint   `json:"userId"`
	InvoiceTitle          string `json:"invoiceTitle"`
	InvoiceCompanyCode    string `json:"invoiceCompanyCode"`
	InvoiceContent        string `json:"invoiceContent"`
	InvoiceIsCompany      int    `json:"invoiceIsCompany"`
	InvoiceIsElectronic   int    `json:"invoiceIsElectronic"`
	InvoiceType           uint   `json:"invoiceType"`
	InvoiceAddress        string `json:"invoiceAddress"`
	InvoicePhone          string `json:"invoicePhone"`
	InvoiceBankname       string `json:"invoiceBankname"`
	InvoiceBankaccount    string `json:"invoiceBankaccount"`
	InvoiceContactMobile  string `json:"invoiceContactMobile"`
	InvoiceContactEmail   string `json:"invoiceContactEmail"`
	InvoiceIsDefault      int    `json:"invoiceIsDefault"`
	InvoiceContactName    string `json:"invoiceContactName"`
	InvoiceContactArea    string `json:"invoiceContactArea"`
	InvoiceContactAddress string `json:"invoiceContactAddress"`
}

// --- 新增 ---
type UserInvoiceAddReq struct {
	g.Meta                `path:"/api/user/invoice/add" method:"POST" tags:"用户发票"`
	InvoiceTitle          string `json:"invoiceTitle" v:"required#发票抬头不能为空"`
	InvoiceCompanyCode    string `json:"invoiceCompanyCode"`
	InvoiceContent        string `json:"invoiceContent"`
	InvoiceIsCompany      int    `json:"invoiceIsCompany"`
	InvoiceIsElectronic   int    `json:"invoiceIsElectronic"`
	InvoiceType           uint   `json:"invoiceType" d:"1"`
	InvoiceAddress        string `json:"invoiceAddress"`
	InvoicePhone          string `json:"invoicePhone"`
	InvoiceBankname       string `json:"invoiceBankname"`
	InvoiceBankaccount    string `json:"invoiceBankaccount"`
	InvoiceContactMobile  string `json:"invoiceContactMobile"`
	InvoiceContactEmail   string `json:"invoiceContactEmail"`
	InvoiceIsDefault      int    `json:"invoiceIsDefault"`
	InvoiceContactName    string `json:"invoiceContactName"`
	InvoiceContactArea    string `json:"invoiceContactArea"`
	InvoiceContactAddress string `json:"invoiceContactAddress"`
}

type UserInvoiceAddRes struct {
	UserInvoiceId int `json:"userInvoiceId"`
}

// --- 编辑 ---
type UserInvoiceEditReq struct {
	g.Meta                `path:"/api/user/invoice/edit" method:"POST" tags:"用户发票"`
	UserInvoiceId         int    `json:"userInvoiceId" v:"required#发票ID不能为空"`
	UserId                uint   `json:"userId" v:"required#用户ID不能为空"`
	InvoiceTitle          string `json:"invoiceTitle"`
	InvoiceCompanyCode    string `json:"invoiceCompanyCode"`
	InvoiceContent        string `json:"invoiceContent"`
	InvoiceIsCompany      int    `json:"invoiceIsCompany"`
	InvoiceIsElectronic   int    `json:"invoiceIsElectronic"`
	InvoiceType           uint   `json:"invoiceType"`
	InvoiceAddress        string `json:"invoiceAddress"`
	InvoicePhone          string `json:"invoicePhone"`
	InvoiceBankname       string `json:"invoiceBankname"`
	InvoiceBankaccount    string `json:"invoiceBankaccount"`
	InvoiceContactMobile  string `json:"invoiceContactMobile"`
	InvoiceContactEmail   string `json:"invoiceContactEmail"`
	InvoiceIsDefault      int    `json:"invoiceIsDefault"`
	InvoiceContactName    string `json:"invoiceContactName"`
	InvoiceContactArea    string `json:"invoiceContactArea"`
	InvoiceContactAddress string `json:"invoiceContactAddress"`
}

type UserInvoiceEditRes struct {
	UserInvoiceId int `json:"userInvoiceId"`
}

// --- 删除 ---
type UserInvoiceRemoveReq struct {
	g.Meta        `path:"/api/user/invoice/remove" method:"POST" tags:"用户发票"`
	UserInvoiceId int `json:"userInvoiceId" v:"required#发票ID不能为空"`
}

type UserInvoiceRemoveRes struct{}
