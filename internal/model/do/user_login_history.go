// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserLoginHistory is the golang structure of table user_login_history for DAO operations like Where/Data.
type UserLoginHistory struct {
	g.Meta             `orm:"table:user_login_history, do:true"`
	UserLoginHistoryId any // 日志编号
	UserId             any // 用户编号
	UserAccount        any // 用户账号
	UserLoginIp        any // 登录IP
	UserLoginTime      any // 登录时间
	UserLoginState     any // 登录状态(BOOL):0-登录失败;1-登录成功
}
