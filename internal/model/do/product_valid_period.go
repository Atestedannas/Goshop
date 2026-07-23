// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// ProductValidPeriod is the golang structure of table product_valid_period for DAO operations like Where/Data.
type ProductValidPeriod struct {
	g.Meta                      `orm:"table:product_valid_period, do:true"`
	PeriodId                    any // 有效期编号
	ProductId                   any // 产品编号
	ProductValidPeriod          any // 有效期
	ProductValidityStart        any // 开始时间
	ProductValidityEnd          any // 失效时间
	ProductValidityDuration     any // 有效时长天
	ProductValidType            any // 服务类型
	ProductServiceDateFlag      any // 填写预约日期
	ProductServiceContactorFlag any // 填写联系人
	ProductValidRefundFlag      any // 支持过期退款
}
