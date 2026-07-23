// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserLoginDao is the data access object for the table user_login.
type UserLoginDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserLoginColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserLoginColumns defines and stores column names for the table user_login.
type UserLoginColumns struct {
	UserId            string // 用户编号
	UserActiveTime    string // 激活时间
	UserRegIp         string // 注册IP
	UserRegDate       string // 注册日期
	UserRegTime       string // 注册时间
	UserCountLogin    string // 登录次数
	UserLastloginIp   string // 上次登录IP
	UserLastloginTime string // 上次登录时间
	UserClientid      string // APPCID(DOT)
}

// userLoginColumns holds the columns for the table user_login.
var userLoginColumns = UserLoginColumns{
	UserId:            "user_id",
	UserActiveTime:    "user_active_time",
	UserRegIp:         "user_reg_ip",
	UserRegDate:       "user_reg_date",
	UserRegTime:       "user_reg_time",
	UserCountLogin:    "user_count_login",
	UserLastloginIp:   "user_lastlogin_ip",
	UserLastloginTime: "user_lastlogin_time",
	UserClientid:      "user_clientid",
}

// NewUserLoginDao creates and returns a new DAO object for table data access.
func NewUserLoginDao(handlers ...gdb.ModelHandler) *UserLoginDao {
	return &UserLoginDao{
		group:    "default",
		table:    "user_login",
		columns:  userLoginColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserLoginDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserLoginDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserLoginDao) Columns() UserLoginColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserLoginDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserLoginDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserLoginDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
