// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderInfo is the golang structure of table order_info for DAO operations like Where/Data.
type OrderInfo struct {
	g.Meta                      `orm:"table:order_info, do:true"`
	OrderId                     any // 订单编号
	OrderTitle                  any // 订单标题
	StoreId                     any // 店铺编号
	SubsiteId                   any // 站点编号
	UserId                      any // 买家编号
	KindId                      any // 订单类型
	OrderLockStatus             any // 锁定状态
	OrderIsSettlemented         any // 是否已结算
	OrderSettlementTime         any // 结算时间
	OrderBuyerEvaluationStatus  any // 买家评价状态
	OrderSellerEvaluationStatus any // 卖家评价状态
	OrderBuyerHidden            any // 买家隐藏
	OrderShopHidden             any // 店铺隐藏
	PaymentTypeId               any // 支付方式
	PaymentTime                 any // 支付时间
	OrderStateId                any // 订单状态
	OrderIsReview               any // 是否审核
	OrderFinanceReview          any // 财务审核
	OrderIsPaid                 any // 支付状态
	OrderIsOut                  any // 出库状态
	OrderIsShipped              any // 发货状态
	OrderIsReceived             any // 收货状态
	OrderReceivedTime           any // 收货时间
	ChainId                     any // 供应链编号
	DeliveryTypeId              any // 配送方式
	OrderIsOffline              any // 线下订单
	OrderExpressPrint           any // 面单打印
	ActivityId                  any // 活动编号
	ActivityTypeId              any // 活动类型
	SalespersonId               any // 销售员编号
	OrderIsSync                 any // 是否同步
	StoreIsSelfsupport          any // 自营店铺
	StoreType                   any // 店铺类型
	OrderErpId                  any // ERP编号
	DistributorUserId           any // 分销商编号
	OrderIsCb                   any // 跨境订单
	OrderIsCbSync               any // 跨境同步
	SrcOrderId                  any // 来源订单
	OrderIsTransfer             any // 转发订单
	OrderIsTransferNote         any // 转发说明
	OrderFxIsSettlemented       any // 分销结算
	OrderFxSettlementTime       any // 分销结算时间
	OrderType                   any // 订单类型
	OrderWithdrawConfirm        any // 提现确认
	PaymentFormId               any // 支付表单
	CartTypeId                  any // 购物车类型
	CardKindId                  any // 卡片类型
	CreateTime                  any // 创建时间
	UpdateTime                  any // 更新时间
	Version                     any // 版本
}
