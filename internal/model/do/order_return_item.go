// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnItem is the golang structure of table order_return_item for DAO operations like Where/Data.
type OrderReturnItem struct {
	g.Meta                 `orm:"table:order_return_item, do:true"`
	OrderReturnItemId      any // 编号
	OrderId                any // 订单编号
	ReturnId               any // 退单号
	OrderItemId            any // 订单项目编号
	ReturnItemNum          any // 退货商品数量
	ReturnItemStoreRemark  any // 商家备注
	ReturnReasonId         any // 退款理由
	ReturnItemNote         any // 退货申请原因
	ReturnItemSubtotal     any // 退款总额
	ReturnItemCommisionFee any // 退款佣金总额
	ReturnItemImage        any // 退款凭据(DOT)
	ReturnStateId          any // 卖家处理状态(ENUM): 3100-【客户】提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-客户】收款确认;3125-完成
}
