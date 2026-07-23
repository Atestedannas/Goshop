package api

import "github.com/gogf/gf/v2/frame/g"

// OrderReturn 退单
type OrderReturn struct {
	ListReq   OrderReturnListReq
	ListRes   OrderReturnListRes
	AddReq    OrderReturnAddReq
	AddRes    OrderReturnAddRes
	EditReq   OrderReturnEditReq
	EditRes   OrderReturnEditRes
	RemoveReq OrderReturnRemoveReq
	RemoveRes OrderReturnRemoveRes
}

type OrderReturnListReq struct {
	g.Meta      `path:"/api/order/return/list" method:"GET" tags:"退单"`
	OrderId     string `json:"orderId"`     // 订单编号
	StoreId     uint   `json:"storeId"`     // 店铺编号
	BuyerUserId uint   `json:"buyerUserId"` // 买家编号
	Page        int    `json:"page" d:"1"`
	Size        int    `json:"size" d:"20"`
}

type OrderReturnListRes struct {
	Items []OrderReturnListItem `json:"items"`
	Total int                   `json:"total"`
	Page  int                   `json:"page"`
	Size  int                   `json:"size"`
}

type OrderReturnListItem struct {
	ReturnId                   string  `json:"returnId"`                   // 退单号
	ServiceTypeId              uint    `json:"serviceTypeId"`              // 服务类型
	OrderId                    string  `json:"orderId"`                    // 订单编号
	ReturnRefundAmount         float64 `json:"returnRefundAmount"`         // 退款金额
	ReturnRefundPoint          float64 `json:"returnRefundPoint"`          // 积分部分
	StoreId                    uint    `json:"storeId"`                    // 店铺编号
	BuyerUserId                uint    `json:"buyerUserId"`                // 买家编号
	BuyerStoreId               uint    `json:"buyerStoreId"`               // 买家是否有店铺
	ReturnAddTime              int64   `json:"returnAddTime"`              // 添加时间
	ReturnReasonId             uint    `json:"returnReasonId"`             // 退款理由编号
	ReturnBuyerMessage         string  `json:"returnBuyerMessage"`         // 买家退货备注
	ReturnAddrContacter        string  `json:"returnAddrContacter"`        // 收货人
	ReturnTel                  string  `json:"returnTel"`                  // 联系电话
	ReturnAddr                 string  `json:"returnAddr"`                 // 收货地址详情
	ReturnPostCode             int     `json:"returnPostCode"`             // 邮编
	ExpressId                  uint    `json:"expressId"`                  // 物流公司编号
	ReturnTrackingName         string  `json:"returnTrackingName"`         // 物流名称
	ReturnTrackingNumber       string  `json:"returnTrackingNumber"`       // 物流单号
	PlantformReturnStateId     uint    `json:"plantformReturnStateId"`     // 申请状态平台
	ReturnStateId              uint    `json:"returnStateId"`              // 卖家处理状态
	ReturnIsPaid               bool    `json:"returnIsPaid"`               // 退款完成
	ReturnIsShippingFee        bool    `json:"returnIsShippingFee"`        // 退货类型
	ReturnShippingFee          float64 `json:"returnShippingFee"`          // 退运费额度
	ReturnFlag                 uint    `json:"returnFlag"`                 // 退货类型
	ReturnType                 uint    `json:"returnType"`                 // 申请类型
	ReturnOrderLock            uint    `json:"returnOrderLock"`            // 订单锁定类型
	ReturnItemStateId          uint    `json:"returnItemStateId"`          // 物流状态
	ReturnStoreTime            string  `json:"returnStoreTime"`            // 商家处理时间
	ReturnStoreMessage         string  `json:"returnStoreMessage"`         // 商家备注
	ReturnCommisionFee         float64 `json:"returnCommisionFee"`         // 退还佣金
	ReturnFinishTime           string  `json:"returnFinishTime"`           // 退款完成时间
	ReturnPlatformMessage      string  `json:"returnPlatformMessage"`      // 平台留言
	ReturnIsSettlemented       uint    `json:"returnIsSettlemented"`       // 订单是否结算
	ReturnSettlementTime       string  `json:"returnSettlementTime"`       // 订单结算时间
	ReturnChannelCode          string  `json:"returnChannelCode"`          // 退款渠道
	ReturnChannelFlag          uint    `json:"returnChannelFlag"`          // 渠道是否退款
	ReturnChannelTime          string  `json:"returnChannelTime"`          // 渠道退款时间
	ReturnChannelTransId       string  `json:"returnChannelTransId"`       // 渠道退款单号
	DepositTradeNo             string  `json:"depositTradeNo"`             // 交易号
	PaymentChannelId           uint    `json:"paymentChannelId"`           // 支付渠道
	TradePaymentAmount         float64 `json:"tradePaymentAmount"`         // 实付金额
	ReturnContactName          string  `json:"returnContactName"`          // 联系人
	ReturnStoreUserId          uint    `json:"returnStoreUserId"`          // 审核人员id
	ReturnWithdrawConfirm      uint    `json:"returnWithdrawConfirm"`      // 提现审核
	ReturnFinancialConfirm     uint    `json:"returnFinancialConfirm"`     // 退款财务确认
	ReturnFinancialConfirmTime string  `json:"returnFinancialConfirmTime"` // 退款财务确认时间
	SubsiteId                  uint    `json:"subsiteId"`                  // 所属分站
}

