// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductImage is the golang structure of table product_image for DAO operations like Where/Data.
type ProductImage struct {
	g.Meta           `orm:"table:product_image, do:true"`
	ProductImageId   any // 商品图片编号
	ProductId        any // 产品编号
	StoreId          any // 店铺编号
	ColorId          any // 颜色规格Id
	ColorName        any // 规格值
	ItemImageDefault any // 商品主图
	ItemImageOther   any // 副图(DOT)
	ItemVideo        any // 视频地址
}
