// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderBase is the golang structure for table order_base.
type OrderBase struct {
	OrderId            string      `json:"orderId"            orm:"order_id"             ` // 订单编号
	OrderNumber        string      `json:"orderNumber"        orm:"order_number"         ` // 订单号
	OrderTime          *gtime.Time `json:"orderTime"          orm:"order_time"           ` // 下单时间
	OrderProductAmount float64     `json:"orderProductAmount" orm:"order_product_amount" ` // 商品总金额
	OrderPaymentAmount float64     `json:"orderPaymentAmount" orm:"order_payment_amount" ` // 应付金额
	CurrencyId         uint        `json:"currencyId"         orm:"currency_id"          ` // 货币编号
	CurrencySymbolLeft string      `json:"currencySymbolLeft" orm:"currency_symbol_left" ` // 货币符号
	StoreId            uint        `json:"storeId"            orm:"store_id"             ` // 店铺编号
	StoreName          string      `json:"storeName"          orm:"store_name"           ` // 店铺名称
	UserId             uint        `json:"userId"             orm:"user_id"              ` // 买家编号
	UserNickname       string      `json:"userNickname"       orm:"user_nickname"        ` // 买家昵称
	OrderStateId       uint        `json:"orderStateId"       orm:"order_state_id"       ` // 订单状态
}
