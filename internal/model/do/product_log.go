// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductLog is the golang structure of table product_log for DAO operations like Where/Data.
type ProductLog struct {
	g.Meta            `orm:"table:product_log, do:true"`
	LogId             any // 日志编号
	ProductId         any // 产品编号
	ProductStateId    any // 商品状态
	ProductStatePreId any // 商品状态-前
	ProductRemark     any // 操作备注
	OperateUserId     any // 操作人
	CreateTime        any // 编辑时间
}
