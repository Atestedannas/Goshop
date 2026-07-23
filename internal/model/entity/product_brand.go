// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductBrand is the golang structure for table product_brand.
type ProductBrand struct {
	BrandId        uint   `json:"brandId"        orm:"brand_id"         ` // 品牌编号
	BrandName      string `json:"brandName"      orm:"brand_name"       ` // 品牌名称
	BrandCode      string `json:"brandCode"      orm:"brand_code"       ` // 品牌拼音
	BrandInitial   string `json:"brandInitial"   orm:"brand_initial"    ` // 首字母
	BrandDesc      string `json:"brandDesc"      orm:"brand_desc"       ` // 品牌描述
	CategoryId     uint   `json:"categoryId"     orm:"category_id"      ` // 所属分类:一级分类即可
	BrandShowType  uint   `json:"brandShowType"  orm:"brand_show_type"  ` // 展示方式(ENUM):1-图片; 2-文字
	BrandImage     string `json:"brandImage"     orm:"brand_image"      ` // 品牌LOGO
	BrandRecommend bool   `json:"brandRecommend" orm:"brand_recommend"  ` // 是否推荐(BOOL):1-是; 0-否
	BrandEnable    bool   `json:"brandEnable"    orm:"brand_enable"     ` // 是否启用(BOOL):1-启用; 0-禁用
	StoreId        uint   `json:"storeId"        orm:"store_id"         ` // 店铺编号
	BrandApply     uint   `json:"brandApply"     orm:"brand_apply"      ` // 品牌申请(ENUM):0-申请中; 1-通过
	BrandBg        string `json:"brandBg"        orm:"brand_bg"         ` // 背景图
	BrandSort      uint   `json:"brandSort"      orm:"brand_sort"       ` // 排序
}
