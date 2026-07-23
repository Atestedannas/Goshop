// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductTag is the golang structure of table product_tag for DAO operations like Where/Data.
type ProductTag struct {
	g.Meta         `orm:"table:product_tag, do:true"`
	ProductTagId   any // 标签编号
	ProductTagName any // 标签名称
	StoreId        any // 店铺编号
	CreateTime     any // 创建时间
	ProductTagSort any // 排序
}
