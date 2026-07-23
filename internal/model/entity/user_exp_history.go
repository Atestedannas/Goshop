// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserExpHistory is the golang structure for table user_exp_history.
type UserExpHistory struct {
	ExpLogId    uint        `json:"expLogId"    orm:"exp_log_id"    ` // 日志编号
	ExpKindId   uint        `json:"expKindId"   orm:"exp_kind_id"   ` // 类型(ENUM):1-获取;2-消耗
	ExpTypeId   uint        `json:"expTypeId"   orm:"exp_type_id"   ` // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId      uint        `json:"userId"      orm:"user_id"       ` // 会员编号
	ExpLogValue uint        `json:"expLogValue" orm:"exp_log_value" ` // 可用经验
	UserExp     uint        `json:"userExp"     orm:"user_exp"      ` // 当前经验
	ExpLogTime  *gtime.Time `json:"expLogTime"  orm:"exp_log_time"  ` // 创建时间
	ExpLogDesc  string      `json:"expLogDesc"  orm:"exp_log_desc"  ` // 描述
	StoreId     uint        `json:"storeId"     orm:"store_id"      ` // 所属店铺
	ExpLogDate  *gtime.Time `json:"expLogDate"  orm:"exp_log_date"  ` // 获得经验的日期
}
