// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAdmin is the golang structure for table user_admin.
type UserAdmin struct {
	UserId           uint        `json:"userId"           orm:"user_id"            ` // 用户编号
	UserRoleId       uint        `json:"userRoleId"       orm:"user_role_id"       ` // 角色ID
	UserAdminCtime   *gtime.Time `json:"userAdminCtime"   orm:"user_admin_ctime"   ` // 创建时间
	UserAdminUtime   *gtime.Time `json:"userAdminUtime"   orm:"user_admin_utime"   ` // 更新时间
	UserIsSuperadmin uint        `json:"userIsSuperadmin" orm:"user_is_superadmin" ` // 是否超管: 0-否 1-是
	RoleId           uint        `json:"roleId"           orm:"role_id"            ` // 角色编号
	ChainId          uint        `json:"chainId"          orm:"chain_id"           ` // 所属门店
	StoreId          uint        `json:"storeId"          orm:"store_id"           ` // 店铺编号
}
