// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// Role is the golang structure of table role for DAO operations like Where/Data.
type Role struct {
	g.Meta      `orm:"table:role, do:true"`
	RoleId      any         // 角色编号
	RoleName    any         // 角色名称
	Description any         // 角色描述
	CreatedTime *gtime.Time //
}
