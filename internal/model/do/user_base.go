// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserBase is the golang structure of table user_base for DAO operations like Where/Data.
type UserBase struct {
	g.Meta      `orm:"table:user_base, do:true"`
	UserId      any         // 用户编号
	UserAccount any         // 账号
	Password    any         // 密码
	Nickname    any         // 昵称
	Avatar      any         // 头像
	Gender      any         // 性别
	UserStatus  any         // 状态
	CreatedTime *gtime.Time // 注册时间
	UpdatedTime *gtime.Time //
}
