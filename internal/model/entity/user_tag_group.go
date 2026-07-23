// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserTagGroup is the golang structure for table user_tag_group.
type UserTagGroup struct {
	TagGroupId      uint        `json:"tagGroupId"      orm:"tag_group_id"      ` // 分组编号
	TagGroupName    string      `json:"tagGroupName"    orm:"tag_group_name"    ` // 分组名称
	TagGroupSort    uint        `json:"tagGroupSort"    orm:"tag_group_sort"    ` // 分组排序:从小到大
	TagGroupEnable  int         `json:"tagGroupEnable"  orm:"tag_group_enable"  ` // 是否有效(BOOL):0-禁用;1-启用
	TagGroupBuildin int         `json:"tagGroupBuildin" orm:"tag_group_buildin" ` // 系统内置(BOOL):1-是;0-否
	UpdateTime      *gtime.Time `json:"updateTime"      orm:"update_time"       ` // 更新时间
	CreateTime      *gtime.Time `json:"createTime"      orm:"create_time"       ` // 添加时间
}
