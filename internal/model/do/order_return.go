// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturn is the golang structure of table order_return for DAO operations like Where/Data.
type OrderReturn struct {
	g.Meta                     `orm:"table:order_return, do:true"`
	ReturnId                   any // 退单号
	ServiceTypeId              any // 服务类型(ENUM):1-退款;2-退货;3-换货;4-维修
	OrderId                    any // 订单编号
	ReturnRefundAmount         any // 退款金额
	ReturnRefundPoint          any // 积分部分
	StoreId                    any // 店铺编号
	BuyerUserId                any // 买家编号
	BuyerStoreId               any // 买家是否有店铺
	ReturnAddTime              any // 添加时间
	ReturnReasonId             any // 退款理由编号
	ReturnBuyerMessage         any // 买家退货备注
	ReturnAddrContacter        any // 收货人
	ReturnTel                  any // 联系电话
	ReturnAddr                 any // 收货地址详情
	ReturnPostCode             any // 邮编
	ExpressId                  any // 物流公司编号
	ReturnTrackingName         any // 物流名称
	ReturnTrackingNumber       any // 物流单号
	PlantformReturnStateId     any // 申请状态平台(ENUM):3180-未申请;3181-待处理;3182-为已完成
	ReturnStateId              any // 卖家处理状态(ENUM): 3100-[客户]提交退单;3105-退单审核;3110-收货确认;3115-退款确认;3120-客户]收款确认;3125-完成
	ReturnIsPaid               any // 退款完成
	ReturnIsShippingFee        any // 退货类型(BOOL): 0-退款单;1-退运费单
	ReturnShippingFee          any // 退运费额度
	ReturnFlag                 any // 退货类型(ENUM): 0-不用退货;1-需要退货
	ReturnType                 any // 申请类型(ENUM): 1-退款申请; 2-退货申请; 3-虚拟退款
	ReturnOrderLock            any // 订单锁定类型(BOOL):1-不用锁定;2-需要锁定
	ReturnItemStateId          any // 物流状态(LIST):2030-待发货;2040-已发货/待收货确认;2060-已完成/已签收;2070-已取消/已作废;
	ReturnStoreTime            any // 商家处理时间
	ReturnStoreMessage         any // 商家备注
	ReturnCommisionFee         any // 退还佣金
	ReturnFinishTime           any // 退款完成时间
	ReturnPlatformMessage      any // 平台留言
	ReturnIsSettlemented       any // 订单是否结算(BOOL): 0-未结算; 1-已结算
	ReturnSettlementTime       any // 订单结算时间
	ReturnChannelCode          any // 退款渠道(ENUM):money-余额;alipay-支付宝;wx_native-微信
	ReturnChannelFlag          any // 渠道是否退款(ENUM): 0-待退; 1-已退; 2-异常
	ReturnChannelTime          any // 渠道退款时间
	ReturnChannelTransId       any // 渠道退款单号
	DepositTradeNo             any // 交易号
	PaymentChannelId           any // 支付渠道
	TradePaymentAmount         any // 实付金额:在线支付金额
	ReturnContactName          any // 联系人
	ReturnStoreUserId          any // 审核人员id
	ReturnWithdrawConfirm      any // 提现审核(BOOL):0-未审核; 1-已审核
	ReturnFinancialConfirm     any // 退款财务确认(BOOL):0-未确认; 1-已确认
	ReturnFinancialConfirmTime any // 退款财务确认时间
	SubsiteId                  any // 所属分站:0-总站
}
