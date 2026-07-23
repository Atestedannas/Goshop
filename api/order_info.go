package api

import "github.com/gogf/gf/v2/frame/g"

// OrderInfo 订单信息
type OrderInfo struct {
	ListReq   OrderInfoListReq
	ListRes   OrderInfoListRes
	AddReq    OrderInfoAddReq
	AddRes    OrderInfoAddRes
	EditReq   OrderInfoEditReq
	EditRes   OrderInfoEditRes
	RemoveReq OrderInfoRemoveReq
	RemoveRes OrderInfoRemoveRes
}

type OrderInfoListReq struct {
	g.Meta       `path:"/api/order/info/list" method:"GET" tags:"订单信息"`
	OrderId      string `json:"orderId"`      // 订单编号
	StoreId      uint   `json:"storeId"`      // 店铺编号
	UserId       uint   `json:"userId"`       // 买家编号
	OrderStateId uint   `json:"orderStateId"` // 订单状态
	Page         int    `json:"page" d:"1"`
	Size         int    `json:"size" d:"20"`
}

type OrderInfoListRes struct {
	Items []OrderInfoItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type OrderInfoItem struct {
	OrderId                     string `json:"orderId"`
	OrderTitle                  string `json:"orderTitle"`
	StoreId                     uint   `json:"storeId"`
	SubsiteId                   uint   `json:"subsiteId"`
	UserId                      uint   `json:"userId"`
	KindId                      uint   `json:"kindId"`
	OrderLockStatus             bool   `json:"orderLockStatus"`
	OrderIsSettlemented         bool   `json:"orderIsSettlemented"`
	OrderSettlementTime         string `json:"orderSettlementTime"`
	OrderBuyerEvaluationStatus  uint   `json:"orderBuyerEvaluationStatus"`
	OrderSellerEvaluationStatus uint   `json:"orderSellerEvaluationStatus"`
	OrderBuyerHidden            bool   `json:"orderBuyerHidden"`
	OrderShopHidden             bool   `json:"orderShopHidden"`
	PaymentTypeId               uint   `json:"paymentTypeId"`
	PaymentTime                 string `json:"paymentTime"`
	OrderStateId                uint   `json:"orderStateId"`
	OrderIsReview               bool   `json:"orderIsReview"`
	OrderFinanceReview          bool   `json:"orderFinanceReview"`
	OrderIsPaid                 uint   `json:"orderIsPaid"`
	OrderIsOut                  uint   `json:"orderIsOut"`
	OrderIsShipped              uint   `json:"orderIsShipped"`
	OrderIsReceived             bool   `json:"orderIsReceived"`
	OrderReceivedTime           string `json:"orderReceivedTime"`
	ChainId                     uint   `json:"chainId"`
	DeliveryTypeId              uint   `json:"deliveryTypeId"`
	OrderIsOffline              bool   `json:"orderIsOffline"`
	OrderExpressPrint           bool   `json:"orderExpressPrint"`
	ActivityId                  string `json:"activityId"`
	ActivityTypeId              string `json:"activityTypeId"`
	SalespersonId               uint   `json:"salespersonId"`
	OrderIsSync                 bool   `json:"orderIsSync"`
	StoreIsSelfsupport          bool   `json:"storeIsSelfsupport"`
	StoreType                   uint   `json:"storeType"`
	OrderErpId                  string `json:"orderErpId"`
	DistributorUserId           uint   `json:"distributorUserId"`
	OrderIsCb                   bool   `json:"orderIsCb"`
	OrderIsCbSync               bool   `json:"orderIsCbSync"`
	SrcOrderId                  string `json:"srcOrderId"`
	OrderIsTransfer             bool   `json:"orderIsTransfer"`
	OrderIsTransferNote         string `json:"orderIsTransferNote"`
	OrderFxIsSettlemented       bool   `json:"orderFxIsSettlemented"`
	OrderFxSettlementTime       string `json:"orderFxSettlementTime"`
	OrderType                   uint   `json:"orderType"`
	OrderWithdrawConfirm        bool   `json:"orderWithdrawConfirm"`
	PaymentFormId               uint   `json:"paymentFormId"`
	CartTypeId                  uint   `json:"cartTypeId"`
	CardKindId                  uint   `json:"cardKindId"`
	CreateTime                  uint64 `json:"createTime"`
	UpdateTime                  uint64 `json:"updateTime"`
	Version                     uint   `json:"version"`
}

type OrderInfoAddReq struct {
	g.Meta                      `path:"/api/order/info/add" method:"POST" tags:"订单信息"`
	OrderId                     string `json:"orderId" v:"required#订单编号不能为空"`
	OrderTitle                  string `json:"orderTitle"`
	StoreId                     uint   `json:"storeId"`
	SubsiteId                   uint   `json:"subsiteId"`
	UserId                      uint   `json:"userId"`
	KindId                      uint   `json:"kindId"`
	OrderLockStatus             bool   `json:"orderLockStatus"`
	OrderIsSettlemented         bool   `json:"orderIsSettlemented"`
	OrderBuyerEvaluationStatus  uint   `json:"orderBuyerEvaluationStatus"`
	OrderSellerEvaluationStatus uint   `json:"orderSellerEvaluationStatus"`
	OrderBuyerHidden            bool   `json:"orderBuyerHidden"`
	OrderShopHidden             bool   `json:"orderShopHidden"`
	PaymentTypeId               uint   `json:"paymentTypeId"`
	OrderStateId                uint   `json:"orderStateId"`
	OrderIsReview               bool   `json:"orderIsReview"`
	OrderFinanceReview          bool   `json:"orderFinanceReview"`
	OrderIsPaid                 uint   `json:"orderIsPaid"`
	OrderIsOut                  uint   `json:"orderIsOut"`
	OrderIsShipped              uint   `json:"orderIsShipped"`
	OrderIsReceived             bool   `json:"orderIsReceived"`
	ChainId                     uint   `json:"chainId"`
	DeliveryTypeId              uint   `json:"deliveryTypeId"`
	OrderIsOffline              bool   `json:"orderIsOffline"`
	OrderExpressPrint           bool   `json:"orderExpressPrint"`
	ActivityId                  string `json:"activityId"`
	ActivityTypeId              string `json:"activityTypeId"`
	SalespersonId               uint   `json:"salespersonId"`
	OrderIsSync                 bool   `json:"orderIsSync"`
	StoreIsSelfsupport          bool   `json:"storeIsSelfsupport"`
	StoreType                   uint   `json:"storeType"`
	OrderErpId                  string `json:"orderErpId"`
	DistributorUserId           uint   `json:"distributorUserId"`
	OrderIsCb                   bool   `json:"orderIsCb"`
	OrderIsCbSync               bool   `json:"orderIsCbSync"`
	SrcOrderId                  string `json:"srcOrderId"`
	OrderIsTransfer             bool   `json:"orderIsTransfer"`
	OrderIsTransferNote         string `json:"orderIsTransferNote"`
	OrderFxIsSettlemented       bool   `json:"orderFxIsSettlemented"`
	OrderType                   uint   `json:"orderType"`
	OrderWithdrawConfirm        bool   `json:"orderWithdrawConfirm"`
	PaymentFormId               uint   `json:"paymentFormId"`
	CartTypeId                  uint   `json:"cartTypeId"`
	CardKindId                  uint   `json:"cardKindId"`
	CreateTime                  uint64 `json:"createTime"`
	UpdateTime                  uint64 `json:"updateTime"`
	Version                     uint   `json:"version"`
}

type OrderInfoAddRes struct {
	OrderId string `json:"orderId"`
}

type OrderInfoEditReq struct {
	g.Meta                      `path:"/api/order/info/edit" method:"POST" tags:"订单信息"`
	OrderId                     string `json:"orderId" v:"required#订单编号不能为空"`
	OrderTitle                  string `json:"orderTitle"`
	StoreId                     uint   `json:"storeId"`
	SubsiteId                   uint   `json:"subsiteId"`
	UserId                      uint   `json:"userId"`
	KindId                      uint   `json:"kindId"`
	OrderLockStatus             bool   `json:"orderLockStatus"`
	OrderIsSettlemented         bool   `json:"orderIsSettlemented"`
	OrderBuyerEvaluationStatus  uint   `json:"orderBuyerEvaluationStatus"`
	OrderSellerEvaluationStatus uint   `json:"orderSellerEvaluationStatus"`
	OrderBuyerHidden            bool   `json:"orderBuyerHidden"`
	OrderShopHidden             bool   `json:"orderShopHidden"`
	PaymentTypeId               uint   `json:"paymentTypeId"`
	OrderStateId                uint   `json:"orderStateId"`
	OrderIsReview               bool   `json:"orderIsReview"`
	OrderFinanceReview          bool   `json:"orderFinanceReview"`
	OrderIsPaid                 uint   `json:"orderIsPaid"`
	OrderIsOut                  uint   `json:"orderIsOut"`
	OrderIsShipped              uint   `json:"orderIsShipped"`
	OrderIsReceived             bool   `json:"orderIsReceived"`
	ChainId                     uint   `json:"chainId"`
	DeliveryTypeId              uint   `json:"deliveryTypeId"`
	OrderIsOffline              bool   `json:"orderIsOffline"`
	OrderExpressPrint           bool   `json:"orderExpressPrint"`
	ActivityId                  string `json:"activityId"`
	ActivityTypeId              string `json:"activityTypeId"`
	SalespersonId               uint   `json:"salespersonId"`
	OrderIsSync                 bool   `json:"orderIsSync"`
	StoreIsSelfsupport          bool   `json:"storeIsSelfsupport"`
	StoreType                   uint   `json:"storeType"`
	OrderErpId                  string `json:"orderErpId"`
	DistributorUserId           uint   `json:"distributorUserId"`
	OrderIsCb                   bool   `json:"orderIsCb"`
	OrderIsCbSync               bool   `json:"orderIsCbSync"`
	SrcOrderId                  string `json:"srcOrderId"`
	OrderIsTransfer             bool   `json:"orderIsTransfer"`
	OrderIsTransferNote         string `json:"orderIsTransferNote"`
	OrderFxIsSettlemented       bool   `json:"orderFxIsSettlemented"`
	OrderType                   uint   `json:"orderType"`
	OrderWithdrawConfirm        bool   `json:"orderWithdrawConfirm"`
	PaymentFormId               uint   `json:"paymentFormId"`
	CartTypeId                  uint   `json:"cartTypeId"`
	CardKindId                  uint   `json:"cardKindId"`
	CreateTime                  uint64 `json:"createTime"`
	UpdateTime                  uint64 `json:"updateTime"`
	Version                     uint   `json:"version"`
}

type OrderInfoEditRes struct {
	OrderId string `json:"orderId"`
}

type OrderInfoRemoveReq struct {
	g.Meta  `path:"/api/order/info/remove" method:"POST" tags:"订单信息"`
	OrderId string `json:"orderId" v:"required#订单编号不能为空"`
}

type OrderInfoRemoveRes struct{}
