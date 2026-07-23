// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserTagBaseDao is the data access object for the table user_tag_base.
type UserTagBaseDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserTagBaseColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserTagBaseColumns defines and stores column names for the table user_tag_base.
type UserTagBaseColumns struct {
	TagId      string // 标签编码
	TagTitle   string // 标签标题
	TagGroupId string // 所属分类
	TagSort    string // 配置排序:从小到大
	TagEnable  string // 是否启用(BOOL):0-禁用;1-启用
	TagBuildin string // 系统内置(BOOL):1-是;0-否
}

// userTagBaseColumns holds the columns for the table user_tag_base.
var userTagBaseColumns = UserTagBaseColumns{
	TagId:      "tag_id",
	TagTitle:   "tag_title",
	TagGroupId: "tag_group_id",
	TagSort:    "tag_sort",
	TagEnable:  "tag_enable",
	TagBuildin: "tag_buildin",
}

// NewUserTagBaseDao creates and returns a new DAO object for table data access.
func NewUserTagBaseDao(handlers ...gdb.ModelHandler) *UserTagBaseDao {
	return &UserTagBaseDao{
		group:    "default",
		table:    "user_tag_base",
		columns:  userTagBaseColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserTagBaseDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserTagBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserTagBaseDao) Columns() UserTagBaseColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserTagBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserTagBaseDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserTagBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
