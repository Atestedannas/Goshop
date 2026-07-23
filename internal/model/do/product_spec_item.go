// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecItem is the golang structure of table product_spec_item for DAO operations like Where/Data.
type ProductSpecItem struct {
	g.Meta         `orm:"table:product_spec_item, do:true"`
	SpecItemId     any // 规格值编号
	StoreId        any // 店铺编号
	CategoryId     any // 商品分类编号
	SpecId         any // 规格编号
	SpecItemName   any // 规格值名称
	SpecItemSort   any // 排序
	SpecItemEnable any // 是否启用
}
