// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnReasonDao is the data access object for the table order_return_reason.
type OrderReturnReasonDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  OrderReturnReasonColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// OrderReturnReasonColumns defines and stores column names for the table order_return_reason.
type OrderReturnReasonColumns struct {
	ReturnReasonId   string // 售后编号
	ReturnReasonName string // 售后理由
	ReturnReasonSort string // 售后排序
}

// orderReturnReasonColumns holds the columns for the table order_return_reason.
var orderReturnReasonColumns = OrderReturnReasonColumns{
	ReturnReasonId:   "return_reason_id",
	ReturnReasonName: "return_reason_name",
	ReturnReasonSort: "return_reason_sort",
}

// NewOrderReturnReasonDao creates and returns a new DAO object for table data access.
func NewOrderReturnReasonDao(handlers ...gdb.ModelHandler) *OrderReturnReasonDao {
	return &OrderReturnReasonDao{
		group:    "default",
		table:    "order_return_reason",
		columns:  orderReturnReasonColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderReturnReasonDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderReturnReasonDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderReturnReasonDao) Columns() OrderReturnReasonColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderReturnReasonDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderReturnReasonDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderReturnReasonDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
