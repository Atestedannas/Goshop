// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderInfoDao is the data access object for the table order_info.
type OrderInfoDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderInfoColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderInfoColumns defines and stores column names for the table order_info.
type OrderInfoColumns struct {
	OrderId                     string // 订单编号
	OrderTitle                  string // 订单标题
	StoreId                     string // 店铺编号
	SubsiteId                   string // 站点编号
	UserId                      string // 买家编号
	KindId                      string // 订单类型
	OrderLockStatus             string // 锁定状态
	OrderIsSettlemented         string // 是否已结算
	OrderSettlementTime         string // 结算时间
	OrderBuyerEvaluationStatus  string // 买家评价状态
	OrderSellerEvaluationStatus string // 卖家评价状态
	OrderBuyerHidden            string // 买家隐藏
	OrderShopHidden             string // 店铺隐藏
	PaymentTypeId               string // 支付方式
	PaymentTime                 string // 支付时间
	OrderStateId                string // 订单状态
	OrderIsReview               string // 是否审核
	OrderFinanceReview          string // 财务审核
	OrderIsPaid                 string // 支付状态
	OrderIsOut                  string // 出库状态
	OrderIsShipped              string // 发货状态
	OrderIsReceived             string // 收货状态
	OrderReceivedTime           string // 收货时间
	ChainId                     string // 供应链编号
	DeliveryTypeId              string // 配送方式
	OrderIsOffline              string // 线下订单
	OrderExpressPrint           string // 面单打印
	ActivityId                  string // 活动编号
	ActivityTypeId              string // 活动类型
	SalespersonId               string // 销售员编号
	OrderIsSync                 string // 是否同步
	StoreIsSelfsupport          string // 自营店铺
	StoreType                   string // 店铺类型
	OrderErpId                  string // ERP编号
	DistributorUserId           string // 分销商编号
	OrderIsCb                   string // 跨境订单
	OrderIsCbSync               string // 跨境同步
	SrcOrderId                  string // 来源订单
	OrderIsTransfer             string // 转发订单
	OrderIsTransferNote         string // 转发说明
	OrderFxIsSettlemented       string // 分销结算
	OrderFxSettlementTime       string // 分销结算时间
	OrderType                   string // 订单类型
	OrderWithdrawConfirm        string // 提现确认
	PaymentFormId               string // 支付表单
	CartTypeId                  string // 购物车类型
	CardKindId                  string // 卡片类型
	CreateTime                  string // 创建时间
	UpdateTime                  string // 更新时间
	Version                     string // 版本
}

// orderInfoColumns holds the columns for the table order_info.
var orderInfoColumns = OrderInfoColumns{
	OrderId:                     "order_id",
	OrderTitle:                  "order_title",
	StoreId:                     "store_id",
	SubsiteId:                   "subsite_id",
	UserId:                      "user_id",
	KindId:                      "kind_id",
	OrderLockStatus:             "order_lock_status",
	OrderIsSettlemented:         "order_is_settlemented",
	OrderSettlementTime:         "order_settlement_time",
	OrderBuyerEvaluationStatus:  "order_buyer_evaluation_status",
	OrderSellerEvaluationStatus: "order_seller_evaluation_status",
	OrderBuyerHidden:            "order_buyer_hidden",
	OrderShopHidden:             "order_shop_hidden",
	PaymentTypeId:               "payment_type_id",
	PaymentTime:                 "payment_time",
	OrderStateId:                "order_state_id",
	OrderIsReview:               "order_is_review",
	OrderFinanceReview:          "order_finance_review",
	OrderIsPaid:                 "order_is_paid",
	OrderIsOut:                  "order_is_out",
	OrderIsShipped:              "order_is_shipped",
	OrderIsReceived:             "order_is_received",
	OrderReceivedTime:           "order_received_time",
	ChainId:                     "chain_id",
	DeliveryTypeId:              "delivery_type_id",
	OrderIsOffline:              "order_is_offline",
	OrderExpressPrint:           "order_express_print",
	ActivityId:                  "activity_id",
	ActivityTypeId:              "activity_type_id",
	SalespersonId:               "salesperson_id",
	OrderIsSync:                 "order_is_sync",
	StoreIsSelfsupport:          "store_is_selfsupport",
	StoreType:                   "store_type",
	OrderErpId:                  "order_erp_id",
	DistributorUserId:           "distributor_user_id",
	OrderIsCb:                   "order_is_cb",
	OrderIsCbSync:               "order_is_cb_sync",
	SrcOrderId:                  "src_order_id",
	OrderIsTransfer:             "order_is_transfer",
	OrderIsTransferNote:         "order_is_transfer_note",
	OrderFxIsSettlemented:       "order_fx_is_settlemented",
	OrderFxSettlementTime:       "order_fx_settlement_time",
	OrderType:                   "order_type",
	OrderWithdrawConfirm:        "order_withdraw_confirm",
	PaymentFormId:               "payment_form_id",
	CartTypeId:                  "cart_type_id",
	CardKindId:                  "card_kind_id",
	CreateTime:                  "create_time",
	UpdateTime:                  "update_time",
	Version:                     "version",
}

// NewOrderInfoDao creates and returns a new DAO object for table data access.
func NewOrderInfoDao(handlers ...gdb.ModelHandler) *OrderInfoDao {
	return &OrderInfoDao{
		group:    "default",
		table:    "order_info",
		columns:  orderInfoColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderInfoDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderInfoDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderInfoDao) Columns() OrderInfoColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderInfoDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderInfoDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderInfoDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
