// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductType is the golang structure for table product_type.
type ProductType struct {
	TypeId      uint   `json:"typeId"      orm:"type_id"       ` // 编号
	TypeName    string `json:"typeName"    orm:"type_name"     ` // 类型名称
	TypeRemark  string `json:"typeRemark"  orm:"type_remark"   ` // 备注
	CategoryId  uint   `json:"categoryId"  orm:"category_id"   ` // 分类编号
	SpecIds     string `json:"specIds"     orm:"spec_ids"      ` // 规格编号(DOT)
	BrandIds    string `json:"brandIds"    orm:"brand_ids"     ` // 品牌编号(DOT)
	AssistIds   string `json:"assistIds"   orm:"assist_ids"    ` // 辅助属性(DOT)
	TypeIsDraft bool   `json:"typeIsDraft" orm:"type_is_draft" ` // 是否草稿(ENUM):1-草稿;0-发布
	TypeBuildin bool   `json:"typeBuildin" orm:"type_buildin"  ` // 系统内置(BOOL):1-内置; 0-非内置
}
