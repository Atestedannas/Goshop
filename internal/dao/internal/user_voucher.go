// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserVoucherDao is the data access object for the table user_voucher.
type UserVoucherDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserVoucherColumns // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserVoucherColumns defines and stores column names for the table user_voucher.
type UserVoucherColumns struct {
	UserVoucherId         string // 代金券编号
	ActivityId            string // 代金券模版编号
	ActivityName          string // 代金券名称
	VoucherStateId        string // 状态:1501-未用;1502-已用;1503-过期;1504-收回
	UserVoucherTime       string // 发放日期
	UserId                string // 所属用户
	OrderId               string // 订单编号
	UserVoucherActivetime string // 使用时间
	VoucherPrice          string // 可抵扣价格
	VoucherSubtotal       string // 使用订单金额
	VoucherStartDate      string // 生效时间
	VoucherEndDate        string // 失效时间
	StoreId               string // 所属店铺编号
	ItemId                string // 单品优惠商品编号(DOT)
	VoucherType           string // 类型:0-普通;1-免拼
	WriteoffCode          string // 线下提货码
	ActivityRule          string // 活动规则(JSON)
}

// userVoucherColumns holds the columns for the table user_voucher.
var userVoucherColumns = UserVoucherColumns{
	UserVoucherId:         "user_voucher_id",
	ActivityId:            "activity_id",
	ActivityName:          "activity_name",
	VoucherStateId:        "voucher_state_id",
	UserVoucherTime:       "user_voucher_time",
	UserId:                "user_id",
	OrderId:               "order_id",
	UserVoucherActivetime: "user_voucher_activetime",
	VoucherPrice:          "voucher_price",
	VoucherSubtotal:       "voucher_subtotal",
	VoucherStartDate:      "voucher_start_date",
	VoucherEndDate:        "voucher_end_date",
	StoreId:               "store_id",
	ItemId:                "item_id",
	VoucherType:           "voucher_type",
	WriteoffCode:          "writeoff_code",
	ActivityRule:          "activity_rule",
}

// NewUserVoucherDao creates and returns a new DAO object for table data access.
func NewUserVoucherDao(handlers ...gdb.ModelHandler) *UserVoucherDao {
	return &UserVoucherDao{
		group:    "default",
		table:    "user_voucher",
		columns:  userVoucherColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserVoucherDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserVoucherDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserVoucherDao) Columns() UserVoucherColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserVoucherDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserVoucherDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserVoucherDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
