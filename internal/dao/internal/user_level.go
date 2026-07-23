// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserLevelDao is the data access object for the table user_level.
type UserLevelDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserLevelColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserLevelColumns defines and stores column names for the table user_level.
type UserLevelColumns struct {
	UserLevelId        string // 等级编号
	UserLevelName      string // 等级名称
	UserLevelExp       string // 升级经验值
	UserLevelSpend     string // 累计消费
	UserLevelLogo      string // 等级图标
	UserLevelRate      string // 折扣率百分比
	UserLevelTime      string // 修改时间
	UserLevelIsBuildin string // 系统内置: 0-否 1-是
}

// userLevelColumns holds the columns for the table user_level.
var userLevelColumns = UserLevelColumns{
	UserLevelId:        "user_level_id",
	UserLevelName:      "user_level_name",
	UserLevelExp:       "user_level_exp",
	UserLevelSpend:     "user_level_spend",
	UserLevelLogo:      "user_level_logo",
	UserLevelRate:      "user_level_rate",
	UserLevelTime:      "user_level_time",
	UserLevelIsBuildin: "user_level_is_buildin",
}

// NewUserLevelDao creates and returns a new DAO object for table data access.
func NewUserLevelDao(handlers ...gdb.ModelHandler) *UserLevelDao {
	return &UserLevelDao{
		group:    "default",
		table:    "user_level",
		columns:  userLevelColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserLevelDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserLevelDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserLevelDao) Columns() UserLevelColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserLevelDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserLevelDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserLevelDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
