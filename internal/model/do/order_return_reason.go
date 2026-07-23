// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// OrderReturnReason is the golang structure of table order_return_reason for DAO operations like Where/Data.
type OrderReturnReason struct {
	g.Meta           `orm:"table:order_return_reason, do:true"`
	ReturnReasonId   any // 售后编号
	ReturnReasonName any // 售后理由
	ReturnReasonSort any // 售后排序
}