type OrderReturnAddReq struct {
	g.Meta                     `path:"/api/order/return/add" method:"POST" tags:"退单"`
	ReturnId                   string  `json:"returnId" v:"required#退单号不能为空"`
	ServiceTypeId              uint    `json:"serviceTypeId"`
	OrderId                    string  `json:"orderId" v:"required#订单编号不能为空"`
	ReturnRefundAmount         float64 `json:"returnRefundAmount"`
	ReturnRefundPoint          float64 `json:"returnRefundPoint"`
	StoreId                    uint    `json:"storeId"`
	BuyerUserId                uint    `json:"buyerUserId"`
	BuyerStoreId               uint    `json:"buyerStoreId"`
	ReturnAddTime              int64   `json:"returnAddTime"`
	ReturnReasonId             uint    `json:"returnReasonId"`
	ReturnBuyerMessage         string  `json:"returnBuyerMessage"`
	ReturnAddrContacter        string  `json:"returnAddrContacter"`
	ReturnTel                  string  `json:"returnTel"`
	ReturnAddr                 string  `json:"returnAddr"`
	ReturnPostCode             int     `json:"returnPostCode"`
	ExpressId                  uint    `json:"expressId"`
	ReturnTrackingName         string  `json:"returnTrackingName"`
	ReturnTrackingNumber       string  `json:"returnTrackingNumber"`
	PlantformReturnStateId     uint    `json:"plantformReturnStateId"`
	ReturnStateId              uint    `json:"returnStateId"`
	ReturnIsPaid               bool    `json:"returnIsPaid"`
	ReturnIsShippingFee        bool    `json:"returnIsShippingFee"`
	ReturnShippingFee          float64 `json:"returnShippingFee"`
	ReturnFlag                 uint    `json:"returnFlag"`
	ReturnType                 uint    `json:"returnType"`
	ReturnOrderLock            uint    `json:"returnOrderLock"`
	ReturnItemStateId          uint    `json:"returnItemStateId"`
	ReturnStoreTime            string  `json:"returnStoreTime"`
	ReturnStoreMessage         string  `json:"returnStoreMessage"`
	ReturnCommisionFee         float64 `json:"returnCommisionFee"`
	ReturnFinishTime           string  `json:"returnFinishTime"`
	ReturnPlatformMessage      string  `json:"returnPlatformMessage"`
	ReturnIsSettlemented       uint    `json:"returnIsSettlemented"`
	ReturnSettlementTime       string  `json:"returnSettlementTime"`
	ReturnChannelCode          string  `json:"returnChannelCode"`
	ReturnChannelFlag          uint    `json:"returnChannelFlag"`
	ReturnChannelTime          string  `json:"returnChannelTime"`
	ReturnChannelTransId       string  `json:"returnChannelTransId"`
	DepositTradeNo             string  `json:"depositTradeNo"`
	PaymentChannelId           uint    `json:"paymentChannelId"`
	TradePaymentAmount         float64 `json:"tradePaymentAmount"`
	ReturnContactName          string  `json:"returnContactName"`
	ReturnStoreUserId          uint    `json:"returnStoreUserId"`
	ReturnWithdrawConfirm      uint    `json:"returnWithdrawConfirm"`
	ReturnFinancialConfirm     uint    `json:"returnFinancialConfirm"`
	ReturnFinancialConfirmTime string  `json:"returnFinancialConfirmTime"`
	SubsiteId                  uint    `json:"subsiteId"`
}

