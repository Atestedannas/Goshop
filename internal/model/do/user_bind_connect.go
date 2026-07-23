// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserBindConnect is the golang structure of table user_bind_connect for DAO operations like Where/Data.
type UserBindConnect struct {
	g.Meta       `orm:"table:user_bind_connect, do:true"`
	BindId       any         // 绑定标记
	BindType     any         // 绑定类型(ENUM):1-mobile;2-email;13-weixin公众号
	UserId       any         // 用户编号
	BindTime     *gtime.Time // 绑定时间
	BindNickname any         // 用户名称
	BindIcon     any         // 用户图标
	BindOpenid   any         // 访问编号
	BindUnionid  any         // unionid
	BindActive   any         // 是否激活(BOOL)
}
