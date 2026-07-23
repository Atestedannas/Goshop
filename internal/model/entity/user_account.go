// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserAccount is the golang structure for table user_account.
type UserAccount struct {
	UserId        uint        `json:"userId"        orm:"user_id"        ` // 用户ID
	Balance       float64     `json:"balance"       orm:"balance"        ` // 可用余额
	FrozenBalance float64     `json:"frozenBalance" orm:"frozen_balance" ` // 冻结余额
	Points        uint        `json:"points"        orm:"points"         ` // 积分
	CreatedAt     *gtime.Time `json:"createdAt"     orm:"created_at"     ` // 创建时间
	UpdatedAt     *gtime.Time `json:"updatedAt"     orm:"updated_at"     ` // 更新时间
}
