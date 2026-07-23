// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserTagGroupDao is the data access object for the table user_tag_group.
type UserTagGroupDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  UserTagGroupColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// UserTagGroupColumns defines and stores column names for the table user_tag_group.
type UserTagGroupColumns struct {
	TagGroupId      string // 分组编号
	TagGroupName    string // 分组名称
	TagGroupSort    string // 分组排序:从小到大
	TagGroupEnable  string // 是否有效(BOOL):0-禁用;1-启用
	TagGroupBuildin string // 系统内置(BOOL):1-是;0-否
	UpdateTime      string // 更新时间
	CreateTime      string // 添加时间
}

// userTagGroupColumns holds the columns for the table user_tag_group.
var userTagGroupColumns = UserTagGroupColumns{
	TagGroupId:      "tag_group_id",
	TagGroupName:    "tag_group_name",
	TagGroupSort:    "tag_group_sort",
	TagGroupEnable:  "tag_group_enable",
	TagGroupBuildin: "tag_group_buildin",
	UpdateTime:      "update_time",
	CreateTime:      "create_time",
}

// NewUserTagGroupDao creates and returns a new DAO object for table data access.
func NewUserTagGroupDao(handlers ...gdb.ModelHandler) *UserTagGroupDao {
	return &UserTagGroupDao{
		group:    "default",
		table:    "user_tag_group",
		columns:  userTagGroupColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserTagGroupDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserTagGroupDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserTagGroupDao) Columns() UserTagGroupColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserTagGroupDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserTagGroupDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserTagGroupDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
