// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductItemSeqDao is the data access object for the table product_item_seq.
type ProductItemSeqDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  ProductItemSeqColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// ProductItemSeqColumns defines and stores column names for the table product_item_seq.
type ProductItemSeqColumns struct {
	ProductItemSeqId  string // 编号
	ProductItemSeqVal string // 编号值
	ItemId            string // 商品编号
	ProductId         string // 产品编号
}

// productItemSeqColumns holds the columns for the table product_item_seq.
var productItemSeqColumns = ProductItemSeqColumns{
	ProductItemSeqId:  "product_item_seq_id",
	ProductItemSeqVal: "product_item_seq_val",
	ItemId:            "item_id",
	ProductId:         "product_id",
}

// NewProductItemSeqDao creates and returns a new DAO object for table data access.
func NewProductItemSeqDao(handlers ...gdb.ModelHandler) *ProductItemSeqDao {
	return &ProductItemSeqDao{
		group:    "default",
		table:    "product_item_seq",
		columns:  productItemSeqColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductItemSeqDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductItemSeqDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductItemSeqDao) Columns() ProductItemSeqColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductItemSeqDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductItemSeqDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *ProductItemSeqDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
