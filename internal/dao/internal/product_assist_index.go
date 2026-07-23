// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductAssistIndexDao is the data access object for the table product_assist_index.
type ProductAssistIndexDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  ProductAssistIndexColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// ProductAssistIndexColumns defines and stores column names for the table product_assist_index.
type ProductAssistIndexColumns struct {
	ProductAssistIndexId string // product_id-assist_id
	ProductId            string // 商品公共表编号
	AssistId             string // 属性编号
	AssistItemId         string // 属性值(DOT)
}

// productAssistIndexColumns holds the columns for the table product_assist_index.
var productAssistIndexColumns = ProductAssistIndexColumns{
	ProductAssistIndexId: "product_assist_index_id",
	ProductId:            "product_id",
	AssistId:             "assist_id",
	AssistItemId:         "assist_item_id",
}

// NewProductAssistIndexDao creates and returns a new DAO object for table data access.
func NewProductAssistIndexDao(handlers ...gdb.ModelHandler) *ProductAssistIndexDao {
	return &ProductAssistIndexDao{
		group:    "default",
		table:    "product_assist_index",
		columns:  productAssistIndexColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductAssistIndexDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductAssistIndexDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductAssistIndexDao) Columns() ProductAssistIndexColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductAssistIndexDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductAssistIndexDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductAssistIndexDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
