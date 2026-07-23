// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ProductLog is the golang structure for table product_log.
type ProductLog struct {
	LogId             uint64      `json:"logId"            orm:"log_id"             `    // 日志编号
	ProductId         uint64      `json:"productId"        orm:"product_id"         `    // 产品编号
	ProductStateId    uint        `json:"productStateId"   orm:"product_state_id"   `    // 商品状态:1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductStatePreId uint        `json:"productStatePreId" orm:"product_state_pre_id" ` // 商品状态-前
	ProductRemark     string      `json:"productRemark"    orm:"product_remark"     `    // 操作备注
	OperateUserId     uint        `json:"operateUserId"    orm:"operate_user_id"    `    // 操作人
	CreateTime        *gtime.Time `json:"createTime"       orm:"create_time"        `    // 编辑时间
}
