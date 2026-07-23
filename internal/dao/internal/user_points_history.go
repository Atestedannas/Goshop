// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserPointsHistoryDao is the data access object for the table user_points_history.
type UserPointsHistoryDao struct {
	table    string                   // table is the underlying table name of the DAO.
	group    string                   // group is the database configuration group name of the current DAO.
	columns  UserPointsHistoryColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler       // handlers for customized model modification.
}

// UserPointsHistoryColumns defines and stores column names for the table user_points_history.
type UserPointsHistoryColumns struct {
	PointsLogId     string // 记录编号
	PointsKindId    string // 类型(ENUM):1-获取积分;2-消费积分
	PointsTypeId    string // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId          string // 会员编号
	PointsLogPoints string // 可用积分
	UserPoints      string // 当前积分
	PointsLogTime   string // 创建时间
	PointsLogDesc   string // 描述
	StoreId         string // 所属店铺
	PointsLogDate   string // 积分日期
	UserIdOther     string // 交互会员
	PointsLogState  string // 领取状态(BOOL):0-未领取;1-已领取
	ExtId           string // 关联单号
}

// userPointsHistoryColumns holds the columns for the table user_points_history.
var userPointsHistoryColumns = UserPointsHistoryColumns{
	PointsLogId:     "points_log_id",
	PointsKindId:    "points_kind_id",
	PointsTypeId:    "points_type_id",
	UserId:          "user_id",
	PointsLogPoints: "points_log_points",
	UserPoints:      "user_points",
	PointsLogTime:   "points_log_time",
	PointsLogDesc:   "points_log_desc",
	StoreId:         "store_id",
	PointsLogDate:   "points_log_date",
	UserIdOther:     "user_id_other",
	PointsLogState:  "points_log_state",
	ExtId:           "ext_id",
}

// NewUserPointsHistoryDao creates and returns a new DAO object for table data access.
func NewUserPointsHistoryDao(handlers ...gdb.ModelHandler) *UserPointsHistoryDao {
	return &UserPointsHistoryDao{
		group:    "default",
		table:    "user_points_history",
		columns:  userPointsHistoryColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserPointsHistoryDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserPointsHistoryDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserPointsHistoryDao) Columns() UserPointsHistoryColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserPointsHistoryDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserPointsHistoryDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserPointsHistoryDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
