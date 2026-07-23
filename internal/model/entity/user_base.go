// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserBase is the golang structure for table user_base.
type UserBase struct {
	UserId      uint        `json:"userId"      orm:"user_id"      ` // 用户编号
	UserAccount string      `json:"userAccount" orm:"user_account" ` // 账号
	Password    string      `json:"password"    orm:"password"     ` // 密码
	Nickname    string      `json:"nickname"    orm:"nickname"     ` // 昵称
	Avatar      string      `json:"avatar"      orm:"avatar"       ` // 头像
	Gender      uint        `json:"gender"      orm:"gender"       ` // 性别
	UserStatus  uint        `json:"userStatus"  orm:"user_status"  ` // 状态
	CreatedTime *gtime.Time `json:"createdTime" orm:"created_time" ` // 注册时间
	UpdatedTime *gtime.Time `json:"updatedTime" orm:"updated_time" ` //
}
