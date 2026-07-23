// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserFavoritesItemDao is the data access object for the table user_favorites_item.
type UserFavoritesItemDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  UserFavoritesItemColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// UserFavoritesItemColumns defines and stores column names for the table user_favorites_item.
type UserFavoritesItemColumns struct {
	FavoritesItemId   string // 收藏编号
	UserId            string // 用户编号
	ItemId            string // 商品编号
	FavoritesItemTime string // 收藏时间
}

// userFavoritesItemColumns holds the columns for the table user_favorites_item.
var userFavoritesItemColumns = UserFavoritesItemColumns{
	FavoritesItemId:   "favorites_item_id",
	UserId:            "user_id",
	ItemId:            "item_id",
	FavoritesItemTime: "favorites_item_time",
}

// NewUserFavoritesItemDao creates and returns a new DAO object for table data access.
func NewUserFavoritesItemDao(handlers ...gdb.ModelHandler) *UserFavoritesItemDao {
	return &UserFavoritesItemDao{
		group:    "default",
		table:    "user_favorites_item",
		columns:  userFavoritesItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserFavoritesItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserFavoritesItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserFavoritesItemDao) Columns() UserFavoritesItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserFavoritesItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserFavoritesItemDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserFavoritesItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
