package api

import "github.com/gogf/gf/v2/frame/g"

// 用户支付密码模块：管理用户支付密码
type UserPay struct {
	Get       UserPayGetReq
	GetRes    UserPayGetRes
	Set       UserPaySetReq
	SetRes    UserPaySetRes
	Remove    UserPayRemoveReq
	RemoveRes UserPayRemoveRes
}

// --- 查询指定用户的支付密码是否存在（返回是否存在，不返回明文） ---
type UserPayGetReq struct {
	g.Meta `path:"/api/user/pay/get" method:"GET" tags:"支付密码"`
}

type UserPayGetRes struct {
	Exists bool `json:"exists"`
}

// --- 设置/修改支付密码 ---
type UserPaySetReq struct {
	g.Meta        `path:"/api/user/pay/set" method:"POST" tags:"支付密码"`
	UserPayPasswd string `json:"userPayPasswd" v:"required#支付密码不能为空"`
	UserPaySalt   string `json:"userPaySalt" v:"required#盐值不能为空"`
}

type UserPaySetRes struct{}

// --- 删除支付密码 ---
type UserPayRemoveReq struct {
	g.Meta `path:"/api/user/pay/remove" method:"POST" tags:"支付密码"`
}

type UserPayRemoveRes struct{}
