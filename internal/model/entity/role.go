// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// Role is the golang structure for table role.
type Role struct {
	RoleId      uint        `json:"roleId"      orm:"role_id"      ` // 角色编号
	RoleName    string      `json:"roleName"    orm:"role_name"    ` // 角色名称
	Description string      `json:"description" orm:"description"  ` // 角色描述
	CreatedTime *gtime.Time `json:"createdTime" orm:"created_time" ` //
}
