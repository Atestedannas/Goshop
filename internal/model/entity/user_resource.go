// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// UserResource is the golang structure for table user_resource.
type UserResource struct {
	UserId                 uint    `json:"userId"                 orm:"user_id"                   ` // 用户编号
	CurrencyId             uint    `json:"currencyId"             orm:"currency_id"               ` // 货币编号
	CurrencySymbolLeft     string  `json:"currencySymbolLeft"     orm:"currency_symbol_left"      ` // 左符号
	UserMoney              float64 `json:"userMoney"              orm:"user_money"                ` // 用户资金
	UserMoneyFrozen        float64 `json:"userMoneyFrozen"        orm:"user_money_frozen"         ` // 冻结资金:待结算余额
	UserRechargeCard       float64 `json:"userRechargeCard"       orm:"user_recharge_card"        ` // 充值卡余额
	UserRechargeCardFrozen float64 `json:"userRechargeCardFrozen" orm:"user_recharge_card_frozen" ` // 冻结充值卡:待结算
	UserPoints             float64 `json:"userPoints"             orm:"user_points"               ` // 积分
	UserPointsFrozen       float64 `json:"userPointsFrozen"       orm:"user_points_frozen"        ` // 冻结积分
	UserExp                uint64  `json:"userExp"                orm:"user_exp"                  ` // 平台总经验
	UserCredit             float64 `json:"userCredit"             orm:"user_credit"               ` // 可用信用
	UserCreditFrozen       float64 `json:"userCreditFrozen"       orm:"user_credit_frozen"        ` // 冻结额度
	UserCreditUsed         float64 `json:"userCreditUsed"         orm:"user_credit_used"          ` // 使用信用
	UserCreditTotal        float64 `json:"userCreditTotal"        orm:"user_credit_total"         ` // 信用额度
	UserMargin             float64 `json:"userMargin"             orm:"user_margin"               ` // 保证金
	UserRedpack            float64 `json:"userRedpack"            orm:"user_redpack"              ` // 红包额度
	UserRedpackFrozen      float64 `json:"userRedpackFrozen"      orm:"user_redpack_frozen"       ` // 红包冻结额度
	UserSp                 float64 `json:"userSp"                 orm:"user_sp"                   ` // 积分2
	UserSpFrozen           float64 `json:"userSpFrozen"           orm:"user_sp_frozen"            ` // 冻结积分2
	Version                uint    `json:"version"                orm:"version"                   ` // 乐观锁
}
