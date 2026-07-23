// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// UserCartDao is the data access object for the table user_cart.
type UserCartDao struct {
	table    string             // table is the underlying table name of the DAO.
	group    string             // group is the database configuration group name of the current DAO.
	columns  UserCartColumns    // columns contains all the column names of Table for convenient usage.
	handlers []gdb.ModelHandler // handlers for customized model modification.
}

// UserCartColumns defines and stores column names for the table user_cart.
type UserCartColumns struct {
	CartId         string // 编号
	UserId         string // 买家编号
	StoreId        string // 店铺编号
	ChainId        string // 门店编号
	ProductId      string // 产品编号
	ItemId         string // 商品编号
	CartQuantity   string // 购买商品数量
	CartType       string // 购买类型(ENUM):1-购买;2-积分兑换;3-赠品;4-活动促销
	ActivityId     string // 活动Id
	ActivityItemId string // 加入购物车所属活动Item编号
	CartSelect     string // 选中状态(BOOL):0-未选;1-已选
	CartTtl        string // 有效时间戳
	CartTime       string // 添加时间戳
	CartFile       string // 文件
	Version        string // 版本
}

// userCartColumns holds the columns for the table user_cart.
var userCartColumns = UserCartColumns{
	CartId:         "cart_id",
	UserId:         "user_id",
	StoreId:        "store_id",
	ChainId:        "chain_id",
	ProductId:      "product_id",
	ItemId:         "item_id",
	CartQuantity:   "cart_quantity",
	CartType:       "cart_type",
	ActivityId:     "activity_id",
	ActivityItemId: "activity_item_id",
	CartSelect:     "cart_select",
	CartTtl:        "cart_ttl",
	CartTime:       "cart_time",
	CartFile:       "cart_file",
	Version:        "version",
}

// NewUserCartDao creates and returns a new DAO object for table data access.
func NewUserCartDao(handlers ...gdb.ModelHandler) *UserCartDao {
	return &UserCartDao{
		group:    "default",
		table:    "user_cart",
		columns:  userCartColumns,
		handlers: handlers,
	}
}

// DB retrieves and returns the underlying raw database management object of the current DAO.
func (dao *UserCartDao) DB() gdb.DB {
	return g.DB(dao.group)
}

// Table returns the table name of the current DAO.
func (dao *UserCartDao) Table() string {
	return dao.table
}

// Columns returns all column names of the current DAO.
func (dao *UserCartDao) Columns() UserCartColumns {
	return dao.columns
}

// Group returns the database configuration group name of the current DAO.
func (dao *UserCartDao) Group() string {
	return dao.group
}

// Ctx creates and returns a Model for the current DAO. It automatically sets the context for the current operation.
func (dao *UserCartDao) Ctx(ctx context.Context) *gdb.Model {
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
func (dao *UserCartDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
