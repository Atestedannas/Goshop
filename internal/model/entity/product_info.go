// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductInfo is the golang structure for table product_info.
type ProductInfo struct {
	ProductId              uint64 `json:"productId"              orm:"product_id"               ` // 产品编号
	ProductAssist          string `json:"productAssist"          orm:"product_assist"           ` // 属性(JSON)
	ProductSpec            string `json:"productSpec"            orm:"product_spec"             ` // 规格(JSON)
	ProductUniqid          string `json:"productUniqid"          orm:"product_uniqid"           ` // 商品SKU(JSON)
	ProductDetail          string `json:"productDetail"          orm:"product_detail"           ` // 商品描述
	ProductMetaTitle       string `json:"productMetaTitle"       orm:"product_meta_title"       ` // Meta Tag 标题
	ProductMetaDescription string `json:"productMetaDescription" orm:"product_meta_description" ` // Meta Tag 描述
	ProductMetaKeyword     string `json:"productMetaKeyword"     orm:"product_meta_keyword"     ` // Meta Tag 关键字
	SpecIds                string `json:"specIds"                orm:"spec_ids"                 ` // 规格类别编号
}
