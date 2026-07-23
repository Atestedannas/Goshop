// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductItemSeq is the golang structure for table product_item_seq.
type ProductItemSeq struct {
	ProductItemSeqId  string `json:"productItemSeqId"  orm:"product_item_seq_id"  ` // 编号:md5product_item_seq_val
	ProductItemSeqVal string `json:"productItemSeqVal" orm:"product_item_seq_val" ` // 编号值
	ItemId            uint64 `json:"itemId"            orm:"item_id"              ` // 商品编号-SKU编号
	ProductId         uint64 `json:"productId"         orm:"product_id"           ` // 产品编号
}
