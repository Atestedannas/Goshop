// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductTagDao is the data access object for the table product_tag.
type ProductTagDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductTagColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductTagColumns defines and stores column names for the table product_tag.
type ProductTagColumns struct {
	ProductTagId   string // 标签编号
	ProductTagName string // 标签名称
	StoreId        string // 店铺编号
	CreateTime     string // 创建时间
	ProductTagSort string // 排序
}

// productTagColumns holds the columns for the table product_tag.
var productTagColumns = ProductTagColumns{
	ProductTagId:   "product_tag_id",
	ProductTagName: "product_tag_name",
	StoreId:        "store_id",
	CreateTime:     "create_time",
	ProductTagSort: "product_tag_sort",
}

// NewProductTagDao creates and returns a new DAO object for table data access.
func NewProductTagDao(handlers ...gdb.ModelHandler) *ProductTagDao {
	return &ProductTagDao{
		group:    "default",
		table:    "product_tag",
		columns:  productTagColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductTagDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductTagDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductTagDao) Columns() ProductTagColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductTagDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductTagDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductTagDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
