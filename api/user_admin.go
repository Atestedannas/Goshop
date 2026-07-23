package api

import "github.com/gogf/gf/v2/frame/g"

// UserAdmin 管理员 API
type UserAdmin struct {
	List      UserAdminListReq
	ListRes   UserAdminListRes
	Add       UserAdminAddReq
	AddRes    UserAdminAddRes
	Edit      UserAdminEditReq
	EditRes   UserAdminEditRes
	Remove    UserAdminRemoveReq
	RemoveRes UserAdminRemoveRes
}

// --- 列表 ---
type UserAdminListReq struct {
	g.Meta `path:"/api/user/admin/list" method:"GET" tags:"管理员"`
	Page   int `json:"page" d:"1"`
	Size   int `json:"size" d:"20"`
}

type UserAdminListRes struct {
	Items []UserAdminItem `json:"items"`
	Total int             `json:"total"`
	Page  int             `json:"page"`
	Size  int             `json:"size"`
}

type UserAdminItem struct {
	UserId           uint   `json:"userId"`
	UserRoleId       uint   `json:"userRoleId"`
	UserAdminCtime   string `json:"userAdminCtime"`
	UserAdminUtime   string `json:"userAdminUtime"`
	UserIsSuperadmin int    `json:"userIsSuperadmin"`
	RoleId           uint   `json:"roleId"`
	ChainId          uint   `json:"chainId"`
	StoreId          uint   `json:"storeId"`
}

// --- 新增 ---
type UserAdminAddReq struct {
	g.Meta           `path:"/api/user/admin/add" method:"POST" tags:"管理员"`
	UserId           uint `json:"userId" v:"required#用户ID不能为空"`
	UserRoleId       uint `json:"userRoleId" d:"0"`
	UserIsSuperadmin int  `json:"userIsSuperadmin" d:"0"`
	RoleId           uint `json:"roleId" d:"0"`
	ChainId          uint `json:"chainId" d:"0"`
	StoreId          uint `json:"storeId" d:"0"`
}

type UserAdminAddRes struct{}

// --- 编辑 ---
type UserAdminEditReq struct {
	g.Meta           `path:"/api/user/admin/edit" method:"POST" tags:"管理员"`
	UserId           uint `json:"userId" v:"required#用户ID不能为空"`
	UserRoleId       uint `json:"userRoleId"`
	UserIsSuperadmin int  `json:"userIsSuperadmin"`
	RoleId           uint `json:"roleId"`
	ChainId          uint `json:"chainId"`
	StoreId          uint `json:"storeId"`
}

type UserAdminEditRes struct{}

// --- 删除 ---
type UserAdminRemoveReq struct {
	g.Meta `path:"/api/user/admin/remove" method:"POST" tags:"管理员"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
}

type UserAdminRemoveRes struct{}
