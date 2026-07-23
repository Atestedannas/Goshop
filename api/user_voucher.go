package api

import "github.com/gogf/gf/v2/frame/g"

// UserVoucher 用户优惠券 API
type UserVoucher struct {
	List      UserVoucherListReq
	ListRes   UserVoucherListRes
	Remove    UserVoucherRemoveReq
	RemoveRes UserVoucherRemoveRes
}

// --- 列表 ---
type UserVoucherListReq struct {
	g.Meta         `path:"/api/user/voucher/list" method:"GET" tags:"用户优惠券"`
	VoucherStateId uint `json:"voucherStateId"` // 状态筛选：1501-未用;1502-已用;1503-过期;1504-收回
	Page           int  `json:"page" d:"1"`
	Size           int  `json:"size" d:"20"`
}

type UserVoucherListRes struct {
	Items []UserVoucherItem `json:"items"`
	Total int               `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

type UserVoucherItem struct {
	UserVoucherId    uint    `json:"userVoucherId"`
	ActivityId       uint    `json:"activityId"`
	ActivityName     string  `json:"activityName"`
	VoucherStateId   uint    `json:"voucherStateId"`
	UserId           uint    `json:"userId"`
	OrderId          string  `json:"orderId"`
	VoucherPrice     float64 `json:"voucherPrice"`
	VoucherSubtotal  float64 `json:"voucherSubtotal"`
	VoucherStartDate int64   `json:"voucherStartDate"`
	VoucherEndDate   int64   `json:"voucherEndDate"`
	StoreId          uint    `json:"storeId"`
	ItemId           string  `json:"itemId"`
	VoucherType      uint    `json:"voucherType"`
	WriteoffCode     string  `json:"writeoffCode"`
}

// --- 删除 ---
type UserVoucherRemoveReq struct {
	g.Meta        `path:"/api/user/voucher/remove" method:"POST" tags:"用户优惠券"`
	UserVoucherId uint `json:"userVoucherId" v:"required#优惠券ID不能为空"`
}

type UserVoucherRemoveRes struct{}
