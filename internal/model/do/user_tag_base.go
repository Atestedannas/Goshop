// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserTagBase is the golang structure of table user_tag_base for DAO operations like Where/Data.
type UserTagBase struct {
	g.Meta     `orm:"table:user_tag_base, do:true"`
	TagId      any // 标签编码
	TagTitle   any // 标签标题
	TagGroupId any // 所属分类
	TagSort    any // 配置排序:从小到大
	TagEnable  any // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin any // 系统内置(BOOL):1-是;0-否
}
