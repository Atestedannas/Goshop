// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductAssistItemDao is the data access object for the table product_assist_item.
type ProductAssistItemDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  ProductAssistItemColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// ProductAssistItemColumns defines and stores column names for the table product_assist_item.
type ProductAssistItemColumns struct {
	AssistItemId   string // 选项编号
	AssistItemName string // 选项名称
	AssistId       string // 属性编号
	AssistItemSort string // 选项排序
}

// productAssistItemColumns holds the columns for the table product_assist_item.
var productAssistItemColumns = ProductAssistItemColumns{
	AssistItemId:   "assist_item_id",
	AssistItemName: "assist_item_name",
	AssistId:       "assist_id",
	AssistItemSort: "assist_item_sort",
}

// NewProductAssistItemDao creates and returns a new DAO object for table data access.
func NewProductAssistItemDao(handlers ...gdb.ModelHandler) *ProductAssistItemDao {
	return &ProductAssistItemDao{
		group:    "default",
		table:    "product_assist_item",
		columns:  productAssistItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductAssistItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductAssistItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductAssistItemDao) Columns() ProductAssistItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductAssistItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductAssistItemDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductAssistItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
