// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductSpecDao is the data access object for the table product_spec.
type ProductSpecDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductSpecColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductSpecColumns defines and stores column names for the table product_spec.
type ProductSpecColumns struct {
	SpecId      string // 规格编号
	SpecName    string // 规格名称
	SpecRemark  string // 规格注释
	SpecFormat  string // 显示类型
	SpecSort    string // 排序
	CategoryId  string // 分类编号
	SpecBuildin string // 系统内置
}

// productSpecColumns holds the columns for the table product_spec.
var productSpecColumns = ProductSpecColumns{
	SpecId:      "spec_id",
	SpecName:    "spec_name",
	SpecRemark:  "spec_remark",
	SpecFormat:  "spec_format",
	SpecSort:    "spec_sort",
	CategoryId:  "category_id",
	SpecBuildin: "spec_buildin",
}

// NewProductSpecDao creates and returns a new DAO object for table data access.
func NewProductSpecDao(handlers ...gdb.ModelHandler) *ProductSpecDao {
	return &ProductSpecDao{
		group:    "default",
		table:    "product_spec",
		columns:  productSpecColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductSpecDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductSpecDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductSpecDao) Columns() ProductSpecColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductSpecDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductSpecDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductSpecDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
