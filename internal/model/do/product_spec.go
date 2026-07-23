// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpec is the golang structure of table product_spec for DAO operations like Where/Data.
type ProductSpec struct {
	g.Meta      `orm:"table:product_spec, do:true"`
	SpecId      any // 规格编号
	SpecName    any // 规格名称
	SpecRemark  any // 规格注释
	SpecFormat  any // 显示类型
	SpecSort    any // 排序
	CategoryId  any // 分类编号
	SpecBuildin any // 系统内置
}
