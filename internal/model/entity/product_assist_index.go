// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductAssistIndex is the golang structure for table product_assist_index.
type ProductAssistIndex struct {
	ProductAssistIndexId string `json:"productAssistIndexId" orm:"product_assist_index_id" `  // product_id-assist_id
	ProductId            uint64 `json:"productId"            orm:"product_id"               ` // 商品公共表编号
	AssistId             uint   `json:"assistId"             orm:"assist_id"                ` // 属性编号
	AssistItemId         string `json:"assistItemId"         orm:"assist_item_id"           ` // 属性值(DOT)
}
