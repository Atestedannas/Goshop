// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserLevel is the golang structure of table user_level for DAO operations like Where/Data.
type UserLevel struct {
	g.Meta             `orm:"table:user_level, do:true"`
	UserLevelId        any // 等级编号
	UserLevelName      any // 等级名称
	UserLevelExp       any // 升级经验值
	UserLevelSpend     any // 累计消费
	UserLevelLogo      any // 等级图标
	UserLevelRate      any // 折扣率百分比
	UserLevelTime      any // 修改时间
	UserLevelIsBuildin any // 系统内置: 0-否 1-是
}
