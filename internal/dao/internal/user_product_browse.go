// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserProductBrowseDao is the data access object for the table user_product_browse.
type UserProductBrowseDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  UserProductBrowseColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// UserProductBrowseColumns defines and stores column names for the table user_product_browse.
type UserProductBrowseColumns struct {
	ProductBrowseId string // 浏览编号
	ItemId          string // 商品编号
	UserId          string // 会员编号
	BrowseDate      string // 浏览日期
	BrowseTime      string // 浏览时间
	CategoryId      string // 商品分类
}

// userProductBrowseColumns holds the columns for the table user_product_browse.
var userProductBrowseColumns = UserProductBrowseColumns{
	ProductBrowseId: "product_browse_id",
	ItemId:          "item_id",
	UserId:          "user_id",
	BrowseDate:      "browse_date",
	BrowseTime:      "browse_time",
	CategoryId:      "category_id",
}

// NewUserProductBrowseDao creates and returns a new DAO object for table data access.
func NewUserProductBrowseDao(handlers ...gdb.ModelHandler) *UserProductBrowseDao {
	return &UserProductBrowseDao{
		group:    "default",
		table:    "user_product_browse",
		columns:  userProductBrowseColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserProductBrowseDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserProductBrowseDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserProductBrowseDao) Columns() UserProductBrowseColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserProductBrowseDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserProductBrowseDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserProductBrowseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
