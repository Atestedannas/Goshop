package api

import "github.com/gogf/gf/v2/frame/g"

// PayNotify 支付回调
type PayNotify struct {
	Notify    PayNotifyReq
	NotifyRes PayNotifyRes
}

// --- 支付回调通知 ---
type PayNotifyReq struct {
	g.Meta        `path:"/api/pay/notify" method:"POST" tags:"支付回调"`
	OrderId       string  `json:"orderId" v:"required#订单编号不能为空"`
	TransactionId string  `json:"transactionId" v:"required#交易流水号不能为空"`
	PayAmount     float64 `json:"payAmount" v:"required#支付金额不能为空"`
	PayStatus     int     `json:"payStatus" v:"required#支付状态不能为空"` // 1=成功 2=失败
	PayTime       string  `json:"payTime"`
}

type PayNotifyRes struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
