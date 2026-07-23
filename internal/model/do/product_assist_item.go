// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductAssistItem is the golang structure of table product_assist_item for DAO operations like Where/Data.
type ProductAssistItem struct {
	g.Meta         `orm:"table:product_assist_item, do:true"`
	AssistItemId   any // 选项编号
	AssistItemName any // 选项名称
	AssistId       any // 属性编号
	AssistItemSort any // 选项排序
}
