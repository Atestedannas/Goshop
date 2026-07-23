// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderData is the golang structure for table order_data.
type OrderData struct {
	OrderId                  string      `json:"orderId"                  orm:"order_id"                   ` // 订单编号
	OrderDesc                string      `json:"orderDesc"                orm:"order_desc"                 ` // 订单描述
	OrderDelayTime           uint        `json:"orderDelayTime"           orm:"order_delay_time"           ` // 延迟时间
	DeliveryTypeId           uint        `json:"deliveryTypeId"           orm:"delivery_type_id"           ` // 配送方式
	DeliveryTimeId           uint        `json:"deliveryTimeId"           orm:"delivery_time_id"           ` // 配送时间
	DeliveryTime             int64       `json:"deliveryTime"             orm:"delivery_time"              ` // 配送日期
	DeliveryIstimer          bool        `json:"deliveryIstimer"          orm:"delivery_istimer"           ` // 定时配送
	OrderMessage             string      `json:"orderMessage"             orm:"order_message"              ` // 订单留言
	OrderItemAmount          float64     `json:"orderItemAmount"          orm:"order_item_amount"          ` // 商品总额
	OrderDiscountAmount      float64     `json:"orderDiscountAmount"      orm:"order_discount_amount"      ` // 优惠金额
	OrderAdjustFee           float64     `json:"orderAdjustFee"           orm:"order_adjust_fee"           ` // 调整金额
	OrderPointsFee           float64     `json:"orderPointsFee"           orm:"order_points_fee"           ` // 积分抵扣
	OrderShippingFeeAmount   float64     `json:"orderShippingFeeAmount"   orm:"order_shipping_fee_amount"  ` // 运费合计
	OrderShippingFee         float64     `json:"orderShippingFee"         orm:"order_shipping_fee"         ` // 运费
	VoucherId                uint        `json:"voucherId"                orm:"voucher_id"                 ` // 代金券编号
	VoucherNumber            string      `json:"voucherNumber"            orm:"voucher_number"             ` // 代金券编码
	VoucherPrice             float64     `json:"voucherPrice"             orm:"voucher_price"              ` // 代金券金额
	RedpacketId              uint        `json:"redpacketId"              orm:"redpacket_id"               ` // 红包编号
	RedpacketNumber          string      `json:"redpacketNumber"          orm:"redpacket_number"           ` // 红包编码
	RedpacketPrice           float64     `json:"redpacketPrice"           orm:"redpacket_price"            ` // 红包金额
	OrderRedpacketPrice      float64     `json:"orderRedpacketPrice"      orm:"order_redpacket_price"      ` // 红包金额(订单)
	OrderResourceExt1        float64     `json:"orderResourceExt1"        orm:"order_resource_ext_1"       ` // 资源扩展1
	OrderResourceExt2        float64     `json:"orderResourceExt2"        orm:"order_resource_ext_2"       ` // 资源扩展2
	OrderResourceExt3        float64     `json:"orderResourceExt3"        orm:"order_resource_ext_3"       ` // 资源扩展3
	TradePaymentMoney        float64     `json:"tradePaymentMoney"        orm:"trade_payment_money"        ` // 余额支付
	TradePaymentRechargeCard float64     `json:"tradePaymentRechargeCard" orm:"trade_payment_recharge_card"` // 充值卡支付
	TradePaymentCredit       float64     `json:"tradePaymentCredit"       orm:"trade_payment_credit"       ` // 信用支付
	OrderRefundStatus        uint        `json:"orderRefundStatus"        orm:"order_refund_status"        ` // 退款状态
	OrderRefundAmount        float64     `json:"orderRefundAmount"        orm:"order_refund_amount"        ` // 退款金额
	OrderRefundAgreeAmount   float64     `json:"orderRefundAgreeAmount"   orm:"order_refund_agree_amount"  ` // 同意退款
	OrderRefundAgreeCash     float64     `json:"orderRefundAgreeCash"     orm:"order_refund_agree_cash"    ` // 退款现金
	OrderRefundAgreePoints   float64     `json:"orderRefundAgreePoints"   orm:"order_refund_agree_points"  ` // 退款积分
	OrderReturnStatus        uint        `json:"orderReturnStatus"        orm:"order_return_status"        ` // 退货状态
	OrderReturnNum           uint        `json:"orderReturnNum"           orm:"order_return_num"           ` // 退货数量
	OrderReturnIds           string      `json:"orderReturnIds"           orm:"order_return_ids"           ` // 退货编号
	OrderCommissionFee       float64     `json:"orderCommissionFee"       orm:"order_commission_fee"       ` // 佣金
	OrderCommissionFeeRefund float64     `json:"orderCommissionFeeRefund" orm:"order_commission_fee_refund"` // 佣金退还
	OrderPointsAdd           float64     `json:"orderPointsAdd"           orm:"order_points_add"           ` // 赠送积分
	OrderActivityData        string      `json:"orderActivityData"        orm:"order_activity_data"        ` // 活动数据
	OrderCancelIdentity      uint        `json:"orderCancelIdentity"      orm:"order_cancel_identity"      ` // 取消身份
	OrderCancelReason        string      `json:"orderCancelReason"        orm:"order_cancel_reason"        ` // 取消原因
	OrderCancelTime          *gtime.Time `json:"orderCancelTime"          orm:"order_cancel_time"          ` // 取消时间
	OrderBpAdd               uint        `json:"orderBpAdd"               orm:"order_bp_add"               ` // 赠送BP
	OrderRebate              float64     `json:"orderRebate"              orm:"order_rebate"               ` // 返利
	BuyerMobile              uint        `json:"buyerMobile"              orm:"buyer_mobile"               ` // 买家手机
	BuyerContacter           string      `json:"buyerContacter"           orm:"buyer_contacter"            ` // 买家联系人
	ActivityManhuiId         string      `json:"activityManhuiId"         orm:"activity_manhui_id"         ` // 满惠活动ID
	ActivityDoublePointsId   uint        `json:"activityDoublePointsId"   orm:"activity_double_points_id"  ` // 双倍积分活动ID
	OrderDoublePointsAdd     float64     `json:"orderDoublePointsAdd"     orm:"order_double_points_add"    ` // 双倍积分
	ActivityVoucherId        string      `json:"activityVoucherId"        orm:"activity_voucher_id"        ` // 代金券活动ID
	OrderActivityManhuiState uint        `json:"orderActivityManhuiState" orm:"order_activity_manhui_state"` // 满惠状态
	Version                  uint        `json:"version"                  orm:"version"                    ` // 版本
}
