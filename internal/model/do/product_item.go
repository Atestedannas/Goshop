// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductItem is the golang structure of table product_item for DAO operations like Where/Data.
type ProductItem struct {
	g.Meta             `orm:"table:product_item, do:true"`
	ItemId             any // 商品编号-SKU编号
	ItemName           any // 副标题(DOT):SKU名称
	ItemIndex          any // 索引(DOT)
	ProductId          any // 产品编号
	ColorId            any // 颜色SKU，规格值
	ItemIsDefault      any // 是否为默认展示的商品
	ItemNumber         any // SKU商家编码
	ItemBarcode        any // 条形码
	ItemCostPrice      any // 成本价
	ItemUnitPrice      any // 商品价格
	ItemMarketPrice    any // 市场价
	ItemUnitPoints     any // 积分价格
	ItemQuantity       any // 商品库存
	ItemQuantityFrozen any // 商品冻结库存
	ItemWarnQuantity   any // 库存预警值
	ItemSpec           any // 商品规格序列化(JSON)
	SpecItemIds        any // 商品规格值编号
	ItemEnable         any // 是否启用
	ItemIsChange       any // 被改动
	ItemWeight         any // 商品重量:KG
	ItemVolume         any // 商品体积:立方米
	ItemFxCommission   any // 微小店分销佣金
	ItemRebate         any // 返利额度
	ItemSrcId          any // 供应商SKU编号
	CategoryId         any // 商品分类
	CourseCategoryId   any // 课程分类
	StoreId            any // 所属店铺
	Version            any // 版本
}
