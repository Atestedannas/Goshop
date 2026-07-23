// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserSearchHistoryDao is the data access object for the table user_search_history.
type UserSearchHistoryDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  UserSearchHistoryColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// UserSearchHistoryColumns defines and stores column names for the table user_search_history.
type UserSearchHistoryColumns struct {
	SearchId        string // 唯一标识:md5.userid.keyword
	SearchKeyword   string // 搜索关键词
	SearchCharIndex string // 拼音索引
	SearchNums      string // 搜索次数
	UserId          string // 搜索用户
	SearchTime      string // 搜索时间
	Version         string // 乐观锁
}

// userSearchHistoryColumns holds the columns for the table user_search_history.
var userSearchHistoryColumns = UserSearchHistoryColumns{
	SearchId:        "search_id",
	SearchKeyword:   "search_keyword",
	SearchCharIndex: "search_char_index",
	SearchNums:      "search_nums",
	UserId:          "user_id",
	SearchTime:      "search_time",
	Version:         "version",
}

// NewUserSearchHistoryDao creates and returns a new DAO object for table data access.
func NewUserSearchHistoryDao(handlers ...gdb.ModelHandler) *UserSearchHistoryDao {
	return &UserSearchHistoryDao{
		group:    "default",
		table:    "user_search_history",
		columns:  userSearchHistoryColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserSearchHistoryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserSearchHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserSearchHistoryDao) Columns() UserSearchHistoryColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserSearchHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserSearchHistoryDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserSearchHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
