package api

import "github.com/gogf/gf/v2/frame/g"

// OrderData 订单数据
type OrderData struct {
	ListReq   OrderDataListReq
	ListRes   OrderDataListRes
	AddReq    OrderDataAddReq
	AddRes    OrderDataAddRes
	EditReq   OrderDataEditReq
	EditRes   OrderDataEditRes
	RemoveReq OrderDataRemoveReq
	RemoveRes OrderDataRemoveRes
}

type OrderDataListReq struct {
	g.Meta  `path:"/api/order/data/list" method:"GET" tags:"订单数据"`
	OrderId string `json:"orderId"` // 订单编号
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

type OrderDataListRes struct {
	Items []OrderDataItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type OrderDataItem struct {
	OrderId                  string  `json:"orderId"`
	OrderDesc                string  `json:"orderDesc"`
	OrderDelayTime           uint    `json:"orderDelayTime"`
	DeliveryTypeId           uint    `json:"deliveryTypeId"`
	DeliveryTimeId           uint    `json:"deliveryTimeId"`
	DeliveryTime             int64   `json:"deliveryTime"`
	DeliveryIstimer          bool    `json:"deliveryIstimer"`
	OrderMessage             string  `json:"orderMessage"`
	OrderItemAmount          float64 `json:"orderItemAmount"`
	OrderDiscountAmount      float64 `json:"orderDiscountAmount"`
	OrderAdjustFee           float64 `json:"orderAdjustFee"`
	OrderPointsFee           float64 `json:"orderPointsFee"`
	OrderShippingFeeAmount   float64 `json:"orderShippingFeeAmount"`
	OrderShippingFee         float64 `json:"orderShippingFee"`
	VoucherId                uint    `json:"voucherId"`
	VoucherNumber            string  `json:"voucherNumber"`
	VoucherPrice             float64 `json:"voucherPrice"`
	RedpacketId              uint    `json:"redpacketId"`
	RedpacketNumber          string  `json:"redpacketNumber"`
	RedpacketPrice           float64 `json:"redpacketPrice"`
	OrderRedpacketPrice      float64 `json:"orderRedpacketPrice"`
	OrderResourceExt1        float64 `json:"orderResourceExt1"`
	OrderResourceExt2        float64 `json:"orderResourceExt2"`
	OrderResourceExt3        float64 `json:"orderResourceExt3"`
	TradePaymentMoney        float64 `json:"tradePaymentMoney"`
	TradePaymentRechargeCard float64 `json:"tradePaymentRechargeCard"`
	TradePaymentCredit       float64 `json:"tradePaymentCredit"`
	OrderRefundStatus        uint    `json:"orderRefundStatus"`
	OrderRefundAmount        float64 `json:"orderRefundAmount"`
	OrderRefundAgreeAmount   float64 `json:"orderRefundAgreeAmount"`
	OrderRefundAgreeCash     float64 `json:"orderRefundAgreeCash"`
	OrderRefundAgreePoints   float64 `json:"orderRefundAgreePoints"`
	OrderReturnStatus        uint    `json:"orderReturnStatus"`
	OrderReturnNum           uint    `json:"orderReturnNum"`
	OrderReturnIds           string  `json:"orderReturnIds"`
	OrderCommissionFee       float64 `json:"orderCommissionFee"`
	OrderCommissionFeeRefund float64 `json:"orderCommissionFeeRefund"`
	OrderPointsAdd           float64 `json:"orderPointsAdd"`
	OrderActivityData        string  `json:"orderActivityData"`
	OrderCancelIdentity      uint    `json:"orderCancelIdentity"`
	OrderCancelReason        string  `json:"orderCancelReason"`
	OrderCancelTime          string  `json:"orderCancelTime"`
	OrderBpAdd               uint    `json:"orderBpAdd"`
	OrderRebate              float64 `json:"orderRebate"`
	BuyerMobile              uint    `json:"buyerMobile"`
	BuyerContacter           string  `json:"buyerContacter"`
	ActivityManhuiId         string  `json:"activityManhuiId"`
	ActivityDoublePointsId   uint    `json:"activityDoublePointsId"`
	OrderDoublePointsAdd     float64 `json:"orderDoublePointsAdd"`
	ActivityVoucherId        string  `json:"activityVoucherId"`
	OrderActivityManhuiState uint    `json:"orderActivityManhuiState"`
	Version                  uint    `json:"version"`
}

type OrderDataAddReq struct {
	g.Meta                   `path:"/api/order/data/add" method:"POST" tags:"订单数据"`
	OrderId                  string  `json:"orderId" v:"required#订单编号不能为空"`
	OrderDesc                string  `json:"orderDesc"`
	OrderDelayTime           uint    `json:"orderDelayTime"`
	DeliveryTypeId           uint    `json:"deliveryTypeId"`
	DeliveryTimeId           uint    `json:"deliveryTimeId"`
	DeliveryTime             int64   `json:"deliveryTime"`
	DeliveryIstimer          bool    `json:"deliveryIstimer"`
	OrderMessage             string  `json:"orderMessage"`
	OrderItemAmount          float64 `json:"orderItemAmount"`
	OrderDiscountAmount      float64 `json:"orderDiscountAmount"`
	OrderAdjustFee           float64 `json:"orderAdjustFee"`
	OrderPointsFee           float64 `json:"orderPointsFee"`
	OrderShippingFeeAmount   float64 `json:"orderShippingFeeAmount"`
	OrderShippingFee         float64 `json:"orderShippingFee"`
	VoucherId                uint    `json:"voucherId"`
	VoucherNumber            string  `json:"voucherNumber"`
	VoucherPrice             float64 `json:"voucherPrice"`
	RedpacketId              uint    `json:"redpacketId"`
	RedpacketNumber          string  `json:"redpacketNumber"`
	RedpacketPrice           float64 `json:"redpacketPrice"`
	OrderRedpacketPrice      float64 `json:"orderRedpacketPrice"`
	OrderResourceExt1        float64 `json:"orderResourceExt1"`
	OrderResourceExt2        float64 `json:"orderResourceExt2"`
	OrderResourceExt3        float64 `json:"orderResourceExt3"`
	TradePaymentMoney        float64 `json:"tradePaymentMoney"`
	TradePaymentRechargeCard float64 `json:"tradePaymentRechargeCard"`
	TradePaymentCredit       float64 `json:"tradePaymentCredit"`
	OrderRefundStatus        uint    `json:"orderRefundStatus"`
	OrderRefundAmount        float64 `json:"orderRefundAmount"`
	OrderRefundAgreeAmount   float64 `json:"orderRefundAgreeAmount"`
	OrderRefundAgreeCash     float64 `json:"orderRefundAgreeCash"`
	OrderRefundAgreePoints   float64 `json:"orderRefundAgreePoints"`
	OrderReturnStatus        uint    `json:"orderReturnStatus"`
	OrderReturnNum           uint    `json:"orderReturnNum"`
	OrderReturnIds           string  `json:"orderReturnIds"`
	OrderCommissionFee       float64 `json:"orderCommissionFee"`
	OrderCommissionFeeRefund float64 `json:"orderCommissionFeeRefund"`
	OrderPointsAdd           float64 `json:"orderPointsAdd"`
	OrderActivityData        string  `json:"orderActivityData"`
	OrderCancelIdentity      uint    `json:"orderCancelIdentity"`
	OrderCancelReason        string  `json:"orderCancelReason"`
	OrderBpAdd               uint    `json:"orderBpAdd"`
	OrderRebate              float64 `json:"orderRebate"`
	BuyerMobile              uint    `json:"buyerMobile"`
	BuyerContacter           string  `json:"buyerContacter"`
	ActivityManhuiId         string  `json:"activityManhuiId"`
	ActivityDoublePointsId   uint    `json:"activityDoublePointsId"`
	OrderDoublePointsAdd     float64 `json:"orderDoublePointsAdd"`
	ActivityVoucherId        string  `json:"activityVoucherId"`
	OrderActivityManhuiState uint    `json:"orderActivityManhuiState"`
	Version                  uint    `json:"version"`
}

type OrderDataAddRes struct {
	OrderId string `json:"orderId"`
}

type OrderDataEditReq struct {
	g.Meta                   `path:"/api/order/data/edit" method:"POST" tags:"订单数据"`
	OrderId                  string  `json:"orderId" v:"required#订单编号不能为空"`
	OrderDesc                string  `json:"orderDesc"`
	OrderDelayTime           uint    `json:"orderDelayTime"`
	DeliveryTypeId           uint    `json:"deliveryTypeId"`
	DeliveryTimeId           uint    `json:"deliveryTimeId"`
	DeliveryTime             int64   `json:"deliveryTime"`
	DeliveryIstimer          bool    `json:"deliveryIstimer"`
	OrderMessage             string  `json:"orderMessage"`
	OrderItemAmount          float64 `json:"orderItemAmount"`
	OrderDiscountAmount      float64 `json:"orderDiscountAmount"`
	OrderAdjustFee           float64 `json:"orderAdjustFee"`
	OrderPointsFee           float64 `json:"orderPointsFee"`
	OrderShippingFeeAmount   float64 `json:"orderShippingFeeAmount"`
	OrderShippingFee         float64 `json:"orderShippingFee"`
	VoucherId                uint    `json:"voucherId"`
	VoucherNumber            string  `json:"voucherNumber"`
	VoucherPrice             float64 `json:"voucherPrice"`
	RedpacketId              uint    `json:"redpacketId"`
	RedpacketNumber          string  `json:"redpacketNumber"`
	RedpacketPrice           float64 `json:"redpacketPrice"`
	OrderRedpacketPrice      float64 `json:"orderRedpacketPrice"`
	OrderResourceExt1        float64 `json:"orderResourceExt1"`
	OrderResourceExt2        float64 `json:"orderResourceExt2"`
	OrderResourceExt3        float64 `json:"orderResourceExt3"`
	TradePaymentMoney        float64 `json:"tradePaymentMoney"`
	TradePaymentRechargeCard float64 `json:"tradePaymentRechargeCard"`
	TradePaymentCredit       float64 `json:"tradePaymentCredit"`
	OrderRefundStatus        uint    `json:"orderRefundStatus"`
	OrderRefundAmount        float64 `json:"orderRefundAmount"`
	OrderRefundAgreeAmount   float64 `json:"orderRefundAgreeAmount"`
	OrderRefundAgreeCash     float64 `json:"orderRefundAgreeCash"`
	OrderRefundAgreePoints   float64 `json:"orderRefundAgreePoints"`
	OrderReturnStatus        uint    `json:"orderReturnStatus"`
	OrderReturnNum           uint    `json:"orderReturnNum"`
	OrderReturnIds           string  `json:"orderReturnIds"`
	OrderCommissionFee       float64 `json:"orderCommissionFee"`
	OrderCommissionFeeRefund float64 `json:"orderCommissionFeeRefund"`
	OrderPointsAdd           float64 `json:"orderPointsAdd"`
	OrderActivityData        string  `json:"orderActivityData"`
	OrderCancelIdentity      uint    `json:"orderCancelIdentity"`
	OrderCancelReason        string  `json:"orderCancelReason"`
	OrderBpAdd               uint    `json:"orderBpAdd"`
	OrderRebate              float64 `json:"orderRebate"`
	BuyerMobile              uint    `json:"buyerMobile"`
	BuyerContacter           string  `json:"buyerContacter"`
	ActivityManhuiId         string  `json:"activityManhuiId"`
	ActivityDoublePointsId   uint    `json:"activityDoublePointsId"`
	OrderDoublePointsAdd     float64 `json:"orderDoublePointsAdd"`
	ActivityVoucherId        string  `json:"activityVoucherId"`
	OrderActivityManhuiState uint    `json:"orderActivityManhuiState"`
	Version                  uint    `json:"version"`
}

type OrderDataEditRes struct {
	OrderId string `json:"orderId"`
}

type OrderDataRemoveReq struct {
	g.Meta  `path:"/api/order/data/remove" method:"POST" tags:"订单数据"`
	OrderId string `json:"orderId" v:"required#订单编号不能为空"`
}

type OrderDataRemoveRes struct{}
