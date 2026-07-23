// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserResourceDao is the data access object for the table user_resource.
type UserResourceDao struct {
	table    string              // table is the underlying table name of the DAO.
	group    string              // group is the database configuration group name of the current DAO.
	columns  UserResourceColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler  // handlers for customized model modification.
}

// UserResourceColumns defines and stores column names for the table user_resource.
type UserResourceColumns struct {
	UserId                 string // 用户编号
	CurrencyId             string // 货币编号
	CurrencySymbolLeft     string // 左符号
	UserMoney              string // 用户资金
	UserMoneyFrozen        string // 冻结资金:待结算余额
	UserRechargeCard       string // 充值卡余额
	UserRechargeCardFrozen string // 冻结充值卡:待结算
	UserPoints             string // 积分
	UserPointsFrozen       string // 冻结积分
	UserExp                string // 平台总经验
	UserCredit             string // 可用信用
	UserCreditFrozen       string // 冻结额度
	UserCreditUsed         string // 使用信用
	UserCreditTotal        string // 信用额度
	UserMargin             string // 保证金
	UserRedpack            string // 红包额度
	UserRedpackFrozen      string // 红包冻结额度
	UserSp                 string // 积分2
	UserSpFrozen           string // 冻结积分2
	Version                string // 乐观锁
}

// userResourceColumns holds the columns for the table user_resource.
var userResourceColumns = UserResourceColumns{
	UserId:                 "user_id",
	CurrencyId:             "currency_id",
	CurrencySymbolLeft:     "currency_symbol_left",
	UserMoney:              "user_money",
	UserMoneyFrozen:        "user_money_frozen",
	UserRechargeCard:       "user_recharge_card",
	UserRechargeCardFrozen: "user_recharge_card_frozen",
	UserPoints:             "user_points",
	UserPointsFrozen:       "user_points_frozen",
	UserExp:                "user_exp",
	UserCredit:             "user_credit",
	UserCreditFrozen:       "user_credit_frozen",
	UserCreditUsed:         "user_credit_used",
	UserCreditTotal:        "user_credit_total",
	UserMargin:             "user_margin",
	UserRedpack:            "user_redpack",
	UserRedpackFrozen:      "user_redpack_frozen",
	UserSp:                 "user_sp",
	UserSpFrozen:           "user_sp_frozen",
	Version:                "version",
}

// NewUserResourceDao creates and returns a new DAO object for table data access.
func NewUserResourceDao(handlers ...gdb.ModelHandler) *UserResourceDao {
	return &UserResourceDao{
		group:    "default",
		table:    "user_resource",
		columns:  userResourceColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserResourceDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserResourceDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserResourceDao) Columns() UserResourceColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserResourceDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserResourceDao) Ctx(ctx context.Context) *gdb.Model {
	model := dao.DB().Model(dao.table)
	for _, handler := range dao.handlers {
		model = handler(model)
	}
	return model.Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rolls back the transaction and returns the error if function f returns a non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note: Do not commit or roll back the transaction in function f,
// as it is automatically handled by this function.
func (dao *UserResourceDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
