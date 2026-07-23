// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserTagBase is the golang structure for table user_tag_base.
type UserTagBase struct {
	TagId      uint   `json:"tagId"      orm:"tag_id"       ` // 标签编码
	TagTitle   string `json:"tagTitle"   orm:"tag_title"    ` // 标签标题
	TagGroupId uint   `json:"tagGroupId" orm:"tag_group_id" ` // 所属分类
	TagSort    uint   `json:"tagSort"    orm:"tag_sort"     ` // 配置排序:从小到大
	TagEnable  int    `json:"tagEnable"  orm:"tag_enable"   ` // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin int    `json:"tagBuildin" orm:"tag_buildin"  ` // 系统内置(BOOL):1-是;0-否
}
