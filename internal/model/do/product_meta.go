// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductMeta is the golang structure of table product_meta for DAO operations like Where/Data.
type ProductMeta struct {
	g.Meta       `orm:"table:product_meta, do:true"`
	MetaId       any // Meta id
	DataId       any // product_id
	MetaKey      any // 键
	MetaValue    any // 值
	MetaDatatype any // 数据类型
}
