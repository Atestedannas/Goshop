// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserVoucherNumDao is the data access object for the table user_voucher_num.
type UserVoucherNumDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  UserVoucherNumColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// UserVoucherNumColumns defines and stores column names for the table user_voucher_num.
type UserVoucherNumColumns struct {
	UvnId      string // 领取编号
	ActivityId string // 活动编号
	UserId     string // 所属用户
	UvnNum     string // 领取数量
	Version    string // 乐观锁
}

// userVoucherNumColumns holds the columns for the table user_voucher_num.
var userVoucherNumColumns = UserVoucherNumColumns{
	UvnId:      "uvn_id",
	ActivityId: "activity_id",
	UserId:     "user_id",
	UvnNum:     "uvn_num",
	Version:    "version",
}

// NewUserVoucherNumDao creates and returns a new DAO object for table data access.
func NewUserVoucherNumDao(handlers ...gdb.ModelHandler) *UserVoucherNumDao {
	return &UserVoucherNumDao{
		group:    "default",
		table:    "user_voucher_num",
		columns:  userVoucherNumColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserVoucherNumDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserVoucherNumDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserVoucherNumDao) Columns() UserVoucherNumColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserVoucherNumDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserVoucherNumDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserVoucherNumDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
