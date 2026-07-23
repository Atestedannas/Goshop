// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderLogisticsDao is the data access object for the table order_logistics.
type OrderLogisticsDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  OrderLogisticsColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// OrderLogisticsColumns defines and stores column names for the table order_logistics.
type OrderLogisticsColumns struct {
	OrderLogisticsId    string // 订单物流编号
	OrderId             string // 订单编号
	StockBillId         string // 出入库单据id=stock_bill_id
	OrderTrackingNumber string // 订单物流单号AIRWAY BILL number
	LogisticsExplain    string // 卖家备注发货备忘
	LogisticsTime       string // 发货时间配送时间
	LogisticsId         string // 对应快递公司
	ExpressName         string // 快递名称
	ExpressId           string // 快递编号
	SsId                string // 送货编号
	LogisticsPhone      string // 送货联系电话
	LogisticsMobile     string // 送货联系手机
	LogisticsContacter  string // 送货联系人
	LogisticsAddress    string // 送货联系地址
	LogisticsPostcode   string // 邮政编码
	LogisticsEnable     string // 是否有效(BOOL):1-有效; 0-无效
}

// orderLogisticsColumns holds the columns for the table order_logistics.
var orderLogisticsColumns = OrderLogisticsColumns{
	OrderLogisticsId:    "order_logistics_id",
	OrderId:             "order_id",
	StockBillId:         "stock_bill_id",
	OrderTrackingNumber: "order_tracking_number",
	LogisticsExplain:    "logistics_explain",
	LogisticsTime:       "logistics_time",
	LogisticsId:         "logistics_id",
	ExpressName:         "express_name",
	ExpressId:           "express_id",
	SsId:                "ss_id",
	LogisticsPhone:      "logistics_phone",
	LogisticsMobile:     "logistics_mobile",
	LogisticsContacter:  "logistics_contacter",
	LogisticsAddress:    "logistics_address",
	LogisticsPostcode:   "logistics_postcode",
	LogisticsEnable:     "logistics_enable",
}

// NewOrderLogisticsDao creates and returns a new DAO object for table data access.
func NewOrderLogisticsDao(handlers ...gdb.ModelHandler) *OrderLogisticsDao {
	return &OrderLogisticsDao{
		group:    "default",
		table:    "order_logistics",
		columns:  orderLogisticsColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderLogisticsDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderLogisticsDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderLogisticsDao) Columns() OrderLogisticsColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderLogisticsDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderLogisticsDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderLogisticsDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
