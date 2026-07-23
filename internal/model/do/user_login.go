// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserLogin is the golang structure of table user_login for DAO operations like Where/Data.
type UserLogin struct {
	g.Meta            `orm:"table:user_login, do:true"`
	UserId            any         // 用户编号
	UserActiveTime    any         // 激活时间
	UserRegIp         any         // 注册IP
	UserRegDate       *gtime.Time // 注册日期
	UserRegTime       any         // 注册时间
	UserCountLogin    any         // 登录次数
	UserLastloginIp   any         // 上次登录IP
	UserLastloginTime any         // 上次登录时间
	UserClientid      any         // APPCID(DOT)
}
