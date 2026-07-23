// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// OrderDataDao is the data access object for the table order_data.
type OrderDataDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  OrderDataColumns   // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// OrderDataColumns defines and stores column names for the table order_data.
type OrderDataColumns struct {
	OrderId                  string // 订单编号
	OrderDesc                string // 订单描述
	OrderDelayTime           string // 延迟时间
	DeliveryTypeId           string // 配送方式
	DeliveryTimeId           string // 配送时间
	DeliveryTime             string // 配送日期
	DeliveryIstimer          string // 定时配送
	OrderMessage             string // 订单留言
	OrderItemAmount          string // 商品总额
	OrderDiscountAmount      string // 优惠金额
	OrderAdjustFee           string // 调整金额
	OrderPointsFee           string // 积分抵扣
	OrderShippingFeeAmount   string // 运费合计
	OrderShippingFee         string // 运费
	VoucherId                string // 代金券编号
	VoucherNumber            string // 代金券编码
	VoucherPrice             string // 代金券金额
	RedpacketId              string // 红包编号
	RedpacketNumber          string // 红包编码
	RedpacketPrice           string // 红包金额
	OrderRedpacketPrice      string // 红包金额(订单)
	OrderResourceExt1        string // 资源扩展1
	OrderResourceExt2        string // 资源扩展2
	OrderResourceExt3        string // 资源扩展3
	TradePaymentMoney        string // 余额支付
	TradePaymentRechargeCard string // 充值卡支付
	TradePaymentCredit       string // 信用支付
	OrderRefundStatus        string // 退款状态
	OrderRefundAmount        string // 退款金额
	OrderRefundAgreeAmount   string // 同意退款
	OrderRefundAgreeCash     string // 退款现金
	OrderRefundAgreePoints   string // 退款积分
	OrderReturnStatus        string // 退货状态
	OrderReturnNum           string // 退货数量
	OrderReturnIds           string // 退货编号
	OrderCommissionFee       string // 佣金
	OrderCommissionFeeRefund string // 佣金退还
	OrderPointsAdd           string // 赠送积分
	OrderActivityData        string // 活动数据
	OrderCancelIdentity      string // 取消身份
	OrderCancelReason        string // 取消原因
	OrderCancelTime          string // 取消时间
	OrderBpAdd               string // 赠送BP
	OrderRebate              string // 返利
	BuyerMobile              string // 买家手机
	BuyerContacter           string // 买家联系人
	ActivityManhuiId         string // 满惠活动ID
	ActivityDoublePointsId   string // 双倍积分活动ID
	OrderDoublePointsAdd     string // 双倍积分
	ActivityVoucherId        string // 代金券活动ID
	OrderActivityManhuiState string // 满惠状态
	Version                  string // 版本
}

// orderDataColumns holds the columns for the table order_data.
var orderDataColumns = OrderDataColumns{
	OrderId:                  "order_id",
	OrderDesc:                "order_desc",
	OrderDelayTime:           "order_delay_time",
	DeliveryTypeId:           "delivery_type_id",
	DeliveryTimeId:           "delivery_time_id",
	DeliveryTime:             "delivery_time",
	DeliveryIstimer:          "delivery_istimer",
	OrderMessage:             "order_message",
	OrderItemAmount:          "order_item_amount",
	OrderDiscountAmount:      "order_discount_amount",
	OrderAdjustFee:           "order_adjust_fee",
	OrderPointsFee:           "order_points_fee",
	OrderShippingFeeAmount:   "order_shipping_fee_amount",
	OrderShippingFee:         "order_shipping_fee",
	VoucherId:                "voucher_id",
	VoucherNumber:            "voucher_number",
	VoucherPrice:             "voucher_price",
	RedpacketId:              "redpacket_id",
	RedpacketNumber:          "redpacket_number",
	RedpacketPrice:           "redpacket_price",
	OrderRedpacketPrice:      "order_redpacket_price",
	OrderResourceExt1:        "order_resource_ext_1",
	OrderResourceExt2:        "order_resource_ext_2",
	OrderResourceExt3:        "order_resource_ext_3",
	TradePaymentMoney:        "trade_payment_money",
	TradePaymentRechargeCard: "trade_payment_recharge_card",
	TradePaymentCredit:       "trade_payment_credit",
	OrderRefundStatus:        "order_refund_status",
	OrderRefundAmount:        "order_refund_amount",
	OrderRefundAgreeAmount:   "order_refund_agree_amount",
	OrderRefundAgreeCash:     "order_refund_agree_cash",
	OrderRefundAgreePoints:   "order_refund_agree_points",
	OrderReturnStatus:        "order_return_status",
	OrderReturnNum:           "order_return_num",
	OrderReturnIds:           "order_return_ids",
	OrderCommissionFee:       "order_commission_fee",
	OrderCommissionFeeRefund: "order_commission_fee_refund",
	OrderPointsAdd:           "order_points_add",
	OrderActivityData:        "order_activity_data",
	OrderCancelIdentity:      "order_cancel_identity",
	OrderCancelReason:        "order_cancel_reason",
	OrderCancelTime:          "order_cancel_time",
	OrderBpAdd:               "order_bp_add",
	OrderRebate:              "order_rebate",
	BuyerMobile:              "buyer_mobile",
	BuyerContacter:           "buyer_contacter",
	ActivityManhuiId:         "activity_manhui_id",
	ActivityDoublePointsId:   "activity_double_points_id",
	OrderDoublePointsAdd:     "order_double_points_add",
	ActivityVoucherId:        "activity_voucher_id",
	OrderActivityManhuiState: "order_activity_manhui_state",
	Version:                  "version",
}

// NewOrderDataDao creates and returns a new DAO object for table data access.
func NewOrderDataDao(handlers ...gdb.ModelHandler) *OrderDataDao {
	return &OrderDataDao{
		group:    "default",
		table:    "order_data",
		columns:  orderDataColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *OrderDataDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *OrderDataDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *OrderDataDao) Columns() OrderDataColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *OrderDataDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *OrderDataDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
func (dao *OrderDataDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
