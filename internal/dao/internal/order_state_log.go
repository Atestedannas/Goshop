// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderStateLogDao is the data access object for the table order_state_log.
type OrderStateLogDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  OrderStateLogColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// OrderStateLogColumns defines and stores column names for the table order_state_log.
type OrderStateLogColumns struct {
	OrderStateLogId  string // 状态编号
	OrderId          string // 订单编号
	OrderStateId     string // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStatePreId  string // 订单状态:2010-待付款;2020-待配货;2030-待发货;2040-已发货;2050-已签收;2060-已完成;2070-已取消;
	OrderStateType   string // 操作类别
	OrderStateTime   string // 操作时间
	UserId           string // 操作用户
	UserAccount      string // 操作账号
	OrderStateNote   string // 操作备注
	OrderStateIsSync string // 是否同步(BOOL):0-否;1-是
}

// orderStateLogColumns holds the columns for the table order_state_log.
var orderStateLogColumns = OrderStateLogColumns{
	OrderStateLogId:  "order_state_log_id",
	OrderId:          "order_id",
	OrderStateId:     "order_state_id",
	OrderStatePreId:  "order_state_pre_id",
	OrderStateType:   "order_state_type",
	OrderStateTime:   "order_state_time",
	UserId:           "user_id",
	UserAccount:      "user_account",
	OrderStateNote:   "order_state_note",
	OrderStateIsSync: "order_state_is_sync",
}

// NewOrderStateLogDao creates and returns a new DAO object for table data access.
func NewOrderStateLogDao(handlers ...gdb.ModelHandler) *OrderStateLogDao {
	return &OrderStateLogDao{
		group:    "default",
		table:    "order_state_log",
		columns:  orderStateLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderStateLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderStateLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderStateLogDao) Columns() OrderStateLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderStateLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderStateLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderStateLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
