// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductCategory is the golang structure for table product_category.
type ProductCategory struct {
	CategoryId    uint        `json:"categoryId"    orm:"category_id"    ` // 分类编号
	CategoryName  string      `json:"categoryName"  orm:"category_name"  ` // 分类名称
	ParentId      uint        `json:"parentId"      orm:"parent_id"      ` // 上级分类编号
	CategoryLevel uint        `json:"categoryLevel" orm:"category_level" ` // 分类层级
	SortOrder     uint        `json:"sortOrder"     orm:"sort_order"     ` // 排序
	IsEnable      uint        `json:"isEnable"      orm:"is_enable"      ` // 是否启用(0否1是)
	CreatedTime   *gtime.Time `json:"createdTime"   orm:"created_time"   ` // 创建时间
	UpdatedTime   *gtime.Time `json:"updatedTime"   orm:"updated_time"   ` // 修改时间
}
