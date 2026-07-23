// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserPay is the golang structure of table user_pay for DAO operations like Where/Data.
type UserPay struct {
	g.Meta        `orm:"table:user_pay, do:true"`
	UserId        any // 用户编号
	UserPayPasswd any // 支付确认密码
	UserPaySalt   any // salt
}
