// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductAssist is the golang structure of table product_assist for DAO operations like Where/Data.
type ProductAssist struct {
	g.Meta         `orm:"table:product_assist, do:true"`
	AssistId       any // 辅助属性编号
	AssistName     any // 辅助属性名称
	TypeId         any // 所属类型编号
	CategoryId     any // 分类编号
	AssistItem     any // 辅助属性选项(DOT)
	AssistFormat   any // 显示类型
	AssistIsSearch any // 是否被搜索
	AssistSort     any // 辅助属性排序
}
