// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AccountLog is the golang structure of table account_log for DAO operations like Where/Data.
type AccountLog struct {
	g.Meta       `orm:"table:account_log, do:true"`
	LogId        any         // 流水ID
	UserId       any         // 用户ID
	Type         any         // 类型：1充值 2消费 3退款 4提现
	Amount       any         // 金额
	BalanceAfter any         // 操作后余额
	Remark       any         // 备注
	CreatedAt    *gtime.Time // 创建时间
}
