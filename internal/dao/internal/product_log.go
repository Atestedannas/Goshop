// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductLogDao is the data access object for the table product_log.
type ProductLogDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  ProductLogColumns  // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// ProductLogColumns defines and stores column names for the table product_log.
type ProductLogColumns struct {
	LogId             string // 日志编号
	ProductId         string // 产品编号
	ProductStateId    string // 商品状态
	ProductStatePreId string // 商品状态-前
	ProductRemark     string // 操作备注
	OperateUserId     string // 操作人
	CreateTime        string // 编辑时间
}

// productLogColumns holds the columns for the table product_log.
var productLogColumns = ProductLogColumns{
	LogId:             "log_id",
	ProductId:         "product_id",
	ProductStateId:    "product_state_id",
	ProductStatePreId: "product_state_pre_id",
	ProductRemark:     "product_remark",
	OperateUserId:     "operate_user_id",
	CreateTime:        "create_time",
}

// NewProductLogDao creates and returns a new DAO object for table data access.
func NewProductLogDao(handlers ...gdb.ModelHandler) *ProductLogDao {
	return &ProductLogDao{
		group:    "default",
		table:    "product_log",
		columns:  productLogColumns,
		handlers: handlers,
	}
}

// DB ...
func (dao *ProductLogDao) DB() gdb.DB                 { return g.DB(dao.group) }
func (dao *ProductLogDao) Table() string              { return dao.table }
func (dao *ProductLogDao) Columns() ProductLogColumns { return dao.columns }
func (dao *ProductLogDao) Group() string              { return dao.group }

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductLogDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductLogDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
