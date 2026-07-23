// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserPayDao is the data access object for the table user_pay.
type UserPayDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserPayColumns     // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserPayColumns defines and stores column names for the table user_pay.
type UserPayColumns struct {
	UserId        string // 用户编号
	UserPayPasswd string // 支付确认密码
	UserPaySalt   string // salt
}

// userPayColumns holds the columns for the table user_pay.
var userPayColumns = UserPayColumns{
	UserId:        "user_id",
	UserPayPasswd: "user_pay_passwd",
	UserPaySalt:   "user_pay_salt",
}

// NewUserPayDao creates and returns a new DAO object for table data access.
func NewUserPayDao(handlers ...gdb.ModelHandler) *UserPayDao {
	return &UserPayDao{
		group:    "default",
		table:    "user_pay",
		columns:  userPayColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserPayDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserPayDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserPayDao) Columns() UserPayColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserPayDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserPayDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserPayDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
