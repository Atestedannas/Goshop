package api

import "github.com/gogf/gf/v2/frame/g"

// RoleItem 角色信息（sys_role）
type RoleItem struct {
	RoleId      uint   `json:"roleId"`
	RoleCode    string `json:"roleCode"`
	RoleName    string `json:"roleName"`
	DataScope   int    `json:"dataScope"` // 1全部 2本部门 3仅本人 4自定义
	DeptId      uint   `json:"deptId"`
	Description string `json:"description"`
	IsBuiltin   int    `json:"isBuiltin"`
	Sort        int    `json:"sort"`
	Status      int    `json:"status"`
	MenuCount   int    `json:"menuCount"` // 已绑定权限资源数
	UserCount   int    `json:"userCount"` // 关联用户数
	CreatedTime int64  `json:"createdTime"`
}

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
}

// --- List ---
type RoleListReq struct {
	g.Meta `path:"/api/role/list" method:"GET" tags:"角色管理"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"10"`
}
type RoleListRes struct {
	List  []RoleItem `json:"list"`
	Total int        `json:"total"`
	Page  int        `json:"page"`
	Size  int        `json:"size"`
}

// --- Detail ---
type RoleDetailReq struct {
	g.Meta `path:"/api/role/detail" method:"GET" tags:"角色管理"`
	Id     uint `json:"id" v:"required#角色ID不能为空"`
}
type RoleDetailRes struct {
	Item RoleItem `json:"item"`
}

// --- Create ---
type RoleCreateReq struct {
	g.Meta      `path:"/api/role/create" method:"POST" tags:"角色管理"`
	RoleCode    string `json:"role_code" v:"required#角色编码不能为空"`
	RoleName    string `json:"role_name" v:"required#角色名不能为空"`
	DataScope   int    `json:"data_scope" d:"3"`
	DeptId      uint   `json:"dept_id" d:"0"`
	Description string `json:"description"`
	Sort        int    `json:"sort" d:"0"`
}
type RoleCreateRes struct {
	RoleId uint `json:"role_id"`
}

// --- Update ---
type RoleUpdateReq struct {
	g.Meta      `path:"/api/role/update" method:"PUT" tags:"角色管理"`
	Id          uint   `json:"id" v:"required#角色ID不能为空"`
	RoleName    string `json:"role_name" v:"required#角色名不能为空"`
	DataScope   int    `json:"data_scope" d:"3"`
	DeptId      uint   `json:"dept_id" d:"0"`
	Description string `json:"description"`
	Sort        int    `json:"sort" d:"0"`
}
type RoleUpdateRes struct{}

// --- Delete ---
type RoleDeleteReq struct {
	g.Meta `path:"/api/role/delete" method:"DELETE" tags:"角色管理"`
	Id     uint `json:"id" v:"required#角色ID不能为空"`
}
type RoleDeleteRes struct{}

// --- 角色已绑定资源 ---
type RolePermListReq struct {
	g.Meta `path:"/api/role/perm/list" method:"GET" tags:"角色管理"`
	Id     uint `json:"id" v:"required#角色ID不能为空"`
}
type RolePermListRes struct {
	MenuIds []uint          `json:"menuIds"`
	Menus   []SysMenuSimple `json:"menus"`
}

// --- 分配权限：提交 menu_ids 列表 ---
type RoleAssignReq struct {
	g.Meta  `path:"/api/role/perm/assign" method:"POST" tags:"角色管理"`
	Id      uint   `json:"id" v:"required#角色ID不能为空"`
	MenuIds []uint `json:"menu_ids" v:"required#权限列表不能为空"`
}
type RoleAssignRes struct{}
