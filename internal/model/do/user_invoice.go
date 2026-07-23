// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserInvoice is the golang structure of table user_invoice for DAO operations like Where/Data.
type UserInvoice struct {
	g.Meta                `orm:"table:user_invoice, do:true"`
	UserInvoiceId         any         // 发票编号
	UserId                any         // 所属用户
	InvoiceTitle          any         // 发票抬头
	InvoiceCompanyCode    any         // 纳税人识别号
	InvoiceContent        any         // 发票内容
	InvoiceIsCompany      any         // 公司开票:0-个人;1-公司
	InvoiceIsElectronic   any         // 电子发票:0-纸质;1-电子
	InvoiceType           any         // 发票类型:1-普通;2-增值税专用
	InvoiceDatetime       *gtime.Time // 添加时间
	InvoiceAddress        any         // 单位地址
	InvoicePhone          any         // 单位电话
	InvoiceBankname       any         // 开户银行
	InvoiceBankaccount    any         // 银行账号
	InvoiceContactMobile  any         // 收票人手机
	InvoiceContactEmail   any         // 收票人邮箱
	InvoiceIsDefault      any         // 是否默认
	InvoiceContactName    any         // 收票人
	InvoiceContactArea    any         // 收票人地区
	InvoiceContactAddress any         // 收票详细地址
}
