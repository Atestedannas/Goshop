// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserTagGroup is the golang structure of table user_tag_group for DAO operations like Where/Data.
type UserTagGroup struct {
	g.Meta          `orm:"table:user_tag_group, do:true"`
	TagGroupId      any         // 分组编号
	TagGroupName    any         // 分组名称
	TagGroupSort    any         // 分组排序:从小到大
	TagGroupEnable  any         // 是否有效(BOOL):0-禁用;1-启用
	TagGroupBuildin any         // 系统内置(BOOL):1-是;0-否
	UpdateTime      *gtime.Time // 更新时间
	CreateTime      *gtime.Time // 添加时间
}
