package api

import "github.com/gogf/gf/v2/frame/g"

// UserBindConnect 用户绑定 API
type UserBindConnect struct {
	List      UserBindConnectListReq
	ListRes   UserBindConnectListRes
	Remove    UserBindConnectRemoveReq
	RemoveRes UserBindConnectRemoveRes
}

// --- 列表 ---
type UserBindConnectListReq struct {
	g.Meta `path:"/api/user/bind/list" method:"GET" tags:"绑定连接"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
	Page   int  `json:"page" d:"1"`
	Size   int  `json:"size" d:"20"`
}

type UserBindConnectListRes struct {
	Items []UserBindConnectItem `json:"items"`
	Total int                   `json:"total"`
	Page  int                   `json:"page"`
	Size  int                   `json:"size"`
}

type UserBindConnectItem struct {
	BindId       string `json:"bindId"`
	BindType     uint   `json:"bindType"`
	UserId       uint   `json:"userId"`
	BindTime     string `json:"bindTime"`
	BindNickname string `json:"bindNickname"`
	BindIcon     string `json:"bindIcon"`
	BindOpenid   string `json:"bindOpenid"`
	BindUnionid  string `json:"bindUnionid"`
	BindActive   int    `json:"bindActive"`
}

// --- 删除 ---
type UserBindConnectRemoveReq struct {
	g.Meta `path:"/api/user/bind/remove" method:"POST" tags:"绑定连接"`
	BindId string `json:"bindId" v:"required#绑定ID不能为空"`
}

type UserBindConnectRemoveRes struct{}
