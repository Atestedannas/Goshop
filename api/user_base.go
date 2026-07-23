package api

import "github.com/gogf/gf/v2/frame/g"

// 用户认证基础模块：管理用户账号密码及盐值
type UserBase struct {
	List      UserBaseListReq
	ListRes   UserBaseListRes
	Get       UserBaseGetReq
	GetRes    UserBaseGetRes
	Update    UserBaseUpdateReq
	UpdateRes UserBaseUpdateRes
}

// --- 列出所有用户认证信息（分页） ---
type UserBaseListReq struct {
	g.Meta `path:"/api/user/base/list" method:"GET" tags:"用户认证"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserBaseListRes struct {
	Items []UserBaseItem `json:"items"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
}

type UserBaseItem struct {
	UserId       uint   `json:"userId"`
	UserAccount  string `json:"userAccount"`
	UserPassword string `json:"userPassword"`
	UserSalt     string `json:"userSalt"`
}

// --- 查询指定用户的认证信息 ---
type UserBaseGetReq struct {
	g.Meta `path:"/api/user/base/get" method:"GET" tags:"用户认证"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
}

type UserBaseGetRes struct {
	UserBaseItem
}

// --- 修改用户密码 ---
type UserBaseUpdateReq struct {
	g.Meta       `path:"/api/user/base/update" method:"POST" tags:"用户认证"`
	UserId       uint   `json:"userId" v:"required#用户ID不能为空"`
	UserPassword string `json:"userPassword" v:"required#密码不能为空"`
	UserSalt     string `json:"userSalt" v:"required#盐值不能为空"`
}

type UserBaseUpdateRes struct{}
