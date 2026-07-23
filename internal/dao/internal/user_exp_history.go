// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserExpHistoryDao is the data access object for the table user_exp_history.
type UserExpHistoryDao struct {
	table    string                // table is the underlying table name of the DAO.
	group    string                // group is the database configuration group name of the current DAO.
	columns  UserExpHistoryColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler    // handlers for customized model modification.
}

// UserExpHistoryColumns defines and stores column names for the table user_exp_history.
type UserExpHistoryColumns struct {
	ExpLogId    string // 日志编号
	ExpKindId   string // 类型(ENUM):1-获取;2-消耗
	ExpTypeId   string // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId      string // 会员编号
	ExpLogValue string // 可用经验
	UserExp     string // 当前经验
	ExpLogTime  string // 创建时间
	ExpLogDesc  string // 描述
	StoreId     string // 所属店铺
	ExpLogDate  string // 获得经验的日期
}

// userExpHistoryColumns holds the columns for the table user_exp_history.
var userExpHistoryColumns = UserExpHistoryColumns{
	ExpLogId:    "exp_log_id",
	ExpKindId:   "exp_kind_id",
	ExpTypeId:   "exp_type_id",
	UserId:      "user_id",
	ExpLogValue: "exp_log_value",
	UserExp:     "user_exp",
	ExpLogTime:  "exp_log_time",
	ExpLogDesc:  "exp_log_desc",
	StoreId:     "store_id",
	ExpLogDate:  "exp_log_date",
}

// NewUserExpHistoryDao creates and returns a new DAO object for table data access.
func NewUserExpHistoryDao(handlers ...gdb.ModelHandler) *UserExpHistoryDao {
	return &UserExpHistoryDao{
		group:    "default",
		table:    "user_exp_history",
		columns:  userExpHistoryColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserExpHistoryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserExpHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserExpHistoryDao) Columns() UserExpHistoryColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserExpHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserExpHistoryDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserExpHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
