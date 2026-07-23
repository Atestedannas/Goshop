// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserExpHistory is the golang structure of table user_exp_history for DAO operations like Where/Data.
type UserExpHistory struct {
	g.Meta      `orm:"table:user_exp_history, do:true"`
	ExpLogId    any         // 日志编号
	ExpKindId   any         // 类型(ENUM):1-获取;2-消耗
	ExpTypeId   any         // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId      any         // 会员编号
	ExpLogValue any         // 可用经验
	UserExp     any         // 当前经验
	ExpLogTime  *gtime.Time // 创建时间
	ExpLogDesc  any         // 描述
	StoreId     any         // 所属店铺
	ExpLogDate  *gtime.Time // 获得经验的日期
}
