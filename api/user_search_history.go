package api

import "github.com/gogf/gf/v2/frame/g"

// UserSearchHistory 用户搜索历史 API
type UserSearchHistory struct {
	List      UserSearchHistoryListReq
	ListRes   UserSearchHistoryListRes
	Add       UserSearchHistoryAddReq
	AddRes    UserSearchHistoryAddRes
	Remove    UserSearchHistoryRemoveReq
	RemoveRes UserSearchHistoryRemoveRes
	Clear     UserSearchHistoryClearReq
	ClearRes  UserSearchHistoryClearRes
}

// --- 列表 ---
type UserSearchHistoryListReq struct {
	g.Meta `path:"/api/user/search/list" method:"GET" tags:"搜索历史"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
	Page   int  `json:"page" d:"1"`
	Size   int  `json:"size" d:"20"`
}

type UserSearchHistoryListRes struct {
	Items []UserSearchHistoryItem `json:"items"`
	Total int                     `json:"total"`
	Page  int                     `json:"page"`
	Size  int                     `json:"size"`
}

type UserSearchHistoryItem struct {
	SearchId        string `json:"searchId"`
	SearchKeyword   string `json:"searchKeyword"`
	SearchCharIndex string `json:"searchCharIndex"`
	SearchNums      uint   `json:"searchNums"`
	UserId          uint   `json:"userId"`
	SearchTime      string `json:"searchTime"`
	Version         uint   `json:"version"`
}

// --- 删除 ---
type UserSearchHistoryRemoveReq struct {
	g.Meta   `path:"/api/user/search/remove" method:"POST" tags:"搜索历史"`
	SearchId string `json:"searchId" v:"required#搜索记录ID不能为空"`
}

type UserSearchHistoryRemoveRes struct{}

// --- 清空 ---
type UserSearchHistoryClearReq struct {
	g.Meta `path:"/api/user/search/clear" method:"POST" tags:"搜索历史"`
}

type UserSearchHistoryClearRes struct{}

// --- 新增搜索记录 ---
type UserSearchHistoryAddReq struct {
	g.Meta        `path:"/api/user/search/add" method:"POST" tags:"搜索历史"`
	SearchKeyword string `json:"searchKeyword" v:"required#搜索关键词不能为空"`
}

type UserSearchHistoryAddRes struct{}
