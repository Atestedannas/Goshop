// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductBrandDao is the data access object for the table product_brand.
type ProductBrandDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  ProductBrandColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// ProductBrandColumns defines and stores column names for the table product_brand.
type ProductBrandColumns struct {
	BrandId        string // 品牌编号
	BrandName      string // 品牌名称
	BrandCode      string // 品牌拼音
	BrandInitial   string // 首字母
	BrandDesc      string // 品牌描述
	CategoryId     string // 所属分类
	BrandShowType  string // 展示方式
	BrandImage     string // 品牌LOGO
	BrandRecommend string // 是否推荐
	BrandEnable    string // 是否启用
	StoreId        string // 店铺编号
	BrandApply     string // 品牌申请
	BrandBg        string // 背景图
	BrandSort      string // 排序
}

// productBrandColumns holds the columns for the table product_brand.
var productBrandColumns = ProductBrandColumns{
	BrandId:        "brand_id",
	BrandName:      "brand_name",
	BrandCode:      "brand_code",
	BrandInitial:   "brand_initial",
	BrandDesc:      "brand_desc",
	CategoryId:     "category_id",
	BrandShowType:  "brand_show_type",
	BrandImage:     "brand_image",
	BrandRecommend: "brand_recommend",
	BrandEnable:    "brand_enable",
	StoreId:        "store_id",
	BrandApply:     "brand_apply",
	BrandBg:        "brand_bg",
	BrandSort:      "brand_sort",
}

// NewProductBrandDao creates and returns a new DAO object for table data access.
func NewProductBrandDao(handlers ...gdb.ModelHandler) *ProductBrandDao {
	return &ProductBrandDao{
		group:    "default",
		table:    "product_brand",
		columns:  productBrandColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductBrandDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductBrandDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductBrandDao) Columns() ProductBrandColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductBrandDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *ProductBrandDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductBrandDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
