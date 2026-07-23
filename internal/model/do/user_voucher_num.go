// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserVoucherNum is the golang structure of table user_voucher_num for DAO operations like Where/Data.
type UserVoucherNum struct {
	g.Meta     `orm:"table:user_voucher_num, do:true"`
	UvnId      any // 领取编号
	ActivityId any // 活动编号
	UserId     any // 所属用户
	UvnNum     any // 领取数量
	Version    any // 乐观锁
}
