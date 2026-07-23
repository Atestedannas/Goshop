// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductMetaDao is the data access object for the table product_meta.
type ProductMetaDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductMetaColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductMetaColumns defines and stores column names for the table product_meta.
type ProductMetaColumns struct {
	MetaId       string // Meta id
	DataId       string // product_id
	MetaKey      string // 键
	MetaValue    string // 值
	MetaDatatype string // 数据类型
}

// productMetaColumns holds the columns for the table product_meta.
var productMetaColumns = ProductMetaColumns{
	MetaId:       "meta_id",
	DataId:       "data_id",
	MetaKey:      "meta_key",
	MetaValue:    "meta_value",
	MetaDatatype: "meta_datatype",
}

// NewProductMetaDao creates and returns a new DAO object for table data access.
func NewProductMetaDao(handlers ...gdb.ModelHandler) *ProductMetaDao {
	return &ProductMetaDao{
		group:    "default",
		table:    "product_meta",
		columns:  productMetaColumns,
		handlers: handlers,
	}
}

// DB ...
func (dao *ProductMetaDao) DB() gdb.DB                  { return g.DB(dao.group) }
func (dao *ProductMetaDao) Table() string               { return dao.table }
func (dao *ProductMetaDao) Columns() ProductMetaColumns { return dao.columns }
func (dao *ProductMetaDao) Group() string               { return dao.group }

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductMetaDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductMetaDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
