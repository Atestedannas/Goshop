// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// UserPointsHistory is the golang structure of table user_points_history for DAO operations like Where/Data.
type UserPointsHistory struct {
	g.Meta          `orm:"table:user_points_history, do:true"`
	PointsLogId     any         // 记录编号
	PointsKindId    any         // 类型(ENUM):1-获取积分;2-消费积分
	PointsTypeId    any         // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId          any         // 会员编号
	PointsLogPoints any         // 可用积分
	UserPoints      any         // 当前积分
	PointsLogTime   any         // 创建时间
	PointsLogDesc   any         // 描述
	StoreId         any         // 所属店铺
	PointsLogDate   *gtime.Time // 积分日期
	UserIdOther     any         // 交互会员
	PointsLogState  any         // 领取状态(BOOL):0-未领取;1-已领取
	ExtId           any         // 关联单号
}
