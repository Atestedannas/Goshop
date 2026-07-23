// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductAssistDao is the data access object for the table product_assist.
type ProductAssistDao struct {
	table    string               // table is the underlying table name of the DAO.
	group    string               // group is the database configuration group name of the current DAO.
	columns  ProductAssistColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler   // handlers for customized model modification.
}

// ProductAssistColumns defines and stores column names for the table product_assist.
type ProductAssistColumns struct {
	AssistId       string // 辅助属性编号
	AssistName     string // 辅助属性名称
	TypeId         string // 所属类型编号
	CategoryId     string // 分类编号
	AssistItem     string // 辅助属性选项(DOT)
	AssistFormat   string // 显示类型
	AssistIsSearch string // 是否被搜索
	AssistSort     string // 辅助属性排序
}

// productAssistColumns holds the columns for the table product_assist.
var productAssistColumns = ProductAssistColumns{
	AssistId:       "assist_id",
	AssistName:     "assist_name",
	TypeId:         "type_id",
	CategoryId:     "category_id",
	AssistItem:     "assist_item",
	AssistFormat:   "assist_format",
	AssistIsSearch: "assist_is_search",
	AssistSort:     "assist_sort",
}

// NewProductAssistDao creates and returns a new DAO object for table data access.
func NewProductAssistDao(handlers ...gdb.ModelHandler) *ProductAssistDao {
	return &ProductAssistDao{
		group:    "default",
		table:    "product_assist",
		columns:  productAssistColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *ProductAssistDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *ProductAssistDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *ProductAssistDao) Columns() ProductAssistColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *ProductAssistDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductAssistDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductAssistDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
