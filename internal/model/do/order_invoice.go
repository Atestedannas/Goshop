// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderInvoice is the golang structure of table order_invoice for DAO operations like Where/Data.
type OrderInvoice struct {
	g.Meta                `orm:"table:order_invoice, do:true"`
	OrderInvoiceId        any // 发票编号
	OrderId               any // 订单编号
	UserId                any // 买家编号
	StoreId               any // 店铺编号
	InvoiceTitle          any // 发票抬头
	InvoiceContent        any // 发票内容
	InvoiceAmount         any // 发票金额
	InvoiceCompanyCode    any // 纳税人识别号
	InvoiceIsCompany      any // 公司发票
	InvoiceIsElectronic   any // 电子发票
	InvoiceType           any // 发票类型
	InvoiceStatus         any // 发票状态
	InvoiceImg            any // 发票图片
	InvoiceDatetime       any // 开票时间
	InvoiceAddress        any // 发票地址
	InvoicePhone          any // 发票电话
	InvoiceBankname       any // 开户银行
	InvoiceBankaccount    any // 银行账号
	InvoiceContactName    any // 联系人
	InvoiceContactArea    any // 联系地址
	InvoiceContactAddress any // 详细地址
	UserIntl              any // 国家代码
	UserMobile            any // 手机
	UserEmail             any // 邮箱
	OrderIsPaid           any // 是否已支付
	InvoiceTime           any // 开票时间
	InvoiceCancel         any // 发票取消
}
