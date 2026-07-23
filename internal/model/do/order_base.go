// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderBase is the golang structure of table order_base for DAO operations like Where/Data.
type OrderBase struct {
	g.Meta             `orm:"table:order_base, do:true"`
	OrderId            any // 订单编号
	OrderNumber        any // 订单号
	OrderTime          any // 下单时间
	OrderProductAmount any // 商品总金额
	OrderPaymentAmount any // 应付金额
	CurrencyId         any // 货币编号
	CurrencySymbolLeft any // 货币符号
	StoreId            any // 店铺编号
	StoreName          any // 店铺名称
	UserId             any // 买家编号
	UserNickname       any // 买家昵称
	OrderStateId       any // 订单状态
}
