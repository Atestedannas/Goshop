// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserBindConnectDao is the data access object for the table user_bind_connect.
type UserBindConnectDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  UserBindConnectColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// UserBindConnectColumns defines and stores column names for the table user_bind_connect.
type UserBindConnectColumns struct {
	BindId       string // 绑定标记
	BindType     string // 绑定类型(ENUM):1-mobile;2-email;13-weixin公众号
	UserId       string // 用户编号
	BindTime     string // 绑定时间
	BindNickname string // 用户名称
	BindIcon     string // 用户图标
	BindOpenid   string // 访问编号
	BindUnionid  string // unionid
	BindActive   string // 是否激活(BOOL)
}

// userBindConnectColumns holds the columns for the table user_bind_connect.
var userBindConnectColumns = UserBindConnectColumns{
	BindId:       "bind_id",
	BindType:     "bind_type",
	UserId:       "user_id",
	BindTime:     "bind_time",
	BindNickname: "bind_nickname",
	BindIcon:     "bind_icon",
	BindOpenid:   "bind_openid",
	BindUnionid:  "bind_unionid",
	BindActive:   "bind_active",
}

// NewUserBindConnectDao creates and returns a new DAO object for table data access.
func NewUserBindConnectDao(handlers ...gdb.ModelHandler) *UserBindConnectDao {
	return &UserBindConnectDao{
		group:    "default",
		table:    "user_bind_connect",
		columns:  userBindConnectColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserBindConnectDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserBindConnectDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserBindConnectDao) Columns() UserBindConnectColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserBindConnectDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserBindConnectDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserBindConnectDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
