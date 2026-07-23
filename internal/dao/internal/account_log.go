// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// AccountLogDao is the data access object for the table account_log.
type AccountLogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  AccountLogColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// AccountLogColumns defines and stores column names for the table account_log.
type AccountLogColumns struct {
	LogId        string // 流水ID
	UserId       string // 用户ID
	Type         string // 类型：1充值 2消费 3退款 4提现
	Amount       string // 金额
	BalanceAfter string // 操作后余额
	Remark       string // 备注
	CreatedAt    string // 创建时间
}

// accountLogColumns holds the columns for the table account_log.
var accountLogColumns = AccountLogColumns{
	LogId:        "log_id",
	UserId:       "user_id",
	Type:         "type",
	Amount:       "amount",
	BalanceAfter: "balance_after",
	Remark:       "remark",
	CreatedAt:    "created_at",
}

// NewAccountLogDao creates and returns a new DAO object for table data access.
func NewAccountLogDao(handlers ...gdb.ModelHandler) *AccountLogDao {
	return &AccountLogDao{
		group:    "default",
		table:    "account_log",
		columns:  accountLogColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *AccountLogDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *AccountLogDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *AccountLogDao) Columns() AccountLogColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *AccountLogDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *AccountLogDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *AccountLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
