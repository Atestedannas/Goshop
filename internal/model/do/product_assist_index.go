// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductAssistIndex is the golang structure of table product_assist_index for DAO operations like Where/Data.
type ProductAssistIndex struct {
	g.Meta               `orm:"table:product_assist_index, do:true"`
	ProductAssistIndexId any // product_id-assist_id
	ProductId            any // 商品公共表编号
	AssistId             any // 属性编号
	AssistItemId         any // 属性值(DOT)
}
