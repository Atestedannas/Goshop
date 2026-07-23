package api

import "github.com/gogf/gf/v2/frame/g"

// 用户经验历史模块：记录用户获取/消耗经验流水
type UserExpHistory struct {
	List    UserExpHistoryListReq
	ListRes UserExpHistoryListRes
}

// --- 查询指定用户的经验历史（分页） ---
type UserExpHistoryListReq struct {
	g.Meta `path:"/api/user/exp/list" method:"GET" tags:"经验历史"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserExpHistoryListRes struct {
	Items []UserExpHistoryItem `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Size  int                  `json:"size"`
}

type UserExpHistoryItem struct {
	ExpLogId    uint   `json:"expLogId"`
	ExpKindId   uint   `json:"expKindId"`
	ExpTypeId   uint   `json:"expTypeId"`
	UserId      uint   `json:"userId"`
	ExpLogValue uint   `json:"expLogValue"`
	UserExp     uint   `json:"userExp"`
	ExpLogTime  string `json:"expLogTime"`
	ExpLogDesc  string `json:"expLogDesc"`
	StoreId     uint   `json:"storeId"`
	ExpLogDate  string `json:"expLogDate"`
}
