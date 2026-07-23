// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecItemDao is the data access object for the table product_spec_item.
type ProductSpecItemDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  ProductSpecItemColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// ProductSpecItemColumns defines and stores column names for the table product_spec_item.
type ProductSpecItemColumns struct {
	SpecItemId     string // 规格值编号
	StoreId        string // 店铺编号
	CategoryId     string // 商品分类编号
	SpecId         string // 规格编号
	SpecItemName   string // 规格值名称
	SpecItemSort   string // 排序
	SpecItemEnable string // 是否启用
}

// productSpecItemColumns holds the columns for the table product_spec_item.
var productSpecItemColumns = ProductSpecItemColumns{
	SpecItemId:     "spec_item_id",
	StoreId:        "store_id",
	CategoryId:     "category_id",
	SpecId:         "spec_id",
	SpecItemName:   "spec_item_name",
	SpecItemSort:   "spec_item_sort",
	SpecItemEnable: "spec_item_enable",
}

// NewProductSpecItemDao creates and returns a new DAO object for table data access.
func NewProductSpecItemDao(handlers ...gdb.ModelHandler) *ProductSpecItemDao {
	return &ProductSpecItemDao{
		group:    "default",
		table:    "product_spec_item",
		columns:  productSpecItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductSpecItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductSpecItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductSpecItemDao) Columns() ProductSpecItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductSpecItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductSpecItemDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductSpecItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
