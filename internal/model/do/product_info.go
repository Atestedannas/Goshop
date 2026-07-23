// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductInfo is the golang structure of table product_info for DAO operations like Where/Data.
type ProductInfo struct {
	g.Meta                 `orm:"table:product_info, do:true"`
	ProductId              any // 产品编号
	ProductAssist          any // 属性(JSON)
	ProductSpec            any // 规格(JSON)
	ProductUniqid          any // 商品SKU(JSON)
	ProductDetail          any // 商品描述
	ProductMetaTitle       any // Meta Tag 标题
	ProductMetaDescription any // Meta Tag 描述
	ProductMetaKeyword     any // Meta Tag 关键字
	SpecIds                any // 规格类别编号
}
