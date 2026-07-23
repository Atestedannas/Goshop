// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserInvoice is the golang structure for table user_invoice.
type UserInvoice struct {
	UserInvoiceId         int         `json:"userInvoiceId"         orm:"user_invoice_id"         ` // 发票编号
	UserId                uint        `json:"userId"                orm:"user_id"                 ` // 所属用户
	InvoiceTitle          string      `json:"invoiceTitle"          orm:"invoice_title"           ` // 发票抬头
	InvoiceCompanyCode    string      `json:"invoiceCompanyCode"    orm:"invoice_company_code"    ` // 纳税人识别号
	InvoiceContent        string      `json:"invoiceContent"        orm:"invoice_content"         ` // 发票内容
	InvoiceIsCompany      int         `json:"invoiceIsCompany"      orm:"invoice_is_company"      ` // 公司开票:0-个人;1-公司
	InvoiceIsElectronic   int         `json:"invoiceIsElectronic"   orm:"invoice_is_electronic"   ` // 电子发票:0-纸质;1-电子
	InvoiceType           int         `json:"invoiceType"           orm:"invoice_type"            ` // 发票类型:1-普通;2-增值税专用
	InvoiceDatetime       *gtime.Time `json:"invoiceDatetime"       orm:"invoice_datetime"        ` // 添加时间
	InvoiceAddress        string      `json:"invoiceAddress"        orm:"invoice_address"         ` // 单位地址
	InvoicePhone          string      `json:"invoicePhone"          orm:"invoice_phone"           ` // 单位电话
	InvoiceBankname       string      `json:"invoiceBankname"       orm:"invoice_bankname"        ` // 开户银行
	InvoiceBankaccount    string      `json:"invoiceBankaccount"    orm:"invoice_bankaccount"     ` // 银行账号
	InvoiceContactMobile  string      `json:"invoiceContactMobile"  orm:"invoice_contact_mobile"  ` // 收票人手机
	InvoiceContactEmail   string      `json:"invoiceContactEmail"   orm:"invoice_contact_email"   ` // 收票人邮箱
	InvoiceIsDefault      int         `json:"invoiceIsDefault"      orm:"invoice_is_default"      ` // 是否默认
	InvoiceContactName    string      `json:"invoiceContactName"    orm:"invoice_contact_name"    ` // 收票人
	InvoiceContactArea    string      `json:"invoiceContactArea"    orm:"invoice_contact_area"    ` // 收票人地区
	InvoiceContactAddress string      `json:"invoiceContactAddress" orm:"invoice_contact_address" ` // 收票详细地址
}
