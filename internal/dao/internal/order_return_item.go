// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnItemDao is the data access object for the table order_return_item.
type OrderReturnItemDao struct {
	table    string                 // table is the underlying table name of the DAO.
	group    string                 // group is the database configuration group name of the current DAO.
	columns  OrderReturnItemColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler     // handlers for customized model modification.
}

// OrderReturnItemColumns defines and stores column names for the table order_return_item.
type OrderReturnItemColumns struct {
	OrderReturnItemId      string // 编号
	OrderId                string // 订单编号
	ReturnId               string // 退单号
	OrderItemId            string // 订单项目编号
	ReturnItemNum          string // 退货商品数量
	ReturnItemStoreRemark  string // 商家备注
	ReturnReasonId         string // 退款理由
	ReturnItemNote         string // 退货申请原因
	ReturnItemSubtotal     string // 退款总额
	ReturnItemCommisionFee string // 退款佣金总额
	ReturnItemImage        string // 退款凭据(DOT)
	ReturnStateId          string // 卖家处理状态(ENUM): 3100-【客户】提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-客户】收款确认;3125-完成
}

// orderReturnItemColumns holds the columns for the table order_return_item.
var orderReturnItemColumns = OrderReturnItemColumns{
	OrderReturnItemId:      "order_return_item_id",
	OrderId:                "order_id",
	ReturnId:               "return_id",
	OrderItemId:            "order_item_id",
	ReturnItemNum:          "return_item_num",
	ReturnItemStoreRemark:  "return_item_store_remark",
	ReturnReasonId:         "return_reason_id",
	ReturnItemNote:         "return_item_note",
	ReturnItemSubtotal:     "return_item_subtotal",
	ReturnItemCommisionFee: "return_item_commision_fee",
	ReturnItemImage:        "return_item_image",
	ReturnStateId:          "return_state_id",
}

// NewOrderReturnItemDao creates and returns a new DAO object for table data access.
func NewOrderReturnItemDao(handlers ...gdb.ModelHandler) *OrderReturnItemDao {
	return &OrderReturnItemDao{
		group:    "default",
		table:    "order_return_item",
		columns:  orderReturnItemColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderReturnItemDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderReturnItemDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderReturnItemDao) Columns() OrderReturnItemColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderReturnItemDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderReturnItemDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderReturnItemDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
