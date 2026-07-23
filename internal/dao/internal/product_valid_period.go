// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductValidPeriodDao is the data access object for the table product_valid_period.
type ProductValidPeriodDao struct {
	table    string                    // table is the underlying table name of the DAO.
	group    string                    // group is the database configuration group name of the current DAO.
	columns  ProductValidPeriodColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler        // handlers for customized model modification.
}

// ProductValidPeriodColumns defines and stores column names for the table product_valid_period.
type ProductValidPeriodColumns struct {
	PeriodId                    string // 有效期编号
	ProductId                   string // 产品编号
	ProductValidPeriod          string // 有效期
	ProductValidityStart        string // 开始时间
	ProductValidityEnd          string // 失效时间
	ProductValidityDuration     string // 有效时长天
	ProductValidType            string // 服务类型
	ProductServiceDateFlag      string // 填写预约日期
	ProductServiceContactorFlag string // 填写联系人
	ProductValidRefundFlag      string // 支持过期退款
}

// productValidPeriodColumns holds the columns for the table product_valid_period.
var productValidPeriodColumns = ProductValidPeriodColumns{
	PeriodId:                    "period_id",
	ProductId:                   "product_id",
	ProductValidPeriod:          "product_valid_period",
	ProductValidityStart:        "product_validity_start",
	ProductValidityEnd:          "product_validity_end",
	ProductValidityDuration:     "product_validity_duration",
	ProductValidType:            "product_valid_type",
	ProductServiceDateFlag:      "product_service_date_flag",
	ProductServiceContactorFlag: "product_service_contactor_flag",
	ProductValidRefundFlag:      "product_valid_refund_flag",
}

// NewProductValidPeriodDao creates and returns a new DAO object for table data access.
func NewProductValidPeriodDao(handlers ...gdb.ModelHandler) *ProductValidPeriodDao {
	return &ProductValidPeriodDao{
		group:    "default",
		table:    "product_valid_period",
		columns:  productValidPeriodColumns,
		handlers: handlers,
	}
}

// DB ...
func (dao *ProductValidPeriodDao) DB() gdb.DB                         { return g.DB(dao.group) }
func (dao *ProductValidPeriodDao) Table() string                      { return dao.table }
func (dao *ProductValidPeriodDao) Columns() ProductValidPeriodColumns { return dao.columns }
func (dao *ProductValidPeriodDao) Group() string                      { return dao.group }

// Ctx creates and returns a Model for the current DAO.
func (dao *ProductValidPeriodDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *ProductValidPeriodDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
