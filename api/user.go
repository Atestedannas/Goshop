package api

import (
	"goshop/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type User struct {
	RegisterReq UserRegisterReq
	RegisterRes UserRegisterRes
	LoginReq    UserLoginReq
	LoginRes    UserLoginRes
	InfoReq     UserInfoReq
	InfoRes     UserInfoRes
}

// --- 注册 ---
type UserRegisterReq struct {
	g.Meta   `path:"/api/user/register" method:"POST" tags:"用户"`
	Account  string `json:"account" v:"required#账号不能为空"`
	Password string `json:"password" v:"required#密码不能为空"`
	Nickname string `json:"nickname" v:"required#昵称不能为空"`
}

type UserRegisterRes struct {
	UserId uint `json:"user_id"`
}

// --- 登录 ---
type UserLoginReq struct {
	g.Meta   `path:"/api/user/login" method:"POST" tags:"用户"`
	Account  string `json:"account" v:"required#账号不能为空"`
	Password string `json:"password" v:"required#密码不能为空"`
}

type UserLoginRes struct {
	UserInfo entity.UserBase `json:"user_info"`
	Token    string          `json:"token"`
}

// --- 用户信息 ---
type UserInfoReq struct {
	g.Meta `path:"/api/user/info" method:"GET" tags:"用户"`
}

type UserInfoRes struct {
	UserInfo entity.UserBase `json:"user_info"`
}
