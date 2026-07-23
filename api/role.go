package api

import (
	"github.com/gogf/gf/v2/frame/g"
	"goshop/internal/model/entity"
)

type Role struct {
	ListReq     RoleListReq
	ListRes     RoleListRes
	DetailReq   RoleDetailReq
	DetailRes   RoleDetailRes
	CreateReq   RoleCreateReq
	CreateRes   RoleCreateRes
	UpdateReq   RoleUpdateReq
	UpdateRes   RoleUpdateRes
	DeleteReq   RoleDeleteReq
	DeleteRes   RoleDeleteRes
	PermListReq RolePermListReq
	PermListRes RolePermListRes
	AssignReq   RoleAssignReq
	AssignRes   RoleAssignRes
	PermOptReq  RolePermOptReq
	PermOptRes  RolePermOptRes
}

// PermItem 权限策略项（Casbin policy: path + method）
type PermItem struct {
	Path   string `json:"path" v:"required"`
	Method string `json:"method" v:"required"`
}

// --- List ---
type RoleListReq struct {
	g.Meta `path:"/api/role/list" method:"GET" tags:"角色管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"10"`
}
type RoleListRes struct {
	List  []entity.Role `json:"list"`
	Total int           `json:"total"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
}

// --- Detail ---
type RoleDetailReq struct {
	g.Meta `path:"/api/role/detail" method:"GET" tags:"角色管理"`
	Id     uint `json:"id" v:"required#角色ID不能为空"`
}
type RoleDetailRes struct {
	Item entity.Role `json:"item"`
}

// --- Create ---
type RoleCreateReq struct {
	g.Meta      `path:"/api/role/create" method:"POST" tags:"角色管理"`
	RoleName    string `json:"role_name" v:"required#角色名不能为空"`
	Description string `json:"description"`
}
type RoleCreateRes struct {
	RoleId uint `json:"role_id"`
}

// --- Update ---
type RoleUpdateReq struct {
	g.Meta      `path:"/api/role/update" method:"PUT" tags:"角色管理"`
	Id          uint   `json:"id" v:"required#角色ID不能为空"`
	RoleName    string `json:"role_name" v:"required#角色名不能为空"`
	Description string `json:"description"`
}
type RoleUpdateRes struct{}

// --- Delete ---
type RoleDeleteReq struct {
	g.Meta `path:"/api/role/delete" method:"DELETE" tags:"角色管理"`
	Id     uint `json:"id" v:"required#角色ID不能为空"`
}
type RoleDeleteRes struct{}

// --- 角色权限列表 ---
type RolePermListReq struct {
	g.Meta `path:"/api/role/perm/list" method:"GET" tags:"角色管理"`
	Id     uint `json:"id" v:"required#角色ID不能为空"`
}
type RolePermListRes struct {
	List []PermItem `json:"list"`
}

// --- 分配权限 ---
type RoleAssignReq struct {
	g.Meta `path:"/api/role/perm/assign" method:"POST" tags:"角色管理"`
	Id     uint       `json:"id" v:"required#角色ID不能为空"`
	Perms  []PermItem `json:"perms" v:"required#权限列表不能为空"`
}
type RoleAssignRes struct{}

// --- 系统权限目录（所有可分配路由） ---
type RolePermOptReq struct {
	g.Meta `path:"/api/role/perm/options" method:"GET" tags:"角色管理"`
}
type RolePermOptRes struct {
	List []PermItem `json:"list"`
}