type OrderReturnAddRes struct {
	ReturnId string `json:"returnId"`
}

type OrderReturnEditReq struct {
	g.Meta                     `path:"/api/order/return/edit" method:"POST" tags:"退单"`
	ReturnId                   string  `json:"returnId" v:"required#退单号不能为空"`
	ServiceTypeId              uint    `json:"serviceTypeId"`
	OrderId                    string  `json:"orderId"`
	ReturnRefundAmount         float64 `json:"returnRefundAmount"`
	ReturnRefundPoint          float64 `json:"returnRefundPoint"`
	StoreId                    uint    `json:"storeId"`
	BuyerUserId                uint    `json:"buyerUserId"`
	BuyerStoreId               uint    `json:"buyerStoreId"`
	ReturnAddTime              int64   `json:"returnAddTime"`
	ReturnReasonId             uint    `json:"returnReasonId"`
	ReturnBuyerMessage         string  `json:"returnBuyerMessage"`
	ReturnAddrContacter        string  `json:"returnAddrContacter"`
	ReturnTel                  string  `json:"returnTel"`
	ReturnAddr                 string  `json:"returnAddr"`
	ReturnPostCode             int     `json:"returnPostCode"`
	ExpressId                  uint    `json:"expressId"`
	ReturnTrackingName         string  `json:"returnTrackingName"`
	ReturnTrackingNumber       string  `json:"returnTrackingNumber"`
	PlantformReturnStateId     uint    `json:"plantformReturnStateId"`
	ReturnStateId              uint    `json:"returnStateId"`
	ReturnIsPaid               bool    `json:"returnIsPaid"`
	ReturnIsShippingFee        bool    `json:"returnIsShippingFee"`
	ReturnShippingFee          float64 `json:"returnShippingFee"`
	ReturnFlag                 uint    `json:"returnFlag"`
	ReturnType                 uint    `json:"returnType"`
	ReturnOrderLock            uint    `json:"returnOrderLock"`
	ReturnItemStateId          uint    `json:"returnItemStateId"`
	ReturnStoreTime            string  `json:"returnStoreTime"`
	ReturnStoreMessage         string  `json:"returnStoreMessage"`
	ReturnCommisionFee         float64 `json:"returnCommisionFee"`
	ReturnFinishTime           string  `json:"returnFinishTime"`
	ReturnPlatformMessage      string  `json:"returnPlatformMessage"`
	ReturnIsSettlemented       uint    `json:"returnIsSettlemented"`
	ReturnSettlementTime       string  `json:"returnSettlementTime"`
	ReturnChannelCode          string  `json:"returnChannelCode"`
	ReturnChannelFlag          uint    `json:"returnChannelFlag"`
	ReturnChannelTime          string  `json:"returnChannelTime"`
	ReturnChannelTransId       string  `json:"returnChannelTransId"`
	DepositTradeNo             string  `json:"depositTradeNo"`
	PaymentChannelId           uint    `json:"paymentChannelId"`
	TradePaymentAmount         float64 `json:"tradePaymentAmount"`
	ReturnContactName          string  `json:"returnContactName"`
	ReturnStoreUserId          uint    `json:"returnStoreUserId"`
	ReturnWithdrawConfirm      uint    `json:"returnWithdrawConfirm"`
	ReturnFinancialConfirm     uint    `json:"returnFinancialConfirm"`
	ReturnFinancialConfirmTime string  `json:"returnFinancialConfirmTime"`
	SubsiteId                  uint    `json:"subsiteId"`
}

type OrderReturnEditRes struct {
	ReturnId string `json:"returnId"`
}

type OrderReturnRemoveReq struct {
	g.Meta   `path:"/api/order/return/remove" method:"POST" tags:"退单"`
	ReturnId string `json:"returnId" v:"required#退单号不能为空"`
}

type OrderReturnRemoveRes struct{}
