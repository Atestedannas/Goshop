// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AccountLog is the golang structure for table account_log.
type AccountLog struct {
	LogId        uint        `json:"logId"        orm:"log_id"        ` // 流水ID
	UserId       uint        `json:"userId"       orm:"user_id"       ` // 用户ID
	Type         uint        `json:"type"         orm:"type"          ` // 类型：1充值 2消费 3退款 4提现
	Amount       float64     `json:"amount"       orm:"amount"        ` // 金额
	BalanceAfter float64     `json:"balanceAfter" orm:"balance_after" ` // 操作后余额
	Remark       string      `json:"remark"       orm:"remark"        ` // 备注
	CreatedAt    *gtime.Time `json:"createdAt"    orm:"created_at"    ` // 创建时间
}
