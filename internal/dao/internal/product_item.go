// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductItemDao is the data access object for the table product_item.
type ProductItemDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductItemColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductItemColumns defines and stores column names for the table product_item.
type ProductItemColumns struct {
	ItemId             string // 商品编号-SKU编号
	ItemName           string // 副标题(DOT):SKU名称
	ItemIndex          string // 索引(DOT)
	ProductId          string // 产品编号
	ColorId            string // 颜色SKU，规格值
	ItemIsDefault      string // 是否为默认展示的商品
	ItemNumber         string // SKU商家编码
	ItemBarcode        string // 条形码
	ItemCostPrice      string // 成本价
	ItemUnitPrice      string // 商品价格
	ItemMarketPrice    string // 市场价
	ItemUnitPoints     string // 积分价格
	ItemQuantity       string // 商品库存
	ItemQuantityFrozen string // 商品冻结库存
	ItemWarnQuantity   string // 库存预警值
	ItemSpec           string // 商品规格序列化(JSON)
	SpecItemIds        string // 商品规格值编号
	ItemEnable         string // 是否启用
	ItemIsChange       string // 被改动
	ItemWeight         string // 商品重量:KG
	ItemVolume         string // 商品体积:立方米
	ItemFxCommission   string // 微小店分销佣金
	ItemRebate         string // 返利额度
	ItemSrcId          string // 供应商SKU编号
	CategoryId         string // 商品分类
	CourseCategoryId   string // 课程分类
	StoreId            string // 所属店铺
	Version            string // 版本
}

// productItemColumns holds the columns for the table product_item.
var productItemColumns = ProductItemColumns{
	ItemId:             "item_id",
	ItemName:           "item_name",
	ItemIndex:          "item_index",
	ProductId:          "product_id",
	ColorId:            "color_id",
	ItemIsDefault:      "item_is_default",
	ItemNumber:         "item_number",
	ItemBarcode:        "item_barcode",
	ItemCostPrice:      "item_cost_price",
	ItemUnitPrice:      "item_unit_price",
	ItemMarketPrice:    "item_market_price",
	ItemUnitPoints:     "item_unit_points",
	ItemQuantity:       "item_quantity",
	ItemQuantityFrozen: "item_quantity_frozen",
	ItemWarnQuantity:   "item_warn_quantity",
	ItemSpec:           "item_spec",
	SpecItemIds:        "spec_item_ids",
	ItemEnable:         "item_enable",
	ItemIsChange:       "item_is_change",
	ItemWeight:         "item_weight",
	ItemVolume:         "item_volume",
	ItemFxCommission:   "item_fx_commission",
	ItemRebate:         "item_rebate",
	ItemSrcId:          "item_src_id",
	CategoryId:         "category_id",
	CourseCategoryId:   "course_category_id",
	StoreId:            "store_id",
	Version:            "version",
}

// NewProductItemDao creates and returns a new DAO object for table data access.
func NewProductItemDao(handlers ...gdb.ModelHandler) *ProductItemDao {
	return &ProductItemDao{
		group:    "default",
		table:    "product_item",
		columns:  productItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductItemDao) Columns() ProductItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductItemDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
