// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderBaseDao is the data access object for the table order_base.
type OrderBaseDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderBaseColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderBaseColumns defines and stores column names for the table order_base.
type OrderBaseColumns struct {
	OrderId            string // 订单编号
	OrderNumber        string // 订单号
	OrderTime          string // 下单时间
	OrderProductAmount string // 商品总金额
	OrderPaymentAmount string // 应付金额
	CurrencyId         string // 货币编号
	CurrencySymbolLeft string // 货币符号
	StoreId            string // 店铺编号
	StoreName          string // 店铺名称
	UserId             string // 买家编号
	UserNickname       string // 买家昵称
	OrderStateId       string // 订单状态
}

// orderBaseColumns holds the columns for the table order_base.
var orderBaseColumns = OrderBaseColumns{
	OrderId:            "order_id",
	OrderNumber:        "order_number",
	OrderTime:          "order_time",
	OrderProductAmount: "order_product_amount",
	OrderPaymentAmount: "order_payment_amount",
	CurrencyId:         "currency_id",
	CurrencySymbolLeft: "currency_symbol_left",
	StoreId:            "store_id",
	StoreName:          "store_name",
	UserId:             "user_id",
	UserNickname:       "user_nickname",
	OrderStateId:       "order_state_id",
}

// NewOrderBaseDao creates and returns a new DAO object for table data access.
func NewOrderBaseDao(handlers ...gdb.ModelHandler) *OrderBaseDao {
	return &OrderBaseDao{
		group:    "default",
		table:    "order_base",
		columns:  orderBaseColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderBaseDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderBaseDao) Columns() OrderBaseColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderBaseDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
