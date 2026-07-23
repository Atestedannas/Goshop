// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderData is the golang structure of table order_data for DAO operations like Where/Data.
type OrderData struct {
	g.Meta                   `orm:"table:order_data, do:true"`
	OrderId                  any // 订单编号
	OrderDesc                any // 订单描述
	OrderDelayTime           any // 延迟时间
	DeliveryTypeId           any // 配送方式
	DeliveryTimeId           any // 配送时间
	DeliveryTime             any // 配送日期
	DeliveryIstimer          any // 定时配送
	OrderMessage             any // 订单留言
	OrderItemAmount          any // 商品总额
	OrderDiscountAmount      any // 优惠金额
	OrderAdjustFee           any // 调整金额
	OrderPointsFee           any // 积分抵扣
	OrderShippingFeeAmount   any // 运费合计
	OrderShippingFee         any // 运费
	VoucherId                any // 代金券编号
	VoucherNumber            any // 代金券编码
	VoucherPrice             any // 代金券金额
	RedpacketId              any // 红包编号
	RedpacketNumber          any // 红包编码
	RedpacketPrice           any // 红包金额
	OrderRedpacketPrice      any // 红包金额(订单)
	OrderResourceExt1        any // 资源扩展1
	OrderResourceExt2        any // 资源扩展2
	OrderResourceExt3        any // 资源扩展3
	TradePaymentMoney        any // 余额支付
	TradePaymentRechargeCard any // 充值卡支付
	TradePaymentCredit       any // 信用支付
	OrderRefundStatus        any // 退款状态
	OrderRefundAmount        any // 退款金额
	OrderRefundAgreeAmount   any // 同意退款
	OrderRefundAgreeCash     any // 退款现金
	OrderRefundAgreePoints   any // 退款积分
	OrderReturnStatus        any // 退货状态
	OrderReturnNum           any // 退货数量
	OrderReturnIds           any // 退货编号
	OrderCommissionFee       any // 佣金
	OrderCommissionFeeRefund any // 佣金退还
	OrderPointsAdd           any // 赠送积分
	OrderActivityData        any // 活动数据
	OrderCancelIdentity      any // 取消身份
	OrderCancelReason        any // 取消原因
	OrderCancelTime          any // 取消时间
	OrderBpAdd               any // 赠送BP
	OrderRebate              any // 返利
	BuyerMobile              any // 买家手机
	BuyerContacter           any // 买家联系人
	ActivityManhuiId         any // 满惠活动ID
	ActivityDoublePointsId   any // 双倍积分活动ID
	OrderDoublePointsAdd     any // 双倍积分
	ActivityVoucherId        any // 代金券活动ID
	OrderActivityManhuiState any // 满惠状态
	Version                  any // 版本
}
