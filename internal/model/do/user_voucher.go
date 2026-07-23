// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserVoucher is the golang structure of table user_voucher for DAO operations like Where/Data.
type UserVoucher struct {
	g.Meta                `orm:"table:user_voucher, do:true"`
	UserVoucherId         any         // 代金券编号
	ActivityId            any         // 代金券模版编号
	ActivityName          any         // 代金券名称
	VoucherStateId        any         // 状态:1501-未用;1502-已用;1503-过期;1504-收回
	UserVoucherTime       *gtime.Time // 发放日期
	UserId                any         // 所属用户
	OrderId               any         // 订单编号
	UserVoucherActivetime *gtime.Time // 使用时间
	VoucherPrice          any         // 可抵扣价格
	VoucherSubtotal       any         // 使用订单金额
	VoucherStartDate      any         // 生效时间
	VoucherEndDate        any         // 失效时间
	StoreId               any         // 所属店铺编号
	ItemId                any         // 单品优惠商品编号(DOT)
	VoucherType           any         // 类型:0-普通;1-免拼
	WriteoffCode          any         // 线下提货码
	ActivityRule          any         // 活动规则(JSON)
}
