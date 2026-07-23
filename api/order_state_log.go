package api

import "github.com/gogf/gf/v2/frame/g"

// OrderStateLog 订单状态日志
type OrderStateLog struct {
	ListReq   OrderStateLogListReq
	ListRes   OrderStateLogListRes
	AddReq    OrderStateLogAddReq
	AddRes    OrderStateLogAddRes
	EditReq   OrderStateLogEditReq
	EditRes   OrderStateLogEditRes
	RemoveReq OrderStateLogRemoveReq
	RemoveRes OrderStateLogRemoveRes
}

type OrderStateLogListReq struct {
	g.Meta  `path:"/api/order/state_log/list" method:"GET" tags:"订单状态日志"`
	OrderId string `json:"orderId"` // 订单编号
	Page    int    `json:"page" d:"1"`
	Size    int    `json:"size" d:"20"`
}

type OrderStateLogListRes struct {
	Items []OrderStateLogItem `json:"items"`
	Total int                 `json:"total"`
	Page  int                 `json:"page"`
	Size  int                 `json:"size"`
}

type OrderStateLogItem struct {
	OrderStateLogId  uint   `json:"orderStateLogId"`  // 状态编号
	OrderId          string `json:"orderId"`          // 订单编号
	OrderStateId     uint   `json:"orderStateId"`     // 订单状态
	OrderStatePreId  uint   `json:"orderStatePreId"`  // 上一状态
	OrderStateType   string `json:"orderStateType"`   // 操作类别
	UserId           uint   `json:"userId"`           // 操作用户
	UserAccount      string `json:"userAccount"`      // 操作账号
	OrderStateNote   string `json:"orderStateNote"`   // 操作备注
	OrderStateTime   string `json:"orderStateTime"`   // 操作时间
	OrderStateIsSync bool   `json:"orderStateIsSync"` // 是否同步
}

type OrderStateLogAddReq struct {
	g.Meta           `path:"/api/order/state_log/add" method:"POST" tags:"订单状态日志"`
	OrderId          string `json:"orderId" v:"required#订单编号不能为空"`
	OrderStateId     uint   `json:"orderStateId"`
	OrderStatePreId  uint   `json:"orderStatePreId"`
	OrderStateType   string `json:"orderStateType"`
	UserId           uint   `json:"userId"`
	UserAccount      string `json:"userAccount"`
	OrderStateNote   string `json:"orderStateNote"`
	OrderStateTime   string `json:"orderStateTime"`
	OrderStateIsSync bool   `json:"orderStateIsSync"`
}

type OrderStateLogAddRes struct {
	OrderStateLogId uint `json:"orderStateLogId"`
}

type OrderStateLogEditReq struct {
	g.Meta           `path:"/api/order/state_log/edit" method:"POST" tags:"订单状态日志"`
	OrderStateLogId  uint   `json:"orderStateLogId" v:"required#编号不能为空"`
	OrderId          string `json:"orderId"`
	OrderStateId     uint   `json:"orderStateId"`
	OrderStatePreId  uint   `json:"orderStatePreId"`
	OrderStateType   string `json:"orderStateType"`
	UserId           uint   `json:"userId"`
	UserAccount      string `json:"userAccount"`
	OrderStateNote   string `json:"orderStateNote"`
	OrderStateTime   string `json:"orderStateTime"`
	OrderStateIsSync bool   `json:"orderStateIsSync"`
}

type OrderStateLogEditRes struct {
	OrderStateLogId uint `json:"orderStateLogId"`
}

type OrderStateLogRemoveReq struct {
	g.Meta          `path:"/api/order/state_log/remove" method:"POST" tags:"订单状态日志"`
	OrderStateLogId uint `json:"orderStateLogId" v:"required#编号不能为空"`
}

type OrderStateLogRemoveRes struct{}
