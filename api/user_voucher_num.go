package api

import "github.com/gogf/gf/v2/frame/g"

// 用户优惠券领取数量模块：记录用户每个活动的领取数量
type UserVoucherNum struct {
	List    UserVoucherNumListReq
	ListRes UserVoucherNumListRes
	Get     UserVoucherNumGetReq
	GetRes  UserVoucherNumGetRes
}

// --- 查询指定用户的所有领取记录 ---
type UserVoucherNumListReq struct {
	g.Meta `path:"/api/user/voucher/num/list" method:"GET" tags:"优惠券领取数量"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
}

type UserVoucherNumListRes struct {
	Items []UserVoucherNumItem `json:"items"`
}

type UserVoucherNumItem struct {
	UvnId      int  `json:"uvnId"`
	ActivityId uint `json:"activityId"`
	UserId     uint `json:"userId"`
	UvnNum     uint `json:"uvnNum"`
	Version    uint `json:"version"`
}

// --- 查询指定用户某活动的领取数量 ---
type UserVoucherNumGetReq struct {
	g.Meta     `path:"/api/user/voucher/num/get" method:"GET" tags:"优惠券领取数量"`
	ActivityId uint `json:"activityId" v:"required#活动ID不能为空"`
}

type UserVoucherNumGetRes struct {
	UvnId      int  `json:"uvnId"`
	ActivityId uint `json:"activityId"`
	UserId     uint `json:"userId"`
	UvnNum     uint `json:"uvnNum"`
	Version    uint `json:"version"`
}
