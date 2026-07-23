package api

import "github.com/gogf/gf/v2/frame/g"

// 用户登录历史模块：记录用户每次登录的日志
type UserLoginHistory struct {
	List    UserLoginHistoryListReq
	ListRes UserLoginHistoryListRes
}

// --- 查询指定用户的登录历史（分页） ---
type UserLoginHistoryListReq struct {
	g.Meta `path:"/api/user/login/history/list" method:"GET" tags:"登录历史"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserLoginHistoryListRes struct {
	Items []UserLoginHistoryItem `json:"items"`
	Total int                    `json:"total"`
	Page  int                    `json:"page"`
	Size  int                    `json:"size"`
}

type UserLoginHistoryItem struct {
	UserLoginHistoryId uint   `json:"userLoginHistoryId"`
	UserId             uint   `json:"userId"`
	UserAccount        string `json:"userAccount"`
	UserLoginIp        string `json:"userLoginIp"`
	UserLoginTime      uint64 `json:"userLoginTime"`
	UserLoginState     int    `json:"userLoginState"`
}
