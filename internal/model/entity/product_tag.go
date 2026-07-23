// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductTag is the golang structure for table product_tag.
type ProductTag struct {
	ProductTagId   uint        `json:"productTagId"   orm:"product_tag_id"    ` // 标签编号
	ProductTagName string      `json:"productTagName" orm:"product_tag_name"  ` // 标签名称
	StoreId        uint        `json:"storeId"        orm:"store_id"          ` // 店铺编号
	CreateTime     *gtime.Time `json:"createTime"     orm:"create_time"       ` // 创建时间
	ProductTagSort uint        `json:"productTagSort" orm:"product_tag_sort"  ` // 排序
}
