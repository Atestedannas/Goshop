// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductType is the golang structure of table product_type for DAO operations like Where/Data.
type ProductType struct {
	g.Meta      `orm:"table:product_type, do:true"`
	TypeId      any // 编号
	TypeName    any // 类型名称
	TypeRemark  any // 备注
	CategoryId  any // 分类编号
	SpecIds     any // 规格编号(DOT)
	BrandIds    any // 品牌编号(DOT)
	AssistIds   any // 辅助属性(DOT)
	TypeIsDraft any // 是否草稿
	TypeBuildin any // 系统内置
}
