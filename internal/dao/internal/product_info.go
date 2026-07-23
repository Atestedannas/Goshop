// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductInfoDao is the data access object for the table product_info.
type ProductInfoDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductInfoColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductInfoColumns defines and stores column names for the table product_info.
type ProductInfoColumns struct {
	ProductId              string // 产品编号
	ProductAssist          string // 属性(JSON)
	ProductSpec            string // 规格(JSON)
	ProductUniqid          string // 商品SKU(JSON)
	ProductDetail          string // 商品描述
	ProductMetaTitle       string // Meta Tag 标题
	ProductMetaDescription string // Meta Tag 描述
	ProductMetaKeyword     string // Meta Tag 关键字
	SpecIds                string // 规格类别编号
}

// productInfoColumns holds the columns for the table product_info.
var productInfoColumns = ProductInfoColumns{
	ProductId:              "product_id",
	ProductAssist:          "product_assist",
	ProductSpec:            "product_spec",
	ProductUniqid:          "product_uniqid",
	ProductDetail:          "product_detail",
	ProductMetaTitle:       "product_meta_title",
	ProductMetaDescription: "product_meta_description",
	ProductMetaKeyword:     "product_meta_keyword",
	SpecIds:                "spec_ids",
}

// NewProductInfoDao creates and returns a new DAO object for table data access.
func NewProductInfoDao(handlers ...gdb.ModelHandler) *ProductInfoDao {
	return &ProductInfoDao{
		group:    "default",
		table:    "product_info",
		columns:  productInfoColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductInfoDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductInfoDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductInfoDao) Columns() ProductInfoColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductInfoDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductInfoDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
