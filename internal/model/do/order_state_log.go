// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderStateLog is the golang structure of table order_state_log for DAO operations like Where/Data.
type OrderStateLog struct {
	g.Meta           `orm:"table:order_state_log, do:true"`
	OrderStateLogId  any // 状态编号
	OrderId          any // 订单编号
	OrderStateId     any // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStatePreId  any // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStateType   any // 操作类别
	OrderStateTime   any // 操作时间
	UserId           any // 操作用户
	UserAccount      any // 操作账号
	OrderStateNote   any // 操作备注
	OrderStateIsSync any // 是否同步(BOOL):0-否;1-是
}
