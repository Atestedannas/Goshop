// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// OrderInfo is the golang structure for table order_info.
type OrderInfo struct {
	OrderId                     string      `json:"orderId"                     orm:"order_id"                      ` // 订单编号
	OrderTitle                  string      `json:"orderTitle"                  orm:"order_title"                   ` // 订单标题
	StoreId                     uint        `json:"storeId"                     orm:"store_id"                      ` // 店铺编号
	SubsiteId                   uint        `json:"subsiteId"                   orm:"subsite_id"                    ` // 站点编号
	UserId                      uint        `json:"userId"                      orm:"user_id"                       ` // 买家编号
	KindId                      uint        `json:"kindId"                      orm:"kind_id"                       ` // 订单类型
	OrderLockStatus             bool        `json:"orderLockStatus"             orm:"order_lock_status"             ` // 锁定状态
	OrderIsSettlemented         bool        `json:"orderIsSettlemented"         orm:"order_is_settlemented"         ` // 是否已结算
	OrderSettlementTime         *gtime.Time `json:"orderSettlementTime"         orm:"order_settlement_time"         ` // 结算时间
	OrderBuyerEvaluationStatus  uint        `json:"orderBuyerEvaluationStatus"  orm:"order_buyer_evaluation_status" ` // 买家评价状态
	OrderSellerEvaluationStatus uint        `json:"orderSellerEvaluationStatus" orm:"order_seller_evaluation_status"` // 卖家评价状态
	OrderBuyerHidden            bool        `json:"orderBuyerHidden"            orm:"order_buyer_hidden"            ` // 买家隐藏
	OrderShopHidden             bool        `json:"orderShopHidden"             orm:"order_shop_hidden"             ` // 店铺隐藏
	PaymentTypeId               uint        `json:"paymentTypeId"               orm:"payment_type_id"               ` // 支付方式
	PaymentTime                 *gtime.Time `json:"paymentTime"                 orm:"payment_time"                  ` // 支付时间
	OrderStateId                uint        `json:"orderStateId"                orm:"order_state_id"                ` // 订单状态
	OrderIsReview               bool        `json:"orderIsReview"               orm:"order_is_review"               ` // 是否审核
	OrderFinanceReview          bool        `json:"orderFinanceReview"          orm:"order_finance_review"          ` // 财务审核
	OrderIsPaid                 uint        `json:"orderIsPaid"                 orm:"order_is_paid"                 ` // 支付状态
	OrderIsOut                  uint        `json:"orderIsOut"                  orm:"order_is_out"                  ` // 出库状态
	OrderIsShipped              uint        `json:"orderIsShipped"              orm:"order_is_shipped"              ` // 发货状态
	OrderIsReceived             bool        `json:"orderIsReceived"             orm:"order_is_received"             ` // 收货状态
	OrderReceivedTime           *gtime.Time `json:"orderReceivedTime"           orm:"order_received_time"           ` // 收货时间
	ChainId                     uint        `json:"chainId"                     orm:"chain_id"                      ` // 供应链编号
	DeliveryTypeId              uint        `json:"deliveryTypeId"              orm:"delivery_type_id"              ` // 配送方式
	OrderIsOffline              bool        `json:"orderIsOffline"              orm:"order_is_offline"              ` // 线下订单
	OrderExpressPrint           bool        `json:"orderExpressPrint"           orm:"order_express_print"           ` // 面单打印
	ActivityId                  string      `json:"activityId"                  orm:"activity_id"                   ` // 活动编号
	ActivityTypeId              string      `json:"activityTypeId"              orm:"activity_type_id"              ` // 活动类型
	SalespersonId               uint        `json:"salespersonId"               orm:"salesperson_id"                ` // 销售员编号
	OrderIsSync                 bool        `json:"orderIsSync"                 orm:"order_is_sync"                 ` // 是否同步
	StoreIsSelfsupport          bool        `json:"storeIsSelfsupport"          orm:"store_is_selfsupport"          ` // 自营店铺
	StoreType                   uint        `json:"storeType"                   orm:"store_type"                    ` // 店铺类型
	OrderErpId                  string      `json:"orderErpId"                  orm:"order_erp_id"                  ` // ERP编号
	DistributorUserId           uint        `json:"distributorUserId"           orm:"distributor_user_id"           ` // 分销商编号
	OrderIsCb                   bool        `json:"orderIsCb"                   orm:"order_is_cb"                   ` // 跨境订单
	OrderIsCbSync               bool        `json:"orderIsCbSync"               orm:"order_is_cb_sync"              ` // 跨境同步
	SrcOrderId                  string      `json:"srcOrderId"                  orm:"src_order_id"                  ` // 来源订单
	OrderIsTransfer             bool        `json:"orderIsTransfer"             orm:"order_is_transfer"             ` // 转发订单
	OrderIsTransferNote         string      `json:"orderIsTransferNote"         orm:"order_is_transfer_note"        ` // 转发说明
	OrderFxIsSettlemented       bool        `json:"orderFxIsSettlemented"       orm:"order_fx_is_settlemented"      ` // 分销结算
	OrderFxSettlementTime       *gtime.Time `json:"orderFxSettlementTime"       orm:"order_fx_settlement_time"      ` // 分销结算时间
	OrderType                   uint        `json:"orderType"                   orm:"order_type"                    ` // 订单类型
	OrderWithdrawConfirm        bool        `json:"orderWithdrawConfirm"        orm:"order_withdraw_confirm"        ` // 提现确认
	PaymentFormId               uint        `json:"paymentFormId"               orm:"payment_form_id"               ` // 支付表单
	CartTypeId                  uint        `json:"cartTypeId"                  orm:"cart_type_id"                  ` // 购物车类型
	CardKindId                  uint        `json:"cardKindId"                  orm:"card_kind_id"                  ` // 卡片类型
	CreateTime                  uint64      `json:"createTime"                  orm:"create_time"                   ` // 创建时间
	UpdateTime                  uint64      `json:"updateTime"                  orm:"update_time"                   ` // 更新时间
	Version                     uint        `json:"version"                     orm:"version"                       ` // 版本
}
