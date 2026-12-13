package api

import "github.com/gogf/gf/v2/frame/g"

type UserRole struct {
	ListReq   UserRoleListReq
	ListRes   UserRoleListRes
	AssignReq UserRoleAssignReq
	AssignRes UserRoleAssignRes
	RemoveReq UserRoleRemoveReq
	RemoveRes UserRoleRemoveRes
}

// --- 查询用户拥有的角色 ---
type UserRoleListReq struct {
	g.Meta `path:"/api/user/role/list" method:"GET" tags:"用户角色管理"`
	UserId uint `json:"user_id" v:"required#用户ID不能为空"`
}
type UserRoleListRes struct {
	Roles []RoleItem `json:"roles"`
}

// --- 为用户分配角色（多角色并集）---
type UserRoleAssignReq struct {
	g.Meta  `path:"/api/user/role/assign" method:"POST" tags:"用户角色管理"`
	UserId  uint   `json:"user_id" v:"required#用户ID不能为空"`
	RoleIds []uint `json:"role_ids" v:"required#角色列表不能为空"`
}
type UserRoleAssignRes struct{}

// --- 移除用户的单个角色 ---
type UserRoleRemoveReq struct {
	g.Meta `path:"/api/user/role/remove" method:"POST" tags:"用户角色管理"`
	UserId uint `json:"user_id" v:"required#用户ID不能为空"`
	RoleId uint `json:"role_id" v:"required#角色ID不能为空"`
}
type UserRoleRemoveRes struct{}
