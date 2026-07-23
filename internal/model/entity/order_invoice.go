// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// OrderInvoice is the golang structure for table order_invoice.
type OrderInvoice struct {
	OrderInvoiceId        int     `json:"orderInvoiceId"        orm:"order_invoice_id"         ` // 发票编号
	OrderId               string  `json:"orderId"               orm:"order_id"                 ` // 订单编号
	UserId                uint    `json:"userId"                orm:"user_id"                  ` // 买家编号
	StoreId               int     `json:"storeId"               orm:"store_id"                 ` // 店铺编号
	InvoiceTitle          string  `json:"invoiceTitle"          orm:"invoice_title"            ` // 发票抬头
	InvoiceContent        string  `json:"invoiceContent"        orm:"invoice_content"          ` // 发票内容
	InvoiceAmount         float64 `json:"invoiceAmount"         orm:"invoice_amount"           ` // 发票金额
	InvoiceCompanyCode    string  `json:"invoiceCompanyCode"    orm:"invoice_company_code"     ` // 纳税人识别号
	InvoiceIsCompany      bool    `json:"invoiceIsCompany"      orm:"invoice_is_company"       ` // 公司发票
	InvoiceIsElectronic   bool    `json:"invoiceIsElectronic"   orm:"invoice_is_electronic"    ` // 电子发票
	InvoiceType           int     `json:"invoiceType"           orm:"invoice_type"             ` // 发票类型
	InvoiceStatus         bool    `json:"invoiceStatus"         orm:"invoice_status"           ` // 发票状态
	InvoiceImg            string  `json:"invoiceImg"            orm:"invoice_img"              ` // 发票图片
	InvoiceDatetime       uint64  `json:"invoiceDatetime"       orm:"invoice_datetime"         ` // 开票时间
	InvoiceAddress        string  `json:"invoiceAddress"        orm:"invoice_address"          ` // 发票地址
	InvoicePhone          string  `json:"invoicePhone"          orm:"invoice_phone"            ` // 发票电话
	InvoiceBankname       string  `json:"invoiceBankname"       orm:"invoice_bankname"         ` // 开户银行
	InvoiceBankaccount    string  `json:"invoiceBankaccount"    orm:"invoice_bankaccount"      ` // 银行账号
	InvoiceContactName    string  `json:"invoiceContactName"    orm:"invoice_contact_name"     ` // 联系人
	InvoiceContactArea    string  `json:"invoiceContactArea"    orm:"invoice_contact_area"     ` // 联系地址
	InvoiceContactAddress string  `json:"invoiceContactAddress" orm:"invoice_contact_address"  ` // 详细地址
	UserIntl              string  `json:"userIntl"              orm:"user_intl"                ` // 国家代码
	UserMobile            string  `json:"userMobile"            orm:"user_mobile"              ` // 手机
	UserEmail             string  `json:"userEmail"             orm:"user_email"               ` // 邮箱
	OrderIsPaid           bool    `json:"orderIsPaid"           orm:"order_is_paid"            ` // 是否已支付
	InvoiceTime           uint64  `json:"invoiceTime"           orm:"invoice_time"             ` // 开票时间
	InvoiceCancel         bool    `json:"invoiceCancel"         orm:"invoice_cancel"           ` // 发票取消
}
