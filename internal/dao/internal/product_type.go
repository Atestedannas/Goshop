// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductTypeDao is the data access object for the table product_type.
type ProductTypeDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductTypeColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductTypeColumns defines and stores column names for the table product_type.
type ProductTypeColumns struct {
	TypeId      string // 编号
	TypeName    string // 类型名称
	TypeRemark  string // 备注
	CategoryId  string // 分类编号
	SpecIds     string // 规格编号(DOT)
	BrandIds    string // 品牌编号(DOT)
	AssistIds   string // 辅助属性(DOT)
	TypeIsDraft string // 是否草稿
	TypeBuildin string // 系统内置
}

// productTypeColumns holds the columns for the table product_type.
var productTypeColumns = ProductTypeColumns{
	TypeId:      "type_id",
	TypeName:    "type_name",
	TypeRemark:  "type_remark",
	CategoryId:  "category_id",
	SpecIds:     "spec_ids",
	BrandIds:    "brand_ids",
	AssistIds:   "assist_ids",
	TypeIsDraft: "type_is_draft",
	TypeBuildin: "type_buildin",
}

// NewProductTypeDao creates and returns a new DAO object for table data access.
func NewProductTypeDao(handlers ...gdb.ModelHandler) *ProductTypeDao {
	return &ProductTypeDao{
		group:    "default",
		table:    "product_type",
		columns:  productTypeColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductTypeDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductTypeDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductTypeDao) Columns() ProductTypeColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductTypeDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductTypeDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductTypeDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
