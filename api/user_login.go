package api

import "github.com/gogf/gf/v2/frame/g"

// 用户登录信息模块：管理用户的登录状态及注册信息
type UserLogin struct {
	List    UserLoginListReq
	ListRes UserLoginListRes
	Get     UserLoginGetReq
	GetRes  UserLoginGetRes
}

// --- 列出所有用户登录信息（分页） ---
type UserLoginListReq struct {
	g.Meta `path:"/api/user/login/list" method:"GET" tags:"登录信息"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserLoginListRes struct {
	Items []UserLoginItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type UserLoginItem struct {
	UserId            uint   `json:"userId"`
	UserActiveTime    uint64 `json:"userActiveTime"`
	UserRegIp         string `json:"userRegIp"`
	UserRegDate       string `json:"userRegDate"`
	UserRegTime       uint64 `json:"userRegTime"`
	UserCountLogin    uint   `json:"userCountLogin"`
	UserLastloginIp   string `json:"userLastloginIp"`
	UserLastloginTime uint64 `json:"userLastloginTime"`
	UserClientid      string `json:"userClientid"`
}

// --- 查询指定用户的登录信息 ---
type UserLoginGetReq struct {
	g.Meta `path:"/api/user/login/get" method:"GET" tags:"登录信息"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
}

type UserLoginGetRes struct {
	UserLoginItem
}
