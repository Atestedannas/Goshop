// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductAssist is the golang structure for table product_assist.
type ProductAssist struct {
	AssistId       uint   `json:"assistId"       orm:"assist_id"         ` // 辅助属性编号
	AssistName     string `json:"assistName"     orm:"assist_name"       ` // 辅助属性名称
	TypeId         uint   `json:"typeId"         orm:"type_id"           ` // 所属类型编号
	CategoryId     uint   `json:"categoryId"     orm:"category_id"       ` // 分类编号
	AssistItem     string `json:"assistItem"     orm:"assist_item"       ` // 辅助属性选项(DOT)
	AssistFormat   string `json:"assistFormat"   orm:"assist_format"     ` // 显示类型(LIST):select-select;checkbox-checkbox;radio-radio;text-text
	AssistIsSearch bool   `json:"assistIsSearch" orm:"assist_is_search"  ` // 是否被搜索(BOOL):0-不搜索; 1-搜索
	AssistSort     uint   `json:"assistSort"     orm:"assist_sort"       ` // 辅助属性排序
}
