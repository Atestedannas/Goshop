// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductItemSeq is the golang structure of table product_item_seq for DAO operations like Where/Data.
type ProductItemSeq struct {
	g.Meta            `orm:"table:product_item_seq, do:true"`
	ProductItemSeqId  any // 编号
	ProductItemSeqVal any // 编号值
	ItemId            any // 商品编号
	ProductId         any // 产品编号
}
