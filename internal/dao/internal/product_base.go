// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductBaseDao is the data access object for the table product_base.
type ProductBaseDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductBaseColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductBaseColumns defines and stores column names for the table product_base.
type ProductBaseColumns struct {
	ProductId     string // 商品编号
	ProductName   string // 商品名称
	CategoryId    string // 分类编号
	Price         string // 售价
	Stock         string // 库存
	ProductStatus string // 状态(0下架1上架)
	CreatedTime   string // 创建时间
	UpdatedTime   string // 修改时间
}

// productBaseColumns holds the columns for the table product_base.
var productBaseColumns = ProductBaseColumns{
	ProductId:     "product_id",
	ProductName:   "product_name",
	CategoryId:    "category_id",
	Price:         "price",
	Stock:         "stock",
	ProductStatus: "product_status",
	CreatedTime:   "created_time",
	UpdatedTime:   "updated_time",
}

// NewProductBaseDao creates and returns a new DAO object for table data access.
func NewProductBaseDao(handlers ...gdb.ModelHandler) *ProductBaseDao {
	return &ProductBaseDao{
		group:    "default",
		table:    "product_base",
		columns:  productBaseColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductBaseDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductBaseDao) Columns() ProductBaseColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductBaseDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
