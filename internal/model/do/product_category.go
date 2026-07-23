// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductCategory is the golang structure of table product_category for DAO operations like Where/Data.
type ProductCategory struct {
	g.Meta        `orm:"table:product_category, do:true"`
	CategoryId    any         // 分类编号
	CategoryName  any         // 分类名称
	ParentId      any         // 上级分类编号
	CategoryLevel any         // 分类层级
	SortOrder     any         // 排序
	IsEnable      any         // 是否启用(0否1是)
	CreatedTime   *gtime.Time // 创建时间
	UpdatedTime   *gtime.Time // 修改时间
}
