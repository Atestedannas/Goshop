// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductAssistItem is the golang structure for table product_assist_item.
type ProductAssistItem struct {
	AssistItemId   uint   `json:"assistItemId"   orm:"assist_item_id"    ` // 选项编号
	AssistItemName string `json:"assistItemName" orm:"assist_item_name"  ` // 选项名称
	AssistId       uint   `json:"assistId"       orm:"assist_id"         ` // 属性编号
	AssistItemSort uint   `json:"assistItemSort" orm:"assist_item_sort"  ` // 选项排序
}
