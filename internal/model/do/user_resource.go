// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
)

// UserResource is the golang structure of table user_resource for DAO operations like Where/Data.
type UserResource struct {
	g.Meta                 `orm:"table:user_resource, do:true"`
	UserId                 any // 用户编号
	CurrencyId             any // 货币编号
	CurrencySymbolLeft     any // 左符号
	UserMoney              any // 用户资金
	UserMoneyFrozen        any // 冻结资金:待结算余额
	UserRechargeCard       any // 充值卡余额
	UserRechargeCardFrozen any // 冻结充值卡:待结算
	UserPoints             any // 积分
	UserPointsFrozen       any // 冻结积分
	UserExp                any // 平台总经验
	UserCredit             any // 可用信用
	UserCreditFrozen       any // 冻结额度
	UserCreditUsed         any // 使用信用
	UserCreditTotal        any // 信用额度
	UserMargin             any // 保证金
	UserRedpack            any // 红包额度
	UserRedpackFrozen      any // 红包冻结额度
	UserSp                 any // 积分2
	UserSpFrozen           any // 冻结积分2
	Version                any // 乐观锁
}
