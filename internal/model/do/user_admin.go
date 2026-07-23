// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAdmin is the golang structure of table user_admin for DAO operations like Where/Data.
type UserAdmin struct {
	g.Meta           `orm:"table:user_admin, do:true"`
	UserId           any         // 用户编号
	UserRoleId       any         // 角色ID
	UserAdminCtime   *gtime.Time // 创建时间
	UserAdminUtime   *gtime.Time // 更新时间
	UserIsSuperadmin any         // 是否超管: 0-否 1-是
	RoleId           any         // 角色编号
	ChainId          any         // 所属门店
	StoreId          any         // 店铺编号
}
