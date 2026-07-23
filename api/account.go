package api

import "github.com/gogf/gf/v2/frame/g"

// Account 账户管理 API
type Account struct {
	GetBalanceReq AccountGetBalanceReq
	GetBalanceRes AccountGetBalanceRes
	RechargeReq   AccountRechargeReq
	RechargeRes   AccountRechargeRes
	ConsumeReq    AccountConsumeReq
	ConsumeRes    AccountConsumeRes
	GetLogsReq    AccountGetLogsReq
	GetLogsRes    AccountGetLogsRes
}

// --- 查询余额 ---
type AccountGetBalanceReq struct {
	g.Meta `path:"/api/account/balance" method:"GET" tags:"账户"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
}

type AccountGetBalanceRes struct {
	UserId        uint    `json:"userId"`        // 用户ID
	Balance       float64 `json:"balance"`       // 可用余额
	FrozenBalance float64 `json:"frozenBalance"` // 冻结余额
	Points        uint    `json:"points"`        // 积分
}

// --- 充值 ---
type AccountRechargeReq struct {
	g.Meta `path:"/api/account/recharge" method:"POST" tags:"账户"`
	UserId uint    `json:"userId" v:"required#用户ID不能为空"`
	Amount float64 `json:"amount" v:"required|min:0.01#充值金额不能为空|充值金额最小0.01"`
	Remark string  `json:"remark"` // 备注
}

type AccountRechargeRes struct {
	Balance      float64 `json:"balance"`      // 充值前余额
	BalanceAfter float64 `json:"balanceAfter"` // 充值后余额
}

// --- 消费 ---
type AccountConsumeReq struct {
	g.Meta `path:"/api/account/consume" method:"POST" tags:"账户"`
	UserId uint    `json:"userId" v:"required#用户ID不能为空"`
	Amount float64 `json:"amount" v:"required|min:0.01#消费金额不能为空|消费金额最小0.01"`
	Remark string  `json:"remark"` // 备注
}

type AccountConsumeRes struct {
	Balance      float64 `json:"balance"`      // 消费前余额
	BalanceAfter float64 `json:"balanceAfter"` // 消费后余额
}

// --- 资金流水 ---
type AccountGetLogsReq struct {
	g.Meta `path:"/api/account/logs" method:"GET" tags:"账户"`
	UserId uint `json:"userId" v:"required#用户ID不能为空"`
	Page   int  `json:"page" d:"1"`  // 页码，默认1
	Size   int  `json:"size" d:"20"` // 每页条数，默认20
}

type AccountGetLogsRes struct {
	List  []AccountLogItem `json:"list"`  // 流水列表
	Total int              `json:"total"` // 总条数
	Page  int              `json:"page"`  // 当前页码
	Size  int              `json:"size"`  // 每页条数
}

// AccountLogItem 流水明细
type AccountLogItem struct {
	LogId        uint    `json:"logId"`        // 流水ID
	UserId       uint    `json:"userId"`       // 用户ID
	Type         uint    `json:"type"`         // 类型：1充值 2消费 3退款 4提现
	Amount       float64 `json:"amount"`       // 金额
	BalanceAfter float64 `json:"balanceAfter"` // 操作后余额
	Remark       string  `json:"remark"`       // 备注
	CreatedAt    string  `json:"createdAt"`    // 创建时间
}
