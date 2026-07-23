// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductItem is the golang structure for table product_item.
type ProductItem struct {
	ItemId             uint64  `json:"itemId"             orm:"item_id"              `  // 商品编号-SKU编号
	ItemName           string  `json:"itemName"           orm:"item_name"            `  // 副标题(DOT):SKU名称
	ItemIndex          string  `json:"itemIndex"          orm:"item_index"           `  // 索引(DOT)
	ProductId          uint64  `json:"productId"          orm:"product_id"           `  // 产品编号
	ColorId            int64   `json:"colorId"            orm:"color_id"             `  // 颜色SKU，规格值
	ItemIsDefault      bool    `json:"itemIsDefault"      orm:"item_is_default"      `  // 是否为默认展示的商品，必须为item_enable
	ItemNumber         string  `json:"itemNumber"         orm:"item_number"          `  // SKU商家编码
	ItemBarcode        string  `json:"itemBarcode"        orm:"item_barcode"         `  // 条形码
	ItemCostPrice      float64 `json:"itemCostPrice"      orm:"item_cost_price"      `  // 成本价
	ItemUnitPrice      float64 `json:"itemUnitPrice"      orm:"item_unit_price"      `  // 商品价格
	ItemMarketPrice    float64 `json:"itemMarketPrice"    orm:"item_market_price"    `  // 市场价
	ItemUnitPoints     float64 `json:"itemUnitPoints"     orm:"item_unit_points"     `  // 积分价格
	ItemQuantity       uint    `json:"itemQuantity"       orm:"item_quantity"        `  // 商品库存
	ItemQuantityFrozen uint    `json:"itemQuantityFrozen" orm:"item_quantity_frozen"  ` // 商品冻结库存
	ItemWarnQuantity   uint    `json:"itemWarnQuantity"   orm:"item_warn_quantity"   `  // 库存预警值
	ItemSpec           string  `json:"itemSpec"           orm:"item_spec"            `  // 商品规格序列化(JSON)
	SpecItemIds        string  `json:"specItemIds"        orm:"spec_item_ids"        `  // 商品规格值编号
	ItemEnable         uint    `json:"itemEnable"         orm:"item_enable"          `  // 是否启用(LIST):1001-正常;1002-下架仓库中;1000-违规禁售
	ItemIsChange       bool    `json:"itemIsChange"       orm:"item_is_change"       `  // 被改动(BOOL):0-未改动;1-已改动分销使用
	ItemWeight         float64 `json:"itemWeight"         orm:"item_weight"          `  // 商品重量:KG
	ItemVolume         float64 `json:"itemVolume"         orm:"item_volume"          `  // 商品体积:立方米
	ItemFxCommission   float64 `json:"itemFxCommission"   orm:"item_fx_commission"   `  // 微小店分销佣金
	ItemRebate         float64 `json:"itemRebate"         orm:"item_rebate"          `  // 返利额度
	ItemSrcId          int64   `json:"itemSrcId"          orm:"item_src_id"          `  // 供应商SKU编号
	CategoryId         uint    `json:"categoryId"         orm:"category_id"          `  // 商品分类
	CourseCategoryId   uint    `json:"courseCategoryId"   orm:"course_category_id"   `  // 课程分类
	StoreId            uint    `json:"storeId"            orm:"store_id"             `  // 所属店铺
	Version            uint    `json:"version"            orm:"version"              `  // 版本
}
