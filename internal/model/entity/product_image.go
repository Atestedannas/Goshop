// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductImage is the golang structure for table product_image.
type ProductImage struct {
	ProductImageId   uint64 `json:"productImageId"   orm:"product_image_id"   ` // 商品图片编号
	ProductId        uint64 `json:"productId"        orm:"product_id"         ` // 产品编号:product_id-color_id
	StoreId          uint   `json:"storeId"          orm:"store_id"           ` // 店铺编号
	ColorId          int64  `json:"colorId"          orm:"color_id"           ` // 系统默认颜色规格Id/spec_item_id
	ColorName        string `json:"colorName"        orm:"color_name"         ` // 规格值
	ItemImageDefault string `json:"itemImageDefault" orm:"item_image_default" ` // 商品主图
	ItemImageOther   string `json:"itemImageOther"   orm:"item_image_other"   ` // 副图(DOT)
	ItemVideo        string `json:"itemVideo"        orm:"item_video"         ` // 视频地址
}
