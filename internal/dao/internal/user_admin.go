// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserAdminDao is the data access object for the table user_admin.
type UserAdminDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserAdminColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserAdminColumns defines and stores column names for the table user_admin.
type UserAdminColumns struct {
	UserId           string // 用户编号
	UserRoleId       string // 角色ID
	UserAdminCtime   string // 创建时间
	UserAdminUtime   string // 更新时间
	UserIsSuperadmin string // 是否超管: 0-否 1-是
	RoleId           string // 角色编号
	ChainId          string // 所属门店
	StoreId          string // 店铺编号
}

// userAdminColumns holds the columns for the table user_admin.
var userAdminColumns = UserAdminColumns{
	UserId:           "user_id",
	UserRoleId:       "user_role_id",
	UserAdminCtime:   "user_admin_ctime",
	UserAdminUtime:   "user_admin_utime",
	UserIsSuperadmin: "user_is_superadmin",
	RoleId:           "role_id",
	ChainId:          "chain_id",
	StoreId:          "store_id",
}

// NewUserAdminDao creates and returns a new DAO object for table data access.
func NewUserAdminDao(handlers ...gdb.ModelHandler) *UserAdminDao {
	return &UserAdminDao{
		group:    "default",
		table:    "user_admin",
		columns:  userAdminColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserAdminDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserAdminDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserAdminDao) Columns() UserAdminColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserAdminDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserAdminDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserAdminDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
