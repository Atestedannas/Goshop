// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductSpecItem is the golang structure for table product_spec_item.
type ProductSpecItem struct {
	SpecItemId     uint   `json:"specItemId"     orm:"spec_item_id"      ` // 规格值编号
	StoreId        uint   `json:"storeId"        orm:"store_id"          ` // 店铺编号
	CategoryId     uint   `json:"categoryId"     orm:"category_id"       ` // 商品分类编号
	SpecId         uint   `json:"specId"         orm:"spec_id"           ` // 规格编号
	SpecItemName   string `json:"specItemName"   orm:"spec_item_name"    ` // 规格值名称
	SpecItemSort   uint   `json:"specItemSort"   orm:"spec_item_sort"    ` // 排序:越小越靠前
	SpecItemEnable bool   `json:"specItemEnable" orm:"spec_item_enable"  ` // 是否启用(BOOL):0-不显示;1-显示
}
