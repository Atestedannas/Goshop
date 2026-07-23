// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserLoginHistoryDao is the data access object for the table user_login_history.
type UserLoginHistoryDao struct {
	table    string                  // table is the underlying table name of the DAO.
	group    string                  // group is the database configuration group name of the current DAO.
	columns  UserLoginHistoryColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler      // handlers for customized model modification.
}

// UserLoginHistoryColumns defines and stores column names for the table user_login_history.
type UserLoginHistoryColumns struct {
	UserLoginHistoryId string // 日志编号
	UserId             string // 用户编号
	UserAccount        string // 用户账号
	UserLoginIp        string // 登录IP
	UserLoginTime      string // 登录时间
	UserLoginState     string // 登录状态(BOOL):0-登录失败;1-登录成功
}

// userLoginHistoryColumns holds the columns for the table user_login_history.
var userLoginHistoryColumns = UserLoginHistoryColumns{
	UserLoginHistoryId: "user_login_history_id",
	UserId:             "user_id",
	UserAccount:        "user_account",
	UserLoginIp:        "user_login_ip",
	UserLoginTime:      "user_login_time",
	UserLoginState:     "user_login_state",
}

// NewUserLoginHistoryDao creates and returns a new DAO object for table data access.
func NewUserLoginHistoryDao(handlers ...gdb.ModelHandler) *UserLoginHistoryDao {
	return &UserLoginHistoryDao{
		group:    "default",
		table:    "user_login_history",
		columns:  userLoginHistoryColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserLoginHistoryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserLoginHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserLoginHistoryDao) Columns() UserLoginHistoryColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserLoginHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserLoginHistoryDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserLoginHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
