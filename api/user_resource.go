package api

import "github.com/gogf/gf/v2/frame/g"

// 用户资源模块：管理用户资金、积分、信用等资产
type UserResource struct {
	Get    UserResourceGetReq
	GetRes UserResourceGetRes
}

// --- 查询指定用户的资源信息 ---
type UserResourceGetReq struct {
	g.Meta `path:"/api/user/resource/get" method:"GET" tags:"用户资源"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
}

type UserResourceGetRes struct {
	UserId                 uint    `json:"userId"`
	CurrencyId             uint    `json:"currencyId"`
	CurrencySymbolLeft     string  `json:"currencySymbolLeft"`
	UserMoney              float64 `json:"userMoney"`
	UserMoneyFrozen        float64 `json:"userMoneyFrozen"`
	UserRechargeCard       float64 `json:"userRechargeCard"`
	UserRechargeCardFrozen float64 `json:"userRechargeCardFrozen"`
	UserPoints             float64 `json:"userPoints"`
	UserPointsFrozen       float64 `json:"userPointsFrozen"`
	UserExp                uint64  `json:"userExp"`
	UserCredit             float64 `json:"userCredit"`
	UserCreditFrozen       float64 `json:"userCreditFrozen"`
	UserCreditUsed         float64 `json:"userCreditUsed"`
	UserCreditTotal        float64 `json:"userCreditTotal"`
	UserMargin             float64 `json:"userMargin"`
	UserRedpack            float64 `json:"userRedpack"`
	UserRedpackFrozen      float64 `json:"userRedpackFrozen"`
	UserSp                 float64 `json:"userSp"`
	UserSpFrozen           float64 `json:"userSpFrozen"`
	Version                uint    `json:"version"`
}
