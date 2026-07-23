// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductBase is the golang structure of table product_base for DAO operations like Where/Data.
type ProductBase struct {
	g.Meta        `orm:"table:product_base, do:true"`
	ProductId     any         // 商品编号
	ProductName   any         // 商品名称
	CategoryId    any         // 分类编号
	Price         any         // 售价
	Stock         any         // 库存
	ProductStatus any         // 状态(0下架1上架)
	CreatedTime   *gtime.Time // 创建时间
	UpdatedTime   *gtime.Time // 修改时间
}
