// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductImageDao is the data access object for the table product_image.
type ProductImageDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  ProductImageColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// ProductImageColumns defines and stores column names for the table product_image.
type ProductImageColumns struct {
	ProductImageId   string // 商品图片编号
	ProductId        string // 产品编号
	StoreId          string // 店铺编号
	ColorId          string // 颜色规格Id
	ColorName        string // 规格值
	ItemImageDefault string // 商品主图
	ItemImageOther   string // 副图(DOT)
	ItemVideo        string // 视频地址
}

// productImageColumns holds the columns for the table product_image.
var productImageColumns = ProductImageColumns{
	ProductImageId:   "product_image_id",
	ProductId:        "product_id",
	StoreId:          "store_id",
	ColorId:          "color_id",
	ColorName:        "color_name",
	ItemImageDefault: "item_image_default",
	ItemImageOther:   "item_image_other",
	ItemVideo:        "item_video",
}

// NewProductImageDao creates and returns a new DAO object for table data access.
func NewProductImageDao(handlers ...gdb.ModelHandler) *ProductImageDao {
	return &ProductImageDao{
		group:    "default",
		table:    "product_image",
		columns:  productImageColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductImageDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductImageDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductImageDao) Columns() ProductImageColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductImageDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductImageDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *ProductImageDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
