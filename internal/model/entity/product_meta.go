// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductMeta is the golang structure for table product_meta.
type ProductMeta struct {
	MetaId       string `json:"metaId"       orm:"meta_id"        ` // Meta id:data_id-meta_key
	DataId       uint   `json:"dataId"       orm:"data_id"        ` // product_id
	MetaKey      string `json:"metaKey"      orm:"meta_key"       ` // 键
	MetaValue    string `json:"metaValue"    orm:"meta_value"     ` // 值
	MetaDatatype string `json:"metaDatatype" orm:"meta_datatype"  ` // 数据类型
}
