// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserBindConnect is the golang structure for table user_bind_connect.
type UserBindConnect struct {
	BindId       string      `json:"bindId"       orm:"bind_id"       ` // 绑定标记
	BindType     uint        `json:"bindType"     orm:"bind_type"     ` // 绑定类型(ENUM):1-mobile;2-email;13-weixin公众号
	UserId       uint        `json:"userId"       orm:"user_id"       ` // 用户编号
	BindTime     *gtime.Time `json:"bindTime"     orm:"bind_time"     ` // 绑定时间
	BindNickname string      `json:"bindNickname" orm:"bind_nickname" ` // 用户名称
	BindIcon     string      `json:"bindIcon"     orm:"bind_icon"     ` // 用户图标
	BindOpenid   string      `json:"bindOpenid"   orm:"bind_openid"   ` // 访问编号
	BindUnionid  string      `json:"bindUnionid"  orm:"bind_unionid"  ` // unionid
	BindActive   int         `json:"bindActive"   orm:"bind_active"   ` // 是否激活(BOOL)
}
