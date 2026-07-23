// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductBrand is the golang structure of table product_brand for DAO operations like Where/Data.
type ProductBrand struct {
	g.Meta         `orm:"table:product_brand, do:true"`
	BrandId        any // 品牌编号
	BrandName      any // 品牌名称
	BrandCode      any // 品牌拼音
	BrandInitial   any // 首字母
	BrandDesc      any // 品牌描述
	CategoryId     any // 所属分类
	BrandShowType  any // 展示方式
	BrandImage     any // 品牌LOGO
	BrandRecommend any // 是否推荐
	BrandEnable    any // 是否启用
	StoreId        any // 店铺编号
	BrandApply     any // 品牌申请
	BrandBg        any // 背景图
	BrandSort      any // 排序
}
