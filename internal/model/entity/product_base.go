// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductBase is the golang structure for table product_base.
type ProductBase struct {
	ProductId     uint        `json:"productId"     orm:"product_id"     ` // 商品编号
	ProductName   string      `json:"productName"   orm:"product_name"   ` // 商品名称
	CategoryId    uint        `json:"categoryId"    orm:"category_id"    ` // 分类编号
	Price         float64     `json:"price"         orm:"price"          ` // 售价
	Stock         uint        `json:"stock"         orm:"stock"          ` // 库存
	ProductStatus uint        `json:"productStatus" orm:"product_status" ` // 状态(0下架1上架)
	CreatedTime   *gtime.Time `json:"createdTime"   orm:"created_time"   ` // 创建时间
	UpdatedTime   *gtime.Time `json:"updatedTime"   orm:"updated_time"   ` // 修改时间
}
