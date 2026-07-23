// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserVoucher is the golang structure for table user_voucher.
type UserVoucher struct {
	UserVoucherId         uint        `json:"userVoucherId"         orm:"user_voucher_id"         ` // 代金券编号
	ActivityId            uint        `json:"activityId"            orm:"activity_id"             ` // 代金券模版编号
	ActivityName          string      `json:"activityName"          orm:"activity_name"           ` // 代金券名称
	VoucherStateId        uint        `json:"voucherStateId"        orm:"voucher_state_id"        ` // 状态:1501-未用;1502-已用;1503-过期;1504-收回
	UserVoucherTime       *gtime.Time `json:"userVoucherTime"       orm:"user_voucher_time"       ` // 发放日期
	UserId                uint        `json:"userId"                orm:"user_id"                 ` // 所属用户
	OrderId               string      `json:"orderId"               orm:"order_id"                ` // 订单编号
	UserVoucherActivetime *gtime.Time `json:"userVoucherActivetime" orm:"user_voucher_activetime" ` // 使用时间
	VoucherPrice          float64     `json:"voucherPrice"          orm:"voucher_price"           ` // 可抵扣价格
	VoucherSubtotal       float64     `json:"voucherSubtotal"       orm:"voucher_subtotal"        ` // 使用订单金额
	VoucherStartDate      int64       `json:"voucherStartDate"      orm:"voucher_start_date"      ` // 生效时间
	VoucherEndDate        int64       `json:"voucherEndDate"        orm:"voucher_end_date"        ` // 失效时间
	StoreId               uint        `json:"storeId"               orm:"store_id"                ` // 所属店铺编号
	ItemId                string      `json:"itemId"                orm:"item_id"                 ` // 单品优惠商品编号(DOT)
	VoucherType           int         `json:"voucherType"           orm:"voucher_type"            ` // 类型:0-普通;1-免拼
	WriteoffCode          string      `json:"writeoffCode"          orm:"writeoff_code"           ` // 线下提货码
	ActivityRule          string      `json:"activityRule"          orm:"activity_rule"           ` // 活动规则(JSON)
}
