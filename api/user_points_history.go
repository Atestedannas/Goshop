package api

import "github.com/gogf/gf/v2/frame/g"

// 用户积分历史模块：记录用户获取/消费积分流水
type UserPointsHistory struct {
	List    UserPointsHistoryListReq
	ListRes UserPointsHistoryListRes
}

// --- 查询指定用户的积分历史（分页） ---
type UserPointsHistoryListReq struct {
	g.Meta `path:"/api/user/points/list" method:"GET" tags:"积分历史"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserPointsHistoryListRes struct {
	Items []UserPointsHistoryItem `json:"items"`
	Total int                     `json:"total"`
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
}

type UserPointsHistoryItem struct {
	PointsLogId     uint64  `json:"pointsLogId"`
	PointsKindId    uint    `json:"pointsKindId"`
	PointsTypeId    uint    `json:"pointsTypeId"`
	UserId          uint    `json:"userId"`
	PointsLogPoints float64 `json:"pointsLogPoints"`
	UserPoints      float64 `json:"userPoints"`
	PointsLogTime   int64   `json:"pointsLogTime"`
	PointsLogDesc   string  `json:"pointsLogDesc"`
	StoreId         uint    `json:"storeId"`
	PointsLogDate   string  `json:"pointsLogDate"`
	UserIdOther     uint    `json:"userIdOther"`
	PointsLogState  int     `json:"pointsLogState"`
	ExtId           string  `json:"extId"`
}
