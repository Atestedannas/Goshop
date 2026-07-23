// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductSpec is the golang structure for table product_spec.
type ProductSpec struct {
	SpecId      uint   `json:"specId"      orm:"spec_id"       ` // 规格编号
	SpecName    string `json:"specName"    orm:"spec_name"     ` // 规格名称
	SpecRemark  string `json:"specRemark"  orm:"spec_remark"   ` // 规格注释
	SpecFormat  string `json:"specFormat"  orm:"spec_format"   ` // 显示类型(ENUM): text-文字; image-图片
	SpecSort    uint   `json:"specSort"    orm:"spec_sort"     ` // 排序:越小越靠前
	CategoryId  uint   `json:"categoryId"  orm:"category_id"   ` // 分类编号
	SpecBuildin bool   `json:"specBuildin" orm:"spec_buildin"  ` // 系统内置(BOOL):1-是; 0-否
}
