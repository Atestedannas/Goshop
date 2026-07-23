// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderStateLog is the golang structure for table order_state_log.
type OrderStateLog struct {
	OrderStateLogId  uint        `json:"orderStateLogId"  orm:"order_state_log_id"  ` // 状态编号
	OrderId          string      `json:"orderId"          orm:"order_id"            ` // 订单编号
	OrderStateId     uint        `json:"orderStateId"     orm:"order_state_id"      ` // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStatePreId  uint        `json:"orderStatePreId"  orm:"order_state_pre_id"  ` // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStateType   string      `json:"orderStateType"   orm:"order_state_type"    ` // 操作类别
	OrderStateTime   *gtime.Time `json:"orderStateTime"   orm:"order_state_time"    ` // 操作时间
	UserId           uint        `json:"userId"           orm:"user_id"             ` // 操作用户
	UserAccount      string      `json:"userAccount"      orm:"user_account"        ` // 操作账号
	OrderStateNote   string      `json:"orderStateNote"   orm:"order_state_note"    ` // 操作备注
	OrderStateIsSync bool        `json:"orderStateIsSync" orm:"order_state_is_sync" ` // 是否同步(BOOL):0-否;1-是
}
