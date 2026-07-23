// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserPointsHistory is the golang structure for table user_points_history.
type UserPointsHistory struct {
	PointsLogId     uint64      `json:"pointsLogId"     orm:"points_log_id"     ` // 记录编号
	PointsKindId    uint        `json:"pointsKindId"    orm:"points_kind_id"    ` // 类型(ENUM):1-获取积分;2-消费积分
	PointsTypeId    uint        `json:"pointsTypeId"    orm:"points_type_id"    ` // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId          uint        `json:"userId"          orm:"user_id"           ` // 会员编号
	PointsLogPoints float64     `json:"pointsLogPoints" orm:"points_log_points" ` // 可用积分
	UserPoints      float64     `json:"userPoints"      orm:"user_points"       ` // 当前积分
	PointsLogTime   int64       `json:"pointsLogTime"   orm:"points_log_time"   ` // 创建时间
	PointsLogDesc   string      `json:"pointsLogDesc"   orm:"points_log_desc"   ` // 描述
	StoreId         uint        `json:"storeId"         orm:"store_id"          ` // 所属店铺
	PointsLogDate   *gtime.Time `json:"pointsLogDate"   orm:"points_log_date"   ` // 积分日期
	UserIdOther     uint        `json:"userIdOther"     orm:"user_id_other"     ` // 交互会员
	PointsLogState  int         `json:"pointsLogState"  orm:"points_log_state"  ` // 领取状态(BOOL):0-未领取;1-已领取
	ExtId           string      `json:"extId"           orm:"ext_id"            ` // 关联单号
}
